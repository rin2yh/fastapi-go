//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p22"
	"unsafe"
)

func Fn4230(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4229(m, l0, l1, 0)
	return a
}
func Fn6679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b1, lM, b, c, lN, lO, e5, lP, lQ, lR, dC, e6, lS, dD, lT, b2 int32
	var e7, e8, lU, lV, lW, dE, dF, dG, e9, dH, dI, dJ, dK, dL, dM, fa int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, fb, lX, lY, dV, lZ, dW, dX, fc int32
	var dY, dZ, d0, d1, d2, fd, d3, d4, d5, d6, fe, ff, fg, fh, fi, fj int32
	var l3, l4, fk, l5, d7, d8, d9, fl, fm, fn, aN, l6, l7, cA, cB, fo int32
	var fp, fq, fr, bt, b3, fs, ft, ea, N, fu, fv, fw, fx, l8, fy, fz int32
	var a4, l9, fA, fB, fC, aO, fD, ma, fE, fF, a5, fG, fH, fI, cC, mb int32
	var fJ, a6, mc, cD, cE, fK, fL, fM, fN, bu, b4, fO, fP, eb, bv, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, md, cF, fY, fZ, cG, F, b5, f0, f1 int32
	var f2, me, ec, a7, mf, f3, ed, f4, ee, f5, mg, O, P, Q, mh, mi int32
	var f6, mj, mk, f7, ml, ef, mm, b6, f8, f9, mn, mo, mp, eg, mq, mr int32
	var a8, bw, ga, gb, ms, mt, b7, eh, gc, gd, aP, mu, mv, bx, b8, ge int32
	var gf, ei, ej, gg, gh, cH, aQ, a9, cI, ek, ba, gi, gj, gk, gl, gm int32
	var el, mw, gn, gp, bb, mx, gq, gr, my, mz, gs, aR, mA, gt, gu, bc int32
	var gv, gw, gx, cJ, mB, bd, gy, mC, cK, em, gz, gA, gB, gC, b9, by int32
	var gD, gE, en, bz, gF, gG, gH, gI, gJ, gK, gL, gM, mD, mE, cL, gN int32
	var gO, cM, ca, U, V, W, X, Y, gP, gQ, mF, eo, be, mG, gR, ep int32
	var gS, eq, gT, mH, aa, ab, ac, mI, mJ, gU, mK, mL, gV, mM, cN, gW int32
	var mN, mO, mP, gX, gY, mQ, mR, R, gZ, mS, mT, mU, bA, bB, g0, g1 int32
	var er, es, g2, g3, aS, bf, cO, cP, mV, mW, g4, bC, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, mX, cQ, hd, he, et, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, hf, hg, hh, hi, hj, hk, hl, cR, hm, hn, ho, mY, mZ, m0, cS int32
	var hp, hq, m1, m2, bg, bh, bi, bj, bk, eu, hr, hs, ev, ew, ex, ey int32
	var ez, eA, eB, eC, ht, hu, hv, hw, hx, hy, hz, hA, hB, aj, ak, al int32
	var am, an, ad, ao, ap, bL, cT, hC, hD, hE, m3, m4, m5, bM, m6, hF int32
	var m7, m8, m9, hG, na, nb, nc, nd, bl, hH, hI, hJ, hK, hL, hM, hN int32
	var ne, hO, nf, ng, hP, nh, aq, aT, cb, aU, aV, aW, bN, aX, aY, ni int32
	var nj, nk, nl, nm, eD, hQ, hR, nn, no, np, nq, eE, ax, bO, ay, az int32
	var aA, aB, aC, hS, cU, hT, hU, hV, hW, cV, hX, hY, cW, hZ, h0, h1 int32
	var cX, h2, h3, h4, cY, h5, h6, h7, cZ, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, ae, af, ag, S, ah, nr, im, ns, in, nt int32
	var nu, nv, io, nw, nx, ny, nz, bm, ip, iq, ir, is, it, iu, iv, nA int32
	var c0, iw, ix, c1, c2, eF, cc, c3, eG, c4, c5, c6, c7, iy, p, v int32
	var d, e, r, s, t, u, nB, iz, nC, nD, nE, iA, nF, eH, nG, cd int32
	var iB, iC, nH, nI, nJ, eI, ce, nK, iD, iE, iF, iG, iH, iI, nL, eJ int32
	var nM, cf, iJ, iK, nN, nO, nP, eK, aZ, nQ, nR, c8, c9, iL, iM, iN int32
	var iO, iP, cg, bP, iQ, nS, iR, ar, iS, iT, iU, iV, nT, nU, nV, nW int32
	var iW, iX, iY, iZ, i0, i1, i2, nX, eL, nY, ch, i3, i4, nZ, n0, n1 int32
	var eM, bn, n2, i5, n3, i6, n4, n5, Z, ci, i7, i8, eN, n6, n7, n8 int32
	var da, eO, i9, ja, jb, jc, jd, cj, je, jf, n9, jg, oa, db, jh, ji int32
	var jj, jk, jl, dc, jm, jn, jo, jp, ob, eP, oc, ck, jq, jr, od, oe int32
	var of, eQ, js, og, oh, oi, jt, ju, a0, oj, jv, eR, ok, jw, ol, om int32
	var bo, on, oo, dd, eS, jx, jy, jz, jA, cl, bQ, jB, jC, jD, bp, jE int32
	var jF, jG, jH, jI, jJ, op, jK, eT, oq, jL, or, os, jM, jN, jO, de int32
	var jP, ot, ou, ov, jQ, ow, aD, ox, oy, df, dg, jR, jS, jT, jU, bR int32
	var cm, jV, jW, oz, oA, oB, jX, bS, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, eU, j7, j8, cn, co, cp, bT, cq, cr, cs, ct, j9, ka, kb, kc int32
	var kd, ke, dh, kf, kg, g, h, f, i, j, k, l, n, o, di, kh int32
	var ki, D, G, q, C, as, E, H, I, J, dj, kj, kk, dk, kl, km int32
	var kn, oC, oD, oE, bU, oF, ko, oG, oH, oI, kp, oJ, oK, oL, oM, bq int32
	var kq, kr, ks, kt, ku, kv, kw, oN, kx, oO, ky, oP, oQ, a1, aE, at int32
	var B, bV, bW, cu, a2, a3, oR, oS, oT, oU, oV, eV, kz, kA, oW, oX int32
	var oY, oZ, eW, aF, au, aG, bX, aH, aI, kB, dl, kC, kD, kE, kF, dm int32
	var kG, kH, dn, kI, kJ, kK, do, kL, kM, kN, dp, kO, kP, kQ, dq, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, K, av, L, aJ int32
	var T, o0, k4, o1, k5, o2, o3, o4, k6, o5, o6, o7, o8, br, k7, k8 int32
	var k9, la, lb, lc, ld, o9, dr, le, lf, ds, dt, eX, cv, du, eY, lg int32
	var ai, aK, w, cw, pa, eZ, pb, pc, aL, lh, pd, pe, dv, e0, li, lj int32
	var lk, ll, e1, lm, cx, ln, pf, pg, lo, bY, lp, lq, lr, e2, ls, lt int32
	var lu, lv, lw, ph, y, z, x, A, dw, lx, ly, lz, lA, lB, lC, lD int32
	var bs, bZ, aM, b0, dx, lE, lF, dy, lG, lH, pi, lI, cy, dz, aw, pj int32
	var lJ, lK int32
	var e3, dA, cz, e4, lL, dB int64
	_, _, _, _, _ = mP, m0, nE, oi, ov
	b1 = 0
	lM = m.G0
	b = lM - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lN {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2:
		goto by
	case 3:
		goto bz
	case 4:
		goto bA
	case 5:
		goto bB
	case 6:
		goto bC
	case 7:
		goto bD
	case 8:
		goto bE
	default:
		lJ = b
		lK = b1
	}
bF:
	m.G0 = lJ + 112
	return lK
d:
	pj = *(*int32)(unsafe.Add(a, uint32(aw)+108))
	lJ = aw
	lK = pj
	goto bF
o:
	*(*int32)(unsafe.Add(a, uint32(cy)+56)) = -1
	Fn6244(m, cy)
	a = m.M
	aw = dz
	goto d
g:
	dx = *(*int32)(unsafe.Add(a, uint32(aM)+100))
	if dx == 0 {
		goto p
	}
	lE = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lE {
		goto p
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lF
	if lF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
p:
	dy = *(*int32)(unsafe.Add(a, uint32(aM)+96))
	if dy == 0 {
		goto q
	}
	lG = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < lG {
		goto q
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = lH
	if lH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
q:
	pi = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	if pi == 0 {
		cy = bs
		dz = aM
		goto o
	}
	Fn6671(m, 0)
	a = m.M
	lI = m.G1
	Fn6231(m, lI+45715, b0, lI+2714)
	a = m.M
	cy = bs
	dz = aM
	goto o
an:
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	bs = lz
	bZ = lA
	aM = lB
	b0 = lD
	goto g
b:
	dw = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if dw == 0 {
		bs = y
		bZ = z
		aM = x
		b0 = A
		goto g
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lx {
		bs = y
		bZ = z
		aM = x
		b0 = A
		goto g
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ly
	if ly != 0 {
		bs = y
		bZ = z
		aM = x
		b0 = A
		goto g
	}
	lz = y
	lA = z
	lB = x
	lC = dw
	lD = A
	goto an
k:
	pa = *(*int32)(unsafe.Add(a, uint32(cw)+28))
	if pa != 0 {
		goto bG
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(w)+100)) = eZ
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[0])))
	aL = Fn6204(m, pc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = aL
	lh = 192
	if aL == eZ {
		y = ai
		z = aK
		x = w
		A = lh
		goto b
	}
	pd = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	pe = m.G32
	if pd == pe {
		goto bH
	}
	e1 = eZ
	lm = w + 84
	cx = aL
	ln = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = e1
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = pg
	lo = 0
	bY = Fn6211(m, cx, lm, ln, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+104)) = bY
	Fn6136(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+100)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lp {
		goto ao
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lq
	if lq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ao:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = lr
	if bY == lr {
		y = ai
		z = aK
		x = w
		A = lh
		goto b
	}
	e2 = 0
	Fn6267(m, bY, e2, e2, e2)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ls {
		bs = ai
		bZ = aK
		aM = w
		b0 = 192
		goto g
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lt
	lu = 192
	if lt == 0 {
		lz = ai
		lA = aK
		lB = w
		lC = bY
		lD = lu
		goto an
	}
	bs = ai
	bZ = aK
	aM = w
	b0 = lu
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(cv)+104)) = 0
	if 1073741823 < eY {
		ai = ds
		aK = dt
		w = cv
		cw = du
		goto k
	}
	lg = eY + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lg
	if lg != 0 {
		ai = ds
		aK = dt
		w = cv
		cw = du
		goto k
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	ai = ds
	aK = dt
	w = cv
	cw = du
	goto k
e:
	if T == 0 {
		ai = K
		aK = av
		w = L
		cw = aJ
		goto k
	}
	o0 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[2])))
	o1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(o1)+64))
	if k5 != 0 {
		goto bJ
	}
	o2 = m.Env.PyObject_Call(m, T, k4, int32(0))
	a = m.M
	br = o2
aq:
	k7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k7 {
		goto ar
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = k8
	if k8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	k9 = 180
	if br == 0 {
		y = K
		z = av
		x = L
		A = k9
		goto b
	}
	la = Fn6676(m, K, br, L+108)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lb {
		goto as
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lc
	if lc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
as:
	if la == 1 {
		goto bK
	}
	if la != 0 {
		y = K
		z = av
		x = L
		A = k9
		goto b
	}
	ld = *(*int32)(unsafe.Add(a, uint32(L)+108))
	*(*int32)(unsafe.Add(a, uint32(L)+108)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(ld)))
	ds = K
	dt = av
	eX = ld
	cv = L
	du = aJ
	eY = o9
	goto ap
at:
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
	K = kY
	av = kZ
	L = k0
	aJ = k1
	T = k2
	goto e
bL:
	dn = *(*int32)(unsafe.Add(a, uint32(B)+96))
	if dn == 0 {
		goto r
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kI {
		goto r
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kJ
	if kJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
r:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(B)+96)) = kK
	do = *(*int32)(unsafe.Add(a, uint32(B)+100))
	if do == kK {
		goto s
	}
	kL = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < kL {
		goto s
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kM
	if kM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
s:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(B)+100)) = kN
	dp = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if dp == kN {
		goto t
	}
	kO = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kO {
		goto t
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kP
	if kP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
t:
	kQ = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = cu
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(B)+104)) = kR
	if dq == kR {
		goto u
	}
	kS = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kS {
		goto u
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kT
	if kT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	kU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kU {
		goto v
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kV
	if kV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if a3 == 0 {
		K = a1
		av = aE
		L = B
		aJ = bV
		T = bW
		goto e
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kW {
		K = a1
		av = aE
		L = B
		aJ = bV
		T = bW
		goto e
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kX
	if kX != 0 {
		K = a1
		av = aE
		L = B
		aJ = bV
		T = bW
		goto e
	}
	kY = a1
	kZ = aE
	k0 = B
	k1 = bV
	k2 = bW
	k3 = a3
	goto at
h:
	kB = *(*int32)(unsafe.Add(a, uint32(au)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = bX
	if dl == 0 {
		goto w
	}
	kC = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kC {
		goto w
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kD
	if kD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
w:
	if aH == 0 {
		goto x
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kE {
		goto x
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kF
	if kF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
x:
	dm = 180
	if aI == 0 {
		y = aF
		z = au
		x = aG
		A = dm
		goto b
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kG {
		y = aF
		z = au
		x = aG
		A = dm
		goto b
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kH
	if kH != 0 {
		y = aF
		z = au
		x = aG
		A = dm
		goto b
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	y = aF
	z = au
	x = aG
	A = dm
	goto b
y:
	oR = m.G26
	if at == oR {
		goto au
	}
	oS = m.G14
	if at == oS {
		goto au
	}
	oT = m.G5
	if at != oT {
		goto bM
	}
au:
	oU = m.G26
	eV = base.B2i32(at == oU)
bN:
	kz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kz {
		goto av
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kA
	if kA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if eV < 0 {
		aF = a1
		au = aE
		aG = B
		bX = cu
		aH = a2
		aI = a3
		goto h
	}
	if eV != 0 {
		goto bL
	}
	oW = m.Env.PyThreadState_Get(m)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(B)+96))
	oY = *(*int32)(unsafe.Add(a, uint32(B)+100))
	oZ = *(*int32)(unsafe.Add(a, uint32(B)+104))
	Fn6262(m, oW, oX, oY, oZ)
	a = m.M
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(B)+100)) = eW
	*(*int32)(unsafe.Add(a, uint32(B)+96)) = eW
	*(*int32)(unsafe.Add(a, uint32(B)+104)) = eW
	aF = a1
	au = aE
	aG = B
	bX = cu
	aH = a2
	aI = a3
	goto h
c:
	dj = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if dj == 0 {
		goto z
	}
	kj = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kj {
		goto z
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kk
	if kk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
z:
	dk = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if dk == 0 {
		goto A
	}
	kl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kl {
		goto A
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = km
	if km != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
A:
	kn = m.G1
	Fn6231(m, kn+45603, as, kn+2714)
	a = m.M
	Fn6672(m, G, q+96, q+100, q+104)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(q)+96))
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(q)+100))
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(q)+104))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = oE
	bU = m.Env.PyTuple_FromArray(m, q+80, int32(3))
	a = m.M
	if bU == 0 {
		aF = D
		au = G
		aG = q
		bX = H
		aH = I
		aI = J
		goto h
	}
	oF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(oF)+64))
	if ko != 0 {
		goto bO
	}
	oG = m.Env.PyObject_Call(m, E, bU, int32(0))
	a = m.M
	bq = oG
aw:
	kq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kq {
		goto ax
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kr
	if kr != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	ks = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ks {
		goto ay
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kt
	if kt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ay:
	if bq == 0 {
		aF = D
		au = G
		aG = q
		bX = H
		aH = I
		aI = J
		goto h
	}
	ku = Fn6676(m, D, bq, q+108)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kv {
		goto az
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kw
	if kw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
az:
	if ku == 1 {
		goto bP
	}
	if ku != 0 {
		aF = D
		au = G
		aG = q
		bX = H
		aH = I
		aI = J
		goto h
	}
	oN = *(*int32)(unsafe.Add(a, uint32(q)+108))
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(q)+108)) = kx
	a1 = D
	aE = G
	at = oN
	B = q
	bV = C
	bW = kx
	cu = H
	a2 = I
	a3 = J
	goto y
a:
	di = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if di == 0 {
		D = g
		G = h
		q = f
		C = i
		as = j
		E = k
		H = l
		I = n
		J = o
		goto c
	}
	kh = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kh {
		D = g
		G = h
		q = f
		C = i
		as = j
		E = k
		H = l
		I = n
		J = o
		goto c
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ki
	if ki != 0 {
		D = g
		G = h
		q = f
		C = i
		as = j
		E = k
		H = l
		I = n
		J = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	D = g
	G = h
	q = f
	C = i
	as = j
	E = k
	H = l
	I = n
	J = o
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	dh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if dh == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kf {
		goto B
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = kg
	if kg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = 6
	aw = d
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(bT)+28)) = 1
	if cs == 0 {
		goto C
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j9 {
		goto C
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ka
	if ka != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
C:
	if cr == 0 {
		goto D
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kb {
		goto D
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kc
	if kc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
D:
	if ct == 0 {
		K = cn
		av = co
		L = cp
		aJ = bT
		T = cq
		goto e
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kd {
		K = cn
		av = co
		L = cp
		aJ = bT
		T = cq
		goto e
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ke
	if ke == 0 {
		kY = cn
		kZ = co
		k0 = cp
		k1 = bT
		k2 = cq
		k3 = ct
		goto at
	}
	K = cn
	av = co
	L = cp
	aJ = bT
	T = cq
	goto e
l:
	nB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if nB != 0 {
		goto bR
	}
	iz = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = iz + 65269
	nC = m.G43
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_Format(m, nD, iz+10539, d)
	a = m.M
	g = p
	h = v
	f = d
	i = e
	j = 185
	k = r
	l = s
	n = t
	o = u
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(cc)+96)) = 0
	if 1073741823 < eG {
		p = c1
		v = c2
		d = cc
		e = c3
		r = c4
		s = c5
		t = c6
		u = c7
		goto l
	}
	iy = eG + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = iy
	if iy != 0 {
		p = c1
		v = c2
		d = cc
		e = c3
		r = c4
		s = c5
		t = c6
		u = c7
		goto l
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	p = c1
	v = c2
	d = cc
	e = c3
	r = c4
	s = c5
	t = c6
	u = c7
	goto l
f:
	if S == 0 {
		p = l0
		v = l1
		d = b
		e = c
		r = ae
		s = af
		t = ag
		u = ah
		goto l
	}
	nr = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[2])))
	ns = *(*int32)(unsafe.Add(a, uint32(S)+4))
	in = *(*int32)(unsafe.Add(a, uint32(ns)+64))
	if in != 0 {
		goto bS
	}
	nt = m.Env.PyObject_Call(m, S, im, int32(0))
	a = m.M
	bm = nt
aC:
	ip = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ip {
		goto aD
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iq
	if iq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aD:
	ir = 182
	if bm == 0 {
		g = l0
		h = l1
		f = b
		i = c
		j = ir
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	is = Fn6676(m, l0, bm, b+108)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < it {
		goto aE
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iu
	if iu != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aE:
	if is == 1 {
		goto bT
	}
	if is != 0 {
		g = l0
		h = l1
		f = b
		i = c
		j = ir
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(iv)))
	c1 = l0
	c2 = l1
	eF = iv
	cc = b
	c3 = c
	eG = nA
	c4 = ae
	c5 = af
	c6 = ag
	c7 = ah
	goto aB
aF:
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
	ae = ig
	af = ih
	ag = ii
	S = ij
	ah = ik
	goto f
bU:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW == 0 {
		goto E
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hZ {
		goto E
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = h0
	if h0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
E:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h1
	cX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cX == h1 {
		goto F
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < h2 {
		goto F
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = h3
	if h3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
F:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h4
	cY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cY == h4 {
		goto G
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < h5 {
		goto G
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = h6
	if h6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
G:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cZ = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = cb
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h8
	if cZ == h8 {
		goto H
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < h9 {
		goto H
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ia
	if ia != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
H:
	if aT == 0 {
		goto I
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ib {
		goto I
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ic
	if ic != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
I:
	if aY == 0 {
		ae = aU
		af = aV
		ag = aW
		S = bN
		ah = aX
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < id {
		ae = aU
		af = aV
		ag = aW
		S = bN
		ah = aX
		goto f
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ie
	if ie != 0 {
		ae = aU
		af = aV
		ag = aW
		S = bN
		ah = aX
		goto f
	}
	ig = aU
	ih = aV
	ii = aW
	ij = bN
	ik = aX
	il = aY
	goto aF
i:
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cU = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = bO
	if cU == 0 {
		goto J
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hT {
		goto J
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hU
	if hU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
J:
	if ax == 0 {
		goto K
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hV {
		goto K
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hW
	if hW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	cV = 182
	if aC == 0 {
		g = l0
		h = l1
		f = b
		i = c
		j = cV
		k = ay
		l = az
		n = aA
		o = aB
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hX {
		g = l0
		h = l1
		f = b
		i = c
		j = cV
		k = ay
		l = az
		n = aA
		o = aB
		goto a
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hY
	if hY != 0 {
		g = l0
		h = l1
		f = b
		i = c
		j = cV
		k = ay
		l = az
		n = aA
		o = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	g = l0
	h = l1
	f = b
	i = c
	j = cV
	k = ay
	l = az
	n = aA
	o = aB
	goto a
L:
	ni = m.G26
	if aq == ni {
		goto aG
	}
	nj = m.G14
	if aq == nj {
		goto aG
	}
	nk = m.G5
	if aq != nk {
		goto bV
	}
aG:
	nl = m.G26
	eD = base.B2i32(aq == nl)
bW:
	hQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hQ {
		goto aH
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hR
	if hR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aH:
	if eD < 0 {
		ax = aT
		bO = cb
		ay = aU
		az = aV
		aA = aW
		aB = aX
		aC = aY
		goto i
	}
	if eD != 0 {
		goto bU
	}
	nn = m.Env.PyThreadState_Get(m)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(b)+104))
	np = *(*int32)(unsafe.Add(a, uint32(b)+100))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn6262(m, nn, no, np, nq)
	a = m.M
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eE
	ax = aT
	bO = cb
	ay = aU
	az = aV
	aA = aW
	aB = aX
	aC = aY
	goto i
j:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cT == 0 {
		goto M
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hC {
		goto M
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = hD
	if hD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
M:
	hE = m.G1
	Fn6231(m, hE+45603, bL, hE+2714)
	a = m.M
	Fn6672(m, l1, b+104, b+100, b+96)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m5
	bM = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if bM == 0 {
		ax = aj
		bO = ak
		ay = al
		az = am
		aA = an
		aB = ao
		aC = ap
		goto i
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(m6)+64))
	if hF != 0 {
		goto bX
	}
	m7 = m.Env.PyObject_Call(m, ad, bM, int32(0))
	a = m.M
	bl = m7
aI:
	hH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hH {
		goto aJ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hI
	if hI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aJ:
	hJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hJ {
		goto aK
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hK
	if hK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aK:
	if bl == 0 {
		ax = aj
		bO = ak
		ay = al
		az = am
		aA = an
		aB = ao
		aC = ap
		goto i
	}
	hL = Fn6676(m, l0, bl, b+108)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hM {
		goto aL
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hN
	if hN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	if hL == 1 {
		goto bY
	}
	if hL != 0 {
		ax = aj
		bO = ak
		ay = al
		az = am
		aA = an
		aB = ao
		aC = ap
		goto i
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hO
	aq = ne
	aT = aj
	cb = ak
	aU = al
	aV = am
	aW = an
	bN = hO
	aX = ao
	aY = ap
	goto L
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aj = ht
	ak = hu
	al = hv
	am = hw
	an = hx
	ad = hy
	ao = hz
	ap = hA
	bL = hB
	goto j
N:
	ht = ev
	hu = ew
	hv = ex
	hw = ey
	hx = ez
	hy = eA
	hz = eB
	hA = eC
	hB = 184
	goto aM
m:
	eu = 182
	hr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hr {
		g = l0
		h = l1
		f = b
		i = c
		j = eu
		k = bg
		l = bh
		n = bi
		o = bk
		goto a
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hs
	if hs != 0 {
		g = l0
		h = l1
		f = b
		i = c
		j = eu
		k = bg
		l = bh
		n = bi
		o = bk
		goto a
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	g = l0
	h = l1
	f = b
	i = c
	j = eu
	k = bg
	l = bh
	n = bi
	o = bk
	goto a
bZ:
	m1 = m.G4
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m.Env.PyErr_SetObject(m, m2, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bg = F
	bh = O
	bi = P
	bj = aR
	bk = Q
	goto m
b0:
	ho = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ho + 8242
	mY = m.G17
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, ho+67114, b+64)
	a = m.M
	cS = 184
	if R == 0 {
		aj = aa
		ak = ab
		al = U
		am = V
		an = W
		ad = X
		ao = Y
		ap = ac
		bL = cS
		goto j
	}
	hp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hp {
		aj = aa
		ak = ab
		al = U
		am = V
		an = W
		ad = X
		ao = Y
		ap = ac
		bL = cS
		goto j
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hq
	if hq != 0 {
		aj = aa
		ak = ab
		al = U
		am = V
		an = W
		ad = X
		ao = Y
		ap = ac
		bL = cS
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aj = aa
	ak = ab
	al = U
	am = V
	an = W
	ad = X
	ao = Y
	ap = ac
	bL = cS
	goto j
b1:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cR == 0 {
		goto O
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hm {
		goto O
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hn
	if hn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aj = aa
	ak = ab
	al = U
	am = V
	an = W
	ad = X
	ao = Y
	ap = ac
	bL = 184
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = et
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hf
	if bD == hf {
		goto Q
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hg {
		goto Q
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hh
	if hh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Q:
	if bE == 0 {
		goto R
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hi {
		goto R
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hj
	if hj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
R:
	if bK == 0 {
		ae = bF
		af = bG
		ag = bH
		S = bI
		ah = bJ
		goto f
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hk {
		ae = bF
		af = bG
		ag = bH
		S = bI
		ah = bJ
		goto f
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hl
	if hl == 0 {
		ig = bF
		ih = bG
		ii = bH
		ij = bI
		ik = bJ
		il = bK
		goto aF
	}
	ae = bF
	af = bG
	ag = bH
	S = bI
	ah = bJ
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gP {
		goto aN
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gQ
	if gQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	mF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eo = mF
b2:
	be = *(*int32)(unsafe.Add(a, uint32(eo)))
	if be == 0 {
		goto b3
	}
	mG = m.G5
	if be != mG {
		goto b4
	}
b3:
	gR = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if gR != 0 {
		eo = gR
		goto b2
	}
	ep = 0
	aa = ep
	ab = ep
	ac = ep
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cM
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[3])))
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gU
	mK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mL = m.Env.PyObject_SetItem(m, mK, mJ, cM)
	a = m.M
	if gU <= mL {
		goto b6
	}
	ht = aa
	hu = ab
	hv = U
	hw = V
	hx = W
	hy = X
	hz = Y
	hA = ac
	hB = 183
	goto aM
aO:
	mu = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	mv = m.G32
	if mu == mv {
		goto b7
	}
	cH = -2147483648
	aQ = 0
	a9 = aP
	cI = f2
T:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	ba = Fn6211(m, a9, cI, cH, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	if aQ == ek {
		goto U
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
U:
	gk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gk {
		goto aP
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gl
	if gl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aP:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gm
	el = 182
	if ba == gm {
		g = l0
		h = l1
		f = b
		i = c
		j = el
		k = F
		l = O
		n = P
		o = Q
		goto a
	}
	mw = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[4])))
	bb = m.Env.X_PyType_Lookup(m, gn, gp)
	a = m.M
	if bb == 0 {
		goto b8
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mx)+136))
	if gq != 0 {
		goto b9
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gr {
		aR = bb
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gr + 1
	aR = bb
aQ:
	mA = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[5])))
	bc = m.Env.X_PyType_Lookup(m, gt, gu)
	a = m.M
	if bc == 0 {
		goto bZ
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+136))
	if gw != 0 {
		goto ca
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gx {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gx + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = bc
	gy = gv
cc:
	mC = m.G32
	if gy == mC {
		goto cd
	}
	b9 = bd
	by = 0
	gD = f2
	gE = -2147483648
ce:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = Fn6211(m, b9, gD, gE, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	if by == en {
		goto V
	}
	gF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gF {
		goto V
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gG
	if gG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
V:
	gH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gH {
		goto aR
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gI
	if gI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aR:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gJ
	if bz == gJ {
		bg = F
		bh = O
		bi = P
		bj = aR
		bk = Q
		goto m
	}
	gK = Fn6676(m, l0, bz, b+108)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gL {
		goto aS
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gM
	if gM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if gK == 1 {
		goto cf
	}
	if gK != 0 {
		bg = F
		bh = O
		bi = P
		bj = aR
		bk = Q
		goto m
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cM = mD
	ca = mE
	U = F
	V = O
	W = P
	X = aR
	Y = Q
	goto S
W:
	eh = 180
	gc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gc {
		y = l0
		z = l1
		x = b
		A = eh
		goto b
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gd
	if gd != 0 {
		y = l0
		z = l1
		x = b
		A = eh
		goto b
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	y = l0
	z = l1
	x = b
	A = eh
	goto b
cg:
	ms = m.G4
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	m.Env.PyErr_SetObject(m, mt, fz)
	a = m.M
	b7 = N
	goto W
n:
	ga = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ga {
		goto aT
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gb
	if gb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aT:
	if bw != 0 {
		b7 = bw
		goto W
	}
	y = l0
	z = l1
	x = b
	A = 180
	goto b
ch:
	mq = m.G4
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	m.Env.PyErr_SetObject(m, mr, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a8 = aO
	bw = N
	goto n
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f0 {
		goto aU
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f1
	if f1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aU:
	f2 = b + 84
	me = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ec = me
ci:
	a7 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if a7 == 0 {
		goto cj
	}
	mf = m.G5
	if a7 != mf {
		goto ck
	}
cj:
	f3 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if f3 != 0 {
		ec = f3
		goto ci
	}
	ed = 0
	O = ed
	P = ed
	Q = ed
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cG
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[6])))
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f6
	mj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mk = m.Env.PyObject_SetItem(m, mj, mi, cG)
	a = m.M
	if f6 <= mk {
		goto cm
	}
	g = l0
	h = l1
	f = b
	i = c
	j = 181
	k = F
	l = O
	n = P
	o = Q
	goto a
aV:
	l6 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	l7 = m.G32
	if l6 == l7 {
		goto cn
	}
	bt = 0
	b3 = aN
	fs = -2147483648
	ft = b + 84
co:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	N = Fn6211(m, b3, ft, fs, ea)
	a = m.M
	if bt == ea {
		goto Y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fu {
		goto Y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fv
	if fv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if N != 0 {
		goto cp
	}
	y = l0
	z = l1
	x = b
	A = 180
	goto b
bE:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		goto cq
	}
	y = l0
	z = l1
	x = b
	A = 180
	goto b
bD:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dB
	fk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dB
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dB
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l5
	if l2 == 0 {
		aF = l0
		au = l1
		aG = b
		bX = d7
		aH = d8
		aI = d9
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fl {
		a1 = l0
		aE = l1
		at = l2
		B = b
		bV = c
		bW = fk
		cu = d7
		a2 = d8
		a3 = d9
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fl + 1
	a1 = l0
	aE = l1
	at = l2
	B = b
	bV = c
	bW = fk
	cu = d7
	a2 = d8
	a3 = d9
	goto y
bC:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = lL
	fi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = lL
	if l2 != 0 {
		cn = l0
		co = l1
		cp = b
		bT = c
		cq = fh
		cr = fj
		cs = fg
		ct = fi
		goto aA
	}
	g = l0
	h = l1
	f = b
	i = c
	j = 188
	k = fh
	l = fj
	n = fg
	o = fi
	goto a
bB:
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e4
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e4
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e4
	if l2 != 0 {
		goto cr
	}
	g = l0
	h = l1
	f = b
	i = c
	j = 182
	k = d4
	l = d6
	n = d3
	o = d5
	goto a
bA:
	lX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cz
	dV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cz
	dW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cz
	fc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lZ
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d0
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cz
	if l2 == d0 {
		ax = dZ
		bO = d1
		ay = dV
		az = dW
		aA = dX
		aB = dY
		aC = d2
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fd {
		aq = l2
		aT = dZ
		cb = d1
		aU = dV
		aV = dW
		aW = dX
		bN = fc
		aX = dY
		aY = d2
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fd + 1
	aq = l2
	aT = dZ
	cb = d1
	aU = dV
	aV = dW
	aW = dX
	bN = fc
	aX = dY
	aY = d2
	goto L
bz:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dA
	dP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dA
	dR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dA
	dT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dA
	if l2 == 0 {
		ev = dR
		ew = dU
		ex = dO
		ey = dQ
		ez = dN
		eA = dS
		eB = dP
		eC = dT
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fb {
		et = l2
		bD = dR
		bE = dU
		bF = dO
		bG = dQ
		bH = dN
		bI = dS
		bJ = dP
		bK = dT
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fb + 1
	et = l2
	bD = dR
	bE = dU
	bF = dO
	bG = dQ
	bH = dN
	bI = dS
	bJ = dP
	bK = dT
	goto P
by:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e3
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e3
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dI
	if l2 == 0 {
		bg = dH
		bh = dJ
		bi = dK
		bj = dL
		bk = dM
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fa {
		cM = l2
		ca = dI
		U = dH
		V = dJ
		W = dK
		X = dL
		Y = dM
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fa + 1
	cM = l2
	ca = dI
	U = dH
	V = dJ
	W = dK
	X = dL
	Y = dM
	goto S
bx:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 == 0 {
		a8 = dF
		bw = dG
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e9 {
		cG = l2
		F = dF
		b5 = dG
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e9 + 1
	cG = l2
	F = dF
	b5 = dG
	goto X
bw:
	lO = m.G5
	if l2 == lO {
		goto cs
	}
	e5 = 177
	if l2 == 0 {
		y = l0
		z = l1
		x = b
		A = e5
		goto b
	}
	lP = m.G1
	lQ = m.G16
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	m.Env.PyErr_SetString(m, lR, lP+67704)
	a = m.M
	y = l0
	z = l1
	x = b
	A = e5
	goto b
cs:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dC
	e6 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[7])))
	dD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[8])))
	lT = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, lS, dD, lT)
	a = m.M
	if b2 == dC {
		goto ct
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < e7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = e7 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	aN = b2
	goto aV
ct:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto aX
	}
	lU = m.G20
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_GivenExceptionMatches(m, e8, lV)
	a = m.M
	if lW != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	y = l0
	z = l1
	x = b
	A = 180
	goto b
aX:
	dE = Fn6234(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	if dE != 0 {
		aN = dE
		goto aV
	}
	y = l0
	z = l1
	x = b
	A = 180
	goto b
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cr:
	fe = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fe {
		p = l0
		v = l1
		d = b
		e = c
		r = d4
		s = d6
		t = d3
		u = d5
		goto l
	}
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ff
	c1 = l0
	c2 = l1
	eF = l2
	cc = b
	c3 = c
	eG = ff
	c4 = d4
	c5 = d6
	c6 = d3
	c7 = d5
	goto aB
cq:
	fm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(fm < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
		ai = l0
		aK = l1
		w = b
		cw = c
		goto k
	}
	fn = fm + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fn
	ds = l0
	dt = l1
	eX = l2
	cv = b
	du = c
	eY = fn
	goto ap
cn:
	cA = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fo {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fo + 1
cw:
	fp = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fp {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fp + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cB
	fq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fq {
		goto aY
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fr
	if fr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aY:
	bt = cA
	b3 = cB
	fs = 1
	ft = b + 80
	goto co
cp:
	l8 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[4])))
	a4 = m.Env.X_PyType_Lookup(m, fy, fz)
	a = m.M
	if a4 == 0 {
		goto cg
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(l9)+136))
	if fA != 0 {
		goto cy
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fB {
		aO = a4
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fB + 1
	aO = a4
aZ:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fD
	ma = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[5])))
	a5 = m.Env.X_PyType_Lookup(m, fE, fF)
	a = m.M
	if a5 == fD {
		goto ch
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+136))
	if fH != 0 {
		goto cz
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fI {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fI + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	fJ = fG
	a6 = a5
cB:
	mc = m.G32
	if fJ == mc {
		goto cC
	}
	bu = 0
	b4 = a6
	fO = b + 84
	fP = -2147483648
cD:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = Fn6211(m, b4, fO, fP, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	if bu == eb {
		goto Z
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fQ {
		goto Z
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fR
	if fR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fS {
		goto a0
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fT
	if fT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
a0:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fU
	if bv == fU {
		a8 = aO
		bw = N
		goto n
	}
	fV = Fn6676(m, l0, bv, b+108)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fW {
		goto a1
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fX
	if fX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if fV == 1 {
		goto cE
	}
	if fV != 0 {
		a8 = aO
		bw = N
		goto n
	}
	md = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cG = md
	F = aO
	b5 = N
	goto X
cy:
	fC = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, a4, N, fy)
	a = m.M
	if fC == 0 {
		b7 = N
		goto W
	}
	aO = fC
	goto aZ
cz:
	cC = m.T0[fH].(func(*base.Module, int32, int32, int32) int32)(m, a5, N, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	if cC == 0 {
		a8 = aO
		bw = N
		goto n
	}
	mb = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	fJ = mb
	a6 = cC
	goto cB
cC:
	cD = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fK {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fK + 1
cF:
	fL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fL + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	fM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fM {
		goto a2
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fN
	if fN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a2:
	bu = cD
	b4 = cE
	fO = b + 80
	fP = 1
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cF == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aw = b
	goto d
ck:
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = f4 + 1
cH:
	ee = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < f5 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = f5 + 1
cI:
	mg = m.Env.PyException_GetTraceback(m, a7)
	a = m.M
	O = a7
	P = ee
	Q = mg
	goto cl
cm:
	f7 = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[7])))
	ef = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[8])))
	mm = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, ml, ef, mm)
	a = m.M
	if b6 == 0 {
		goto cJ
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < f8 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = f8 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	aP = b6
	goto aO
cJ:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto a3
	}
	mn = m.G20
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_GivenExceptionMatches(m, f9, mo)
	a = m.M
	if mp != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = l0
	h = l1
	f = b
	i = c
	j = 182
	k = F
	l = O
	n = P
	o = Q
	goto a
a3:
	eg = Fn6234(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eg
	if eg != 0 {
		aP = eg
		goto aO
	}
	g = l0
	h = l1
	f = b
	i = c
	j = 182
	k = F
	l = O
	n = P
	o = Q
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
b7:
	bx = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ge {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ge + 1
cM:
	gf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gf {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gf + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	ei = 1
	ej = b + 80
	gg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gg {
		cH = ei
		aQ = b8
		a9 = bx
		cI = ej
		goto T
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gh
	if gh != 0 {
		cH = ei
		aQ = b8
		a9 = bx
		cI = ej
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	cH = ei
	aQ = b8
	a9 = bx
	cI = ej
	goto T
b9:
	gs = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, bb, ba, gn)
	a = m.M
	if gs == 0 {
		g = l0
		h = l1
		f = b
		i = c
		j = el
		k = F
		l = O
		n = P
		o = Q
		goto a
	}
	aR = gs
	goto aQ
b8:
	my = m.G4
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	m.Env.PyErr_SetObject(m, mz, gp)
	a = m.M
	g = l0
	h = l1
	f = b
	i = c
	j = el
	k = F
	l = O
	n = P
	o = Q
	goto a
ca:
	cJ = m.T0[gw].(func(*base.Module, int32, int32, int32) int32)(m, bc, ba, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	if cJ == 0 {
		bg = F
		bh = O
		bi = P
		bj = aR
		bk = Q
		goto m
	}
	mB = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	bd = cJ
	gy = mB
	goto cc
cd:
	cK = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	em = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < gz {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = gz + 1
cO:
	gA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gA {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gA + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	gB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gB {
		goto a4
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gC
	if gC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	b9 = cK
	by = em
	gD = b + 80
	gE = 1
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cL == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gN {
		goto ab
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gO
	if gO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aw = b
	goto d
b4:
	gS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gS {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gS + 1
cQ:
	eq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < gT {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = gT + 1
cR:
	mH = m.Env.PyException_GetTraceback(m, be)
	a = m.M
	aa = eq
	ab = be
	ac = mH
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(gV)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(mM)+8))
	if cN == 0 {
		gW = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = gW + 58946
		mN = m.G17
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, gW+67114, b+48)
		a = m.M
		ev = aa
		ew = ab
		ex = U
		ey = V
		ez = W
		eA = X
		eB = Y
		eC = ac
		goto N
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gX {
		R = cN
		gZ = gV
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gX + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+8))
	R = mR
	gZ = gY
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	mS = *(*int32)(unsafe.Add(a, uint32(gZ)+20))
	if mS == 0 {
		goto b0
	}
	mT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mU = m.G32
	if mT == mU {
		goto cT
	}
	aS = 0
	bf = R
	cO = b + 84
	cP = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	mV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mW
	g4 = 0
	bC = Fn6211(m, bf, cO, cP, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	if aS == g4 {
		goto ad
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g5 {
		goto ad
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g6
	if g6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g7 {
		goto a5
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g8
	if g8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a5:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g9
	if bC == g9 {
		goto b1
	}
	ha = Fn6676(m, l0, bC, b+108)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hb {
		goto a6
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hc
	if hc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a6:
	if ha == 1 {
		goto cU
	}
	if ha != 0 {
		ev = aa
		ew = ab
		ex = U
		ey = V
		ez = W
		eA = X
		eB = Y
		eC = ac
		goto N
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	et = mX
	bD = aa
	bE = ab
	bF = U
	bG = V
	bH = W
	bI = X
	bJ = Y
	bK = ac
	goto P
cT:
	bA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = g0 + 1
cV:
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = g1 + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	er = 2
	es = b + 80
	g2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g2 {
		aS = bA
		bf = bB
		cO = es
		cP = er
		goto ac
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g3
	if g3 != 0 {
		aS = bA
		bf = bB
		cO = es
		cP = er
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aS = bA
	bf = bB
	cO = es
	cP = er
	goto ac
cU:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cQ == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hd {
		goto ae
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = he
	if he != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aw = b
	goto d
bX:
	m8 = m.G1
	m9 = m.Env.Py_EnterRecursiveCall(m, m8+14034)
	a = m.M
	if m9 != 0 {
		goto a7
	}
	hG = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, ad, bM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hG != 0 {
		bl = hG
		goto aI
	}
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na != 0 {
		goto a7
	}
	nb = m.G1
	nc = m.G24
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.Env.PyErr_SetString(m, nd, nb+52893)
	a = m.M
a7:
	bl = 0
	goto aI
bY:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = nf
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	ng = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ng
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hP
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hP
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = an
	nh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nh
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aw = b
	goto d
bV:
	nm = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	eD = nm
	goto bW
bS:
	nu = m.G1
	nv = m.Env.Py_EnterRecursiveCall(m, nu+14034)
	a = m.M
	if nv != 0 {
		goto a8
	}
	io = m.T0[in].(func(*base.Module, int32, int32, int32) int32)(m, S, im, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if io != 0 {
		bm = io
		goto aC
	}
	nw = m.Env.PyErr_Occurred(m)
	a = m.M
	if nw != 0 {
		goto a8
	}
	nx = m.G1
	ny = m.G24
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	m.Env.PyErr_SetString(m, nz, nx+52893)
	a = m.M
a8:
	bm = 0
	goto aC
bT:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c0 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iw = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iw {
		goto af
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = ix
	if ix != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aw = b
	goto d
bR:
	iA = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[7])))
	eH = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[9])))
	nG = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, nF, eH, nG)
	a = m.M
	if cd == 0 {
		goto cX
	}
	iB = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iB {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = iB + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = cd
	ce = cd
cZ:
	nK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	iD = m.Env.PyObject_IsInstance(m, nK, ce)
	a = m.M
	if iD != -1 {
		goto c0
	}
	g = p
	h = v
	f = d
	i = e
	j = 185
	k = r
	l = s
	n = t
	o = u
	goto a
cX:
	iC = m.Env.PyErr_Occurred(m)
	a = m.M
	if iC == 0 {
		goto a9
	}
	nH = m.G20
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = m.Env.PyErr_GivenExceptionMatches(m, iC, nI)
	a = m.M
	if nJ != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
	g = p
	h = v
	f = d
	i = e
	j = 185
	k = r
	l = s
	n = t
	o = u
	goto a
a9:
	eI = Fn6234(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = eI
	if eI != 0 {
		ce = eI
		goto cZ
	}
	g = p
	h = v
	f = d
	i = e
	j = 185
	k = r
	l = s
	n = t
	o = u
	goto a
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
c0:
	iE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iE {
		goto ba
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iF
	if iF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ba:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = iG
	if iD == iG {
		goto ag
	}
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = iH
	iI = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[7])))
	eJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[10])))
	nM = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, nL, eJ, nM)
	a = m.M
	if cf == iH {
		goto c2
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = iJ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = cf
	aZ = cf
c4:
	nQ = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	nR = m.G32
	if nQ == nR {
		goto c5
	}
	iP = d + 84
	cg = aZ
	bP = 0
	iQ = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bP
	nS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = nS
	iR = 0
	ar = Fn6211(m, cg, iP, iQ, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ar
	if bP == iR {
		goto ah
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iS {
		goto ah
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iT
	if iT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 0
	iU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iU {
		goto bb
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iV
	if iV != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	if ar != 0 {
		goto c7
	}
	D = p
	G = v
	q = d
	C = e
	as = 185
	E = r
	H = s
	I = t
	J = u
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if de != 0 {
		goto c8
	}
	jP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jP + 65269
	ot = m.G43
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_Format(m, ou, jP+10539, d+16)
	a = m.M
	g = p
	h = v
	f = d
	i = e
	j = 188
	k = r
	l = s
	n = t
	o = u
	goto a
c2:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto bc
	}
	nN = m.G20
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_GivenExceptionMatches(m, iK, nO)
	a = m.M
	if nP != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	D = p
	G = v
	q = d
	C = e
	as = 185
	E = r
	H = s
	I = t
	J = u
	goto c
bc:
	eK = Fn6234(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = eK
	if eK != 0 {
		aZ = eK
		goto c4
	}
	D = p
	G = v
	q = d
	C = e
	as = 185
	E = r
	H = s
	I = t
	J = u
	goto c
c9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c5:
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iL {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iL + 1
da:
	iM = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iM {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iM + 1
db:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = c9
	iN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iN {
		goto bd
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iO
	if iO != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bd:
	iP = d + 80
	cg = c9
	bP = c8
	iQ = 2
	goto c6
c7:
	nT = m.G26
	if ar == nT {
		goto be
	}
	nU = m.G14
	if ar == nU {
		goto be
	}
	nV = m.G5
	if ar != nV {
		goto dc
	}
be:
	nW = m.G26
	iX = base.B2i32(ar == nW)
dd:
	iY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iY {
		goto bf
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iZ
	if iZ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bf:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = i0
	if iX == i0 {
		goto ag
	}
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i1
	i2 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[7])))
	eL = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[11])))
	nY = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, nX, eL, nY)
	a = m.M
	if ch == i1 {
		goto de
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < i3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = i3 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = ch
	bn = ch
dg:
	n2 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[11])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if i6 == 0 {
		goto dh
	}
	n4 = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, bn, i5)
	a = m.M
	Z = n4
di:
	ci = 186
	if Z == 0 {
		g = p
		h = v
		f = d
		i = e
		j = ci
		k = r
		l = s
		n = t
		o = u
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < i7 {
		goto bg
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = i8
	if i8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bg:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = eN
	n6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n6 == eN {
		goto dj
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n8 = m.G32
	if n7 == n8 {
		goto dk
	}
	jd = eN
	cj = Z
	je = d + 84
	jf = -2147483647
dl:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = jd
	n9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = n9
	jg = 0
	oa = Fn6211(m, cj, je, jf, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = oa
	db = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if db == jg {
		goto ai
	}
	jh = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jh {
		goto ai
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = ji
	if ji != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jj {
		goto bh
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jk
	if jk != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bh:
	jl = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if jl == 0 {
		g = p
		h = v
		f = d
		i = e
		j = ci
		k = r
		l = s
		n = t
		o = u
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = jl
	if dc == 0 {
		goto aj
	}
	jm = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jm {
		goto aj
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jn
	if jn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aj:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = jo
	jp = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[7])))
	eP = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[12])))
	oc = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, ob, eP, oc)
	a = m.M
	if ck == jo {
		goto dm
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jq {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = jq + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ck
	a0 = ck
do:
	oj = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[13])))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ok = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if jw == 0 {
		goto dp
	}
	ol = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, eR, jv)
	a = m.M
	bo = ol
dq:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bo
	if bo != 0 {
		goto dr
	}
	g = p
	h = v
	f = d
	i = e
	j = 187
	k = r
	l = s
	n = t
	o = u
	goto a
dc:
	iW = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if 0 <= iW {
		iX = iW
		goto dd
	}
	g = p
	h = v
	f = d
	i = e
	j = 185
	k = r
	l = s
	n = t
	o = u
	goto a
de:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bi
	}
	nZ = m.G20
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, i4, n0)
	a = m.M
	if n1 != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 0
	g = p
	h = v
	f = d
	i = e
	j = 186
	k = r
	l = s
	n = t
	o = u
	goto a
bi:
	eM = Fn6234(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = eM
	if eM != 0 {
		bn = eM
		goto dg
	}
	g = p
	h = v
	f = d
	i = e
	j = 186
	k = r
	l = s
	n = t
	o = u
	goto a
ds:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
dh:
	n5 = m.Env.PyObject_GetAttr(m, bn, i5)
	a = m.M
	Z = n5
	goto di
dj:
	js = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = js + 65269
	og = m.G43
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, js+10539, d+32)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jt {
		g = p
		h = v
		f = d
		i = e
		j = ci
		k = r
		l = s
		n = t
		o = u
		goto a
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ju
	if ju != 0 {
		g = p
		h = v
		f = d
		i = e
		j = ci
		k = r
		l = s
		n = t
		o = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	g = p
	h = v
	f = d
	i = e
	j = ci
	k = r
	l = s
	n = t
	o = u
	goto a
dk:
	da = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = da
	eO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < i9 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = i9 + 1
dt:
	ja = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ja {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = ja + 1
du:
	jb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jb {
		goto bj
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jc
	if jc != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bj:
	jd = da
	cj = eO
	je = d + 80
	jf = 2
	goto dl
dm:
	jr = m.Env.PyErr_Occurred(m)
	a = m.M
	if jr == 0 {
		goto bk
	}
	od = m.G20
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_GivenExceptionMatches(m, jr, oe)
	a = m.M
	if of != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	D = p
	G = v
	q = d
	C = e
	as = 187
	E = r
	H = s
	I = t
	J = u
	goto c
bk:
	eQ = Fn6234(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = eQ
	if eQ != 0 {
		a0 = eQ
		goto do
	}
	D = p
	G = v
	q = d
	C = e
	as = 187
	E = r
	H = s
	I = t
	J = u
	goto c
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dp:
	om = m.Env.PyObject_GetAttr(m, eR, jv)
	a = m.M
	bo = om
	goto dq
dr:
	on = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	oo = m.G32
	if on == oo {
		goto dw
	}
	cl = a0
	bQ = 0
	jB = d + 84
	jC = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bQ
	jD = 0
	bp = Fn6211(m, cl, jB, jC, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bp
	if bQ == jD {
		goto ak
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jE {
		goto ak
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jF
	if jF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ak:
	jG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jG {
		goto bl
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jH
	if jH != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 0
	jI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jI {
		goto bm
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jJ
	if jJ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	if bp != 0 {
		goto dy
	}
	D = p
	G = v
	q = d
	C = e
	as = 187
	E = r
	H = s
	I = t
	J = u
	goto c
dw:
	dd = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jx {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jx + 1
dz:
	jy = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < jy {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = jy + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = dd
	jz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jz {
		goto bn
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jA
	if jA != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bn:
	cl = dd
	bQ = eS
	jB = d + 80
	jC = 2
	goto dx
dy:
	op = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[13])))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	oq = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(oq)+76))
	if jL == 0 {
		goto dB
	}
	or = m.T0[jL].(func(*base.Module, int32, int32, int32) int32)(m, eT, jK, bp)
	a = m.M
	jM = or
dC:
	if 0 <= jM {
		goto dD
	}
	g = p
	h = v
	f = d
	i = e
	j = 187
	k = r
	l = s
	n = t
	o = u
	goto a
dB:
	os = m.Env.PyObject_SetAttr(m, eT, jK, bp)
	a = m.M
	jM = os
	goto dC
dD:
	jN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jN {
		goto bo
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jO
	if jO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
	goto ag
c8:
	jQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < jQ {
		aD = de
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = jQ + 1
	ow = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = ow
dE:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aD
	ox = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	oy = m.G32
	if ox == oy {
		goto dF
	}
	bR = 0
	cm = aD
	jV = d + 80 | 4
	jW = -2147483645
dG:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bR
	oz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = oB
	jX = 0
	bS = Fn6211(m, cm, jV, jW, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bS
	if bR == jX {
		goto al
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jY {
		goto al
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jZ
	if jZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < j0 {
		goto bp
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = j1
	if j1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bp:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = j2
	j3 = 188
	if bS == j2 {
		g = p
		h = v
		f = d
		i = e
		j = j3
		k = r
		l = s
		n = t
		o = u
		goto a
	}
	j4 = Fn6676(m, p, bS, d+108)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < j5 {
		goto bq
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = j6
	if j6 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
	if j4 == 1 {
		goto bQ
	}
	if j4 != 0 {
		g = p
		h = v
		f = d
		i = e
		j = j3
		k = r
		l = s
		n = t
		o = u
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	j7 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < j7 {
		goto br
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = j8
	if j8 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 0
	cn = p
	co = v
	cp = d
	bT = e
	cq = r
	cr = s
	cs = t
	ct = u
	goto aA
dF:
	df = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < jR {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = jR + 1
dH:
	jS = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jS {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = jS + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = dg
	jT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jT {
		goto bs
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jU
	if jU != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bs:
	bR = df
	cm = dg
	jV = d + 80
	jW = 4
	goto dG
bO:
	oH = m.G1
	oI = m.Env.Py_EnterRecursiveCall(m, oH+14034)
	a = m.M
	if oI != 0 {
		goto bt
	}
	kp = m.T0[ko].(func(*base.Module, int32, int32, int32) int32)(m, E, bU, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kp != 0 {
		bq = kp
		goto aw
	}
	oJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if oJ != 0 {
		goto bt
	}
	oK = m.G1
	oL = m.G24
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	m.Env.PyErr_SetString(m, oM, oK+52893)
	a = m.M
bt:
	bq = 0
	goto aw
bP:
	oO = *(*int32)(unsafe.Add(a, uint32(q)+104))
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = oO
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = ky
	oP = *(*int32)(unsafe.Add(a, uint32(q)+100))
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = oP
	*(*int32)(unsafe.Add(a, uint32(C)+68)) = ky
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = I
	oQ = *(*int32)(unsafe.Add(a, uint32(q)+96))
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = oQ
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = 7
	aw = q
	goto d
bM:
	oV = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	eV = oV
	goto bN
bJ:
	o3 = m.G1
	o4 = m.Env.Py_EnterRecursiveCall(m, o3+14034)
	a = m.M
	if o4 != 0 {
		goto bu
	}
	k6 = m.T0[k5].(func(*base.Module, int32, int32, int32) int32)(m, T, k4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if k6 != 0 {
		br = k6
		goto aq
	}
	o5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o5 != 0 {
		goto bu
	}
	o6 = m.G1
	o7 = m.G24
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	m.Env.PyErr_SetString(m, o8, o6+52893)
	a = m.M
bu:
	br = 0
	goto aq
bK:
	*(*int64)(unsafe.Add(a, uint32(aJ)+40)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if dr == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < le {
		goto am
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lf
	if lf != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = 8
	aw = L
	goto d
bG:
	lv = m.G5
	*(*int32)(unsafe.Add(a, uint32(w)+108)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < lw {
		cy = ai
		dz = w
		goto o
	}
	ph = m.G5
	*(*int32)(unsafe.Add(a, uint32(ph))) = lw + 1
	cy = ai
	dz = w
	goto o
bH:
	dv = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	li = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < li {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = li + 1
dJ:
	lj = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lj {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = lj + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = dv
	lk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lk {
		goto bv
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ll
	if ll != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bv:
	e1 = e0
	lm = w + 80
	cx = dv
	ln = 2
	goto bI
}
func Fn6917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var iA, vL, b, c, vM, vN, iB, vO, vP, vQ, vR, vS, gc, iC, vT, vU int32
	var iD, vV, vW, vX, I, iE, gd, vY, vZ, iF, iG, v0, v1, iH, iI, v2 int32
	var v3, iJ, iK, iL, v4, v5, ge, iM, iN, iO, v6, gf, v7, ct, iP, iQ int32
	var v8, v9, wa, iR, iS, iT, iU, iV, ao, wb, iW, gg, wc, iX, wd, we int32
	var bJ, iY, wf, wg, gh, gi, iZ, i0, i1, i2, cu, bK, i3, i4, wh, i5 int32
	var ey, i6, i7, i8, i9, ja, jb, jc, jd, wi, wj, wk, je, wl, wm, wn int32
	var wo, wp, gj, jf, wq, wr, jg, ws, wt, wu, L, wv, cv, ww, wx, gk int32
	var wy, wz, wA, jh, ax, ji, wB, wC, wD, wE, wF, gl, jj, jk, jl, wG int32
	var cw, jm, jn, bL, jo, wH, wI, wJ, wK, wL, cx, jp, jq, jr, js, jt int32
	var ju, gm, jv, jw, jx, jy, wM, ez, jz, jA, gn, jB, wN, wO, jC, wP int32
	var wQ, wR, V, wS, cy, wT, wU, wV, gp, wW, wX, wY, wZ, w0, w1, w2 int32
	var w3, jD, jE, jF, cz, jG, jH, jI, w4, gq, w5, cA, jJ, jK, w6, w7 int32
	var w8, jL, ay, w9, xa, gr, gs, jM, jN, jO, jP, bM, cB, jQ, jR, xb int32
	var jS, jT, jU, jV, jW, jX, xc, jY, xd, xe, xf, jZ, gt, xg, j0, xh int32
	var xi, N, j1, xj, xk, j2, j3, j4, j5, j6, eA, xl, j7, xm, gu, eB int32
	var eC, eD, j8, h, eE, bN, cC, ap, O, xn, xo, j9, xp, gv, ka, gw int32
	var kb, gx, kc, gy, kd, ke, xq, xr, xs, kf, kg, eF, xt, cD, xu, xv int32
	var xw, xx, kh, ki, kj, xy, xz, xA, gz, kk, gA, kl, xB, xC, km, xD int32
	var xE, aI, xF, xG, cE, cF, kn, ko, gB, gC, kp, kq, a0, cG, eG, eH int32
	var xH, xI, eI, kr, ks, kt, ku, xJ, xK, W, xL, kv, xM, xN, xO, az int32
	var xP, xQ, aJ, xR, kw, xS, kx, xT, xU, a1, ky, kz, kA, xV, kB, kC int32
	var kD, xW, xX, aK, kE, xY, xZ, gD, gE, kF, kG, kH, kI, kJ, bO, eJ int32
	var kK, x0, x1, a2, kL, eK, kM, kN, kO, kP, kQ, kR, kS, kT, eL, kU int32
	var kV, kW, kX, kY, kZ, eM, k0, x2, x3, x4, x5, x6, k1, cH, k2, k3 int32
	var k4, k5, gF, k6, k7, cI, x7, x8, x9, ya, k8, k9, yb, la, gG, yc int32
	var lb, yd, ye, am, lc, yf, yg, yh, yi, ld, le, lf, lg, lh, yj, X int32
	var li, yk, yl, ym, yn, cJ, gH, lj, lk, yo, ll, yp, yq, yr, ys, yt int32
	var lm, yu, ln, yv, cK, lo, yw, lp, lq, lr, yx, yy, ls, eN, lt, lu int32
	var yz, yA, aq, yB, yC, yD, yE, lv, lw, lx, ly, lz, yF, yG, yH, v int32
	var lA, lB, lC, yI, yJ, bP, lD, gI, lE, lF, lG, yK, lH, yL, yM, yN int32
	var lI, lJ, yO, yP, bQ, eO, lK, lL, yQ, lM, yR, yS, yT, lN, lO, lP int32
	var lQ, yU, yV, aL, yW, yX, cL, cM, lR, lS, gJ, gK, lT, lU, a3, cN int32
	var eP, eQ, yY, lV, lW, lX, gL, lY, lZ, yZ, l3, gM, y0, l4, y1, y2 int32
	var P, l5, y3, y4, l6, l7, l8, l9, gN, eR, y5, ma, y6, gO, eS, eT int32
	var eU, mb, i, eV, bR, aM, y7, y8, mc, y9, gP, md, gQ, me, mf, gR int32
	var gS, mg, mh, za, zb, zc, mi, mj, mk, eW, zd, ze, zf, cO, zg, zh int32
	var ml, mm, eX, zi, mn, zj, mo, zk, zl, aA, gT, mp, mq, zm, zn, zo int32
	var ar, mr, ms, zp, zq, zr, zs, mt, mu, mv, mw, mx, zt, cP, my, zu int32
	var gU, zv, zw, q, mz, zx, zy, mA, mB, eY, mC, zz, mD, gV, mE, mF int32
	var cQ, zA, zB, zC, zD, gW, mG, mH, mI, zE, zF, zG, eZ, mJ, gX, mK int32
	var gY, mL, mM, cR, cS, mN, mO, Y, mP, mQ, zH, gZ, a4, cT, mR, zI int32
	var zJ, mS, mT, mU, mV, mW, cU, cV, zK, zL, zM, zN, aN, zO, mX, zP int32
	var mY, zQ, zR, a5, mZ, m0, m1, zS, m2, m3, m4, e0, m5, m6, zT, e1 int32
	var zU, cW, m7, m8, zV, g0, m9, zW, na, zX, zY, nb, bS, zZ, nc, nd int32
	var ne, nf, ng, z0, z1, aO, z2, z3, g1, g2, nh, ni, nj, nk, nl, cX int32
	var g3, nm, z4, w, nn, no, z5, z6, z7, z8, np, nq, g4, g5, z9, Aa int32
	var aB, Ab, Ac, Ad, Ae, bT, Af, Ag, g6, g7, nr, ns, nt, nu, bU, e2 int32
	var nv, nw, Ah, Ai, a6, nx, e3, ny, nz, nA, nB, nC, nD, g8, nE, nF int32
	var nG, a7, nH, e4, nI, Aj, nJ, Ak, Al, aP, nK, cY, g9, j, nL, Am int32
	var An, nM, nN, e5, nO, Ao, ha, e6, nP, Ap, hb, e7, nQ, Aq, nR, hc int32
	var nS, nT, cZ, Ar, As, At, Au, hd, nU, nV, nW, Av, Aw, Ax, e8, nX int32
	var e9, nY, fa, nZ, he, n0, n1, hf, n2, n3, n4, c0, c1, c2, c3, n5 int32
	var n6, J, n7, n8, Ay, Az, c4, bV, hg, AA, n9, a8, AB, bW, AC, c5 int32
	var oa, AD, AE, ob, oc, od, oe, of, og, oh, c6, c7, c8, c9, AF, hh int32
	var oi, oj, AG, AH, fb, AI, AJ, ok, AK, ol, AL, AM, r, om, AN, AO int32
	var AP, AQ, on, hi, oo, AR, op, a9, oq, hj, or, AS, aQ, hk, os, ot int32
	var AT, AU, ou, fc, ov, AV, AW, AX, k, ow, AY, AZ, ox, oy, fd, oz int32
	var A0, hl, fe, oA, A1, hm, ff, oB, A2, oC, hn, oD, oE, da, A3, A4 int32
	var A5, A6, ho, oF, oG, oH, A7, A8, A9, fg, oI, fh, oJ, fi, oK, hp int32
	var oL, oM, oN, hq, oO, oP, db, dc, dd, de, oQ, oR, K, oS, oT, Ba int32
	var Bb, df, bX, hr, Bc, oU, ba, Bd, bY, Be, dg, oV, Bf, Bg, oW, oX int32
	var oY, oZ, o0, o1, o2, dh, di, dj, dk, Bh, Bi, aR, Bj, o3, Bk, o4 int32
	var Bl, Bm, bb, o5, o6, o7, Bn, o8, o9, pa, dl, Bo, Bp, pb, Bq, Br int32
	var aS, Bs, Bt, dm, dn, pc, pd, hs, ht, pe, pf, bc, do, fj, fk, Bu int32
	var Bv, fl, pg, ph, pi, pj, Bw, Bx, as, aC, dp, By, Bz, BA, BB, pk int32
	var pl, fm, pm, BC, BD, BE, BF, BG, pn, dq, po, pp, pq, pr, hu, ps int32
	var pt, pu, pv, pw, px, py, pz, pA, pB, hv, BH, dr, BI, BJ, bZ, pC int32
	var pD, BK, BL, hw, hx, pE, pF, pG, pH, b0, pI, pJ, fn, BM, BN, bd int32
	var pK, fo, pL, pM, pN, pO, pP, pQ, hy, pR, pS, pT, pU, pV, BO, BP int32
	var pW, BQ, BR, aT, BS, BT, ds, dt, pX, pY, hz, hA, pZ, p0, be, du int32
	var fp, fq, BU, bf, p1, p2, p3, BV, BW, b1, p4, p5, BX, BY, p6, p7 int32
	var p8, p9, BZ, qa, hB, B0, qb, B1, B2, hC, B3, B4, b2, B5, qc, qd int32
	var qe, B6, B7, B8, B9, Ca, fr, qf, Cb, Cc, Cd, Ce, Cf, qg, dv, qh int32
	var qi, qj, qk, hD, ql, qm, Cg, Ch, Ci, qn, hE, Cj, qo, Ck, Cl, b3 int32
	var qp, qq, qr, Cm, Cn, Co, hF, fs, qs, Cp, Cq, Cr, Cs, Ct, qt, dw int32
	var qu, qv, qw, qx, hG, qy, qz, ft, qA, Cu, Cv, Cw, Cx, Cy, qB, dx int32
	var qC, qD, qE, qF, hH, qG, qH, qI, fu, fv, fw, fx, qJ, qK, Cz, CA int32
	var CB, CC, CD, CE, CF, aU, CG, CH, hI, hJ, qL, qM, qN, qO, b4, qP int32
	var fy, qQ, CI, CJ, bg, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, CK int32
	var CL, aD, b5, CM, CN, q1, q2, bh, CO, CP, hK, hL, q3, q4, q5, q6 int32
	var fz, q7, q8, b6, CQ, bi, q9, dy, ra, rb, rc, rd, re, rf, hM, rg int32
	var rh, ri, rj, CR, aV, CS, CT, dz, dA, rk, rl, hN, hO, rm, rn, bj int32
	var dB, fA, fB, CU, CV, CW, dC, ro, rp, hP, rq, rr, rs, rt, hQ, ru int32
	var rv, rw, rx, ry, fC, fD, fE, fF, rz, rA, CX, CY, CZ, C0, C1, hR int32
	var hS, rB, dD, rC, rD, rE, C2, rF, rG, C3, C4, C5, rH, rI, rJ, hT int32
	var rK, aE, fG, rL, rM, rN, C6, hU, C7, dE, rO, C8, C9, rP, rQ, Da int32
	var Db, Dc, hV, Dd, hW, dF, De, rR, rS, dG, Df, Dg, Dh, Di, rT, rU int32
	var rV, Dj, rW, hX, Dk, rX, Dl, Dm, an, rY, fH, rZ, Dn, Do, Dp, Q int32
	var r0, hY, r1, r2, r3, r4, fI, r5, r6, Dq, Dr, Ds, Dt, r7, r8, r9 int32
	var sa, sb, sc, Du, hZ, Dv, dH, sd, se, Dw, Dx, Dy, sf, at, Dz, sg int32
	var DA, DB, DC, DD, DE, h0, h1, sh, si, sj, sk, dI, sl, b7, sm, DF int32
	var DG, DH, sn, s, so, sp, sq, sr, ss, DI, DJ, st, su, fJ, sv, DK int32
	var sw, h2, sx, sy, dJ, DL, DM, DN, DO, h3, sz, sA, sB, DP, DQ, DR int32
	var fK, sC, h4, sD, sE, h5, sF, dK, dL, sG, sH, Z, sI, sJ, DS, h6 int32
	var bk, dM, sK, DT, DU, sL, sM, sN, sO, sP, dN, dO, DV, DW, DX, sQ int32
	var DY, DZ, D0, D1, sR, sS, sT, D2, sU, sV, D3, D4, D5, bl, bm, bn int32
	var bo, bp, dP, b8, sW, D6, D7, D8, t, sX, sY, sZ, D9, Ea, s0, s1 int32
	var fL, s2, Eb, s3, h7, s4, s5, dQ, Ec, Ed, Ee, Ef, h8, s6, s7, s8 int32
	var Eg, Eh, Ei, fM, s9, h9, ta, ia, tb, tc, dR, dS, td, te, aa, tf int32
	var tg, Ej, ib, bq, dT, th, Ek, El, ti, tj, tk, tl, tm, dU, dV, fN int32
	var tn, to, fO, tp, tq, tr, Em, ic, En, dW, ts, tt, Eo, Ep, Eq, tu int32
	var aF, Er, tv, Es, tw, Et, Eu, br, tx, ty, id, Ev, tz, tA, tB, tC int32
	var Ew, Ex, aW, Ey, Ez, dX, dY, tD, tE, ie, ig, tF, tG, bs, dZ, fP int32
	var fQ, EA, EB, fR, tH, tI, ih, tJ, tK, EC, ED, ab, EE, ii, EF, EG int32
	var EH, aG, tL, ij, EI, EJ, aX, EK, tM, EL, tN, EM, EN, bt, tO, tP int32
	var EO, tQ, tR, tS, EP, EQ, aY, tT, ER, ES, ik, il, tU, tV, tW, tX int32
	var b9, tY, fS, tZ, ET, EU, bu, t0, fT, t1, t2, t3, t4, t5, t6, t7 int32
	var t8, fU, t9, ua, ub, uc, ud, ue, fV, uf, EV, EW, EX, fW, EY, EZ int32
	var d0, ug, uh, ui, uj, im, uk, ul, um, E0, in, E1, d1, un, uo, E2 int32
	var E3, E4, up, aH, E5, uq, E6, ur, E7, E8, bv, us, ut, uu, E9, uv int32
	var uw, ux, Fa, Fb, uy, Fc, io, Fd, d2, uz, uA, Fe, Ff, Fg, uB, au int32
	var fX, Fh, Fi, Fj, Fk, Fl, fY, uC, uD, uE, ca, Fm, Fn, ip, iq, uF int32
	var uG, uH, uI, uJ, uK, d3, cb, Fo, Fp, uL, av, uM, uN, uO, uP, uQ int32
	var uR, Fq, Fr, Fs, Ft, uS, uT, ir, is, it, iu, iv, uU, uV, uW, fZ int32
	var iw, uX, Fu, uY, ix, uZ, Fv, u0, iy, u1, u2, u3, u4, Fw, u5, u6 int32
	var Fx, u7, u8, Fy, cc, u9, va, Fz, vb, vc, d4, d5, d6, ac, ad, ae int32
	var af, vd, ve, vf, FA, x, y, z, vg, cd, vh, vi, FB, vj, vk, l int32
	var n, o, vl, vm, vn, vo, FC, vp, vq, FD, FE, FF, iz, f0, f1, f2 int32
	var f3, f4, f5, vr, ce, cf, cg, ch, ci, cj, ck, cl, vs, vt, d7, d8 int32
	var d9, aZ, ea, eb, ec, vu, vv, ed, ee, ef, eg, eh, ei, ej, ek, vw int32
	var R, S, T, U, vx, ag, ah, ai, aj, ak, al, vy, vz, A, B, C int32
	var D, E, F, G, H, bw, bx, by, bz, bA, bB, bC, bD, vA, vB, el int32
	var em, en, eo, ep, eq, er, cm, cn, co, cp, cq, cr, cs, vC, vD, es int32
	var et, eu, ev, ew, ex, f6, f7, f8, f9, ga, gb, vE, vF, bE, bF, bG int32
	var bH, bI, vG, vH, d, f, e, g, FG, vI, p, u, aw, FH, vJ, vK int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xx, xA, zD, zG, Au, Ax, A6, A9, CD, C1, C5, DC, DO, DR, D5, Ef
	_, _ = Ei, FF
	iA = 0
	vL = m.G0
	b = vL - 320
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = iA
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch vM {
	case 0:
		goto du
	case 1:
		goto dv
	case 2:
		goto dw
	case 3:
		goto dx
	case 4:
		goto dy
	case 5:
		goto dz
	case 6:
		goto dA
	case 7:
		goto dB
	case 8:
		goto dC
	default:
		vJ = b
		vK = iA
	}
dD:
	m.G0 = vJ + 320
	return vK
i:
	FH = *(*int32)(unsafe.Add(a, uint32(aw)+316))
	vJ = aw
	vK = FH
	goto dD
c:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = -1
	Fn6244(m, p)
	a = m.M
	aw = u
	goto i
a:
	FG = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if FG == 0 {
		p = d
		u = e
		goto c
	}
	Fn6671(m, 0)
	a = m.M
	vI = m.G1
	Fn6231(m, vI+45715, g, vI+2714)
	a = m.M
	p = d
	u = e
	goto c
x:
	if bI == 0 {
		d = bE
		f = bF
		e = bG
		g = bH
		goto a
	}
	vG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < vG {
		d = bE
		f = bF
		e = bG
		g = bH
		goto a
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = vH
	if vH != 0 {
		d = bE
		f = bF
		e = bG
		g = bH
		goto a
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	d = bE
	f = bF
	e = bG
	g = bH
	goto a
ay:
	vE = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < vE {
		bE = f6
		bF = f7
		bG = f8
		bH = f9
		bI = gb
		goto x
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = vF
	if vF != 0 {
		bE = f6
		bF = f7
		bG = f8
		bH = f9
		bI = gb
		goto x
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	bE = f6
	bF = f7
	bG = f8
	bH = f9
	bI = gb
	goto x
y:
	if ew == 0 {
		bE = es
		bF = et
		bG = eu
		bH = ev
		bI = ex
		goto x
	}
	f6 = es
	f7 = et
	f8 = eu
	f9 = ev
	ga = ew
	gb = ex
	goto ay
z:
	vC = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < vC {
		es = cm
		et = cn
		eu = co
		ev = cp
		ew = cq
		ex = cs
		goto y
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = vD
	if vD != 0 {
		es = cm
		et = cn
		eu = co
		ev = cp
		ew = cq
		ex = cs
		goto y
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	es = cm
	et = cn
	eu = co
	ev = cp
	ew = cq
	ex = cs
	goto y
A:
	if eq == 0 {
		es = el
		et = em
		eu = en
		ev = eo
		ew = ep
		ex = er
		goto y
	}
	cm = el
	cn = em
	co = en
	cp = eo
	cq = ep
	cr = eq
	cs = er
	goto z
p:
	vA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vA {
		el = bw
		em = bx
		en = by
		eo = bz
		ep = bB
		eq = bC
		er = bD
		goto A
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vB
	if vB != 0 {
		el = bw
		em = bx
		en = by
		eo = bz
		ep = bB
		eq = bC
		er = bD
		goto A
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	el = bw
	em = bx
	en = by
	eo = bz
	ep = bB
	eq = bC
	er = bD
	goto A
e:
	if E == 0 {
		el = A
		em = B
		en = C
		eo = D
		ep = F
		eq = G
		er = H
		goto A
	}
	bw = A
	bx = B
	by = C
	bz = D
	bA = E
	bB = F
	bC = G
	bD = H
	goto p
h:
	vy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < vy {
		A = l0
		B = l1
		C = b
		D = ah
		E = ai
		F = aj
		G = ak
		H = al
		goto e
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = vz
	if vz != 0 {
		A = l0
		B = l1
		C = b
		D = ah
		E = ai
		F = aj
		G = ak
		H = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	A = l0
	B = l1
	C = b
	D = ah
	E = ai
	F = aj
	G = ak
	H = al
	goto e
f:
	vx = 0
	ag = R
	ah = S
	ai = T
	aj = vx
	ak = U
	al = vx
	goto h
q:
	vw = 0
	bw = l0
	bx = l1
	by = b
	bz = ej
	bA = h
	bB = vw
	bC = vw
	bD = ek
	goto p
B:
	if ed == 0 {
		A = l0
		B = l1
		C = b
		D = ee
		E = ef
		F = eg
		G = eh
		H = ei
		goto e
	}
	ag = ed
	ah = ee
	ai = ef
	aj = eg
	ak = eh
	al = ei
	goto h
r:
	if aZ == 0 {
		goto Z
	}
	vu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < vu {
		goto Z
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = vv
	if vv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Z:
	ed = d7
	ee = d8
	ef = d9
	eg = eb
	eh = ea
	ei = ec
	goto B
C:
	vs = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < vs {
		d7 = cf
		d8 = cg
		d9 = ch
		aZ = ci
		ea = cj
		eb = ck
		ec = cl
		goto r
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vt
	if vt != 0 {
		d7 = cf
		d8 = cg
		d9 = ch
		aZ = ci
		ea = cj
		eb = ck
		ec = cl
		goto r
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	d7 = cf
	d8 = cg
	d9 = ch
	aZ = ci
	ea = cj
	eb = ck
	ec = cl
	goto r
D:
	vr = 0
	ce = f0
	cf = vr
	cg = f1
	ch = f2
	ci = f3
	cj = f4
	ck = vr
	cl = f5
	goto C
az:
	vn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < vn {
		goto aA
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = vo
	if vo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	FC = Fn6713(m)
	a = m.M
	if FC != 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = vm
	vp = m.G1
	if bq != 0 {
		goto dF
	}
	vq = 29034
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = vp + vq
	FD = m.G34
	FE = *(*int32)(unsafe.Add(a, uint32(FD)))
	FF = m.Env.PyErr_Format(m, FE, vp+55203, b+96)
	a = m.M
dE:
	iz = 0
	d7 = 0
	d8 = 3202
	d9 = h
	aZ = bq
	ea = iz
	eb = iz
	ec = iz
	goto r
b:
	vl = 0
	bw = l0
	bx = l1
	by = b
	bz = l
	bA = n
	bB = o
	bC = vl
	bD = vl
	goto p
aB:
	l = 3203
	n = h
	o = 0
	goto b
E:
	vh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < vi {
		goto dH
	}
	FB = m.G5
	*(*int32)(unsafe.Add(a, uint32(FB))) = vi + 1
dH:
	vj = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < vj {
		p = l0
		u = b
		goto c
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = vk
	if vk != 0 {
		p = l0
		u = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	p = l0
	u = b
	goto c
aC:
	l = 3212
	n = h
	o = 0
	goto b
d:
	vg = 0
	A = l0
	B = l1
	C = b
	D = x
	E = y
	F = vg
	G = z
	H = vg
	goto e
aa:
	x = 3213
	y = h
	z = 0
	goto d
F:
	ve = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ve
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	if 1073741823 < vf {
		p = l0
		u = b
		goto c
	}
	FA = m.G5
	*(*int32)(unsafe.Add(a, uint32(FA))) = vf + 1
	p = l0
	u = b
	goto c
g:
	vd = 0
	f0 = ac
	f1 = ad
	f2 = ae
	f3 = af
	f4 = vd
	f5 = vd
	goto D
s:
	ac = d4
	ad = d5
	ae = 0
	af = d6
	goto g
G:
	u9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u9
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	if 1073741823 < va {
		goto dI
	}
	Fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(Fz))) = va + 1
dI:
	vb = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < vb {
		p = l0
		u = b
		goto c
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = vc
	if vc != 0 {
		p = l0
		u = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	p = l0
	u = b
	goto c
H:
	u7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u7
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	if 1073741823 < u8 {
		p = l0
		u = b
		goto c
	}
	Fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(Fy))) = u8 + 1
	p = l0
	u = b
	goto c
j:
	u5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u5
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	if 1073741823 < u6 {
		p = l0
		u = b
		goto c
	}
	Fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(Fx))) = u6 + 1
	p = l0
	u = b
	goto c
I:
	u3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u3
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	if 1073741823 < u4 {
		p = l0
		u = b
		goto c
	}
	Fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(Fw))) = u4 + 1
	p = l0
	u = b
	goto c
dJ:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jB = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	wN = m.G9
	wO = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[14])))
	if jB == wN {
		goto dK
	}
	wP = m.G10
	if jB != wP {
		goto dL
	}
dK:
	wQ = Fn6774(m, gn, jC)
	a = m.M
	V = wQ
dM:
	if V != 0 {
		goto dN
	}
	d = l0
	f = l1
	e = b
	g = 3189
	goto a
dO:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ez == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jz {
		goto ab
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = jA
	if jA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aw = b
	goto i
J:
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < jy {
		p = l0
		u = b
		goto c
	}
	wM = m.G5
	*(*int32)(unsafe.Add(a, uint32(wM))) = jy + 1
	p = l0
	u = b
	goto c
ac:
	wb = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[15])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	wc = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(wc)+72))
	if iX == 0 {
		goto dP
	}
	wd = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, gg, iW)
	a = m.M
	bJ = wd
dQ:
	if bJ != 0 {
		goto dR
	}
	iY = 0
	R = ao
	S = 3181
	T = iY
	U = iY
	goto f
dC:
	if l2 != 0 {
		goto I
	}
	d = l0
	f = l1
	e = b
	g = 3293
	goto a
dB:
	if l2 != 0 {
		goto j
	}
	d = l0
	f = l1
	e = b
	g = 3290
	goto a
dA:
	if l2 != 0 {
		goto j
	}
	d = l0
	f = l1
	e = b
	g = 3288
	goto a
dz:
	if l2 != 0 {
		goto H
	}
	d = l0
	f = l1
	e = b
	g = 3285
	goto a
dy:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iV
	if l2 != 0 {
		cc = iU
		goto G
	}
	x = 3261
	y = iU
	z = iV
	goto d
dx:
	if l2 != 0 {
		goto F
	}
	d = l0
	f = l1
	e = b
	g = 3225
	goto a
dw:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iT
	if l2 != 0 {
		cd = iS
		goto E
	}
	x = 3210
	y = iS
	z = iT
	goto d
dv:
	if l2 != 0 {
		goto J
	}
	d = l0
	f = l1
	e = b
	g = 3186
	goto a
du:
	vN = m.G5
	if l2 == vN {
		goto dS
	}
	iB = 3178
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = iB
		goto a
	}
	vO = m.G1
	vP = m.G16
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	m.Env.PyErr_SetString(m, vQ, vO+67704)
	a = m.M
	d = l0
	f = l1
	e = b
	g = iB
	goto a
dS:
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[16])))
	if vS == 0 {
		goto t
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	iC = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	vT = m.G9
	vU = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[14])))
	if iC == vT {
		goto dT
	}
	vV = m.G10
	if iC != vV {
		goto dU
	}
dT:
	vW = Fn6774(m, gc, iD)
	a = m.M
	I = vW
dV:
	if I != 0 {
		goto dW
	}
	d = l0
	f = l1
	e = b
	g = 3179
	goto a
t:
	iO = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[7])))
	gf = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[17])))
	v7 = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, v6, gf, v7)
	a = m.M
	if ct == 0 {
		goto dX
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iP {
		ao = ct
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iP + 1
	ao = ct
	goto ac
dU:
	vX = m.Env.PyObject_GetItem(m, gc, iD)
	a = m.M
	I = vX
	goto dV
dW:
	iE = 0
	gd = 3179
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[18])))
	iF = Fn6726(m, I, vZ)
	a = m.M
	if iF < iE {
		d4 = I
		d5 = gd
		d6 = iE
		goto s
	}
	if iF != 0 {
		goto aD
	}
	iG = 0
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[19])))
	iH = Fn6726(m, I, v1)
	a = m.M
	if iH < iG {
		d4 = I
		d5 = gd
		d6 = iG
		goto s
	}
	if iH != 0 {
		goto aD
	}
	iI = 0
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[20])))
	iJ = Fn6726(m, I, v3)
	a = m.M
	if iJ < iI {
		d4 = I
		d5 = gd
		d6 = iI
		goto s
	}
	iK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iK {
		goto aE
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iL
	if iL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	if iJ != 0 {
		goto t
	}
	v4 = m.G12
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	ge = 0
	Fn6267(m, v5, ge, ge, ge)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 3179
	goto a
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iM {
		goto t
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iN
	if iN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto t
dX:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto aF
	}
	v8 = m.G20
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_GivenExceptionMatches(m, iQ, v9)
	a = m.M
	if wa != 0 {
		goto dY
	}
	d = l0
	f = l1
	e = b
	g = 3181
	goto a
aF:
	iR = Fn6234(m, gf)
	a = m.M
	if iR != 0 {
		ao = iR
		goto ac
	}
	d = l0
	f = l1
	e = b
	g = 3181
	goto a
dY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
dP:
	we = m.Env.PyObject_GetAttr(m, gg, iW)
	a = m.M
	bJ = we
	goto dQ
dR:
	wf = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	wg = m.G32
	if wf == wg {
		goto dZ
	}
	cu = ao
	bK = 0
	i3 = b + 292
	i4 = -2147483646
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bJ
	wh = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = wh
	i5 = 0
	ey = Fn6211(m, cu, i3, i4, i5)
	a = m.M
	if bK == i5 {
		goto ad
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i6 {
		goto ad
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = i7
	if i7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ad:
	i8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i8 {
		goto aG
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i9
	if i9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aG:
	ja = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ja {
		goto aH
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jb
	if jb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aH:
	if ey != 0 {
		goto d1
	}
	d = l0
	f = l1
	e = b
	g = 3181
	goto a
dZ:
	gh = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < iZ {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = iZ + 1
d2:
	i0 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < i0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = i0 + 1
d3:
	i1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i1 {
		goto aI
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i2
	if i2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aI:
	cu = gh
	bK = gi
	i3 = b + 288
	i4 = 3
	goto d0
d1:
	jc = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jc {
		goto aJ
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = jd
	if jd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aJ:
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	wk = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[21])))
	je = m.Env.PySequence_Contains(m, wj, wk)
	a = m.M
	if !(0 <= je) {
		d = l0
		f = l1
		e = b
		g = 3182
		goto a
	}
	if je != 0 {
		goto d4
	}
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	wn = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[21])))
	wo = *(*int32)(unsafe.Add(a, uint32(c)+88))
	wp = m.Env.PyObject_SetItem(m, wm, wn, wo)
	a = m.M
	if !(0 <= wp) {
		d = l0
		f = l1
		e = b
		g = 3183
		goto a
	}
d4:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jf = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	wq = m.G9
	wr = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[14])))
	if jf == wq {
		goto d5
	}
	ws = m.G10
	if jf != ws {
		goto d6
	}
d5:
	wt = Fn6774(m, gj, jg)
	a = m.M
	L = wt
d7:
	if L != 0 {
		goto d8
	}
	d = l0
	f = l1
	e = b
	g = 3185
	goto a
d6:
	wu = m.Env.PyObject_GetItem(m, gj, jg)
	a = m.M
	L = wu
	goto d7
d8:
	wv = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[20])))
	ww = m.G5
	if cv != ww {
		goto d9
	}
	wx = m.G5
	if L != wx {
		goto K
	}
	cw = 1
L:
	jm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jm {
		goto aK
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jn
	if jn != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	if cw == 0 {
		goto dJ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jo = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jo {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jo + 1
ea:
	wH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = wH
	wI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = wI
	wJ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = wJ
	wK = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bL
	cx = m.Env.PyObject_VectorcallMethod(m, wL, b+288, int32(-2147483644), int32(0))
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jp {
		goto aL
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jq
	if jq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aL:
	jr = 3186
	if cx == 0 {
		d = l0
		f = l1
		e = b
		g = jr
		goto a
	}
	js = Fn6676(m, l0, cx, b+316)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jt {
		goto aM
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ju
	if ju != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aM:
	if js == 1 {
		goto dO
	}
	if js != 0 {
		d = l0
		f = l1
		e = b
		g = jr
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+316))
	jv = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < jv {
		goto J
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = jw
	if jw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
	goto J
eb:
	wG = m.Env.PyUnicode_Equal(m, L, cv)
	a = m.M
	cw = base.B2i32(wG != 0)
	goto L
K:
	jh = 3185
	ax = m.Env.PyObject_RichCompare(m, L, cv, int32(2))
	a = m.M
	if ax != 0 {
		goto ec
	}
	ji = 0
	ac = L
	ad = jh
	ae = ji
	af = ji
	goto g
d9:
	gk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	wy = m.G25
	if gk == wy {
		goto K
	}
	wz = m.G27
	if gk != wz {
		goto ed
	}
	if L != cv {
		goto K
	}
	cw = 1
	goto L
ed:
	wA = m.G33
	if gk != wA {
		goto K
	}
	if L != cv {
		goto eb
	}
	cw = 1
	goto L
ec:
	wB = m.G26
	if ax == wB {
		goto aN
	}
	wC = m.G14
	if ax == wC {
		goto aN
	}
	wD = m.G5
	if ax != wD {
		goto ee
	}
aN:
	wE = m.G26
	gl = base.B2i32(ax == wE)
ef:
	jj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jj {
		goto aO
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jk
	if jk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aO:
	jl = 0
	if jl <= gl {
		cw = gl
		goto L
	}
	d4 = L
	d5 = jh
	d6 = jl
	goto s
ee:
	wF = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	gl = wF
	goto ef
dL:
	wR = m.Env.PyObject_GetItem(m, gn, jC)
	a = m.M
	V = wR
	goto dM
dN:
	wS = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[18])))
	wT = m.G5
	if cy != wT {
		goto eg
	}
	wU = m.G5
	wV = m.G26
	if V != wU {
		goto M
	}
	cz = wV
N:
	jG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jG {
		goto aP
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jH
	if jH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cz
	jI = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[7])))
	gq = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[22])))
	w5 = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, w4, gq, w5)
	a = m.M
	if cA == 0 {
		goto eh
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jJ {
		ay = cA
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jJ + 1
	ay = cA
aQ:
	w9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	xa = m.G32
	if w9 == xa {
		goto ei
	}
	bM = 0
	cB = ay
	jQ = b + 292
	jR = -2147483647
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bM
	xb = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = xb
	jS = 0
	jT = Fn6211(m, cB, jQ, jR, jS)
	a = m.M
	if bM == jS {
		goto ae
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jU {
		goto ae
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jV
	if jV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ae:
	jW = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jW {
		goto aR
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jX
	if jX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aR:
	if jT != 0 {
		goto ek
	}
	d = l0
	f = l1
	e = b
	g = 3190
	goto a
M:
	jE = m.Env.PyObject_RichCompare(m, V, cy, int32(2))
	a = m.M
	if jE != 0 {
		cz = jE
		goto N
	}
	jF = 0
	ac = V
	ad = 3189
	ae = jF
	af = jF
	goto g
eg:
	gp = *(*int32)(unsafe.Add(a, uint32(V)+4))
	wW = m.G25
	if gp == wW {
		goto M
	}
	wX = m.G27
	if gp != wX {
		goto el
	}
	wY = m.G26
	if V == cy {
		cz = wY
		goto N
	}
	goto M
el:
	wZ = m.G33
	if gp != wZ {
		goto M
	}
	w0 = m.G26
	if V == cy {
		cz = w0
		goto N
	}
	w1 = m.G14
	w2 = m.G26
	w3 = m.Env.PyUnicode_Equal(m, V, cy)
	a = m.M
	if w3 != 0 {
		goto em
	}
	jD = w1
en:
	cz = jD
	goto N
em:
	jD = w2
	goto en
eh:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK == 0 {
		goto aS
	}
	w6 = m.G20
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w8 = m.Env.PyErr_GivenExceptionMatches(m, jK, w7)
	a = m.M
	if w8 != 0 {
		goto eo
	}
	d = l0
	f = l1
	e = b
	g = 3190
	goto a
aS:
	jL = Fn6234(m, gq)
	a = m.M
	if jL != 0 {
		ay = jL
		goto aQ
	}
	d = l0
	f = l1
	e = b
	g = 3190
	goto a
eo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
ei:
	gr = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < jM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = jM + 1
ep:
	jN = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < jN {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = jN + 1
eq:
	jO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jO {
		goto aT
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jP
	if jP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	bM = gs
	cB = gr
	jQ = b + 288
	jR = 2
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jT
	xc = m.G5
	jY = *(*int32)(unsafe.Add(a, uint32(xc)))
	if 1073741823 < jY {
		goto er
	}
	xd = m.G5
	*(*int32)(unsafe.Add(a, uint32(xd))) = jY + 1
er:
	xe = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = xe
	xf = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[23])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	xg = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(xg)+72))
	if j0 == 0 {
		goto es
	}
	xh = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, gt, jZ)
	a = m.M
	N = xh
et:
	if N != 0 {
		goto eu
	}
	d = l0
	f = l1
	e = b
	g = 3192
	goto a
es:
	xi = m.Env.PyObject_GetAttr(m, gt, jZ)
	a = m.M
	N = xi
	goto et
eu:
	j1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	xj = m.G11
	if j1 == xj {
		goto ev
	}
	xk = m.G13
	if j1 != xk {
		goto ew
	}
ev:
	j2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if j2 <= 1073741823 {
		goto ex
	}
	h = N
	eE = 0
	bN = 0
af:
	cC = b + 288 | 4
	ap = b + 292
	O = eE
k:
	if bN != 0 {
		goto ey
	}
	xn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xo = m.G11
	j9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if xn != xo {
		goto ez
	}
	if j9 <= O {
		goto O
	}
	xp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(xp+O<<2)))
	ka = *(*int32)(unsafe.Add(a, uint32(gv)))
	if ka < 1073741824 {
		gx = gv
		kc = ka
		goto aU
	}
	gy = gv
aV:
	rK = gy
	aE = O + 1
eA:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rK
	if fG == 0 {
		goto ag
	}
	rL = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < rL {
		goto ag
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = rM
	if rM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
ag:
	rN = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[7])))
	hU = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[24])))
	C7 = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	dE = m.Env.X_PyDict_GetItem_KnownHash(m, C6, hU, C7)
	a = m.M
	if dE == 0 {
		goto eB
	}
	rO = *(*int32)(unsafe.Add(a, uint32(dE)))
	if rO < 1073741824 {
		goto eC
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+4))
	if C9 == dE {
		goto ah
	}
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	sW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < sW {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = sW + 1
eD:
	D6 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = D6
	D7 = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b8
	t = m.Env.PyObject_VectorcallMethod(m, D8, b+288, int32(-2147483646), int32(0))
	a = m.M
	sX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < sX {
		goto aX
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = sY
	if sY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aX:
	if t != 0 {
		goto eE
	}
	l = 3202
	n = h
	o = 0
	goto b
aY:
	if 1073741823 < gu {
		h = eB
		eE = eC
		bN = eD
		goto af
	}
	j8 = gu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = j8
	if j8 != 0 {
		h = eB
		eE = eC
		bN = eD
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	h = eB
	eE = eC
	bN = eD
	goto af
ew:
	j5 = 3192
	j6 = 0
	eA = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if eA != 0 {
		goto eF
	}
	R = N
	S = j5
	T = 0
	U = j6
	goto f
ex:
	j3 = j2 + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = j3
	j4 = 0
	gu = j3
	eB = N
	eC = j4
	eD = j4
	goto aY
eF:
	xl = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(xl)+112))
	if j7 == 0 {
		R = N
		S = j5
		T = eA
		U = j6
		goto f
	}
	xm = *(*int32)(unsafe.Add(a, uint32(N)))
	gu = xm
	eB = eA
	eC = -1
	eD = j7
	goto aY
aZ:
	fZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if fZ != 0 {
		goto eG
	}
	x = 3215
	y = h
	z = 0
	goto d
a0:
	uV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < uV {
		goto a1
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = uW
	if uW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a1:
	if uU == 0 {
		O = aE
		goto k
	}
	goto aZ
ai:
	ed = ir
	ee = is
	ef = it
	eg = iu
	eh = 0
	ei = iv
	goto B
u:
	tr = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[7])))
	ic = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[26])))
	En = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, Em, ic, En)
	a = m.M
	if dW == 0 {
		goto eH
	}
	ts = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ts {
		aF = dW
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = ts + 1
	aF = dW
a2:
	Er = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[27])))
	Es = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(Es)+72))
	if tw == 0 {
		goto eI
	}
	Et = m.T0[tw].(func(*base.Module, int32, int32) int32)(m, aF, tv)
	a = m.M
	br = Et
eJ:
	if br != 0 {
		goto eK
	}
	R = aF
	S = 3203
	T = h
	U = 0
	goto f
a3:
	l = 3194
	n = h
	o = 0
	goto b
a4:
	ej = 3199
	ek = fH
	goto q
o:
	dP = 0
	if bl == dP {
		A = l0
		B = l1
		C = b
		D = bm
		E = bn
		F = dP
		G = bo
		H = bp
		goto e
	}
	ce = bl
	cf = dP
	cg = bm
	ch = bn
	ci = dP
	cj = bo
	ck = dP
	cl = bp
	goto C
O:
	kf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kf {
		goto a5
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kg
	if kg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a5:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	xt = m.G5
	if eF == xt {
		goto eL
	}
	cD = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if cD == 2 {
		goto eM
	}
	if cD < 3 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	xu = m.G1
	xv = m.G34
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = m.Env.PyErr_Format(m, xw, xu+106052, b+256)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 3218
	goto a
ey:
	kd = m.T0[bN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if kd != 0 {
		rK = kd
		aE = O
		goto eA
	}
	ke = m.Env.PyErr_Occurred(m)
	a = m.M
	if ke == 0 {
		goto O
	}
	xq = m.G15
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = Fn6268(m, ke, xr)
	a = m.M
	if xs != 0 {
		goto eO
	}
	l = 3192
	n = h
	o = 0
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(gx))) = kc + 1
	gy = gx
	goto aV
ez:
	if j9 <= O {
		goto O
	}
	gw = *(*int32)(unsafe.Add(a, uint32(h+16+O<<2)))
	kb = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < kb {
		gy = gw
		goto aV
	}
	gx = gw
	kc = kb
	goto aU
eO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
eL:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x7 = m.G26
	if cI == x7 {
		goto a6
	}
	x8 = m.G14
	if cI == x8 {
		goto a6
	}
	x9 = m.G5
	if cI != x9 {
		goto eP
	}
a6:
	ya = m.G26
	k9 = base.B2i32(cI == ya)
eQ:
	if k9 == 0 {
		goto l
	}
	yb = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[28])))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	yc = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(yc)+72))
	if lb == 0 {
		goto eR
	}
	yd = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, gG, la)
	a = m.M
	am = yd
eS:
	lc = 3228
	if am == 0 {
		d = l0
		f = l1
		e = b
		g = lc
		goto a
	}
	yf = m.G26
	if am == yf {
		goto a7
	}
	yg = m.G14
	if am == yg {
		goto a7
	}
	yh = m.G5
	if am != yh {
		goto eT
	}
a7:
	yi = m.G26
	lf = base.B2i32(am == yi)
eU:
	lg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lg {
		goto a8
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lh
	if lh != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a8:
	if lf == 0 {
		goto l
	}
	yj = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(c)+80))
	li = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[29])))
	if X == li {
		goto l
	}
	yk = m.G5
	if X == yk {
		goto eV
	}
	yl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ym = m.G33
	if yl != ym {
		goto eW
	}
	yn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if yn != 1 {
		goto eX
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	gH = cJ & 32
	lj = int32(uint32(cJ)>>2) & 7
	if lj == 1 {
		goto eY
	}
	if lj != 2 {
		goto eZ
	}
	if gH == 0 {
		goto e0
	}
	if cJ&64 != 0 {
		goto e1
	}
	lk = 28
e2:
	yo = int32(*(*uint16)(unsafe.Add(a, uint32(X+lk))))
	cK = yo
P:
	if cK == 47 {
		lo = 2
		goto e3
	}
eX:
	lo = 3
e3:
	lq = base.B2i32(3 == lo)
e4:
	if lq == 0 {
		goto l
	}
eV:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lr
	yx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = yx
	yy = m.G9
	ls = Fn6211(m, yy, b+292, -2147483647, lr)
	a = m.M
	if ls != 0 {
		goto e5
	}
	d = l0
	f = l1
	e = b
	g = 3229
	goto a
eM:
	gz = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	kk = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < kk {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = kk + 1
e6:
	gA = *(*int32)(unsafe.Add(a, uint32(eF)+20))
	kl = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < kl {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = kl + 1
e7:
	xB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gz
	Fn6136(m, xB)
	a = m.M
	xC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gA
	Fn6136(m, xC)
	a = m.M
	km = 3219
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[30])))
	aI = Fn6204(m, xE)
	a = m.M
	if aI == 0 {
		d = l0
		f = l1
		e = b
		g = km
		goto a
	}
	xF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	xG = m.G32
	if xF == xG {
		goto e8
	}
	a0 = aI
	cG = 0
	eG = -2147483646
	eH = ap
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cG
	xH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = xH
	xI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = xI
	eI = Fn6211(m, a0, eH, eG, 0)
	a = m.M
	Fn6136(m, cG)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kr {
		goto a9
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ks
	if ks != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a9:
	if eI == 0 {
		d = l0
		f = l1
		e = b
		g = km
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < kt {
		goto ba
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = ku
	if ku != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ba:
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[31])))
	W = Fn6204(m, xK)
	a = m.M
	if W != 0 {
		goto e9
	}
	d = l0
	f = l1
	e = b
	g = 3220
	goto a
eN:
	kh = 3218
	if cD < 0 {
		d = l0
		f = l1
		e = b
		g = kh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cD
	ki = m.G1
	if cD == 1 {
		goto fa
	}
	kj = 29034
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ki + kj
	xy = m.G34
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	xA = m.Env.PyErr_Format(m, xz, ki+55203, b+272)
	a = m.M
	d = l0
	f = l1
	e = b
	g = kh
	goto a
fa:
	kj = 106588
	goto fb
e8:
	cE = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kn {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = kn + 1
fc:
	ko = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ko {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ko + 1
fd:
	gB = 3
	gC = b + 288
	kp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kp {
		a0 = cE
		cG = cF
		eG = gB
		eH = gC
		goto aj
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kq
	if kq != 0 {
		a0 = cE
		cG = cF
		eG = gB
		eH = gC
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	a0 = cE
	cG = cF
	eG = gB
	eH = gC
	goto aj
e9:
	xL = m.G1
	kv = 0
	xM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	xN = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[32])))
	xO = m.G5
	az = Fn6708(m, xM, xN, xO)
	a = m.M
	if az == 0 {
		l = 3222
		n = W
		o = kv
		goto b
	}
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[33])))
	aJ = Fn6204(m, xQ)
	a = m.M
	if aJ == 0 {
		bw = l0
		bx = l1
		by = b
		bz = 3223
		bA = W
		bB = kv
		bC = 0
		bD = az
		goto p
	}
	xR = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[34])))
	xS = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(xS)+72))
	if kx == 0 {
		goto fe
	}
	xT = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, aJ, kw)
	a = m.M
	a1 = xT
ff:
	if a1 != 0 {
		goto fg
	}
	ky = 0
	f0 = aJ
	f1 = 3223
	f2 = W
	f3 = ky
	f4 = ky
	f5 = az
	goto D
fe:
	xU = m.Env.PyObject_GetAttr(m, aJ, kw)
	a = m.M
	a1 = xU
	goto ff
fg:
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kz {
		goto bb
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kA
	if kA != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bb:
	xV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	kB = m.Env.PyObject_IsInstance(m, xV, a1)
	a = m.M
	if kB == -1 {
		bw = l0
		bx = l1
		by = b
		bz = 3223
		bA = W
		bB = 0
		bC = a1
		bD = az
		goto p
	}
	kC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kC {
		goto bc
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kD
	if kD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bc:
	xW = m.G14
	xX = m.G26
	if kB != 0 {
		goto fh
	}
	aK = xW
fi:
	kE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kE {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = kE + 1
fj:
	xY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	xZ = m.G32
	if xY == xZ {
		goto fk
	}
	kJ = -2147483648
	bO = W
	eJ = 0
	kK = cC
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = az
	x0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = x0
	x1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[35])))
	if a2 == 0 {
		kU = bO
		kV = eJ
		kW = aK
		kX = az
		goto fm
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kL {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = kL + 1
fn:
	eK = m.Env.PyObject_Vectorcall(m, bO, kK, kJ, a2)
	a = m.M
	Fn6136(m, eJ)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kM {
		goto bd
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kN
	if kN != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bd:
	kO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kO {
		goto be
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kP
	if kP != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
be:
	kQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kQ {
		goto bf
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kR
	if kR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bf:
	kS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kS {
		goto bg
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kT
	if kT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bg:
	if eK != 0 {
		goto fo
	}
	eL = 0
	kU = eL
	kV = eL
	kW = eL
	kX = eL
fm:
	A = l0
	B = l1
	C = b
	D = 3220
	E = kU
	F = kV
	G = kW
	H = kX
	goto e
fh:
	aK = xX
	goto fi
fk:
	gD = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < kF {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = kF + 1
fp:
	kG = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < kG {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = kG + 1
fq:
	kH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kH {
		goto bh
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kI
	if kI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bh:
	kJ = 1
	bO = gD
	eJ = gE
	kK = b + 288
	goto fl
fo:
	kY = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kY {
		goto bi
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kZ
	if kZ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	k0 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < k0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = k0 + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eM
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = x2
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = x3
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = x4
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[36])))
	k1 = 0
	cH = m.Env.PyObject_VectorcallMethod(m, x6, b+288, int32(-2147483644), k1)
	a = m.M
	Fn6136(m, eM)
	a = m.M
	k2 = 3225
	if cH == k1 {
		d = l0
		f = l1
		e = b
		g = k2
		goto a
	}
	k3 = Fn6676(m, l0, cH, b+316)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k4 {
		goto bj
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k5
	if k5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bj:
	if k3 == 1 {
		goto fs
	}
	if k3 != 0 {
		d = l0
		f = l1
		e = b
		g = k2
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+316))
	k6 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < k6 {
		goto F
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = k7
	if k7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
	goto F
fs:
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aw = b
	goto i
eP:
	k8 = m.Env.PyObject_IsTrue(m, cI)
	a = m.M
	if 0 <= k8 {
		k9 = k8
		goto eQ
	}
	d = l0
	f = l1
	e = b
	g = 3228
	goto a
bk:
	hT = 0
	ed = rH
	ee = rI
	ef = hT
	eg = rJ
	eh = hT
	ei = hT
	goto B
bl:
	rD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rD {
		goto bm
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rE
	if rE != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bm:
	C2 = Fn6713(m)
	a = m.M
	if C2 != 0 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = rC
	rF = m.G1
	if a4 != 0 {
		goto fu
	}
	rG = 29034
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rF + rG
	C3 = m.G34
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	C5 = m.Env.PyErr_Format(m, C4, rF+55203, b+240)
	a = m.M
ft:
	A = l0
	B = l1
	C = b
	D = 3239
	E = i
	F = 0
	G = a4
	H = 0
	goto e
v:
	x = dD
	y = i
	z = 0
	goto d
ak:
	rB = 0
	ag = j
	ah = hR
	ai = i
	aj = rB
	ak = hS
	al = rB
	goto h
Q:
	rz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rz {
		goto bn
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rA
	if rA != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bn:
	CX = Fn6713(m)
	a = m.M
	if CX != 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fC
	CY = m.G1
	CZ = m.G34
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	C1 = m.Env.PyErr_Format(m, C0, CY+55203, b+192)
	a = m.M
fw:
	bl = bV
	bm = 3246
	bn = i
	bo = fD
	bp = fF
	goto o
bo:
	ry = 0
	A = l0
	B = l1
	C = b
	D = rw
	E = i
	F = ry
	G = ry
	H = rx
	goto e
R:
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[37])))
	aU = Fn6204(m, CF)
	a = m.M
	if aU != 0 {
		goto fx
	}
	x = 3259
	y = i
	z = e1
	goto d
l:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ov = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < ov {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = ov + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fc
	AV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = AV
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[38])))
	k = m.Env.PyObject_VectorcallMethod(m, AX, b+288, int32(-2147483646), int32(0))
	a = m.M
	Fn6136(m, fc)
	a = m.M
	if k != 0 {
		goto fz
	}
	d = l0
	f = l1
	e = b
	g = 3269
	goto a
eR:
	ye = m.Env.PyObject_GetAttr(m, gG, la)
	a = m.M
	am = ye
	goto eS
eT:
	ld = 0
	le = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if ld <= le {
		lf = le
		goto eU
	}
	rH = am
	rI = 3228
	rJ = ld
	goto bk
eW:
	yw = m.Env.PyObject_RichCompare(m, X, li, int32(3))
	a = m.M
	lp = Fn6740(m, yw)
	a = m.M
	if lp < 0 {
		d = l0
		f = l1
		e = b
		g = lc
		goto a
	}
	lq = lp
	goto e4
eZ:
	if gH == 0 {
		goto fA
	}
	if cJ&64 != 0 {
		goto fB
	}
	lm = 28
fC:
	ln = X + lm
fD:
	yv = *(*int32)(unsafe.Add(a, uint32(ln)))
	cK = yv
	goto P
e0:
	ys = *(*int32)(unsafe.Add(a, uint32(X)+28))
	yt = int32(*(*uint16)(unsafe.Add(a, uint32(ys))))
	cK = yt
	goto P
eY:
	if gH == 0 {
		goto fE
	}
	if cJ&64 != 0 {
		goto fF
	}
	ll = 28
fG:
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(X+ll))))
	cK = yp
	goto P
e1:
	lk = 20
	goto e2
fE:
	yq = *(*int32)(unsafe.Add(a, uint32(X)+28))
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(yq))))
	cK = yr
	goto P
fF:
	ll = 20
	goto fG
fA:
	yu = *(*int32)(unsafe.Add(a, uint32(X)+28))
	ln = yu
	goto fD
fB:
	lm = 20
	goto fC
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ls
	eN = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lt = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < lt {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = lt + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eN
	lu = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[39])))
	aq = m.Env.PyObject_VectorcallMethod(m, yA, b+288, int32(-2147483646), int32(0))
	a = m.M
	Fn6136(m, eN)
	a = m.M
	if aq == 0 {
		d = l0
		f = l1
		e = b
		g = 3230
		goto a
	}
	yB = m.G26
	if aq == yB {
		goto bp
	}
	yC = m.G14
	if aq == yC {
		goto bp
	}
	yD = m.G5
	if aq != yD {
		goto fI
	}
bp:
	yE = m.G26
	lx = base.B2i32(aq == yE)
fJ:
	ly = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ly {
		goto bq
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lz
	if lz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	yF = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	yH = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[40])))
	v = Fn6774(m, yG, yH)
	a = m.M
	if lx == 0 {
		goto fK
	}
	lA = 3231
	if v == 0 {
		d = l0
		f = l1
		e = b
		g = lA
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lB {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lB + 1
fL:
	lC = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = yI
	yJ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = v
	bP = m.Env.PyObject_VectorcallMethod(m, yJ, b+288, int32(-2147483646), int32(0))
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lD {
		goto al
	}
	gI = lD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gI
	if gI != 0 {
		lF = gI
		goto fM
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lE {
		goto al
	}
	lF = lE
fM:
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lG
	if lG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	if bP == 0 {
		d = l0
		f = l1
		e = b
		g = lA
		goto a
	}
	yK = m.G1
	lH = 0
	yL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	yM = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[40])))
	yN = m.Env.PyDict_SetItem(m, yL, yM, bP)
	a = m.M
	if lH <= yN {
		goto fN
	}
	R = bP
	S = 3231
	T = lH
	U = 0
	goto f
fI:
	lv = 0
	lw = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if lv <= lw {
		lx = lw
		goto fJ
	}
	rH = aq
	rI = 3230
	rJ = lv
	goto bk
w:
	lQ = 3235
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[22])))
	aL = Fn6204(m, yV)
	a = m.M
	if aL == 0 {
		d = l0
		f = l1
		e = b
		g = lQ
		goto a
	}
	yW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	yX = m.G32
	if yW == yX {
		goto fO
	}
	a3 = aL
	cN = 0
	eP = -2147483647
	eQ = ap
am:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cN
	yY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = yY
	lV = Fn6211(m, a3, eQ, eP, 0)
	a = m.M
	Fn6136(m, cN)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lW {
		goto br
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lX
	if lX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
br:
	if lV == 0 {
		d = l0
		f = l1
		e = b
		g = lQ
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lV
	lY = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < lY {
		goto bs
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = lZ
	if lZ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
bs:
	yZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[23])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	y0 = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(y0)+72))
	if l4 == 0 {
		goto fP
	}
	y1 = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, gM, l3)
	a = m.M
	P = y1
fQ:
	if P != 0 {
		goto fR
	}
	d = l0
	f = l1
	e = b
	g = 3236
	goto a
bt:
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
	goto w
fK:
	if v != 0 {
		goto fS
	}
	d = l0
	f = l1
	e = b
	g = 3233
	goto a
fN:
	lI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lI {
		goto w
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lJ
	if lJ == 0 {
		lP = bP
		goto bt
	}
	goto w
fS:
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[29])))
	bQ = m.Env.PyNumber_Add(m, v, yP)
	a = m.M
	if bQ == 0 {
		eO = 0
		ag = v
		ah = 3233
		ai = eO
		aj = eO
		ak = eO
		al = eO
		goto h
	}
	lK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lK {
		goto bu
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lL
	if lL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bu:
	yQ = m.G1
	lM = 0
	yR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	yS = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[40])))
	yT = m.Env.PyDict_SetItem(m, yR, yS, bQ)
	a = m.M
	if !(lM <= yT) {
		ac = bQ
		ad = 3233
		ae = 0
		af = lM
		goto g
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lN {
		goto w
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lO
	if lO != 0 {
		goto w
	}
	lP = bQ
	goto bt
fO:
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lR {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lR + 1
fT:
	lS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lS {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = lS + 1
fU:
	gJ = 2
	gK = b + 288
	lT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lT {
		a3 = cL
		cN = cM
		eP = gJ
		eQ = gK
		goto am
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lU
	if lU != 0 {
		a3 = cL
		cN = cM
		eP = gJ
		eQ = gK
		goto am
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	a3 = cL
	cN = cM
	eP = gJ
	eQ = gK
	goto am
fP:
	y2 = m.Env.PyObject_GetAttr(m, gM, l3)
	a = m.M
	P = y2
	goto fQ
fR:
	l5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y3 = m.G11
	if l5 == y3 {
		goto fV
	}
	y4 = m.G13
	if l5 != y4 {
		goto fW
	}
fV:
	l6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if l6 <= 1073741823 {
		goto fX
	}
	i = P
	eV = 0
	bR = 0
an:
	aM = eV
bv:
	if bR != 0 {
		goto fY
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y8 = m.G11
	mc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if y7 != y8 {
		goto fZ
	}
	if mc <= aM {
		goto S
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(y9+aM<<2)))
	md = *(*int32)(unsafe.Add(a, uint32(gP)))
	if md < 1073741824 {
		mf = md
		gR = gP
		goto bw
	}
	gS = gP
bx:
	mk = gS
	eW = aM + 1
f0:
	zd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = mk
	Fn6136(m, zd)
	a = m.M
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[24])))
	cO = Fn6204(m, zf)
	a = m.M
	if cO != 0 {
		goto f1
	}
	l = 3237
	n = i
	o = 0
	goto b
by:
	if 1073741823 < gO {
		i = eS
		eV = eT
		bR = eU
		goto an
	}
	mb = gO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mb
	if mb != 0 {
		i = eS
		eV = eT
		bR = eU
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	i = eS
	eV = eT
	bR = eU
	goto an
fW:
	l9 = 3236
	gN = 0
	eR = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if eR == gN {
		d4 = P
		d5 = l9
		d6 = gN
		goto s
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	ma = *(*int32)(unsafe.Add(a, uint32(y5)+112))
	if ma == 0 {
		ac = P
		ad = l9
		ae = eR
		af = gN
		goto g
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(P)))
	gO = y6
	eS = eR
	eT = -1
	eU = ma
	goto by
fX:
	l7 = l6 + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = l7
	l8 = 0
	gO = l7
	eS = P
	eT = l8
	eU = l8
	goto by
f2:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m5 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < m5 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = m5 + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e0
	m6 = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = zT
	e1 = 0
	zU = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[43])))
	cW = m.Env.PyObject_VectorcallMethod(m, zU, b+288, int32(-2147483646), e1)
	a = m.M
	Fn6136(m, e0)
	a = m.M
	if cW != 0 {
		goto f4
	}
	x = 3241
	y = i
	z = e1
	goto d
S:
	mi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mi {
		goto l
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mj
	if mj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto l
fY:
	mg = m.T0[bR].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if mg != 0 {
		mk = mg
		eW = aM
		goto f0
	}
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh == 0 {
		goto S
	}
	za = m.G15
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = Fn6268(m, mh, zb)
	a = m.M
	if zc != 0 {
		goto f5
	}
	l = 3236
	n = i
	o = 0
	goto b
bw:
	*(*int32)(unsafe.Add(a, uint32(gR))) = mf + 1
	gS = gR
	goto bx
fZ:
	if mc <= aM {
		goto S
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(i+16+aM<<2)))
	me = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < me {
		gS = gQ
		goto bx
	}
	mf = me
	gR = gQ
	goto bw
f5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
f1:
	zg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	zh = *(*int32)(unsafe.Add(a, uint32(zg)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ml {
		goto bz
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mm
	if mm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bz:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if zh != cO {
		cP = eX
		goto f6
	}
	zi = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[44])))
	zj = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(zj)+72))
	if mo == 0 {
		goto f7
	}
	zk = m.T0[mo].(func(*base.Module, int32, int32) int32)(m, eX, mn)
	a = m.M
	aA = zk
f8:
	gT = 0
	mp = 3237
	if aA == gT {
		x = mp
		y = i
		z = gT
		goto d
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mq {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = mq + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aA
	zm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = zm
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[45])))
	ar = m.Env.PyObject_VectorcallMethod(m, zo, b+288, int32(-2147483646), int32(0))
	a = m.M
	Fn6136(m, aA)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mr {
		goto bA
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ms
	if ms != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bA:
	if ar == 0 {
		x = mp
		y = i
		z = gT
		goto d
	}
	zp = m.G26
	if ar == zp {
		goto bB
	}
	zq = m.G14
	if ar == zq {
		goto bB
	}
	zr = m.G5
	if ar != zr {
		goto ga
	}
bB:
	zs = m.G26
	mv = base.B2i32(ar == zs)
gb:
	mw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mw {
		goto bC
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mx
	if mx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bC:
	if mv == 0 {
		aM = eW
		goto bv
	}
	zt = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cP = zt
f6:
	my = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < my {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = my + 1
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cP
	zu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = zu
	gU = 0
	zv = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[25])))
	q = m.Env.PyObject_VectorcallMethod(m, zw, b+288, int32(-2147483646), gU)
	a = m.M
	Fn6136(m, cP)
	a = m.M
	if q != 0 {
		goto gd
	}
	x = 3239
	y = i
	z = gU
	goto d
f7:
	zl = m.Env.PyObject_GetAttr(m, eX, mn)
	a = m.M
	aA = zl
	goto f8
ga:
	mt = 0
	mu = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if mt <= mu {
		mv = mu
		goto gb
	}
	bl = ar
	bm = 3237
	bn = i
	bo = 0
	bp = mt
	goto o
gd:
	mz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	zx = m.G13
	if mz == zx {
		goto ge
	}
	zy = m.G11
	if mz != zy {
		goto gf
	}
	mA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mA != 2 {
		cQ = mA
		goto bD
	}
	mB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < mC {
		mD = mB
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = mC + 1
	zz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	mD = zz
gg:
	gV = *(*int32)(unsafe.Add(a, uint32(mD)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(gV)))
	if mE <= 1073741823 {
		gY = gV
		mL = mE
		mM = eY
		goto bE
	}
	cR = gV
	cS = eY
bF:
	mN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mN {
		cU = cR
		cV = cS
		goto T
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mO
	if mO == 0 {
		mU = q
		mV = cR
		mW = cS
		goto bG
	}
	cU = cR
	cV = cS
T:
	zK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cV
	Fn6136(m, zK)
	a = m.M
	zL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cU
	Fn6136(m, zL)
	a = m.M
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[26])))
	aN = Fn6204(m, zN)
	a = m.M
	if aN != 0 {
		goto gh
	}
	x = 3240
	y = i
	z = gU
	goto d
bG:
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
	cU = mV
	cV = mW
	goto T
gi:
	mP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mP {
		goto bH
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mQ
	if mQ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bH:
	zH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(zH)+112))
	a4 = m.T0[gZ].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	if a4 != 0 {
		goto gj
	}
	rC = 0
	goto bl
bI:
	ac = q
	ad = 3239
	ae = i
	af = 0
	goto g
gf:
	Y = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if Y != 0 {
		goto gi
	}
	goto bI
bE:
	*(*int32)(unsafe.Add(a, uint32(gY))) = mL + 1
	cR = gY
	cS = mM
	goto bF
gk:
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mJ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < mJ {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = mJ + 1
gl:
	gX = *(*int32)(unsafe.Add(a, uint32(q)+20))
	mK = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741824 <= mK {
		cR = gX
		cS = eZ
		goto bF
	}
	gY = gX
	mL = mK
	mM = eZ
	goto bE
bD:
	if cQ < 3 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	zA = m.G1
	zB = m.G34
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = m.Env.PyErr_Format(m, zC, zA+106052, b+208)
	a = m.M
	goto bI
ge:
	mF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mF == 2 {
		goto gk
	}
	cQ = mF
	goto bD
gm:
	gW = 0
	mG = 3239
	if cQ < gW {
		ac = q
		ad = mG
		ae = i
		af = gW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cQ
	mH = m.G1
	if cQ == 1 {
		goto gn
	}
	mI = 29034
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mH + mI
	zE = m.G34
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = m.Env.PyErr_Format(m, zF, mH+55203, b+224)
	a = m.M
	ac = q
	ad = mG
	ae = i
	af = gW
	goto g
gn:
	mI = 106588
	goto gp
gj:
	cT = m.T0[gZ].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	if cT == 0 {
		rC = 1
		goto bl
	}
	mR = 0
	zI = m.T0[gZ].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	zJ = Fn6716(m, zI, 2)
	a = m.M
	if !(mR <= zJ) {
		ag = cT
		ah = 3239
		ai = i
		aj = mR
		ak = a4
		al = Y
		goto h
	}
	mS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mS {
		cU = cT
		cV = a4
		goto T
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mT
	if mT != 0 {
		cU = cT
		cV = a4
		goto T
	}
	mU = Y
	mV = cT
	mW = a4
	goto bG
gh:
	zO = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[46])))
	zP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if mY == 0 {
		goto gq
	}
	zQ = m.T0[mY].(func(*base.Module, int32, int32) int32)(m, aN, mX)
	a = m.M
	a5 = zQ
gr:
	if a5 != 0 {
		goto gs
	}
	ac = aN
	ad = 3240
	ae = i
	af = 0
	goto g
gq:
	zR = m.Env.PyObject_GetAttr(m, aN, mX)
	a = m.M
	a5 = zR
	goto gr
gs:
	mZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mZ {
		goto bJ
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = m0
	if m0 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bJ:
	m1 = 0
	zS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m2 = Fn6763(m, zS, a5)
	a = m.M
	if !(m1 <= m2) {
		R = a5
		S = 3240
		T = i
		U = m1
		goto f
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < m3 {
		goto bK
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = m4
	if m4 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bK:
	if m2 == 0 {
		aM = eW
		goto bv
	}
	goto f2
f4:
	m7 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < m7 {
		goto bL
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = m8
	if m8 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bL:
	zV = m.G5
	if cW == zV {
		goto R
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m9 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < m9 {
		na = g0
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = m9 + 1
	zW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	na = zW
gt:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = na
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[47])))
	nb = Fn6204(m, zY)
	a = m.M
	if nb == 0 {
		x = 3245
		y = i
		z = e1
		goto d
	}
	bS = nb
gu:
	zZ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	nc = m.Env.PyObject_IsInstance(m, zZ, bS)
	a = m.M
	if nc == -1 {
		nd = 0
		ag = bS
		ah = 3245
		ai = i
		aj = nd
		ak = nd
		al = 0
		goto h
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ne {
		goto bM
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nf
	if nf != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bM:
	if nc == 0 {
		goto gv
	}
	ng = 3247
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[48])))
	aO = Fn6204(m, z1)
	a = m.M
	if aO == 0 {
		dD = ng
		goto v
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	z3 = m.G32
	if z2 == z3 {
		goto gw
	}
	nl = -2147483647
	cX = aO
	g3 = 0
	nm = ap
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g3
	z4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = z4
	w = Fn6211(m, cX, nm, nl, 0)
	a = m.M
	Fn6136(m, g3)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nn {
		goto bN
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = no
	if no != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bN:
	if w == 0 {
		dD = ng
		goto v
	}
	z5 = m.G26
	if w == z5 {
		goto bO
	}
	z6 = m.G14
	if w == z6 {
		goto bO
	}
	z7 = m.G5
	if w != z7 {
		goto gy
	}
bO:
	z8 = m.G26
	nG = base.B2i32(w == z8)
gz:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if nG != 0 {
		goto gA
	}
	if 1073741823 < a7 {
		goto bP
	}
	nH = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nH
	if nH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bP:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	nI = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < nI {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = nI + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e4
	Aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Aj
	nJ = 0
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[49])))
	aP = m.Env.PyObject_VectorcallMethod(m, Al, b+288, int32(-2147483646), nJ)
	a = m.M
	Fn6136(m, e4)
	a = m.M
	if aP != 0 {
		goto gC
	}
	nK = 0
	A = l0
	B = l1
	C = b
	D = 3248
	E = i
	F = nJ
	G = nK
	H = nK
	goto e
gv:
	g4 = 0
	g5 = 3255
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[31])))
	aB = Fn6204(m, Aa)
	a = m.M
	if aB == g4 {
		rw = g5
		rx = g4
		goto bo
	}
	Ab = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Ad = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[32])))
	Ae = m.G5
	bT = Fn6708(m, Ac, Ad, Ae)
	a = m.M
	if bT != 0 {
		goto gD
	}
	A = l0
	B = l1
	C = b
	D = 3257
	E = i
	F = 0
	G = aB
	H = g4
	goto e
gw:
	g1 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	nh = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < nh {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = nh + 1
gE:
	ni = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < ni {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = ni + 1
gF:
	nj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nj {
		goto bQ
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nk
	if nk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	nl = 2
	cX = g1
	g3 = g2
	nm = b + 288
	goto gx
gy:
	np = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= np {
		nG = np
		goto gz
	}
	nq = 0
	bl = w
	bm = 3247
	bn = i
	bo = nq
	bp = nq
	goto o
gD:
	Af = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	Ag = m.G32
	if Af == Ag {
		goto gG
	}
	bU = aB
	e2 = 0
	nv = ap
	nw = -2147483648
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bT
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Ah
	Ai = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[50])))
	if a6 != 0 {
		goto gI
	}
	A = l0
	B = l1
	C = b
	D = g5
	E = i
	F = e2
	G = bU
	H = bT
	goto e
gG:
	g6 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < nr {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = nr + 1
gJ:
	ns = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < ns {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = ns + 1
gK:
	nt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nt {
		goto bR
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nu
	if nu != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bR:
	bU = g6
	e2 = g7
	nv = b + 288
	nw = 1
	goto gH
gI:
	nx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nx {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = nx + 1
gL:
	e3 = m.Env.PyObject_Vectorcall(m, bU, nv, nw, a6)
	a = m.M
	Fn6136(m, e2)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ny {
		goto bS
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nz
	if nz != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bS:
	nA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nA {
		goto bT
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nB
	if nB != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bT:
	nC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nC {
		goto bU
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nD
	if nD != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bU:
	if e3 == 0 {
		g8 = 0
		A = l0
		B = l1
		C = b
		D = g5
		E = i
		F = g8
		G = g8
		H = g8
		goto e
	}
	nE = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < nE {
		goto R
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = nF
	if nF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	goto R
m:
	nL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Am = m.G13
	if nL == Am {
		goto gM
	}
	An = m.G11
	if nL != An {
		goto gN
	}
	nM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if nM != 4 {
		cZ = nM
		goto bV
	}
	nN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < nO {
		ha = nN
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = nO + 1
	Ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ha = Ao
gO:
	e6 = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < nP {
		hb = ha
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = nP + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hb = Ap
gP:
	e7 = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < nQ {
		nR = hb
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = nQ + 1
	Aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	nR = Aq
gQ:
	hc = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(hc)))
	if nS <= 1073741823 {
		n1 = nS
		hf = hc
		n2 = e5
		n3 = e6
		n4 = e7
		goto bW
	}
	c0 = hc
	c1 = e5
	c2 = e6
	c3 = e7
bX:
	n5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < n5 {
		c6 = c0
		c7 = c1
		c8 = c2
		c9 = c3
		goto U
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = n6
	if n6 == 0 {
		od = j
		oe = c0
		of = c1
		og = c2
		oh = c3
		goto bY
	}
	c6 = c0
	c7 = c1
	c8 = c2
	c9 = c3
U:
	AF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c7
	Fn6136(m, AF)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c8
	oi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < oi {
		goto bZ
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = oj
	if oj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bZ:
	AG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c9
	Fn6136(m, AG)
	a = m.M
	AH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c6
	Fn6136(m, AH)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	AI = m.G5
	if fb == AI {
		goto gR
	}
	AJ = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[51])))
	AK = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(AK)+72))
	if ol == 0 {
		goto gS
	}
	AL = m.T0[ol].(func(*base.Module, int32, int32) int32)(m, fb, ok)
	a = m.M
	r = AL
gT:
	om = 3251
	if r == 0 {
		dD = om
		goto v
	}
	AN = m.G26
	if r == AN {
		goto b0
	}
	AO = m.G14
	if r == AO {
		goto b0
	}
	AP = m.G5
	if r != AP {
		goto gU
	}
b0:
	AQ = m.G26
	op = base.B2i32(r == AQ)
gV:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if op != 0 {
		goto gW
	}
	if 1073741823 < a9 {
		goto b1
	}
	oq = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oq
	if oq != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
b1:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	or = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < or {
		aQ = hj
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = or + 1
	AS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = AS
n:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aQ
	os = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < os {
		goto b2
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = ot
	if ot != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
b2:
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[47])))
	ou = Fn6204(m, AU)
	a = m.M
	if ou != 0 {
		bS = ou
		goto gu
	}
	dD = 3245
	goto v
b3:
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
	j = g9
	goto m
gC:
	cY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cY {
		j = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cY + 1
	if cY == 1073741823 {
		j = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cY
	if cY != 0 {
		j = aP
		goto m
	}
	g9 = aP
	goto b3
gA:
	if 1073741823 < a7 {
		j = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a7 + 1
	if a7 == 1073741823 {
		j = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 == 0 {
		g9 = w
		goto b3
	}
	j = w
	goto m
bY:
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
	c6 = oe
	c7 = of
	c8 = og
	c9 = oh
	goto U
gX:
	n7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < n7 {
		goto b4
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = n8
	if n8 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b4:
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(Az)+112))
	bV = m.T0[c4].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bV != 0 {
		goto gY
	}
	hg = 0
	fC = Ay + 29034
	fD = hg
	fE = hg
	fF = hg
	goto Q
b5:
	hR = 3246
	hS = 0
	goto ak
gN:
	J = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if J != 0 {
		goto gX
	}
	goto b5
bW:
	*(*int32)(unsafe.Add(a, uint32(hf))) = n1 + 1
	c0 = hf
	c1 = n2
	c2 = n3
	c3 = n4
	goto bX
gZ:
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < nX {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = nX + 1
g0:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	nY = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < nY {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = nY + 1
g1:
	fa = *(*int32)(unsafe.Add(a, uint32(j)+24))
	nZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < nZ {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = nZ + 1
g2:
	he = *(*int32)(unsafe.Add(a, uint32(j)+28))
	n0 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741824 <= n0 {
		c0 = he
		c1 = e8
		c2 = e9
		c3 = fa
		goto bX
	}
	n1 = n0
	hf = he
	n2 = e8
	n3 = e9
	n4 = fa
	goto bW
bV:
	if cZ < 5 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 4
	Ar = m.G1
	As = m.G34
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	Au = m.Env.PyErr_Format(m, At, Ar+106052, b+160)
	a = m.M
	goto b5
gM:
	nT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if nT == 4 {
		goto gZ
	}
	cZ = nT
	goto bV
g3:
	hd = 0
	nU = 3246
	if cZ < hd {
		hR = nU
		hS = hd
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cZ
	nV = m.G1
	if cZ == 1 {
		goto g4
	}
	nW = 29034
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nV + nW
	Av = m.G34
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = m.Env.PyErr_Format(m, Aw, nV+55203, b+176)
	a = m.M
	hR = nU
	hS = hd
	goto ak
g4:
	nW = 106588
	goto g5
gY:
	AA = m.G1
	n9 = 0
	a8 = m.T0[c4].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if a8 == 0 {
		fC = AA + 106588
		fD = n9
		fE = 1
		fF = 0
		goto Q
	}
	AB = m.G1
	bW = m.T0[c4].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bW == 0 {
		fC = AB + 29034
		fD = n9
		fE = 2
		fF = a8
		goto Q
	}
	AC = m.G1
	c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if c5 == 0 {
		fC = AC + 29034
		fD = bW
		fE = 3
		fF = a8
		goto Q
	}
	oa = 0
	AD = m.T0[c4].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	AE = Fn6716(m, AD, 4)
	a = m.M
	if !(oa <= AE) {
		ce = bV
		cf = oa
		cg = 3246
		ch = i
		ci = J
		cj = bW
		ck = c5
		cl = a8
		goto C
	}
	ob = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ob {
		c6 = c5
		c7 = bV
		c8 = a8
		c9 = bW
		goto U
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oc
	if oc != 0 {
		c6 = c5
		c7 = bV
		c8 = a8
		c9 = bW
		goto U
	}
	od = J
	oe = c5
	of = bV
	og = a8
	oh = bW
	goto bY
gR:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oo = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < oo {
		aQ = hi
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = oo + 1
	AR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = AR
	goto n
gS:
	AM = m.Env.PyObject_GetAttr(m, fb, ok)
	a = m.M
	r = AM
	goto gT
gU:
	on = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= on {
		op = on
		goto gV
	}
	x = om
	y = i
	z = r
	goto d
gW:
	if 1073741823 < a9 {
		aQ = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a9 + 1
	if a9 == 1073741823 {
		aQ = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		aQ = r
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aQ = r
	goto n
fz:
	ow = *(*int32)(unsafe.Add(a, uint32(k)+4))
	AY = m.G13
	if ow == AY {
		goto g6
	}
	AZ = m.G11
	if ow != AZ {
		goto g7
	}
	ox = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ox != 4 {
		da = ox
		goto b6
	}
	oy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < oz {
		hl = oy
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = oz + 1
	A0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hl = A0
g8:
	fe = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oA {
		hm = hl
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = oA + 1
	A1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hm = A1
g9:
	ff = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < oB {
		oC = hm
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = oB + 1
	A2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	oC = A2
ha:
	hn = *(*int32)(unsafe.Add(a, uint32(oC)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(hn)))
	if oD <= 1073741823 {
		oM = oD
		oN = fd
		hq = hn
		oO = fe
		oP = ff
		goto b7
	}
	db = fd
	dc = hn
	dd = fe
	de = ff
b8:
	oQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oQ {
		dh = db
		di = dc
		dj = dd
		dk = de
		goto V
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oR
	if oR == 0 {
		oY = db
		oZ = k
		o0 = dc
		o1 = dd
		o2 = de
		goto b9
	}
	dh = db
	di = dc
	dj = dd
	dk = de
V:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = di
	Bh = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[26])))
	aR = Fn6204(m, Bi)
	a = m.M
	if aR != 0 {
		goto hb
	}
	d = l0
	f = l1
	e = b
	g = 3270
	goto a
W:
	qJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qJ {
		goto ca
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qK
	if qK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ca:
	Cz = Fn6713(m)
	a = m.M
	if Cz != 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fu
	CA = m.G1
	CB = m.G34
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	CD = m.Env.PyErr_Format(m, CC, CA+55203, b+144)
	a = m.M
hc:
	ed = bX
	ee = 3265
	ef = 0
	eg = fw
	eh = 0
	ei = fx
	goto B
b9:
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
	dh = oY
	di = o0
	dj = o1
	dk = o2
	goto V
hd:
	oS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oS {
		goto cb
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oT
	if oT != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cb:
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	df = *(*int32)(unsafe.Add(a, uint32(Bb)+112))
	bX = m.T0[df].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if bX != 0 {
		goto he
	}
	hr = 0
	fu = Ba + 29034
	fv = hr
	fw = hr
	fx = hr
	goto W
cc:
	l = 3265
	n = k
	o = 0
	goto b
g7:
	K = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if K != 0 {
		goto hd
	}
	goto cc
b7:
	*(*int32)(unsafe.Add(a, uint32(hq))) = oM + 1
	db = oN
	dc = hq
	dd = oO
	de = oP
	goto b8
hf:
	fg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	oI = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < oI {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = oI + 1
hg:
	fh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	oJ = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < oJ {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = oJ + 1
hh:
	fi = *(*int32)(unsafe.Add(a, uint32(k)+24))
	oK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < oK {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = oK + 1
hi:
	hp = *(*int32)(unsafe.Add(a, uint32(k)+28))
	oL = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741824 <= oL {
		db = fg
		dc = hp
		dd = fh
		de = fi
		goto b8
	}
	oM = oL
	oN = fg
	hq = hp
	oO = fh
	oP = fi
	goto b7
b6:
	if da < 5 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 4
	A3 = m.G1
	A4 = m.G34
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = m.Env.PyErr_Format(m, A5, A3+106052, b+112)
	a = m.M
	goto cc
g6:
	oE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oE == 4 {
		goto hf
	}
	da = oE
	goto b6
hj:
	ho = 0
	oF = 3265
	if da < ho {
		l = oF
		n = k
		o = ho
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	oG = m.G1
	if da == 1 {
		goto hk
	}
	oH = 29034
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oG + oH
	A7 = m.G34
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_Format(m, A8, oG+55203, b+128)
	a = m.M
	l = oF
	n = k
	o = ho
	goto b
hk:
	oH = 106588
	goto hl
he:
	Bc = m.G1
	oU = 0
	ba = m.T0[df].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if ba == 0 {
		fu = Bc + 106588
		fv = 1
		fw = 0
		fx = oU
		goto W
	}
	Bd = m.G1
	bY = m.T0[df].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if bY == 0 {
		fu = Bd + 29034
		fv = 2
		fw = ba
		fx = oU
		goto W
	}
	Be = m.G1
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if dg == 0 {
		fu = Be + 29034
		fv = 3
		fw = ba
		fx = bY
		goto W
	}
	oV = 0
	Bf = m.T0[df].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	Bg = Fn6716(m, Bf, 4)
	a = m.M
	if !(oV <= Bg) {
		ce = K
		cf = bX
		cg = 3265
		ch = 0
		ci = oV
		cj = dg
		ck = ba
		cl = bY
		goto C
	}
	oW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < oW {
		dh = bX
		di = dg
		dj = ba
		dk = bY
		goto V
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = oX
	if oX != 0 {
		dh = bX
		di = dg
		dj = ba
		dk = bY
		goto V
	}
	oY = bX
	oZ = K
	o0 = dg
	o1 = ba
	o2 = bY
	goto b9
hb:
	Bj = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[46])))
	Bk = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(Bk)+72))
	if o4 == 0 {
		goto hm
	}
	Bl = m.T0[o4].(func(*base.Module, int32, int32) int32)(m, aR, o3)
	a = m.M
	bb = Bl
hn:
	if bb != 0 {
		goto ho
	}
	l = 3270
	n = aR
	o = 0
	goto b
hm:
	Bm = m.Env.PyObject_GetAttr(m, aR, o3)
	a = m.M
	bb = Bm
	goto hn
ho:
	o5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < o5 {
		goto cd
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = o6
	if o6 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cd:
	o7 = 0
	Bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o8 = Fn6763(m, Bn, bb)
	a = m.M
	if !(o7 <= o8) {
		cm = l0
		cn = l1
		co = b
		cp = 3270
		cq = 0
		cr = bb
		cs = o7
		goto z
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < o9 {
		goto ce
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pa
	if pa != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ce:
	if o8 == 0 {
		goto cf
	}
	dl = c + 28
	Bo = *(*int32)(unsafe.Add(a, uint32(dl)))
	Bp = m.G5
	if Bo == Bp {
		goto cf
	}
	pb = 3271
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[30])))
	aS = Fn6204(m, Br)
	a = m.M
	if aS == 0 {
		d = l0
		f = l1
		e = b
		g = pb
		goto a
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Bt = m.G32
	if Bs == Bt {
		goto hp
	}
	bc = aS
	do = 0
	fj = -2147483646
	fk = ap
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = do
	Bu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Bu
	Bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Bv
	fl = Fn6211(m, bc, fk, fj, 0)
	a = m.M
	Fn6136(m, do)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pg {
		goto cg
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ph
	if ph != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cg:
	if fl == 0 {
		d = l0
		f = l1
		e = b
		g = pb
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pi {
		goto ch
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pj
	if pj != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ch:
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[31])))
	as = Fn6204(m, Bx)
	a = m.M
	if as != 0 {
		goto hq
	}
	d = l0
	f = l1
	e = b
	g = 3272
	goto a
ci:
	if pu == 0 {
		goto hr
	}
	pv = *(*int32)(unsafe.Add(a, uint32(aC)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	if pw < 1073741824 {
		pz = pv
		pA = aC
		pB = pw
		goto cj
	}
	hv = aC
ck:
	BH = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hv)))
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[32])))
	BJ = m.G5
	bZ = Fn6708(m, dr, BI, BJ)
	a = m.M
	if bZ != 0 {
		goto hs
	}
	l = 3274
	n = as
	o = dr
	goto b
cf:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+88))
	pm = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pm {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = pm + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fm
	BC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = BC
	BD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = BD
	BE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = BE
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[52])))
	pn = 0
	dq = m.Env.PyObject_VectorcallMethod(m, BG, b+288, int32(-2147483644), pn)
	a = m.M
	Fn6136(m, fm)
	a = m.M
	po = 3293
	if dq == pn {
		d = l0
		f = l1
		e = b
		g = po
		goto a
	}
	pp = Fn6676(m, l0, dq, b+316)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < pq {
		goto cl
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = pr
	if pr != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cl:
	if pp == 1 {
		goto hu
	}
	if pp != 0 {
		d = l0
		f = l1
		e = b
		g = po
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ps = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ps {
		goto I
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = pt
	if pt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
	goto I
hp:
	dm = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < pc {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = pc + 1
hv:
	pd = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < pd {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = pd + 1
hw:
	hs = 3
	ht = b + 288
	pe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pe {
		bc = dm
		do = dn
		fj = hs
		fk = ht
		goto ao
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pf
	if pf != 0 {
		bc = dm
		do = dn
		fj = hs
		fk = ht
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	bc = dm
	do = dn
	fj = hs
	fk = ht
	goto ao
hq:
	aC = c + 20
	dp = *(*int32)(unsafe.Add(a, uint32(aC)))
	By = m.G26
	if dp == By {
		goto cm
	}
	Bz = m.G14
	if dp == Bz {
		goto cm
	}
	BA = m.G5
	if dp != BA {
		goto hx
	}
cm:
	BB = m.G26
	pu = base.B2i32(dp == BB)
	goto ci
hx:
	pk = 0
	pl = m.Env.PyObject_IsTrue(m, dp)
	a = m.M
	if pk <= pl {
		pu = pl
		goto ci
	}
	l = 3275
	n = as
	o = pk
	goto b
hu:
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	aw = b
	goto i
cj:
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 1
	hv = pA
	goto ck
hr:
	px = *(*int32)(unsafe.Add(a, uint32(dl)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < py {
		hv = dl
		goto ck
	}
	pz = px
	pA = dl
	pB = py
	goto cj
hs:
	pC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < pC {
		goto cn
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = pD
	if pD != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cn:
	BK = *(*int32)(unsafe.Add(a, uint32(as)+4))
	BL = m.G32
	if BK == BL {
		goto hy
	}
	b0 = as
	pI = -2147483648
	pJ = ap
	fn = 0
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bZ
	BM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = BM
	BN = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[50])))
	if bd == 0 {
		pR = bZ
		pS = b0
		pT = fn
		goto hA
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pK {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = pK + 1
hB:
	fo = m.Env.PyObject_Vectorcall(m, b0, pJ, pI, bd)
	a = m.M
	Fn6136(m, fn)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pL {
		goto co
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pM
	if pM != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
co:
	pN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pN {
		goto cp
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pO
	if pO != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cp:
	pP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pP {
		goto cq
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = pQ
	if pQ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cq:
	if fo != 0 {
		goto hC
	}
	hy = 0
	pR = hy
	pS = hy
	pT = hy
hA:
	ir = pR
	is = 3272
	it = pS
	iu = 0
	iv = pT
	goto ai
hy:
	hw = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(as)+12))
	pE = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < pE {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = pE + 1
hD:
	pF = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < pF {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = pF + 1
hE:
	pG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < pG {
		goto cr
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = pH
	if pH != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cr:
	b0 = hw
	pI = 1
	pJ = b + 288
	fn = hx
	goto hz
hC:
	pU = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < pU {
		goto cs
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = pV
	if pV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cs:
	BO = *(*int32)(unsafe.Add(a, uint32(aC)))
	BP = m.G5
	if BO == BP {
		goto hF
	}
	pW = 3279
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[53])))
	aT = Fn6204(m, BR)
	a = m.M
	if aT == 0 {
		d = l0
		f = l1
		e = b
		g = pW
		goto a
	}
	BS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	BT = m.G32
	if BS == BT {
		goto hG
	}
	be = aT
	du = 0
	fp = -2147483647
	fq = ap
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = du
	BU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = BU
	bf = Fn6211(m, be, fq, fp, 0)
	a = m.M
	Fn6136(m, du)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < p1 {
		goto ct
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = p2
	if p2 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ct:
	if bf == 0 {
		d = l0
		f = l1
		e = b
		g = pW
		goto a
	}
	p3 = 3279
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[54])))
	b1 = Fn6204(m, BW)
	a = m.M
	if b1 != 0 {
		goto hH
	}
	p4 = 0
	cm = l0
	cn = l1
	co = b
	cp = p3
	cq = p4
	cr = bf
	cs = p4
	goto z
cu:
	m.Env.X_Py_Dealloc(m, qI)
	a = m.M
	goto j
hF:
	ft = *(*int32)(unsafe.Add(a, uint32(dl)))
	qA = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < qA {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = qA + 1
hI:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ft
	Cu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Cu
	Cv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Cv
	Cw = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Cw
	Cx = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[36])))
	qB = 0
	dx = m.Env.PyObject_VectorcallMethod(m, Cy, b+288, int32(-2147483644), qB)
	a = m.M
	Fn6136(m, ft)
	a = m.M
	qC = 3290
	if dx == qB {
		d = l0
		f = l1
		e = b
		g = qC
		goto a
	}
	qD = Fn6676(m, l0, dx, b+316)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < qE {
		goto cv
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = qF
	if qF != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cv:
	if qD == 1 {
		goto hJ
	}
	if qD != 0 {
		d = l0
		f = l1
		e = b
		g = qC
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+316))
	qG = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < qG {
		goto j
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = qH
	if qH == 0 {
		qI = hH
		goto cu
	}
	goto j
hG:
	ds = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	pX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < pX {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = pX + 1
hK:
	pY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < pY {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = pY + 1
hL:
	hz = 2
	hA = b + 288
	pZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pZ {
		be = ds
		du = dt
		fp = hz
		fq = hA
		goto ap
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = p0
	if p0 != 0 {
		be = ds
		du = dt
		fp = hz
		fq = hA
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	be = ds
	du = dt
	fp = hz
	fq = hA
	goto ap
hH:
	p5 = 0
	BX = *(*int32)(unsafe.Add(a, uint32(aC)))
	BY = m.Env.PyObject_SetItem(m, bf, b1, BX)
	a = m.M
	if !(p5 <= BY) {
		cm = l0
		cn = l1
		co = b
		cp = p3
		cq = b1
		cr = bf
		cs = p5
		goto z
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < p6 {
		goto cw
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = p7
	if p7 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cw:
	p8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < p8 {
		goto cx
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = p9
	if p9 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cx:
	BZ = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[55])))
	hB = *(*int32)(unsafe.Add(a, uint32(aC)))
	B0 = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(B0)+72))
	if qb == 0 {
		goto hM
	}
	B1 = m.T0[qb].(func(*base.Module, int32, int32) int32)(m, hB, qa)
	a = m.M
	hC = B1
hN:
	if hC != 0 {
		goto hO
	}
	d = l0
	f = l1
	e = b
	g = 3282
	goto a
hM:
	B2 = m.Env.PyObject_GetAttr(m, hB, qa)
	a = m.M
	hC = B2
	goto hN
hO:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hC
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[24])))
	b2 = Fn6204(m, B4)
	a = m.M
	if b2 == 0 {
		d = l0
		f = l1
		e = b
		g = 3283
		goto a
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qc = m.Env.PyObject_IsInstance(m, B5, b2)
	a = m.M
	if qc == -1 {
		f6 = l0
		f7 = l1
		f8 = b
		f9 = 3283
		ga = b2
		gb = 0
		goto ay
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qd {
		goto cy
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qe
	if qe != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cy:
	if qc == 0 {
		goto hP
	}
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B8 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[56])))
	B9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Ca = m.Env.PyObject_SetItem(m, B7, B8, B9)
	a = m.M
	if 0 <= Ca {
		goto hQ
	}
	d = l0
	f = l1
	e = b
	g = 3284
	goto a
hP:
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[16])))
	if Ch == 0 {
		goto cz
	}
	Ci = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[57])))
	hE = *(*int32)(unsafe.Add(a, uint32(aC)))
	Cj = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(Cj)+72))
	if qo == 0 {
		goto hR
	}
	Ck = m.T0[qo].(func(*base.Module, int32, int32) int32)(m, hE, qn)
	a = m.M
	b3 = Ck
hS:
	qp = 3287
	if b3 == 0 {
		d = l0
		f = l1
		e = b
		g = qp
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < qq {
		goto cA
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qr
	if qr != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cA:
	Cm = m.G5
	if b3 != Cm {
		goto cz
	}
	Cn = m.G12
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	hF = 0
	Fn6267(m, Co, hF, hF, hF)
	a = m.M
	d = l0
	f = l1
	e = b
	g = qp
	goto a
hQ:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qf = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < qf {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = qf + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fr
	Cb = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Cb
	Cc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Cc
	Cd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Cd
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[36])))
	qg = 0
	dv = m.Env.PyObject_VectorcallMethod(m, Cf, b+288, int32(-2147483644), qg)
	a = m.M
	Fn6136(m, fr)
	a = m.M
	qh = 3285
	if dv == qg {
		d = l0
		f = l1
		e = b
		g = qh
		goto a
	}
	qi = Fn6676(m, l0, dv, b+316)
	a = m.M
	qj = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < qj {
		goto cB
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = qk
	if qk != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cB:
	if qi == 1 {
		goto hU
	}
	if qi != 0 {
		d = l0
		f = l1
		e = b
		g = qh
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ql = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ql {
		goto H
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qm
	if qm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
	goto H
hU:
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aw = b
	goto i
cz:
	fs = *(*int32)(unsafe.Add(a, uint32(aC)))
	qs = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < qs {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = qs + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fs
	Cp = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Cp
	Cq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Cq
	Cr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Cr
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[57])))
	qt = 0
	dw = m.Env.PyObject_VectorcallMethod(m, Ct, b+288, int32(-2147483644), qt)
	a = m.M
	Fn6136(m, fs)
	a = m.M
	qu = 3288
	if dw == qt {
		d = l0
		f = l1
		e = b
		g = qu
		goto a
	}
	qv = Fn6676(m, l0, dw, b+316)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < qw {
		goto cC
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = qx
	if qx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cC:
	if qv == 1 {
		goto hW
	}
	if qv != 0 {
		d = l0
		f = l1
		e = b
		g = qu
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+316))
	qy = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < qy {
		goto j
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = qz
	if qz != 0 {
		goto j
	}
	qI = hG
	goto cu
hR:
	Cl = m.Env.PyObject_GetAttr(m, hE, qn)
	a = m.M
	b3 = Cl
	goto hS
hW:
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	aw = b
	goto i
hJ:
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	aw = b
	goto i
fx:
	CG = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	CH = m.G32
	if CG == CH {
		goto hX
	}
	b4 = aU
	qP = -2147483648
	fy = 0
	qQ = ap
hY:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fy
	CI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = CI
	CJ = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[58])))
	if bg == 0 {
		qY = b4
		qZ = fy
		goto hZ
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < qR {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = qR + 1
h0:
	qS = m.Env.PyObject_Vectorcall(m, b4, qQ, qP, bg)
	a = m.M
	Fn6136(m, fy)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < qT {
		goto cD
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = qU
	if qU != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cD:
	qV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < qV {
		goto cE
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = qW
	if qW != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cE:
	if qS != 0 {
		goto h1
	}
	qX = 0
	qY = qX
	qZ = qX
hZ:
	bl = qY
	bm = 3259
	bn = i
	bo = qZ
	bp = 0
	goto o
hX:
	hI = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	qL = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < qL {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = qL + 1
h2:
	qM = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < qM {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = qM + 1
h3:
	qN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qN {
		goto cF
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qO
	if qO != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cF:
	b4 = hI
	qP = 1
	fy = hJ
	qQ = b + 288
	goto hY
h1:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = qS
	q0 = 3260
	CK = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[59])))
	aD = Fn6204(m, CL)
	a = m.M
	if aD == 0 {
		dD = q0
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	CM = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	CN = m.G33
	if CM != CN {
		goto h4
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < q1 {
		bh = b5
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = q1 + 1
	bh = b5
cG:
	CO = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	CP = m.G32
	if CO == CP {
		goto h5
	}
	fz = 0
	q7 = -2147483648
	q8 = ap
	b6 = aD
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fz
	CQ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[60])))
	if bi == 0 {
		rg = fz
		rh = bh
		ri = b6
		goto h7
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < q9 {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = q9 + 1
h8:
	dy = m.Env.PyObject_Vectorcall(m, b6, q8, q7, bi)
	a = m.M
	Fn6136(m, fz)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ra {
		goto cH
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = rb
	if rb != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cH:
	rc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rc {
		goto cI
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rd
	if rd != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cI:
	re = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < re {
		goto cJ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rf
	if rf != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cJ:
	if dy != 0 {
		goto h9
	}
	hM = 0
	rg = hM
	rh = hM
	ri = hM
h7:
	bl = rg
	bm = 3260
	bn = i
	bo = rh
	bp = ri
	goto o
h4:
	q2 = m.Env.PyObject_Str(m, b5)
	a = m.M
	if q2 == 0 {
		rw = q0
		rx = aD
		goto bo
	}
	bh = q2
	goto cG
h5:
	hK = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	q3 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < q3 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = q3 + 1
ia:
	q4 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < q4 {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = q4 + 1
ib:
	q5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < q5 {
		goto cK
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = q6
	if q6 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cK:
	fz = hL
	q7 = 1
	q8 = b + 288
	b6 = hK
	goto h6
h9:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dy
	rj = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < rj {
		aV = dy
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = rj + 1
	CR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = CR
ic:
	CS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	CT = m.G32
	if CS == CT {
		goto id
	}
	bj = aV
	dB = 0
	fA = -2147483645
	fB = cC
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dB
	CU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = CU
	CV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = CV
	CW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = CW
	dC = Fn6211(m, bj, fB, fA, 0)
	a = m.M
	Fn6136(m, dB)
	a = m.M
	ro = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ro {
		goto cL
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rp
	if rp != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cL:
	hP = 0
	rq = 3261
	if dC == hP {
		x = rq
		y = i
		z = hP
		goto d
	}
	rr = Fn6676(m, l0, dC, b+316)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < rs {
		goto cM
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = rt
	if rt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cM:
	if rr == 1 {
		goto ie
	}
	if rr != 0 {
		x = rq
		y = i
		z = hP
		goto d
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ru = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ru {
		cc = i
		goto G
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = rv
	if rv != 0 {
		cc = i
		goto G
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	cc = i
	goto G
id:
	dz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	rk = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < rk {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = rk + 1
ig:
	rl = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < rl {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = rl + 1
ih:
	hN = 4
	hO = b + 288
	rm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < rm {
		bj = dz
		dB = dA
		fA = hN
		fB = hO
		goto aq
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rn
	if rn != 0 {
		bj = dz
		dB = dA
		fA = hN
		fB = hO
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bj = dz
	dB = dA
	fA = hN
	fB = hO
	goto aq
ie:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = i
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aw = b
	goto i
fu:
	rG = 106588
	goto fv
ah:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Df = m.G26
	if dG == Df {
		goto cN
	}
	Dg = m.G14
	if dG == Dg {
		goto cN
	}
	Dh = m.G5
	if dG != Dh {
		goto ii
	}
cN:
	Di = m.G26
	rV = base.B2i32(dG == Di)
ij:
	if rV == 0 {
		O = aE
		goto k
	}
	Dj = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[44])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Dk = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(Dk)+72))
	if rX == 0 {
		goto ik
	}
	Dl = m.T0[rX].(func(*base.Module, int32, int32) int32)(m, hX, rW)
	a = m.M
	an = Dl
il:
	rY = 3196
	fH = 0
	if an == fH {
		ej = rY
		ek = fH
		goto q
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rZ {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = rZ + 1
im:
	Dn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Dn
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = an
	Q = m.Env.PyObject_VectorcallMethod(m, Dp, b+288, int32(-2147483646), int32(0))
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < r0 {
		goto ar
	}
	hY = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hY
	if hY != 0 {
		r2 = hY
		goto in
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	r1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < r1 {
		goto ar
	}
	r2 = r1
in:
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = r3
	if r3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	if Q == 0 {
		ej = rY
		ek = fH
		goto q
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < r4 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = r4 + 1
io:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Q
	if fI == 0 {
		goto as
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < r5 {
		goto as
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = r6
	if r6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
as:
	Dq = m.G26
	if Q == Dq {
		goto cO
	}
	Dr = m.G14
	if Q == Dr {
		goto cO
	}
	Ds = m.G5
	if Q != Ds {
		goto ip
	}
cO:
	Dt = m.G26
	r9 = base.B2i32(Q == Dt)
iq:
	sa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < sa {
		goto cP
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sb
	if sb != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cP:
	if r9 == 0 {
		O = aE
		goto k
	}
	sc = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[7])))
	hZ = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[61])))
	Dv = *(*int32)(unsafe.Add(a, uint32(hZ)+12))
	dH = m.Env.X_PyDict_GetItem_KnownHash(m, Du, hZ, Dv)
	a = m.M
	if dH == 0 {
		goto ir
	}
	sd = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < sd {
		at = dH
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = sd + 1
	at = dH
cQ:
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Dz != 0 {
		goto is
	}
	sg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = sg + 57280
	DA = m.G43
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	DC = m.Env.PyErr_Format(m, DB, sg+10539, b)
	a = m.M
	ac = at
	ad = 3199
	ae = h
	af = 0
	goto g
cR:
	De = *(*int32)(unsafe.Add(a, uint32(c)+76))
	rR = *(*int32)(unsafe.Add(a, uint32(De)+4))
	if 1073741823 < hW {
		goto cS
	}
	rS = hW + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = rS
	if rS != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	if rR != dF {
		goto aW
	}
	goto ah
eB:
	rQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if rQ == 0 {
		goto it
	}
	Da = m.G20
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	Dc = m.Env.PyErr_GivenExceptionMatches(m, rQ, Db)
	a = m.M
	if Dc == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
it:
	hV = Fn6234(m, hU)
	a = m.M
	if hV == 0 {
		goto a3
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = Dd
	dF = hV
	goto cR
eC:
	rP = rO + 1
	*(*int32)(unsafe.Add(a, uint32(dE))) = rP
	hW = rP
	dF = dE
	goto cR
cS:
	if rR != dF {
		goto aW
	}
	goto ah
ii:
	rT = 0
	rU = m.Env.PyObject_IsTrue(m, dG)
	a = m.M
	if rT <= rU {
		rV = rU
		goto ij
	}
	l = 3195
	n = h
	o = rT
	goto b
ik:
	Dm = m.Env.PyObject_GetAttr(m, hX, rW)
	a = m.M
	an = Dm
	goto il
ip:
	r7 = 0
	r8 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if r7 <= r8 {
		r9 = r8
		goto iq
	}
	ir = Q
	is = 3196
	it = h
	iu = r7
	iv = 0
	goto ai
ir:
	se = m.Env.PyErr_Occurred(m)
	a = m.M
	if se == 0 {
		goto iu
	}
	Dw = m.G20
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)))
	Dy = m.Env.PyErr_GivenExceptionMatches(m, se, Dx)
	a = m.M
	if Dy == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iu:
	sf = Fn6234(m, hZ)
	a = m.M
	if sf == 0 {
		goto a4
	}
	at = sf
	goto cQ
is:
	DD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	DE = m.G32
	if DD == DE {
		goto iv
	}
	dI = at
	sl = -2147483645
	b7 = 0
	sm = cC
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b7
	DF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = DF
	DG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = DG
	DH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = DH
	sn = 0
	s = Fn6211(m, dI, sm, sl, sn)
	a = m.M
	if b7 == sn {
		goto at
	}
	so = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < so {
		goto at
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = sp
	if sp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
at:
	sq = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sq {
		goto cT
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sr
	if sr != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cT:
	if s != 0 {
		goto ix
	}
	l = 3199
	n = h
	o = 0
	goto b
iv:
	h0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	sh = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < sh {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = sh + 1
iy:
	si = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < si {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = si + 1
iz:
	sj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < sj {
		goto cU
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = sk
	if sk != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cU:
	dI = h0
	sl = 4
	b7 = h1
	sm = b + 288
	goto iw
ix:
	ss = *(*int32)(unsafe.Add(a, uint32(s)+4))
	DI = m.G13
	if ss == DI {
		goto iA
	}
	DJ = m.G11
	if ss != DJ {
		goto iB
	}
	st = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if st != 2 {
		dJ = st
		goto cV
	}
	su = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(su)))
	sv = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < sv {
		sw = su
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = sv + 1
	DK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	sw = DK
iC:
	h2 = *(*int32)(unsafe.Add(a, uint32(sw)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(h2)))
	if sx <= 1073741823 {
		sE = fJ
		h5 = h2
		sF = sx
		goto cW
	}
	dK = fJ
	dL = h2
cX:
	sG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < sG {
		dN = dK
		dO = dL
		goto X
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = sH
	if sH == 0 {
		sN = dK
		sO = s
		sP = dL
		goto cY
	}
	dN = dK
	dO = dL
X:
	DV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dN
	Fn6136(m, DV)
	a = m.M
	DW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dO
	Fn6136(m, DW)
	a = m.M
	DX = m.G1
	sQ = 0
	DY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	DZ = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[56])))
	D0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	D1 = m.Env.PyObject_SetItem(m, DY, DZ, D0)
	a = m.M
	if sQ <= D1 {
		goto u
	}
	l = 3200
	n = h
	o = sQ
	goto b
cZ:
	sS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sS {
		goto c0
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sT
	if sT != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c0:
	D2 = Fn6713(m)
	a = m.M
	if D2 != 0 {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sR
	sU = m.G1
	if bk != 0 {
		goto iE
	}
	sV = 29034
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sU + sV
	D3 = m.G34
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	D5 = m.Env.PyErr_Format(m, D4, sU+55203, b+48)
	a = m.M
iD:
	bl = bk
	bm = 3199
	bn = h
	bo = 0
	bp = 0
	goto o
cY:
	m.Env.X_Py_Dealloc(m, sO)
	a = m.M
	dN = sN
	dO = sP
	goto X
iG:
	sI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < sI {
		goto c1
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = sJ
	if sJ != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c1:
	DS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(DS)+112))
	bk = m.T0[h6].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if bk != 0 {
		goto iH
	}
	sR = 0
	goto cZ
c2:
	R = s
	S = 3199
	T = h
	U = 0
	goto f
iB:
	Z = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if Z != 0 {
		goto iG
	}
	goto c2
cW:
	*(*int32)(unsafe.Add(a, uint32(h5))) = sF + 1
	dK = sE
	dL = h5
	goto cX
iI:
	fK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	sC = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < sC {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = sC + 1
iJ:
	h4 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	sD = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741824 <= sD {
		dK = fK
		dL = h4
		goto cX
	}
	sE = fK
	h5 = h4
	sF = sD
	goto cW
cV:
	if dJ < 3 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	DL = m.G1
	DM = m.G34
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	DO = m.Env.PyErr_Format(m, DN, DL+106052, b+16)
	a = m.M
	goto c2
iA:
	sy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if sy == 2 {
		goto iI
	}
	dJ = sy
	goto cV
iK:
	h3 = 0
	sz = 3199
	if dJ < h3 {
		R = s
		S = sz
		T = h
		U = h3
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	sA = m.G1
	if dJ == 1 {
		goto iL
	}
	sB = 29034
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sA + sB
	DP = m.G34
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	DR = m.Env.PyErr_Format(m, DQ, sA+55203, b+32)
	a = m.M
	R = s
	S = sz
	T = h
	U = h3
	goto f
iL:
	sB = 106588
	goto iM
iH:
	dM = m.T0[h6].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if dM == 0 {
		sR = 1
		goto cZ
	}
	sK = 0
	DT = m.T0[h6].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	DU = Fn6716(m, DT, 2)
	a = m.M
	if !(sK <= DU) {
		f0 = bk
		f1 = 3199
		f2 = h
		f3 = dM
		f4 = Z
		f5 = sK
		goto D
	}
	sL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sL {
		dN = bk
		dO = dM
		goto X
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sM
	if sM != 0 {
		dN = bk
		dO = dM
		goto X
	}
	sN = bk
	sO = Z
	sP = dM
	goto cY
iE:
	sV = 106588
	goto iF
eE:
	sZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D9 = m.G13
	if sZ == D9 {
		goto iN
	}
	Ea = m.G11
	if sZ != Ea {
		goto iO
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if s0 != 2 {
		dQ = s0
		goto c3
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(s1)))
	s2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < s2 {
		s3 = s1
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = s2 + 1
	Eb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	s3 = Eb
iP:
	h7 = *(*int32)(unsafe.Add(a, uint32(s3)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if s4 <= 1073741823 {
		ia = h7
		tb = fL
		tc = s4
		goto c4
	}
	dR = h7
	dS = fL
c5:
	td = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < td {
		dU = dR
		dV = dS
		goto Y
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = te
	if te == 0 {
		tk = dR
		tl = t
		tm = dS
		goto c6
	}
	dU = dR
	dV = dS
Y:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dV
	if fN == 0 {
		goto au
	}
	tn = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < tn {
		goto au
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = to
	if to != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
au:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dU
	if fO == 0 {
		goto u
	}
	tp = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < tp {
		goto u
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = tq
	if tq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
	goto u
c6:
	m.Env.X_Py_Dealloc(m, tl)
	a = m.M
	dU = tk
	dV = tm
	goto Y
iQ:
	tf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < tf {
		goto c7
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = tg
	if tg != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
c7:
	Ej = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(Ej)+112))
	bq = m.T0[ib].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if bq != 0 {
		goto iR
	}
	vm = 0
	goto az
c8:
	R = t
	S = 3202
	T = h
	U = 0
	goto f
iO:
	aa = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if aa != 0 {
		goto iQ
	}
	goto c8
c4:
	*(*int32)(unsafe.Add(a, uint32(ia))) = tc + 1
	dR = ia
	dS = tb
	goto c5
iS:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+16))
	s9 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < s9 {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = s9 + 1
iT:
	h9 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ta = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741824 <= ta {
		dR = h9
		dS = fM
		goto c5
	}
	ia = h9
	tb = fM
	tc = ta
	goto c4
c3:
	if dQ < 3 {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	Ec = m.G1
	Ed = m.G34
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	Ef = m.Env.PyErr_Format(m, Ee, Ec+106052, b+64)
	a = m.M
	goto c8
iN:
	s5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if s5 == 2 {
		goto iS
	}
	dQ = s5
	goto c3
iU:
	h8 = 0
	s6 = 3202
	if dQ < h8 {
		R = t
		S = s6
		T = h
		U = h8
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	s7 = m.G1
	if dQ == 1 {
		goto iV
	}
	s8 = 29034
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s7 + s8
	Eg = m.G34
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)))
	Ei = m.Env.PyErr_Format(m, Eh, s7+55203, b+80)
	a = m.M
	R = t
	S = s6
	T = h
	U = h8
	goto f
iV:
	s8 = 106588
	goto iW
iR:
	dT = m.T0[ib].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if dT == 0 {
		vm = 1
		goto az
	}
	th = 0
	Ek = m.T0[ib].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	El = Fn6716(m, Ek, 2)
	a = m.M
	if !(th <= El) {
		f0 = dT
		f1 = 3202
		f2 = h
		f3 = bq
		f4 = aa
		f5 = th
		goto D
	}
	ti = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ti {
		dU = dT
		dV = bq
		goto Y
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = tj
	if tj != 0 {
		dU = dT
		dV = bq
		goto Y
	}
	tk = dT
	tl = aa
	tm = bq
	goto c6
eH:
	tt = m.Env.PyErr_Occurred(m)
	a = m.M
	if tt == 0 {
		goto iX
	}
	Eo = m.G20
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)))
	Eq = m.Env.PyErr_GivenExceptionMatches(m, tt, Ep)
	a = m.M
	if Eq == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iX:
	tu = Fn6234(m, ic)
	a = m.M
	if tu == 0 {
		goto aB
	}
	aF = tu
	goto a2
eI:
	Eu = m.Env.PyObject_GetAttr(m, aF, tv)
	a = m.M
	br = Eu
	goto eJ
eK:
	tx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tx {
		goto c9
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ty
	if ty != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
c9:
	id = 0
	Ev = *(*int32)(unsafe.Add(a, uint32(c)+36))
	tz = Fn6822(m, Ev, br)
	a = m.M
	if !(id <= tz) {
		ac = br
		ad = 3203
		ae = h
		af = id
		goto g
	}
	tA = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < tA {
		goto da
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = tB
	if tB != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
da:
	if tz == 0 {
		goto iY
	}
	tC = 3204
	Ew = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[30])))
	aW = Fn6204(m, Ex)
	a = m.M
	if aW != 0 {
		goto iZ
	}
	l = tC
	n = h
	o = 0
	goto b
iY:
	um = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[7])))
	in = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[26])))
	E1 = *(*int32)(unsafe.Add(a, uint32(in)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, E0, in, E1)
	a = m.M
	if d1 == 0 {
		goto i0
	}
	un = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < un {
		aH = d1
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = un + 1
	aH = d1
db:
	E5 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[62])))
	E6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ur = *(*int32)(unsafe.Add(a, uint32(E6)+72))
	if ur == 0 {
		goto i1
	}
	E7 = m.T0[ur].(func(*base.Module, int32, int32) int32)(m, aH, uq)
	a = m.M
	bv = E7
i2:
	if bv != 0 {
		goto i3
	}
	ac = aH
	ad = 3212
	ae = h
	af = id
	goto g
iZ:
	Ey = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	Ez = m.G32
	if Ey == Ez {
		goto i4
	}
	bs = aW
	dZ = 0
	fP = -2147483646
	fQ = ap
av:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dZ
	EA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = EA
	EB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = EB
	fR = Fn6211(m, bs, fQ, fP, 0)
	a = m.M
	Fn6136(m, dZ)
	a = m.M
	tH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < tH {
		goto dc
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = tI
	if tI != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dc:
	ih = 0
	if fR == ih {
		l = tC
		n = h
		o = ih
		goto b
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < tJ {
		goto dd
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = tK
	if tK != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
dd:
	EC = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[31])))
	ab = Fn6204(m, ED)
	a = m.M
	if ab != 0 {
		goto i5
	}
	l = 3205
	n = h
	o = ih
	goto b
i4:
	dX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	tD = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < tD {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = tD + 1
i6:
	tE = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < tE {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = tE + 1
i7:
	ie = 3
	ig = b + 288
	tF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < tF {
		bs = dX
		dZ = dY
		fP = ie
		fQ = ig
		goto av
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = tG
	if tG != 0 {
		bs = dX
		dZ = dY
		fP = ie
		fQ = ig
		goto av
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	bs = dX
	dZ = dY
	fP = ie
	fQ = ig
	goto av
i5:
	EE = m.G1
	ii = 0
	EF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	EG = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[32])))
	EH = m.G5
	aG = Fn6708(m, EF, EG, EH)
	a = m.M
	if aG == 0 {
		tL = 0
		ag = ab
		ah = 3207
		ai = h
		aj = ii
		ak = tL
		al = tL
		goto h
	}
	ij = 3208
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[33])))
	aX = Fn6204(m, EJ)
	a = m.M
	if aX == 0 {
		ag = ab
		ah = ij
		ai = h
		aj = ii
		ak = aG
		al = 0
		goto h
	}
	EK = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[34])))
	EL = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(EL)+72))
	if tN == 0 {
		goto i8
	}
	EM = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, aX, tM)
	a = m.M
	bt = EM
i9:
	if bt != 0 {
		goto ja
	}
	ag = ab
	ah = ij
	ai = h
	aj = aX
	ak = aG
	al = 0
	goto h
i8:
	EN = m.Env.PyObject_GetAttr(m, aX, tM)
	a = m.M
	bt = EN
	goto i9
ja:
	tO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < tO {
		goto de
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = tP
	if tP != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
de:
	EO = *(*int32)(unsafe.Add(a, uint32(c)+76))
	tQ = m.Env.PyObject_IsInstance(m, EO, bt)
	a = m.M
	if tQ == -1 {
		ag = ab
		ah = ij
		ai = h
		aj = ii
		ak = aG
		al = bt
		goto h
	}
	tR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tR {
		goto df
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tS
	if tS != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
df:
	EP = m.G14
	EQ = m.G26
	if tQ != 0 {
		goto jb
	}
	aY = EP
jc:
	tT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < tT {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = tT + 1
jd:
	ER = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ES = m.G32
	if ER == ES {
		goto je
	}
	b9 = ab
	tY = -2147483648
	fS = 0
	tZ = cC
jf:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aG
	ET = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ET
	EU = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[35])))
	if bu == 0 {
		t9 = b9
		ua = fS
		ub = aG
		uc = aY
		goto jg
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < t0 {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = t0 + 1
jh:
	fT = m.Env.PyObject_Vectorcall(m, b9, tZ, tY, bu)
	a = m.M
	Fn6136(m, fS)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < t1 {
		goto dg
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = t2
	if t2 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dg:
	t3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < t3 {
		goto dh
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = t4
	if t4 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dh:
	t5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < t5 {
		goto di
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = t6
	if t6 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
di:
	t7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < t7 {
		goto dj
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = t8
	if t8 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dj:
	if fT != 0 {
		goto ji
	}
	fU = 0
	t9 = fU
	ua = fU
	ub = fU
	uc = fU
jg:
	d7 = t9
	d8 = 3205
	d9 = h
	aZ = ua
	ea = ub
	eb = 0
	ec = uc
	goto r
jb:
	aY = EQ
	goto jc
je:
	ik = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	il = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	tU = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < tU {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = tU + 1
jj:
	tV = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < tV {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = tV + 1
jk:
	tW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < tW {
		goto dk
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = tX
	if tX != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dk:
	b9 = ik
	tY = 1
	fS = il
	tZ = b + 288
	goto jf
ji:
	ud = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < ud {
		goto dl
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = ue
	if ue != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
dl:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	uf = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < uf {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = uf + 1
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fV
	EV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = EW
	EX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = EX
	fW = 0
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[36])))
	d0 = m.Env.PyObject_VectorcallMethod(m, EZ, b+288, int32(-2147483644), fW)
	a = m.M
	Fn6136(m, fV)
	a = m.M
	ug = 3210
	if d0 == fW {
		ej = ug
		ek = fW
		goto q
	}
	uh = Fn6676(m, l0, d0, b+316)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ui {
		goto dm
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = uj
	if uj != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dm:
	if uh == 1 {
		goto jm
	}
	if uh != 0 {
		ej = ug
		ek = fW
		goto q
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+316))
	uk = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < uk {
		cd = h
		goto E
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = ul
	if ul != 0 {
		cd = h
		goto E
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
	cd = h
	goto E
jm:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = h
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aw = b
	goto i
i0:
	uo = m.Env.PyErr_Occurred(m)
	a = m.M
	if uo == 0 {
		goto jn
	}
	E2 = m.G20
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	E4 = m.Env.PyErr_GivenExceptionMatches(m, uo, E3)
	a = m.M
	if E4 == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jn:
	up = Fn6234(m, in)
	a = m.M
	if up == 0 {
		goto aC
	}
	aH = up
	goto db
i1:
	E8 = m.Env.PyObject_GetAttr(m, aH, uq)
	a = m.M
	bv = E8
	goto i2
i3:
	us = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < us {
		goto dn
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ut
	if ut != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dn:
	uu = 0
	E9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	uv = Fn6822(m, E9, bv)
	a = m.M
	if !(uu <= uv) {
		R = bv
		S = 3212
		T = h
		U = uu
		goto f
	}
	uw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < uw {
		goto do
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ux
	if ux != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
do:
	if uv == 0 {
		O = aE
		goto k
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fb = m.G5
	if Fa == Fb {
		goto aZ
	}
	uy = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[7])))
	io = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[63])))
	Fd = *(*int32)(unsafe.Add(a, uint32(io)+12))
	d2 = m.Env.X_PyDict_GetItem_KnownHash(m, Fc, io, Fd)
	a = m.M
	if d2 == 0 {
		goto jo
	}
	uz = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < uz {
		au = d2
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = uz + 1
	au = d2
dp:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fh = m.G5
	if fX != Fh {
		goto jp
	}
	Fi = m.G1
	Fj = m.G16
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)))
	m.Env.PyErr_SetString(m, Fk, Fi+70701)
	a = m.M
jq:
	uE = 0
	A = l0
	B = l1
	C = b
	D = 3213
	E = h
	F = au
	G = uE
	H = uE
	goto e
jo:
	uA = m.Env.PyErr_Occurred(m)
	a = m.M
	if uA == 0 {
		goto jr
	}
	Fe = m.G20
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	Fg = m.Env.PyErr_GivenExceptionMatches(m, uA, Ff)
	a = m.M
	if Fg == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jr:
	uB = Fn6234(m, io)
	a = m.M
	if uB == 0 {
		goto aa
	}
	au = uB
	goto dp
aw:
	Fm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Fn = m.G32
	if Fm == Fn {
		goto js
	}
	uJ = -2147483645
	uK = cC
	d3 = au
	cb = 0
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	Fo = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Fo
	Fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Fp
	uL = 0
	av = Fn6211(m, d3, uK, uJ, uL)
	a = m.M
	if cb == uL {
		goto ax
	}
	uM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < uM {
		goto ax
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = uN
	if uN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ax:
	uO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < uO {
		goto dq
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = uP
	if uP != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dq:
	uQ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < uQ {
		goto dr
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = uR
	if uR != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
dr:
	if av == 0 {
		goto aa
	}
	Fq = m.G26
	if av == Fq {
		goto ds
	}
	Fr = m.G14
	if av == Fr {
		goto ds
	}
	Fs = m.G5
	if av != Fs {
		goto ju
	}
ds:
	Ft = m.G26
	uU = base.B2i32(av == Ft)
	goto a0
jp:
	Fl = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if uint32(Fl) < 2 {
		goto jv
	}
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+20))
	uC = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < uC {
		ca = fY
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = uC + 1
	ca = fY
	goto aw
jv:
	uD = Fn6660(m, fX, 1)
	a = m.M
	if uD != 0 {
		ca = uD
		goto aw
	}
	goto jq
js:
	ip = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	uF = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < uF {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = uF + 1
jw:
	uG = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < uG {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = uG + 1
jx:
	uH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < uH {
		goto dt
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = uI
	if uI != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dt:
	uJ = 4
	uK = b + 288
	d3 = ip
	cb = iq
	goto jt
ju:
	uS = 0
	uT = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if uS <= uT {
		uU = uT
		goto a0
	}
	ir = av
	is = 3213
	it = h
	iu = uS
	iv = 0
	goto ai
eG:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	uX = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < uX {
		uY = iw
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = uX + 1
	Fu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	uY = Fu
jy:
	*(*int32)(unsafe.Add(a, uint32(fZ)+16)) = uY
	ix = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uZ = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < uZ {
		u0 = ix
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = uZ + 1
	Fv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u0 = Fv
jz:
	*(*int32)(unsafe.Add(a, uint32(fZ)+20)) = u0
	iy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fZ
	u1 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < u1 {
		O = aE
		goto k
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = u2
	if u2 != 0 {
		O = aE
		goto k
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
	O = aE
	goto k
dF:
	vq = 106588
	goto dG
}
func Fn8681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ft, yN, b, iT, ed, iU, yO, iV, iW, cd, yP, yQ, iX, iY, iZ, i0 int32
	var i1, i2, I, i3, yR, yS, i4, yT, yU, yV, av, i5, yW, yX, yY, yZ int32
	var i6, i7, ee, i8, ef, i9, y0, fu, ja, y1, y2, jb, jc, y3, k, jd int32
	var y4, y5, je, y6, y7, y8, aw, ce, y9, za, zb, zc, jf, jg, eg, jh int32
	var ji, jj, jk, jl, jm, J, jn, eh, jo, zd, fv, jp, ze, zf, jq, jr int32
	var zg, l, js, zh, zi, jt, zj, zk, zl, an, fw, zm, ju, fx, zn, zo int32
	var zp, zq, cZ, fy, jv, jw, zr, jx, zs, zt, zu, zv, zw, jy, zx, jz int32
	var zy, c0, jA, zz, jB, ei, c1, jC, jD, zA, fz, jE, zB, zC, jF, zD int32
	var zE, jG, zF, zG, zH, fA, aA, jH, zI, zJ, jI, zK, zL, zM, aX, jJ int32
	var zN, zO, zP, zQ, jK, jL, jM, jN, jO, jP, zR, zS, jQ, zT, zU, zV int32
	var aY, jR, zW, zX, zY, zZ, jS, jT, fB, jU, jV, jW, z0, z1, jX, z2 int32
	var z3, z4, aZ, jY, z5, z6, z7, z8, jZ, j0, cf, j1, j2, j3, z9, Aa int32
	var j4, Ab, Ac, Ad, aB, fC, j5, fD, fE, fF, Ae, Af, Ag, Ah, j6, j7 int32
	var ej, j8, ek, j9, Ai, fG, ka, Aj, Ak, kb, kc, kd, bT, Al, Am, ke int32
	var kf, An, el, em, kg, kh, aC, ki, Ao, Ap, kj, Aq, Ar, As, fH, kk int32
	var kl, At, Au, km, Av, Aw, Ax, aP, fI, kn, fJ, Ay, Az, AA, AB, ko int32
	var kp, fK, kq, en, kr, AC, fL, ks, AD, AE, cg, kt, ku, eo, a0, AF int32
	var AG, kv, kw, ep, kx, ky, e, kz, AH, AI, kA, AJ, AK, AL, aD, kB int32
	var c2, AM, AN, AO, AP, kC, kD, eq, kE, kF, kG, kH, kI, kJ, aE, kK int32
	var er, kL, AQ, fM, kM, AR, AS, kN, kO, kP, kQ, AT, AU, kR, a1, AV int32
	var AW, AX, h, K, kS, AY, kT, kU, al, fN, kV, AZ, A0, es, kW, kX int32
	var fO, a2, kY, A1, kZ, k0, ao, k1, fP, k2, k3, fQ, k4, k5, k6, k7 int32
	var A2, a7, A3, k8, A4, A5, A6, A7, c3, fR, k9, la, A8, lb, A9, Ba int32
	var Bb, Bc, Bd, lc, Be, ld, Bf, c4, le, Bg, lf, Bh, lg, fS, Bi, Bj int32
	var Bk, Bl, c5, fT, lh, li, Bm, lj, Bn, Bo, Bp, Bq, Br, lk, Bs, ll int32
	var Bt, c6, lm, Bu, ln, ch, c7, Bv, lo, fU, lp, ap, Bw, lq, Bx, By int32
	var Bz, BA, c8, fV, lr, ls, BB, lt, BC, BD, BE, BF, BG, lu, BH, lv int32
	var BI, c9, lw, BJ, lx, ly, BK, BL, lz, fW, BM, lA, lB, BN, BO, BP int32
	var BQ, BR, BS, BT, BU, BV, lC, fX, lD, lE, a3, BW, BX, fY, da, fZ int32
	var lF, f0, lG, lH, lI, lJ, db, lK, f1, f2, f3, BY, BZ, f4, lL, lM int32
	var B0, lN, lO, B1, B2, ci, f5, lP, lQ, lR, B3, B4, B5, B6, B7, B8 int32
	var B9, Ca, lS, lT, Cb, Cc, Cd, lU, lV, Ce, bU, f6, dc, lW, et, dd int32
	var lX, lY, eu, Cf, Cg, lZ, Ch, Ci, l2, l3, f7, l4, l5, l6, f8, l7 int32
	var Cj, de, l8, l9, f9, aJ, ma, Ck, ga, Cl, df, mb, mc, Cm, Cn, Co int32
	var md, gb, bj, Cp, me, Cq, mf, Cr, Cs, bV, mg, mh, gc, Ct, mi, Cu int32
	var mj, Cv, Cw, cj, ck, Cx, Cy, gd, ev, mk, ml, mm, mn, dg, mo, mp int32
	var Cz, CA, ew, mq, mr, ms, mt, mu, mv, mw, mx, dh, bW, a4, my, CB int32
	var CC, mz, mA, di, mB, CD, ge, ex, mC, CE, mD, gf, mE, mF, dj, CF int32
	var CG, CH, CI, gg, mG, mH, CJ, CK, CL, dk, mI, ey, mJ, gh, mK, mL int32
	var mM, mN, gi, dl, dm, dn, gj, mO, mP, gk, mQ, mR, mS, mT, CM, ez int32
	var do, CN, CO, CP, cl, CQ, CR, dp, mU, CS, CT, CU, dq, gl, mV, mW int32
	var mX, mY, mZ, m0, m1, m2, m3, m4, dr, bk, bl, ax, eA, CV, m5, m6 int32
	var CW, m7, CX, CY, CZ, bm, C0, C1, m8, C2, gm, m9, C3, C4, C5, na int32
	var nb, C6, C7, C8, ds, gn, nc, gp, nd, C9, ne, nf, ng, dt, nh, gq int32
	var gr, gs, Da, Db, gt, ni, Dc, Dd, du, nj, nk, De, Df, cm, nl, nm int32
	var aS, nn, gu, Dg, Dh, no, np, nq, Di, ay, a8, eB, nr, ns, cn, gv int32
	var bX, nt, nu, Dj, Dk, bY, nv, nw, nx, ny, nz, nA, eC, nB, nC, nD int32
	var nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT int32
	var nU, nV, nW, nX, nY, co, nZ, n0, n1, n2, n3, bZ, Dl, Dm, Dn, Do int32
	var n4, n5, n6, n7, n8, Dp, Dq, n9, gw, Dr, oa, ob, Ds, Dt, Du, Dv int32
	var Dw, Dx, Dy, Dz, oc, od, oe, DA, b0, gx, of, og, oh, oi, oj, a9 int32
	var gy, gz, gA, gB, ok, ol, om, DB, DC, DD, DE, DF, dv, b1, b2, gC int32
	var on, oo, op, oq, or, gD, os, ot, ou, ov, ow, ox, oy, oz, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, eD, gN, oA, oB, oC, oD, dw, bn, oE int32
	var oF, oG, b3, oH, DG, gO, DH, dx, oI, oJ, DI, DJ, DK, oK, gP, bo int32
	var DL, oL, DM, oM, DN, DO, b4, oN, oO, gQ, DP, oP, DQ, oQ, DR, DS int32
	var cp, dy, DT, DU, eE, oR, DV, DW, eF, gR, oS, oT, oU, oV, oW, dz int32
	var cq, oX, DX, DY, oY, oZ, o0, o1, o2, o3, gS, o4, o5, eG, o6, o7 int32
	var o8, bp, bd, o9, DZ, D0, pa, pb, eH, pc, D1, pd, gT, pe, pf, dA int32
	var D2, D3, D4, D5, gU, pg, ph, D6, D7, D8, dB, pi, gV, pj, gW, gX int32
	var pk, pl, aT, gY, pm, pn, gZ, D9, g0, cr, po, pp, pq, pr, ps, Ea int32
	var pt, pu, Eb, Ec, Ed, pv, Ee, Ef, cs, pw, px, eI, g1, Eg, Eh, py int32
	var Ei, pz, Ej, Ek, pA, i, c, f, aU, d, a5, aF, aV, aG, aW, aQ int32
	var aK, x, y, a6, aR, aL, El, eJ, Em, En, Eo, Ep, dC, g2, pB, pC int32
	var Eq, pD, Er, Es, Et, Eu, Ev, pE, Ew, pF, Ex, dD, pG, Ey, pH, Ez int32
	var EA, dE, pI, EB, EC, ED, EE, EF, EG, pJ, pK, pL, pM, g3, pN, EH int32
	var EI, EJ, eK, pO, g4, g5, ct, g6, pP, pQ, pR, pS, pT, g7, EK, EL int32
	var cu, dF, pU, pV, eL, cv, g8, pW, pX, pY, pZ, EM, g9, p0, EN, EO int32
	var aH, p1, EP, EQ, cw, ha, p2, p3, p4, ER, ES, ET, EU, EV, EW, EX int32
	var EY, p5, p6, EZ, cx, b5, aN, hb, E0, p7, p8, E1, E2, E3, E4, E5 int32
	var E6, E7, E8, E9, Fa, Fb, eM, Fc, eN, hc, p9, ba, qa, Fd, Fe, qb int32
	var Ff, qc, qd, cy, b6, qe, qf, w, qg, qh, cz, qi, qj, qk, ql, qm int32
	var qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, hd, qz, qA, Fg int32
	var Fh, Fi, Fj, qB, qC, be, qD, Fk, he, qE, Fl, Fm, qF, aI, dG, eO int32
	var qG, aq, Fn, Fo, Fp, qH, qI, Fq, qJ, qK, Fr, Fs, Ft, qL, Fu, qM int32
	var qN, Fv, Fw, Fx, Fy, ar, eP, qO, qP, Fz, FA, FB, qQ, qR, qS, qT int32
	var FC, dH, hf, qU, qV, cA, FD, b7, qW, qX, eQ, qY, eR, FE, hg, qZ int32
	var q0, hh, q1, FF, q2, q3, q4, hi, eS, dI, hj, q5, as, FG, FH, FI int32
	var q6, q7, FJ, q8, q9, FK, FL, FM, ra, FN, rb, rc, FO, FP, FQ, FR int32
	var at, rd, re, FS, FT, FU, rf, rg, rh, ri, FV, dJ, hk, rj, rk, cB int32
	var FW, cC, rl, rm, hl, rn, ro, rp, dK, FX, hm, rq, rr, hn, rs, rt int32
	var FY, ru, rv, rw, ho, eT, FZ, F0, F1, rx, ry, rz, rA, hp, rB, F2 int32
	var F3, eU, rC, F4, rD, F5, F6, F7, F8, hq, rE, rF, dL, F9, Ga, Gb int32
	var Gc, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, hr int32
	var Gd, g, Ge, Gf, Gg, rU, rV, rW, rX, eV, rY, rZ, Gh, r0, r1, hs int32
	var r2, r3, ht, hu, hv, Gi, Gj, r4, Gk, Gl, hw, Gm, Gn, r5, Go, r6 int32
	var Gp, Gq, Gr, Gs, hx, r7, hy, r8, r9, Gt, dM, sa, sb, eW, sc, Gu int32
	var sd, se, b8, Gv, Gw, sf, sg, sh, si, bq, sj, sk, Gx, dN, Gy, Gz int32
	var GA, GB, GC, sl, sm, sn, hz, so, sp, sq, GD, GE, GF, sr, ss, st int32
	var hA, su, sv, sw, dO, sx, sy, sz, sA, eX, eY, sB, sC, sD, hB, sE int32
	var sF, sG, sH, GG, cD, dP, sI, hC, sJ, sK, j, hD, sL, sM, hE, cE int32
	var hF, sN, sO, sP, sQ, hG, F, sR, sS, hH, sT, sU, dQ, GH, GI, GJ int32
	var GK, sV, sW, hI, sX, sY, GL, GM, sZ, hJ, s0, GN, GO, s1, s2, GP int32
	var GQ, GR, GS, GT, GU, GV, GW, br, GX, GY, GZ, s3, bb, s4, hK, s5 int32
	var s6, s7, G3, G4, G6, G7, G8, Ha, s8, s9, hL, ta, Hb, dR, aO, hM int32
	var tb, tc, td, Hc, Hd, dS, hN, te, tf, tg, He, Hf, Hg, Hh, Hi, Hj int32
	var Hk, Hl, th, ti, Hm, cF, hO, tj, tk, Hn, b9, Ho, Hp, tl, tm, hP int32
	var tn, to, tp, tq, Hq, tr, Hr, Hs, Ht, Hu, eZ, hQ, ts, tt, v, dT int32
	var Hv, Hw, Hx, Hy, tu, tv, hR, tw, e0, tx, Hz, dU, ty, e1, tz, tA int32
	var ca, e2, tB, tC, tD, e3, tE, e4, HA, hS, tF, tG, hT, tH, HB, tI int32
	var tJ, e5, hU, tK, hV, tL, e6, e7, cG, hW, tM, hX, tN, tO, cH, HC int32
	var tP, HD, tQ, HE, HF, hY, HG, HH, tR, HI, tS, HJ, HK, HL, HM, bc int32
	var hZ, tT, tU, tV, tW, tX, tY, tZ, e8, t0, HN, t1, t2, cI, HO, HP int32
	var t3, t4, t5, t6, bs, t7, t8, HQ, dV, HR, HS, HT, HU, HV, bf, t9 int32
	var ua, ub, uc, HW, HX, h0, HY, HZ, H0, h1, dW, h2, ud, ue, uf, e9 int32
	var fa, H1, H2, dX, h3, cJ, ug, uh, H3, H4, cK, ui, uj, uk, ul, h4 int32
	var um, un, uo, up, h5, uq, ur, cL, H5, E, h6, us, ut, cM, cN, uu int32
	var uv, uw, cO, ux, uy, uz, uA, uB, uC, H6, G, h7, uD, uE, h8, H7 int32
	var uF, H8, H9, Ia, Ib, dY, h9, uG, uH, Ic, uI, Id, Ie, If, Ig, Ih int32
	var uJ, Ii, uK, Ij, dZ, uL, Ik, uM, uN, cP, uO, uP, uQ, uR, Il, Im int32
	var In, Io, Ip, Iq, Ir, Is, uS, It, Iu, Iv, d0, ia, uT, uU, Iw, uV int32
	var Ix, Iy, Iz, IA, IB, uW, IC, uX, ID, d1, uY, uZ, IE, u0, u1, IF int32
	var u2, IG, IH, II, d2, ib, u3, u4, IJ, u5, IK, IL, IM, IN, IO, u6 int32
	var IP, u7, IQ, d3, u8, u9, IR, va, vb, cQ, vc, ic, vd, ve, vf, vg int32
	var IS, id, vh, d4, bt, vi, vj, vk, cR, vl, vm, vn, IT, cb, ie, vo int32
	var vp, bu, ig, ih, vq, vr, ii, vs, vt, vu, ij, vv, ik, vw, il, vx int32
	var vy, cS, cT, vz, d5, vA, cU, cV, im, fb, in, fc, vB, vC, d6, io int32
	var ip, vD, vE, vF, vG, vH, vI, vJ, vK, fd, fe, ff, fg, fh, fi, fj int32
	var fk, iq, ir, is, it, iu, iv, iw, ix, vL, vM, fl, fm, cW, vN, vO int32
	var vP, d7, fn, fo, cX, n, o, p, q, r, s, t, u, vQ, vR, vS int32
	var vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, fp int32
	var bg, bh, iy, v8, v9, wa, wb, wc, iz, wd, we, wf, wg, wh, wi, wj int32
	var wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, bi, wu, wv, ww, aM, wx int32
	var iA, iB, iC, iD, iE, bv, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH int32
	var wI, iF, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW int32
	var d8, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, az, xa int32
	var xb, iG, iH, iI, iJ, iK, iL, iM, iN, xc, xd, xe, xf, xg, xh, xi int32
	var xj, au, d9, xk, xl, xm, xn, xo, xp, am, iO, iP, iQ, ea, xq, xr int32
	var xs, xt, xu, xv, xw, xx, H, L, z, A, B, C, N, O, P, Q int32
	var R, S, T, U, V, W, D, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, fq, xy, xz, xA, xB, fr, xC, xD, xE, xF, xG int32
	var xH, fs, xI, xJ, xK, xL, xM, bw, eb, ec, cc, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1 int32
	var x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh int32
	var yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv, yw, yx int32
	var yy int32
	var yz, IU, IV, yA, yB, IW, IX, yC, yD, IY, IZ, yE, yF, I0, I1, yG int64
	var yH, iR, I2, I3, yI, iS, yJ, I4, I5, yK, yL, yM int64
	var I6, I7, cY, I8, I9, Ja, Jb float64
	_, _, _, _, _, _, _, _, _, _, _, _ = yP, CI, CL, DF, D5, D8, Ed, F8, Gv, Hu, HO, H2
	ft = 0
	yN = m.G0
	b = yN - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft
	iT = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[64])))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[65])))
	if iU < 1 {
		goto a9
	}
	yO = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	if yO != 20 {
		goto a9
	}
	iV = m.G1
	iW = iU + -1
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[65]))) = iW
	cd = *(*int32)(unsafe.Add(a, uint32(iV+977764+iW<<2)+1980))
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = 0
	yz = 0
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = yz
	*(*int64)(unsafe.Add(a, uint32(cd))) = yz
	yP = m.Env.PyObject_Init(m, cd, ed)
	a = m.M
	m.Env.PyObject_GC_Track(m, cd)
	a = m.M
	I = cd
dL:
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	yR = m.G9
	yS = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[66])))
	if i3 == yR {
		goto dM
	}
	yT = m.G10
	if i3 != yT {
		goto dN
	}
dM:
	yU = Fn8675(m, l1, i4)
	a = m.M
	av = yU
dO:
	i5 = 497
	if av != 0 {
		goto dP
	}
	iO = i5
	iP = I
	iQ = 0
ba:
	ea = 0
	xq = ea
	xr = iO
	xs = iP
	xt = iQ
	xu = ea
	xv = ea
	xw = ea
	xx = ea
dQ:
	H = 0
	L = H
	z = H
	A = b
	B = H
	C = xq
	N = xr
	O = xs
	P = xt
	Q = H
	R = xu
	S = xv
	T = xw
	U = xx
	V = H
	W = H
	D = H
	X = H
	Y = H
	Z = H
	aa = H
	ab = H
	ac = H
	ad = H
	ae = H
	af = H
	ag = H
	ah = H
	ai = H
	aj = H
	ak = H
b:
	fq = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if fq == 0 {
		goto S
	}
	xy = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < xy {
		goto S
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = xz
	if xz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
S:
	if C == 0 {
		goto T
	}
	xA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < xA {
		goto T
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = xB
	if xB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	fr = *(*int32)(unsafe.Add(a, uint32(A)+168))
	if fr == 0 {
		goto U
	}
	xC = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < xC {
		goto U
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = xD
	if xD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
U:
	if z == 0 {
		goto V
	}
	xE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < xE {
		goto V
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = xF
	if xF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if B == 0 {
		goto W
	}
	xG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < xG {
		goto W
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = xH
	if xH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	fs = *(*int32)(unsafe.Add(a, uint32(A)+164))
	if fs == 0 {
		goto X
	}
	xI = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < xI {
		goto X
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = xJ
	if xJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
X:
	if D == 0 {
		goto Y
	}
	xK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < xK {
		goto Y
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = xL
	if xL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	xM = m.G1
	Fn8515(m, xM+69667, N, xM+1614)
	a = m.M
	bw = L
	eb = A
	ec = 0
	cc = O
	bx = P
	by = Q
	bz = R
	bA = S
	bB = T
	bC = U
	bD = V
	bE = W
	bF = X
	bG = Y
	bH = Z
	bI = aa
	bJ = ab
	bK = ac
	bL = ad
	bM = ae
	bN = af
	bO = ag
	bP = ah
	bQ = ai
	bR = aj
	bS = ak
u:
	if by == 0 {
		goto Z
	}
	xN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < xN {
		goto Z
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = xO
	if xO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
Z:
	if bD == 0 {
		goto aa
	}
	xP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < xP {
		goto aa
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = xQ
	if xQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aa:
	if bS == 0 {
		goto ab
	}
	xR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < xR {
		goto ab
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = xS
	if xS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ab:
	if bR == 0 {
		goto ac
	}
	xT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < xT {
		goto ac
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = xU
	if xU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ac:
	if bQ == 0 {
		goto ad
	}
	xV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < xV {
		goto ad
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = xW
	if xW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ad:
	if bP == 0 {
		goto ae
	}
	xX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < xX {
		goto ae
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = xY
	if xY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ae:
	if bO == 0 {
		goto af
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xZ {
		goto af
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = x0
	if x0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
af:
	if bN == 0 {
		goto ag
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < x1 {
		goto ag
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = x2
	if x2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ag:
	if bM == 0 {
		goto ah
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < x3 {
		goto ah
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = x4
	if x4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ah:
	if bL == 0 {
		goto ai
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < x5 {
		goto ai
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = x6
	if x6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ai:
	if bK == 0 {
		goto aj
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < x7 {
		goto aj
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = x8
	if x8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aj:
	if bJ == 0 {
		goto ak
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < x9 {
		goto ak
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ya
	if ya != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ak:
	if bI == 0 {
		goto al
	}
	yb = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < yb {
		goto al
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = yc
	if yc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
al:
	if bw == 0 {
		goto am
	}
	yd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yd {
		goto am
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ye
	if ye != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
am:
	if bH == 0 {
		goto an
	}
	yf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yf {
		goto an
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = yg
	if yg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
an:
	if bG == 0 {
		goto ao
	}
	yh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yh {
		goto ao
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yi
	if yi != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ao:
	if bF == 0 {
		goto ap
	}
	yj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < yj {
		goto ap
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = yk
	if yk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ap:
	if bE == 0 {
		goto aq
	}
	yl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < yl {
		goto aq
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ym
	if ym != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aq:
	if bC == 0 {
		goto ar
	}
	yn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < yn {
		goto ar
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = yo
	if yo != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ar:
	if bz == 0 {
		goto as
	}
	yp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < yp {
		goto as
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = yq
	if yq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
as:
	if bB == 0 {
		goto at
	}
	yr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < yr {
		goto at
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ys
	if ys != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
at:
	if bx == 0 {
		goto au
	}
	yt = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < yt {
		goto au
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = yu
	if yu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
au:
	if bA == 0 {
		goto av
	}
	yv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < yv {
		goto av
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = yw
	if yw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
av:
	yx = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < yx {
		goto bb
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = yy
	if yy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bb:
	m.G0 = eb + 176
	return ec
a9:
	yQ = *(*int32)(unsafe.Add(a, uint32(ed)+152))
	iX = m.T0[yQ].(func(*base.Module, int32, int32) int32)(m, ed, 0)
	a = m.M
	if iX != 0 {
		I = iX
		goto dL
	}
	iY = 495
	iZ = 0
	i0 = m.G5
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < i1 {
		iO = iY
		iP = i0
		iQ = iZ
		goto ba
	}
	i2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i2))) = i1 + 1
	iO = iY
	iP = i2
	iQ = iZ
	goto ba
dN:
	yV = m.Env.PyObject_GetItem(m, l1, i4)
	a = m.M
	av = yV
	goto dO
dP:
	yW = m.G26
	if av == yW {
		goto bc
	}
	yX = m.G14
	if av == yX {
		goto bc
	}
	yY = m.G5
	if av != yY {
		goto dR
	}
bc:
	yZ = m.G26
	i8 = base.B2i32(av == yZ)
dS:
	ef = *(*int32)(unsafe.Add(a, uint32(av)))
	if i8 != 0 {
		goto dT
	}
	if 1073741823 < ef {
		goto bd
	}
	i9 = ef + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i9
	if i9 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	y0 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[67])))
	ja = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ja {
		k = fu
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = ja + 1
	y1 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[67])))
	k = y2
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y4 = m.G9
	y5 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[68])))
	if jd == y4 {
		goto dU
	}
	y6 = m.G10
	if jd != y6 {
		goto dV
	}
dU:
	y7 = Fn8675(m, l1, je)
	a = m.M
	aw = y7
dW:
	if aw != 0 {
		goto dX
	}
	ce = 0
	jh = ce
	ji = ce
	jj = ce
	jk = ce
	jl = ce
	jm = ce
dY:
	J = 0
	L = J
	z = J
	A = b
	B = J
	C = jh
	N = 498
	O = I
	P = ji
	Q = k
	R = jj
	S = jk
	T = jl
	U = jm
	V = J
	W = J
	D = J
	X = J
	Y = J
	Z = J
	aa = J
	ab = J
	ac = J
	ad = J
	ae = J
	af = J
	ag = J
	ah = J
	ai = J
	aj = J
	ak = J
	goto b
dR:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto dS
	}
	ee = 0
	xq = av
	xr = i5
	xs = I
	xt = ee
	xu = i6
	xv = ee
	xw = ee
	xx = ee
	goto dQ
dT:
	if 1073741823 < ef {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ef + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	jb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jb {
		k = av
		goto aw
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jc
	if jc != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
d0:
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k = y3
	goto aw
dV:
	y8 = m.Env.PyObject_GetItem(m, l1, je)
	a = m.M
	aw = y8
	goto dW
be:
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if jn != 0 {
		goto d1
	}
	if 1073741823 < eh {
		goto bf
	}
	jo = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jo
	if jo != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bf:
	zd = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[69])))
	jp = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jp {
		l = fv
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = jp + 1
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[69])))
	l = zf
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zh = m.G9
	zi = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[70])))
	if js == zh {
		goto d2
	}
	zj = m.G10
	if js != zj {
		goto d3
	}
d2:
	zk = Fn8675(m, l1, jt)
	a = m.M
	an = zk
d4:
	fw = 0
	if an == fw {
		goto bg
	}
	zm = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[71])))
	if an == ju {
		goto bh
	}
	fx = 0
	zn = m.G5
	if an == zn {
		c1 = fx
		goto v
	}
	zo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	zp = m.G33
	if zo != zp {
		goto d5
	}
	zq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if zq != 1 {
		c1 = fx
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)+16))
	fy = cZ & 32
	jv = int32(uint32(cZ)>>2) & 7
	if jv == 1 {
		goto d6
	}
	if jv != 2 {
		goto d7
	}
	if fy == 0 {
		goto d8
	}
	if cZ&64 != 0 {
		goto d9
	}
	jw = 28
ea:
	zr = int32(*(*uint16)(unsafe.Add(a, uint32(an+jw))))
	c0 = zr
w:
	if c0 == 45 {
		goto bh
	}
	c1 = fx
v:
	jC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jC {
		goto bi
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jD
	if jD != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bi:
	if c1 == 0 {
		goto eb
	}
	zA = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[72])))
	jE = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jE {
		aA = fz
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = jE + 1
	zB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[72])))
	aA = zC
bj:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zI = m.G9
	zJ = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[73])))
	if jH == zI {
		goto ec
	}
	zK = m.G10
	if jH != zK {
		goto ed
	}
ec:
	zL = Fn8675(m, l1, jI)
	a = m.M
	aX = zL
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	jJ = 500
	if aX == 0 {
		iH = jJ
		goto ay
	}
	zN = m.G26
	if aX == zN {
		goto bk
	}
	zO = m.G14
	if aX == zO {
		goto bk
	}
	zP = m.G5
	if aX != zP {
		goto ef
	}
bk:
	zQ = m.G26
	jM = base.B2i32(aX == zQ)
eg:
	jN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jN {
		goto bl
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jO
	if jO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bl:
	jP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zR = m.G9
	zS = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[74])))
	if jP == zR {
		goto eh
	}
	zT = m.G10
	if jP != zT {
		goto ei
	}
eh:
	zU = Fn8675(m, l1, jQ)
	a = m.M
	aY = zU
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	jR = 501
	if aY == 0 {
		iH = jR
		goto ay
	}
	zW = m.G26
	if aY == zW {
		goto bm
	}
	zX = m.G14
	if aY == zX {
		goto bm
	}
	zY = m.G5
	if aY != zY {
		goto ek
	}
bm:
	zZ = m.G26
	fB = base.B2i32(aY == zZ)
el:
	jU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jU {
		goto bn
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jV
	if jV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bn:
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z0 = m.G9
	z1 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[75])))
	if jW == z0 {
		goto em
	}
	z2 = m.G10
	if jW != z2 {
		goto en
	}
em:
	z3 = Fn8675(m, l1, jX)
	a = m.M
	aZ = z3
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	jY = 502
	if aZ == 0 {
		iH = jY
		goto ay
	}
	z5 = m.G26
	if aZ == z5 {
		goto bo
	}
	z6 = m.G14
	if aZ == z6 {
		goto bo
	}
	z7 = m.G5
	if aZ != z7 {
		goto ep
	}
bo:
	z8 = m.G26
	cf = base.B2i32(aZ == z8)
eq:
	j1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < j1 {
		goto bp
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j2
	if j2 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z9 = m.G9
	Aa = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[76])))
	if j3 == z9 {
		goto er
	}
	Ab = m.G10
	if j3 != Ab {
		goto es
	}
er:
	Ac = Fn8675(m, l1, j4)
	a = m.M
	aB = Ac
et:
	fC = 503
	j5 = 0
	if aB != 0 {
		goto eu
	}
	fD = fC
	fE = j5
bq:
	fF = 0
	iJ = fD
	iK = fF
	iL = fE
	iM = fF
	iN = fF
br:
	xc = 0
	xd = xc
	xe = iJ
	xf = iK
	xg = iL
	xh = iM
	xi = iN
	xj = xc
ev:
	au = 0
	L = au
	z = au
	A = b
	B = au
	C = xd
	N = xe
	O = I
	P = xf
	Q = k
	R = xg
	S = xh
	T = xi
	U = xj
	V = l
	W = au
	D = au
	X = au
	Y = au
	Z = au
	aa = au
	ab = au
	ac = au
	ad = au
	ae = au
	af = au
	ag = au
	ah = au
	ai = au
	aj = au
	ak = aA
	goto b
dX:
	y9 = m.G26
	if aw == y9 {
		goto bs
	}
	za = m.G14
	if aw == za {
		goto bs
	}
	zb = m.G5
	if aw != zb {
		goto ew
	}
bs:
	zc = m.G26
	jn = base.B2i32(aw == zc)
	goto be
ew:
	jf = 0
	jg = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if jf <= jg {
		jn = jg
		goto be
	}
	eg = 0
	jh = aw
	ji = eg
	jj = jf
	jk = eg
	jl = eg
	jm = eg
	goto dY
d1:
	if 1073741823 < eh {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eh + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	jq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jq {
		l = aw
		goto ax
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jr
	if jr != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ey:
	zg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	l = zg
	goto ax
d3:
	zl = m.Env.PyObject_GetItem(m, l1, jt)
	a = m.M
	an = zl
	goto d4
bt:
	am = 0
	L = am
	z = am
	A = b
	B = am
	C = xk
	N = 499
	O = I
	P = xl
	Q = k
	R = xm
	S = xn
	T = xo
	U = xp
	V = l
	W = am
	D = am
	X = am
	Y = am
	Z = am
	aa = am
	ab = am
	ac = am
	ad = am
	ae = am
	af = am
	ag = am
	ah = am
	ai = am
	aj = am
	ak = am
	goto b
bg:
	d9 = 0
	xk = d9
	xl = d9
	xm = d9
	xn = d9
	xo = fw
	xp = d9
	goto bt
bh:
	c1 = 1
	goto v
d5:
	jA = 0
	zz = m.Env.PyObject_RichCompare(m, an, ju, int32(2))
	a = m.M
	jB = Fn8622(m, zz)
	a = m.M
	if jA <= jB {
		c1 = jB
		goto v
	}
	ei = 0
	xk = an
	xl = ei
	xm = jA
	xn = ei
	xo = ei
	xp = ei
	goto bt
d7:
	if fy == 0 {
		goto ez
	}
	if cZ&64 != 0 {
		goto eA
	}
	jy = 28
eB:
	jz = an + jy
eC:
	zy = *(*int32)(unsafe.Add(a, uint32(jz)))
	c0 = zy
	goto w
d8:
	zv = *(*int32)(unsafe.Add(a, uint32(an)+28))
	zw = int32(*(*uint16)(unsafe.Add(a, uint32(zv))))
	c0 = zw
	goto w
d6:
	if fy == 0 {
		goto eD
	}
	if cZ&64 != 0 {
		goto eE
	}
	jx = 28
eF:
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(an+jx))))
	c0 = zs
	goto w
d9:
	jw = 20
	goto ea
eD:
	zt = *(*int32)(unsafe.Add(a, uint32(an)+28))
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(zt))))
	c0 = zu
	goto w
eE:
	jx = 20
	goto eF
ez:
	zx = *(*int32)(unsafe.Add(a, uint32(an)+28))
	jz = zx
	goto eC
eA:
	jy = 20
	goto eB
eb:
	jF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zD = m.G9
	zE = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[70])))
	if jF == zD {
		goto eG
	}
	zF = m.G10
	if jF != zF {
		goto eH
	}
eG:
	zG = Fn8675(m, l1, jG)
	a = m.M
	fA = zG
eI:
	if fA == 0 {
		goto bg
	}
	aA = fA
	goto bj
eH:
	zH = m.Env.PyObject_GetItem(m, l1, jG)
	a = m.M
	fA = zH
	goto eI
ed:
	zM = m.Env.PyObject_GetItem(m, l1, jI)
	a = m.M
	aX = zM
	goto ee
ay:
	iI = 0
	iJ = iH
	iK = iI
	iL = iI
	iM = iI
	iN = fw
	goto br
bu:
	iG = 0
	iJ = xa
	iK = iG
	iL = xb
	iM = iG
	iN = iG
	goto br
eu:
	Ae = m.G26
	if aB == Ae {
		goto bv
	}
	Af = m.G14
	if aB == Af {
		goto bv
	}
	Ag = m.G5
	if aB != Ag {
		goto eJ
	}
bv:
	Ah = m.G26
	j8 = base.B2i32(aB == Ah)
eK:
	ek = *(*int32)(unsafe.Add(a, uint32(aB)))
	if j8 != 0 {
		goto eL
	}
	if 1073741823 < ek {
		goto bw
	}
	j9 = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j9
	if j9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	Ai = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[77])))
	ka = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ka {
		kb = fG
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = ka + 1
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[77])))
	kb = Ak
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kb
az:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Al = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	Am = m.G27
	if Al != Am {
		goto eN
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ke <= 1073741823 {
		goto eO
	}
	aC = bT
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ao = m.G9
	Ap = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[78])))
	if ki == Ao {
		goto eP
	}
	Aq = m.G10
	if ki != Aq {
		goto eQ
	}
eP:
	Ar = Fn8675(m, l1, kj)
	a = m.M
	fH = Ar
eR:
	kk = 0
	if fH != 0 {
		goto eS
	}
	kn = 504
eT:
	fJ = 0
	wX = kn
	wY = kk
	wZ = fJ
	w0 = fJ
	w1 = fJ
eU:
	w2 = 0
	w3 = w2
	w4 = wX
	w5 = wY
	w6 = wZ
	w7 = w0
	w8 = w1
	w9 = w2
eV:
	az = 0
	L = az
	z = az
	A = b
	B = az
	C = w3
	N = w4
	O = I
	P = w5
	Q = k
	R = w6
	S = w7
	T = w8
	U = w9
	V = l
	W = az
	D = az
	X = az
	Y = az
	Z = az
	aa = az
	ab = az
	ac = az
	ad = az
	ae = az
	af = az
	ag = az
	ah = az
	ai = az
	aj = aC
	ak = aA
	goto b
ef:
	jK = 0
	jL = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if jL < jK {
		fD = jJ
		fE = jK
		goto bq
	}
	jM = jL
	goto eg
ei:
	zV = m.Env.PyObject_GetItem(m, l1, jQ)
	a = m.M
	aY = zV
	goto ej
ek:
	jS = 0
	jT = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if jT < jS {
		fD = jR
		fE = jS
		goto bq
	}
	fB = jT
	goto el
en:
	z4 = m.Env.PyObject_GetItem(m, l1, jX)
	a = m.M
	aZ = z4
	goto eo
ep:
	jZ = 0
	j0 = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if j0 < jZ {
		xa = jY
		xb = jZ
		goto bu
	}
	cf = j0
	goto eq
es:
	Ad = m.Env.PyObject_GetItem(m, l1, j4)
	a = m.M
	aB = Ad
	goto et
eJ:
	j6 = 0
	j7 = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if j6 <= j7 {
		j8 = j7
		goto eK
	}
	ej = 0
	xd = aB
	xe = fC
	xf = ej
	xg = ej
	xh = ej
	xi = ej
	xj = j6
	goto ev
eL:
	if 1073741823 < ek {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ek + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aB
	kc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kc {
		goto az
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kd
	if kd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto az
bx:
	kg = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < kg {
		aC = em
		goto aA
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = kh
	if kh != 0 {
		aC = em
		goto aA
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	aC = em
	goto aA
eO:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ke + 1
	An = *(*int32)(unsafe.Add(a, uint32(b)+172))
	el = An
	em = bT
	goto bx
eN:
	kf = m.Env.PyNumber_Long(m, bT)
	a = m.M
	if kf == 0 {
		xa = fC
		xb = j5
		goto bu
	}
	el = bT
	em = kf
	goto bx
eQ:
	As = m.Env.PyObject_GetItem(m, l1, kj)
	a = m.M
	fH = As
	goto eR
eX:
	Ay = m.G26
	if aP == Ay {
		goto by
	}
	Az = m.G14
	if aP == Az {
		goto by
	}
	AA = m.G5
	if aP != AA {
		goto eY
	}
by:
	AB = m.G26
	kq = base.B2i32(aP == AB)
eZ:
	en = *(*int32)(unsafe.Add(a, uint32(aP)))
	if kq != 0 {
		goto e0
	}
	if 1073741823 < en {
		goto bz
	}
	kr = en + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kr
	if kr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	AC = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[79])))
	ks = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < ks {
		a0 = fL
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = ks + 1
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[79])))
	a0 = AE
bA:
	AF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	AG = m.G27
	if AF != AG {
		goto e1
	}
	kv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kv {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = kv + 1
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
e3:
	kx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kx {
		goto bB
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ky
	if ky != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bB:
	e = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	AH = m.G9
	AI = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[80])))
	if kz == AH {
		goto e4
	}
	AJ = m.G10
	if kz != AJ {
		goto e5
	}
e4:
	AK = Fn8675(m, l1, kA)
	a = m.M
	aD = AK
e6:
	kB = 0
	if aD != 0 {
		goto e7
	}
	c2 = 0
	kE = c2
	kF = kB
	kG = c2
	kH = c2
	kI = c2
	kJ = c2
e8:
	aE = 0
	L = aE
	z = aE
	A = b
	B = aE
	C = kE
	N = 506
	O = I
	P = kF
	Q = k
	R = kG
	S = kH
	T = kI
	U = kJ
	V = l
	W = aE
	D = aE
	X = aE
	Y = aE
	Z = aE
	aa = aE
	ab = aE
	ac = aE
	ad = aE
	ae = aE
	af = aE
	ag = aE
	ah = aE
	ai = e
	aj = aC
	ak = aA
	goto b
eS:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = fH
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	At = m.G9
	Au = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[81])))
	if kl == At {
		goto e9
	}
	Av = m.G10
	if kl != Av {
		goto fa
	}
e9:
	Aw = Fn8675(m, l1, km)
	a = m.M
	aP = Aw
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	fI = 505
	if aP != 0 {
		goto eX
	}
	kn = fI
	goto eT
fa:
	Ax = m.Env.PyObject_GetItem(m, l1, km)
	a = m.M
	aP = Ax
	goto fb
eY:
	ko = 0
	kp = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if ko <= kp {
		kq = kp
		goto eZ
	}
	fK = 0
	wX = fI
	wY = fK
	wZ = ko
	w0 = fK
	w1 = fK
	goto eU
e0:
	if 1073741823 < en {
		eo = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = en + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kt = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kt {
		eo = cg
		goto aB
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ku
	if ku != 0 {
		eo = cg
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	eo = cg
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a0 = eo
	goto bA
e1:
	kw = m.Env.PyNumber_Long(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kw
	if kw != 0 {
		goto e3
	}
	ep = 0
	w3 = a0
	w4 = fI
	w5 = kk
	w6 = ep
	w7 = ep
	w8 = ep
	w9 = ep
	goto eV
e5:
	AL = m.Env.PyObject_GetItem(m, l1, kA)
	a = m.M
	aD = AL
	goto e6
bC:
	er = *(*int32)(unsafe.Add(a, uint32(aD)))
	if kK != 0 {
		goto fc
	}
	if 1073741823 < er {
		goto bD
	}
	kL = er + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kL
	if kL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bD:
	AQ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[72])))
	kM = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < kM {
		kN = fM
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = kM + 1
	AR = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[72])))
	kN = AS
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kN
aC:
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	AT = m.G9
	AU = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[82])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if kQ == AT {
		goto fe
	}
	AV = m.G10
	if kQ != AV {
		goto ff
	}
fe:
	AW = Fn8675(m, l1, kR)
	a = m.M
	h = AW
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if h != 0 {
		goto fh
	}
	K = 0
	L = K
	z = K
	A = b
	B = K
	C = K
	N = 507
	O = I
	P = kB
	Q = k
	R = K
	S = K
	T = K
	U = K
	V = l
	W = K
	D = K
	X = K
	Y = K
	Z = K
	aa = K
	ab = K
	ac = K
	ad = K
	ae = K
	af = K
	ag = K
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
e7:
	AM = m.G26
	if aD == AM {
		goto bE
	}
	AN = m.G14
	if aD == AN {
		goto bE
	}
	AO = m.G5
	if aD != AO {
		goto fi
	}
bE:
	AP = m.G26
	kK = base.B2i32(aD == AP)
	goto bC
fi:
	kC = 0
	kD = m.Env.PyObject_IsTrue(m, aD)
	a = m.M
	if kC <= kD {
		kK = kD
		goto bC
	}
	eq = 0
	kE = aD
	kF = eq
	kG = kC
	kH = eq
	kI = eq
	kJ = eq
	goto e8
fc:
	if 1073741823 < er {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = er + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	kO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kO {
		goto aC
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kP
	if kP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto aC
ff:
	AX = m.Env.PyObject_GetItem(m, l1, kR)
	a = m.M
	h = AX
	goto fg
fh:
	kS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kS
	AY = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[83])))
	if h == kT {
		goto bF
	}
	kU = m.Env.PyUnicode_Contains(m, kT, h)
	a = m.M
	if 0 <= kU {
		goto fk
	}
	al = 0
	L = al
	z = al
	A = b
	B = al
	C = al
	N = 508
	O = I
	P = kS
	Q = k
	R = al
	S = al
	T = al
	U = al
	V = l
	W = al
	D = al
	X = al
	Y = al
	Z = al
	aa = al
	ab = al
	ac = al
	ad = al
	ae = al
	af = al
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
aD:
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kY
	A1 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[84])))
	if h == kZ {
		goto bG
	}
	k0 = m.Env.PyUnicode_Contains(m, kZ, h)
	a = m.M
	if 0 <= k0 {
		goto fl
	}
	ao = 0
	L = ao
	z = ao
	A = b
	B = ao
	C = ao
	N = 510
	O = I
	P = kY
	Q = k
	R = ao
	S = ao
	T = ao
	U = ao
	V = l
	W = ao
	D = ao
	X = ao
	Y = ao
	Z = ao
	aa = ao
	ab = ao
	ac = ao
	ad = ao
	ae = ao
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(fO))) = kX + 1
	a2 = fO
	goto aD
bF:
	AZ = m.G26
	A0 = m.G14
	if fB != 0 {
		goto fm
	}
	es = AZ
fn:
	kW = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < kW {
		a2 = es
		goto aD
	}
	kX = kW
	fO = es
	goto bH
fk:
	if kU == 1 {
		goto bF
	}
	fN = m.G14
	kV = *(*int32)(unsafe.Add(a, uint32(fN)))
	if kV < 1073741824 {
		kX = kV
		fO = fN
		goto bH
	}
	a2 = fN
	goto aD
fm:
	es = A0
	goto fn
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	A3 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[85])))
	if l == k8 {
		goto aF
	}
	A4 = m.G5
	if l == A4 {
		c7 = cf
		goto x
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A6 = m.G33
	if A5 != A6 {
		goto fo
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A7 != 1 {
		c7 = cf
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fR = c3 & 32
	k9 = int32(uint32(c3)>>2) & 7
	if k9 == 1 {
		goto fp
	}
	if k9 != 2 {
		goto fq
	}
	if fR == 0 {
		goto fr
	}
	if c3&64 != 0 {
		goto fs
	}
	la = 28
ft:
	A8 = int32(*(*uint16)(unsafe.Add(a, uint32(l+la))))
	c4 = A8
y:
	if c4 == 61 {
		goto aF
	}
	c7 = cf
x:
	Bv = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[86])))
	if h == lo {
		goto bI
	}
	fU = 0
	lp = m.Env.PyUnicode_Contains(m, lo, h)
	a = m.M
	if fU <= lp {
		goto fu
	}
	iA = 519
	iB = fU
bJ:
	iC = iA
	iD = iB
	iE = 0
bK:
	bv = 0
	wy = bv
	wz = bv
	wA = bv
	wB = iC
	wC = iD
	wD = bv
	wE = iE
	wF = bv
	wG = bv
	wH = bv
	wI = bv
fv:
	iF = 0
	wJ = wy
	wK = wz
	wL = wA
	wM = wB
	wN = wC
	wO = wD
	wP = wE
	wQ = wF
	wR = wG
	wS = wH
	wT = wI
	wU = iF
	wV = iF
	wW = iF
fw:
	d8 = 0
	L = d8
	z = wJ
	A = b
	B = wK
	C = wL
	N = wM
	O = I
	P = wN
	Q = k
	R = wO
	S = wP
	T = wQ
	U = wR
	V = l
	W = wS
	D = wT
	X = wU
	Y = wV
	Z = wW
	aa = d8
	ab = d8
	ac = d8
	ad = d8
	ae = a7
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
bL:
	*(*int32)(unsafe.Add(a, uint32(k7))) = k6 + 1
	A2 = *(*int32)(unsafe.Add(a, uint32(k5)))
	a7 = A2
	goto aE
fx:
	k3 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[87])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < k4 {
		a7 = fQ
		goto aE
	}
	k5 = k3 + 978988
	k6 = k4
	k7 = fQ
	goto bL
bG:
	k1 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[88])))
	k2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741824 <= k2 {
		a7 = fP
		goto aE
	}
	k5 = k1 + 978348
	k6 = k2
	k7 = fP
	goto bL
fl:
	if k0 != 1 {
		goto fx
	}
	goto bG
bM:
	iA = 512
	iB = wx
	goto bJ
aF:
	Bh = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[77])))
	if k != lg {
		goto fy
	}
	ch = 1
m:
	c7 = ch | cf
	goto x
fo:
	le = 0
	Bg = m.Env.PyObject_RichCompare(m, l, k8, int32(2))
	a = m.M
	lf = Fn8622(m, Bg)
	a = m.M
	if lf < le {
		wx = le
		goto bM
	}
	if lf == 0 {
		c7 = cf
		goto x
	}
	goto aF
fq:
	if fR == 0 {
		goto fz
	}
	if c3&64 != 0 {
		goto fA
	}
	lc = 28
fB:
	ld = l + lc
fC:
	Bf = *(*int32)(unsafe.Add(a, uint32(ld)))
	c4 = Bf
	goto y
fr:
	Bc = *(*int32)(unsafe.Add(a, uint32(l)+28))
	Bd = int32(*(*uint16)(unsafe.Add(a, uint32(Bc))))
	c4 = Bd
	goto y
fp:
	if fR == 0 {
		goto fD
	}
	if c3&64 != 0 {
		goto fE
	}
	lb = 28
fF:
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+lb))))
	c4 = A9
	goto y
fs:
	la = 20
	goto ft
fD:
	Ba = *(*int32)(unsafe.Add(a, uint32(l)+28))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(Ba))))
	c4 = Bb
	goto y
fE:
	lb = 20
	goto fF
fz:
	Be = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ld = Be
	goto fC
fA:
	lc = 20
	goto fB
fy:
	fS = 0
	Bi = m.G5
	if k == Bi {
		ch = fS
		goto m
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Bk = m.G33
	if Bj != Bk {
		goto fG
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if Bl != 1 {
		ch = fS
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fT = c5 & 32
	lh = int32(uint32(c5)>>2) & 7
	if lh == 1 {
		goto fH
	}
	if lh != 2 {
		goto fI
	}
	if fT == 0 {
		goto fJ
	}
	if c5&64 != 0 {
		goto fK
	}
	li = 28
fL:
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(k+li))))
	c6 = Bm
z:
	if c6 != 48 {
		ch = fS
		goto m
	}
	ch = 1
	goto m
fG:
	lm = 0
	Bu = m.Env.PyObject_RichCompare(m, k, lg, int32(2))
	a = m.M
	ln = Fn8622(m, Bu)
	a = m.M
	if ln < lm {
		wx = lm
		goto bM
	}
	ch = ln
	goto m
fI:
	if fT == 0 {
		goto fM
	}
	if c5&64 != 0 {
		goto fN
	}
	lk = 28
fO:
	ll = k + lk
fP:
	Bt = *(*int32)(unsafe.Add(a, uint32(ll)))
	c6 = Bt
	goto z
fJ:
	Bq = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Br = int32(*(*uint16)(unsafe.Add(a, uint32(Bq))))
	c6 = Br
	goto z
fH:
	if fT == 0 {
		goto fQ
	}
	if c5&64 != 0 {
		goto fR
	}
	lj = 28
fS:
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(k+lj))))
	c6 = Bn
	goto z
fK:
	li = 20
	goto fL
fQ:
	Bo = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(Bo))))
	c6 = Bp
	goto z
fR:
	lj = 20
	goto fS
fM:
	Bs = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ll = Bs
	goto fP
fN:
	lk = 20
	goto fO
bN:
	aM = 0
	L = aM
	z = aM
	A = b
	B = aM
	C = aM
	N = wu
	O = I
	P = wv
	Q = k
	R = aM
	S = ww
	T = aM
	U = aM
	V = l
	W = aM
	D = aM
	X = aM
	Y = aM
	Z = aM
	aa = aM
	ab = aM
	ac = aM
	ad = ap
	ae = a7
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
bO:
	bi = 0
	L = bi
	z = wl
	A = b
	B = wm
	C = wn
	N = wo
	O = I
	P = wp
	Q = k
	R = wq
	S = wr
	T = ws
	U = wt
	V = l
	W = bi
	D = bi
	X = bi
	Y = bi
	Z = bi
	aa = bi
	ab = bi
	ac = bi
	ad = b3
	ae = a7
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
bP:
	wl = wd
	wm = 0
	wn = we
	wo = wf
	wp = wg
	wq = wh
	wr = wi
	ws = wj
	wt = wk
	goto bO
bQ:
	iz = 0
	wd = iz
	we = iz
	wf = v8
	wg = v9
	wh = wa
	wi = wb
	wj = wc
	wk = iz
	goto bP
c:
	iy = 0
	v8 = bg
	v9 = iy
	wa = iy
	wb = bh
	wc = iy
	goto bQ
bR:
	El = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[89])))
	if x == eJ {
		dE = eJ
		goto aG
	}
	Em = m.G5
	if x == Em {
		goto aH
	}
	En = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Eo = m.G33
	if En != Eo {
		goto fT
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Ep != 1 {
		goto aH
	}
	dC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	g2 = dC & 32
	pB = int32(uint32(dC)>>2) & 7
	if pB == 1 {
		goto fU
	}
	if pB != 2 {
		goto fV
	}
	if g2 == 0 {
		goto fW
	}
	if dC&64 != 0 {
		goto fX
	}
	pC = 28
fY:
	Eq = int32(*(*uint16)(unsafe.Add(a, uint32(x+pC))))
	dD = Eq
A:
	if dD == 37 {
		dE = eJ
		goto aG
	}
aH:
	ED = m.G26
	if aF == ED {
		goto bS
	}
	EE = m.G14
	if aF == EE {
		goto bS
	}
	EF = m.G5
	if aF != EF {
		goto fZ
	}
bS:
	EG = m.G26
	pN = base.B2i32(aF == EG)
f0:
	if pN == 0 {
		goto f1
	}
	EH = m.G5
	if aQ != EH {
		eK = aQ
		goto f2
	}
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[90])))
	eK = EJ
f2:
	pO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < pO {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = pO + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = eK
	g4 = 546
	g5 = 0
	ct = Fn8632(m, aW, i)
	a = m.M
	if ct != 0 {
		goto f4
	}
	g6 = 0
	pP = g4
	pQ = g6
	pR = g5
	pS = g6
	pT = g6
f5:
	g7 = 0
	vR = g7
	vS = g7
	vT = pP
	vU = pQ
	vV = pR
	vW = pS
	vX = pT
	vY = g7
f6:
	vZ = vR
	v0 = 0
	v1 = vS
	v2 = vT
	v3 = vU
	v4 = vV
	v5 = vW
	v6 = vX
	v7 = vY
f7:
	fp = 0
	L = i
	z = vZ
	A = c
	B = v0
	C = v1
	N = v2
	O = f
	P = v3
	Q = aU
	R = v4
	S = v5
	T = v6
	U = v7
	V = d
	W = fp
	D = fp
	X = fp
	Y = fp
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
n:
	oH = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[91])))
	gO = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[92])))
	DH = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	dx = m.Env.X_PyDict_GetItem_KnownHash(m, DG, gO, DH)
	a = m.M
	if dx == 0 {
		goto f8
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < oI {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = oI + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dx
	bo = dx
ga:
	DL = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[93])))
	DM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(DM)+72))
	if oM == 0 {
		goto gb
	}
	DN = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, l0, oL)
	a = m.M
	b4 = DN
gc:
	oN = 524
	oO = 0
	if b4 != 0 {
		goto gd
	}
	gQ = 0
	v8 = oN
	v9 = gQ
	wa = oO
	wb = gQ
	wc = gQ
	goto bQ
j:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	if bn != 0 {
		goto ge
	}
	oE = 0
	wu = 522
	wv = oE
	ww = oE
	goto bN
bT:
	dw = 0
	wy = dw
	wz = dw
	wA = dw
	wB = 529
	wC = oA
	wD = oB
	wE = oC
	wF = oD
	wG = dw
	wH = dw
	wI = e
	goto fv
bU:
	gN = 0
	oA = fU
	oB = gN
	oC = gN
	oD = gN
	goto bT
B:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f9
	ma = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[91])))
	ga = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[94])))
	Cl = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	df = m.Env.X_PyDict_GetItem_KnownHash(m, Ck, ga, Cl)
	a = m.M
	if df == f9 {
		goto gf
	}
	mb = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mb {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = mb + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	bj = df
gh:
	Cp = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[93])))
	Cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(Cq)+72))
	if mf == 0 {
		goto gi
	}
	Cr = m.T0[mf].(func(*base.Module, int32, int32) int32)(m, l0, me)
	a = m.M
	bV = Cr
gj:
	mg = 534
	mh = 0
	if bV != 0 {
		goto gk
	}
	gc = 0
	on = mg
	oo = gc
	op = mh
	oq = gc
	or = gc
gl:
	gD = 0
	os = gD
	ot = gD
	ou = on
	ov = oo
	ow = op
	ox = oq
	oy = or
	oz = gD
gm:
	gE = os
	gF = 0
	gG = ot
	gH = ou
	gI = ov
	gJ = ow
	gK = ox
	gL = oy
	gM = oz
bV:
	eD = 0
	wJ = gE
	wK = gF
	wL = gG
	wM = gH
	wN = gI
	wO = gJ
	wP = gK
	wQ = gL
	wR = gM
	wS = eD
	wT = eD
	wU = eD
	wV = eD
	wW = aJ
	goto fw
bW:
	l5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l5 {
		goto bX
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l6
	if l6 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bX:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l7 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < l7 {
		de = f8
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = l7 + 1
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	de = Cj
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = de
	l8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < l8 {
		goto B
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = l9
	if l9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	goto B
gp:
	l4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l4 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l4 + 1
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	goto bW
bY:
	f7 = 0
	oA = f7
	oB = l3
	oC = f7
	oD = f7
	goto bT
o:
	lX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lX {
		goto bZ
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lY
	if lY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bZ:
	if dd == 0 {
		goto gp
	}
	eu = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	if eu == 0 {
		goto bU
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	Cg = m.G27
	if Cf == Cg {
		l2 = eu
		goto gr
	}
	lZ = 0
	Ch = Fn8682(m, b+168)
	a = m.M
	if Ch < lZ {
		l3 = lZ
		goto bY
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+168))
	l2 = Ci
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l2
	goto bW
C:
	dd = base.B2i32(0 < et)
	goto o
aI:
	if dc == 0 {
		dd = fY
		goto o
	}
	if da&2 != 0 {
		goto gs
	}
	lW = dc
gt:
	et = lW
	goto C
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	goto B
p:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	if bU != 0 {
		f6 = bU
		goto aJ
	}
	iC = 531
	iD = 0
	iE = fX
	goto bK
gu:
	lU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if lQ != 0 {
		goto gv
	}
	lV = lU
gw:
	Ce = m.Env.PyLong_FromLong(m, lV+1)
	a = m.M
	bU = Ce
	goto p
gx:
	Cc = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = Cc - Cd
	goto aI
gy:
	lS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if lA != 0 {
		goto gz
	}
	lT = lS
gA:
	Cb = m.Env.PyLong_FromLong(m, lT+-2)
	a = m.M
	bn = Cb
	goto j
gB:
	BV = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[83])))
	if h == lC {
		goto b0
	}
	fX = 0
	lD = m.Env.PyUnicode_Contains(m, lC, h)
	a = m.M
	if fX <= lD {
		goto gC
	}
	iC = 530
	iD = 0
	iE = fX
	goto bK
bI:
	ap = m.Env.PyNumber_Negative(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	if ap != 0 {
		goto gD
	}
	iA = 520
	iB = 0
	goto bJ
fu:
	if lp != 1 {
		goto gB
	}
	goto bI
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Bw = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[89])))
	if h == lq {
		goto aK
	}
	Bx = m.G5
	if h != Bx {
		goto gE
	}
	b3 = ap
	goto n
aK:
	ly = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	BK = m.G27
	BL = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[95])))
	if ly != BK {
		goto gF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if fW&1 == 0 {
		goto gG
	}
	BM = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	bn = BM
	goto j
gE:
	By = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Bz = m.G33
	if By != Bz {
		goto gH
	}
	BA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if BA == 1 {
		goto gI
	}
	b3 = ap
	goto n
gH:
	lw = 0
	BJ = m.Env.PyObject_RichCompare(m, h, lq, int32(2))
	a = m.M
	lx = Fn8622(m, BJ)
	a = m.M
	if lw <= lx {
		goto gJ
	}
	wu = 521
	wv = lw
	ww = 0
	goto bN
gI:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fV = c8 & 32
	lr = int32(uint32(c8)>>2) & 7
	if lr == 1 {
		goto gK
	}
	if lr != 2 {
		goto gL
	}
	if fV == 0 {
		goto gM
	}
	if c8&64 != 0 {
		goto gN
	}
	ls = 28
gO:
	BB = int32(*(*uint16)(unsafe.Add(a, uint32(h+ls))))
	c9 = BB
D:
	if c9 == 37 {
		goto aK
	}
	b3 = ap
	goto n
gL:
	if fV == 0 {
		goto gP
	}
	if c8&64 != 0 {
		goto gQ
	}
	lu = 28
gR:
	lv = h + lu
gS:
	BI = *(*int32)(unsafe.Add(a, uint32(lv)))
	c9 = BI
	goto D
gM:
	BF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(BF))))
	c9 = BG
	goto D
gK:
	if fV == 0 {
		goto gT
	}
	if c8&64 != 0 {
		goto gU
	}
	lt = 28
gV:
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(h+lt))))
	c9 = BC
	goto D
gN:
	ls = 20
	goto gO
gT:
	BD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(BD))))
	c9 = BE
	goto D
gU:
	lt = 20
	goto gV
gP:
	BH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	lv = BH
	goto gS
gQ:
	lu = 20
	goto gR
gJ:
	if lx != 0 {
		goto aK
	}
	b3 = ap
	goto n
gF:
	BS = m.G25
	if ly != BS {
		goto gW
	}
	I6 = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	BT = m.Env.PyFloat_FromDouble(m, base.F64_add(I6, float64(-2)))
	a = m.M
	bn = BT
	goto j
gG:
	lA = fW & 2
	lB = int32(uint32(fW) >> 3)
	if lB == 1 {
		goto gy
	}
	if lB != 2 {
		goto gX
	}
	IU = int64(*(*uint32)(unsafe.Add(a, uint32(ap)+16)))
	IV = int64(*(*uint32)(unsafe.Add(a, uint32(ap)+12)))
	yA = IU<<30 | IV
	if lA != 0 {
		goto gY
	}
	yB = yA
gZ:
	BN = m.Env.PyLong_FromLongLong(m, yB+-2)
	a = m.M
	bn = BN
	goto j
gX:
	BO = m.G27
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+48))
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+4))
	BR = m.T0[BQ].(func(*base.Module, int32, int32) int32)(m, ap, lz)
	a = m.M
	bn = BR
	goto j
gY:
	yB = 0 - yA
	goto gZ
gW:
	BU = m.Env.PyNumber_InPlaceSubtract(m, ap, lz)
	a = m.M
	bn = BU
	goto j
g0:
	lO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B1 = m.G27
	B2 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[96])))
	if lO != B1 {
		goto g1
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f5&1 == 0 {
		goto g2
	}
	lP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lP {
		f6 = ci
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = lP + 1
	f6 = ci
	goto aJ
b0:
	lE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lE {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lE + 1
g3:
	a3 = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	if a3 == 0 {
		goto bU
	}
	BW = m.G5
	if e == BW {
		goto b1
	}
	BX = m.G5
	if a3 == BX {
		goto b1
	}
	fY = 0
	if a3 == e {
		dd = fY
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if da != fZ {
		goto g4
	}
	db = int32(uint32(da) >> 3)
g5:
	if db == 0 {
		dd = fY
		goto o
	}
	if db == 1 {
		goto gx
	}
	lK = db<<2 + 8
	f1 = a3 + lK
	f2 = e + lK
	f3 = db
g6:
	BY = *(*int32)(unsafe.Add(a, uint32(f1)))
	BZ = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = BY - BZ
	if uint32(f3) < 2 {
		dc = f4
		goto aI
	}
	lL = -4
	if f4 == 0 {
		f1 = f1 + lL
		f2 = f2 + lL
		f3 = f3 + -1
		goto g6
	}
	dc = f4
	goto aI
gC:
	if lD != 1 {
		goto g0
	}
	goto b0
b1:
	lM = 0
	B0 = m.Env.PyObject_RichCompare(m, a3, e, int32(4))
	a = m.M
	lN = Fn8622(m, B0)
	a = m.M
	if lM <= lN {
		dd = lN
		goto o
	}
	l3 = lM
	goto bY
g4:
	lF = 3
	f0 = da & lF
	lG = fZ & lF
	if !(uint32(f0) <= uint32(lG)) {
		et = -1
		goto C
	}
	if !(uint32(lG) <= uint32(f0)) {
		et = 1
		goto C
	}
	lH = 3
	lI = int32(uint32(da) >> (uint(lH) % 32))
	lJ = (lI - int32(uint32(fZ)>>(uint(lH)%32))) * (1 - f0)
	if lJ != 0 {
		et = lJ
		goto C
	}
	db = lI
	goto g5
g1:
	B8 = m.G25
	if lO != B8 {
		goto g7
	}
	I7 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	B9 = m.Env.PyFloat_FromDouble(m, base.F64_add(I7, float64(1)))
	a = m.M
	bU = B9
	goto p
g2:
	lQ = f5 & 2
	lR = int32(uint32(f5) >> 3)
	if lR == 1 {
		goto gu
	}
	if lR != 2 {
		goto g8
	}
	IW = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	IX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	yC = IW<<30 | IX
	if lQ != 0 {
		goto g9
	}
	yD = yC
ha:
	B3 = m.Env.PyLong_FromLongLong(m, yD+1)
	a = m.M
	bU = B3
	goto p
g8:
	B4 = m.G27
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)+48))
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	B7 = m.T0[B6].(func(*base.Module, int32, int32) int32)(m, e, ci)
	a = m.M
	bU = B7
	goto p
g9:
	yD = 0 - yC
	goto ha
g7:
	Ca = m.Env.PyNumber_Add(m, e, ci)
	a = m.M
	bU = Ca
	goto p
gz:
	lT = 0 - lS
	goto gA
gv:
	lV = 0 - lU
	goto gw
gs:
	lW = 0 - dc
	goto gt
e:
	gC = 0
	on = b1
	oo = gC
	op = gC
	oq = b2
	or = gC
	goto gl
gf:
	mc = m.Env.PyErr_Occurred(m)
	a = m.M
	if mc == 0 {
		goto b2
	}
	Cm = m.G20
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	Co = m.Env.PyErr_GivenExceptionMatches(m, mc, Cn)
	a = m.M
	if Co != 0 {
		goto hb
	}
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = md
	b1 = 533
	b2 = md
	goto e
b2:
	gb = Fn8511(m, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gb
	if gb != 0 {
		bj = gb
		goto gh
	}
	b1 = 533
	b2 = 0
	goto e
hb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
gi:
	Cs = m.Env.PyObject_GetAttr(m, l0, me)
	a = m.M
	bV = Cs
	goto gj
gk:
	Ct = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[97])))
	Cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(Cu)+72))
	if mj == 0 {
		goto hc
	}
	Cv = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, l0, mi)
	a = m.M
	cj = Cv
hd:
	if cj != 0 {
		goto he
	}
	ck = 0
	gE = ck
	gF = bV
	gG = ck
	gH = mg
	gI = ck
	gJ = mh
	gK = ck
	gL = ck
	gM = ck
	goto bV
hc:
	Cw = m.Env.PyObject_GetAttr(m, l0, mi)
	a = m.M
	cj = Cw
	goto hd
he:
	Cx = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	Cy = m.G32
	if Cx == Cy {
		goto hf
	}
	dg = bj
	mo = b + 128 | 4
	mp = -2147483645
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Cz
	CA = Fn8501(m, dg, mo, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = CA
	ew = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ew == 0 {
		goto aL
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < mq {
		goto aL
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = mr
	if mr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ms = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ms {
		goto b3
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = mt
	if mt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
b3:
	mu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mu {
		goto b4
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mv
	if mv != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b4:
	mw = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mw {
		goto b5
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mx
	if mx != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
b5:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	bW = 533
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a4 == dh {
		b1 = bW
		b2 = dh
		goto e
	}
	my = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	CB = m.G13
	if my == CB {
		goto hh
	}
	CC = m.G11
	if my != CC {
		goto hi
	}
	mz = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if mz != 3 {
		dj = mz
		goto b6
	}
	mA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	di = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mB {
		ge = mA
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = mB + 1
	CD = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ge = CD
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = di
	ex = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < mC {
		mD = ge
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = mC + 1
	CE = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	mD = CE
hk:
	gf = *(*int32)(unsafe.Add(a, uint32(mD)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(gf)))
	if mE <= 1073741823 {
		mL = mE
		mM = ex
		mN = di
		gi = gf
		goto b7
	}
	dl = ex
	dm = di
	dn = gf
b8:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mO = *(*int32)(unsafe.Add(a, uint32(gj)))
	if mO <= 1073741823 {
		goto hl
	}
	dr = b + 172
	bk = dl
	bl = dm
	ax = dn
E:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(dr))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	CV = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[98])))
	if h == m5 {
		goto b9
	}
	m6 = m.Env.PyUnicode_Contains(m, m5, h)
	a = m.M
	if 0 <= m6 {
		goto hm
	}
	gv = 536
ca:
	bX = 0
	nB = bX
	nC = b
	nD = bX
	nE = bX
	nF = gv
	nG = I
	nH = bX
	nI = k
	nJ = bX
	nK = eA
	nL = bX
	nM = bX
	nN = l
	nO = aJ
	nP = bk
	nQ = bl
	nR = ax
	nS = a7
	nT = a2
	nU = h
	nV = a1
	nW = e
	nX = aC
	nY = aA
hn:
	co = 0
	L = co
	z = nB
	A = nC
	B = nD
	C = nE
	N = nF
	O = nG
	P = nH
	Q = nI
	R = nJ
	S = nK
	T = nL
	U = nM
	V = nN
	W = co
	D = co
	X = co
	Y = co
	Z = nO
	aa = co
	ab = nP
	ac = nQ
	ad = nR
	ae = nS
	af = nT
	ag = nU
	ah = nV
	ai = nW
	aj = nX
	ak = nY
	goto b
hf:
	gd = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	ev = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < mk {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = mk + 1
ho:
	ml = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ml {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = ml + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ev
	mm = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mm {
		goto cb
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mn
	if mn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cb:
	dg = ev
	mo = b + 128
	mp = 4
	goto hg
aM:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ok = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < ok {
		goto cc
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = ol
	if ol != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cc:
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = om
	DB = Fn8514(m)
	a = m.M
	if DB != 0 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gy
	DC = m.G1
	DD = m.G34
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	DF = m.Env.PyErr_Format(m, DE, DC+55203, b+112)
	a = m.M
hq:
	dv = 0
	os = gA
	ot = dv
	ou = bW
	ov = dv
	ow = dv
	ox = om
	oy = dv
	oz = dv
	goto gm
cd:
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
	dr = m1
	bk = m2
	bl = m3
	ax = m4
	goto E
hl:
	mY = mO + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = mY
	mZ = b + 172
	if mY != 0 {
		dr = mZ
		bk = dl
		bl = dm
		ax = dn
		goto E
	}
	m0 = gj
	m1 = mZ
	m2 = dl
	m3 = dm
	m4 = dn
	goto cd
hi:
	mP = m.Env.PyObject_GetIter(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mP
	if mP == 0 {
		b1 = bW
		b2 = dh
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mQ {
		goto ce
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = mR
	if mR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
ce:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	CM = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(CM)+112))
	do = m.T0[ez].(func(*base.Module, int32) int32)(m, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	CN = m.G1
	if do != 0 {
		goto hr
	}
	gy = CN + 29034
	gz = 0
	gA = mS
	goto aM
b7:
	*(*int32)(unsafe.Add(a, uint32(gi))) = mL + 1
	dl = mM
	dm = mN
	dn = gi
	goto b8
hs:
	dk = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	mI = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mI {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = mI + 1
ht:
	ey = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	mJ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < mJ {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = mJ + 1
hu:
	gh = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	mK = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741824 <= mK {
		dl = ey
		dm = dk
		dn = gh
		goto b8
	}
	mL = mK
	mM = ey
	mN = dk
	gi = gh
	goto b7
b6:
	if dj < 4 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	CF = m.G1
	CG = m.G34
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	CI = m.Env.PyErr_Format(m, CH, CF+106052, b+80)
	a = m.M
	b1 = bW
	b2 = dh
	goto e
hh:
	mF = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if mF == 3 {
		goto hs
	}
	dj = mF
	goto b6
hv:
	gg = 0
	if dj < gg {
		b1 = bW
		b2 = gg
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	mG = m.G1
	if dj == 1 {
		goto hw
	}
	mH = 29034
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mG + mH
	CJ = m.G34
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	CL = m.Env.PyErr_Format(m, CK, mG+55203, b+96)
	a = m.M
	b1 = bW
	b2 = gg
	goto e
hw:
	mH = 106588
	goto hx
hr:
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cl = m.T0[ez].(func(*base.Module, int32) int32)(m, CP)
	a = m.M
	if cl == 0 {
		gy = CO + 106588
		gz = 1
		gA = 0
		goto aM
	}
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dp = m.T0[ez].(func(*base.Module, int32) int32)(m, CR)
	a = m.M
	if dp == 0 {
		gy = CQ + 29034
		gz = 2
		gA = cl
		goto aM
	}
	mU = 0
	CS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	CT = m.T0[ez].(func(*base.Module, int32) int32)(m, CS)
	a = m.M
	CU = Fn8509(m, CT, 3)
	a = m.M
	if !(mU <= CU) {
		dq = 0
		gE = cl
		gF = dp
		gG = dq
		gH = bW
		gI = dq
		gJ = mU
		gK = dq
		gL = dq
		gM = dq
		goto bV
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mV = *(*int32)(unsafe.Add(a, uint32(gl)))
	if !(mV <= 1073741823) {
		dr = b + 164
		bk = cl
		bl = do
		ax = dp
		goto E
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = mW
	mX = b + 164
	if mW == 0 {
		m0 = gl
		m1 = mX
		m2 = cl
		m3 = do
		m4 = dp
		goto cd
	}
	dr = mX
	bk = cl
	bl = do
	ax = dp
	goto E
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Dl = m.G26
	if bZ == Dl {
		goto cf
	}
	Dm = m.G14
	if bZ == Dm {
		goto cf
	}
	Dn = m.G5
	if bZ != Dn {
		goto hy
	}
cf:
	Do = m.G26
	n7 = base.B2i32(bZ == Do)
hz:
	if n7 == 0 {
		goto hA
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Dp = m.G27
	Dq = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[96])))
	if n8 != Dp {
		goto hB
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if gw&1 == 0 {
		goto hC
	}
	Dr = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	b0 = Dr
q:
	if b0 != 0 {
		of = b0
		goto cg
	}
hD:
	gx = 0
	og = 540
	oh = gx
	oi = gx
	oj = gx
hE:
	a9 = 0
	L = a9
	z = a9
	A = b
	B = a9
	C = a9
	N = og
	O = I
	P = oh
	Q = k
	R = a9
	S = oi
	T = oj
	U = a9
	V = l
	W = a9
	D = a9
	X = a9
	Y = a9
	Z = aJ
	aa = bZ
	ab = bk
	ac = bl
	ad = ax
	ae = a7
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
hF:
	nZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nZ {
		goto ch
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = n0
	if n0 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ch:
	n1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < n1 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = n1 + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bY
	n2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < n2 {
		goto f
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = n3
	if n3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto f
ci:
	eC = 0
	nB = eC
	nC = b
	nD = nw
	nE = eC
	nF = nx
	nG = I
	nH = ny
	nI = k
	nJ = eC
	nK = nz
	nL = nA
	nM = eC
	nN = l
	nO = aJ
	nP = bk
	nQ = bl
	nR = ax
	nS = a7
	nT = a2
	nU = h
	nV = a1
	nW = e
	nX = aC
	nY = aA
	goto hn
hH:
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[99])))
	bY = Fn8683(m, cn, Dk)
	a = m.M
	if bY != 0 {
		goto hF
	}
	nv = 0
	nw = cn
	nx = ns
	ny = nv
	nz = eA
	nA = nv
	goto ci
hI:
	if 1073741823 < eB {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eB + 1
hJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ay
	nt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nt {
		goto f
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nu
	if nu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
hK:
	CZ = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[100])))
	C0 = m.G5
	if bm == C0 {
		goto F
	}
	C1 = m.G14
	if ax == bm {
		ay = C1
		a8 = 0
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	C2 = m.G25
	if m8 != C2 {
		goto hL
	}
	cY = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if 15 < uint32(gm) {
		goto hM
	}
	m9 = 1
	C3 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	C4 = m.G26
	if base.F64_gt(cY, base.F64_convert_i32_s(C3*(m9-gm&3))) != 0 {
		ay = C4
		a8 = m9
		goto d
	}
aN:
	Di = m.G14
	ay = Di
	a8 = 0
d:
	eB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if a8 != 0 {
		goto hI
	}
	if 1073741823 < eB {
		goto cj
	}
	nr = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nr
	if nr != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cj:
	ns = 538
	cn = Fn8643(m, ax, aJ)
	a = m.M
	if cn != 0 {
		goto hH
	}
	gv = ns
	goto ca
b9:
	CW = m.G26
	m7 = *(*int32)(unsafe.Add(a, uint32(CW)))
	if 1073741823 < m7 {
		goto hN
	}
	CX = m.G26
	*(*int32)(unsafe.Add(a, uint32(CX))) = m7 + 1
hN:
	CY = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = CY
	goto f
hm:
	if m6 != 1 {
		goto hK
	}
	goto b9
aO:
	nn = m.G26
	gu = base.B2i32(aS == nn)
	if aS == nn {
		ay = aS
		a8 = gu
		goto d
	}
	Dg = m.G14
	if aS == Dg {
		ay = aS
		a8 = gu
		goto d
	}
	Dh = m.G5
	if aS == Dh {
		ay = aS
		a8 = gu
		goto d
	}
	no = 0
	np = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if no <= np {
		ay = aS
		a8 = np
		goto d
	}
	nq = 0
	nw = aS
	nx = 537
	ny = nq
	nz = nq
	nA = no
	goto ci
F:
	nm = m.Env.PyObject_RichCompare(m, ax, bm, int32(4))
	a = m.M
	if nm != 0 {
		aS = nm
		goto aO
	}
	gv = 537
	goto ca
hL:
	C8 = m.G27
	if m8 != C8 {
		goto F
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if ds != gn {
		goto hO
	}
	dt = int32(uint32(ds) >> 3)
hP:
	if dt == 0 {
		goto aP
	}
	if dt == 1 {
		goto hQ
	}
	nh = dt<<2 + 8
	gq = ax + nh
	gr = bm + nh
	gs = dt
hR:
	Da = *(*int32)(unsafe.Add(a, uint32(gq)))
	Db = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Da - Db
	if uint32(gs) < 2 {
		du = gt
		goto ck
	}
	ni = -4
	if gt == 0 {
		gq = gq + ni
		gr = gr + ni
		gs = gs + -1
		goto hR
	}
	du = gt
ck:
	if du == 0 {
		goto aP
	}
	if ds&2 != 0 {
		goto hS
	}
	nj = du
hT:
	nk = nj
hU:
	De = m.G26
	if 0 < nk {
		cm = De
		goto cl
	}
aP:
	Df = m.G14
	cm = Df
cl:
	nl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nl {
		aS = cm
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = nl + 1
	aS = cm
	goto aO
hM:
	if uint64(base.I64_reinterpret_f64(cY)<<1) < 18437736874454810624 {
		goto hV
	}
	C5 = m.G26
	if base.F64_gt(cY, float64(0)) == 0 {
		goto aN
	}
	ay = C5
	a8 = 1
	goto d
hV:
	na = gm & 3
	if base.F64_ge(cY, float64(0)) == 0 {
		goto hW
	}
	nb = 1
	C6 = m.G26
	if uint32(nb) < uint32(na) {
		ay = C6
		a8 = nb
		goto d
	}
	if base.F64_lt(cY, float64(1.073741824e+09)) != 0 {
		goto aN
	}
	goto F
hW:
	if na == 0 {
		goto aN
	}
	C7 = m.G26
	if base.F64_gt(cY, float64(-1.073741824e+09)) == 0 {
		goto F
	}
	ay = C7
	a8 = 1
	goto d
hO:
	nc = 3
	gp = ds & nc
	nd = gn & nc
	if uint32(nd) < uint32(gp) {
		goto aP
	}
	C9 = m.G26
	if uint32(gp) < uint32(nd) {
		cm = C9
		goto cl
	}
	ne = 3
	nf = int32(uint32(ds) >> (uint(ne) % 32))
	ng = (nf - int32(uint32(gn)>>(uint(ne)%32))) * (1 - gp)
	if ng != 0 {
		nk = ng
		goto hU
	}
	dt = nf
	goto hP
hQ:
	Dc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Dd = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	du = Dc - Dd
	goto ck
hS:
	nj = 0 - du
	goto hT
hy:
	n4 = 0
	n5 = m.Env.PyObject_IsTrue(m, bZ)
	a = m.M
	if n4 <= n5 {
		n7 = n5
		goto hz
	}
	n6 = 0
	og = 540
	oh = n6
	oi = n4
	oj = n6
	goto hE
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	i = of
	c = b
	f = I
	aU = k
	d = l
	a5 = aJ
	aF = bZ
	aV = bk
	aG = bl
	aW = ax
	aQ = a7
	aK = a2
	x = h
	y = a1
	a6 = e
	aR = aC
	aL = aA
	goto bR
hX:
	od = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if oa != 0 {
		goto hY
	}
	oe = od
hZ:
	DA = m.Env.PyLong_FromLong(m, oe+-1)
	a = m.M
	b0 = DA
	goto q
hA:
	oc = m.Env.PyNumber_Negative(m, ax)
	a = m.M
	if oc == 0 {
		goto hD
	}
	of = oc
	goto cg
hB:
	Dx = m.G25
	if n8 != Dx {
		goto h0
	}
	I8 = *(*float64)(unsafe.Add(a, uint32(aJ)+8))
	Dy = m.Env.PyFloat_FromDouble(m, base.F64_add(I8, float64(-1)))
	a = m.M
	b0 = Dy
	goto q
hC:
	oa = gw & 2
	ob = int32(uint32(gw) >> 3)
	if ob == 1 {
		goto hX
	}
	if ob != 2 {
		goto h1
	}
	IY = int64(*(*uint32)(unsafe.Add(a, uint32(aJ)+16)))
	IZ = int64(*(*uint32)(unsafe.Add(a, uint32(aJ)+12)))
	yE = IY<<30 | IZ
	if oa != 0 {
		goto h2
	}
	yF = yE
h3:
	Ds = m.Env.PyLong_FromLongLong(m, yF+-1)
	a = m.M
	b0 = Ds
	goto q
h1:
	Dt = m.G27
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+48))
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+4))
	Dw = m.T0[Dv].(func(*base.Module, int32, int32) int32)(m, aJ, n9)
	a = m.M
	b0 = Dw
	goto q
h2:
	yF = 0 - yE
	goto h3
h0:
	Dz = m.Env.PyNumber_Subtract(m, aJ, n9)
	a = m.M
	b0 = Dz
	goto q
hY:
	oe = 0 - od
	goto hZ
ge:
	oF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < oF {
		goto cm
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oG
	if oG != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	b3 = bn
	goto n
f8:
	oJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if oJ == 0 {
		goto cn
	}
	DI = m.G20
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	DK = m.Env.PyErr_GivenExceptionMatches(m, oJ, DJ)
	a = m.M
	if DK != 0 {
		goto h4
	}
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oK
	bg = 523
	bh = oK
	goto c
cn:
	gP = Fn8511(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gP
	if gP != 0 {
		bo = gP
		goto ga
	}
	bg = 523
	bh = 0
	goto c
h4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cn
gb:
	DO = m.Env.PyObject_GetAttr(m, l0, oL)
	a = m.M
	b4 = DO
	goto gc
gd:
	DP = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[97])))
	DQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(DQ)+72))
	if oQ == 0 {
		goto h5
	}
	DR = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, l0, oP)
	a = m.M
	cp = DR
h6:
	if cp != 0 {
		goto h7
	}
	dy = 0
	wd = b4
	we = dy
	wf = oN
	wg = dy
	wh = oO
	wi = dy
	wj = dy
	wk = dy
	goto bP
h5:
	DS = m.Env.PyObject_GetAttr(m, l0, oP)
	a = m.M
	cp = DS
	goto h6
h7:
	DT = m.G14
	DU = m.G26
	if jM != 0 {
		goto h8
	}
	eE = DT
h9:
	oR = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < oR {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = oR + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eE
	DV = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	DW = m.G32
	if DV == DW {
		goto ib
	}
	oW = -2147483644
	dz = bo
	cq = 0
	oX = b + 128 | 4
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	DX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = DX
	DY = Fn8501(m, dz, oX, oW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = DY
	if cq == 0 {
		goto aQ
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < oY {
		goto aQ
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = oZ
	if oZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aQ:
	o0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < o0 {
		goto co
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = o1
	if o1 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
co:
	o2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < o2 {
		goto cp
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = o3
	if o3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cp:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	o4 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < o4 {
		goto cq
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = o5
	if o5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cq:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eG
	o6 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < o6 {
		goto cr
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = o7
	if o7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cr:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o8
	bp = 523
	bd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bd == o8 {
		bg = bp
		bh = eG
		goto c
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	DZ = m.G13
	if o9 == DZ {
		goto id
	}
	D0 = m.G11
	if o9 != D0 {
		goto ie
	}
	pa = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if pa != 2 {
		dA = pa
		goto cs
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < pc {
		pd = pb
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = pc + 1
	D1 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	pd = D1
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	gT = *(*int32)(unsafe.Add(a, uint32(pd)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < pe {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = pe + 1
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gT
	gW = eH
ct:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pk = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pk {
		goto cu
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = pl
	if pl != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eI = gW
aR:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g1
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g1
	Eh = m.G14
	py = *(*int32)(unsafe.Add(a, uint32(Eh)))
	if 1073741823 < py {
		goto ii
	}
	Ei = m.G14
	*(*int32)(unsafe.Add(a, uint32(Ei))) = py + 1
ii:
	pz = *(*int32)(unsafe.Add(a, uint32(e)))
	Ej = m.G14
	if 1073741823 < pz {
		pA = Ej
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = pz + 1
	Ek = m.G14
	pA = Ek
ij:
	i = e
	c = b
	f = I
	aU = k
	d = l
	a5 = g1
	aF = pA
	aV = Eg
	aG = eI
	aW = b3
	aQ = a7
	aK = a2
	x = h
	y = a1
	a6 = e
	aR = aC
	aL = aA
	goto bR
h8:
	eE = DU
	goto h9
ib:
	eF = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	oS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < oS {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = oS + 1
ik:
	oT = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < oT {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = oT + 1
il:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eF
	oU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oU {
		goto cv
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oV
	if oV != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cv:
	oW = 5
	dz = eF
	cq = gR
	oX = b + 128
	goto ic
ie:
	aT = m.Env.PyObject_GetIter(m, bd)
	a = m.M
	if aT == 0 {
		bg = bp
		bh = eG
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pm = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pm {
		goto cw
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pn
	if pn != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cw:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gZ
	D9 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(D9)+112))
	cr = m.T0[g0].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	if cr == gZ {
		pp = gZ
		goto im
	}
	po = m.T0[g0].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = po
	if po != 0 {
		goto in
	}
	pp = 1
im:
	pq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pq {
		goto cx
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = pr
	if pr != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cx:
	ps = 0
	Ea = Fn8514(m)
	a = m.M
	if Ea != 0 {
		bg = bp
		bh = ps
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pp
	pt = m.G1
	if cr != 0 {
		goto io
	}
	pu = 29034
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pt + pu
	Eb = m.G34
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)))
	Ed = m.Env.PyErr_Format(m, Ec, pt+55203, b+64)
	a = m.M
	bg = bp
	bh = ps
	goto c
iq:
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	pi = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pi {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = pi + 1
ir:
	gV = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gV
	pj = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < pj {
		gW = dB
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = pj + 1
	gW = dB
	goto ct
cs:
	if dA < 3 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	D2 = m.G1
	D3 = m.G34
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	D5 = m.Env.PyErr_Format(m, D4, D2+106052, b+32)
	a = m.M
	bg = bp
	bh = eG
	goto c
id:
	pf = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if pf == 2 {
		goto iq
	}
	dA = pf
	goto cs
is:
	gU = 0
	if dA < gU {
		bg = bp
		bh = gU
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dA
	pg = m.G1
	if dA == 1 {
		goto it
	}
	ph = 29034
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pg + ph
	D6 = m.G34
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	D8 = m.Env.PyErr_Format(m, D7, pg+55203, b+48)
	a = m.M
	bg = bp
	bh = gU
	goto c
it:
	ph = 106588
	goto iu
in:
	pv = 0
	Ee = m.T0[g0].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	Ef = Fn8509(m, Ee, 2)
	a = m.M
	if pv <= Ef {
		goto iv
	}
	cs = 0
	wl = cs
	wm = aT
	wn = cs
	wo = bp
	wp = cs
	wq = pv
	wr = cs
	ws = cs
	wt = cs
	goto bO
io:
	pu = 106588
	goto ip
iv:
	pw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pw {
		eI = cr
		goto aR
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = px
	if px != 0 {
		eI = cr
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	eI = cr
	goto aR
g:
	p1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	EP = m.G27
	EQ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[96])))
	if p1 != EP {
		goto iw
	}
	ha = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ha&1 == 0 {
		goto ix
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < p2 {
		aN = cw
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = p2 + 1
	aN = cw
cy:
	hb = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	E0 = m.G33
	if hb != E0 {
		goto iy
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if p7 <= 1073741823 {
		goto iz
	}
	ba = aN
aS:
	qa = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Fd
	Fe = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Fe
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ba
	qb = 552
	Ff = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	qc = 2
	qd = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	cy = Fn8652(m, c+152, 3, Ff+qc, qd<<25>>31+int32(uint32(qd)>>(uint(qc)%32))&7)
	a = m.M
	if cy != 0 {
		goto iA
	}
	b6 = 0
	qq = b6
	qr = ba
	qs = b6
	qt = qb
	qu = b6
	qv = b6
	qw = b6
	qx = b6
	qy = b6
iB:
	hd = 0
	L = i
	z = qq
	A = c
	B = qr
	C = qs
	N = qt
	O = f
	P = qu
	Q = aU
	R = qv
	S = qw
	T = qx
	U = qy
	V = d
	W = hd
	D = hd
	X = hd
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
f1:
	EM = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[72])))
	p0 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < p0 {
		aH = g9
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = p0 + 1
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[72])))
	aH = EO
	goto g
f4:
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[102])))
	cu = m.Env.PyObject_Format(m, ct, EL)
	a = m.M
	if cu != 0 {
		goto iC
	}
	dF = 0
	vR = ct
	vS = dF
	vT = g4
	vU = dF
	vV = g5
	vW = dF
	vX = dF
	vY = dF
	goto f6
cz:
	g3 = 0
	pP = pL
	pQ = g3
	pR = g3
	pS = g3
	pT = pM
	goto f5
aG:
	pI = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pI {
		aH = dE
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = pI + 1
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[89])))
	aH = EC
	goto g
fT:
	pG = 0
	Ey = m.Env.PyObject_RichCompare(m, x, eJ, int32(2))
	a = m.M
	pH = Fn8622(m, Ey)
	a = m.M
	if pG <= pH {
		goto iD
	}
	pL = 543
	pM = pG
	goto cz
fV:
	if g2 == 0 {
		goto iE
	}
	if dC&64 != 0 {
		goto iF
	}
	pE = 28
iG:
	pF = x + pE
iH:
	Ex = *(*int32)(unsafe.Add(a, uint32(pF)))
	dD = Ex
	goto A
fW:
	Eu = *(*int32)(unsafe.Add(a, uint32(x)+28))
	Ev = int32(*(*uint16)(unsafe.Add(a, uint32(Eu))))
	dD = Ev
	goto A
fU:
	if g2 == 0 {
		goto iI
	}
	if dC&64 != 0 {
		goto iJ
	}
	pD = 28
iK:
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(x+pD))))
	dD = Er
	goto A
fX:
	pC = 20
	goto fY
iI:
	Es = *(*int32)(unsafe.Add(a, uint32(x)+28))
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(Es))))
	dD = Et
	goto A
iJ:
	pD = 20
	goto iK
iE:
	Ew = *(*int32)(unsafe.Add(a, uint32(x)+28))
	pF = Ew
	goto iH
iF:
	pE = 20
	goto iG
iD:
	if pH == 0 {
		goto aH
	}
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[89])))
	dE = EA
	goto aG
fZ:
	pJ = 0
	pK = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if pJ <= pK {
		pN = pK
		goto f0
	}
	pL = 545
	pM = pJ
	goto cz
iC:
	pU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < pU {
		goto cA
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pV
	if pV != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cA:
	eL = Fn8684(m, c+172, cu)
	a = m.M
	if eL == 0 {
		cv = 0
		vZ = cv
		v0 = cu
		v1 = cv
		v2 = g4
		v3 = cv
		v4 = g5
		v5 = cv
		v6 = cv
		v7 = cv
		goto f7
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	pW = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pW {
		goto cB
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = pX
	if pX != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	pY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pY {
		aH = eL
		goto g
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pZ
	if pZ != 0 {
		aH = eL
		goto g
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	aH = eL
	goto g
iL:
	qz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qz {
		goto cC
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qA
	if qA != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cC:
	Fg = m.G26
	if aG == Fg {
		goto cD
	}
	Fh = m.G14
	if aG == Fh {
		goto cD
	}
	Fi = m.G5
	if aG != Fi {
		goto iM
	}
cD:
	Fj = m.G26
	qD = base.B2i32(aG == Fj)
iN:
	if qD == 0 {
		goto iO
	}
	Fk = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[71])))
	qE = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < qE {
		aI = he
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = qE + 1
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[71])))
	aI = Fm
aT:
	dG = 558
	eO = 0
	qG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if qG == -1 {
		fn = dG
		fo = eO
		goto G
	}
	aq = m.Env.PyLong_FromSsize_t(m, qG)
	a = m.M
	if aq == 0 {
		fn = dG
		fo = eO
		goto G
	}
	Fn = m.G5
	if aq == Fn {
		goto iP
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fp = m.G27
	if Fo != Fp {
		goto aU
	}
	qH = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if 15 < uint32(qH) {
		goto iQ
	}
	qI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(qI) {
		goto cE
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	qJ = Fq * (1 - qI&3)
	if qJ != 0 {
		goto iR
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qK {
		ar = aq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = qK + 1
	ar = aq
h:
	if ar != 0 {
		goto iS
	}
	eP = 0
	fe = aq
	ff = dG
	fg = eP
	fh = eO
	fi = eP
	fj = eP
	fk = eP
aV:
	iq = fe
	ir = 0
	is = ff
	it = fg
	iu = fh
	iv = fi
	iw = fj
	ix = fk
cF:
	vL = 0
	L = i
	z = vL
	A = c
	B = iq
	C = ir
	N = is
	O = f
	P = it
	Q = aU
	R = iu
	S = iv
	T = iw
	U = ix
	V = d
	W = aI
	D = vL
	X = w
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
cG:
	qq = qi
	qr = 0
	qs = qj
	qt = qk
	qu = ql
	qv = qm
	qw = qn
	qx = qo
	qy = qp
	goto iB
r:
	if cx != 0 {
		aN = cx
		goto cy
	}
	b5 = 0
	qi = b5
	qj = b5
	qk = 552
	ql = b5
	qm = b5
	qn = b5
	qo = b5
	qp = b5
	goto cG
iT:
	p5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if p3 != 0 {
		goto iU
	}
	p6 = p5
iV:
	EZ = m.Env.PyLong_FromLong(m, p6+1)
	a = m.M
	cx = EZ
	goto r
iw:
	EW = m.G25
	if p1 != EW {
		goto iW
	}
	I9 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	EX = m.Env.PyFloat_FromDouble(m, base.F64_add(I9, float64(1)))
	a = m.M
	cx = EX
	goto r
ix:
	p3 = ha & 2
	p4 = int32(uint32(ha) >> 3)
	if p4 == 1 {
		goto iT
	}
	if p4 != 2 {
		goto iX
	}
	I0 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	I1 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	yG = I0<<30 | I1
	if p3 != 0 {
		goto iY
	}
	yH = yG
iZ:
	ER = m.Env.PyLong_FromLongLong(m, yH+1)
	a = m.M
	cx = ER
	goto r
iX:
	ES = m.G27
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+48))
	EU = *(*int32)(unsafe.Add(a, uint32(ET)))
	EV = m.T0[EU].(func(*base.Module, int32, int32) int32)(m, i, cw)
	a = m.M
	cx = EV
	goto r
iY:
	yH = 0 - yG
	goto iZ
iW:
	EY = m.Env.PyNumber_Add(m, i, cw)
	a = m.M
	cx = EY
	goto r
iU:
	p6 = 0 - p5
	goto iV
cH:
	cz = 0
	qi = qg
	qj = cz
	qk = qh
	ql = cz
	qm = cz
	qn = cz
	qo = cz
	qp = cz
	goto cG
cI:
	if 1073741823 < hc {
		ba = eN
		goto aS
	}
	p9 = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = p9
	if p9 != 0 {
		ba = eN
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ba = eN
	goto aS
iy:
	E1 = m.G27
	if hb != E1 {
		goto i0
	}
	E2 = m.G27
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+44))
	E4 = m.T0[E3].(func(*base.Module, int32) int32)(m, aN)
	a = m.M
	eM = E4
cJ:
	if eM != 0 {
		goto i1
	}
	qg = aN
	qh = 552
	goto cH
iz:
	p8 = p7 + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = p8
	eN = aN
	hc = p8
	goto cI
i0:
	E5 = m.G25
	if hb == E5 {
		E6 = m.G25
		E7 = *(*int32)(unsafe.Add(a, uint32(E6)+44))
		E8 = m.T0[E7].(func(*base.Module, int32) int32)(m, aN)
		a = m.M
		eM = E8
		goto cJ
	}
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[103])))
	Fb = m.Env.PyObject_Format(m, aN, Fa)
	a = m.M
	eM = Fb
	goto cJ
i1:
	Fc = *(*int32)(unsafe.Add(a, uint32(aN)))
	eN = eM
	hc = Fc
	goto cI
iA:
	qe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qe {
		goto cK
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qf
	if qf != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cK:
	w = m.Env.PyObject_Format(m, aV, cy)
	a = m.M
	if w != 0 {
		goto iL
	}
	qg = cy
	qh = qb
	goto cH
iM:
	qB = 0
	qC = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if qB <= qC {
		qD = qC
		goto iN
	}
	be = 0
	L = i
	z = be
	A = c
	B = be
	C = be
	N = 557
	O = f
	P = be
	Q = aU
	R = be
	S = be
	T = qB
	U = be
	V = d
	W = be
	D = be
	X = w
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
iO:
	qF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qF {
		aI = aL
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = qF + 1
	aI = aL
	goto aT
a:
	vQ = 0
	L = i
	z = n
	A = c
	B = vQ
	C = o
	N = p
	O = f
	P = q
	Q = aU
	R = r
	S = s
	T = t
	U = u
	V = d
	W = aI
	D = vQ
	X = w
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
G:
	cX = 0
	n = cX
	o = cX
	p = fn
	q = cX
	r = fo
	s = cX
	t = cX
	u = cX
	goto a
iP:
	Fx = m.G5
	Fy = m.Env.PyNumber_Subtract(m, Fx, i)
	a = m.M
	ar = Fy
	goto h
aU:
	Fw = Fn8639(m, aq, i)
	a = m.M
	ar = Fw
	goto h
cE:
	Fu = m.G27
	qM = *(*int32)(unsafe.Add(a, uint32(Fu)+48))
	if qM == 0 {
		goto aU
	}
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	if qN == 0 {
		goto aU
	}
	Fv = m.T0[qN].(func(*base.Module, int32, int32) int32)(m, aq, i)
	a = m.M
	ar = Fv
	goto h
iQ:
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Ft&1 == 0 {
		goto cE
	}
	qL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qL {
		ar = aq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = qL + 1
	ar = aq
	goto h
iR:
	Fr = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Fs = m.Env.PyLong_FromSsize_t(m, Fr*(1-qH&3)-qJ)
	a = m.M
	ar = Fs
	goto h
cL:
	d7 = 0
	n = vN
	o = d7
	p = vO
	q = d7
	r = vP
	s = d7
	t = d7
	u = d7
	goto a
H:
	cW = 0
	n = cW
	o = cW
	p = fl
	q = cW
	r = cW
	s = cW
	t = fm
	u = cW
	goto a
cM:
	fl = vM
	fm = 0
	goto H
iS:
	qO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qO {
		goto cN
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = qP
	if qP != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cN:
	Fz = m.G5
	if ar != Fz {
		goto i2
	}
	b7 = 2147483647
aW:
	qW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qW {
		goto cO
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qX
	if qX != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cO:
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if b7 < eQ {
		goto i3
	}
	qY = eQ
i4:
	if b7 < 0 {
		goto i5
	}
	eR = qY
i6:
	if 0 < eR {
		goto i7
	}
	FE = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[103])))
	qZ = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741824 <= qZ {
		eS = hg
		goto aX
	}
	q4 = qZ
	hi = hg
i8:
	*(*int32)(unsafe.Add(a, uint32(hi))) = q4 + 1
	eS = hi
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eS
	dI = 559
	hj = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if q5 == -1 {
		fn = dI
		fo = hj
		goto G
	}
	as = m.Env.PyLong_FromSsize_t(m, q5)
	a = m.M
	if as == 0 {
		fn = dI
		fo = hj
		goto G
	}
	FG = m.G5
	if as == FG {
		goto i9
	}
	FH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	FI = m.G27
	if FH != FI {
		goto aY
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if 15 < uint32(q6) {
		goto ja
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(q7) {
		goto cP
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q8 = FJ * (1 - q7&3)
	if q8 != 0 {
		goto jb
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < q9 {
		at = as
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = q9 + 1
	at = as
i:
	if at == 0 {
		vN = as
		vO = dI
		vP = hj
		goto cL
	}
	rd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rd {
		goto cQ
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = re
	if re != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cQ:
	FS = m.G5
	if at != FS {
		goto jc
	}
	cC = 0
aZ:
	rl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < rl {
		goto cR
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = rm
	if rm != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cR:
	hl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	rn = hl + cC
	ro = 0
	if ro < rn {
		goto jd
	}
	rp = ro
je:
	if cC < 0 {
		goto jf
	}
	dK = cC
jg:
	if dK < hl {
		goto jh
	}
	FX = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[103])))
	rq = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741824 <= rq {
		eT = hm
		goto a0
	}
	rw = rq
	ho = hm
ji:
	*(*int32)(unsafe.Add(a, uint32(ho))) = rw + 1
	eT = ho
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eT
	FZ = m.G26
	if aK == FZ {
		goto jj
	}
	F0 = m.G14
	if aK != F0 {
		goto jk
	}
jj:
	F1 = m.G26
	rz = base.B2i32(aK == F1)
jl:
	if rz == 0 {
		goto I
	}
	rA = 561
	hp = 0
	rB = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F3 = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[77])))
	eU = Fn8686(m, rB+977888, F2, F3)
	a = m.M
	if eU == hp {
		fl = rA
		fm = hp
		goto H
	}
	rC = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	F4 = m.G33
	if rC == F4 {
		goto jm
	}
	rD = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(rC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = rD + 29308
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F5
	F6 = m.G16
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)))
	F8 = m.Env.PyErr_Format(m, F7, rD+28805, c+16)
	a = m.M
	vI = eU
	vJ = rA
	vK = hp
jn:
	fd = 0
	fe = vI
	ff = vJ
	fg = fd
	fh = fd
	fi = fd
	fj = vK
	fk = fd
	goto aV
i2:
	FA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(FA)+87)))
	if FB&1 == 0 {
		goto jo
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	qR = int32(uint32(qQ) >> 3)
	switch qR {
	case 0:
		b7 = qR
		goto aW
	case 1:
		goto jp
	default:
	}
	FC = m.Env.PyLong_AsSsize_t(m, ar)
	a = m.M
	cA = FC
J:
	if cA != -1 {
		b7 = cA
		goto aW
	}
jq:
	FD = m.Env.PyErr_Occurred(m)
	a = m.M
	if FD != 0 {
		vN = ar
		vO = dG
		vP = eO
		goto cL
	}
	b7 = -1
	goto aW
jo:
	dH = m.Env.PyNumber_Index(m, ar)
	a = m.M
	if dH == 0 {
		goto jq
	}
	hf = Fn8685(m, dH)
	a = m.M
	qU = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < qU {
		cA = hf
		goto J
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = qV
	if qV != 0 {
		cA = hf
		goto J
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	cA = hf
	goto J
jp:
	qS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if qQ&2 != 0 {
		goto jr
	}
	qT = qS
js:
	cA = qT
	goto J
jr:
	qT = 0 - qS
	goto js
i7:
	if eR != eQ {
		goto jt
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if q0 < 1073741824 {
		q4 = q0
		hi = w
		goto i8
	}
	eS = w
	goto aX
i3:
	qY = b7
	goto i4
i5:
	eR = eQ + b7
	goto i6
jt:
	hh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if hh&32 == 0 {
		goto ju
	}
	if hh&64 != 0 {
		goto jv
	}
	q1 = 28
jw:
	q2 = w + q1
jx:
	q3 = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(hh)>>2)&7, q2, eR)
	a = m.M
	if q3 != 0 {
		eS = q3
		goto aX
	}
	vM = dG
	goto cM
ju:
	FF = *(*int32)(unsafe.Add(a, uint32(w)+28))
	q2 = FF
	goto jx
jv:
	q1 = 20
	goto jw
i9:
	FQ = m.G5
	FR = m.Env.PyNumber_Subtract(m, FQ, i)
	a = m.M
	at = FR
	goto i
aY:
	FP = Fn8639(m, as, i)
	a = m.M
	at = FP
	goto i
cP:
	FN = m.G27
	rb = *(*int32)(unsafe.Add(a, uint32(FN)+48))
	if rb == 0 {
		goto aY
	}
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+4))
	if rc == 0 {
		goto aY
	}
	FO = m.T0[rc].(func(*base.Module, int32, int32) int32)(m, as, i)
	a = m.M
	at = FO
	goto i
ja:
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if FM&1 == 0 {
		goto cP
	}
	ra = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ra {
		at = as
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ra + 1
	at = as
	goto i
jb:
	FK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	FL = m.Env.PyLong_FromSsize_t(m, FK*(1-q6&3)-q8)
	a = m.M
	at = FL
	goto i
jc:
	FT = *(*int32)(unsafe.Add(a, uint32(at)+4))
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(FT)+87)))
	if FU&1 == 0 {
		goto jy
	}
	rf = *(*int32)(unsafe.Add(a, uint32(at)+8))
	rg = int32(uint32(rf) >> 3)
	switch rg {
	case 0:
		cC = rg
		goto aZ
	case 1:
		goto jz
	default:
	}
	FV = m.Env.PyLong_AsSsize_t(m, at)
	a = m.M
	cB = FV
K:
	if cB != -1 {
		cC = cB
		goto aZ
	}
jA:
	FW = m.Env.PyErr_Occurred(m)
	a = m.M
	if FW == 0 {
		goto jB
	}
	vI = at
	vJ = dI
	vK = 0
	goto jn
jy:
	dJ = m.Env.PyNumber_Index(m, at)
	a = m.M
	if dJ == 0 {
		goto jA
	}
	hk = Fn8685(m, dJ)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < rj {
		cB = hk
		goto K
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = rk
	if rk != 0 {
		cB = hk
		goto K
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	cB = hk
	goto K
jz:
	rh = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if rf&2 != 0 {
		goto jC
	}
	ri = rh
jD:
	cB = ri
	goto K
jC:
	ri = 0 - rh
	goto jD
jB:
	cC = -1
	goto aZ
jh:
	if dK != 0 {
		goto jE
	}
	rr = *(*int32)(unsafe.Add(a, uint32(w)))
	if rr < 1073741824 {
		rw = rr
		ho = w
		goto ji
	}
	eT = w
	goto a0
jd:
	rp = rn
	goto je
jf:
	dK = rp
	goto jg
jE:
	hn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	rs = int32(uint32(hn)>>2) & 7
	if hn&32 == 0 {
		goto jF
	}
	if hn&64 != 0 {
		goto jG
	}
	rt = 28
jH:
	ru = w + rt
jI:
	rv = m.Env.PyUnicode_FromKindAndData(m, rs, ru+rs*dK, hl-dK)
	a = m.M
	if rv == 0 {
		vM = dI
		goto cM
	}
	eT = rv
	goto a0
jF:
	FY = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ru = FY
	goto jI
jG:
	rt = 20
	goto jH
jk:
	rx = 0
	ry = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if rx <= ry {
		rz = ry
		goto jl
	}
	fl = 560
	fm = rx
	goto H
I:
	if fB != 0 {
		goto cS
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F9 = m.G26
	if dL == F9 {
		goto cT
	}
	Ga = m.G14
	if dL == Ga {
		goto cT
	}
	Gb = m.G5
	if dL != Gb {
		goto jJ
	}
cT:
	Gc = m.G26
	rI = base.B2i32(dL == Gc)
jK:
	if rI != 0 {
		goto cS
	}
	rJ = m.G1
	rK = rJ + 978164
	rL = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[72])))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	if rM < 1073741824 {
		rR = rL
		rS = rM
		rT = rK
		goto cU
	}
	hr = rK
cV:
	Gd = m.G26
	g = *(*int32)(unsafe.Add(a, uint32(hr)))
	if y == Gd {
		goto cW
	}
	Ge = m.G14
	if y == Ge {
		goto cW
	}
	Gf = m.G5
	if y != Gf {
		goto jL
	}
cW:
	Gg = m.G26
	rW = base.B2i32(y == Gg)
jM:
	if rW == 0 {
		goto L
	}
	rX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < rX {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = rX + 1
jN:
	eV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eV
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < rZ {
		r0 = eV
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = rZ + 1
	Gh = *(*int32)(unsafe.Add(a, uint32(c)+164))
	r0 = Gh
jO:
	r1 = m.Env.PyObject_Size(m, r0)
	a = m.M
	if r1 == -1 {
		io = rY
		goto a1
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+164))
	r2 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < r2 {
		goto cX
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = r3
	if r3 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
cX:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ht
	hu = m.Env.PyLong_FromSsize_t(m, r1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hu
	if hu == ht {
		io = ht
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = hu
	hv = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = Gi
	Gj = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = Gj
	r4 = c + 128 | 4
	Gk = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[105])))
	Gl = m.G41
	hw = *(*int32)(unsafe.Add(a, uint32(Gl)+4))
	if Gk != hw {
		goto jP
	}
	r5 = 24
jQ:
	Go = m.G41
	r6 = *(*int32)(unsafe.Add(a, uint32(Go+r5)))
	if r6 == 0 {
		goto cY
	}
	Gp = m.G41
	Gq = m.T0[r6].(func(*base.Module, int32, int32, int32, int32) int32)(m, Gp, r4, -2147483645, 0)
	a = m.M
	hx = Gq
jR:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = hx
	r7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = r7
	hy = *(*int32)(unsafe.Add(a, uint32(c)+164))
	r8 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < r8 {
		dM = hx
		goto jS
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = r9
	if r9 != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
jT:
	Gt = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dM = Gt
jS:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sa
	if dM == sa {
		io = r7
		goto a1
	}
	sb = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[106])))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[107])))
	if sc < 1 {
		goto cZ
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if Gu != 28 {
		goto cZ
	}
	sd = m.G1
	se = sc + -1
	*(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[107]))) = se
	b8 = *(*int32)(unsafe.Add(a, uint32(sd+977764+se<<2)+2016))
	*(*int32)(unsafe.Add(a, uint32(b8)+24)) = 0
	iR = 0
	*(*int64)(unsafe.Add(a, uint32(b8)+16)) = iR
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = iR
	*(*int64)(unsafe.Add(a, uint32(b8))) = iR
	Gv = m.Env.PyObject_Init(m, b8, eW)
	a = m.M
	m.Env.PyObject_GC_Track(m, b8)
	a = m.M
	bq = b8
jU:
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = f
	sj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < sj {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = sj + 1
jV:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = dM
	sk = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < sk {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = sk + 1
jW:
	Gx = m.G2
	dN = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[108])))
	Gz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[109])))
	GA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[110])))
	GB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[111])))
	GC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[112])))
	sl = Fn8688(m, Gy, Gx+4841, Gz, bq, GA, GB, GC)
	a = m.M
	if sl == 0 {
		dO = bq
		goto a2
	}
	sm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sm {
		goto c0
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sn
	if sn != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sl
	hz = *(*int32)(unsafe.Add(a, uint32(c)+172))
	so = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < so {
		goto c1
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = sp
	if sp != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
c1:
	sq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = sq
	GD = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = GD
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	sr = m.Env.PyObject_VectorcallMethod(m, GF, c+128, int32(-2147483646), sq)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ss {
		goto c2
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = st
	if st != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c2:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+164))
	su = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < su {
		goto c3
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = sv
	if sv != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
c3:
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sw
	if sr != 0 {
		goto jX
	}
	vB = 564
	vC = sw
jY:
	d6 = 0
	n = d6
	o = d6
	p = vB
	q = d6
	r = d6
	s = d6
	t = vC
	u = g
	goto a
jm:
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eU
	rE = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < rE {
		goto I
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = rF
	if rF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	goto I
cU:
	*(*int32)(unsafe.Add(a, uint32(rR))) = rS + 1
	hr = rT
	goto cV
cS:
	rN = m.G1
	rO = rN + 978216
	rP = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[114])))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < rQ {
		hr = rO
		goto cV
	}
	rR = rP
	rS = rQ
	rT = rO
	goto cU
jJ:
	rG = 0
	rH = m.Env.PyObject_IsTrue(m, dL)
	a = m.M
	if rG <= rH {
		rI = rH
		goto jK
	}
	fl = 562
	fm = rG
	goto H
c4:
	n = y
	o = 0
	p = vD
	q = vE
	r = vF
	s = vG
	t = vH
	u = g
	goto a
a1:
	ip = 0
	vD = 565
	vE = ip
	vF = io
	vG = ip
	vH = ip
	goto c4
jL:
	rU = 0
	rV = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if rU <= rV {
		rW = rV
		goto jM
	}
	vB = 563
	vC = rU
	goto jY
L:
	sG = 566
	sH = 0
	GG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = m.Env.PyNumber_Add(m, g, GG)
	a = m.M
	if cD != 0 {
		goto jZ
	}
	dP = 0
	n = dP
	o = dP
	p = sG
	q = dP
	r = sH
	s = dP
	t = dP
	u = g
	goto a
cY:
	Gr = m.G41
	Gs = m.Env.PyObject_VectorcallDict(m, Gr, r4, int32(-2147483645), int32(0))
	a = m.M
	hx = Gs
	goto jR
jP:
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+85)))
	if Gm&8 == 0 {
		goto cY
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(hw)+28))
	r5 = Gn
	goto jQ
jX:
	hB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = sr
	sE = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < sE {
		goto L
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = sF
	if sF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
	goto L
a2:
	sx = 564
	sy = m.G1
	Fn8515(m, sy+36212, sx, sy+1614)
	a = m.M
	sz = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < sz {
		goto c5
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = sA
	if sA != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eX
	sB = eX
	sC = eX
	sD = eX
j0:
	vD = sx
	vE = sB
	vF = 0
	vG = sC
	vH = sD
	goto c4
cZ:
	Gw = *(*int32)(unsafe.Add(a, uint32(eW)+152))
	sf = m.T0[Gw].(func(*base.Module, int32, int32) int32)(m, eW, 0)
	a = m.M
	if sf != 0 {
		bq = sf
		goto jU
	}
	sg = m.G5
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < sh {
		dO = sg
		goto a2
	}
	si = m.G5
	*(*int32)(unsafe.Add(a, uint32(si))) = sh + 1
	dO = si
	goto a2
c5:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eY
	sB = eY
	sC = eY
	sD = eY
	goto j0
jZ:
	sI = m.Env.PyNumber_Add(m, cD, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sI
	if sI == 0 {
		hC = 0
		fe = cD
		ff = sG
		fg = hC
		fh = sH
		fi = hC
		fj = hC
		fk = g
		goto aV
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sJ {
		goto c6
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sK
	if sK != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
c6:
	j = *(*int32)(unsafe.Add(a, uint32(c)+164))
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hD
	if c7 == hD {
		v = hD
		goto c7
	}
	sL = 570
	sM = m.Env.PyObject_Size(m, aI)
	a = m.M
	if sM == -1 {
		goto a3
	}
	hE = m.Env.PyLong_FromSsize_t(m, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hE
	if hE == 0 {
		goto a3
	}
	cE = Fn8677(m, aR, hE)
	a = m.M
	if cE == 0 {
		goto a3
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+164))
	sN = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < sN {
		goto c8
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = sO
	if sO != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
c8:
	sP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sP
	sQ = m.Env.PyObject_Size(m, j)
	a = m.M
	if sQ == -1 {
		goto a4
	}
	hG = m.Env.PyLong_FromSsize_t(m, sQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hG
	if hG == 0 {
		goto a4
	}
	F = Fn8677(m, cE, hG)
	a = m.M
	if F == 0 {
		goto a4
	}
	sR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sR {
		goto c9
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = sS
	if sS != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
c9:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+164))
	sT = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < sT {
		goto da
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = sU
	if sU != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	GH = m.G26
	if dQ == GH {
		goto db
	}
	GI = m.G14
	if dQ == GI {
		goto db
	}
	GJ = m.G5
	if dQ != GJ {
		goto j1
	}
db:
	GK = m.G26
	sX = base.B2i32(dQ == GK)
j2:
	if sX == 0 {
		goto j3
	}
	sY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	GL = m.G27
	GM = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[104])))
	if sY != GL {
		goto j4
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hJ&1 == 0 {
		goto j5
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < s0 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s0 + 1
j6:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = F
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[115])))
	bb = F
	s4 = GO
j7:
	hK = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if hK&1 == 0 {
		goto j8
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < s5 {
		aO = bb
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = s5 + 1
	aO = bb
dc:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+164))
	tb = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < tb {
		goto dd
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = tc
	if tc != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	td = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Hc = m.G27
	Hd = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[96])))
	if td != Hc {
		goto j9
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if hN&1 == 0 {
		goto ka
	}
	te = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < te {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = te + 1
kb:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = dS
kc:
	tj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < tj {
		goto de
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = tk
	if tk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
de:
	Hn = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	b9 = Hn
df:
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	tl = Fn8686(m, Ho+977908, Hp, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = tl
	tm = 573
	if tl != 0 {
		goto kd
	}
	hP = 0
	n = b9
	o = hP
	p = tm
	q = hP
	r = j
	s = hP
	t = F
	u = g
	goto a
a3:
	fc = 0
	n = fc
	o = 0
	p = sL
	q = fc
	r = j
	s = fc
	t = fc
	u = g
	goto a
a4:
	in = 0
	iq = cE
	ir = sP
	is = sL
	it = in
	iu = j
	iv = in
	iw = in
	ix = g
	goto cF
dg:
	fb = 0
	n = fb
	o = fb
	p = 574
	q = fb
	r = j
	s = fb
	t = F
	u = g
	goto a
c7:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Hv = m.G26
	if dT == Hv {
		goto dh
	}
	Hw = m.G14
	if dT == Hw {
		goto dh
	}
	Hx = m.G5
	if dT != Hx {
		goto ke
	}
dh:
	Hy = m.G26
	tw = base.B2i32(dT == Hy)
kf:
	if tw == 0 {
		goto M
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = e0
	tx = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < tx {
		dU = e0
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = tx + 1
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dU = Hz
kg:
	ty = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if ty != -1 {
		goto kh
	}
	e1 = 0
	n = e1
	o = e1
	p = 579
	q = e1
	r = j
	s = e1
	t = v
	u = g
	goto a
j1:
	sV = 0
	sW = m.Env.PyObject_IsTrue(m, dQ)
	a = m.M
	if sV <= sW {
		sX = sW
		goto j2
	}
	hI = 0
	n = hI
	o = sV
	p = 574
	q = hI
	r = j
	s = hI
	t = F
	u = g
	goto a
N:
	if dR == 0 {
		goto dg
	}
	aO = dR
	goto dc
ki:
	s9 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if s6 != 0 {
		goto kj
	}
	hL = s9
kk:
	ta = base.I32_div_s(hL, int32(4))
	Hb = m.Env.PyLong_FromLong(m, ta-base.B2i32(hL < ta<<2))
	a = m.M
	dR = Hb
	goto N
j3:
	s8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < s8 {
		b9 = F
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s8 + 1
	b9 = F
	goto df
kl:
	Ha = m.Env.PyNumber_FloorDivide(m, br, s3)
	a = m.M
	dR = Ha
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = br
	if br == 0 {
		goto dg
	}
	GX = *(*int32)(unsafe.Add(a, uint32(br)+4))
	GY = m.G27
	GZ = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[115])))
	if GX != GY {
		goto kl
	}
	bb = br
	s4 = s3
	goto j7
km:
	GT = m.G27
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+48))
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+8))
	GW = m.T0[GV].(func(*base.Module, int32, int32) int32)(m, sZ, F)
	a = m.M
	br = GW
	goto O
j4:
	GQ = m.G25
	if sY != GQ {
		goto kn
	}
	Ja = *(*float64)(unsafe.Add(a, uint32(F)+8))
	GR = m.Env.PyFloat_FromDouble(m, base.F64_mul(Ja, float64(3)))
	a = m.M
	br = GR
	goto O
j5:
	if hJ&-8 != 8 {
		goto km
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if hJ&2 != 0 {
		goto ko
	}
	s2 = s1
kp:
	GP = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(s2)*3)
	a = m.M
	br = GP
	goto O
ko:
	s2 = 0 - s1
	goto kp
kn:
	GS = m.Env.PyNumber_Multiply(m, sZ, F)
	a = m.M
	br = GS
	goto O
j8:
	s6 = hK & 2
	s7 = int32(uint32(hK) >> 3)
	if s7 == 1 {
		goto ki
	}
	if s7 != 2 {
		goto kq
	}
	I2 = int64(*(*uint32)(unsafe.Add(a, uint32(bb)+16)))
	I3 = int64(*(*uint32)(unsafe.Add(a, uint32(bb)+12)))
	yI = I2<<30 | I3
	if s6 != 0 {
		goto kr
	}
	iS = yI
ks:
	yJ = base.I64_div_s(iS, int64(4))
	G3 = m.Env.PyLong_FromLongLong(m, yJ-base.I64_extend_i32_u(base.B2i32(iS < yJ<<2)))
	a = m.M
	dR = G3
	goto N
kq:
	G4 = m.G27
	G6 = *(*int32)(unsafe.Add(a, uint32(G4)+48))
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)+116))
	G8 = m.T0[G7].(func(*base.Module, int32, int32) int32)(m, bb, s4)
	a = m.M
	dR = G8
	goto N
kr:
	iS = 0 - yI
	goto ks
kj:
	hL = 0 - s9
	goto kk
s:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cF
	if cF != 0 {
		goto kc
	}
	hO = 0
	iq = aO
	ir = hO
	is = 574
	it = hO
	iu = j
	iv = hO
	iw = F
	ix = g
	goto cF
kt:
	th = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if tf != 0 {
		goto ku
	}
	ti = th
kv:
	Hm = m.Env.PyLong_FromLong(m, ti+1)
	a = m.M
	cF = Hm
	goto s
j9:
	Hj = m.G25
	if td != Hj {
		goto kw
	}
	Jb = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	Hk = m.Env.PyFloat_FromDouble(m, base.F64_add(Jb, float64(1)))
	a = m.M
	cF = Hk
	goto s
ka:
	tf = hN & 2
	tg = int32(uint32(hN) >> 3)
	if tg == 1 {
		goto kt
	}
	if tg != 2 {
		goto kx
	}
	I4 = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+16)))
	I5 = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+12)))
	yK = I4<<30 | I5
	if tf != 0 {
		goto ky
	}
	yL = yK
kz:
	He = m.Env.PyLong_FromLongLong(m, yL+1)
	a = m.M
	cF = He
	goto s
kx:
	Hf = m.G27
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+48))
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)))
	Hi = m.T0[Hh].(func(*base.Module, int32, int32) int32)(m, aO, dS)
	a = m.M
	cF = Hi
	goto s
ky:
	yL = 0 - yK
	goto kz
kw:
	Hl = m.Env.PyNumber_Add(m, aO, dS)
	a = m.M
	cF = Hl
	goto s
ku:
	ti = 0 - th
	goto kv
kd:
	tn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tn {
		goto di
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = to
	if to != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
di:
	tp = *(*int32)(unsafe.Add(a, uint32(c)+164))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+4))
	Hq = m.G33
	if tq != Hq {
		tr = m.G1
		Hr = *(*int32)(unsafe.Add(a, uint32(tq)+12))
		*(*int32)(unsafe.Add(a, uint32(c))) = tr + 29308
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = Hr
		Hs = m.G16
		Ht = *(*int32)(unsafe.Add(a, uint32(Hs)))
		Hu = m.Env.PyErr_Format(m, Ht, tr+28805, c)
		a = m.M
		eZ = 0
		n = eZ
		o = eZ
		p = tm
		q = eZ
		r = j
		s = eZ
		t = F
		u = g
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = tp
	ts = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ts {
		goto dj
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = tt
	if tt != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	v = F
	goto c7
ke:
	tu = 0
	tv = m.Env.PyObject_IsTrue(m, dT)
	a = m.M
	if tu <= tv {
		tw = tv
		goto kf
	}
	hR = 0
	n = hR
	o = tu
	p = 578
	q = hR
	r = j
	s = hR
	t = v
	u = g
	goto a
k:
	im = 0
	n = im
	o = cU
	p = cV
	q = im
	r = j
	s = im
	t = v
	u = g
	goto a
M:
	cL = 0
	H5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = m.Env.PyNumber_Add(m, H5, j)
	a = m.M
	if E != 0 {
		goto kA
	}
	h6 = 0
	n = h6
	o = cL
	p = 587
	q = h6
	r = j
	s = h6
	t = v
	u = g
	goto a
kh:
	tz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < tz {
		goto dk
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = tA
	if tA != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
dk:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	tB = 3
	tC = base.I32_rem_s(ty+-1, tB)
	tD = tC>>31&tB + tC
	e3 = tD + 1
	if e3 < e2 {
		goto kB
	}
	tE = e2
kC:
	if tD < -1 {
		goto kD
	}
	e4 = tE
kE:
	if 0 < e4 {
		goto kF
	}
	HA = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[103])))
	tF = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741824 <= tF {
		hV = hS
		goto dl
	}
	hU = hS
	tK = tF
kG:
	*(*int32)(unsafe.Add(a, uint32(hU))) = tK + 1
	hV = hU
dl:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hV
kH:
	tL = m.Env.PyLong_FromSsize_t(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = tL
	e6 = 582
	e7 = 0
	if tL == e7 {
		cU = e7
		cV = e6
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cG
	hW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hW {
		hX = hW
		goto kI
	}
	tM = hW + 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tM
	hX = tM
kI:
	tN = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if tN == -1 {
		cU = e7
		cV = e6
		goto k
	}
	if 1073741823 < hX {
		goto dm
	}
	tO = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tO
	if tO != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dm:
	cH = m.Env.PyLong_FromSsize_t(m, tN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cH
	if cH == 0 {
		cU = e7
		cV = e6
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cH
	HC = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = HC
	tP = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = HD
	tQ = c + 128 | 4
	HE = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[105])))
	HF = m.G41
	hY = *(*int32)(unsafe.Add(a, uint32(HF)+4))
	if HE != hY {
		goto kJ
	}
	tR = 24
kK:
	HI = m.G41
	tS = *(*int32)(unsafe.Add(a, uint32(HI+tR)))
	if tS == 0 {
		goto dn
	}
	HJ = m.G41
	HK = m.T0[tS].(func(*base.Module, int32, int32, int32, int32) int32)(m, HJ, tQ, -2147483645, 0)
	a = m.M
	bc = HK
kL:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	tT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < tT {
		goto do
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = tU
	if tU != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
do:
	tV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < tW {
		goto dp
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = tX
	if tX != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dp:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = tY
	if bc == tY {
		cU = tV
		cV = e6
		goto k
	}
	tZ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[116])))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[117])))
	if t0 < 1 {
		goto dq
	}
	HN = *(*int32)(unsafe.Add(a, uint32(e8)+16))
	if HN != 20 {
		goto dq
	}
	t1 = m.G1
	t2 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[117]))) = t2
	cI = *(*int32)(unsafe.Add(a, uint32(t1+977764+t2<<2)+2052))
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = 0
	yM = 0
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = yM
	*(*int64)(unsafe.Add(a, uint32(cI))) = yM
	HO = m.Env.PyObject_Init(m, cI, e8)
	a = m.M
	m.Env.PyObject_GC_Track(m, cI)
	a = m.M
	bs = cI
kM:
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = f
	t7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t7 {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t7 + 1
kN:
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bc
	t8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < t8 {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = t8 + 1
kO:
	HQ = m.G2
	dV = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[108])))
	HS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[118])))
	HT = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[110])))
	HU = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[111])))
	HV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[112])))
	bf = Fn8688(m, HR, HQ+4842, HS, bs, HT, HU, HV)
	a = m.M
	if bf == 0 {
		dW = bs
		goto a5
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < t9 {
		goto dr
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ua
	if ua != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bf
	ub = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ub {
		goto ds
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = uc
	if uc != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ds:
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+60)))
	HX = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+60)) = uint8(HX)
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h0
	if HW == h0 {
		goto kP
	}
	HY = m.G1
	HZ = m.G34
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)))
	m.Env.PyErr_SetString(m, H0, HY+57644)
	a = m.M
	h1 = 0
	n = h1
	o = h0
	p = 580
	q = h1
	r = j
	s = h1
	t = v
	u = g
	goto a
kF:
	if e4 != e2 {
		goto kQ
	}
	tG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if tG < 1073741824 {
		hU = ca
		tK = tG
		goto kG
	}
	hV = ca
	goto dl
kB:
	tE = e3
	goto kC
kD:
	e4 = e2 + e3
	goto kE
kQ:
	hT = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if hT&32 == 0 {
		goto kR
	}
	if hT&64 != 0 {
		goto kS
	}
	tH = 28
kT:
	tI = ca + tH
kU:
	tJ = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(hT)>>2)&7, tI, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = tJ
	if tJ != 0 {
		goto kH
	}
	e5 = 0
	n = e5
	o = e5
	p = 580
	q = e5
	r = j
	s = e5
	t = v
	u = g
	goto a
kR:
	HB = *(*int32)(unsafe.Add(a, uint32(ca)+28))
	tI = HB
	goto kU
kS:
	tH = 20
	goto kT
dn:
	HL = m.G41
	HM = m.Env.PyObject_VectorcallDict(m, HL, tQ, int32(-2147483645), int32(0))
	a = m.M
	bc = HM
	goto kL
kJ:
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+85)))
	if HG&8 == 0 {
		goto dn
	}
	HH = *(*int32)(unsafe.Add(a, uint32(hY)+28))
	tR = HH
	goto kK
kP:
	H1 = m.G5
	H2 = Fn8531(m, bf, H1, c+128)
	a = m.M
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(bf)+60)) = uint8(dX)
	h3 = 580
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if cJ == dX {
		cU = dX
		cV = h3
		goto k
	}
	ug = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ug {
		goto dt
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = uh
	if uh != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dt:
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[72])))
	cK = m.Env.PyUnicode_Join(m, H4, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cK
	if cK != 0 {
		goto kV
	}
	ui = 0
	n = cJ
	o = dX
	p = h3
	q = ui
	r = j
	s = ui
	t = v
	u = g
	goto a
a5:
	h2 = 581
	ud = m.G1
	Fn8515(m, ud+36212, h2, ud+1614)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ue {
		goto du
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = uf
	if uf != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = e9
	n = bc
	o = e9
	p = h2
	q = e9
	r = j
	s = e9
	t = v
	u = g
	goto a
dq:
	HP = *(*int32)(unsafe.Add(a, uint32(e8)+152))
	t3 = m.T0[HP].(func(*base.Module, int32, int32) int32)(m, e8, 0)
	a = m.M
	if t3 != 0 {
		bs = t3
		goto kM
	}
	t4 = m.G5
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	if 1073741823 < t5 {
		dW = t4
		goto a5
	}
	t6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(t6))) = t5 + 1
	dW = t6
	goto a5
du:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = fa
	n = bc
	o = fa
	p = h2
	q = fa
	r = j
	s = fa
	t = v
	u = g
	goto a
kV:
	uj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < uj {
		goto dv
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = uk
	if uk != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
dv:
	ul = Fn8684(m, c+164, cK)
	a = m.M
	if ul == 0 {
		cU = dX
		cV = h3
		goto k
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	um = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < um {
		goto dw
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = un
	if un != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	uo = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < uo {
		goto dx
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = up
	if up != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
dx:
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ul
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 0
	uq = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < uq {
		goto M
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = ur
	if ur != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
	goto M
kA:
	us = 588
	ut = m.Env.PyObject_Size(m, aI)
	a = m.M
	if ut == -1 {
		d5 = cL
		goto t
	}
	cM = m.Env.PyLong_FromSsize_t(m, ut)
	a = m.M
	if cM == 0 {
		d5 = cL
		goto t
	}
	cN = Fn8677(m, aR, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cN
	if cN == 0 {
		vz = cM
		goto dy
	}
	uu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < uu {
		goto dz
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = uv
	if uv != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dz:
	uw = m.Env.PyObject_Size(m, E)
	a = m.M
	if uw == -1 {
		d5 = cL
		goto t
	}
	cO = m.Env.PyLong_FromSsize_t(m, uw)
	a = m.M
	if cO == 0 {
		d5 = cL
		goto t
	}
	ux = Fn8677(m, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ux
	if ux == 0 {
		vz = cO
		goto dy
	}
	uy = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < uy {
		goto dA
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = uz
	if uz != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dA:
	uA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = uA
	uB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < uB {
		goto dB
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = uC
	if uC != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dB:
	H6 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	G = Fn8678(m, aU, H6)
	a = m.M
	if G == 0 {
		d5 = uA
		goto t
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	uD = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < uD {
		goto dC
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = uE
	if uE != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
dC:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = h8
	H7 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[69])))
	if d == uF {
		goto a6
	}
	H8 = m.G5
	if d == H8 {
		goto kW
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ia = m.G33
	if H9 != Ia {
		goto kX
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Ib != 1 {
		goto dD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h9 = dY & 32
	uG = int32(uint32(dY)>>2) & 7
	if uG == 1 {
		goto kY
	}
	if uG != 2 {
		goto kZ
	}
	if h9 == 0 {
		goto k0
	}
	if dY&64 != 0 {
		goto k1
	}
	uH = 28
k2:
	Ic = int32(*(*uint16)(unsafe.Add(a, uint32(d+uH))))
	dZ = Ic
P:
	if dZ == 62 {
		goto a6
	}
dD:
	Is = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[119])))
	if d == uS {
		goto a7
	}
	It = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Iu = m.G33
	if It != Iu {
		goto k3
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Iv != 1 {
		goto k4
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ia = d0 & 32
	uT = int32(uint32(d0)>>2) & 7
	if uT == 1 {
		goto k5
	}
	if uT != 2 {
		goto k6
	}
	if ia == 0 {
		goto k7
	}
	if d0&64 != 0 {
		goto k8
	}
	uU = 28
k9:
	Iw = int32(*(*uint16)(unsafe.Add(a, uint32(d+uU))))
	d1 = Iw
Q:
	if d1 == 60 {
		uY = 1
		goto la
	}
k4:
	uY = 0
la:
	u1 = uY
lb:
	if u1 != 0 {
		goto a7
	}
	IF = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[120])))
	if d == u2 {
		goto a8
	}
	IG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IH = m.G33
	if IG != IH {
		goto lc
	}
	II = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if II != 1 {
		goto ld
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ib = d2 & 32
	u3 = int32(uint32(d2)>>2) & 7
	if u3 == 1 {
		goto le
	}
	if u3 != 2 {
		goto lf
	}
	if ib == 0 {
		goto lg
	}
	if d2&64 != 0 {
		goto lh
	}
	u4 = 28
li:
	IJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+u4))))
	d3 = IJ
R:
	if d3 == 94 {
		u8 = 1
		goto lj
	}
ld:
	u8 = 0
lj:
	vb = u8
lk:
	if vb != 0 {
		goto a8
	}
ll:
	cQ = Fn8632(m, aI, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cQ
	vc = 597
	ic = 0
	if cQ == ic {
		cS = ic
		cT = vc
		goto l
	}
	vd = Fn8632(m, cQ, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = vd
	if vd == 0 {
		cS = ic
		cT = vc
		goto l
	}
	ve = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ve {
		goto dE
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = vf
	if vf != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dE:
	vg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = vg
	IS = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = vg
	bw = i
	eb = c
	ec = IS
	cc = f
	bx = E
	by = aU
	bz = j
	bA = G
	bB = v
	bC = g
	bD = d
	bE = aI
	bF = w
	bG = aH
	bH = a5
	bI = aF
	bJ = aV
	bK = aG
	bL = aW
	bM = aQ
	bN = aK
	bO = x
	bP = y
	bQ = a6
	bR = aR
	bS = aL
	goto u
t:
	vA = 0
	n = vA
	o = d5
	p = us
	q = E
	r = j
	s = vA
	t = v
	u = g
	goto a
dy:
	n = vz
	o = cL
	p = us
	q = E
	r = j
	s = 0
	t = v
	u = g
	goto a
l:
	n = 0
	o = cS
	p = cT
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
a7:
	ij = Fn8632(m, aI, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ij
	vv = 592
	ik = 0
	if ij == ik {
		cS = ik
		cT = vv
		goto l
	}
	vw = Fn8632(m, ij, G)
	a = m.M
	if vw == 0 {
		cS = ik
		cT = vv
		goto l
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+164))
	vx = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < vx {
		goto dF
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = vy
	if vy != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	bw = i
	eb = c
	ec = vw
	cc = f
	bx = E
	by = aU
	bz = j
	bA = G
	bB = v
	bC = g
	bD = d
	bE = aI
	bF = w
	bG = aH
	bH = a5
	bI = aF
	bJ = aV
	bK = aG
	bL = aW
	bM = aQ
	bN = aK
	bO = x
	bP = y
	bQ = a6
	bR = aR
	bS = aL
	goto u
a8:
	id = m.Env.PyObject_Size(m, G)
	a = m.M
	if id != -1 {
		goto lm
	}
	vh = 0
	n = vh
	o = vh
	p = 594
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
kW:
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[119])))
	Io = m.G5
	if In == Io {
		goto a7
	}
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[120])))
	Ir = m.G5
	if Iq == Ir {
		goto a8
	}
	goto ll
a6:
	uN = 590
	cP = Fn8632(m, G, aI)
	a = m.M
	if cP == 0 {
		fe = h8
		ff = uN
		fg = E
		fh = j
		fi = G
		fj = v
		fk = g
		goto aV
	}
	uO = Fn8632(m, cP, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = uO
	if uO != 0 {
		goto ln
	}
	uP = 0
	L = i
	z = cP
	A = c
	B = h8
	C = uP
	N = uN
	O = f
	P = E
	Q = aU
	R = j
	S = G
	T = v
	U = g
	V = d
	W = aI
	D = uP
	X = w
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
kX:
	uL = 0
	Ik = m.Env.PyObject_RichCompare(m, d, uF, int32(2))
	a = m.M
	uM = Fn8622(m, Ik)
	a = m.M
	if uL <= uM {
		goto lo
	}
	n = 0
	o = uL
	p = 589
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
kZ:
	if h9 == 0 {
		goto lp
	}
	if dY&64 != 0 {
		goto lq
	}
	uJ = 28
lr:
	uK = d + uJ
ls:
	Ij = *(*int32)(unsafe.Add(a, uint32(uK)))
	dZ = Ij
	goto P
k0:
	Ig = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Ih = int32(*(*uint16)(unsafe.Add(a, uint32(Ig))))
	dZ = Ih
	goto P
kY:
	if h9 == 0 {
		goto lt
	}
	if dY&64 != 0 {
		goto lu
	}
	uI = 28
lv:
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(d+uI))))
	dZ = Id
	goto P
k1:
	uH = 20
	goto k2
lt:
	Ie = *(*int32)(unsafe.Add(a, uint32(d)+28))
	If = int32(*(*uint8)(unsafe.Add(a, uint32(Ie))))
	dZ = If
	goto P
lu:
	uI = 20
	goto lv
lp:
	Ii = *(*int32)(unsafe.Add(a, uint32(d)+28))
	uK = Ii
	goto ls
lq:
	uJ = 20
	goto lr
lo:
	if uM == 0 {
		goto dD
	}
	goto a6
ln:
	uQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < uQ {
		goto dG
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = uR
	if uR != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dG:
	Il = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	bw = i
	eb = c
	ec = Il
	cc = f
	bx = E
	by = aU
	bz = j
	bA = G
	bB = v
	bC = g
	bD = d
	bE = aI
	bF = w
	bG = aH
	bH = a5
	bI = aF
	bJ = aV
	bK = aG
	bL = aW
	bM = aQ
	bN = aK
	bO = x
	bP = y
	bQ = a6
	bR = aR
	bS = aL
	goto u
k3:
	uZ = 0
	IE = m.Env.PyObject_RichCompare(m, d, uS, int32(2))
	a = m.M
	u0 = Fn8622(m, IE)
	a = m.M
	if uZ <= u0 {
		u1 = u0
		goto lb
	}
	n = 0
	o = uZ
	p = 591
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
k6:
	if ia == 0 {
		goto lw
	}
	if d0&64 != 0 {
		goto lx
	}
	uW = 28
ly:
	uX = d + uW
lz:
	ID = *(*int32)(unsafe.Add(a, uint32(uX)))
	d1 = ID
	goto Q
k7:
	IA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	IB = int32(*(*uint16)(unsafe.Add(a, uint32(IA))))
	d1 = IB
	goto Q
k5:
	if ia == 0 {
		goto lA
	}
	if d0&64 != 0 {
		goto lB
	}
	uV = 28
lC:
	Ix = int32(*(*uint8)(unsafe.Add(a, uint32(d+uV))))
	d1 = Ix
	goto Q
k8:
	uU = 20
	goto k9
lA:
	Iy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(Iy))))
	d1 = Iz
	goto Q
lB:
	uV = 20
	goto lC
lw:
	IC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	uX = IC
	goto lz
lx:
	uW = 20
	goto ly
lc:
	u9 = 0
	IR = m.Env.PyObject_RichCompare(m, d, u2, int32(2))
	a = m.M
	va = Fn8622(m, IR)
	a = m.M
	if u9 <= va {
		vb = va
		goto lk
	}
	n = 0
	o = u9
	p = 593
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
lf:
	if ib == 0 {
		goto lD
	}
	if d2&64 != 0 {
		goto lE
	}
	u6 = 28
lF:
	u7 = d + u6
lG:
	IQ = *(*int32)(unsafe.Add(a, uint32(u7)))
	d3 = IQ
	goto R
lg:
	IN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	IO = int32(*(*uint16)(unsafe.Add(a, uint32(IN))))
	d3 = IO
	goto R
le:
	if ib == 0 {
		goto lH
	}
	if d2&64 != 0 {
		goto lI
	}
	u5 = 28
lJ:
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(d+u5))))
	d3 = IK
	goto R
lh:
	u4 = 20
	goto li
lH:
	IL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(IL))))
	d3 = IM
	goto R
lI:
	u5 = 20
	goto lJ
lD:
	IP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u7 = IP
	goto lG
lE:
	u6 = 20
	goto lF
lm:
	d4 = 595
	bt = 0
	vi = base.I32_div_s(id, int32(2))
	vj = 1
	vk = vi - base.B2i32(id < vi<<(uint(vj)%32))
	cR = Fn8679(m, G, bt, vk, bt, bt, bt, vj)
	a = m.M
	if cR == bt {
		cS = bt
		cT = d4
		goto l
	}
	vl = Fn8632(m, cR, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = vl
	if vl == 0 {
		n = cR
		o = bt
		p = d4
		q = E
		r = j
		s = G
		t = v
		u = g
		goto a
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < vm {
		goto dH
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = vn
	if vn != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dH:
	IT = *(*int32)(unsafe.Add(a, uint32(c)+164))
	cb = Fn8632(m, IT, E)
	a = m.M
	if cb == 0 {
		cS = bt
		cT = d4
		goto l
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+164))
	vo = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < vo {
		goto dI
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = vp
	if vp != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
dI:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bu
	ig = Fn8679(m, G, vk, bu, bu, bu, 1, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ig
	if ig == bu {
		n = cb
		o = bu
		p = d4
		q = E
		r = j
		s = G
		t = v
		u = g
		goto a
	}
	ih = Fn8632(m, cb, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ih
	if ih == 0 {
		n = cb
		o = bu
		p = d4
		q = E
		r = j
		s = G
		t = v
		u = g
		goto a
	}
	vq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < vq {
		goto dJ
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = vr
	if vr != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dJ:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+164))
	vs = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < vs {
		goto dK
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = vt
	if vt != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dK:
	vu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = vu
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = vu
	bw = i
	eb = c
	ec = ih
	cc = f
	bx = E
	by = aU
	bz = j
	bA = G
	bB = v
	bC = g
	bD = d
	bE = aI
	bF = w
	bG = aH
	bH = a5
	bI = aF
	bJ = aV
	bK = aG
	bL = aW
	bM = aQ
	bN = aK
	bO = x
	bP = y
	bQ = a6
	bR = aR
	bS = aL
	goto u
}
