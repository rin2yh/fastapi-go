//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p33"
	"unsafe"
)

func Fn1126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G11
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G12
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G11
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eI, mi, b, eJ, b2, eK, c6, eL, c7, eM, c8, eN, c9, mj, mk, da int32
	var eO, db, eP, dc, eQ, b3, ml, mm, mn, dd, mo, mp, eR, eS, de, df int32
	var mq, dg, dh, aU, aV, mr, ms, mt, mu, eT, aW, b4, mv, di, b5, mw int32
	var mx, my, eU, mz, aX, r, bh, bi, dj, mA, mB, mC, eV, aC, aD, aE int32
	var mD, Z, bj, mE, dk, dl, dm, eW, dn, eX, eY, eZ, e0, mF, b6, b7 int32
	var b8, b9, e1, f, e, c, e2, e3, e4, e5, mG, e6, mH, aY, e7, e8 int32
	var e9, fa, fb, fc, mI, mJ, aF, do, mK, fd, dp, ca, fe, h, ff, fg int32
	var fh, fi, mL, mM, dq, bk, fj, fk, dr, ds, fl, fm, au, cb, cc, cd int32
	var fn, av, fo, fp, fq, fr, ce, mN, fs, mO, ft, mP, mQ, P, dt, fu int32
	var fv, fw, cf, mR, mS, g, fx, du, fy, fz, fA, fB, i, N, mT, fC int32
	var mU, fD, fE, mV, dv, mW, bl, fF, fG, mX, mY, mZ, m0, m1, fH, ap int32
	var m2, m3, aZ, bm, fI, fJ, dw, dx, fK, fL, cg, aG, ch, ci, m4, m5 int32
	var m6, fM, m7, cj, fN, fO, ck, fP, fQ, aq, m8, cl, fR, m9, na, fS int32
	var fT, nb, cm, nc, fU, nd, cn, aa, dy, fV, fW, fX, ne, d, co, t int32
	var nf, ng, fY, a0, nh, dz, fZ, dA, f0, dB, f1, ni, cp, dC, dD, f2 int32
	var nj, nk, nl, bn, f3, f4, nm, nn, no, f5, np, f6, f7, f8, a1, nq int32
	var f9, nr, ga, ns, nt, Q, gb, nu, gc, nv, nw, nx, ny, nz, aw, gd int32
	var ge, ab, a2, nA, nB, nC, gf, gg, R, gh, gi, gj, dE, a3, dF, dG int32
	var ac, ai, aj, ax, nD, nE, nF, O, gk, gl, gm, K, gn, gp, nG, gq int32
	var nH, gr, nI, nJ, s, a4, gs, gt, dH, gu, cq, gv, gw, gx, gy, nK int32
	var dI, nL, bo, gz, gA, nM, nN, nO, gB, ar, nP, nQ, cr, dJ, gC, gD int32
	var gE, gF, bp, gG, gH, gI, gJ, nR, cs, gK, gL, gM, gN, ct, as, nS int32
	var nT, nU, nV, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, nW, dK, nX int32
	var bq, gY, gZ, nY, nZ, n0, g0, dL, g1, g2, ay, n1, n2, cu, dM, g3 int32
	var g4, g5, g6, br, g7, a5, g8, g9, ak, ha, hb, hc, hd, dN, n3, n4 int32
	var n5, n6, he, hf, hg, hh, hi, hj, hk, dO, hl, hm, ad, a6, n7, hn int32
	var n8, ho, n9, oa, ae, ob, oc, od, oe, hp, hq, hr, hs, ht, af, of int32
	var hu, og, hv, oh, oi, aH, hw, oj, ok, ol, dP, hx, hy, hz, hA, hB int32
	var hC, hD, om, hE, on, hF, oo, op, al, dQ, ag, hG, oq, hH, or, hI int32
	var os, ot, aI, hJ, ou, ov, ow, hK, hL, hM, hN, ox, oy, oz, oA, oB int32
	var hO, dR, oC, oD, oE, oF, oG, oH, hP, hQ, oI, oJ, dS, bs, hR, hS int32
	var dT, dU, hT, hU, aJ, cv, cw, oK, oL, cx, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, oM, h5, cy, dV, h6, h7, S, T, U, V, W, cz int32
	var oN, h8, oO, h9, oP, oQ, aK, ia, dW, oR, ib, oS, ic, oT, oU, aL int32
	var id, ie, ig, ih, dX, oV, ii, ij, ik, il, oW, im, oX, in, oY, oZ int32
	var cA, io, dY, aM, o0, dZ, ip, o1, o2, iq, ir, o3, is, o4, it, o5 int32
	var o6, cB, iu, cC, bt, o7, d0, iv, o8, o9, iw, am, d1, ix, az, iy int32
	var iz, pa, pb, iA, iB, a7, cD, bu, pc, iC, d2, X, aN, pd, pe, iD int32
	var bv, pf, d3, iE, d4, iF, d5, iG, d6, iH, iI, pg, ph, pi, d7, iJ int32
	var iK, iL, cE, pj, iM, iN, iO, iP, pk, d8, iQ, pl, pm, pn, iR, po int32
	var iS, pp, pq, cF, bw, cG, iT, an, iU, pr, ps, bx, iV, iW, d9, iX int32
	var iY, pt, aO, iZ, pu, pv, pw, i0, i1, i2, i3, i4, i5, cH, i6, px int32
	var ea, i7, i8, i9, ja, by, jb, jc, jd, cI, je, jf, a8, ao, jg, jh int32
	var py, ji, pz, jj, pA, pB, cJ, jk, pC, jl, pD, jm, pE, pF, cK, at int32
	var jn, bz, pG, eb, pH, ec, jo, jp, cL, jq, jr, bA, bB, js, jt, a9 int32
	var ju, ba, jv, jw, jx, jy, jz, pI, pJ, bC, bD, jA, jB, ed, ee, jC int32
	var jD, bb, cM, aA, cN, pK, pL, aP, jE, pM, jF, jG, jH, jI, jJ, jK int32
	var jL, ef, jM, jN, jO, eg, bc, bd, be, bf, bg, jP, eh, ei, ej, cO int32
	var cP, cQ, bE, ek, el, em, en, eo, ep, eq, jQ, cR, cS, cT, cU, cV int32
	var jR, jS, jT, jU, jV, jW, jX, er, es, et, eu, ev, bF, bG, bH, jY int32
	var jZ, j0, j1, j2, j3, j4, ew, ex, ey, ez, eA, eB, eC, eD, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, bI, ks, kt, ku, kv, kw, kx, ky, aQ, j, kz int32
	var kA, kB, pN, kC, pO, kD, pP, pQ, aR, eE, pR, kE, pS, kF, pT, pU int32
	var aS, kG, kH, kI, kJ, kK, kL, kM, pV, kN, pW, kO, pX, pY, aT, kP int32
	var pZ, kQ, kR, kS, kT, kU, ah, kV, eF, eG, eH, bJ, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, aB, k4, cW, k5, k6, k7, k8, k9, Y, la, lb, lc int32
	var ld, le, lf, L, u, k, l, n, v, w, x, o, p, q, y, z int32
	var A, B, C, D, E, F, G, H, I, J, cX, lg, lh, li, lj, lk int32
	var ll, lm, ln, cY, lo, lp, lq, lr, ls, lt, lu, lv, lw, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, cZ, l5, l6, c0, l7 int32
	var l8, c1, l9, ma, b0, c2, p0, p1, p2, c3, mb, mc, c4, md, me, c5 int32
	var mf, mg, mh, b1 int32
	var p3, p4 int64
	_, _, _ = mn, nx, p2
	eI = 0
	mi = m.G0
	b = mi - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	eJ = m.G1
	p3 = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p4
	if l3 == eI {
		goto as
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto e
	}
	if b2 == 0 {
		goto as
	}
	eK = l1 + l2<<2
	switch l2 {
	case 0:
		goto bz
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 46926
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3 + 18628
	ml = m.G13
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_Format(m, mm, b3+88888, b+16)
	a = m.M
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c4 == 0 {
		goto p
	}
	md = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < md {
		goto p
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = me
	if me != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
p:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c5 == 0 {
		goto q
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mf {
		goto q
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mg
	if mg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
q:
	mh = m.G1
	Fn956(m, mh+46908, 236, mh+1451)
	a = m.M
	b1 = 0
g:
	m.G0 = b + 144
	return b1
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c3 == 0 {
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mb {
		goto f
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = mc
	if mc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2 + 46926
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2 + 18628
	p0 = m.G13
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.Env.PyErr_Format(m, p1, c2+88888, b+48)
	a = m.M
	goto e
bC:
	b0 = aV + 2
	goto c
bD:
	b0 = aV + 3
	goto c
bE:
	b0 = l2 + df
	goto c
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	b5 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = my
	eU = 242
	mz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[5])))
	aX = Fn944(m, mz, b+96, 3)
	a = m.M
	if aX != 0 {
		goto bF
	}
	r = 0
	u = r
	k = r
	l = r
	n = di
	v = r
	w = r
	x = eU
	o = r
	p = r
	q = r
	y = r
	z = r
	A = r
	B = r
	C = r
	D = r
	E = r
	F = r
	G = r
	H = r
	I = r
	J = r
a:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cX == 0 {
		goto r
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lg {
		goto r
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lh
	if lh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	li = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < li {
		goto s
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lj
	if lj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	lk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lk {
		goto t
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ll
	if ll != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	lm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lm {
		goto u
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ln
	if ln != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cY == 0 {
		goto v
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lo {
		goto v
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lp
	if lp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lq {
		goto w
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lr
	if lr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	ls = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ls {
		goto x
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lt
	if lt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if n == 0 {
		goto y
	}
	lu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lu {
		goto y
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lv
	if lv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	lw = m.G1
	Fn956(m, lw+46908, x, lw+1451)
	a = m.M
	bK = 0
	bL = u
	bM = v
	bN = w
	bO = y
	bP = z
	bQ = A
	bR = B
	bS = C
	bT = D
	bU = E
	bV = F
	bW = G
	bX = H
	bY = I
	bZ = J
bG:
	if bZ == 0 {
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lx {
		goto z
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ly
	if ly != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
z:
	if bN == 0 {
		goto A
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lz {
		goto A
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lA
	if lA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lB {
		goto B
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lC
	if lC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bY == 0 {
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lD {
		goto C
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lE
	if lE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
C:
	if bX == 0 {
		goto D
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lF {
		goto D
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lG
	if lG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	if bW == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lH {
		goto E
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lI
	if lI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lJ {
		goto F
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lK
	if lK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	if bL == 0 {
		goto G
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lL {
		goto G
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lM
	if lM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
G:
	if bU == 0 {
		goto H
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lN {
		goto H
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lO
	if lO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
H:
	if bT == 0 {
		goto I
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lP {
		goto I
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lQ
	if lQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
I:
	if bS == 0 {
		goto J
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lR {
		goto J
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lS
	if lS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
J:
	if bR == 0 {
		goto K
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lT {
		goto K
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = lU
	if lU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	if bQ == 0 {
		goto L
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lV {
		goto L
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lW
	if lW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
L:
	if bP == 0 {
		goto M
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lX {
		goto M
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lY
	if lY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	if bO == 0 {
		goto N
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lZ {
		goto N
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = l4
	if l4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cZ == 0 {
		goto O
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < l5 {
		goto O
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = l6
	if l6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c0 == 0 {
		goto P
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < l7 {
		goto P
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = l8
	if l8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
P:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c1 == 0 {
		b1 = bK
		goto g
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < l9 {
		b1 = bK
		goto g
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ma
	if ma != 0 {
		b1 = bK
		goto g
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	b1 = bK
	goto g
av:
	eR = 3
	eS = l2 & eR
	if eS == eR {
		dh = l2
		goto bH
	}
	de = b + 80 + l2<<2
	df = 0
bI:
	mq = *(*int32)(unsafe.Add(a, uint32(de)))
	if mq == 0 {
		goto bE
	}
	dg = df + 1
	if eS^dg != 3 {
		de = de + 4
		df = dg
		goto bI
	}
	dh = l2 + dg
bH:
	if uint32(l2) < 3 {
		goto h
	}
	aU = b + 80 + dh<<2
	aV = dh
bJ:
	mr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if mr == 0 {
		b0 = aV
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if ms != 0 {
		goto bK
	}
	b0 = aV + 1
	goto c
bz:
	dd = 0
	mo = m.G1
	mp = Fn1094(m, l3, eK, b+96, dd, b+80, l2, b2, mo+46926, dd)
	a = m.M
	if mp < dd {
		goto e
	}
	goto av
as:
	if l2 != 3 {
		goto bB
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eO {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eO + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eP {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eP + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < eQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eQ + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	goto h
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eN {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eN + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = 0
	mj = m.G1
	mk = Fn1094(m, l3, eK, b+96, c9, b+80, l2, b2, mj+46926, c9)
	a = m.M
	if mk < c9 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto av
au:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < eM {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = eM + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	goto at
bA:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < eL {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = eL + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	goto au
bK:
	mt = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if mt == 0 {
		goto bC
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	if mu == 0 {
		goto bD
	}
	eT = aV + 4
	if eT != 3 {
		aU = aU + 16
		aV = eT
		goto bJ
	}
	goto h
bF:
	bh = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	dj = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mC
	eV = bi
	aC = bi
	aD = bi
	aE = bi
bR:
	mD = *(*int32)(unsafe.Add(a, uint32(b+96+eV<<2)))
	Z = Fn945(m, aX, mD)
	a = m.M
	if Z == 0 {
		goto bS
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Z)))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch mE {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
		dn = bj
		eX = aC
		eY = aD
		eZ = aE
	}
bW:
	if 1073741823 < dn {
		goto aw
	}
	e0 = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e0
	if e0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b6 = mF
	b7 = eX
	b8 = eY
	b9 = eZ
ax:
	e1 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e1
	if b6 < 2 {
		eV = e1
		aC = b7
		aD = b8
		aE = b9
		goto bR
	}
	f = b7
	e = b8
	c = b9
bX:
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ay:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e4
	e5 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mG
	e6 = 244
	mH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[7])))
	aY = Fn944(m, mH, b+96, 1)
	a = m.M
	if aY != 0 {
		goto bY
	}
	e7 = e4
	e8 = f
	e9 = e
	fa = e6
	fb = c
bZ:
	la = e7
	lb = e8
	lc = e9
	ld = fa
	le = 0
	lf = fb
b0:
	L = 0
	u = L
	k = L
	l = L
	n = la
	v = lb
	w = lc
	x = ld
	o = le
	p = L
	q = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	G = L
	H = L
	I = L
	J = lf
	goto a
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[6])))
	aF = Fn945(m, aY, mJ)
	a = m.M
	if aF != 0 {
		goto b1
	}
	la = 0
	lb = f
	lc = e
	ld = e6
	le = fc
	lf = c
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	f = Z
	e = aD
	c = aE
	goto bX
bS:
	e7 = 0
	e8 = aC
	e9 = aD
	fa = eU
	fb = aE
	goto bZ
Q:
	eW = bj + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	dn = eW
	eX = dk
	eY = dl
	eZ = dm
	goto bW
bV:
	if 1073741824 <= bj {
		goto b2
	}
	dk = Z
	dl = aD
	dm = aE
	goto Q
bU:
	if 1073741824 <= bj {
		goto b3
	}
	dk = aC
	dl = Z
	dm = aE
	goto Q
bT:
	if !(1073741824 <= bj) {
		dk = aC
		dl = aD
		dm = Z
		goto Q
	}
	b6 = 0
	b7 = aC
	b8 = aD
	b9 = Z
	goto ax
b3:
	b6 = 1
	b7 = aC
	b8 = Z
	b9 = aE
	goto ax
b1:
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mK != 0 {
		dp = do
		ca = 0
		goto az
	}
	if do <= 1073741823 {
		goto b4
	}
	h = aF
R:
	ff = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ff {
		goto aA
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fg
	if fg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aA:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fi {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fi + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	mL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mM = m.G28
	if mL != mM {
		au = fh
		cb = -2147483647
		cc = bh
		goto S
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fj {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fj + 1
b6:
	fk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fk + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = 2
	ds = b + 96
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		au = bk
		cb = dr
		cc = ds
		goto S
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		au = bk
		cb = dr
		cc = ds
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	au = bk
	cb = dr
	cc = ds
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fn = 0
	av = Fn949(m, cd, cc, cb, fn)
	a = m.M
	if au == fn {
		goto T
	}
	fo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fo {
		goto T
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fp
	if fp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	fq = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aB:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	if av == ce {
		k4 = ce
		goto aC
	}
	mN = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[8])))
	mO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if ft == 0 {
		goto b8
	}
	mP = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, av, fs)
	a = m.M
	P = mP
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	if P != 0 {
		goto ca
	}
	dt = 0
	k5 = dt
	k6 = ce
	k7 = dt
	k8 = dt
	k9 = av
cb:
	Y = 0
	u = Y
	k = k5
	l = Y
	n = k6
	v = f
	w = e
	x = 246
	o = k7
	p = k8
	q = k9
	y = Y
	z = Y
	A = Y
	B = Y
	C = Y
	D = Y
	E = Y
	F = Y
	G = Y
	H = Y
	I = h
	J = c
	goto a
az:
	if 1073741823 < dp {
		h = ca
		goto R
	}
	fe = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		h = ca
		goto R
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	h = ca
	goto R
b4:
	fd = do + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fd
	dp = fd
	ca = aF
	goto az
aC:
	cW = 0
	k5 = cW
	k6 = k4
	k7 = cW
	k8 = cW
	k9 = cW
	goto cb
b8:
	mQ = m.Env.PyObject_GetAttr(m, av, fs)
	a = m.M
	P = mQ
	goto b9
ca:
	fu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fu {
		goto aD
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fv
	if fv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	fw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fw {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fw + 1
cc:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	g = m.Env.PyObject_VectorcallMethod(m, mS, b+96, int32(-2147483647), cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	fx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fx {
		goto U
	}
	du = fx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		fz = du
		goto cd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto U
	}
	fz = fy
cd:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fB
	if g == fB {
		k4 = cf
		goto aC
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i == 0 {
		N = 0
		u = N
		k = N
		l = N
		n = cf
		v = f
		w = e
		x = 247
		o = N
		p = N
		q = N
		y = N
		z = N
		A = N
		B = N
		C = N
		D = N
		E = N
		F = N
		G = N
		H = g
		I = h
		J = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mT = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < fC {
		goto ce
	}
	mU = m.G5
	*(*int32)(unsafe.Add(a, uint32(mU))) = fC + 1
ce:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fD
	fE = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[10])))
	dv = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[11])))
	mW = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mV, dv, mW)
	a = m.M
	if bl == fD {
		goto cf
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fF {
		ap = bl
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fF + 1
	ap = bl
aE:
	m2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m3 = m.G28
	if m2 == m3 {
		goto cg
	}
	cg = 0
	aG = ap
	ch = -2147483645
	ci = b + 96 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	m4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = m4
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m6
	fM = 0
	m7 = Fn949(m, aG, ci, ch, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m7
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cj == fM {
		goto W
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fN {
		goto W
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fO
	if fO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
W:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aF
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fQ
	if fQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aF:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m8 = m.G5
	cl = 251
	if aq == 0 {
		eF = ck
		eG = cl
		eH = m8
		goto X
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m9 = m.G20
	if fR == m9 {
		goto ch
	}
	na = m.G21
	if fR != na {
		goto ci
	}
ch:
	fS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fS + 1
cj:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fT
	aa = aq
	dy = fT
ck:
	fV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fV {
		goto aG
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW
	if fW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	ne = m.G5
	d = ne
	co = fX
Y:
	t = co
cl:
	if dy != 0 {
		goto cm
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ng = m.G20
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if nf != ng {
		goto cn
	}
	if fY <= a0 {
		goto i
	}
	nh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(nh+a0<<2)))
	fZ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fZ < 1073741824 {
		dB = dz
		f1 = fZ
		goto aH
	}
	cp = dz
	dC = a0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC + 1
	j = cp
co:
	if t == 0 {
		goto Z
	}
	kz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kz {
		goto Z
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kA
	if kA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kB
	pN = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[13])))
	pO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if kD == kB {
		goto cp
	}
	pP = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, j, kC)
	a = m.M
	aR = pP
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	eE = 0
	if aR == eE {
		goto aJ
	}
	pR = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[14])))
	pS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if kF == 0 {
		goto cr
	}
	pT = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, j, kE)
	a = m.M
	aS = pT
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	if aS == 0 {
		goto aJ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kG {
		goto aK
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kH
	if kH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kI {
		goto aL
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kJ
	if kJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aR != aS {
		goto ct
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kK + 1
cu:
	kL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kL {
		d = j
		co = j
		goto Y
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kM
	if kM != 0 {
		d = j
		co = j
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = j
	co = j
	goto Y
aM:
	aB = 0
	u = aB
	k = kW
	l = kX
	n = kY
	v = f
	w = e
	x = kZ
	o = k0
	p = k1
	q = k2
	y = aB
	z = aB
	A = aB
	B = aB
	C = aB
	D = aB
	E = aB
	F = k3
	G = i
	H = g
	I = h
	J = c
	goto a
X:
	bJ = 0
	kW = bJ
	kX = bJ
	kY = eF
	kZ = eG
	k0 = bJ
	k1 = bJ
	k2 = bJ
	k3 = eH
	goto aM
aN:
	eF = 0
	eG = 251
	eH = kV
	goto X
cf:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cv
	}
	mX = m.G15
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.G5
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fG, mY)
	a = m.M
	if m0 == 0 {
		kV = mZ
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	m1 = m.G5
	fH = Fn959(m, dv)
	a = m.M
	if fH == 0 {
		kV = m1
		goto aN
	}
	ap = fH
	goto aE
cg:
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fI + 1
cw:
	fJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fJ + 1
cx:
	dw = 4
	dx = b + 96
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fK {
		cg = aZ
		aG = bm
		ch = dw
		ci = dx
		goto V
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fL
	if fL != 0 {
		cg = aZ
		aG = bm
		ch = dw
		ci = dx
		goto V
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	cg = aZ
	aG = bm
	ch = dw
	ci = dx
	goto V
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	nb = m.G5
	cm = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	if cm == 0 {
		eF = ck
		eG = cl
		eH = nb
		goto X
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	nd = m.G5
	if fU != 0 {
		aa = cm
		dy = fU
		goto ck
	}
	cn = 0
	kW = cn
	kX = cm
	kY = ck
	kZ = cl
	k0 = cn
	k1 = cn
	k2 = cn
	k3 = nd
	goto aM
aO:
	ah = 0
	u = j
	k = ah
	l = aa
	n = kT
	v = f
	w = e
	x = kU
	o = ah
	p = ah
	q = ah
	y = ah
	z = ah
	A = ah
	B = ah
	C = ah
	D = ah
	E = ah
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
aJ:
	kT = eE
	kU = 252
	goto aO
cy:
	kT = kS
	kU = 255
	goto aO
aP:
	aQ = 0
	u = t
	k = ks
	l = kt
	n = ku
	v = f
	w = e
	x = kv
	o = kw
	p = kx
	q = ky
	y = aQ
	z = aQ
	A = aQ
	B = aQ
	C = aQ
	D = aQ
	E = aQ
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
i:
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto aQ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	nm = m.G5
	nn = m.G12
	no = m.G11
	f5 = base.B2i32(d == no) | (base.B2i32(d == nn) | base.B2i32(d == nm))
	if f5 != 1 {
		goto cz
	}
	np = m.G11
	f8 = base.B2i32(d == np)
cA:
	if f8 != 0 {
		goto cB
	}
	a1 = 0
	S = a1
	T = a1
	U = a1
	V = a1
	W = a1
	cz = a1
aa:
	oN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[15])))
	oO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if h9 == 0 {
		goto cC
	}
	oP = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, aW, h8)
	a = m.M
	aK = oP
cD:
	ia = 276
	dW = 0
	if aK == dW {
		cP = dW
		cQ = ia
		goto j
	}
	oR = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[16])))
	oS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if ic == 0 {
		goto cE
	}
	oT = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, h, ib)
	a = m.M
	aL = oT
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	if aL == 0 {
		eh = aK
		ei = dW
		ej = ia
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < id {
		goto aR
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ie
	if ie != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aR:
	ig = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ig {
		goto aS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ih
	if ih != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX
	if f5 == dX {
		goto cG
	}
	oV = m.G11
	ij = base.B2i32(d == oV)
cH:
	ik = 0
	if ij != 0 {
		goto cI
	}
	bA = ik
	bB = 0
aT:
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < js {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = js + 1
cJ:
	jt = 298
	a9 = Fn1132(m, i)
	a = m.M
	if a9 != 0 {
		goto cK
	}
	ju = 0
	jv = ju
	jw = ju
cL:
	jx = 0
	u = t
	k = jx
	l = jx
	n = 0
	v = f
	w = e
	x = jt
	o = jv
	p = jw
	q = e
	y = bA
	z = bB
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cm:
	dD = m.T0[dy].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dD
	if dD != 0 {
		j = dD
		goto co
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto i
	}
	nj = m.G37
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = Fn981(m, f2, nk)
	a = m.M
	if nl != 0 {
		goto cM
	}
	bn = 0
	ks = bn
	kt = aa
	ku = bn
	kv = cl
	kw = bn
	kx = bn
	ky = bn
	goto aP
aH:
	*(*int32)(unsafe.Add(a, uint32(dB))) = f1 + 1
	ni = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = dB
	dC = ni
	goto aI
cn:
	if fY <= a0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aa+16+a0<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < f0 {
		cp = dA
		dC = a0
		goto aI
	}
	dB = dA
	f1 = f0
	goto aH
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aU:
	bI = 0
	ks = bI
	kt = bI
	ku = kq
	kv = kr
	kw = bI
	kx = bI
	ky = bI
	goto aP
cz:
	f6 = 0
	f7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if f6 <= f7 {
		f8 = f7
		goto cA
	}
	kq = f6
	kr = 257
	goto aU
aV:
	u = t
	k = kg
	l = aw
	n = kh
	v = f
	w = e
	x = ki
	o = kj
	p = kk
	q = kl
	y = km
	z = kn
	A = ko
	B = kp
	C = K
	D = O
	E = Q
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
aW:
	kg = j7
	kh = j8
	ki = j9
	kj = ka
	kk = kb
	kl = kc
	km = kd
	kn = ke
	ko = kf
	kp = j6
	goto aV
ac:
	j5 = 0
	j6 = ew
	j7 = ex
	j8 = ey
	j9 = ez
	ka = eA
	kb = eB
	kc = eC
	kd = j5
	ke = j5
	kf = eD
	goto aW
aX:
	j4 = 0
	ew = jZ
	ex = j4
	ey = j0
	ez = j1
	eA = j2
	eB = j3
	eC = j4
	eD = R
	goto ac
d:
	jY = 0
	jZ = bF
	j0 = bG
	j1 = bH
	j2 = jY
	j3 = jY
	goto aX
ad:
	bF = s
	bG = ev
	bH = 263
	goto d
ae:
	bF = s
	bG = eu
	bH = 264
	goto d
af:
	jZ = er
	j0 = es
	j1 = et
	j2 = 0
	j3 = ct
	goto aX
k:
	er = ad
	es = 0
	et = 271
	goto af
aY:
	jX = 0
	j6 = ad
	j7 = jR
	j8 = jS
	j9 = jT
	ka = jU
	kb = jV
	kc = jW
	kd = jX
	ke = jX
	kf = af
	goto aW
l:
	jR = cR
	jS = cS
	jT = cT
	jU = cU
	jV = cV
	jW = c
	goto aY
cB:
	nq = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[17])))
	nr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ga == 0 {
		goto cN
	}
	ns = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aW, f9)
	a = m.M
	Q = ns
cO:
	if Q != 0 {
		goto cP
	}
	kq = 0
	kr = 258
	goto aU
cN:
	nt = m.Env.PyObject_GetAttr(m, aW, f9)
	a = m.M
	Q = nt
	goto cO
cP:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gb
	nu = m.G5
	if b4 != nu {
		goto cQ
	}
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gc + 13808
	nv = m.G4
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, gc+89139, b)
	a = m.M
	ge = 259
cR:
	ab = 0
	u = t
	k = ab
	l = ab
	n = gb
	v = f
	w = e
	x = ge
	o = ab
	p = ab
	q = ab
	y = ab
	z = ab
	A = ab
	B = ab
	C = ab
	D = ab
	E = Q
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cS:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	nA = m.G5
	nB = m.G12
	nC = m.G11
	gf = base.B2i32(Q == nC)
	gg = a2
	R = a2
	gh = a2
	gi = a2
	gj = a2
cT:
	dE = gg
	a3 = gh
	dF = gi
	dG = gj
aZ:
	ac = dE
	ai = dF
	aj = dG
a0:
	ax = 0
	nD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nF = Fn1119(m, aw, nD, b+136, b+132, b+140, nE)
	a = m.M
	switch nF + 1 {
	case 0:
		u = t
		k = ax
		l = aw
		n = ax
		v = f
		w = e
		x = gd
		o = ax
		p = ax
		q = ax
		y = ax
		z = ax
		A = R
		B = ac
		C = ai
		D = aj
		E = Q
		F = d
		G = i
		H = g
		I = h
		J = c
		goto a
	case 1:
		goto cU
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		goto ag
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ai == gm {
		goto ah
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gn {
		goto ah
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp
	if gp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ah:
	nG = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[18])))
	nH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if gr == 0 {
		goto cV
	}
	nI = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, K, gq)
	a = m.M
	s = nI
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	if s != 0 {
		goto cX
	}
	a4 = 0
	kg = a4
	kh = ax
	ki = 260
	kj = a4
	kk = a4
	kl = a4
	km = a4
	kn = a4
	ko = R
	kp = ac
	goto aV
cQ:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[19])))
	aw = Fn1120(m, b4, 0, nz, b+128, b+124)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	gd = 259
	if aw != 0 {
		goto cS
	}
	ge = gd
	goto cR
m:
	n7 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[20])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ho = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if ho == 0 {
		goto cY
	}
	n9 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, K, hn)
	a = m.M
	ae = n9
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	if ae == 0 {
		goto k
	}
	ob = m.G11
	if ae == ob {
		goto a1
	}
	oc = m.G12
	if ae == oc {
		goto a1
	}
	od = m.G5
	if ae != od {
		goto c0
	}
a1:
	oe = m.G11
	hr = base.B2i32(ae == oe)
c1:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto a2
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a2:
	af = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	if hr != 0 {
		goto c2
	}
	if af == 0 {
		goto k
	}
	of = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[21])))
	og = *(*int32)(unsafe.Add(a, uint32(a6)))
	hv = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hv == 0 {
		goto c3
	}
	oh = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, K, hu)
	a = m.M
	aH = oh
c4:
	if aH == 0 {
		goto k
	}
	hw = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[21])))
	ol = m.Env.PyDict_SetItem(m, af, ok, aH)
	a = m.M
	if hw <= ol {
		goto c5
	}
	dP = 0
	ew = ad
	ex = dP
	ey = hw
	ez = 271
	eA = dP
	eB = dP
	eC = aH
	eD = R
	goto ac
c6:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = hk + 1
c7:
	dO = K + 4
	hl = *(*int32)(unsafe.Add(a, uint32(s)))
	if hl <= 1073741823 {
		goto c8
	}
	ad = O
	a6 = dO
	goto m
a3:
	n1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n2 = m.G28
	if n1 == n2 {
		goto c9
	}
	br = ay
	g7 = bh
	a5 = 0
	g8 = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	g9 = 0
	ak = Fn949(m, br, g7, g8, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	if a5 == g9 {
		goto ai
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ha {
		goto ai
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hb
	if hb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto a4
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a4:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	if ak == dN {
		eu = dN
		goto ae
	}
	n3 = m.G11
	if ak == n3 {
		goto a5
	}
	n4 = m.G12
	if ak == n4 {
		goto a5
	}
	n5 = m.G5
	if ak != n5 {
		goto db
	}
a5:
	n6 = m.G11
	hg = base.B2i32(ak == n6)
dc:
	hh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hh {
		goto a6
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hi
	if hi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a6:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hj
	if hg == hj {
		dE = s
		a3 = gW
		dF = K
		dG = O
		goto aZ
	}
	goto c6
cU:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		S = R
		T = ac
		U = ai
		V = aj
		W = Q
		cz = a3
		goto aa
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		S = R
		T = ac
		U = ai
		V = aj
		W = Q
		cz = a3
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	S = R
	T = ac
	U = ai
	V = aj
	W = Q
	cz = a3
	goto aa
dd:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gx
	gy = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[10])))
	dI = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[22])))
	nL = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dI, nL)
	a = m.M
	if bo == gx {
		goto de
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gz {
		ar = bo
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gz + 1
	ar = bo
a7:
	nP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nQ = m.G28
	if nP == nQ {
		goto df
	}
	bp = ar
	gG = 0
	gH = bh
	gI = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	gJ = 0
	nR = Fn949(m, bp, gH, gI, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nR
	cs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cs == gJ {
		goto aj
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gK {
		goto aj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gL
	if gL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		goto a8
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gN
	if gN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a8:
	ct = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if as != 0 {
		goto dh
	}
	er = s
	es = 0
	et = 263
	goto af
cV:
	nJ = m.Env.PyObject_GetAttr(m, K, gq)
	a = m.M
	s = nJ
	goto cW
cX:
	if ac == 0 {
		goto ak
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gs {
		goto ak
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gt
	if gt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dH
	gu = m.Env.PyDict_Contains(m, i, O)
	a = m.M
	if gu < dH {
		gw = dH
		goto di
	}
	if gu == 1 {
		ac = s
		ai = K
		aj = O
		goto a0
	}
	cq = 0
	gv = m.Env.PyDict_Contains(m, i, s)
	a = m.M
	if cq <= gv {
		goto dj
	}
	gw = cq
di:
	bF = s
	bG = gw
	bH = 261
	goto d
dj:
	if gv == 1 {
		ac = s
		ai = K
		aj = O
		goto a0
	}
	goto dd
de:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto dk
	}
	nM = m.G15
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gA, nN)
	a = m.M
	if nO == 0 {
		ev = cq
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gB = Fn959(m, dI)
	a = m.M
	if gB == 0 {
		ev = cq
		goto ad
	}
	ar = gB
	goto a7
df:
	cr = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gC + 1
dl:
	gD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gD {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gD + 1
dm:
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto a9
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	bp = dJ
	gG = cr
	gH = b + 96
	gI = 2
	goto dg
dh:
	nS = m.G11
	if as == nS {
		goto ba
	}
	nT = m.G12
	if as == nT {
		goto ba
	}
	nU = m.G5
	if as != nU {
		goto dn
	}
ba:
	nV = m.G11
	gQ = base.B2i32(as == nV)
do:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto bb
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if gQ != 0 {
		goto dp
	}
	if gf|(base.B2i32(Q == nB)|base.B2i32(Q == nA)) != 0 {
		gV = gf
		goto dq
	}
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gU < gT {
		eu = gT
		goto ae
	}
	gV = gU
dq:
	gW = 1
	if gV == 0 {
		dE = s
		a3 = gW
		dF = K
		dG = O
		goto aZ
	}
	gX = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[10])))
	dK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[22])))
	nX = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dK, nX)
	a = m.M
	if bq == 0 {
		goto dr
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gY {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gY + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ay = bq
	goto a3
dn:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if gP < gO {
		ev = gO
		goto ad
	}
	gQ = gP
	goto do
dp:
	ad = s
	a6 = K + 4
	goto m
dr:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto bc
	}
	nY = m.G15
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, gZ, nZ)
	a = m.M
	if n0 != 0 {
		goto dt
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g0
	bF = s
	bG = g0
	bH = 264
	goto d
bc:
	dL = Fn959(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dL
	if dL != 0 {
		ay = dL
		goto a3
	}
	er = s
	es = 0
	et = 264
	goto af
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c9:
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < g3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = g3 + 1
du:
	g4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < g4 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = g4 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g5 {
		goto bd
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g6
	if g6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bd:
	br = cu
	g7 = b + 96
	a5 = dM
	g8 = 2
	goto da
db:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if hf < he {
		eu = he
		goto ae
	}
	hg = hf
	goto dc
c8:
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hm
	if hm != 0 {
		ad = O
		a6 = dO
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ad = O
	a6 = dO
	goto m
cY:
	oa = m.Env.PyObject_GetAttr(m, K, hn)
	a = m.M
	ae = oa
	goto cZ
c0:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if hp <= hq {
		hr = hq
		goto c1
	}
	bF = ad
	bG = hp
	bH = 271
	goto d
n:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	if R == hz {
		goto al
	}
	hA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hA {
		goto al
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hB
	if hB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hD {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hD + 1
dw:
	om = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[23])))
	on = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if hF == 0 {
		goto dx
	}
	oo = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, c, hE)
	a = m.M
	al = oo
dy:
	if al != 0 {
		goto dz
	}
	dQ = 0
	cR = dQ
	cS = dQ
	cT = 273
	cU = dQ
	cV = ct
	goto l
c2:
	if af == 0 {
		goto k
	}
	goto n
c3:
	oi = m.Env.PyObject_GetAttr(m, K, hu)
	a = m.M
	aH = oi
	goto c4
c5:
	hx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hx {
		goto n
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hy
	if hy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto n
dx:
	op = m.Env.PyObject_GetAttr(m, c, hE)
	a = m.M
	al = op
	goto dy
dz:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		hG = 0
		cR = al
		cS = hG
		cT = 273
		cU = hG
		cV = ct
		goto l
	}
	oq = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[24])))
	or = *(*int32)(unsafe.Add(a, uint32(a6)))
	hI = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if hI == 0 {
		goto dA
	}
	os = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, K, hH)
	a = m.M
	aI = os
dB:
	if aI != 0 {
		goto dC
	}
	hK = 0
	hL = ct
dD:
	cR = al
	cS = hK
	cT = 273
	cU = ag
	cV = hL
	goto l
dA:
	ot = m.Env.PyObject_GetAttr(m, K, hH)
	a = m.M
	aI = ot
	goto dB
dE:
	hM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hM {
		goto be
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hN
	if hN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	ox = m.G5
	if af != ox {
		goto dF
	}
	oy = m.G1
	oz = m.G13
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	m.Env.PyErr_SetString(m, oA, oy+48097)
	a = m.M
	oB = m.G5
	hO = 0
	ew = ad
	ex = al
	ey = hO
	ez = 273
	eA = hO
	eB = ag
	eC = c
	eD = oB
	goto ac
dC:
	hJ = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[24])))
	ow = m.Env.PyDict_SetItem(m, ag, ov, aI)
	a = m.M
	if hJ <= ow {
		goto dE
	}
	hK = aI
	hL = hJ
	goto dD
dF:
	dR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	oD = m.G22
	if dR == oD {
		goto bf
	}
	if oC&536870912 != 0 {
		goto bf
	}
	oE = m.G22
	oF = m.Env.PyType_IsSubtype(m, dR, oE)
	a = m.M
	if oF == 0 {
		goto dG
	}
bf:
	oG = Fn1130(m, ag, af)
	a = m.M
	hP = oG
dH:
	hQ = 0
	if hQ <= hP {
		goto dI
	}
	cR = al
	cS = hQ
	cT = 273
	cU = 0
	cV = ag
	goto l
dG:
	oH = Fn1131(m, ag, af)
	a = m.M
	hP = oH
	goto dH
dI:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oJ = m.G28
	if oI != oJ {
		aJ = c
		cv = -2147483646
		cw = bh
		goto am
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hR {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hR + 1
dJ:
	hS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hS {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS + 1
dK:
	dT = 3
	dU = b + 96
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		aJ = bs
		cv = dT
		cw = dU
		goto am
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hU
	if hU != 0 {
		aJ = bs
		cv = dT
		cw = dU
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = bs
	cv = dT
	cw = dU
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	oK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oK
	oL = m.Env.PyObject_VectorcallDict(m, aJ, cw, cv, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oL
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cx == 0 {
		goto an
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hX {
		goto bg
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hY
	if hY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bg:
	hZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hZ {
		goto bh
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h0
	if h0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bh:
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h1 {
		goto bi
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h2
	if h2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bi:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h3 != 0 {
		goto dL
	}
	h5 = 0
dM:
	cy = 0
	jR = cy
	jS = h5
	jT = 272
	jU = cy
	jV = cy
	jW = cy
	goto aY
dN:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	h6 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < h6 {
		goto bj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = h7
	if h7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gg = ad
	R = af
	gh = a3
	gi = K
	gj = O
	goto cT
dL:
	h4 = 0
	oM = m.Env.PyDict_SetItem(m, i, ad, h3)
	a = m.M
	if h4 <= oM {
		goto dN
	}
	h5 = h4
	goto dM
cC:
	oQ = m.Env.PyObject_GetAttr(m, aW, h8)
	a = m.M
	aK = oQ
	goto cD
ao:
	jQ = 0
	u = t
	k = ek
	l = el
	n = em
	v = f
	w = e
	x = en
	o = eo
	p = ep
	q = eq
	y = jQ
	z = jQ
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
j:
	bE = 0
	ek = bE
	el = bE
	em = cP
	en = cQ
	eo = bE
	ep = bE
	eq = bE
	goto ao
cE:
	oU = m.Env.PyObject_GetAttr(m, h, ib)
	a = m.M
	aL = oU
	goto cF
ab:
	cO = 0
	ek = cO
	el = eh
	em = ei
	en = ej
	eo = cO
	ep = cO
	eq = cO
	goto ao
cG:
	ii = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ii {
		ij = ii
		goto cH
	}
	cP = dX
	cQ = 279
	goto j
b:
	Fn926(m, bg)
	a = m.M
	jP = 0
	u = t
	k = bc
	l = bd
	n = az
	v = f
	w = e
	x = 286
	o = jP
	p = be
	q = bf
	y = jP
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cI:
	il = 0
	if base.B2i32(aK != aL)&base.B2i32(cz == il) != 0 {
		bA = ik
		bB = il
		goto aT
	}
	oW = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[25])))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	in = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if in == 0 {
		goto dO
	}
	oY = m.T0[in].(func(*base.Module, int32, int32) int32)(m, c, im)
	a = m.M
	cA = oY
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	io = 283
	dY = 0
	if cA == dY {
		cP = dY
		cQ = io
		goto j
	}
	aM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aM == 0 {
		cP = dY
		cQ = io
		goto j
	}
	o0 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[26])))
	ip = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ip {
		iq = dZ
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ip + 1
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[26])))
	iq = o2
dQ:
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = iq
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ir
	o3 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[14])))
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	it = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if it == ir {
		goto dR
	}
	o5 = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, is)
	a = m.M
	cB = o5
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	iu = 284
	cC = 0
	if cB == cC {
		eh = aM
		ei = cC
		ej = iu
		goto ab
	}
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt == 0 {
		eh = aM
		ei = cC
		ej = iu
		goto ab
	}
	o7 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[27])))
	iv = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iv {
		iw = d0
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iv + 1
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[27])))
	iw = o9
dT:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = iw
	am = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	if am != 0 {
		goto dU
	}
	d1 = 0
	ek = d1
	el = aM
	em = cC
	en = 282
	eo = d1
	ep = d1
	eq = bt
	goto ao
dO:
	oZ = m.Env.PyObject_GetAttr(m, c, im)
	a = m.M
	cA = oZ
	goto dP
dR:
	o6 = m.Env.PyObject_GetAttr(m, c, is)
	a = m.M
	cB = o6
	goto dS
dU:
	ix = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(ix)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ix))) = aM
	az = 0
	iy = m.Env.PyList_New(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iy
	if iy == az {
		bc = az
		bd = az
		be = az
		bf = az
		bg = az
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pa = m.G20
	if iz == pa {
		goto dV
	}
	pb = m.G21
	if iz != pb {
		goto dW
	}
dV:
	iA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iA {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iA + 1
dX:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iB
	d2 = iB
	X = g
dY:
	aN = 0
dZ:
	if d2 != 0 {
		goto d0
	}
	pd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pe = m.G20
	iD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if pd != pe {
		goto d1
	}
	if iD <= bv {
		goto o
	}
	pf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(pf+bv<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iE < 1073741824 {
		d5 = d3
		iG = iE
		goto bk
	}
	d6 = d3
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv + 1
	ao = d6
d2:
	if aN == 0 {
		goto ap
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jg {
		goto ap
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jh
	if jh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ap:
	py = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[28])))
	pz = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if jj == 0 {
		goto d3
	}
	pA = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, ao, ji)
	a = m.M
	cJ = pA
d4:
	if cJ != 0 {
		goto d5
	}
	jk = 0
	jq = jk
	jr = jk
d6:
	bc = jq
	bd = 0
	be = jr
	bf = X
	bg = ao
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	a7 = 0
	cD = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if cD == a7 {
		bc = a7
		bd = a7
		be = a7
		bf = a7
		bg = a7
		goto b
	}
	bu = 0
	pc = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pc)+112))
	if iC == bu {
		bc = bu
		bd = bu
		be = bu
		bf = cD
		bg = bu
		goto b
	}
	d2 = iC
	X = cD
	goto dY
d7:
	jq = at
	jr = 0
	goto d6
o:
	iJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iJ {
		goto bm
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iK
	if iK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bm:
	Fn926(m, aN)
	a = m.M
	iL = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pj = m.Env.PyObject_RichCompare(m, cE, am, int32(2))
	a = m.M
	iM = Fn1111(m, pj)
	a = m.M
	if iL <= iM {
		goto d8
	}
	je = iL
	jf = 286
d9:
	a8 = 0
	u = t
	k = a8
	l = a8
	n = je
	v = f
	w = e
	x = jf
	o = a8
	p = a8
	q = a8
	y = a8
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
d0:
	iH = m.T0[d2].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if iH != 0 {
		ao = iH
		goto d2
	}
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto o
	}
	pg = m.G37
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = Fn981(m, iI, ph)
	a = m.M
	if pi != 0 {
		goto ea
	}
	d7 = 0
	bc = d7
	bd = d7
	be = d7
	bf = X
	bg = aN
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(d5))) = iG + 1
	d6 = d5
	goto bl
d1:
	if iD <= bv {
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(X+16+bv<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iF {
		d6 = d4
		goto bl
	}
	d5 = d4
	iG = iF
	goto bk
ea:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
d8:
	iN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iN {
		goto bn
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iO
	if iO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bn:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iP
	if iM == iP {
		goto eb
	}
	pk = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[29])))
	iQ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < iQ {
		bw = d8
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = iQ + 1
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[29])))
	bw = pm
bo:
	cG = 0
	iT = m.Env.PySequence_Contains(m, b4, bw)
	a = m.M
	if cG <= iT {
		goto ec
	}
	jb = bw
	jc = cG
	jd = 0
ed:
	cI = 0
	u = t
	k = cI
	l = cI
	n = jc
	v = f
	w = e
	x = 294
	o = jd
	p = cI
	q = cI
	y = jb
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
eb:
	pn = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[28])))
	po = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if iS == 0 {
		goto ee
	}
	pp = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, d, iR)
	a = m.M
	cF = pp
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if cF != 0 {
		goto eg
	}
	je = 0
	jf = 291
	goto d9
ee:
	pq = m.Env.PyObject_GetAttr(m, d, iR)
	a = m.M
	cF = pq
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bw = cF
	goto bo
ec:
	an = bw
	iU = iT
eh:
	if iU != 1 {
		goto ei
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[30])))
	bx = m.Env.PyNumber_InPlaceAdd(m, an, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	if bx != 0 {
		goto ej
	}
	i9 = cG
	ja = 295
ek:
	by = 0
	u = t
	k = by
	l = by
	n = i9
	v = f
	w = e
	x = ja
	o = by
	p = by
	q = by
	y = an
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
ei:
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	pt = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[31])))
	if aO == 0 {
		i5 = d
		goto em
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iZ {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = iZ + 1
en:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[32])))
	pw = m.Env.PyObject_VectorcallMethod(m, pv, b+96, int32(-2147483647), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pw
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto bp
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i1
	if i1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bq:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if i4 != 0 {
		goto eo
	}
	i5 = 0
em:
	cH = 0
	u = t
	k = cH
	l = cH
	n = cG
	v = f
	w = e
	x = 296
	o = cH
	p = cH
	q = i5
	y = an
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
ep:
	jb = bx
	jc = 0
	jd = d9
	goto ed
ej:
	iV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iV {
		goto br
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iW
	if iW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9
	iX = m.Env.PySequence_Contains(m, b4, bx)
	a = m.M
	if d9 <= iX {
		an = bx
		iU = iX
		goto eh
	}
	goto ep
eo:
	i6 = 0
	px = m.Env.PyDict_SetItem(m, i, an, i4)
	a = m.M
	if !(i6 <= px) {
		i9 = i6
		ja = 296
		goto ek
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+140))
	i7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < i7 {
		goto bs
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = i8
	if i8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bA = an
	bB = am
	goto aT
d3:
	pB = m.Env.PyObject_GetAttr(m, ao, ji)
	a = m.M
	cJ = pB
	goto d4
d5:
	pC = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[13])))
	pD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if jm == 0 {
		goto eq
	}
	pE = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, ao, jl)
	a = m.M
	cK = pE
er:
	if cK != 0 {
		goto es
	}
	jn = 0
et:
	bc = 0
	bd = cJ
	be = jn
	bf = X
	bg = ao
	goto b
eq:
	pF = m.Env.PyObject_GetAttr(m, ao, jl)
	a = m.M
	cK = pF
	goto er
eu:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cJ
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pG = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if pG <= eb {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = eb + 1
	pH = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(pH+eb<<2))) = at
	cL = 0
aq:
	if cL == 0 {
		aN = ao
		goto dZ
	}
	goto d7
es:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at != 0 {
		goto eu
	}
	jn = cK
	goto et
ev:
	ec = m.Env.PyList_Append(m, bz, at)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		cL = ec
		goto aq
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		cL = ec
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cL = ec
	goto aq
ew:
	jy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jy {
		goto bt
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jz
	if jz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bt:
	pI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pJ = m.G28
	if pI == pJ {
		goto ex
	}
	bb = 0
	cM = -2147483648
	aA = e
	cN = bh
ar:
	pK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	pL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[33])))
	if aP == 0 {
		jM = bb
		jN = ba
		jO = aA
		goto ey
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = jE + 1
ez:
	pM = m.Env.PyObject_Vectorcall(m, aA, cN, cM, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pM
	Fn926(m, bb)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jF {
		goto bu
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jG
	if jG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bu:
	jH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jH {
		goto bv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jI
	if jI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bv:
	jJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jJ {
		goto bw
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jK
	if jK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bw:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jL != 0 {
		goto eA
	}
	ef = 0
	jM = ef
	jN = ef
	jO = ef
ey:
	eg = 0
	u = t
	k = jM
	l = jN
	n = eg
	v = f
	w = e
	x = jt
	o = eg
	p = eg
	q = jO
	y = bA
	z = bB
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cK:
	ba = m.Env.PySequence_List(m, a9)
	a = m.M
	if ba != 0 {
		goto ew
	}
	jv = 0
	jw = a9
	goto cL
ex:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jA {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jA + 1
eB:
	jB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jB {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = jB + 1
eC:
	ed = 1
	ee = b + 96
	jC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jC {
		bb = bD
		cM = ed
		aA = bC
		cN = ee
		goto ar
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jD
	if jD != 0 {
		bb = bD
		cM = ed
		aA = bC
		cN = ee
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bb = bD
	cM = ed
	aA = bC
	cN = ee
	goto ar
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bK = jL
	bL = t
	bM = f
	bN = e
	bO = bA
	bP = bB
	bQ = S
	bR = T
	bS = U
	bT = V
	bU = W
	bV = d
	bW = i
	bX = g
	bY = h
	bZ = c
	goto bG
cp:
	pQ = m.Env.PyObject_GetAttr(m, j, kC)
	a = m.M
	aR = pQ
	goto cq
cr:
	pU = m.Env.PyObject_GetAttr(m, j, kE)
	a = m.M
	aS = pU
	goto cs
ct:
	pV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[28])))
	pW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if kO == 0 {
		goto eD
	}
	pX = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, j, kN)
	a = m.M
	aT = pX
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	if aT == 0 {
		kS = eE
		goto bx
	}
	kP = 0
	pZ = m.Env.PyDict_SetItem(m, i, aT, j)
	a = m.M
	if pZ < kP {
		kS = kP
		goto bx
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kQ {
		goto by
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kR
	if kR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	t = j
	goto cl
eD:
	pY = m.Env.PyObject_GetAttr(m, j, kN)
	a = m.M
	aT = pY
	goto eE
bx:
	goto cy
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c8, km, b, c9, da, db, eq, dc, er, dd, es, kn, et, ko, eu, kp int32
	var ev, kq, ew, bD, ex, kr, ey, ks, ez, bE, eA, kt, bF, eB, bG, ku int32
	var de, kv, bH, eC, df, dg, eD, dh, eE, kw, eF, kx, eG, eH, ky, eI int32
	var kz, kA, kB, bI, eJ, kC, aX, kD, eK, eL, kE, kF, kG, q, i, c int32
	var z, di, eM, eN, eO, kH, eP, kI, eQ, kJ, kK, d, ay, eR, kL, kM int32
	var eS, kN, dj, kO, aY, eT, eU, kP, kQ, kR, eV, kS, dk, kT, bJ, kU int32
	var dl, ab, kV, eW, dm, eX, dn, eY, kW, az, A, B, eZ, e0, kX, do int32
	var kY, aZ, e1, e2, kZ, k0, k1, dp, H, k2, k3, bK, bL, e3, e4, e5 int32
	var e6, a0, aA, e7, e8, k, e9, fa, fb, fc, k4, k5, k6, fd, fe, ff int32
	var k7, dq, bM, fg, ac, k8, fh, k9, fi, la, fj, fk, fl, fm, fn, fo int32
	var fp, bN, fq, fr, I, bO, fs, ft, dr, fu, lb, bP, ad, J, lc, fv int32
	var ld, le, lf, lg, lh, ds, fw, fx, dt, li, fy, du, fz, lj, lk, dv int32
	var fA, ll, lm, ln, lo, lp, lq, bQ, fB, fC, fD, lr, dw, bR, ls, lt int32
	var lu, fE, aB, lv, lw, a1, fF, fG, fH, lx, ly, a2, fI, fJ, bS, a3 int32
	var lz, fK, fL, ae, af, aC, aD, aE, fM, bT, fN, fO, fP, fQ, lA, fR int32
	var fS, lB, fT, lC, lD, lE, bU, lF, lG, lH, lI, aF, bV, aG, fU, fV int32
	var bW, fW, e, fX, bX, lJ, lK, lL, lM, aH, bY, aI, fY, fZ, r, dx int32
	var f0, lN, lO, lP, lQ, dy, lR, lS, f1, lT, lU, g, f2, f3, f4, lV int32
	var a4, lW, f5, lX, lY, lZ, l4, l5, dz, f6, bZ, l6, l7, l8, l9, aJ int32
	var b0, aK, f7, f8, f9, ga, ma, dA, mb, a5, gb, gc, mc, md, me, gd int32
	var dB, K, mf, mg, b1, b2, ge, gf, gg, gh, aL, gi, gj, a6, v, gk int32
	var gl, dC, gm, gn, gp, gq, mh, mi, mj, mk, gr, gs, gt, gu, gv, b3 int32
	var ml, mm, mn, mo, aM, b4, aN, gw, gx, gy, mp, dD, mq, a7, gz, gA int32
	var mr, ms, mt, gB, dE, f, gC, gD, gE, gF, mu, dF, mv, a8, gG, gH int32
	var mw, mx, my, gI, C, mz, mA, b5, dG, gJ, gK, gL, gM, gN, gO, gP int32
	var a9, mB, mC, b6, gQ, gR, b7, gS, gT, dH, w, gU, mD, mE, gV, gW int32
	var gX, b8, mF, gY, dI, mG, dJ, b9, ca, cb, gZ, h, cc, ba, g0, ag int32
	var s, mH, mI, g1, mJ, dK, g2, dL, g3, g4, dM, cd, dN, g5, mK, mL int32
	var mM, g6, g7, g8, g9, mN, ha, ce, hb, dO, hc, aO, hd, he, hf, hg int32
	var hh, mO, mP, bb, bc, hi, hj, dP, dQ, hk, hl, L, cf, ah, cg, hm int32
	var aP, hn, ho, hp, hq, ch, aQ, hr, hs, bd, ht, mQ, mR, mS, aR, be int32
	var hu, hv, dR, dS, hw, hx, ai, ci, cj, ck, mT, mU, mV, cl, hy, hz int32
	var hA, hB, hC, hD, hE, hF, dT, aj, hG, hH, hI, hJ, mW, mX, mY, mZ int32
	var D, hK, hL, bf, m0, dU, m1, dV, hM, hN, cm, hO, hP, ak, al, am int32
	var an, ao, dW, hQ, hR, cn, co, cp, aS, bg, x, y, hS, hT, hU, cq int32
	var aT, bh, bi, l, n, o, dX, hV, hW, hX, hY, hZ, h0, h1, dY, N int32
	var O, P, Q, R, S, T, U, V, W, ap, cr, h2, m2, h3, m3, dZ int32
	var m4, bj, h4, h5, m5, m6, m7, h6, m8, d0, m9, X, na, nb, cs, d1 int32
	var h7, h8, h9, ia, aU, ib, ic, bk, nc, j, id, ie, ig, ih, bl, nd int32
	var ii, ne, nf, ij, ik, il, ct, ng, nh, im, ni, nj, d2, cu, cv, cw int32
	var in, cx, cy, bm, io, E, aq, t, nk, nl, ip, nm, d3, iq, d4, ir int32
	var is, d5, d6, it, iu, nn, no, np, iv, iw, d7, ix, iy, nq, iz, nr int32
	var ns, cz, iA, cA, iB, iC, iD, iE, nt, nu, bn, bo, iF, iG, d8, d9 int32
	var iH, iI, ar, Y, cB, cC, iJ, u, iK, iL, iM, iN, ea, F, iO, nv int32
	var nw, nx, ny, nz, nA, nB, Z, iP, iQ, iR, iS, as, nC, nD, cD, eb int32
	var iT, iU, iV, iW, bp, iX, aV, iY, aa, iZ, i0, i1, i2, i3, i4, cE int32
	var i5, i6, i7, i8, nE, nF, nG, nH, G, i9, ja, bq, nI, ec, nJ, nK int32
	var jb, jc, nL, jd, je, ed, ee, br, bs, bt, bu, jf, nM, ef, jg, nN int32
	var nO, eg, eh, ei, jh, cF, cG, cH, cI, cJ, cK, cL, cM, ji, jj, jk int32
	var jl, jm, jn, jo, bv, bw, bx, by, jp, jq, bz, jr, js, jt, ju, cN int32
	var jv, jw, jx, jy, jz, jA, cO, jB, jC, cP, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, ej, ek, el, em, en, eo, cQ, cR, cS, cT, cU, cV, cW int32
	var jM, jN, p, at, aW, au, av, aw, ax, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, cX, jY, jZ, cY, j0, j1, cZ, j2, j3, c0, j4, j5, c1 int32
	var j6, j7, j8, c2, nP, nQ, nR, c3, j9, ka, c4, kb, kc, c5, kd, ke int32
	var c6, kf, kg, c7, kh, ki, kj, bA, bB int32
	var kk, nS, nT, nU int64
	var ep, nV, kl, bC, nW, nX, nY, nZ float64
	_, _, _ = kD, kG, nR
	c8 = 0
	km = m.G0
	b = km - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	kk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kk
	c9 = m.G1
	nS = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nU
	if l3 == c8 {
		goto av
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if da < 0 {
		goto t
	}
	if da == 0 {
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
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 17730
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 18628
	kD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bB
	}
	eK = aX + 4318
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	if l2 < 2 {
		goto bD
	}
	eL = 3
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	kE = m.G13
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, aX+88888, b)
	a = m.M
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c4 == 0 {
		goto u
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kb {
		goto u
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kc
	if kc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
u:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c5 == 0 {
		goto v
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kd {
		goto v
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ke
	if ke != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c6 == 0 {
		goto w
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kf {
		goto w
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kg
	if kg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
w:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c7 == 0 {
		goto x
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kh {
		goto x
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ki
	if ki != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
x:
	kj = m.G1
	Fn2755(m, kj+17716, 460, kj+1948)
	a = m.M
	bA = b
	bB = 0
j:
	m.G0 = bA + 128
	return bB
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c3 == 0 {
		goto i
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j9 {
		goto i
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ka
	if ka != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto i
az:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2 + 17730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2 + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2 + 18628
	nP = m.G13
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, c2+88888, b+32)
	a = m.M
	goto t
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eN + 1
bF:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eO + 1
bG:
	kH = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[37])))
	kI = *(*int32)(unsafe.Add(a, uint32(di)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if eQ == 0 {
		goto bH
	}
	kJ = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, di, eP)
	a = m.M
	d = kJ
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ay = 0
	if d != 0 {
		goto bJ
	}
	l = ay
	n = i
	o = 467
a:
	dX = 0
	hV = l
	hW = dX
	hX = dX
	hY = n
	hZ = c
	h0 = dX
	h1 = o
bK:
	dY = 0
	N = hV
	O = dY
	P = hW
	Q = hX
	R = hY
	S = hZ
	T = h0
	U = h1
	V = dY
	W = dY
c:
	bv = N
	bw = O
	bx = P
	by = Q
	jp = R
	jq = S
	bz = T
	jr = U
	js = 0
	jt = V
	ju = W
bL:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cN == 0 {
		goto y
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jv {
		goto y
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jw
	if jw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
y:
	if bw == 0 {
		goto z
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jx {
		goto z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jy
	if jy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
z:
	if bz == 0 {
		goto A
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jz {
		goto A
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jA
	if jA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cO == 0 {
		goto B
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jB {
		goto B
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jC
	if jC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
B:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cP == 0 {
		goto C
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jD {
		goto C
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jE
	if jE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
C:
	if by == 0 {
		goto D
	}
	jF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jF {
		goto D
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jG
	if jG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
D:
	if bx == 0 {
		goto E
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jH {
		goto E
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jI
	if jI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	jL = m.G1
	Fn2755(m, jL+17716, jr, jL+1948)
	a = m.M
	ej = 0
	ek = jp
	el = jq
	em = js
	en = jt
	eo = ju
bM:
	if d == 0 {
		p = b
		at = ej
		aW = ek
		au = el
		av = em
		aw = en
		ax = eo
		goto G
	}
	cQ = b
	cR = ej
	cS = ek
	cT = el
	cU = em
	cV = en
	cW = eo
bN:
	jM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jM {
		p = cQ
		at = cR
		aW = cS
		au = cT
		av = cU
		aw = cV
		ax = cW
		goto G
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jN
	if jN != 0 {
		p = cQ
		at = cR
		aW = cS
		au = cT
		av = cU
		aw = cV
		ax = cW
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = cQ
	at = cR
	aW = cS
	au = cT
	av = cU
	aw = cV
	ax = cW
G:
	if av == 0 {
		goto H
	}
	jO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jO {
		goto H
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jP
	if jP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	if ax == 0 {
		goto I
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jQ {
		goto I
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jR
	if jR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
I:
	if aw == 0 {
		goto J
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jS {
		goto J
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jT
	if jT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	jU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jU {
		goto aA
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jV
	if jV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aA:
	if au == 0 {
		goto K
	}
	jW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jW {
		goto K
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jX
	if jX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if cX == 0 {
		goto L
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jY {
		goto L
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jZ
	if jZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
L:
	cY = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if cY == 0 {
		goto M
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < j0 {
		goto M
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = j1
	if j1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if cZ == 0 {
		goto N
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < j2 {
		goto N
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = j3
	if j3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if c0 == 0 {
		goto O
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < j4 {
		goto O
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = j5
	if j5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if c1 == 0 {
		bA = p
		bB = at
		goto j
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < j6 {
		bA = p
		bB = at
		goto j
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = j7
	if j7 != 0 {
		bA = p
		bB = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	bA = p
	bB = at
	goto j
av:
	switch l2 + -2 {
	case 0:
		df = c8
		goto aB
	case 1:
		goto bO
	default:
		goto bA
	}
aw:
	kn = m.G1
	et = 0
	ko = Fn2840(m, l3, l1+l2<<2, b+64, b+96, l2, da, kn+17730, et)
	a = m.M
	if ko < et {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eu != 0 {
		bD = eu
		goto bP
	}
	kp = m.G5
	ev = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < ev {
		goto bQ
	}
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(kq))) = ev + 1
bQ:
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	bD = ew
bP:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ex != 0 {
		bE = ex
		goto bR
	}
	kr = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < ey {
		goto bS
	}
	ks = m.G5
	*(*int32)(unsafe.Add(a, uint32(ks))) = ey + 1
bS:
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ez
	bE = ez
bR:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eA != 0 {
		bG = eA
		goto bT
	}
	kt = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[38])))
	eB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eB + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = bF
bT:
	if 1 < uint32(l2) {
		q = bD
		i = bE
		c = bG
		goto k
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ku == 0 {
		j8 = l2
		goto az
	}
	de = l2 + 1
	if de == 2 {
		q = bD
		i = bE
		c = bG
		goto k
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b+96+de<<2)))
	if kv == 0 {
		j8 = de
		goto az
	}
	q = bD
	i = bE
	c = bG
	goto k
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < es {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = es + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	goto aw
ay:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	er = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < er {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = er + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	goto ax
bz:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eq {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eq + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	goto ay
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < eD {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = eD + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < eE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = eE + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	if df != 0 {
		eH = df
		goto b0
	}
	kw = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < eF {
		goto b1
	}
	kx = m.G5
	*(*int32)(unsafe.Add(a, uint32(kx))) = eF + 1
b1:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eG
	eH = eG
b0:
	ky = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < eI {
		goto b2
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = eI + 1
b2:
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kA
	kB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[38])))
	eJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eJ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eJ + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	kC = m.G5
	q = eH
	i = kC
	c = bI
	goto k
bO:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eC + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	df = bH
	goto aB
bB:
	eK = aX + 5029
	goto bC
bD:
	eL = 2
	goto bE
bH:
	kK = m.Env.PyObject_GetAttr(m, di, eP)
	a = m.M
	d = kK
	goto bI
P:
	cr = 0
	h2 = m.Env.PyList_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h2
	m2 = m.G5
	if h2 == cr {
		cK = cr
		cL = m2
		goto l
	}
	h3 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[39])))
	dZ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[40])))
	m4 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, m3, dZ, m4)
	a = m.M
	if bj == 0 {
		goto b5
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h4 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = h4 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	X = bj
b7:
	na = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nb = m.G28
	if na == nb {
		goto b8
	}
	aU = 0
	ib = b + 68
	ic = -2147483646
	bk = X
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	nc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	j = Fn2741(m, bk, ib, ic)
	a = m.M
	if aU == 0 {
		goto Q
	}
	id = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < id {
		goto Q
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ie
	if ie != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	ig = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ig {
		goto aC
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ih
	if ih != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aC:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	nd = m.G5
	if j == bl {
		cK = bl
		cL = nd
		goto l
	}
	ii = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ne = m.G20
	if ii == ne {
		goto ca
	}
	nf = m.G21
	if ii != nf {
		goto cb
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	ij = *(*int32)(unsafe.Add(a, uint32(j)))
	if ij <= 1073741823 {
		goto cc
	}
	cx = j
	cy = 0
	bm = 0
R:
	io = b + 68
	E = cx
	aq = cy
	t = 0
cd:
	if bm != 0 {
		goto ce
	}
	nk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nl = m.G20
	ip = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if nk != nl {
		goto cf
	}
	if ip <= aq {
		goto m
	}
	nm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(nm+aq<<2)))
	iq = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iq < 1073741824 {
		is = iq
		d5 = d3
		goto aD
	}
	d6 = d3
aE:
	iA = aq + 1
	cA = d6
cg:
	if t == 0 {
		goto S
	}
	iB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iB {
		goto S
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iC
	if iC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	iD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iD {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = iD + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iE {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iE + 1
ci:
	nt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nu = m.G28
	if nt == nu {
		goto cj
	}
	ar = d
	Y = 0
	cB = io
	cC = -2147483648
T:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	u = Fn2741(m, ar, cB, cC)
	a = m.M
	if Y == iJ {
		goto U
	}
	iK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iK {
		goto U
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iL
	if iL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	iM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iM {
		goto aF
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iN
	if iN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	ea = 0
	if u != 0 {
		goto ck
	}
	ed = ea
	ee = 0
aG:
	br = 0
	bs = ed
	bt = ee
	bu = cA
aH:
	jf = *(*int32)(unsafe.Add(a, uint32(bu)))
	nM = m.G5
	ef = 0
	if 1073741823 < jf {
		cF = br
		cG = bs
		cH = ef
		cI = bt
		cJ = nM
		goto V
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jg
	nN = m.G5
	if jg != 0 {
		cF = br
		cG = bs
		cH = ef
		cI = bt
		cJ = nN
		goto V
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	nO = m.G5
	cF = br
	cG = bs
	cH = ef
	cI = bt
	cJ = nO
V:
	ji = cF
	jj = cG
	jk = cH
	jl = cI
	jm = cJ
	jn = 0
cl:
	jo = 0
	bv = ji
	bw = jj
	bx = jk
	by = jl
	jp = jm
	jq = c
	bz = jn
	jr = 473
	js = ap
	jt = jo
	ju = jo
	goto bL
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eR = m.Env.PyObject_Size(m, z)
	a = m.M
	if eR == -1 {
		l = ay
		n = i
		o = 468
		goto a
	}
	ep = base.F64_convert_i32_s(eR)
	kL = m.G5
	if i != kL {
		goto cm
	}
	kM = m.G5
	if q != kM {
		goto cn
	}
	eS = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[39])))
	dj = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[41])))
	kO = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kN, dj, kO)
	a = m.M
	if aY == 0 {
		goto co
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eT {
		ap = aY
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eT + 1
	ap = aY
	goto P
e:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	l = aT
	n = bh
	o = bi
	goto a
f:
	fX = m.Env.PyObject_Size(m, e)
	a = m.M
	if fX != -1 {
		goto cp
	}
	l = ay
	n = e
	o = 485
	goto a
n:
	fW = 0
	hV = fR
	hW = fW
	hX = fW
	hY = bW
	hZ = aC
	h0 = aD
	h1 = aE
	goto bK
cm:
	lE = m.G5
	if q == lE {
		e = i
		goto f
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lG
	lH = m.G13
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	aF = Fn2741(m, lI, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bV = 484
	if aF == bU {
		l = bU
		n = i
		o = bV
		goto a
	}
	aG = 0
	Fn2788(m, aF, aG, aG, aG)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fU {
		aT = aG
		bh = i
		bi = bV
		goto e
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fV
	if fV != 0 {
		aT = aG
		bh = i
		bi = bV
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aT = aG
	bh = i
	bi = bV
	goto e
cn:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	dl = kU
cq:
	ab = *(*int32)(unsafe.Add(a, uint32(dl)))
	if ab == 0 {
		goto cr
	}
	kV = m.G5
	if ab != kV {
		goto cs
	}
cr:
	eW = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if eW != 0 {
		dl = eW
		goto cq
	}
	dm = 0
	az = dm
	A = dm
	B = dm
ct:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[39])))
	do = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[43])))
	kY = *(*int32)(unsafe.Add(a, uint32(do)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kX, do, kY)
	a = m.M
	if aZ == eZ {
		goto cu
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e1 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	H = aZ
cw:
	k2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k3 = m.G28
	if k2 == k3 {
		goto cx
	}
	a0 = H
	aA = 0
	e7 = b + 68
	e8 = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	k = Fn2741(m, a0, e7, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if aA == 0 {
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e9 {
		goto W
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fa
	if fa != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fb {
		goto aI
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fc
	if fc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aI:
	if k == 0 {
		goto o
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k5 = m.G20
	if k4 != k5 {
		goto aJ
	}
	k6 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, k)
	a = m.M
	if k6 == 0 {
		goto aJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	if fd <= 1073741823 {
		goto cz
	}
	ac = k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	k8 = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fh {
		goto aK
	}
	k9 = m.G5
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = fi
	if fi != 0 {
		goto aK
	}
	la = m.G5
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
aK:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fj
	if B == fj {
		goto Y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fk {
		goto Y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fl
	if fl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if az == 0 {
		goto Z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	if A == 0 {
		e = ac
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fo {
		e = ac
		goto f
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fp
	if fp != 0 {
		e = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = ac
	goto f
co:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aL
	}
	kP = m.G15
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_GivenExceptionMatches(m, eU, kQ)
	a = m.M
	if kR != 0 {
		goto cA
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eV
	kS = m.G5
	l = eV
	n = kS
	o = 471
	goto a
aL:
	dk = Fn2758(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	kT = m.G5
	if dk != 0 {
		ap = dk
		goto P
	}
	l = ay
	n = kT
	o = 471
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cs:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eX + 1
cB:
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < eY {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = eY + 1
cC:
	kW = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	az = ab
	A = kW
	B = dn
	goto ct
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bN == 0 {
		goto aa
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fq {
		goto aa
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fr
	if fr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aa:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO == I {
		goto ab
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fs {
		goto ab
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ft
	if ft != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dr
	fu = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	lb = m.G13
	bP = 475
	if fu == dr {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	J = *(*int32)(unsafe.Add(a, uint32(lb)))
	if ad == J {
		goto ac
	}
	lc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(lc)+84))
	if fv&67108864 == 0 {
		goto cD
	}
	ld = Fn2849(m, ad, J)
	a = m.M
	dv = ld
aM:
	if dv == 0 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
ac:
	fA = m.G1
	Fn2755(m, fA+17716, 475, fA+1948)
	a = m.M
	Fn2850(m, bJ, b+116, b+124, b+120)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+87)))
	if lm&1 != 0 {
		goto cE
	}
	ln = m.Env.PyThreadState_Get(m)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2778(m, ln, lo, lp, lq)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	aC = c
	aD = bQ
	aE = 478
g:
	fM = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = az
	if bT == 0 {
		goto ad
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fN {
		goto ad
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO
	if fO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ad:
	if B == 0 {
		goto ae
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	lA = m.G5
	fR = 0
	if A == fR {
		bW = lA
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	lB = m.G5
	if 1073741823 < fS {
		bW = lB
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	lC = m.G5
	if fT != 0 {
		bW = lC
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	lD = m.G5
	bW = lD
	goto n
cu:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cF
	}
	kZ = m.G15
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, e2, k0)
	a = m.M
	if k1 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	dp = Fn2758(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	if dp == 0 {
		goto o
	}
	H = dp
	goto cw
cx:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e3 + 1
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e5 {
		goto aN
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e6
	if e6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aN:
	a0 = bL
	aA = bK
	e7 = b + 64
	e8 = 2
	goto cy
aO:
	if 1073741823 < dq {
		ac = bM
		goto X
	}
	fg = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		ac = bM
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ac = bM
	goto X
aJ:
	ff = m.Env.PySequence_List(m, k)
	a = m.M
	if ff == 0 {
		goto o
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(k)))
	dq = k7
	bM = ff
	goto aO
cz:
	fe = fd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fe
	dq = fe
	bM = k
	goto aO
cD:
	le = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+84))
	if -1 < lf {
		goto p
	}
	if -1 < fv {
		goto p
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if lg&1073741824 == 0 {
		goto p
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if lh&64 == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if ds == 0 {
		goto cI
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if fw < 1 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	fx = fw
	dt = ds + 16
cJ:
	li = *(*int32)(unsafe.Add(a, uint32(dt)))
	if li == J {
		goto ac
	}
	fy = fx + -1
	if fy == 0 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	fx = fy
	dt = dt + 4
	goto cJ
p:
	lk = m.Env.PyErr_GivenExceptionMatches(m, ad, J)
	a = m.M
	dv = lk
	goto aM
cI:
	du = ad
cK:
	if du == 0 {
		goto cL
	}
	fz = *(*int32)(unsafe.Add(a, uint32(du)+128))
	if fz != J {
		du = fz
		goto cK
	}
	goto ac
cL:
	lj = m.G18
	dv = base.B2i32(J == lj)
	goto aM
cE:
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fB + 1
cM:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	lr = m.G1
	dw = 481
	bR = m.Env.PyObject_Repr(m, q)
	a = m.M
	if bR == 0 {
		ae = I
		af = dw
		goto d
	}
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[44])))
	lt = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	lu = m.G10
	if lt == lu {
		aB = bR
		goto cN
	}
	fE = Fn2863(m, bR, ls)
	a = m.M
	if fE == 0 {
		ae = I
		af = dw
		goto d
	}
	aB = fE
cN:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[45])))
	a1 = m.Env.PyUnicode_Concat(m, lw, aB)
	a = m.M
	if a1 != 0 {
		goto cO
	}
	ae = aB
	af = dw
d:
	aC = q
	aD = ae
	aE = af
	goto g
cO:
	fF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	lx = m.G13
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	a2 = Fn2741(m, ly, b+68, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fI {
		goto aR
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aR:
	bS = 480
	if a2 == 0 {
		ae = fH
		af = bS
		goto d
	}
	a3 = 0
	lz = m.G5
	Fn2788(m, a2, a3, a3, lz)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fK {
		ae = a3
		af = bS
		goto d
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fL
	if fL != 0 {
		ae = a3
		af = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ae = a3
	af = bS
	goto d
cp:
	if base.F64_eq(base.F64_convert_i32_s(fX), ep) != 0 {
		goto cP
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lK
	lL = m.G38
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	aH = Fn2741(m, lM, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	bY = 486
	if aH == bX {
		l = bX
		n = e
		o = bY
		goto a
	}
	aI = 0
	Fn2788(m, aH, aI, aI, aI)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fY {
		aT = aI
		bh = e
		bi = bY
		goto e
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fZ
	if fZ != 0 {
		aT = aI
		bh = e
		bi = bY
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	l = aI
	n = e
	o = bY
	goto a
cP:
	r = Fn2847(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	dx = 487
	if r == 0 {
		l = ay
		n = e
		o = dx
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lN = m.G27
	lO = m.G1
	if f0 != lN {
		goto cQ
	}
	nV = *(*float64)(unsafe.Add(a, uint32(r)+8))
	bC = nV
q:
	lU = m.Env.PyFloat_FromDouble(m, base.F64_add(bC, float64(0)))
	a = m.M
	g = lU
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g == 0 {
		l = ay
		n = e
		o = dx
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f2 {
		goto aS
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f3
	if f3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f4
	lV = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[47])))
	lW = m.G5
	if a4 == lW {
		goto aT
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lX = m.G27
	if f5 != lX {
		goto cS
	}
	nW = *(*float64)(unsafe.Add(a, uint32(g)+8))
	nX = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	if base.F64_le(nW, nX) != 0 {
		goto af
	}
cT:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f9
	ga = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[39])))
	dA = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[48])))
	mb = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ma, dA, mb)
	a = m.M
	if a5 == f9 {
		goto cU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gb + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	K = a5
cW:
	mf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mg = m.G28
	if mf == mg {
		goto cX
	}
	aL = 0
	gi = b + 68
	gj = -2147483647
	a6 = K
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	v = Fn2741(m, a6, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	if aL == 0 {
		goto ag
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	gm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gm {
		goto aU
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gn
	if gn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aU:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gp
	gq = 490
	if v == gp {
		x = dC
		y = gq
		goto b
	}
	mh = m.G11
	if v == mh {
		goto aV
	}
	mi = m.G12
	if v == mi {
		goto aV
	}
	mj = m.G5
	if v != mj {
		goto cZ
	}
aV:
	mk = m.G11
	gt = base.B2i32(v == mk)
c0:
	gu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gu {
		goto aW
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gv
	if gv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	if gt != 0 {
		goto c1
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	mn = m.G38
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	aM = Fn2741(m, mo, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	b4 = 491
	if aM == b3 {
		x = b3
		y = b4
		goto b
	}
	aN = 0
	Fn2788(m, aM, aN, aN, aN)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gw {
		aS = aN
		bg = b4
		goto h
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gx
	if gx != 0 {
		aS = aN
		bg = b4
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	x = aN
	y = b4
b:
	hS = x
	hT = 0
	hU = y
c2:
	cq = 0
	N = hS
	O = cq
	P = hT
	Q = cq
	R = e
	S = c
	T = cq
	U = hU
	V = cq
	W = g
	goto c
cQ:
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[47])))
	lQ = m.G26
	if f0 != lQ {
		goto c3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dy&1 != 0 {
		bC = float64(0)
		goto q
	}
	if 15 < uint32(dy) {
		goto c4
	}
	lR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bC = base.F64_convert_i32_s(lR * (1 - dy&2))
	goto q
c3:
	lT = m.Env.PyNumber_Add(m, r, lP)
	a = m.M
	g = lT
	goto cR
c4:
	kl = m.Env.PyLong_AsDouble(m, r)
	a = m.M
	if base.F64_ne(kl, float64(-1)) != 0 {
		bC = kl
		goto q
	}
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		bC = float64(-1)
		goto q
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f1
	l = f1
	n = e
	o = dx
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	x = aS
	y = bg
	goto b
af:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l7
	l8 = m.G38
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	aJ = Fn2741(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	b0 = 489
	if aJ == bZ {
		x = bZ
		y = b0
		goto b
	}
	aK = 0
	Fn2788(m, aJ, aK, aK, aK)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f7 {
		aS = aK
		bg = b0
		goto h
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f8
	if f8 != 0 {
		aS = aK
		bg = b0
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aS = aK
	bg = b0
	goto h
aX:
	f6 = 0
	if f6 <= dz {
		goto c5
	}
	x = f6
	y = 488
	goto b
aT:
	l4 = m.Env.PyObject_RichCompare(m, g, a4, int32(1))
	a = m.M
	l5 = Fn2846(m, l4)
	a = m.M
	dz = l5
	goto aX
cS:
	lY = m.G26
	if f5 != lY {
		goto aT
	}
	if g == a4 {
		goto af
	}
	lZ = Fn2912(m, g, a4)
	a = m.M
	dz = lZ
	goto aX
c5:
	if dz == 0 {
		goto cT
	}
	goto af
cU:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto aY
	}
	mc = m.G15
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_GivenExceptionMatches(m, gc, md)
	a = m.M
	if me != 0 {
		goto c6
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gd
	x = gd
	y = 490
	goto b
aY:
	dB = Fn2758(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	if dB != 0 {
		K = dB
		goto cW
	}
	x = 0
	y = 490
	goto b
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cX:
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ge {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ge + 1
c7:
	gf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gf {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gf + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	gg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gg {
		goto aZ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gh
	if gh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	aL = b1
	gi = b + 64
	gj = 2
	a6 = b2
	goto cY
cZ:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gr <= gs {
		gt = gs
		goto c0
	}
	hS = 0
	hT = gr
	hU = gq
	goto c2
c1:
	gy = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[39])))
	dD = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[51])))
	mq = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dD, mq)
	a = m.M
	if a7 == 0 {
		goto c9
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gz {
		f = a7
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz + 1
	f = a7
a0:
	gC = 0
	gD = m.Env.PyList_New(m, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	if gD != 0 {
		goto da
	}
	cn = gC
	co = 494
ah:
	cp = 0
	N = cn
	O = cp
	P = cp
	Q = cp
	R = e
	S = c
	T = cp
	U = co
	V = f
	W = g
	goto c
c9:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto a1
	}
	mr = m.G15
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, gA, ms)
	a = m.M
	if mt != 0 {
		goto db
	}
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gB
	x = gB
	y = 492
	goto b
a1:
	dE = Fn2758(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dE
	if dE != 0 {
		f = dE
		goto a0
	}
	x = dC
	y = 492
	goto b
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
da:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gE
	gF = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[39])))
	dF = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[40])))
	mv = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mu, dF, mv)
	a = m.M
	if a8 == gE {
		goto dc
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gG {
		C = a8
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gG + 1
	C = a8
a2:
	mz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mA = m.G28
	if mz == mA {
		goto dd
	}
	gN = 0
	gO = b + 68
	gP = -2147483646
	a9 = C
de:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gN
	mC = Fn2741(m, a9, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mC
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 == 0 {
		goto ai
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gQ {
		goto ai
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gR
	if gR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ai:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	gS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gS {
		goto a3
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gT
	if gT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a3:
	dH = 495
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		cn = b7
		co = dH
		goto ah
	}
	gU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mD = m.G20
	if gU == mD {
		goto df
	}
	mE = m.G21
	if gU != mE {
		goto dg
	}
df:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if gV <= 1073741823 {
		goto dh
	}
	h = w
	cc = 0
	ba = 0
aj:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g0
	ag = cc
	s = g0
di:
	if ba != 0 {
		goto dj
	}
	mH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mI = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if mH != mI {
		goto dk
	}
	if g1 <= ag {
		goto r
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(mJ+ag<<2)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if g2 < 1073741824 {
		g4 = g2
		dM = dK
		goto a4
	}
	cd = dK
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	hc = ag + 1
	aO = cd
dl:
	if s == 0 {
		goto ak
	}
	hd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hd {
		goto ak
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	if he != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hg + 1
dm:
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hh {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hh + 1
dn:
	mO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mP = m.G28
	if mO == mP {
		goto do
	}
	L = 0
	cf = -2147483648
	ah = d
	cg = b + 68
al:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	aP = Fn2741(m, ah, cg, cf)
	a = m.M
	if L == hm {
		goto am
	}
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto am
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	hp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hp {
		goto a6
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hq
	if hq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a6:
	ch = 494
	if aP != 0 {
		goto dp
	}
	ht = 0
dq:
	ak = f
	al = 0
	am = ht
	an = ch
	ao = aO
s:
	dW = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hQ {
		N = ak
		O = h
		P = al
		Q = am
		R = e
		S = c
		T = dW
		U = an
		V = f
		W = g
		goto c
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hR
	if hR != 0 {
		N = ak
		O = h
		P = al
		Q = am
		R = e
		S = c
		T = dW
		U = an
		V = f
		W = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	N = ak
	O = h
	P = al
	Q = am
	R = e
	S = c
	T = dW
	U = an
	V = f
	W = g
	goto c
a7:
	cn = 0
	co = 495
	goto ah
dc:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto dr
	}
	mw = m.G15
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, gH, mx)
	a = m.M
	if my == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	gI = Fn2758(m, dF)
	a = m.M
	if gI == 0 {
		goto a7
	}
	C = gI
	goto a2
dd:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	dG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gJ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gJ + 1
ds:
	gK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gK {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gK + 1
dt:
	gL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gL {
		goto a8
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gM
	if gM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a8:
	gN = b5
	gO = b + 64
	gP = 3
	a9 = dG
	goto de
a9:
	if 1073741823 < dJ {
		h = b9
		cc = ca
		ba = cb
		goto aj
	}
	gZ = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gZ
	if gZ != 0 {
		h = b9
		cc = ca
		ba = cb
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = b9
	cc = ca
	ba = cb
	goto aj
dg:
	b8 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if b8 == 0 {
		cn = b7
		co = dH
		goto ah
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mF)+112))
	if gY != 0 {
		goto du
	}
	dI = 0
	N = b7
	O = b8
	P = dI
	Q = dI
	R = e
	S = c
	T = dI
	U = dH
	V = f
	W = g
	goto c
dh:
	gW = gV + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	gX = 0
	dJ = gW
	b9 = w
	ca = gX
	cb = gX
	goto a9
du:
	mG = *(*int32)(unsafe.Add(a, uint32(w)))
	dJ = mG
	b9 = b8
	ca = -1
	cb = gY
	goto a9
dv:
	hP = 0
	ak = hP
	al = hP
	am = dT
	an = ch
	ao = aO
	goto s
dw:
	ce = 0
	hb = 495
	if s != 0 {
		ak = ce
		al = ce
		am = ce
		an = hb
		ao = s
		goto s
	}
	dO = 0
	N = dO
	O = h
	P = dO
	Q = ce
	R = e
	S = c
	T = dO
	U = hb
	V = f
	W = g
	goto c
r:
	g6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g6 {
		goto ba
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g7
	if g7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	if s == 0 {
		goto an
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g8 {
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g9
	if g9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ha
	ej = mN
	ek = e
	el = c
	em = ha
	en = f
	eo = g
	goto bM
dj:
	dN = m.T0[ba].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dN
	if dN != 0 {
		hc = ag
		aO = dN
		goto dl
	}
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto r
	}
	mK = m.G37
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = Fn2777(m, g5, mL)
	a = m.M
	if mM == 0 {
		goto dw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
a4:
	*(*int32)(unsafe.Add(a, uint32(dM))) = g4 + 1
	cd = dM
	goto a5
dk:
	if g1 <= ag {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h+16+ag<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < g3 {
		cd = dL
		goto a5
	}
	g4 = g3
	dM = dL
	goto a4
do:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hi {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hi + 1
dx:
	hj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hj {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hj + 1
dy:
	dP = 1
	dQ = b + 64
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hk {
		L = bc
		cf = dP
		ah = bb
		cg = dQ
		goto al
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hl
	if hl != 0 {
		L = bc
		cf = dP
		ah = bb
		cg = dQ
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = bc
	cf = dP
	ah = bb
	cg = dQ
	goto al
dz:
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mR = m.G28
	if mQ == mR {
		goto dA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = f
	ci = mS
	cj = -2147483644
	ck = b + 64 | 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mU
	mV = Fn2741(m, ai, ck, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mV
	cl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cl == 0 {
		goto ap
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hy {
		goto ap
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hz
	if hz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hA {
		goto bb
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hB
	if hB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bb:
	hC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hE {
		goto bd
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hF
	if hF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bd:
	dT = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj == dT {
		goto be
	}
	hG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+52))
	hI = *(*int32)(unsafe.Add(a, uint32(hG)+56))
	if hI == 0 {
		goto bf
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	if hJ == 0 {
		goto bf
	}
	mW = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, z, aj)
	a = m.M
	D = mW
bg:
	if D == 0 {
		goto be
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto bh
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if m0 <= dU {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dU + 1
	m1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(m1+dU<<2))) = D
	cm = 0
aq:
	hO = 0
	if cm == hO {
		ag = hc
		s = aO
		goto di
	}
	ak = D
	al = hO
	am = dT
	an = ch
	ao = aO
	goto s
dp:
	aQ = Fn2881(m, aP, g, 0)
	a = m.M
	if aQ == 0 {
		ak = f
		al = aP
		am = 0
		an = ch
		ao = aO
		goto s
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hr {
		goto bi
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hs
	if hs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bi:
	bd = m.Env.PyFloat_FromDouble(m, base.F64_add(ep, float64(-1)))
	a = m.M
	if bd != 0 {
		goto dz
	}
	ht = aQ
	goto dq
dA:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hu {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hu + 1
dC:
	hv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hv {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hv + 1
dD:
	dR = 5
	dS = b + 64
	hw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hw {
		ai = be
		ci = aR
		cj = dR
		ck = dS
		goto ao
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hx
	if hx != 0 {
		ai = be
		ci = aR
		cj = dR
		ck = dS
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ai = be
	ci = aR
	cj = dR
	ck = dS
	goto ao
be:
	goto dv
bf:
	if hH == 0 {
		goto dE
	}
	mX = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	if mX != 0 {
		mY = Fn2902(m, z, aj)
		a = m.M
		D = mY
		goto bg
	}
dE:
	mZ = Fn2903(m, z, aj)
	a = m.M
	D = mZ
	goto bg
dB:
	dV = m.Env.PyList_Append(m, bf, D)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hM {
		cm = dV
		goto aq
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hN
	if hN != 0 {
		cm = dV
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cm = dV
	goto aq
l:
	cM = 0
	ji = cK
	jj = cM
	jk = cM
	jl = cM
	jm = cL
	jn = cM
	goto cl
b5:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto bj
	}
	m5 = m.G15
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, h5, m6)
	a = m.M
	if m7 != 0 {
		goto dF
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h6
	m8 = m.G5
	cK = h6
	cL = m8
	goto l
bj:
	d0 = Fn2758(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	m9 = m.G5
	if d0 == 0 {
		cK = cr
		cL = m9
		goto l
	}
	X = d0
	goto b7
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
b8:
	cs = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < h7 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = h7 + 1
dG:
	h8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < h8 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = h8 + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	h9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h9 {
		goto bk
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ia
	if ia != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bk:
	aU = d1
	ib = b + 64
	ic = 3
	bk = cs
	goto b9
ar:
	jh = 0
	cF = eg
	cG = eh
	cH = jh
	cI = jh
	cJ = ei
	goto V
bl:
	if 1073741823 < d2 {
		cx = cu
		cy = cv
		bm = cw
		goto R
	}
	in = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = in
	if in != 0 {
		cx = cu
		cy = cv
		bm = cw
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cx = cu
	cy = cv
	bm = cw
	goto R
cb:
	ct = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	ng = m.G5
	if ct == 0 {
		eg = bl
		eh = j
		ei = ng
		goto ar
	}
	nh = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	im = *(*int32)(unsafe.Add(a, uint32(nh)+112))
	ni = m.G5
	if im == 0 {
		eg = bl
		eh = j
		ei = ni
		goto ar
	}
	nj = *(*int32)(unsafe.Add(a, uint32(j)))
	d2 = nj
	cu = ct
	cv = -1
	cw = im
	goto bl
cc:
	ik = ij + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ik
	il = 0
	d2 = ik
	cu = j
	cv = il
	cw = il
	goto bl
bm:
	ed = jd
	ee = je
	goto aG
dI:
	ed = 0
	ee = cE
	goto aG
dJ:
	ns = m.G5
	cz = 0
	if t != 0 {
		br = cz
		bs = cz
		bt = cz
		bu = t
		goto aH
	}
	eg = 0
	eh = cz
	ei = ns
	goto ar
m:
	iv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iv {
		goto bn
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iw
	if iw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	if t == d7 {
		goto as
	}
	ix = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ix {
		goto as
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iy
	if iy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iz
	nr = m.G5
	cQ = b
	cR = nq
	cS = nr
	cT = c
	cU = ap
	cV = iz
	cW = d7
	goto bN
ce:
	it = m.T0[bm].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if it != 0 {
		iA = aq
		cA = it
		goto cg
	}
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto m
	}
	nn = m.G37
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn2777(m, iu, no)
	a = m.M
	if np == 0 {
		goto dJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aD:
	*(*int32)(unsafe.Add(a, uint32(d5))) = is + 1
	d6 = d5
	goto aE
cf:
	if ip <= aq {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(E+aq<<2+16)))
	ir = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < ir {
		d6 = d4
		goto aE
	}
	is = ir
	d5 = d4
	goto aD
cj:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iF {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iF + 1
dK:
	iG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iG + 1
dL:
	d8 = 1
	d9 = b + 64
	iH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iH {
		ar = bn
		Y = bo
		cB = d9
		cC = d8
		goto T
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iI
	if iI != 0 {
		ar = bn
		Y = bo
		cB = d9
		cC = d8
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = bn
	Y = bo
	cB = d9
	cC = d8
	goto T
ck:
	F = m.Env.PyFloat_FromDouble(m, ep)
	a = m.M
	if F == 0 {
		jd = ea
		je = u
		goto bm
	}
	iO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nv = m.G27
	if iO != nv {
		goto dM
	}
	nw = m.G5
	if F == nw {
		goto dN
	}
	nY = *(*float64)(unsafe.Add(a, uint32(F)+8))
	nZ = *(*float64)(unsafe.Add(a, uint32(u)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_mul(nY, nZ))
	a = m.M
	Z = nx
at:
	if Z != 0 {
		goto dO
	}
	br = F
	bs = ea
	bt = u
	bu = cA
	goto aH
dM:
	nz = m.G26
	if iO != nz {
		goto dP
	}
	nA = Fn2918(m, u, F)
	a = m.M
	Z = nA
	goto at
dN:
	ny = Fn2917(m, u)
	a = m.M
	Z = ny
	goto at
dP:
	nB = m.Env.PyNumber_Multiply(m, u, F)
	a = m.M
	Z = nB
	goto at
dO:
	iP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iP {
		goto bo
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iQ
	if iQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	iR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iR {
		goto bp
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iS
	if iS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	nD = m.G28
	if nC == nD {
		goto dQ
	}
	bp = as
	iX = -2147483647
	aV = 0
	iY = io
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aa = Fn2741(m, bp, iY, iX)
	a = m.M
	if aV == 0 {
		goto au
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iZ {
		goto au
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i0
	if i0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
au:
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i1 {
		goto bq
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i2
	if i2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	i3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i3 {
		goto br
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i4
	if i4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	if aa == cE {
		goto bs
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+52))
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+56))
	if i7 == 0 {
		goto bt
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	if i8 == 0 {
		goto bt
	}
	nE = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, z, aa)
	a = m.M
	G = nE
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if G == 0 {
		jd = aa
		je = cE
		goto bm
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i9 {
		goto bv
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ja
	if ja != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bv:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nI = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if nI <= ec {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = ec + 1
	nJ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(nJ+ec<<2))) = G
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	nL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	E = nL
	aq = iA
	t = cA
	goto cd
dQ:
	cD = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(as)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iT {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = iT + 1
dT:
	iU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iU {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = iU + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	iV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iV {
		goto bx
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iW
	if iW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bx:
	bp = cD
	iX = 2
	aV = eb
	iY = b + 64
	goto dR
bs:
	goto dI
bt:
	if i6 == 0 {
		goto dV
	}
	nF = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	if nF != 0 {
		nG = Fn2902(m, z, aa)
		a = m.M
		G = nG
		goto bu
	}
dV:
	nH = Fn2903(m, z, aa)
	a = m.M
	G = nH
	goto bu
dS:
	nK = m.Env.PyList_Append(m, bq, G)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jb {
		goto by
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jc
	if jc != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
by:
	if nK != 0 {
		goto bs
	}
	goto bw
	goto bw
}
func Fn3717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, ke, b, au, co, cp, dJ, cq, dK, cr, dL, cs, dM, ct, dN, cu int32
	var dO, cv, dP, cw, dQ, cx, dR, kf, dS, kg, kh, ki, cy, dT, kj, kk int32
	var cz, dU, dV, kl, bu, dW, bv, dX, km, dY, kn, dZ, bw, d0, ko, d1 int32
	var kp, d2, bx, d3, kq, d4, kr, d5, by, d6, ks, d7, kt, d8, bz, ku int32
	var cA, kv, cB, d9, cC, ea, cD, eb, cE, ec, cF, ed, cG, ee, cH, ef int32
	var cI, eg, cJ, eh, kw, kx, cK, ei, ky, kz, cL, ej, ek, kA, bA, el int32
	var cM, em, kB, en, kC, eo, cN, ep, kD, eq, kE, er, cO, es, kF, et int32
	var kG, eu, cP, ev, kH, ew, kI, ex, av, kJ, ey, ez, kK, kL, kM, aa int32
	var ab, B, x, ac, i, d, kN, aj, eA, bB, eB, kO, eC, eD, ak, kP int32
	var kQ, eE, eF, eG, eH, eI, eJ, c, eK, eL, eM, kR, eN, cQ, eO, eP int32
	var kS, cR, kT, aw, eQ, eR, kU, kV, kW, eS, D, kX, kY, kZ, k0, eT int32
	var eU, eV, eW, eX, k1, ax, k2, cS, k3, k4, k5, k6, eY, O, k7, k8 int32
	var k9, la, lb, cT, eZ, e0, e1, e2, e3, cU, e4, e5, lc, cV, ld, ay int32
	var e6, e7, le, lf, lg, e8, E, lh, li, lj, lk, e9, fa, fb, fc, fd int32
	var ll, az, lm, cW, ln, lo, lp, lq, fe, P, lr, ls, lt, lu, lv, cX int32
	var ff, fg, fh, fi, fj, cY, fk, fl, lw, cZ, lx, aA, fm, fn, ly, lz int32
	var lA, fo, F, lB, lC, lD, lE, fp, fq, fr, fs, ft, lF, ad, lG, c0 int32
	var lH, lI, lJ, lK, fu, Q, lL, lM, lN, lO, lP, c1, fv, fw, fx, fy int32
	var lQ, lR, aB, lS, fz, fA, lT, c2, lU, aC, fB, fC, lV, lW, lX, fD int32
	var G, lY, lZ, l4, l5, fE, fF, fG, fH, fI, l6, ae, l7, c3, l8, l9 int32
	var ma, mb, fJ, R, mc, md, me, mf, mg, c4, fK, fL, fM, fN, mh, mi int32
	var aD, mj, fO, mk, al, fP, ml, mm, fQ, Y, fR, fS, fT, mn, mo, fU int32
	var mp, mq, mr, ms, aE, c5, mt, mu, aF, fV, fW, bC, am, fX, fY, bD int32
	var bE, bF, fZ, bG, y, z, A, af, aG, aH, aI, mv, f, aJ, mw, mx int32
	var e, an, my, mz, mA, mB, f0, f1, f2, mC, mD, f3, f4, f5, f6, bH int32
	var mE, c6, f7, mF, mG, j, mH, mI, ao, bI, h, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, mJ, c7, mK, aK, gh, gi, mL, mM, mN, gj, L, mO int32
	var gk, mP, gl, mQ, mR, H, bJ, gm, gn, mS, mT, aL, g, gp, c8, gq int32
	var gr, gs, mU, mV, mW, mX, gt, gu, c9, da, gv, gw, gx, mY, db, mZ int32
	var aM, gy, gz, m0, m1, m2, gA, S, m3, gB, m4, gC, m5, m6, I, gD int32
	var gE, gF, gG, gH, gI, gJ, dc, gK, gL, gM, m7, m8, dd, N, gN, de int32
	var gO, gP, gQ, m9, na, nb, nc, gR, gS, gT, gU, nd, gV, gW, ne, nf int32
	var gX, bK, gY, gZ, g0, g1, ng, nh, ni, nj, g2, g3, g4, g5, nk, df int32
	var nl, aN, g6, g7, nm, nn, no, g8, T, np, g9, nq, ha, nr, ns, U int32
	var dg, hb, hc, nt, nu, dh, di, hd, he, hf, hg, aO, ap, hh, hi, hj int32
	var bL, hk, hl, hm, hn, dj, ho, hp, nv, hq, hr, nw, nx, hs, bM, ht int32
	var hu, hv, hw, hx, ny, dk, nz, aP, hy, hz, nA, nB, nC, hA, V, nD int32
	var nE, dl, dm, hB, hC, hD, hE, aQ, aq, hF, hG, nF, hH, hI, hJ, hK int32
	var hL, hM, bN, hN, nG, dn, nH, aR, hO, hP, nI, nJ, nK, hQ, W, nL int32
	var nM, do, dp, hR, hS, hT, hU, aS, ar, hV, hW, nN, hX, hY, hZ, h0 int32
	var h1, h2, dq, aT, nO, nP, nQ, nR, C, h3, nS, nT, nU, nV, h4, h5 int32
	var h6, h7, h8, nW, nX, aU, h9, nY, nZ, k, ia, ib, ic, id, ie, n0 int32
	var n1, n2, Z, n3, ig, n4, ih, n5, n6, J, ii, ij, ik, n7, n8, bO int32
	var il, dr, im, in, io, ip, iq, ag, ir, n9, ah, is, oa, ob, bP, it int32
	var iu, iv, iw, ix, aV, iy, iz, oc, od, bQ, iA, iB, iC, iD, oe, of int32
	var og, oh, oi, oj, as, iE, iF, iG, iH, ok, ol, bR, iI, iJ, iK, iL int32
	var bS, bT, bU, om, iM, on, ds, oo, aW, iN, iO, op, oq, or, iP, os int32
	var ot, ou, ov, at, ow, ox, X, oy, iQ, oz, iR, oA, oB, K, iS, iT int32
	var iU, oC, oD, bV, iV, dt, iW, iX, iY, iZ, i0, ai, i1, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, i2, i3, du, i4, dv, i5, bW, bX, bY int32
	var bZ, b0, b1, i6, i7, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, dw int32
	var dx, i8, i9, ja, dy, dz, jb, bh, bi, dA, b2, dB, dC, dD, dE, dF int32
	var dG, jc, jd, je, jf, jg, l, n, o, p, q, r, s, t, u, v int32
	var w, jh, bj, bk, bl, b3, bm, bn, bo, bp, bq, br, bs, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b4, jC, jD, b5, jE, jF, b6, jG, jH, b7, jI, jJ, b8, jK, jL int32
	var b9, jM, jN, ca, jO, jP, cb, jQ, jR, cc, jS, jT, jU, cd, oE, oF int32
	var oG, ce, jV, jW, cf, jX, jY, cg, jZ, j0, ch, j1, j2, ci, j3, j4 int32
	var cj, j5, j6, ck, j7, j8, cl, j9, ka, cm, kb, kc, kd, bt int32
	var cn, oH, oI, oJ, oK, oL, dH int64
	_, _, _, _, _ = kJ, kM, kP, ms, oG
	dI = 0
	ke = m.G0
	b = ke - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	au = m.G1
	oH = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oL
	if l3 == dI {
		goto aj
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto t
	}
	if co == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	case 7:
		goto ar
	case 8:
		goto as
	case 9:
		goto bZ
	default:
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 36442
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 18628
	kJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto b1
	}
	ey = av + 4318
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	if l2 < 2 {
		goto b3
	}
	ez = 9
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	kK = m.G13
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, av+88888, b)
	a = m.M
h:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cf == 0 {
		goto u
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jX {
		goto u
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jY
	if jY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
u:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cg == 0 {
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jZ {
		goto v
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j0
	if j0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
v:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ch == 0 {
		goto w
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j1 {
		goto w
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j2
	if j2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ci == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cj == 0 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j5 {
		goto y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j6
	if j6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ck == 0 {
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < j7 {
		goto z
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j8
	if j8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cl == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cm == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
B:
	kd = m.G1
	Fn3477(m, kd+36435, 1003, kd+1979)
	a = m.M
	bt = 0
i:
	m.G0 = b + 192
	return bt
t:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ce == 0 {
		goto h
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jV {
		goto h
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jW
	if jW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd + 36442
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd + 18628
	oE = m.G13
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, cd+88888, b+48)
	a = m.M
	goto t
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	eA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[60])))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[61])))
	if eB < 1 {
		goto au
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if kO != 24 {
		goto au
	}
	eC = m.G1
	eD = eB + -1
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[61]))) = eD
	ak = *(*int32)(unsafe.Add(a, uint32(eC+784916+eD<<2)+3180))
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(ak))) = dH
	kP = m.Env.PyObject_Init(m, ak, bB)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	eK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eK + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eL + 1
b7:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
b8:
	kR = m.G5
	if i != kR {
		goto b9
	}
	eN = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[65])))
	eO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= eO {
		f = cQ
		goto e
	}
	aG = eO
	aH = cQ
	aI = eN + 785504
j:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	mv = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = mv
e:
	aJ = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[66])))
	e = Fn3474(m, mx, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	if e != 0 {
		goto ca
	}
	an = 0
	l = d
	n = an
	o = f
	p = c
	q = aJ
	r = an
	s = an
	t = 1033
	u = an
	v = an
	w = an
a:
	jh = m.G1
	Fn3477(m, jh+36435, t, jh+1979)
	a = m.M
	bj = l
	bk = n
	bl = o
	b3 = p
	bm = q
	bn = r
	bo = 0
	bp = s
	bq = u
	br = v
	bs = w
cb:
	if bl == 0 {
		goto C
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ji {
		goto C
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jj
	if jj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	if br == 0 {
		goto D
	}
	jk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jk {
		goto D
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jl
	if jl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
D:
	if bq == 0 {
		goto E
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jm {
		goto E
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jn
	if jn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bp == 0 {
		goto F
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jo {
		goto F
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jp
	if jp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
F:
	if bk == 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jq {
		goto G
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jr
	if jr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	js = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < js {
		goto H
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jt
	if jt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	if bn == 0 {
		goto I
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ju {
		goto I
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jv
	if jv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if bm == 0 {
		goto J
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jw {
		goto J
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jx
	if jx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
J:
	if bj == 0 {
		goto K
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jy {
		goto K
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jz
	if jz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
K:
	jA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jA {
		goto av
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jB
	if jB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b4 == 0 {
		goto L
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jC {
		goto L
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jD
	if jD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b5 == 0 {
		goto M
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jE {
		goto M
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jF
	if jF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b6 == 0 {
		goto N
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jG {
		goto N
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jH
	if jH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b7 == 0 {
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jI {
		goto O
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jJ
	if jJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 == 0 {
		goto P
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jK {
		goto P
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jL
	if jL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jM {
		goto Q
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jN
	if jN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca == 0 {
		goto R
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jO {
		goto R
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jP
	if jP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cb == 0 {
		goto S
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jQ {
		goto S
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jR
	if jR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cc == 0 {
		bt = bo
		goto i
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jS {
		bt = bo
		goto i
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jT
	if jT != 0 {
		bt = bo
		goto i
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bt = bo
	goto i
aj:
	switch l2 + -2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto cc
	default:
		goto b0
	}
ak:
	kf = m.G1
	dS = 0
	kg = Fn3620(m, l3, l1+l2<<2, b+80, b+128, l2, co, kf+36442, dS)
	a = m.M
	if kg < dS {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kh != 0 {
		goto cd
	}
	ki = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[58])))
	dT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dT {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dT + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cy
cd:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if kj != 0 {
		goto cf
	}
	kk = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[59])))
	dU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dU {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dU + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
cf:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dV != 0 {
		bv = dV
		goto ch
	}
	kl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[59])))
	dW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dW {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dW + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = bu
ch:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dX != 0 {
		bw = dX
		goto cj
	}
	km = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < dY {
		goto ck
	}
	kn = m.G5
	*(*int32)(unsafe.Add(a, uint32(kn))) = dY + 1
ck:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	bw = dZ
cj:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d0 != 0 {
		bx = d0
		goto cl
	}
	ko = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < d1 {
		goto cm
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = d1 + 1
cm:
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	bx = d2
cl:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d3 != 0 {
		by = d3
		goto cn
	}
	kq = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < d4 {
		goto co
	}
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(kr))) = d4 + 1
co:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d5
	by = d5
cn:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d6 != 0 {
		bz = d6
		goto cp
	}
	ks = m.G5
	d7 = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < d7 {
		goto cq
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = d7 + 1
cq:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d8
	bz = d8
cp:
	if 1 < uint32(l2) {
		aa = bw
		ab = bx
		B = bv
		x = by
		ac = bz
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ku == 0 {
		jU = l2
		goto at
	}
	cA = l2 + 1
	if cA == 2 {
		aa = bw
		ab = bx
		B = bv
		x = by
		ac = bz
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b+128+cA<<2)))
	if kv == 0 {
		jU = cA
		goto at
	}
	aa = bw
	ab = bx
	B = bv
	x = by
	ac = bz
	goto d
al:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dR {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dR + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	goto ak
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dQ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dQ + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	goto al
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dP {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dP + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cv
	goto am
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dO + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	goto an
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dN {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dN + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	goto ao
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dM {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dM + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	goto ap
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dL {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dL + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	goto aq
as:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dK {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dK + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	goto ar
bZ:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dJ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dJ + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	goto as
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eg + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eh {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eh + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	kw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kw != 0 {
		goto cC
	}
	kx = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[58])))
	ei = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ei {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ei + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
cC:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ky != 0 {
		goto cE
	}
	kz = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[59])))
	ej = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ej {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ej + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
cE:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ek != 0 {
		cM = ek
		goto cG
	}
	kA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[59])))
	el = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < el {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = el + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	cM = bA
cG:
	em = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if em != 0 {
		cN = em
		goto cI
	}
	kB = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < en {
		goto cJ
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = en + 1
cJ:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eo
	cN = eo
cI:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ep != 0 {
		cO = ep
		goto cK
	}
	kD = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < eq {
		goto cL
	}
	kE = m.G5
	*(*int32)(unsafe.Add(a, uint32(kE))) = eq + 1
cL:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	cO = er
cK:
	es = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if es != 0 {
		cP = es
		goto cM
	}
	kF = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < et {
		goto cN
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = et + 1
cN:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	cP = eu
cM:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ev != 0 {
		aa = cN
		ab = cO
		B = cM
		x = cP
		ac = ev
		goto d
	}
	kH = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < ew {
		goto cO
	}
	kI = m.G5
	*(*int32)(unsafe.Add(a, uint32(kI))) = ew + 1
cO:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ex
	aa = cN
	ab = cO
	B = cM
	x = cP
	ac = ex
	goto d
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ef {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ef + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cH
	goto aw
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ee {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ee + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cG
	goto ax
az:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ed {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ed + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	goto ay
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ec {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ec + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	goto az
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eb {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eb + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	goto aA
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	goto aB
cc:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	goto aC
b1:
	ey = av + 5029
	goto b2
b3:
	ez = 2
	goto b4
aD:
	jc = 0
	jd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jd {
		goto aE
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = je
	if je != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	jf = 0
	l = d
	n = dB
	o = dC
	p = c
	q = jc
	r = jf
	s = dD
	t = dE
	u = dF
	v = dG
	w = jf
	goto a
f:
	dA = 0
	l = d
	n = dA
	o = f
	p = c
	q = bh
	r = dA
	s = h
	t = bi
	u = j
	v = e
	w = dA
	goto a
aF:
	bh = 0
	bi = 1037
	goto f
T:
	jb = 0
	l = d
	n = g
	o = f
	p = c
	q = jb
	r = dy
	s = h
	t = dz
	u = j
	v = e
	w = jb
	goto a
aG:
	dy = ja
	dz = 1039
	goto T
aH:
	i9 = 0
	l = d
	n = g
	o = f
	p = c
	q = aL
	r = i9
	s = h
	t = 1039
	u = j
	v = e
	w = i9
	goto a
U:
	i8 = 0
	l = d
	n = g
	o = f
	p = c
	q = i8
	r = i8
	s = h
	t = dw
	u = j
	v = e
	w = dx
	goto a
aI:
	dy = dd
	dz = 1043
	goto T
g:
	l = bb
	n = a7
	o = a8
	p = c
	q = a9
	r = ba
	s = bc
	t = bd
	u = be
	v = bf
	w = bg
	goto a
aJ:
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		a7 = g
		a8 = f
		a9 = bW
		ba = bX
		bb = bY
		bc = h
		bd = bZ
		be = j
		bf = e
		bg = b0
		goto g
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i7
	if i7 != 0 {
		a7 = g
		a8 = f
		a9 = bW
		ba = bX
		bb = bY
		bc = h
		bd = bZ
		be = j
		bf = e
		bg = b0
		goto g
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	a7 = g
	a8 = f
	a9 = bW
	ba = bX
	bb = bY
	bc = h
	bd = bZ
	be = j
	bf = e
	bg = b0
	goto g
V:
	i5 = 0
	l = d
	n = g
	o = f
	p = c
	q = dv
	r = i5
	s = h
	t = 1049
	u = j
	v = e
	w = i5
	goto a
W:
	i4 = 0
	l = d
	n = g
	o = f
	p = c
	q = du
	r = i4
	s = h
	t = 1050
	u = j
	v = e
	w = i4
	goto a
X:
	i2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i2 {
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = d
		bc = a2
		bd = a3
		be = a4
		bf = a5
		bg = a6
		goto g
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i3
	if i3 != 0 {
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = d
		bc = a2
		bd = a3
		be = a4
		bf = a5
		bg = a6
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	l = d
	n = aY
	o = aZ
	p = c
	q = a0
	r = a1
	s = a2
	t = a3
	u = a4
	v = a5
	w = a6
	goto a
c:
	nv = m.G5
	if x == nv {
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hq {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hq + 1
cW:
	hr = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	hs = 0
	bM = m.Env.PyObject_VectorcallMethod(m, nx, b+80, int32(-2147483646), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	if bM != 0 {
		goto cX
	}
	dy = hs
	dz = 1047
	goto T
cY:
	gK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gK {
		goto aL
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gL
	if gL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	gM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gM {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gM + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	dd = 0
	N = m.Env.PyObject_VectorcallMethod(m, m8, b+80, int32(-2147483646), dd)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gN {
		goto Y
	}
	de = gN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		gP = de
		goto c0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gO {
		goto Y
	}
	gP = gO
c0:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gQ
	if gQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if N == 0 {
		ja = dd
		goto aG
	}
	m9 = m.G11
	if N == m9 {
		goto aM
	}
	na = m.G12
	if N == na {
		goto aM
	}
	nb = m.G5
	if N != nb {
		goto c1
	}
aM:
	nc = m.G11
	gS = base.B2i32(N == nc)
c2:
	gT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gT {
		goto aN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gU
	if gU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	if gS != 0 {
		goto c
	}
	nd = m.G5
	if x == nd {
		goto l
	}
	gV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gV {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gV + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	gW = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	gX = 0
	bK = m.Env.PyObject_VectorcallMethod(m, nf, b+80, int32(-2147483645), gX)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gY {
		goto aO
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gZ
	if gZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	if bK != 0 {
		goto c4
	}
	dw = 1041
	dx = gX
	goto U
aP:
	dc = 0
	aX = gD
	aY = gE
	aZ = gF
	a0 = dc
	a1 = dc
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = dc
	goto X
c5:
	ge = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ge {
		goto aQ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gf
	if gf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	gg = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[62])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[71])))
	mK = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, c7, mK)
	a = m.M
	if aK == 0 {
		goto c6
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gh {
		L = aK
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh + 1
	L = aK
aR:
	mO = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[72])))
	mP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gl == 0 {
		goto c7
	}
	mQ = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, L, gk)
	a = m.M
	H = mQ
c8:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if H == 0 {
		goto c9
	}
	if 1073741823 < bJ {
		goto aS
	}
	gm = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gm
	if gm != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	gn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gn {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gn + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aL = 0
	g = m.Env.PyObject_VectorcallMethod(m, mT, b+80, int32(-2147483646), aL)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gp {
		goto Z
	}
	c8 = gp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c8
	if c8 != 0 {
		gr = c8
		goto db
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gq {
		goto Z
	}
	gr = gq
db:
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if g != 0 {
		goto dc
	}
	bh = aL
	bi = 1037
	goto f
aT:
	gd = 0
	gD = f8
	gE = gd
	gF = f9
	gG = gd
	gH = ga
	gI = gb
	gJ = gc
	goto aP
b:
	af = 0
	l = d
	n = af
	o = af
	p = y
	q = z
	r = af
	s = af
	t = A
	u = af
	v = af
	w = af
	goto a
au:
	kQ = *(*int32)(unsafe.Add(a, uint32(bB)+152))
	eE = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, bB, 0)
	a = m.M
	if eE != 0 {
		c = eE
		goto b5
	}
	eF = 1003
	eG = 0
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		y = eH
		z = eG
		A = eF
		goto b
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	y = eJ
	z = eG
	A = eF
	goto b
b9:
	eP = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[62])))
	cR = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[63])))
	kT = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cR, kT)
	a = m.M
	if aw == 0 {
		goto dd
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eQ {
		D = aw
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ + 1
	D = aw
aU:
	kX = m.G11
	if D == kX {
		goto aV
	}
	kY = m.G12
	if D == kY {
		goto aV
	}
	kZ = m.G5
	if D != kZ {
		goto de
	}
aV:
	k0 = m.G11
	eV = base.B2i32(D == k0)
df:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		goto aW
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	if eV == 0 {
		goto aX
	}
	k1 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[58])))
	k2 = m.G5
	if ax == k2 {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k3 = m.G27
	if cS == k3 {
		goto m
	}
	k4 = m.G26
	if cS != k4 {
		goto dg
	}
	if i != ax {
		goto m
	}
aY:
	e3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[74])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741824 <= e4 {
		f = cU
		goto e
	}
	aG = e4
	aH = cU
	aI = e3 + 786884
	goto j
aZ:
	y = c
	z = 0
	A = 1021
	goto b
dd:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto dh
	}
	kU = m.G15
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, eR, kV)
	a = m.M
	if kW == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	eS = Fn3501(m, cR)
	a = m.M
	if eS == 0 {
		goto aZ
	}
	D = eS
	goto aU
n:
	y = c
	z = 0
	A = bG
	goto b
o:
	fZ = 0
	f8 = bD
	f9 = bE
	ga = bF
	gb = fZ
	gc = fZ
	goto aT
de:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eT <= eU {
		eV = eU
		goto df
	}
	bD = D
	bE = eT
	bF = 1021
	goto o
aX:
	e5 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[62])))
	cV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[64])))
	ld = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, lc, cV, ld)
	a = m.M
	if ay == 0 {
		goto di
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e6 {
		E = ay
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = e6 + 1
	E = ay
a0:
	lh = m.G11
	if E == lh {
		goto a1
	}
	li = m.G12
	if E == li {
		goto a1
	}
	lj = m.G5
	if E != lj {
		goto dj
	}
a1:
	lk = m.G11
	fb = base.B2i32(E == lk)
dk:
	fc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fc {
		goto a2
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fd
	if fd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	if fb == 0 {
		goto a3
	}
	ll = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[75])))
	lm = m.G5
	if az == lm {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ln = m.G27
	if cW == ln {
		goto p
	}
	lo = m.G26
	if cW != lo {
		goto dl
	}
	if i != az {
		goto p
	}
a4:
	fj = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[76])))
	fk = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741824 <= fk {
		f = cY
		goto e
	}
	aG = fk
	aH = cY
	aI = fj + 786412
	goto j
a5:
	if e2 == 0 {
		goto aX
	}
	goto aY
m:
	eY = 1021
	O = m.Env.PyObject_RichCompare(m, i, ax, int32(2))
	a = m.M
	if O == 0 {
		bG = eY
		goto n
	}
	k7 = m.G11
	if O == k7 {
		goto a6
	}
	k8 = m.G12
	if O == k8 {
		goto a6
	}
	k9 = m.G5
	if O != k9 {
		goto dm
	}
a6:
	la = m.G11
	cT = base.B2i32(O == la)
dn:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eZ {
		goto a7
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e0
	if e0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	e1 = 0
	if cT < e1 {
		y = c
		z = e1
		A = eY
		goto b
	}
	e2 = cT
	goto a5
dg:
	k5 = m.G10
	if cS != k5 {
		goto m
	}
	if i == ax {
		goto aY
	}
	k6 = m.Env.PyUnicode_Equal(m, i, ax)
	a = m.M
	e2 = base.B2i32(k6 != 0)
	goto a5
dm:
	lb = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cT = lb
	goto dn
a8:
	y = c
	z = 0
	A = 1023
	goto b
di:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto do
	}
	le = m.G15
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, e7, lf)
	a = m.M
	if lg == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	e8 = Fn3501(m, cV)
	a = m.M
	if e8 == 0 {
		goto a8
	}
	E = e8
	goto a0
dj:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto dk
	}
	bD = E
	bE = e9
	bF = 1023
	goto o
a3:
	fl = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[62])))
	cZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[77])))
	lx = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cZ, lx)
	a = m.M
	if aA == 0 {
		goto dp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fm {
		F = aA
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fm + 1
	F = aA
a9:
	lB = m.G11
	if F == lB {
		goto ba
	}
	lC = m.G12
	if F == lC {
		goto ba
	}
	lD = m.G5
	if F != lD {
		goto dq
	}
ba:
	lE = m.G11
	fr = base.B2i32(F == lE)
dr:
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fs {
		goto bb
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ft
	if ft != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bb:
	if fr == 0 {
		goto bc
	}
	lF = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[78])))
	lG = m.G5
	if ad == lG {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lH = m.G27
	if c0 == lH {
		goto q
	}
	lI = m.G26
	if c0 != lI {
		goto ds
	}
	if i != ad {
		goto q
	}
	aB = ad
bd:
	lS = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= fz {
		f = aB
		goto e
	}
	aG = fz
	aH = aB
	aI = lS + 787596
	goto j
be:
	if fi == 0 {
		goto a3
	}
	goto a4
p:
	fe = 1023
	P = m.Env.PyObject_RichCompare(m, i, az, int32(2))
	a = m.M
	if P == 0 {
		bG = fe
		goto n
	}
	lr = m.G11
	if P == lr {
		goto bf
	}
	ls = m.G12
	if P == ls {
		goto bf
	}
	lt = m.G5
	if P != lt {
		goto dt
	}
bf:
	lu = m.G11
	cX = base.B2i32(P == lu)
du:
	ff = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ff {
		goto bg
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fg
	if fg != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	fh = 0
	if cX < fh {
		y = c
		z = fh
		A = fe
		goto b
	}
	fi = cX
	goto be
dl:
	lp = m.G10
	if cW != lp {
		goto p
	}
	if i == az {
		goto a4
	}
	lq = m.Env.PyUnicode_Equal(m, i, az)
	a = m.M
	fi = base.B2i32(lq != 0)
	goto be
dt:
	lv = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	cX = lv
	goto du
bh:
	y = c
	z = 0
	A = 1025
	goto b
dp:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto dv
	}
	ly = m.G15
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, fn, lz)
	a = m.M
	if lA == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	fo = Fn3501(m, cZ)
	a = m.M
	if fo == 0 {
		goto bh
	}
	F = fo
	goto a9
dq:
	fp = 0
	fq = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fp <= fq {
		fr = fq
		goto dr
	}
	bD = F
	bE = fp
	bF = 1025
	goto o
bc:
	fA = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[79])))
	lU = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, lT, c2, lU)
	a = m.M
	if aC == 0 {
		goto dw
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fB {
		G = aC
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB + 1
	G = aC
bi:
	lY = m.G11
	if G == lY {
		goto bj
	}
	lZ = m.G12
	if G == lZ {
		goto bj
	}
	l4 = m.G5
	if G != l4 {
		goto dx
	}
bj:
	l5 = m.G11
	fG = base.B2i32(G == l5)
dy:
	fH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fH {
		goto bk
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fI
	if fI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bk:
	if fG == 0 {
		goto bl
	}
	l6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[80])))
	l7 = m.G5
	if ae == l7 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l8 = m.G27
	if c3 == l8 {
		goto r
	}
	l9 = m.G26
	if c3 != l9 {
		goto dz
	}
	if i != ae {
		goto r
	}
	aD = ae
bm:
	mj = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= fO {
		f = aD
		goto e
	}
	aG = fO
	aH = aD
	aI = mj + 787624
	goto j
bn:
	if fy == 0 {
		goto bc
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[78])))
	aB = lR
	goto bd
q:
	fu = 1025
	Q = m.Env.PyObject_RichCompare(m, i, ad, int32(2))
	a = m.M
	if Q == 0 {
		bG = fu
		goto n
	}
	lL = m.G11
	if Q == lL {
		goto bo
	}
	lM = m.G12
	if Q == lM {
		goto bo
	}
	lN = m.G5
	if Q != lN {
		goto dA
	}
bo:
	lO = m.G11
	c1 = base.B2i32(Q == lO)
dB:
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fv {
		goto bp
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw
	if fw != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bp:
	fx = 0
	if c1 < fx {
		y = c
		z = fx
		A = fu
		goto b
	}
	fy = c1
	goto bn
ds:
	lJ = m.G10
	if c0 != lJ {
		goto q
	}
	if i == ad {
		aB = ad
		goto bd
	}
	lK = m.Env.PyUnicode_Equal(m, i, ad)
	a = m.M
	fy = base.B2i32(lK != 0)
	goto bn
dA:
	lP = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	c1 = lP
	goto dB
bq:
	y = c
	z = 0
	A = 1027
	goto b
dw:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto dC
	}
	lV = m.G15
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_GivenExceptionMatches(m, fC, lW)
	a = m.M
	if lX == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	fD = Fn3501(m, c2)
	a = m.M
	if fD == 0 {
		goto bq
	}
	G = fD
	goto bi
dx:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if fE <= fF {
		fG = fF
		goto dy
	}
	bD = G
	bE = fE
	bF = 1027
	goto o
bl:
	mk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[81])))
	fP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fP {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fP + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fQ = 0
	Y = m.Env.PyObject_VectorcallMethod(m, mm, b+80, int32(-2147483646), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		goto br
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
br:
	if Y != 0 {
		goto dE
	}
	y = c
	z = fQ
	A = 1031
	goto b
bs:
	if fN == 0 {
		goto bl
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[80])))
	aD = mi
	goto bm
r:
	fJ = 1027
	R = m.Env.PyObject_RichCompare(m, i, ae, int32(2))
	a = m.M
	if R == 0 {
		bG = fJ
		goto n
	}
	mc = m.G11
	if R == mc {
		goto bt
	}
	md = m.G12
	if R == md {
		goto bt
	}
	me = m.G5
	if R != me {
		goto dF
	}
bt:
	mf = m.G11
	c4 = base.B2i32(R == mf)
dG:
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fK {
		goto bu
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fL
	if fL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bu:
	fM = 0
	if c4 < fM {
		y = c
		z = fM
		A = fJ
		goto b
	}
	fN = c4
	goto bs
dz:
	ma = m.G10
	if c3 != ma {
		goto r
	}
	if i == ae {
		aD = ae
		goto bm
	}
	mb = m.Env.PyUnicode_Equal(m, i, ae)
	a = m.M
	fN = base.B2i32(mb != 0)
	goto bs
dF:
	mg = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	c4 = mg
	goto dG
dE:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mn = m.G10
	if fT == mn {
		goto dH
	}
	mo = m.G5
	if Y != mo {
		fU = m.G1
		mp = *(*int32)(unsafe.Add(a, uint32(fT)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fU + 18771
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = mp
		mq = m.G13
		mr = *(*int32)(unsafe.Add(a, uint32(mq)))
		ms = m.Env.PyErr_Format(m, mr, fU+18399, b+32)
		a = m.M
		aE = 0
		b2 = Y
		dB = aE
		dC = aE
		dD = aE
		dE = 1031
		dF = aE
		dG = aE
		goto aD
	}
dH:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	mt = m.G38
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	aF = Fn3502(m, mu, b+84, -2147483647, c5)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto bv
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bv:
	bC = 1030
	if aF == 0 {
		y = c
		z = c5
		A = bC
		goto b
	}
	am = 0
	Fn3531(m, aF, am, am, am)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fX {
		y = c
		z = am
		A = bC
		goto b
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fY
	if fY != 0 {
		y = c
		z = am
		A = bC
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	y = c
	z = am
	A = bC
	goto b
ca:
	my = m.G11
	if i == my {
		goto bw
	}
	mz = m.G5
	if i == mz {
		goto bw
	}
	mA = m.G12
	if i != mA {
		goto dI
	}
bw:
	mB = m.G11
	f2 = base.B2i32(i == mB)
dJ:
	if f2 == 0 {
		goto dK
	}
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[83])))
	f3 = m.Env.PyUnicode_Concat(m, mD, f)
	a = m.M
	if f3 != 0 {
		j = f3
		goto aa
	}
	f4 = aJ
	f5 = 0
	f6 = 1035
dL:
	bH = 0
	l = d
	n = bH
	o = f
	p = c
	q = f4
	r = f5
	s = bH
	t = f6
	u = bH
	v = e
	w = bH
	goto a
aa:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[84])))
	ao = m.Env.PyNumber_Add(m, kN, mI)
	a = m.M
	if ao != 0 {
		goto dM
	}
	bI = 0
	l = d
	n = bI
	o = f
	p = c
	q = aJ
	r = bI
	s = bI
	t = 1036
	u = j
	v = e
	w = bI
	goto a
dK:
	mE = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[65])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f7 {
		j = c6
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f7 + 1
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[65])))
	j = mG
	goto aa
dI:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto dJ
	}
	f4 = 0
	f5 = f0
	f6 = 1035
	goto dL
dM:
	h = m.Env.PyNumber_Add(m, ao, j)
	a = m.M
	if h != 0 {
		goto c5
	}
	f8 = ao
	f9 = f
	ga = 1036
	gb = j
	gc = e
	goto aT
c6:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto dN
	}
	mL = m.G15
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, gi, mM)
	a = m.M
	if mN == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gj = Fn3501(m, c7)
	a = m.M
	if gj == 0 {
		goto aF
	}
	L = gj
	goto aR
c7:
	mR = m.Env.PyObject_GetAttr(m, L, gk)
	a = m.M
	H = mR
	goto c8
bx:
	if gw == 0 {
		goto c
	}
	gx = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[62])))
	db = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[71])))
	mZ = *(*int32)(unsafe.Add(a, uint32(db)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mY, db, mZ)
	a = m.M
	if aM == 0 {
		goto dO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gy {
		S = aM
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gy + 1
	S = aM
by:
	m3 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[72])))
	m4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if gC == 0 {
		goto dP
	}
	m5 = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, S, gB)
	a = m.M
	I = m5
dQ:
	if I != 0 {
		goto cY
	}
	gD = S
	gE = g
	gF = f
	gG = h
	gH = 1039
	gI = j
	gJ = e
	goto aP
c9:
	c9 = 1037
	da = 0
	if 1073741823 < bJ {
		bh = da
		bi = c9
		goto f
	}
	gv = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gv
	if gv != 0 {
		bh = da
		bi = c9
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bh = da
	bi = c9
	goto f
dc:
	mU = m.G11
	if g == mU {
		goto bz
	}
	mV = m.G12
	if g == mV {
		goto bz
	}
	mW = m.G5
	if g != mW {
		goto dR
	}
bz:
	mX = m.G11
	gw = base.B2i32(g == mX)
	goto bx
dR:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gt <= gu {
		gw = gu
		goto bx
	}
	ja = gt
	goto aG
dO:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto dS
	}
	m0 = m.G15
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_GivenExceptionMatches(m, gz, m1)
	a = m.M
	if m2 == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	gA = Fn3501(m, db)
	a = m.M
	if gA == 0 {
		goto aH
	}
	S = gA
	goto by
dP:
	m6 = m.Env.PyObject_GetAttr(m, S, gB)
	a = m.M
	I = m6
	goto dQ
c1:
	gR = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= gR {
		gS = gR
		goto c2
	}
	b2 = N
	dB = g
	dC = f
	dD = h
	dE = 1039
	dF = j
	dG = e
	goto aD
l:
	ng = m.G11
	if B == ng {
		goto bA
	}
	nh = m.G12
	if B == nh {
		goto bA
	}
	ni = m.G5
	if B != ni {
		goto dT
	}
bA:
	nj = m.G11
	g4 = base.B2i32(B == nj)
dU:
	if g4 != 0 {
		goto c
	}
	g5 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[62])))
	df = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[71])))
	nl = *(*int32)(unsafe.Add(a, uint32(df)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, nk, df, nl)
	a = m.M
	if aN == 0 {
		goto dV
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g6 {
		T = aN
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g6 + 1
	T = aN
bB:
	np = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[85])))
	nq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ha == 0 {
		goto dW
	}
	nr = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, T, g9)
	a = m.M
	U = nr
dX:
	if U != 0 {
		goto dY
	}
	dg = 0
	bW = dg
	bX = dg
	bY = d
	bZ = 1043
	b0 = dg
	b1 = T
	goto aJ
c4:
	g0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g0 {
		goto l
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g1
	if g1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
dT:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if g2 <= g3 {
		g4 = g3
		goto dU
	}
	dw = 1042
	dx = g2
	goto U
dV:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto dZ
	}
	nm = m.G15
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, g7, nn)
	a = m.M
	if no == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	g8 = Fn3501(m, df)
	a = m.M
	if g8 == 0 {
		goto aI
	}
	T = g8
	goto bB
dW:
	ns = m.Env.PyObject_GetAttr(m, T, g9)
	a = m.M
	U = ns
	goto dX
dY:
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto bC
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bC:
	nt = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nu = m.G28
	if nt == nu {
		goto d0
	}
	aO = U
	ap = 0
	hh = -2147483647
	hi = b + 84
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	hj = 0
	bL = Fn3502(m, aO, hi, hh, hj)
	a = m.M
	if ap == hj {
		goto ab
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hk {
		goto ab
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hl
	if hl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	hm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hm {
		goto bD
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hn
	if hn != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bD:
	if bL != 0 {
		goto d2
	}
	dj = 0
	l = d
	n = g
	o = f
	p = c
	q = dj
	r = dj
	s = h
	t = 1043
	u = j
	v = e
	w = dj
	goto a
d0:
	dh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	di = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hd {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hd + 1
d3:
	he = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < he {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = he + 1
d4:
	hf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hf {
		goto bE
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hg
	if hg != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bE:
	aO = dh
	ap = di
	hh = 2
	hi = b + 80
	goto d1
d2:
	ho = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ho {
		goto c
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hp
	if hp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto c
k:
	hx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[62])))
	dk = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[86])))
	nz = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dk, nz)
	a = m.M
	if aP == 0 {
		goto d5
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hy {
		V = aP
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hy + 1
	V = aP
bF:
	nD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nE = m.G28
	if nD == nE {
		goto d6
	}
	aQ = V
	aq = 0
	hF = b + 84
	hG = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	nF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nF
	hH = 0
	hI = Fn3502(m, aQ, hF, hG, hH)
	a = m.M
	if aq == hH {
		goto ac
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hJ {
		goto ac
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hK
	if hK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	hL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hL {
		goto bG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hM
	if hM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bG:
	bN = 0
	if hI == bN {
		dv = bN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	hN = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[62])))
	dn = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[87])))
	nH = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dn, nH)
	a = m.M
	if aR == 0 {
		goto d8
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hO {
		W = aR
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hO + 1
	W = aR
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nM = m.G28
	if nL == nM {
		goto d9
	}
	aS = W
	ar = 0
	hV = b + 84
	hW = -2147483647
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	nN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nN
	hX = 0
	hY = Fn3502(m, aS, hV, hW, hX)
	a = m.M
	if ar == hX {
		goto ad
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hZ {
		goto ad
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h0
	if h0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	h1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h1 {
		goto bI
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h2
	if h2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	dq = 0
	if hY == dq {
		du = dq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hY
	aT = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[88])))
	nP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[89])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[62])))
	nR = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[90])))
	C = Fn3489(m, aT+648712, nO, c, nP, nQ, nR)
	a = m.M
	if C != 0 {
		goto eb
	}
	h3 = 0
	l = d
	n = g
	o = f
	p = c
	q = dq
	r = h3
	s = h
	t = 1052
	u = j
	v = e
	w = h3
	goto a
cX:
	hv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hv {
		goto k
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hw
	if hw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto k
d5:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto ec
	}
	nA = m.G15
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, hz, nB)
	a = m.M
	if nC == 0 {
		dv = aL
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hA = Fn3501(m, dk)
	a = m.M
	if hA == 0 {
		dv = aL
		goto V
	}
	V = hA
	goto bF
d6:
	dl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hB {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hB + 1
ed:
	hC = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hC {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hC + 1
ee:
	hD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hD {
		goto bJ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hE
	if hE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bJ:
	aQ = dl
	aq = dm
	hF = b + 80
	hG = 2
	goto d7
d8:
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP == 0 {
		goto ef
	}
	nI = m.G15
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, hP, nJ)
	a = m.M
	if nK == 0 {
		du = bN
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	hQ = Fn3501(m, dn)
	a = m.M
	if hQ == 0 {
		du = bN
		goto W
	}
	W = hQ
	goto bH
d9:
	do = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hR {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hR + 1
eg:
	hS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hS {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = hS + 1
eh:
	hT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hT {
		goto bK
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hU
	if hU != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bK:
	aS = do
	ar = dp
	hV = b + 80
	hW = 2
	goto ea
eb:
	nS = m.G11
	if B == nS {
		goto bL
	}
	nT = m.G12
	if B == nT {
		goto bL
	}
	nU = m.G5
	if B != nU {
		goto ei
	}
bL:
	nV = m.G11
	h6 = base.B2i32(B == nV)
ej:
	h7 = 0
	if h6 == h7 {
		goto ek
	}
	bS = d
	bT = h7
	bU = 0
el:
	om = m.G5
	if ac != om {
		goto em
	}
	ai = h
ae:
	i1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i1 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = i1 + 1
en:
	bj = bS
	bk = g
	bl = f
	b3 = c
	bm = bT
	bn = bU
	bo = ai
	bp = ai
	bq = j
	br = e
	bs = C
	goto cb
ei:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto ej
	}
	l = d
	n = g
	o = f
	p = c
	q = h4
	r = 0
	s = h
	t = 1061
	u = j
	v = e
	w = C
	goto a
bM:
	l = d
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1065
	u = j
	v = e
	w = C
	goto a
bN:
	l = ag
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1069
	u = j
	v = e
	w = C
	goto a
af:
	l = bS
	n = g
	o = f
	p = c
	q = bT
	r = bU
	s = h
	t = 1072
	u = j
	v = e
	w = C
	goto a
ag:
	oy = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[72])))
	oz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if iR == 0 {
		goto eo
	}
	oA = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, X, iQ)
	a = m.M
	K = oA
ep:
	if K != 0 {
		goto eq
	}
	bW = bT
	bX = bU
	bY = bS
	bZ = 1072
	b0 = C
	b1 = X
	goto aJ
er:
	os = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ou = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3479(m, aV, os, ot, ou)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn3459(m, ov)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	ow = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn3459(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = at
	ox = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn3459(m, ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	goto bN
ek:
	h8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h8 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h8 + 1
es:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[91])))
	aU = m.Env.PyUnicode_Format(m, nX, f)
	a = m.M
	if aU == 0 {
		h9 = 0
		aX = e
		aY = g
		aZ = f
		a0 = h9
		a1 = h9
		a2 = h
		a3 = 1062
		a4 = j
		a5 = e
		a6 = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	k = m.Env.PyObject_VectorcallMethod(m, nZ, b+80, int32(-2147483645), int32(0))
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto bO
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ib
	if ib != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ic {
		goto bP
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = id
	if id != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bP:
	if k == 0 {
		dw = 1062
		dx = C
		goto U
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ie + 1
et:
	n0 = m.G5
	if ac == n0 {
		ag = d
		goto s
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[71])))
	Z = Fn3481(m, n2)
	a = m.M
	if Z == 0 {
		goto bM
	}
	n3 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[72])))
	n4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if ih == 0 {
		goto eu
	}
	n5 = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, Z, ig)
	a = m.M
	J = n5
ev:
	if J != 0 {
		goto ew
	}
	aX = Z
	aY = g
	aZ = f
	a0 = d
	a1 = k
	a2 = h
	a3 = 1065
	a4 = j
	a5 = e
	a6 = C
	goto X
s:
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ir {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ir + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	n9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[93])))
	if ah == 0 {
		ix = k
		goto ey
	}
	is = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < is {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = is + 1
ez:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[94])))
	bP = m.Env.PyObject_VectorcallMethod(m, ob, b+80, int32(-2147483645), ah)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < it {
		goto bQ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iu
	if iu != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bQ:
	iv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iv {
		goto bR
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iw
	if iw != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	if bP != 0 {
		goto eA
	}
	ix = 0
ey:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fn3459(m, ix)
	a = m.M
	Fn3626(m, aV, b+176, b+172, b+168)
	a = m.M
	Fn3478(m, aV, b+188, b+184, b+180)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iy {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iy + 1
eB:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iz
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bQ = m.Env.PyObject_VectorcallMethod(m, od, b+80, int32(-2147483647), iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iA {
		goto bS
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iB
	if iB != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bS:
	if bQ == 0 {
		goto er
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iC {
		goto bT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iD
	if iD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bT:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+176))
	of = *(*int32)(unsafe.Add(a, uint32(b)+172))
	og = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3479(m, aV, oe, of, og)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn3522(m, aV, oh, oi, oj)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	l = ag
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1067
	u = j
	v = e
	w = C
	goto a
eu:
	n6 = m.Env.PyObject_GetAttr(m, Z, ig)
	a = m.M
	J = n6
	goto ev
ew:
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto bU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	ik = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ik {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ik + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	bO = m.Env.PyObject_VectorcallMethod(m, n8, b+80, int32(-2147483645), int32(0))
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < il {
		goto ah
	}
	dr = il + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		in = dr
		goto eD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < im {
		goto ah
	}
	in = im
eD:
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = io
	if io != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	if bO == 0 {
		goto bM
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ip {
		ag = bO
		goto s
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iq
	if iq != 0 {
		ag = bO
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = bO
	goto s
eA:
	iE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iE {
		goto bV
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iF
	if iF != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bV:
	iG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iG {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iG + 1
eE:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iH
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bR = m.Env.PyObject_VectorcallMethod(m, ol, b+80, int32(-2147483647), iH)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iI {
		goto bW
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iJ
	if iJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bW:
	if bR == 0 {
		goto bN
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto bX
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bX:
	bS = ag
	bT = d
	bU = k
	goto el
em:
	iM = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[62])))
	ds = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[71])))
	oo = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, on, ds, oo)
	a = m.M
	if aW == 0 {
		goto eF
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iN {
		X = aW
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iN + 1
	X = aW
	goto ag
eF:
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto eG
	}
	op = m.G15
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_GivenExceptionMatches(m, iO, oq)
	a = m.M
	if or == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	iP = Fn3501(m, ds)
	a = m.M
	if iP != 0 {
		X = iP
		goto ag
	}
	goto af
eo:
	oB = m.Env.PyObject_GetAttr(m, X, iQ)
	a = m.M
	K = oB
	goto ep
eq:
	iS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iS {
		goto bY
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iT
	if iT != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bY:
	iU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iU {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = iU + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bV = m.Env.PyObject_VectorcallMethod(m, oD, b+80, int32(-2147483646), int32(0))
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iV {
		goto ai
	}
	dt = iV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		iX = dt
		goto eI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iW {
		goto ai
	}
	iX = iW
eI:
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iY
	if iY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	if bV == 0 {
		goto af
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iZ {
		ai = bV
		goto ae
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i0
	if i0 != 0 {
		ai = bV
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ai = bV
	goto ae
aE:
	jg = 0
	l = d
	n = dB
	o = dC
	p = c
	q = jc
	r = jg
	s = dD
	t = dE
	u = dF
	v = dG
	w = jg
	goto a
}
func Fn7914(m *base.Module) int32 {
	a := m.M
	var dH, b, bq, c, br, be, dI, dJ, dK, dL, bs, r, dM, dN, dO, dP int32
	var dQ, dR, dS, bt, e, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bu int32
	var bv, bf, d3, d4, d5, d6, bw, ai, d7, d8, d9, ea, eb, bx, aj, ec int32
	var ed, ee, ef, eg, by, bz, bg, eh, ei, ej, ek, bA, ak, el, em, en int32
	var eo, ep, bB, al, eq, er, es, et, eu, bC, bD, bh, ev, ew, ex, ey int32
	var bE, bF, bi, ez, eA, eB, eC, bG, am, eD, eE, eF, eG, eH, bH, D int32
	var eI, eJ, eK, eL, eM, eN, bI, an, eO, eP, eQ, eR, eS, bJ, g, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, bK, E, e2, e3, e4, e5, e6, e7 int32
	var bL, n, e8, e9, fa, fb, fc, fd, fe, ff, bM, ao, fg, fh, fi, fj int32
	var fk, bN, F, fl, fm, fn, fo, fp, fq, bO, s, fr, fs, ft, fu, fv int32
	var fw, fx, bP, ap, fy, fz, fA, fB, fC, bQ, aq, fD, fE, fF, fG, fH int32
	var bR, G, fI, fJ, fK, fL, fM, fN, bS, ar, fO, fP, fQ, fR, fS, bT int32
	var as, fT, fU, fV, fW, fX, bU, H, fY, fZ, f0, f1, f2, f3, bV, at int32
	var f4, f5, f6, f7, f8, bW, au, f9, ga, gb, gc, gd, bX, I, ge, gf int32
	var gg, gh, gi, gj, bY, av, gk, gl, gm, gn, gp, bZ, h, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, b0, f, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, b1, t, gJ, gK, gL, gM, gN, gO, b2, aw, gP, gQ, gR, gS int32
	var gT, b3, J, gU, gV, gW, gX, gY, gZ, b4, K, g0, g1, g2, g3, g4 int32
	var g5, b5, L, g6, g7, g8, g9, ha, hb, b6, i, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, b7, N, hl, hm, hn, ho, hp, hq, b8, o, hr, hs int32
	var ht, hu, hv, hw, hx, hy, b9, O, hz, hA, hB, hC, hD, hE, ca, P int32
	var hF, hG, hH, hI, hJ, hK, cb, Q, hL, hM, hN, hO, hP, hQ, cc, ax int32
	var hR, hS, hT, hU, hV, cd, u, hW, hX, hY, hZ, h0, h1, h2, ce, ay int32
	var h3, h4, h5, h6, h7, cf, az, h8, h9, ia, ib, ic, cg, R, id, ie int32
	var ig, ih, ii, ij, ch, aA, ik, il, im, in, io, ci, aB, ip, iq, ir int32
	var is, it, cj, v, iu, iv, iw, ix, iy, iz, iA, ck, p, iB, iC, iD int32
	var iE, iF, iG, iH, iI, cl, S, iJ, iK, iL, iM, iN, iO, cm, w, iP int32
	var iQ, iR, iS, iT, iU, iV, cn, aC, iW, iX, iY, iZ, i0, co, aD, i1 int32
	var i2, i3, i4, i5, cp, T, i6, i7, i8, i9, ja, jb, cq, aE, jc, jd int32
	var je, jf, jg, cr, aF, jh, ji, jj, jk, jl, cs, aG, jm, jn, jo, jp int32
	var jq, ct, aH, jr, js, jt, ju, jv, cu, aI, jw, jx, jy, jz, jA, cv int32
	var aJ, jB, jC, jD, jE, jF, cw, aK, jG, jH, jI, jJ, jK, cx, U, jL int32
	var jM, jN, jO, jP, jQ, cy, aL, jR, jS, jT, jU, jV, cz, aM, jW, jX int32
	var jY, jZ, j0, cA, V, j1, j2, j3, j4, j5, j6, cB, W, j7, j8, j9 int32
	var ka, kb, kc, cC, aN, kd, ke, kf, kg, kh, cD, x, ki, kj, cE, kk int32
	var kl, km, kn, cF, j, ko, kp, kq, kr, ks, kt, ku, kv, kw, cG, X int32
	var kx, ky, kz, kA, kB, kC, cH, aO, kD, kE, kF, kG, kH, cI, y, kI int32
	var kJ, kK, kL, kM, kN, kO, cJ, aP, kP, kQ, kR, kS, kT, cK, d, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, cL, Y, k7, k8 int32
	var k9, la, lb, lc, cM, Z, ld, le, lf, lg, lh, li, cN, aQ, lj, lk int32
	var ll, lm, ln, cO, aR, lo, lp, lq, lr, ls, cP, aS, lt, lu, lv, lw int32
	var lx, cQ, aT, ly, lz, lA, lB, lC, cR, aU, lD, lE, lF, lG, lH, cS int32
	var aV, lI, lJ, lK, lL, lM, cT, aW, lN, lO, lP, lQ, lR, cU, aX, lS int32
	var lT, lU, lV, lW, cV, aa, lX, lY, lZ, l0, l1, l2, cW, aY, l3, l4 int32
	var l5, l6, l7, cX, aZ, l8, cY, l9, ma, mb, cZ, a0, mc, md, me, mf int32
	var mg, c0, a1, mh, mi, mj, mk, ml, c1, a2, mm, mn, mo, mp, mq, c2 int32
	var a3, mr, ms, mt, mu, mv, c3, ab, mw, mx, my, mz, mA, mB, c4, ac int32
	var mC, mD, mE, mF, mG, mH, c5, z, mI, mJ, mK, mL, mM, mN, mO, c6 int32
	var ad, mP, mQ, mR, mS, mT, mU, c7, A, mV, mW, mX, mY, mZ, m0, m1 int32
	var c8, a4, m2, m3, m4, m5, m6, c9, B, m7, m8, m9, na, nb, nc, nd int32
	var da, q, ne, db, nf, ng, nh, ni, dc, k, nj, nk, nl, nm, nn, no int32
	var np, nq, nr, dd, a5, ns, nt, nu, nv, nw, de, a6, nx, ny, nz, nA int32
	var nB, df, a7, nC, nD, nE, nF, nG, dg, ae, nH, nI, nJ, nK, nL, nM int32
	var dh, af, nN, nO, nP, nQ, nR, di, a8, nS, nT, nU, nV, nW, dj, a9 int32
	var nX, nY, nZ, n0, n1, dk, ag, n2, n3, n4, n5, n6, n7, dl, ah, n8 int32
	var n9, oa, ob, oc, od, dm, dn, bj, oe, of, og, oh, do, ba, oi, oj int32
	var ok, ol, om, dp, dq, bk, on, oo, op, oq, dr, bb, or, os, ot, ou int32
	var ov, ds, dt, bl, ow, ox, oy, oz, du, dv, bm, oA, oB, oC, oD, dw int32
	var C, oE, oF, oG, oH, oI, oJ, oK, dx, bc, oL, oM, oN, oO, oP, dy int32
	var dz, bn, oQ, oR, oS, oT, dA, l, oU, oV, oW, oX, oY, oZ, o0, o1 int32
	var o2, dB, dC, dD, bo, dE, bp, dF, dG, bd int32
	var o3, o4, o5, o6 int64
	dH = m.G0
	b = dH - 544
	m.G0 = b
	bq = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bd = bq
		goto b
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = br
	be = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[99])))
	dK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100])))
	dL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[101])))
	bs = Fn7940(m, b+492, b+496, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[102]))) = bs
	if bs == br {
		goto a
	}
	r = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	bt = Fn7940(m, b+488, b+496, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109]))) = bt
	if bt == 0 {
		goto a
	}
	e = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	bu = Fn7940(m, b+484, b+496, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))) = bu
	if bu == 0 {
		goto a
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bv
	bf = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[99])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[100])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[120])))
	bw = Fn7940(m, b+480, b+496, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[121]))) = bw
	if bw == bv {
		goto a
	}
	ai = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	ea = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[124])))
	eb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[125])))
	bx = Fn7940(m, b+476, b+496, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126]))) = bx
	if bx == 0 {
		goto a
	}
	aj = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[99])))
	ef = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[128])))
	eg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[129])))
	by = Fn7940(m, b+472, b+496, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130]))) = by
	if by == 0 {
		goto a
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bz
	bg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[99])))
	ej = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[132])))
	ek = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[133])))
	bA = Fn7940(m, b+468, b+496, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[134]))) = bA
	if bA == bz {
		goto a
	}
	ak = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	eo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[136])))
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[137])))
	bB = Fn7940(m, b+464, b+496, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138]))) = bB
	if bB == 0 {
		goto a
	}
	al = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = er
	es = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[99])))
	et = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[140])))
	eu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[141])))
	bC = Fn7940(m, b+460, b+496, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[142]))) = bC
	if bC == 0 {
		goto a
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bD
	bh = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[99])))
	ex = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[144])))
	ey = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[133])))
	bE = Fn7940(m, b+456, b+496, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[145]))) = bE
	if bE == bD {
		goto a
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bF
	bi = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[99])))
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[147])))
	eC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[148])))
	bG = Fn7940(m, b+452, b+496, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[149]))) = bG
	if bG == bF {
		goto a
	}
	am = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	eG = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[152])))
	eH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[153])))
	bH = Fn7940(m, b+448, b+496, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[154]))) = bH
	if bH == 0 {
		goto a
	}
	D = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	eM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[157])))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	bI = Fn7940(m, b+444, b+496, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[159]))) = bI
	if bI == 0 {
		goto a
	}
	an = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[161])))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[162])))
	bJ = Fn7940(m, b+440, b+496, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[163]))) = bJ
	if bJ == 0 {
		goto a
	}
	g = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	bK = Fn7940(m, b+436, b+496, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171]))) = bK
	if bK == 0 {
		goto a
	}
	E = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	bL = Fn7940(m, b+432, b+496, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[176]))) = bL
	if bL == 0 {
		goto a
	}
	n = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	fe = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	ff = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	bM = Fn7940(m, b+428, b+496, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = bM
	if bM == 0 {
		goto a
	}
	ao = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	fj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[185])))
	fk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[186])))
	bN = Fn7940(m, b+424, b+496, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[187]))) = bN
	if bN == 0 {
		goto a
	}
	F = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	fp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	bO = Fn7940(m, b+420, b+496, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[192]))) = bO
	if bO == 0 {
		goto a
	}
	s = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	fw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	fx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	bP = Fn7940(m, b+416, b+496, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196]))) = bP
	if bP == 0 {
		goto a
	}
	ap = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[99])))
	fB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[198])))
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[199])))
	bQ = Fn7940(m, b+412, b+496, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[200]))) = bQ
	if bQ == 0 {
		goto a
	}
	aq = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[99])))
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[202])))
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[203])))
	bR = Fn7940(m, b+408, b+496, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[204]))) = bR
	if bR == 0 {
		goto a
	}
	G = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	fM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	fN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	bS = Fn7940(m, b+404, b+496, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208]))) = bS
	if bS == 0 {
		goto a
	}
	ar = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[99])))
	fR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[161])))
	fS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[210])))
	bT = Fn7940(m, b+400, b+496, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[211]))) = bT
	if bT == 0 {
		goto a
	}
	as = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[99])))
	fW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[213])))
	fX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[214])))
	bU = Fn7940(m, b+396, b+496, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[215]))) = bU
	if bU == 0 {
		goto a
	}
	H = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[217])))
	bV = Fn7940(m, b+392, b+496, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[218]))) = bV
	if bV == 0 {
		goto a
	}
	at = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[99])))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[157])))
	f8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[220])))
	bW = Fn7940(m, b+388, b+496, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[221]))) = bW
	if bW == 0 {
		goto a
	}
	au = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	gc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[194])))
	gd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[223])))
	bX = Fn7940(m, b+384, b+496, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[224]))) = bX
	if bX == 0 {
		goto a
	}
	I = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	gi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	gj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
	bY = Fn7940(m, b+380, b+496, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[227]))) = bY
	if bY == 0 {
		goto a
	}
	av = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[99])))
	gn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[198])))
	gp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[229])))
	bZ = Fn7940(m, b+376, b+496, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[230]))) = bZ
	if bZ == 0 {
		goto a
	}
	h = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	gx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	gy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	b0 = Fn7940(m, b+372, b+496, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237]))) = b0
	if b0 == 0 {
		goto a
	}
	f = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	gH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	gI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	b1 = Fn7940(m, b+368, b+496, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245]))) = b1
	if b1 == 0 {
		goto a
	}
	t = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gL
	o3 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_rotl(o3, int64(32))
	gM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	gN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248])))
	gO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	b2 = Fn7940(m, b+364, b+496, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[250]))) = b2
	if b2 == 0 {
		goto a
	}
	aw = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	gS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[252])))
	gT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[253])))
	b3 = Fn7940(m, b+360, b+496, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[254]))) = b3
	if b3 == 0 {
		goto a
	}
	J = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	gY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257])))
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[258])))
	b4 = Fn7940(m, b+356, b+496, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[259]))) = b4
	if b4 == 0 {
		goto a
	}
	K = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	g4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	b5 = Fn7940(m, b+352, b+496, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263]))) = b5
	if b5 == 0 {
		goto a
	}
	L = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	ha = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	hb = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[266])))
	b6 = Fn7940(m, b+348, b+496, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[267]))) = b6
	if b6 == 0 {
		goto a
	}
	i = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	hj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	hk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	b7 = Fn7940(m, b+344, b+496, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270]))) = b7
	if b7 == 0 {
		goto a
	}
	N = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	hp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	hq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[272])))
	b8 = Fn7940(m, b+340, b+496, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[273]))) = b8
	if b8 == 0 {
		goto a
	}
	o = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	b9 = Fn7940(m, b+336, b+496, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275]))) = b9
	if b9 == 0 {
		goto a
	}
	O = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	hD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[152])))
	hE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[277])))
	ca = Fn7940(m, b+332, b+496, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[278]))) = ca
	if ca == 0 {
		goto a
	}
	P = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	hJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	hK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[280])))
	cb = Fn7940(m, b+328, b+496, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[281]))) = cb
	if cb == 0 {
		goto a
	}
	Q = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	hP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	hQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[283])))
	cc = Fn7940(m, b+324, b+496, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[284]))) = cc
	if cc == 0 {
		goto a
	}
	ax = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[99])))
	hU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
	hV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[286])))
	cd = Fn7940(m, b+320, b+496, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[287]))) = cd
	if cd == 0 {
		goto a
	}
	u = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[157])))
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[290])))
	ce = Fn7940(m, b+316, b+496, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291]))) = ce
	if ce == 0 {
		goto a
	}
	ay = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[99])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[161])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[293])))
	cf = Fn7940(m, b+312, b+496, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[294]))) = cf
	if cf == 0 {
		goto a
	}
	az = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	ib = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[296])))
	ic = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[297])))
	cg = Fn7940(m, b+308, b+496, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[298]))) = cg
	if cg == 0 {
		goto a
	}
	R = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	ii = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[300])))
	ij = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[301])))
	ch = Fn7940(m, b+304, b+496, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[302]))) = ch
	if ch == 0 {
		goto a
	}
	aA = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = il
	im = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[99])))
	in = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[304])))
	io = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[305])))
	ci = Fn7940(m, b+300, b+496, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[306]))) = ci
	if ci == 0 {
		goto a
	}
	aB = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[99])))
	is = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[308])))
	it = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[309])))
	cj = Fn7940(m, b+296, b+496, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[310]))) = cj
	if cj == 0 {
		goto a
	}
	v = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	iz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	iA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	ck = Fn7940(m, b+292, b+496, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[314]))) = ck
	if ck == 0 {
		goto a
	}
	p = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	iH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	iI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[318])))
	cl = Fn7940(m, b+288, b+496, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[319]))) = cl
	if cl == 0 {
		goto a
	}
	S = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	iN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[157])))
	iO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[321])))
	cm = Fn7940(m, b+284, b+496, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[322]))) = cm
	if cm == 0 {
		goto a
	}
	w = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	iU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	iV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[325])))
	cn = Fn7940(m, b+280, b+496, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[326]))) = cn
	if cn == 0 {
		goto a
	}
	aC = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[99])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[328])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[329])))
	co = Fn7940(m, b+276, b+496, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[330]))) = co
	if co == 0 {
		goto a
	}
	aD = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[99])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[332])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[333])))
	cp = Fn7940(m, b+272, b+496, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[334]))) = cp
	if cp == 0 {
		goto a
	}
	T = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[336])))
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[337])))
	cq = Fn7940(m, b+268, b+496, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[338]))) = cq
	if cq == 0 {
		goto a
	}
	aE = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[99])))
	jf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[340])))
	jg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[341])))
	cr = Fn7940(m, b+264, b+496, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[342]))) = cr
	if cr == 0 {
		goto a
	}
	aF = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[99])))
	jk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[344])))
	jl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[345])))
	cs = Fn7940(m, b+260, b+496, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[346]))) = cs
	if cs == 0 {
		goto a
	}
	aG = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[99])))
	jp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[348])))
	jq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[349])))
	ct = Fn7940(m, b+256, b+496, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[350]))) = ct
	if ct == 0 {
		goto a
	}
	aH = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[99])))
	ju = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[352])))
	jv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[353])))
	cu = Fn7940(m, b+252, b+496, jt, ju, jv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[354]))) = cu
	if cu == 0 {
		goto a
	}
	aI = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[99])))
	jz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[315])))
	jA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[356])))
	cv = Fn7940(m, b+248, b+496, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[357]))) = cv
	if cv == 0 {
		goto a
	}
	aJ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[99])))
	jE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[359])))
	jF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[360])))
	cw = Fn7940(m, b+244, b+496, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[361]))) = cw
	if cw == 0 {
		goto a
	}
	aK = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[99])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[363])))
	jK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[364])))
	cx = Fn7940(m, b+240, b+496, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[365]))) = cx
	if cx == 0 {
		goto a
	}
	U = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	jP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[152])))
	jQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[368])))
	cy = Fn7940(m, b+236, b+496, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[369]))) = cy
	if cy == 0 {
		goto a
	}
	aL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[99])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[371])))
	jV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[372])))
	cz = Fn7940(m, b+232, b+496, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[373]))) = cz
	if cz == 0 {
		goto a
	}
	aM = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[99])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[375])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[376])))
	cA = Fn7940(m, b+228, b+496, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[377]))) = cA
	if cA == 0 {
		goto a
	}
	V = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	j5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[379])))
	j6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[380])))
	cB = Fn7940(m, b+224, b+496, j4, j5, j6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[381]))) = cB
	if cB == 0 {
		goto a
	}
	W = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	kb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[383])))
	kc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[384])))
	cC = Fn7940(m, b+220, b+496, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[385]))) = cC
	if cC == 0 {
		goto a
	}
	aN = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[99])))
	kg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[387])))
	kh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[388])))
	cD = Fn7940(m, b+216, b+496, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[389]))) = cD
	if cD == 0 {
		goto a
	}
	x = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kj
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cE
	kk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	km = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[392])))
	kn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[393])))
	cF = Fn7940(m, b+212, b+496, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[394]))) = cF
	if cF == 0 {
		goto a
	}
	j = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	kv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[397])))
	kw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[398])))
	cG = Fn7940(m, b+208, b+496, ku, kv, kw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[399]))) = cG
	if cG == 0 {
		goto a
	}
	X = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	kB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[152])))
	kC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[401])))
	cH = Fn7940(m, b+204, b+496, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[402]))) = cH
	if cH == 0 {
		goto a
	}
	aO = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[99])))
	kG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[371])))
	kH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[372])))
	cI = Fn7940(m, b+200, b+496, kF, kG, kH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[404]))) = cI
	if cI == 0 {
		goto a
	}
	y = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	kN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[375])))
	kO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[407])))
	cJ = Fn7940(m, b+196, b+496, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[408]))) = cJ
	if cJ == 0 {
		goto a
	}
	aP = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[99])))
	kS = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[411])))
	kT = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[412])))
	cK = Fn7940(m, b+192, b+496, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[413]))) = cK
	if cK == 0 {
		goto a
	}
	d = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[421])))
	cL = Fn7940(m, b+188, b+496, k4, k5, k6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[422]))) = cL
	if cL == 0 {
		goto a
	}
	Y = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	lb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[425])))
	lc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[426])))
	cM = Fn7940(m, b+184, b+496, la, lb, lc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[427]))) = cM
	if cM == 0 {
		goto a
	}
	Z = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	lh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[157])))
	li = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[429])))
	cN = Fn7940(m, b+180, b+496, lg, lh, li, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[430]))) = cN
	if cN == 0 {
		goto a
	}
	aQ = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[99])))
	lm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[432])))
	ln = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[433])))
	cO = Fn7940(m, b+176, b+496, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[434]))) = cO
	if cO == 0 {
		goto a
	}
	aR = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[99])))
	lr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[436])))
	ls = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[437])))
	cP = Fn7940(m, b+172, b+496, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[438]))) = cP
	if cP == 0 {
		goto a
	}
	aS = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[99])))
	lw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[440])))
	lx = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[441])))
	cQ = Fn7940(m, b+168, b+496, lv, lw, lx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[442]))) = cQ
	if cQ == 0 {
		goto a
	}
	aT = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[99])))
	lB = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[444])))
	lC = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[445])))
	cR = Fn7940(m, b+164, b+496, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[446]))) = cR
	if cR == 0 {
		goto a
	}
	aU = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[99])))
	lG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[448])))
	lH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[449])))
	cS = Fn7940(m, b+160, b+496, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[450]))) = cS
	if cS == 0 {
		goto a
	}
	aV = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[99])))
	lL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[452])))
	lM = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[453])))
	cT = Fn7940(m, b+156, b+496, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[454]))) = cT
	if cT == 0 {
		goto a
	}
	aW = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[99])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[456])))
	lR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[457])))
	cU = Fn7940(m, b+152, b+496, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[458]))) = cU
	if cU == 0 {
		goto a
	}
	aX = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[99])))
	lV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[460])))
	lW = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[461])))
	cV = Fn7940(m, b+148, b+496, lU, lV, lW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[462]))) = cV
	if cV == 0 {
		goto a
	}
	aa = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	l1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[464])))
	l2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[465])))
	cW = Fn7940(m, b+144, b+496, l0, l1, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[466]))) = cW
	if cW == 0 {
		goto a
	}
	aY = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[99])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[416])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[468])))
	cX = Fn7940(m, b+140, b+496, l5, l6, l7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[469]))) = cX
	if cX == 0 {
		goto a
	}
	aZ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l8
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cY
	l9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[99])))
	mb = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[471])))
	cZ = Fn7940(m, b+136, b+496, ma, cY, mb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[472]))) = cZ
	if cZ == 0 {
		goto a
	}
	a0 = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = md
	me = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[99])))
	mf = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[474])))
	mg = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[475])))
	c0 = Fn7940(m, b+132, b+496, me, mf, mg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[476]))) = c0
	if c0 == 0 {
		goto a
	}
	a1 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[99])))
	mk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[478])))
	ml = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[479])))
	c1 = Fn7940(m, b+128, b+496, mj, mk, ml, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[480]))) = c1
	if c1 == 0 {
		goto a
	}
	a2 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[99])))
	mp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[482])))
	mq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[483])))
	c2 = Fn7940(m, b+124, b+496, mo, mp, mq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[484]))) = c2
	if c2 == 0 {
		goto a
	}
	a3 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[99])))
	mu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[417])))
	mv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[486])))
	c3 = Fn7940(m, b+120, b+496, mt, mu, mv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[487]))) = c3
	if c3 == 0 {
		goto a
	}
	ab = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	mA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[417])))
	mB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[490])))
	c4 = Fn7940(m, b+116, b+496, mz, mA, mB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[491]))) = c4
	if c4 == 0 {
		goto a
	}
	ac = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	mG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[493])))
	mH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[494])))
	c5 = Fn7940(m, b+112, b+496, mF, mG, mH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[495]))) = c5
	if c5 == 0 {
		goto a
	}
	z = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	mN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[497])))
	mO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[498])))
	c6 = Fn7940(m, b+108, b+496, mM, mN, mO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[499]))) = c6
	if c6 == 0 {
		goto a
	}
	ad = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	mT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[501])))
	mU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[494])))
	c7 = Fn7940(m, b+104, b+496, mS, mT, mU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[502]))) = c7
	if c7 == 0 {
		goto a
	}
	A = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	m0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[504])))
	m1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[505])))
	c8 = Fn7940(m, b+100, b+496, mZ, m0, m1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[506]))) = c8
	if c8 == 0 {
		goto a
	}
	a4 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[99])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[508])))
	m6 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[509])))
	c9 = Fn7940(m, b+96, b+496, m4, m5, m6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[510]))) = c9
	if c9 == 0 {
		goto a
	}
	B = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	nc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[512])))
	nd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[513])))
	da = Fn7940(m, b+92, b+496, nb, nc, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[514]))) = da
	if da == 0 {
		goto a
	}
	q = m.G1
	o4 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o4
	ne = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ne
	o5 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = o5
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = db
	nf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	nh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[519])))
	ni = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[520])))
	dc = Fn7940(m, b+88, b+496, ng, nh, ni, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[521]))) = dc
	if dc == 0 {
		goto a
	}
	k = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = no
	np = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	nq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	nr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[525])))
	dd = Fn7940(m, b+84, b+496, np, nq, nr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[526]))) = dd
	if dd == 0 {
		goto a
	}
	a5 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[99])))
	nv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[528])))
	nw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[529])))
	de = Fn7940(m, b+80, b+496, nu, nv, nw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[530]))) = de
	if de == 0 {
		goto a
	}
	a6 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[99])))
	nA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[436])))
	nB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[532])))
	df = Fn7940(m, b+76, b+496, nz, nA, nB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[533]))) = df
	if df == 0 {
		goto a
	}
	a7 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[99])))
	nF = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[152])))
	nG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[535])))
	dg = Fn7940(m, b+72, b+496, nE, nF, nG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[536]))) = dg
	if dg == 0 {
		goto a
	}
	ae = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[99])))
	nL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[152])))
	nM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[539])))
	dh = Fn7940(m, b+68, b+496, nK, nL, nM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[540]))) = dh
	if dh == 0 {
		goto a
	}
	af = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nO
	o6 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = base.I64_rotl(o6, int64(32))
	nP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99])))
	nQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[543])))
	nR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[544])))
	di = Fn7940(m, b+64, b+496, nP, nQ, nR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[545]))) = di
	if di == 0 {
		goto a
	}
	a8 = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[99])))
	nV = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[152])))
	nW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[547])))
	dj = Fn7940(m, b+60, b+496, nU, nV, nW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[548]))) = dj
	if dj == 0 {
		goto a
	}
	a9 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nY
	nZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[99])))
	n0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[482])))
	n1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[550])))
	dk = Fn7940(m, b+56, b+496, nZ, n0, n1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[551]))) = dk
	if dk == 0 {
		goto a
	}
	ag = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[464])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[553])))
	dl = Fn7940(m, b+52, b+496, n5, n6, n7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[554]))) = dl
	if dl == 0 {
		goto a
	}
	ah = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = n9
	oa = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	oc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[425])))
	od = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[556])))
	dm = Fn7940(m, b+48, b+496, ob, oc, od, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[557]))) = dm
	if dm == 0 {
		goto a
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dn
	bj = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[99])))
	og = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[559])))
	oh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[560])))
	do = Fn7940(m, b+44, b+496, of, og, oh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[561]))) = do
	if do == dn {
		goto a
	}
	ba = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[99])))
	ol = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[563])))
	om = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[564])))
	dp = Fn7940(m, b+40, b+496, ok, ol, om, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[565]))) = dp
	if dp == 0 {
		goto a
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dq
	bk = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = on
	oo = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[99])))
	op = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[567])))
	oq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[568])))
	dr = Fn7940(m, b+36, b+496, oo, op, oq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[569]))) = dr
	if dr == dq {
		goto a
	}
	bb = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = or
	os = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[99])))
	ou = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[571])))
	ov = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[572])))
	ds = Fn7940(m, b+32, b+496, ot, ou, ov, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[573]))) = ds
	if ds == 0 {
		goto a
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dt
	bl = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[99])))
	oy = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[575])))
	oz = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[576])))
	du = Fn7940(m, b+28, b+496, ox, oy, oz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[577]))) = du
	if du == dt {
		goto a
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dv
	bm = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[99])))
	oC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[579])))
	oD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[580])))
	dw = Fn7940(m, b+24, b+496, oB, oC, oD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[581]))) = dw
	if dw == dv {
		goto a
	}
	C = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	oJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[584])))
	oK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[585])))
	dx = Fn7940(m, b+20, b+496, oI, oJ, oK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[586]))) = dx
	if dx == 0 {
		goto a
	}
	bc = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[99])))
	oO = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[589])))
	oP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[590])))
	dy = Fn7940(m, b+16, b+496, oN, oO, oP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[591]))) = dy
	if dy == 0 {
		goto a
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dz
	bn = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[592])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[99])))
	oS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[593])))
	oT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[594])))
	dA = Fn7940(m, b+12, b+496, oR, oS, oT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[595]))) = dA
	if dA == dz {
		goto a
	}
	l = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	o1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[425])))
	o2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[600])))
	dB = Fn7940(m, b+8, b+496, o0, o1, o2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[601]))) = dB
	if dB == 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		bd = 0
		goto b
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	bo = 0
	if dD == bo {
		dG = bo
		goto c
	}
	bd = bo
b:
	m.G0 = b + 544
	return bd
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bd = dG
	goto b
a:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		bd = bq
		goto b
	}
	bp = -1
	dF = dE + bp
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		bd = bp
		goto b
	}
	dG = bp
	goto c
}
func Fn8808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, ks, b, eg, bm, kt, ku, kv, eh, cH, kw, kx, cI, ei, ej, ek int32
	var el, bQ, ky, cJ, aq, kz, em, cK, en, cL, eo, kA, aH, aI, aJ, ep int32
	var kB, cM, bn, kC, kD, eq, er, kE, kF, cN, bR, aK, kG, kH, kI, es int32
	var aL, et, cO, kJ, kK, kL, kM, bo, eu, ev, ew, bS, bp, ex, ey, kN int32
	var kO, kP, kQ, kR, kS, aM, ez, eA, eB, eC, eD, eE, eF, F, eG, c int32
	var bq, kT, kU, kV, kW, eH, eI, eJ, bT, kX, kY, eK, eL, eM, cP, cQ int32
	var eN, kZ, eO, bU, cR, eP, eQ, eR, q, r, ar, ab, k0, k1, eS, k2 int32
	var cS, eT, cT, eU, eV, cU, bV, cV, eW, k3, k4, k5, eX, eY, cW, s int32
	var eZ, e0, k6, k7, e1, e2, cX, e3, k8, e4, cY, e5, e6, br, k9, la int32
	var lb, lc, cZ, e7, e8, e9, ld, le, lf, c0, fa, c1, fb, fc, fd, lg int32
	var G, bW, fe, ff, c2, lh, c3, bX, fg, fh, fi, fj, bY, li, fk, lj int32
	var lk, fl, fm, t, fn, fo, fp, u, fq, fr, fs, ll, ft, lm, ln, aN int32
	var aO, fu, fv, c4, c5, fw, fx, bZ, ac, as, b0, bs, fy, fz, fA, fB int32
	var fC, fD, fE, fF, lo, fG, lp, fH, c6, fI, fJ, lq, lr, ls, bt, lt int32
	var lu, aP, aQ, fK, fL, c7, c8, fM, fN, b1, ad, b2, b3, bu, fO, fP int32
	var fQ, fR, c9, fS, fT, fU, fV, fW, fX, I, fY, fZ, lv, f0, lw, lx int32
	var aR, aS, f1, f2, da, db, f3, f4, at, b4, b5, ae, bv, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, ly, gd, lz, ge, dc, bw, lA, lB, aT, aU, gf int32
	var gg, dd, de, gh, gi, au, b6, b7, af, bx, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, R, lC, lD, aV, b8, df, S, gu, gv, gw, b9, gx int32
	var lE, lF, gy, gz, lG, lH, gA, gB, gC, dg, dh, gD, lI, gE, di, ca int32
	var dj, cb, dk, g, f, h, y, ag, lJ, lK, gF, lL, dl, gG, dm, gH int32
	var gI, dn, cc, do, gJ, lM, lN, lO, gK, gL, v, ah, gM, lP, lQ, gN int32
	var gO, dp, gP, lR, gQ, dq, gR, gS, by, lS, lT, lU, lV, dr, gT, gU int32
	var gV, lW, lX, lY, ds, gW, dt, gX, gY, gZ, lZ, H, cd, g0, g1, g2 int32
	var du, l6, dv, ce, g3, g4, g5, g6, cf, l7, g7, l8, l9, g8, g9, w int32
	var ha, hb, hc, d, hd, he, hf, ma, hg, mb, mc, aW, aX, hh, hi, dw int32
	var dx, hj, hk, av, cg, ai, ch, bz, hl, hm, hn, ho, hp, hq, hr, hs int32
	var md, ht, me, hu, dy, hv, hw, mf, mg, mh, bA, mi, mj, aY, aZ, hx int32
	var hy, dz, dA, hz, hA, aw, aj, ci, cj, bB, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, e, hL, mk, hM, hN, ml, mm, a0, a1, hO, hP, dB int32
	var dC, hQ, hR, ak, ax, ck, cl, ay, hS, hT, hU, hV, bC, hW, hX, mn int32
	var mo, a2, dD, T, hY, hZ, h0, cm, h1, mp, mq, h2, h3, h4, mr, ms int32
	var a3, a4, h5, h6, dE, dF, h7, h8, al, az, cn, co, aA, h9, ia, ib int32
	var ic, bD, id, ie, mt, mu, a5, dG, U, ig, ih, ii, cp, ij, mv, mw int32
	var ik, il, bE, mx, dH, aB, my, im, dI, in, dJ, io, mz, aC, J, K int32
	var mA, am, mB, mC, mD, mE, mF, ip, mG, mH, iq, ir, is, dK, it, iu int32
	var mI, iv, iw, ix, mJ, mK, iy, iz, a6, mL, mM, a7, bF, iA, iB, dL int32
	var dM, iC, iD, aD, bG, cq, cr, a8, iE, iF, iG, iH, dN, iI, iJ, dO int32
	var mN, mO, a9, ba, iK, iL, mP, iM, iN, mQ, dP, mR, mS, dQ, cs, aE int32
	var L, an, mT, mU, iO, mV, dR, iP, dS, iQ, iR, dT, ct, dU, iS, mW int32
	var mX, mY, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, x, i4, i5 int32
	var i6, i7, mZ, i8, m0, m1, bb, bc, i9, ja, dV, dW, jb, jc, ao, aF int32
	var cu, cv, bH, jd, je, jf, jg, jh, ji, jj, jk, m2, jl, m3, jm, jn int32
	var bd, m4, m5, m6, m7, be, bf, jo, jp, dX, dY, jq, jr, ap, aG, cw int32
	var cx, bI, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, V, m8, m9, bg int32
	var dZ, d0, W, jC, jD, jE, cy, jF, na, nb, jG, jH, jI, jJ, jK, jL int32
	var bh, bi, bj, nc, nd, d1, jM, d2, d3, jN, jO, z, A, B, C, D int32
	var jP, cz, jQ, jR, jS, jT, jU, jV, d4, d5, X, Y, Z, aa, jW, bJ int32
	var bK, cA, d6, d7, jX, d8, d9, jY, N, O, P, Q, jZ, i, j, k int32
	var l, n, o, p, j0, j1, bL, ea, bk, eb, ec, bl, ed, ee, ef, cB int32
	var j2, j3, cC, j4, j5, cD, j6, j7, cE, j8, j9, cF, ka, kb, kc, kd int32
	var ke, kf, kg, cG, kh, bM, bN, bO, bP, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr int32
	_, _, _, _, _, _ = lc, lf, ls, lV, lY, mh
	E = 0
	ks = m.G0
	b = ks - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eg {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
bB:
	bm = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[602])))
	kv = m.Env.PyObject_HasAttrWithError(m, l0, ku)
	a = m.M
	switch kv + 1 {
	case 0:
		ea = l0
		bk = E
		eb = bm
		ec = 1140
		bl = bm
		ed = bm
		ee = bm
		ef = bm
		goto am
	case 1:
		goto bC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eh + 1
bD:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	cI = m.Env.PyObject_VectorcallMethod(m, kx, b+96, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if cI != 0 {
		goto bE
	}
	j0 = cH
	j1 = 1141
bF:
	bL = 0
	ea = l0
	bk = j0
	eb = bL
	ec = j1
	bl = bL
	ed = bL
	ee = bL
	ef = bL
am:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cB == 0 {
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j2 {
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j3
	if j3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
o:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cC == 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < j4 {
		goto p
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = j5
	if j5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
p:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cD == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
q:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cE == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
r:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cF == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
s:
	if bl == 0 {
		goto t
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kc {
		goto t
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kd
	if kd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	if bk == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	kg = m.G1
	Fn8555(m, kg+53315, ec, kg+2168)
	a = m.M
	cG = ea
	kh = 0
	bM = eb
	bN = ed
	bO = ee
	bP = ef
bG:
	if bP == 0 {
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ki {
		goto v
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kj
	if kj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
v:
	if bO == 0 {
		goto w
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kk {
		goto w
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kl
	if kl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
w:
	if bM == 0 {
		goto x
	}
	km = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
x:
	if bN == 0 {
		goto y
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ko {
		goto y
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kp
	if kp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
y:
	kq = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kq {
		goto ao
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kr
	if kr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ao:
	m.G0 = b + 160
	return kh
ap:
	eG = 0
	c = m.Env.PyList_New(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	if c != 0 {
		goto bH
	}
	bq = 0
	i = eG
	j = bq
	k = 1158
	l = bq
	n = bq
	o = bq
	p = bq
a:
	ea = F
	bk = i
	eb = j
	ec = k
	bl = l
	ed = n
	ee = o
	ef = p
	goto am
bC:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cJ = ky
bI:
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if aq == 0 {
		goto bJ
	}
	kz = m.G5
	if aq != kz {
		goto bK
	}
bJ:
	em = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if em != 0 {
		cJ = em
		goto bI
	}
	cK = 0
	aH = cK
	aI = cK
	aJ = cK
bL:
	ep = 1148
	kB = m.Env.PyObject_Size(m, l0)
	a = m.M
	switch kB + 1 {
	case 0:
		bR = ep
		goto aq
	case 1:
		goto ar
	default:
	}
	cM = 0
	bn = Fn8709(m, l0, cM, cM)
	a = m.M
	if bn == cM {
		bR = ep
		goto aq
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if kD&67108864 != 0 {
		goto ar
	}
	kE = m.G13
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	cN = 0
	Fn8588(m, kF, cN, cN, cN)
	a = m.M
	bR = 1149
aq:
	aK = 0
	Fn8517(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	Fn8517(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	kG = m.G13
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn8704(m, bQ, kH)
	a = m.M
	if kI == aK {
		ez = bR
		goto bM
	}
	es = m.G1
	Fn8555(m, es+53315, bR, es+2168)
	a = m.M
	Fn8696(m, bQ, b+156, b+152, b+148)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < et {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = et + 1
bN:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kK
	kL = m.G13
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bo = Fn8545(m, kM, b+100, -2147483647)
	a = m.M
	Fn8517(m, cO)
	a = m.M
	if bo == cO {
		goto z
	}
	eu = 0
	Fn8588(m, bo, eu, eu, aL)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	bS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn8517(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp
	Fn8517(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	Fn8809(m, bS, b+124, b+120, b+116)
	a = m.M
	Fn8696(m, bS, b+136, b+132, b+128)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ex {
		goto at
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ey
	if ey != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
at:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8705(m, bS, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8578(m, bS, kQ, kR, kS)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	ez = 1155
bM:
	Fn8705(m, bQ, aH, aJ, aI)
	a = m.M
	j0 = aK
	j1 = ez
	goto bF
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	F = cI
	goto ap
bK:
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = en + 1
bO:
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eo {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eo + 1
bP:
	kA = m.Env.PyException_GetTraceback(m, aq)
	a = m.M
	aH = cL
	aI = kA
	aJ = aq
	goto bL
ar:
	if aH == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eA {
		goto A
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eB
	if eB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	if aJ == 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
B:
	if aI == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	F = l0
	goto ap
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kT = m.G11
	if l1 == kT {
		goto av
	}
	kU = m.G12
	if l1 == kU {
		goto av
	}
	kV = m.G5
	if l1 != kV {
		goto bQ
	}
av:
	kW = m.G11
	eJ = base.B2i32(l1 == kW)
bR:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if eJ != 0 {
		goto bS
	}
	kX = m.G20
	if bT == kX {
		goto bT
	}
	kY = m.G21
	if bT != kY {
		goto bU
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	eK = 0
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		bU = eK
		cR = eK
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eL + 1
	eM = 0
	bU = eM
	cR = eM
aw:
	eP = b + 100
	eQ = b + 96 | 4
	eR = 0
	q = eR
	r = eR
	ar = cR
bV:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU != 0 {
		goto bW
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	k1 = m.G20
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if k0 != k1 {
		goto bX
	}
	if eS <= ar {
		goto l
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(k2+ar<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eT < 1073741824 {
		eV = eT
		cU = cS
		goto ax
	}
	bV = cS
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	s = bV
	eZ = ar + 1
bY:
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k6 = m.G21
	if e0 == k6 {
		goto bZ
	}
	k7 = m.G20
	if e0 != k7 {
		goto b0
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e1 != 2 {
		br = e1
		goto az
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < e3 {
		e4 = e2
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = e3 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e4 = k8
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e5 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cY
aA:
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		goto aB
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	t = lg
b3:
	if r == 0 {
		goto D
	}
	fn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fn {
		goto D
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fo
	if fo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fp
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == fp {
		goto E
	}
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fq {
		goto E
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fr
	if fr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	fs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+87)))
	if ll&8 == 0 {
		goto b4
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ft {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ft + 1
b5:
	lm = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ln = m.G28
	if lm == ln {
		goto b6
	}
	bZ = eP
	ac = 0
	as = l5
	b0 = -2147483646
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	bs = Fn8545(m, as, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	if ac == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto G
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aC:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fC
	if bs != 0 {
		goto b7
	}
	d8 = fC
	d9 = 1162
aD:
	jY = 0
	i = d8
	j = u
	k = d9
	l = jY
	n = jY
	o = t
	p = c
	goto a
c:
	jZ = 0
	i = N
	j = O
	k = P
	l = jZ
	n = jZ
	o = Q
	p = c
	goto a
aE:
	N = 0
	O = q
	P = 1160
	Q = r
	goto c
H:
	jX = 0
	i = d6
	j = u
	k = d7
	l = jX
	n = jX
	o = I
	p = c
	goto a
f:
	cA = 0
	i = bJ
	j = cA
	k = bK
	l = cA
	n = cA
	o = cA
	p = c
	goto a
bQ:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bR
	}
	bJ = eH
	bK = 1159
	goto f
aF:
	jW = 0
	i = jW
	j = g
	k = 1172
	l = jW
	n = f
	o = h
	p = c
	goto a
d:
	i = X
	j = Y
	k = Z
	l = 0
	n = f
	o = aa
	p = c
	goto a
I:
	i = d4
	j = d
	k = d5
	l = 0
	n = f
	o = w
	p = c
	goto a
b:
	jP = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = aC
	if cz == 0 {
		goto J
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jQ {
		goto J
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jR
	if jR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	jS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jS {
		goto K
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jT
	if jT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	jU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jU {
		goto L
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jV
	if jV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = z
	j = D
	k = A
	l = B
	n = C
	o = e
	p = c
	goto a
aG:
	z = 0
	A = jN
	B = jO
	C = f
	D = d
	goto b
M:
	z = d2
	A = d3
	B = 0
	C = x
	D = d
	goto b
g:
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[604])))
	d1 = m.Env.PyUnicode_Join(m, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	if d1 != 0 {
		goto b8
	}
	jM = 0
	i = jM
	j = bh
	k = 1200
	l = jM
	n = bi
	o = bj
	p = c
	goto a
aH:
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
	bh = jJ
	bi = jK
	bj = jL
	goto g
bS:
	lG = m.G20
	if bT == lG {
		goto b9
	}
	lH = m.G21
	if bT != lH {
		goto ca
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	gA = 0
	gB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gB {
		di = gA
		ca = gA
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gB + 1
	gC = 0
	di = gC
	ca = gC
aI:
	dj = b + 100
	cb = b + 96 | 4
	dk = 0
	g = dk
	f = dk
	h = dk
	y = di
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ca != 0 {
		goto cb
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lK = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if lJ != lK {
		goto cc
	}
	if gF <= y {
		goto m
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(lL+y<<2)))
	gG = *(*int32)(unsafe.Add(a, uint32(dl)))
	if gG < 1073741824 {
		gI = gG
		dn = dl
		goto aJ
	}
	cc = dl
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	v = cc
	ah = y + 1
cd:
	gM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = m.G21
	if gM == lP {
		goto ce
	}
	lQ = m.G20
	if gM != lQ {
		goto cf
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gN != 2 {
		by = gN
		goto aL
	}
	gO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gP {
		gQ = gO
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gP + 1
	lR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gQ = lR
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = gR + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
aM:
	gY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gY {
		goto aN
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gZ
	if gZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = lZ
ci:
	if h == 0 {
		goto N
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hc
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == hc {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hd {
		goto O
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = he
	if he != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	hf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+87)))
	if ma&8 == 0 {
		goto cj
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hg {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hg + 1
ck:
	mb = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mc = m.G28
	if mb == mc {
		goto cl
	}
	av = l5
	cg = dj
	ai = 0
	ch = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	bz = Fn8545(m, av, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	if ai == 0 {
		goto Q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto Q
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hn {
		goto aO
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ho
	if ho != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aO:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hp
	if bz != 0 {
		goto cm
	}
	d4 = hp
	d5 = 1174
	goto I
bU:
	cP = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cP
	cQ = 0
	eN = 1160
	if cP == cQ {
		bJ = cQ
		bK = eN
		goto f
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kZ)+112))
	if eO == 0 {
		bJ = cQ
		bK = eN
		goto f
	}
	bU = eO
	cR = -1
	goto aw
l:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		bh = q
		bi = 0
		bj = r
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY
	cW = 0
	if eY == cW {
		jI = ab
		jJ = q
		jK = cW
		jL = r
		goto aH
	}
	bh = q
	bi = cW
	bj = r
	goto g
bW:
	cV = m.T0[bU].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
	if cV != 0 {
		s = cV
		eZ = ar
		goto bY
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto l
	}
	k3 = m.G37
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn8577(m, eW, k4)
	a = m.M
	if k5 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eV + 1
	bV = cU
	goto ay
bX:
	if eS <= ar {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ab+ar<<2+16)))
	eU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eU {
		bV = cT
		goto ay
	}
	eV = eU
	cU = cT
	goto ax
h:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+87)))
	if lv&8 == fY {
		goto cn
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = f0 + 1
co:
	lw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lx = m.G28
	if lw == lx {
		goto cp
	}
	at = l5
	b4 = eP
	b5 = -2147483646
	ae = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	bv = Fn8545(m, at, b4, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	if ae == 0 {
		goto S
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		goto aP
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	if bv != 0 {
		goto cq
	}
	d6 = f9
	d7 = 1167
	goto H
aQ:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = fX
	goto h
aR:
	lt = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lu = m.G28
	if lt == lu {
		goto cr
	}
	b1 = -2147483644
	ad = 0
	b2 = eQ
	b3 = l5
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	bu = Fn8545(m, b3, b2, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	if ad == 0 {
		goto U
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP
	if fP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fQ {
		goto aS
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fR
	if fR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aT:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fU
	if bu != 0 {
		goto cs
	}
	d8 = fU
	d9 = 1164
	goto aD
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	fI = m.G1
	if bX != 0 {
		goto cu
	}
	fJ = 18628
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI + fJ
	lq = m.G38
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, fI+37992, b+32)
	a = m.M
	N = bY
	O = q
	P = bW
	Q = r
	goto c
b0:
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	bW = 1160
	if G != 0 {
		goto cw
	}
	N = 0
	O = q
	P = bW
	Q = r
	goto c
cx:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	fa = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fa + 1
cy:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	fb = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fb + 1
	goto aA
az:
	if br < 3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	k9 = m.G1
	la = m.G38
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+88972, b)
	a = m.M
	goto aE
bZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e6 == 2 {
		goto cx
	}
	br = e6
	goto az
cz:
	cZ = 0
	e7 = 1160
	if br < cZ {
		N = cZ
		O = q
		P = e7
		Q = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	e8 = m.G1
	if br == 1 {
		goto cA
	}
	e9 = 18628
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e8 + e9
	ld = m.G38
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, e8+37992, b+16)
	a = m.M
	N = cZ
	O = q
	P = e7
	Q = r
	goto c
cA:
	e9 = 89434
	goto cB
cw:
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fe {
		goto aU
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ff
	if ff != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aU:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c2
	lh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(lh)+112))
	bX = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	if bX == c2 {
		fh = c2
		goto cC
	}
	fg = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fg
	if fg != 0 {
		goto cD
	}
	fh = 1
cC:
	fi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fi {
		goto aV
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fj
	if fj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aV:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	li = Fn8717(m)
	a = m.M
	if li == bY {
		goto ct
	}
	N = bY
	O = q
	P = bW
	Q = r
	goto c
cD:
	fk = 0
	lj = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	lk = Fn8715(m, lj, 2)
	a = m.M
	if lk < fk {
		N = fk
		O = q
		P = bW
		Q = r
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fl {
		goto aW
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	t = bX
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fF {
		fG = fs
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = fF + 1
	lo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fG = lo
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	lp = m.G10
	if fG != lp {
		goto cF
	}
	fH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fH {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fH + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	bt = t
	goto aR
b6:
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
cH:
	fv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	c4 = 3
	c5 = b + 96
	fw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fw {
		bZ = c5
		ac = aN
		as = aO
		b0 = c4
		goto F
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fx
	if fx != 0 {
		bZ = c5
		ac = aN
		as = aO
		b0 = c4
		goto F
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	bZ = c5
	ac = aN
	as = aO
	b0 = c4
	goto F
b7:
	fD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fD {
		I = bs
		goto h
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fE
	if fE == 0 {
		fX = bs
		goto aQ
	}
	I = bs
	goto h
cF:
	c6 = m.Env.PyObject_Str(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	if c6 != 0 {
		bt = c6
		goto aR
	}
	d8 = 0
	d9 = 1164
	goto aD
cu:
	fJ = 89434
	goto cv
cr:
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK + 1
cJ:
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fL + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	c7 = 5
	c8 = b + 96
	fM = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fM {
		b1 = c7
		ad = aP
		b2 = c8
		b3 = aQ
		goto T
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fN
	if fN != 0 {
		b1 = c7
		ad = aP
		b2 = c8
		b3 = aQ
		goto T
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	b1 = c7
	ad = aP
	b2 = c8
	b3 = aQ
	goto T
cs:
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fV {
		I = bu
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		I = bu
		goto h
	}
	fX = bu
	goto aQ
i:
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[605])))
	aV = m.Env.PyNumber_Add(m, I, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	b8 = 0
	df = 1170
	if aV == b8 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	S = Fn8716(m, aV, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	if S == 0 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gu {
		goto aX
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gv
	if gv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gw <= b9 {
		goto aY
	}
	if b9 <= gw>>1 {
		goto aY
	}
	gx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gx {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gx + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9 + 1
	lE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lE+b9<<2))) = S
cM:
	gy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gy {
		goto aZ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gz
	if gz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	q = R
	r = I
	ar = eZ
	goto bV
a0:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	R = gt
	goto i
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gc {
		gd = fZ
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gc + 1
	ly = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gd = ly
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	lz = m.G10
	if gd != lz {
		goto cO
	}
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ge + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	bw = u
cQ:
	lA = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lB = m.G28
	if lA == lB {
		goto cR
	}
	au = l5
	b6 = -2147483644
	b7 = eQ
	af = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	bx = Fn8545(m, au, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	if af == 0 {
		goto W
	}
	gj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gj {
		goto W
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gk
	if gk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gl {
		goto a1
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gm
	if gm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gn {
		goto a2
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gp
	if gp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gq
	if bx != 0 {
		goto cS
	}
	d6 = gq
	d7 = 1169
	goto H
cp:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f1 + 1
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f2 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = f2 + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	da = 3
	db = b + 96
	f3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f3 {
		at = aS
		b4 = db
		b5 = da
		ae = aR
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = f4
	if f4 != 0 {
		at = aS
		b4 = db
		b5 = da
		ae = aR
		goto R
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	at = aS
	b4 = db
	b5 = da
	ae = aR
	goto R
cq:
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		R = bv
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gb
	if gb == 0 {
		gt = bv
		goto a0
	}
	R = bv
	goto i
cO:
	dc = m.Env.PyObject_Str(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dc
	if dc != 0 {
		bw = dc
		goto cQ
	}
	d6 = 0
	d7 = 1169
	goto H
cR:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gf {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gf + 1
cV:
	gg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gg {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	dd = 5
	de = b + 96
	gh = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gh {
		au = aU
		b6 = dd
		b7 = de
		af = aT
		goto V
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = gi
	if gi != 0 {
		au = aU
		b6 = dd
		b7 = de
		af = aT
		goto V
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	au = aU
	b6 = dd
	b7 = de
	af = aT
	goto V
cS:
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		R = bx
		goto i
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	if gs != 0 {
		R = bx
		goto i
	}
	gt = bx
	goto a0
aY:
	lF = m.Env.PyList_Append(m, c, S)
	a = m.M
	if lF == -1 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	goto cM
ca:
	dg = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	dh = 0
	gD = 1172
	if dg == dh {
		bJ = dh
		bK = gD
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(lI)+112))
	if gE == 0 {
		bJ = dh
		bK = gD
		goto f
	}
	di = -1
	ca = gE
	goto aI
m:
	gK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gK {
		bh = g
		bi = f
		bj = h
		goto g
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gL
	if gL != 0 {
		bh = g
		bi = f
		bj = h
		goto g
	}
	jI = ag
	jJ = g
	jK = f
	jL = h
	goto aH
cb:
	do = m.T0[ca].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do
	if do != 0 {
		v = do
		ah = y
		goto cd
	}
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto m
	}
	lM = m.G37
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = Fn8577(m, gJ, lN)
	a = m.M
	if lO == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(dn))) = gI + 1
	cc = dn
	goto aK
cc:
	if gF <= y {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag+y<<2+16)))
	gH = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gH {
		cc = dm
		goto aK
	}
	gI = gH
	dn = dm
	goto aJ
j:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hL
	mk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if hM&134217728 == hL {
		goto cX
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hN {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hN + 1
cY:
	ml = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mm = m.G28
	if ml == mm {
		goto cZ
	}
	ak = 0
	ax = l5
	ck = dj
	cl = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	ay = Fn8545(m, ax, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	if ak == 0 {
		goto Y
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hS {
		goto Y
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hT
	if hT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto a3
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a3:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	if ay != 0 {
		goto c0
	}
	i = bC
	j = d
	k = 1179
	l = 0
	n = f
	o = e
	p = c
	goto a
a4:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = hK
	goto j
a5:
	mi = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mj = m.G28
	if mi == mj {
		goto c1
	}
	aw = l5
	aj = 0
	ci = cb
	cj = -2147483644
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	bB = Fn8545(m, aw, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	if aj == 0 {
		goto aa
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto aa
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hD {
		goto a6
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hE
	if hE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hF {
		goto a7
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hG
	if hG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a7:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hH
	if bB != 0 {
		goto c2
	}
	d4 = hH
	d5 = 1176
	goto I
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g4
	hv = m.G1
	if ce != 0 {
		goto c4
	}
	hw = 18628
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv + hw
	mf = m.G38
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, hv+37992, b+80)
	a = m.M
	i = cf
	j = g
	k = cd
	l = 0
	n = f
	o = h
	p = c
	goto a
cf:
	H = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	cd = 1172
	if H != 0 {
		goto c6
	}
	g0 = 0
	i = g0
	j = g
	k = cd
	l = g0
	n = f
	o = h
	p = c
	goto a
c7:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	gW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gW {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gW + 1
c8:
	dt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	gX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gX + 1
	goto aM
aL:
	if by < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lS = m.G1
	lT = m.G38
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, lS+88972, b+48)
	a = m.M
	goto aF
ce:
	gS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gS == 2 {
		goto c7
	}
	by = gS
	goto aL
c9:
	dr = 0
	gT = 1172
	if by < dr {
		X = dr
		Y = g
		Z = gT
		aa = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	gU = m.G1
	if by == 1 {
		goto da
	}
	gV = 18628
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU + gV
	lW = m.G38
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, gU+37992, b+64)
	a = m.M
	i = dr
	j = g
	k = gT
	l = 0
	n = f
	o = h
	p = c
	goto a
da:
	gV = 89434
	goto db
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		goto a8
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = du
	l6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(l6)+112))
	ce = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	if ce == du {
		g4 = du
		goto dc
	}
	g3 = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g3
	if g3 != 0 {
		goto dd
	}
	g4 = 1
dc:
	g5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g5 {
		goto a9
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g6
	if g6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cf
	l7 = Fn8717(m)
	a = m.M
	if l7 == cf {
		goto c3
	}
	X = cf
	Y = g
	Z = cd
	aa = h
	goto d
dd:
	g7 = 0
	l8 = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	l9 = Fn8715(m, l8, 2)
	a = m.M
	if l9 < g7 {
		X = g7
		Y = g
		Z = cd
		aa = h
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g8 {
		goto ba
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g9
	if g9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	w = ce
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hs {
		ht = hf
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hs + 1
	md = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = md
de:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l5
	me = m.G10
	if ht != me {
		goto df
	}
	hu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hu {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hu + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	bA = w
	goto a5
cl:
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hh {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hh + 1
dh:
	hi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hi {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hi + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	dw = 3
	dx = b + 96
	hj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hj {
		av = aX
		cg = dx
		ai = aW
		ch = dw
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hk
	if hk != 0 {
		av = aX
		cg = dx
		ai = aW
		ch = dw
		goto P
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	av = aX
	cg = dx
	ai = aW
	ch = dw
	goto P
cm:
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		e = bz
		goto j
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr == 0 {
		hK = bz
		goto a4
	}
	e = bz
	goto j
df:
	dy = m.Env.PyObject_Str(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dy
	if dy != 0 {
		bA = dy
		goto a5
	}
	d4 = 0
	d5 = 1176
	goto I
c4:
	hw = 89434
	goto c5
c1:
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hx {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hx + 1
dj:
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hy {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ
	dz = 5
	dA = b + 96
	hz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hz {
		aw = aZ
		aj = aY
		ci = dA
		cj = dz
		goto Z
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hA
	if hA != 0 {
		aw = aZ
		aj = aY
		ci = dA
		cj = dz
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	aw = aZ
	aj = aY
	ci = dA
	cj = dz
	goto Z
c2:
	hI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hI {
		e = bB
		goto j
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hJ
	if hJ != 0 {
		e = bB
		goto j
	}
	hK = bB
	goto a4
cX:
	if hM&268435456 == 0 {
		goto dl
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h4 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h4 + 1
dm:
	mr = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ms = m.G28
	if mr == ms {
		goto dn
	}
	al = 0
	az = l5
	cn = cb
	co = -2147483644
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	aA = Fn8545(m, az, cn, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	if al == 0 {
		goto ac
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h9 {
		goto ac
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ia
	if ia != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ib {
		goto bb
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ic
	if ic != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	if aA != 0 {
		goto do
	}
	i = bD
	j = d
	k = 1182
	l = 0
	n = f
	o = e
	p = c
	goto a
cZ:
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hO {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hO + 1
dp:
	hP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hP {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hP + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	dB = 3
	dC = b + 96
	hQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hQ {
		ak = a0
		ax = a1
		ck = dC
		cl = dB
		goto X
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hR
	if hR != 0 {
		ak = a0
		ax = a1
		ck = dC
		cl = dB
		goto X
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ak = a0
	ax = a1
	ck = dC
	cl = dB
	goto X
c0:
	hW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hW {
		goto bc
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hX
	if hX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bc:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[605])))
	a2 = m.Env.PyNumber_Add(m, e, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	dD = 1180
	if a2 == 0 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	T = Fn8716(m, a2, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	if T == 0 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hY {
		goto bd
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hZ
	if hZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h0 <= cm {
		goto be
	}
	if cm <= h0>>1 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cm + 1
	mp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mp+cm<<2))) = T
ds:
	h2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h2 {
		goto bf
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h3
	if h3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	g = ay
	h = e
	y = ah
	goto e
be:
	mq = m.Env.PyList_Append(m, c, T)
	a = m.M
	if mq == -1 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	goto ds
dl:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	dH = mx
dt:
	aB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aB == 0 {
		goto du
	}
	my = m.G5
	if aB != my {
		goto dv
	}
du:
	im = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if im != 0 {
		dH = im
		goto dt
	}
	dI = 0
	aC = dI
	J = dI
	K = dI
dw:
	mA = m.Env.PyObject_Size(m, d)
	a = m.M
	if mA != -1 {
		goto dx
	}
	am = 0
	Fn8517(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	mB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8517(m, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	Fn8517(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	mC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn8517(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	mD = m.G13
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn8704(m, bE, mE)
	a = m.M
	if mF != 0 {
		goto dy
	}
	jN = 1187
	jO = am
	goto aG
dn:
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5 + 1
dz:
	h6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h6 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = h6 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	dE = 5
	dF = b + 96
	h7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h7 {
		al = a3
		az = a4
		cn = dF
		co = dE
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = h8
	if h8 != 0 {
		al = a3
		az = a4
		cn = dF
		co = dE
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	al = a3
	az = a4
	cn = dF
	co = dE
	goto ab
do:
	id = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < id {
		goto bg
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ie
	if ie != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[605])))
	a5 = m.Env.PyNumber_Add(m, e, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	dG = 1183
	if a5 == 0 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	U = Fn8716(m, a5, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	if U == 0 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ig {
		goto bh
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ih
	if ih != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ii <= cp {
		goto bi
	}
	if cp <= ii>>1 {
		goto bi
	}
	ij = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ij {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ij + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mv+cp<<2))) = U
dC:
	ik = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ik {
		goto bj
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = il
	if il != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g = aA
	h = e
	y = ah
	goto e
bi:
	mw = m.Env.PyList_Append(m, c, U)
	a = m.M
	if mw == -1 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	goto dC
dv:
	in = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < in {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = in + 1
dD:
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < io {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = io + 1
dE:
	mz = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	aC = aB
	J = dJ
	K = mz
	goto dw
ad:
	aE = dQ
	L = f
dF:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs != 0 {
		goto dG
	}
	mT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mU = m.G20
	iO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if mT != mU {
		goto dH
	}
	if iO <= aE {
		goto n
	}
	mV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(mV+aE<<2)))
	iP = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iP < 1073741824 {
		iR = iP
		dT = dR
		goto bk
	}
	ct = dR
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	i3 = aE + 1
	x = ct
dI:
	if L == 0 {
		goto ae
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i4 {
		goto ae
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i5
	if i5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+87)))
	if mZ&8 == i6 {
		goto dJ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < i8 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = i8 + 1
dK:
	m0 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m1 = m.G28
	if m0 == m1 {
		goto dL
	}
	ao = 0
	aF = l5
	cu = dj
	cv = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	bH = Fn8545(m, aF, cu, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if ao == 0 {
		goto ag
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jd {
		goto ag
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = je
	if je != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jf {
		goto bm
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jg
	if jg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bm:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jh
	if bH != 0 {
		goto dM
	}
	d2 = jh
	d3 = 1196
	goto M
dy:
	iw = m.G1
	Fn8555(m, iw+53315, 1187, iw+2168)
	a = m.M
	Fn8696(m, bE, b+156, b+144, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ix {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ix + 1
dN:
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mK = m.G10
	if mJ != mK {
		goto dO
	}
	iy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iy {
		a6 = d
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iy + 1
	a6 = d
bn:
	mL = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mM = m.G28
	if mL == mM {
		goto dP
	}
	aD = l5
	bG = 0
	cq = -2147483644
	cr = cb
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a8 = Fn8545(m, aD, cr, cq)
	a = m.M
	Fn8517(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iE {
		goto bo
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iF
	if iF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bo:
	iG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iG {
		goto bp
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iH
	if iH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bp:
	dN = 0
	if a8 != 0 {
		goto dQ
	}
	jN = 1190
	jO = dN
	goto aG
dx:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mG = m.G20
	if ip == mG {
		goto dR
	}
	mH = m.G21
	if ip != mH {
		goto dS
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	iq = 0
	ir = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ir {
		dQ = iq
		cs = iq
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ir + 1
	is = 0
	dQ = is
	cs = is
	goto ad
dS:
	dK = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	it = 0
	iu = 1194
	if dK == 0 {
		z = it
		A = iu
		B = 0
		C = f
		D = d
		goto b
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if iv != 0 {
		dQ = -1
		cs = iv
		goto ad
	}
	z = it
	A = iu
	B = 0
	C = f
	D = d
	goto b
dO:
	iz = m.Env.PyObject_Str(m, d)
	a = m.M
	if iz != 0 {
		a6 = iz
		goto bn
	}
	z = l5
	A = 1190
	B = am
	C = f
	D = d
	goto b
dP:
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	bF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = iA + 1
dT:
	iB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iB {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iB + 1
dU:
	dL = 5
	dM = b + 96
	iC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < iC {
		aD = bF
		bG = a7
		cq = dL
		cr = dM
		goto ah
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = iD
	if iD != 0 {
		aD = bF
		bG = a7
		cq = dL
		cr = dM
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	aD = bF
	bG = a7
	cq = dL
	cr = dM
	goto ah
dQ:
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iI {
		goto bq
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ
	if iJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	dO = 1191
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[605])))
	a9 = m.Env.PyNumber_Add(m, e, mO)
	a = m.M
	if a9 == 0 {
		z = 0
		A = dO
		B = dN
		C = f
		D = a8
		goto b
	}
	ba = Fn8716(m, a9, a8)
	a = m.M
	if ba == 0 {
		z = 0
		A = dO
		B = a9
		C = f
		D = a8
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iK {
		goto br
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iL
	if iL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
br:
	mP = Fn8770(m, c, ba)
	a = m.M
	if mP == -1 {
		z = ba
		A = dO
		B = dN
		C = f
		D = a8
		goto b
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iM {
		goto bs
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iN
	if iN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bs:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn8517(m, mQ)
	a = m.M
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dP
	mR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn8517(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	mS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8517(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	Fn8705(m, bE, J, aC, K)
	a = m.M
	g = a8
	h = e
	y = ah
	goto e
n:
	iU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iU {
		goto bt
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iV
	if iV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bt:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iW
	if J == iW {
		goto ai
	}
	iX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iX {
		goto ai
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iY
	if iY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	if aC == 0 {
		goto aj
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iZ {
		goto aj
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i0
	if i0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aj:
	if K == 0 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i1 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i2
	if i2 != 0 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = d
	f = L
	h = e
	y = ah
	goto e
dG:
	dU = m.T0[cs].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dU
	if dU != 0 {
		i3 = aE
		x = dU
		goto dI
	}
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto n
	}
	mW = m.G37
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = Fn8577(m, iS, mX)
	a = m.M
	if mY != 0 {
		goto dV
	}
	iT = 0
	z = iT
	A = 1194
	B = iT
	C = L
	D = d
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(dT))) = iR + 1
	ct = dT
	goto bl
dH:
	if iO <= aE {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(an+aE<<2+16)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iQ {
		ct = dS
		goto bl
	}
	iR = iQ
	dT = dS
	goto bk
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
k:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[605])))
	bg = m.Env.PyNumber_Add(m, e, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	dZ = 0
	d0 = 1199
	if bg != 0 {
		goto dW
	}
	z = dZ
	A = d0
	B = 0
	C = V
	D = d
	goto b
bu:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	V = jB
	goto k
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jk {
		jl = i7
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jk + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jl = m2
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	m3 = m.G10
	if jl != m3 {
		goto dY
	}
	jm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jm {
		bd = x
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jm + 1
	bd = x
bv:
	m4 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m5 = m.G28
	if m4 == m5 {
		goto dZ
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ap = m7
	aG = m6
	cw = cb
	cx = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	bI = Fn8545(m, aG, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	if ap == 0 {
		goto al
	}
	js = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < js {
		goto al
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jt
	if jt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ju {
		goto bw
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jv
	if jv != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bw:
	jw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bx:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jy
	if bI != 0 {
		goto d0
	}
	d2 = jy
	d3 = 1198
	goto M
dL:
	bb = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = i9 + 1
d1:
	ja = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ja {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ja + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bc
	dV = 3
	dW = b + 96
	jb = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jb {
		ao = bb
		aF = bc
		cu = dW
		cv = dV
		goto af
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = jc
	if jc != 0 {
		ao = bb
		aF = bc
		cu = dW
		cv = dV
		goto af
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ao = bb
	aF = bc
	cu = dW
	cv = dV
	goto af
dM:
	ji = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ji {
		V = bH
		goto k
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jj
	if jj == 0 {
		jB = bH
		goto bu
	}
	V = bH
	goto k
dY:
	jn = m.Env.PyObject_Str(m, x)
	a = m.M
	if jn != 0 {
		bd = jn
		goto bv
	}
	d2 = 0
	d3 = 1198
	goto M
dZ:
	be = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jo {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jo + 1
d3:
	jp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jp {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = jp + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	dX = 5
	dY = b + 96
	jq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jq {
		ap = be
		aG = bf
		cw = dY
		cx = dX
		goto ak
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = jr
	if jr != 0 {
		ap = be
		aG = bf
		cw = dY
		cx = dX
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ap = be
	aG = bf
	cw = dY
	cx = dX
	goto ak
d0:
	jz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jz {
		V = bI
		goto k
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jA
	if jA != 0 {
		V = bI
		goto k
	}
	jB = bI
	goto bu
dW:
	W = Fn8716(m, bg, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	if W == 0 {
		z = dZ
		A = d0
		B = 0
		C = V
		D = d
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jC {
		goto by
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jD
	if jD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jE <= cy {
		goto bz
	}
	if cy <= jE>>1 {
		goto bz
	}
	jF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jF {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jF + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cy + 1
	na = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(na+cy<<2))) = W
d6:
	jG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jG {
		goto bA
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jH
	if jH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	aE = i3
	L = V
	goto dF
bz:
	nb = m.Env.PyList_Append(m, c, W)
	a = m.M
	if nb != -1 {
		goto d6
	}
	z = dZ
	A = d0
	B = 0
	C = V
	D = d
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cG = F
	kh = d1
	bM = bh
	bN = bi
	bO = bj
	bP = c
	goto bG
L:
	i = z
	j = D
	k = A
	l = B
	n = C
	o = e
	p = c
	goto a
}
