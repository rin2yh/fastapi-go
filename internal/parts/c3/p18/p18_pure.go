//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p17"
	"unsafe"
)

func Fn4202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4169(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, kj, b, c, kk, kl, cT, ea, km, kn, ko, aP, eb, ec, kp, kq int32
	var cU, ed, ee, ef, cV, cW, eg, kr, X, ks, kt, b6, b7, eh, ei, ej int32
	var ek, el, bu, em, a8, cX, a9, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, b8, ex, ey, cY, ez, eA, ku, cZ, aQ, kv, eB, c0, eC, c1, eD int32
	var kw, P, Q, R, aR, eE, kx, ky, kz, aS, eF, eG, eH, kA, eI, eJ int32
	var aT, kB, eK, eL, eM, av, eN, kC, eO, eP, aU, eQ, eR, eS, b9, kD int32
	var eT, aV, kE, ca, cb, eU, eV, eW, eX, ba, bv, eY, eZ, c2, bb, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, kF, kG, cc, e8, e9, c3, fa, c4, c5 int32
	var c6, c7, fb, cd, bw, x, y, z, A, fc, fd, kH, c8, aW, kI, fe int32
	var c9, ff, da, fg, kJ, E, F, G, kK, kL, kM, kN, fh, bx, kO, kP int32
	var kQ, kR, bc, fi, fj, fk, fl, db, fm, kS, kT, fn, kU, kV, kW, H int32
	var fo, fp, kX, kY, kZ, by, fq, dc, fr, fs, ft, fu, fv, fw, dd, fx int32
	var k0, Y, aX, ce, fy, fz, k1, k2, k3, k4, k5, bd, be, fA, fB, de int32
	var fC, fD, aw, cf, aY, cg, fE, bf, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, df, fP, fQ, ch, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, k6, k7, dg, dh, f7, di, dj, k8, dk, f8 int32
	var dl, f9, dm, dn, do, ga, gb, gc, k9, la, aZ, a0, a1, a2, gd, ge int32
	var gf, gg, gh, gi, lb, lc, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, bz, bA, bB, bC, bD, bE, bF, gw, dp, gx, ld, Z, le, lf int32
	var ci, cj, gy, gz, gA, gB, bG, bg, gC, gD, dq, bh, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, dr, gN, gO, bH, bI, bJ, bK, bL, bM, bN, gP int32
	var gQ, gR, gS, gT, gU, ck, gV, gW, i, j, k, l, n, o, B, h int32
	var cl, gX, gY, cm, gZ, g0, cn, g1, g2, co, g3, g4, g5, lg, lh, li int32
	var cp, lj, g6, lk, ll, lm, g7, ln, lo, lp, lq, a3, g8, g9, ds, ha int32
	var hb, hc, hd, he, hf, lr, hg, ls, hh, lt, lu, S, ax, bO, ay, az int32
	var aA, aB, bi, lv, lw, lx, ly, lz, dt, hi, hj, lA, lB, lC, lD, du int32
	var aa, bj, ab, ac, ad, ae, hk, cq, hl, hm, hn, ho, hp, hq, cr, hr int32
	var hs, ht, cs, hu, hv, hw, ct, hx, hy, hz, cu, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, I, J, K, C, lE, hM, lF, hN, lG int32
	var lH, lI, hO, lJ, lK, lL, lM, a4, hP, hQ, hR, hS, hT, hU, lN, cv int32
	var hV, hW, dv, dw, cw, cx, cy, hX, d, e, f, cz, hY, hZ, h0, cA int32
	var h1, h2, h3, cB, h4, h5, aC, cC, h6, h7, h8, h9, lO, cD, a5, aD int32
	var lP, ia, lQ, lR, lS, lT, lU, dx, ib, ic, dy, lV, id, dz, ie, lW int32
	var lX, dA, cE, lY, dB, lZ, bP, ig, ih, l3, l4, l5, ii, af, l6, ij int32
	var l7, ik, l8, l9, ag, il, im, in, ma, mb, dC, dD, io, ip, iq, ir int32
	var bQ, bk, is, it, dE, mc, iu, iv, iw, ix, iy, iz, bR, cF, md, me int32
	var L, bS, ah, iA, iB, iC, mf, mg, mh, iD, mi, mj, mk, ml, mm, mn int32
	var dF, dG, iE, iF, iG, iH, bT, iI, iJ, dH, bl, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, dI, iS, iT, mo, mp, mq, mr, N, bU, ai, iU, iV, ms int32
	var mt, mu, iW, mv, mw, mx, my, mz, mA, dJ, dK, iX, iY, iZ, i0, i1 int32
	var bV, i2, dL, bm, i3, i4, i5, i6, i7, i8, i9, ja, dM, jb, jc, mB int32
	var mC, mD, jd, mE, mF, mG, dN, dO, bn, aE, bo, dP, dQ, dR, bp, je int32
	var mH, mI, cG, jf, jg, jh, ji, jj, jk, cH, dS, D, aF, g, aj, T int32
	var U, V, jl, dT, jm, mJ, ak, a6, cI, jn, jo, mK, mL, mM, mN, mO int32
	var cJ, cK, jp, jq, jr, js, bW, bq, jt, ju, jv, br, jw, jx, jy, jz int32
	var jA, jB, dU, jC, jD, jE, jF, dV, jG, jH, dW, cL, bX, bY, bZ, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, mP, cM, jQ, jR, p, q, r, s, t int32
	var u, v, w, dX, dY, dZ, d0, d1, d2, d3, d4, d5, al, W, am, an int32
	var ao, ap, aq, bs, ar, as, jS, cN, jT, jU, jV, jW, jX, jY, b0, b1 int32
	var jZ, aG, aH, aI, at, aJ, aK, aL, cO, j0, j1, bt, b2, aM, au, aN int32
	var aO, b3, cP, j2, j3, cQ, j4, j5, cR, j6, j7, j8, j9, ka, kb, kc int32
	var kd, mQ, ke, b4, cS, O, mR, kf, kg int32
	var kh, d6, d7, b5, ki, d8, d9 int64
	_ = mI
	a7 = 0
	kj = m.G0
	b = kj - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch kk {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto br
	case 6:
		goto bs
	case 7:
		goto bt
	case 8:
		goto bu
	case 9:
		goto bv
	default:
		kf = b
		kg = a7
	}
bw:
	m.G0 = kf + 32
	return kg
d:
	mR = *(*int32)(unsafe.Add(a, uint32(O)+28))
	kf = O
	kg = mR
	goto bw
n:
	*(*int32)(unsafe.Add(a, uint32(b4)+56)) = -1
	Fn6341(m, b4)
	a = m.M
	O = cS
	goto d
h:
	cP = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if cP == 0 {
		goto p
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j2 {
		goto p
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = j3
	if j3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if cQ == 0 {
		goto q
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j4 {
		goto q
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j5
	if j5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
q:
	cR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cR == 0 {
		goto r
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j6 {
		goto r
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j7
	if j7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
r:
	if aM == 0 {
		goto s
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j8 {
		goto s
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = j9
	if j9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	if aN == 0 {
		goto t
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ka {
		goto t
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kb
	if kb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	if aO == 0 {
		goto u
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kc {
		goto u
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kd
	if kd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	mQ = *(*int32)(unsafe.Add(a, uint32(b2)+88))
	if mQ == 0 {
		b4 = bt
		cS = au
		goto n
	}
	ke = m.G1
	Fn6537(m)
	a = m.M
	Fn6328(m, ke+35311, b3, ke+2057)
	a = m.M
	b4 = bt
	cS = au
	goto n
i:
	cO = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if cO == 0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < j0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = j1
	if j1 != 0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bt = aG
	b2 = aH
	aM = aI
	au = at
	aN = aJ
	aO = aK
	b3 = aL
	goto h
j:
	jZ = 0
	aG = l0
	aH = l1
	aI = jZ
	at = b
	aJ = jZ
	aK = b0
	aL = b1
	goto i
f:
	jS = *(*int32)(unsafe.Add(a, uint32(W)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = bs
	if cN == 0 {
		goto v
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jT {
		goto v
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jU
	if jU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
v:
	if ar == 0 {
		goto w
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jV {
		goto w
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jW
	if jW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	if as == 0 {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jX {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jY
	if jY != 0 {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aG = al
	aH = W
	aI = am
	at = an
	aJ = ao
	aK = ap
	aL = aq
	goto i
x:
	al = dX
	W = dY
	am = 0
	an = dZ
	ao = d0
	ap = d1
	aq = d2
	bs = d3
	ar = d4
	as = d5
	goto f
a:
	dX = p
	dY = q
	dZ = r
	d0 = 0
	d1 = s
	d2 = t
	d3 = u
	d4 = v
	d5 = w
	goto x
bx:
	*(*int32)(unsafe.Add(a, uint32(aj)+48)) = V
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = U
	cM = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cM == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jQ {
		goto y
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jR
	if jR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = 7
	O = g
	goto d
ao:
	if bY == 0 {
		goto z
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jI {
		goto z
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jJ
	if jJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
z:
	if bX == 0 {
		goto A
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jK {
		goto A
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jL
	if jL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
A:
	if bZ == 0 {
		goto B
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jM {
		goto B
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jN
	if jN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
B:
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL)+28)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		b4 = dW
		cS = cL
		goto n
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = jP + 1
	b4 = dW
	cS = cL
	goto n
k:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jl
	dT = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	jm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jm {
		ak = dT
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = jm + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	ak = mJ
by:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	a6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a6
	cI = 691
	if a6 == 0 {
		p = D
		q = aF
		r = g
		s = jl
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	jn = 0
	jo = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[0])))
	mL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	mM = m.Env.PyDict_SetItem(m, a6, mK, mL)
	a = m.M
	if mM < jn {
		p = D
		q = aF
		r = g
		s = jn
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mO = m.G28
	if mN == mO {
		goto bz
	}
	bW = ak
	bq = 0
	jt = -2147483647
	ju = g + 4
bA:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	jv = 0
	br = Fn6326(m, bW, ju, jt, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = br
	if bq == jv {
		goto C
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jw {
		goto C
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jx
	if jx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	jy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jy {
		goto ap
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jz
	if jz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	jA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jA {
		goto aq
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jB
	if jB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dU
	if br == dU {
		p = D
		q = aF
		r = g
		s = dU
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	jC = Fn6536(m, D, br, g+28)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jD {
		goto ar
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jE
	if jE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ar:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = jF
	if jC == 1 {
		goto bx
	}
	if jC != 0 {
		p = D
		q = aF
		r = g
		s = jF
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	jG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jG {
		goto as
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jH
	if jH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	dW = D
	cL = g
	bX = T
	bY = U
	bZ = V
	goto ao
at:
	p = l0
	q = l1
	r = b
	s = aC
	t = 684
	u = d
	v = e
	w = f
	goto a
D:
	p = l0
	q = l1
	r = b
	s = 0
	t = dS
	u = d
	v = e
	w = f
	goto a
E:
	je = m.Env.PyThreadState_Get(m)
	a = m.M
	if bo == 0 {
		goto au
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if mH == aE {
		goto au
	}
	mI = m.Env.PyException_SetTraceback(m, bo, aE)
	a = m.M
au:
	cG = *(*int32)(unsafe.Add(a, uint32(je)+88))
	*(*int32)(unsafe.Add(a, uint32(je)+88)) = bo
	if cG == 0 {
		goto F
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jf {
		goto F
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jg
	if jg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
F:
	if bp == 0 {
		goto G
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jh {
		goto G
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ji
	if ji != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
G:
	if aE == 0 {
		goto H
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jj {
		goto H
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jk
	if jk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(bn)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = cH
	p = dN
	q = dO
	r = bn
	s = cH
	t = 689
	u = dP
	v = dQ
	w = dR
	goto a
b:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cz == 0 {
		goto I
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hY {
		goto I
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hZ
	if hZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
I:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cA == h0 {
		goto J
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < h1 {
		goto J
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = h2
	if h2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
J:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h3
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cB == h3 {
		goto K
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < h4 {
		goto K
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = h5
	if h5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
K:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cC == aC {
		goto L
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < h6 {
		goto L
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = h7
	if h7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
L:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lO = m.G65
	cD = 675
	if h9 == h8 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(lO)))
	if a5 == aD {
		goto M
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if ia&67108864 == 0 {
		goto bB
	}
	lQ = Fn6644(m, a5, aD)
	a = m.M
	dA = lQ
av:
	if dA == 0 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
M:
	cE = m.G1
	Fn6328(m, cE+35286, 675, cE+2057)
	a = m.M
	Fn6539(m, l1, b+24, b+12, b+16)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[2])))
	dB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[3])))
	lZ = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, lY, dB, lZ)
	a = m.M
	if bP == 0 {
		goto bC
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ig {
		af = bP
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ig + 1
	af = bP
aw:
	l6 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[4])))
	l7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if ik == 0 {
		goto bD
	}
	l8 = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, af, ij)
	a = m.M
	ag = l8
bE:
	il = 684
	if ag == 0 {
		dX = l0
		dY = l1
		dZ = b
		d0 = af
		d1 = aC
		d2 = il
		d3 = d
		d4 = e
		d5 = f
		goto x
	}
	im = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < im {
		goto ax
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = in
	if in != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	ma = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mb = m.G28
	if ma == mb {
		goto bF
	}
	bQ = ag
	bk = 0
	is = b + 4
	it = -2147483648
bG:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	mc = Fn6326(m, bQ, is, it, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mc
	if bk == dE {
		goto N
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto N
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	iw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iw {
		goto ay
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ix
	if ix != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ay:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if iy == 0 {
		dS = il
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iy
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iz
	bR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(bR)))
	md = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if md == iz {
		goto bH
	}
	if 1073741823 < cF {
		L = bR
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cF + 1
	me = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = me
bI:
	bS = 686
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah != 0 {
		goto bJ
	}
	iA = 0
	al = l0
	W = l1
	am = L
	an = b
	ao = iA
	ap = iA
	aq = bS
	bs = d
	ar = e
	as = f
	goto f
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if 1073741823 < dw {
		D = l0
		aF = l1
		g = b
		aj = c
		T = cw
		U = cx
		V = cy
		goto k
	}
	hX = dw + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = hX
	if hX != 0 {
		D = l0
		aF = l1
		g = b
		aj = c
		T = cw
		U = cx
		V = cy
		goto k
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	D = l0
	aF = l1
	g = b
	aj = c
	T = cw
	U = cx
	V = cy
	goto k
e:
	if C == 0 {
		D = l0
		aF = l1
		g = b
		aj = c
		T = I
		U = J
		V = K
		goto k
	}
	lE = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[5])))
	lF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(lF)+64))
	if hN != 0 {
		goto bK
	}
	lG = m.Env.PyObject_Call(m, C, hM, int32(0))
	a = m.M
	a4 = lG
aA:
	hP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hP {
		goto aB
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ
	if hQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	if a4 == 0 {
		d = I
		e = J
		f = K
		goto b
	}
	hR = Fn6536(m, l0, a4, b+28)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hS {
		goto aC
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hT
	if hT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	if hR == 1 {
		goto bL
	}
	if hR != 0 {
		d = I
		e = J
		f = K
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	lN = *(*int32)(unsafe.Add(a, uint32(hU)))
	dv = hU
	dw = lN
	cw = I
	cx = J
	cy = K
	goto az
aD:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	I = hI
	J = hJ
	K = hK
	C = hL
	goto e
bM:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cr == 0 {
		goto O
	}
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hr {
		goto O
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hs
	if hs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
O:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ht
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cs == ht {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hu {
		goto P
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hv
	if hv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
P:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hw
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ct == hw {
		goto Q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hx {
		goto Q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hy
	if hy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Q:
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = bO
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hA
	if cu == hA {
		goto R
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hB {
		goto R
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hC
	if hC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
R:
	if ax == 0 {
		goto S
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hD {
		goto S
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hE
	if hE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	if ay == 0 {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hF {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hG
	if hG != 0 {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hH = ay
	hI = az
	hJ = aA
	hK = aB
	hL = bi
	goto aD
g:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = bj
	if cq == 0 {
		goto T
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hl {
		goto T
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hm
	if hm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
T:
	if aa == 0 {
		goto U
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hn {
		goto U
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ho
	if ho != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	if ab == 0 {
		d = ac
		e = ad
		f = ae
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hp {
		d = ac
		e = ad
		f = ae
		goto b
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hq
	if hq != 0 {
		d = ac
		e = ad
		f = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	e = ad
	f = ae
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	lv = m.G11
	if S == lv {
		goto aE
	}
	lw = m.G12
	if S == lw {
		goto aE
	}
	lx = m.G5
	if S != lx {
		goto bN
	}
aE:
	ly = m.G11
	dt = base.B2i32(S == ly)
bO:
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hi {
		goto aF
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hj
	if hj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	if dt < 0 {
		aa = ax
		bj = bO
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	if dt != 0 {
		goto bM
	}
	lA = m.Env.PyThreadState_Get(m)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6358(m, lA, lB, lC, lD)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	aa = ax
	bj = bO
	ab = ay
	ac = az
	ad = aA
	ae = aB
	goto g
c:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cl == 0 {
		goto W
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gX {
		goto W
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gY
	if gY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
W:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cm == 0 {
		goto X
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gZ {
		goto X
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g0
	if g0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cn == 0 {
		goto Y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
Y:
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if co == 0 {
		goto Z
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g3 {
		goto Z
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = g4
	if g4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
Z:
	g5 = m.G1
	Fn6328(m, g5+35286, B, g5+2057)
	a = m.M
	Fn6539(m, l1, b+12, b+20, b+24)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = li
	cp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	if cp == 0 {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lj)+64))
	if g6 != 0 {
		goto bP
	}
	lk = m.Env.PyObject_Call(m, h, cp, int32(0))
	a = m.M
	a3 = lk
aG:
	g8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g8 {
		goto aH
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g9
	if g9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aI:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hc
	if a3 == hc {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	hd = Fn6536(m, l0, a3, b+28)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < he {
		goto aJ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hf
	if hf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aJ:
	if hd == 1 {
		goto bQ
	}
	if hd != 0 {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hg
	S = lr
	ax = i
	bO = j
	ay = k
	az = l
	aA = n
	aB = o
	bi = hg
	goto V
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bD
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gV {
		goto aa
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gW
	if gW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	O = b
	goto d
aK:
	if bH == 0 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gP {
		goto ab
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gQ
	if gQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ab:
	if bI == 0 {
		goto ac
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gR {
		goto ac
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gS
	if gS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ac:
	if bJ == 0 {
		I = bK
		J = bL
		K = bM
		C = bN
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gT {
		I = bK
		J = bL
		K = bM
		C = bN
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gU
	if gU == 0 {
		hH = bJ
		hI = bK
		hJ = bL
		hK = bM
		hL = bN
		goto aD
	}
	I = bK
	J = bL
	K = bM
	C = bN
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gw
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gx {
		Z = dp
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gx + 1
	ld = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = ld
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	le = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lf = m.G28
	if le == lf {
		goto bT
	}
	bG = Z
	bg = gw
	gC = b + 4
	gD = -2147483648
bU:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = Fn6326(m, bG, gC, gD, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	if bg == dq {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aM:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gI
	gJ = 682
	if bh == gI {
		i = bz
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		B = gJ
		h = bF
		goto c
	}
	gK = Fn6536(m, l0, bh, b+28)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gL {
		goto aN
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gM
	if gM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if gK == 1 {
		goto bR
	}
	if gK != 0 {
		i = bz
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		B = gJ
		h = bF
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gN {
		goto aO
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gO
	if gO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	bM = bE
	bN = bF
	goto aK
bv:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d9
	gs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d9
	gu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gv
	if l2 != 0 {
		dN = l0
		dO = l1
		bn = b
		aE = gq
		bo = gv
		dP = gs
		dQ = gt
		dR = gu
		bp = gr
		goto E
	}
	p = l0
	q = l1
	r = b
	s = 0
	t = 688
	u = gs
	v = gt
	w = gu
	goto a
bu:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d8
	gl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d8
	gn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gp
	if l2 != 0 {
		dN = l0
		dO = l1
		bn = b
		aE = gj
		bo = gp
		dP = gl
		dQ = gm
		dR = gn
		bp = gk
		goto E
	}
	p = l0
	q = l1
	r = b
	s = 0
	t = 686
	u = gl
	v = gm
	w = gn
	goto a
bV:
	lb = m.G4
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	m.Env.PyErr_SetObject(m, lc, eJ)
	a = m.M
	d = P
	e = Q
	f = R
	goto b
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gi
	if l2 != 0 {
		dW = l0
		cL = b
		bX = gf
		bY = gg
		bZ = gh
		goto ao
	}
	p = l0
	q = l1
	r = b
	s = gi
	t = 691
	u = gf
	v = gg
	w = gh
	goto a
l:
	gd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gd {
		d = aZ
		e = a0
		f = a1
		goto b
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ge
	if ge != 0 {
		d = aZ
		e = a0
		f = a1
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = aZ
	e = a0
	f = a1
	goto b
bW:
	k9 = m.G4
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	m.Env.PyErr_SetObject(m, la, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aZ = P
	a0 = Q
	a1 = R
	a2 = av
	goto l
bs:
	ki = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ki
	dm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ki
	do = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ga
	if l2 == ga {
		d = dm
		e = dn
		f = do
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gb < 1073741824 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	D = l0
	aF = l1
	g = b
	aj = c
	T = dm
	U = dn
	V = do
	goto k
br:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b5
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b5
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b5
	dj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k8
	dk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f8
	dl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = b5
	if l2 == f8 {
		aa = dj
		bj = dk
		ab = dl
		ac = dg
		ad = dh
		ae = di
		goto g
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f9 {
		S = l2
		ax = dj
		bO = dk
		ay = dl
		az = dg
		aA = dh
		aB = di
		bi = f7
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f9 + 1
	S = l2
	ax = dj
	bO = dk
	ay = dl
	az = dg
	aA = dh
	aB = di
	bi = f7
	goto V
bq:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d7
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = d7
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = d7
	if l2 != 0 {
		bH = f3
		bI = f6
		bJ = f5
		bK = f0
		bL = f1
		bM = f2
		bN = f4
		goto aK
	}
	i = f3
	j = f6
	k = f5
	l = f0
	n = f1
	o = f2
	B = 682
	h = f4
	goto c
bp:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d6
	fV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = d6
	fY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = d6
	if l2 != 0 {
		bz = fW
		bA = fZ
		bB = fY
		bC = fT
		bD = fU
		bE = fV
		bF = fX
		goto aL
	}
	i = fW
	j = fZ
	k = fY
	l = fT
	n = fU
	o = fV
	B = 680
	h = fX
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fc {
		goto aP
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fd
	if fd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c8 = kH
bY:
	aW = *(*int32)(unsafe.Add(a, uint32(c8)))
	if aW == 0 {
		goto bZ
	}
	kI = m.G5
	if aW != kI {
		goto b0
	}
bZ:
	fe = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if fe != 0 {
		c8 = fe
		goto bY
	}
	c9 = 0
	E = c9
	F = c9
	G = c9
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	kK = m.G5
	if cd == kK {
		goto aQ
	}
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[6])))
	fh = m.Env.PySequence_Contains(m, kM, kN)
	a = m.M
	if 0 <= fh {
		goto b2
	}
	i = E
	j = F
	k = G
	l = x
	n = y
	o = z
	B = 677
	h = A
	goto c
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fa
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = kh
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = kh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c3
	if l2 == fa {
		aZ = c4
		a0 = c5
		a1 = c7
		a2 = c6
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fb {
		cd = l2
		bw = c3
		x = c4
		y = c5
		z = c7
		A = c6
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fb + 1
	cd = l2
	bw = c3
	x = c4
	y = c5
	z = c7
	A = c6
	goto ae
aR:
	ku = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cZ = ku
b3:
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aQ == 0 {
		goto b4
	}
	kv = m.G5
	if aQ != kv {
		goto b5
	}
b4:
	eB = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if eB != 0 {
		cZ = eB
		goto b3
	}
	c0 = 0
	P = c0
	Q = c0
	R = c0
b6:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE + 1
b7:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kx
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = m.Env.PyObject_VectorcallMethod(m, kz, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	eF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eF {
		goto aS
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG
	if eG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aS:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH
	if aS == eH {
		d = P
		e = Q
		f = R
		goto b
	}
	kA = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[8])))
	aT = m.Env.X_PyType_Lookup(m, eI, eJ)
	a = m.M
	if aT == 0 {
		goto bV
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(kB)+136))
	if eK != 0 {
		goto b8
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		av = aT
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL + 1
	av = aT
aT:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eN
	kC = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[9])))
	aU = m.Env.X_PyType_Lookup(m, eO, eP)
	a = m.M
	if aU == eN {
		goto bW
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+136))
	if eR != 0 {
		goto b9
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eS {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eS + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	eT = eQ
	aV = aU
cb:
	kE = m.G28
	if eT == kE {
		goto cc
	}
	ba = 0
	bv = aV
	eY = b + 4
	eZ = -2147483648
cd:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = Fn6326(m, bv, eY, eZ, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	if ba == c2 {
		goto af
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e2 {
		goto aU
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = e3
	if e3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aU:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e4
	if bb == e4 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	e5 = Fn6536(m, l0, bb, b+28)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e6 {
		goto aV
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e7
	if e7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if e5 == 1 {
		goto ce
	}
	if e5 != 0 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	kG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cd = kF
	bw = kG
	x = P
	y = Q
	z = R
	A = av
	goto ae
cf:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ez {
		goto aW
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = eA
	if eA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aR
bn:
	if l2 != 0 {
		goto aR
	}
	b0 = 0
	b1 = 673
	goto j
bm:
	kl = m.G5
	if l2 == kl {
		goto cg
	}
	cT = 0
	ea = 666
	if l2 == cT {
		b0 = cT
		b1 = ea
		goto j
	}
	km = m.G1
	kn = m.G13
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	m.Env.PyErr_SetString(m, ko, km+48817)
	a = m.M
	b0 = cT
	b1 = ea
	goto j
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eb + 1
ch:
	ec = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	cU = m.Env.PyObject_VectorcallMethod(m, kq, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto aX
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aX:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef
	if cU == 0 {
		b0 = ef
		b1 = 672
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cU
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eg {
		X = cW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eg + 1
	kr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = kr
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	ks = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kt = m.G28
	if ks == kt {
		goto cj
	}
	el = -2147483648
	bu = X
	em = b + 4
	a8 = cV
ck:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = Fn6326(m, bu, em, el, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	if a8 == cX {
		goto ag
	}
	en = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < en {
		goto ag
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo
	if eo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ep {
		goto aY
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eq
	if eq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aY:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = er
	if a9 != 0 {
		goto cl
	}
	b0 = er
	b1 = 673
	goto j
cj:
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eh + 1
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ei + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto aZ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	el = 1
	bu = b7
	em = b
	a8 = b6
	goto ck
cl:
	es = Fn6536(m, l0, a9, b+28)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < et {
		goto a0
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eu
	if eu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a0:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ev
	if es == 1 {
		goto co
	}
	if es == 0 {
		goto cf
	}
	ew = 0
	bt = l0
	b2 = l1
	aM = ev
	au = b
	aN = ew
	aO = ew
	b3 = 673
	goto h
co:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ex {
		goto ah
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ey
	if ey != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = b
	goto d
b5:
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC + 1
cp:
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eD {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eD + 1
cq:
	kw = m.Env.PyException_GetTraceback(m, aQ)
	a = m.M
	P = aQ
	Q = c1
	R = kw
	goto b6
b8:
	eM = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, aT, aS, eI)
	a = m.M
	if eM == 0 {
		d = P
		e = Q
		f = R
		goto b
	}
	av = eM
	goto aT
b9:
	b9 = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, aU, aS, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	if b9 == 0 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	eT = kD
	aV = b9
	goto cb
cc:
	ca = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eU {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eU + 1
cr:
	eV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eV {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eV + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto a1
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	ba = ca
	bv = cb
	eY = b
	eZ = 1
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cc == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	O = b
	goto d
b0:
	ff = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ff {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff + 1
ct:
	da = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fg {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fg + 1
cu:
	kJ = m.Env.PyException_GetTraceback(m, aW)
	a = m.M
	E = da
	F = aW
	G = kJ
	goto b1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fx = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fx {
		Y = dd
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fx + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = k0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	aX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	ce = 680
	if aX == 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	fy = 0
	fz = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[0])))
	k2 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[12])))
	k3 = m.Env.PyDict_SetItem(m, aX, k1, k2)
	a = m.M
	if k3 < fy {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k5 = m.G28
	if k4 == k5 {
		goto cw
	}
	aw = fy
	cf = b + 4
	aY = Y
	cg = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	fE = 0
	bf = Fn6326(m, aY, cf, cg, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	if aw == fE {
		goto ak
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fF {
		goto ak
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fG
	if fG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fH {
		goto a2
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fI
	if fI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a3:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL
	if bf == fL {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	fM = Fn6536(m, l0, bf, b+28)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fN {
		goto a4
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fO
	if fO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if fM == 1 {
		goto cx
	}
	if fM != 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fP {
		goto a5
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = fQ
	if fQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bz = E
	bA = F
	bB = G
	bC = x
	bD = y
	bE = z
	bF = A
	goto aL
b2:
	if fh != 0 {
		goto cy
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kP
	kQ = m.G6
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	bc = Fn6326(m, kR, b+4, -2147483647, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	Fn6289(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	fi = 678
	if bc == bx {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fi
		h = A
		goto c
	}
	fj = 0
	Fn6363(m, bc, fj, fj)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fk {
		goto a6
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fl
	if fl != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = E
	j = F
	k = G
	l = x
	n = y
	o = z
	B = fi
	h = A
	goto c
cy:
	db = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kS = m.G9
	kT = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[6])))
	if fm == kS {
		goto cz
	}
	kU = m.G22
	if fm != kU {
		goto cA
	}
cz:
	kV = Fn6569(m, db, fn)
	a = m.M
	H = kV
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	fo = 679
	if H == 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fo
		h = A
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fp {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fp + 1
cC:
	kX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kX
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	by = m.Env.PyObject_VectorcallMethod(m, kZ, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	if fq < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
al:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fu
	if by == fu {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fo
		h = A
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fv {
		goto a7
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fw
	if fw != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto aQ
cA:
	kW = m.Env.PyObject_GetItem(m, db, fn)
	a = m.M
	H = kW
	goto cB
cD:
	dc = fq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fs = dc
cF:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ft
	if ft != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto al
cE:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fr {
		goto al
	}
	fs = fr
	goto cF
cw:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fA {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fA + 1
cG:
	fB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fB {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fB + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	de = 2
	fC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fC {
		aw = bd
		cf = b
		aY = be
		cg = de
		goto aj
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fD
	if fD != 0 {
		aw = bd
		cf = b
		aY = be
		cg = de
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aw = bd
	cf = b
	aY = be
	cg = de
	goto aj
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fR {
		goto am
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fS
	if fS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	O = b
	goto d
bX:
	gc = gb + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gc
	dv = l2
	dw = gc
	cw = dm
	cx = dn
	cy = do
	goto az
bT:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gy {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gy + 1
cI:
	gz = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gz {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gz + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj
	gA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gA {
		goto a8
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gB
	if gB != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a8:
	bG = cj
	bg = ci
	gC = b
	gD = 1
	goto bU
bP:
	ll = m.G1
	lm = m.Env.Py_EnterRecursiveCall(m, ll+9520)
	a = m.M
	if lm != 0 {
		goto a9
	}
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, h, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g7 != 0 {
		a3 = g7
		goto aG
	}
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln != 0 {
		goto a9
	}
	lo = m.G1
	lp = m.G16
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	m.Env.PyErr_SetString(m, lq, lo+36487)
	a = m.M
a9:
	a3 = 0
	goto aG
bQ:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ls
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hh
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	lt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lt
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hh
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	lu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	O = b
	goto d
bN:
	lz = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	dt = lz
	goto bO
bK:
	lH = m.G1
	lI = m.Env.Py_EnterRecursiveCall(m, lH+9520)
	a = m.M
	if lI != 0 {
		goto ba
	}
	hO = m.T0[hN].(func(*base.Module, int32, int32, int32) int32)(m, C, hM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hO != 0 {
		a4 = hO
		goto aA
	}
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ != 0 {
		goto ba
	}
	lK = m.G1
	lL = m.G16
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+36487)
	a = m.M
ba:
	a4 = 0
	goto aA
bL:
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cv == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	O = b
	goto d
bB:
	lR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+84))
	if -1 < lS {
		goto o
	}
	if -1 < ia {
		goto o
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	if lT&1073741824 == 0 {
		goto o
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if lU&64 == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+172))
	if dx == 0 {
		goto cK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if ib < 1 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	ic = ib
	dy = dx + 16
cL:
	lV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if lV == aD {
		goto M
	}
	id = ic + -1
	if id == 0 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	ic = id
	dy = dy + 4
	goto cL
o:
	lX = m.Env.PyErr_GivenExceptionMatches(m, a5, aD)
	a = m.M
	dA = lX
	goto av
cK:
	dz = a5
cM:
	if dz == 0 {
		goto cN
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	if ie != aD {
		dz = ie
		goto cM
	}
	goto M
cN:
	lW = m.G18
	dA = base.B2i32(aD == lW)
	goto av
bC:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto cO
	}
	l3 = m.G15
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, ih, l4)
	a = m.M
	if l5 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	ii = Fn6335(m, dB)
	a = m.M
	if ii == 0 {
		goto at
	}
	af = ii
	goto aw
bD:
	l9 = m.Env.PyObject_GetAttr(m, af, ij)
	a = m.M
	ag = l9
	goto bE
bF:
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	io = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < io {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = io + 1
cP:
	ip = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ip {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = ip + 1
cQ:
	iq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iq {
		goto bb
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ir
	if ir != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bb:
	bQ = dC
	bk = dD
	is = b
	it = 1
	goto bG
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dN = l0
	dO = l1
	bn = b
	aE = mE
	bo = mG
	dP = d
	dQ = e
	dR = f
	bp = mF
	goto E
bc:
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
	goto m
bH:
	if cF <= 1073741823 {
		goto cR
	}
	N = bR
cS:
	bU = 688
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai != 0 {
		goto cT
	}
	dX = l0
	dY = l1
	dZ = b
	d0 = N
	d1 = 0
	d2 = bU
	d3 = d
	d4 = e
	d5 = f
	goto x
bJ:
	iB = 0
	iC = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[0])))
	mg = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[15])))
	mh = m.Env.PyDict_SetItem(m, ah, mf, mg)
	a = m.M
	if mh < iB {
		al = l0
		W = l1
		am = L
		an = b
		ao = ah
		ap = iB
		aq = bS
		bs = d
		ar = e
		as = f
		goto f
	}
	iD = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[16])))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ml = m.Env.PyDict_SetItem(m, ah, mj, mk)
	a = m.M
	if ml < iD {
		al = l0
		W = l1
		am = L
		an = b
		ao = ah
		ap = iD
		aq = bS
		bs = d
		ar = e
		as = f
		goto f
	}
	mm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mn = m.G28
	if mm == mn {
		goto cU
	}
	bT = L
	iI = b + 4
	iJ = -2147483647
	dH = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	bl = Fn6326(m, bT, iI, iJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	Fn6289(m, dH)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto bd
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	iM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iM {
		goto be
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iN
	if iN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
be:
	if bl == 0 {
		dS = bS
		goto D
	}
	iO = Fn6536(m, l0, bl, b+28)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iP {
		goto bf
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iQ
	if iQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bf:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iR
	if iO == 1 {
		goto cW
	}
	if iO != 0 {
		p = l0
		q = l1
		r = b
		s = iR
		t = bS
		u = d
		v = e
		w = f
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iS {
		goto m
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT
	if iT != 0 {
		goto m
	}
	jd = dI
	goto bc
cU:
	dF = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(L)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iE {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iE + 1
cX:
	iF = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iF {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = iF + 1
cY:
	iG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iG {
		goto bg
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iH
	if iH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bg:
	bT = dF
	iI = b
	iJ = 2
	dH = dG
	goto cV
cW:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mo
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	mp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mq
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	O = b
	goto d
cR:
	*(*int32)(unsafe.Add(a, uint32(bR))) = cF + 1
	mr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = mr
	goto cS
cT:
	iU = 0
	iV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[0])))
	mt = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[17])))
	mu = m.Env.PyDict_SetItem(m, ai, ms, mt)
	a = m.M
	if mu < iU {
		al = l0
		W = l1
		am = iU
		an = b
		ao = N
		ap = ai
		aq = bU
		bs = d
		ar = e
		as = f
		goto f
	}
	iW = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[16])))
	mx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	my = m.Env.PyDict_SetItem(m, ai, mw, mx)
	a = m.M
	if my < iW {
		al = l0
		W = l1
		am = iW
		an = b
		ao = N
		ap = ai
		aq = bU
		bs = d
		ar = e
		as = f
		goto f
	}
	mz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mA = m.G28
	if mz == mA {
		goto cZ
	}
	i1 = b + 4
	bV = N
	i2 = -2147483647
	dL = 0
c0:
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	bm = Fn6326(m, bV, i1, i2, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	Fn6289(m, dL)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i3 {
		goto bh
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i4
	if i4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bh:
	i5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i5 {
		goto bi
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i6
	if i6 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bi:
	if bm == 0 {
		dS = bU
		goto D
	}
	i7 = Fn6536(m, l0, bm, b+28)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i8 {
		goto bj
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i9
	if i9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bj:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ja
	if i7 == 1 {
		goto c1
	}
	if i7 != 0 {
		p = l0
		q = l1
		r = b
		s = ja
		t = bU
		u = d
		v = e
		w = f
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jb {
		goto m
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jc
	if jc == 0 {
		jd = dM
		goto bc
	}
	goto m
cZ:
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iX {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iX + 1
c2:
	iY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iY {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iY + 1
c3:
	iZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	i1 = b
	bV = dJ
	i2 = 2
	dL = dK
	goto c0
c1:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mB
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	mC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	O = b
	goto d
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jp {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jp + 1
c4:
	jq = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jq {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jq + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cK
	jr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jr {
		goto bl
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = js
	if js != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bl:
	bW = cK
	bq = cJ
	jt = 2
	ju = g
	goto bA
}
func Fn7328(m *base.Module, l0 int32) int32 {
	a := m.M
	var dJ, tG, b, tH, gn, tI, tJ, tK, gp, gq, dK, az, gr, gs, gt, gu int32
	var gv, gw, eI, tL, tM, tN, tO, eJ, eK, gx, tP, eL, tQ, dL, eM, tR int32
	var gy, eN, gz, gA, eO, gB, gC, eP, L, cC, gD, gE, eQ, tS, tT, bU int32
	var dM, a9, tU, tV, gF, gG, tW, gH, gI, eR, cD, tX, tY, eS, eT, dN int32
	var eU, dO, dP, eV, eW, dQ, eX, tZ, t0, gJ, gK, dR, t1, dS, gL, gM int32
	var t2, gN, gO, eY, dT, gP, t3, gQ, gR, eZ, gS, gT, gU, gV, gW, gX int32
	var e0, am, t4, t5, t6, gY, t7, gZ, t8, g0, t9, g1, ua, g2, ub, g3 int32
	var uc, g4, ud, g5, ue, g6, dU, uf, ug, g7, cE, g8, g9, ha, hb, uh int32
	var ui, hc, uj, uk, ul, um, hd, e1, un, uo, up, uq, e2, ur, us, he int32
	var hf, ut, uu, hg, uv, hh, uw, hi, ux, hj, uy, hk, cF, uz, e3, e4 int32
	var uA, uB, bV, hl, hm, uC, uD, uE, hn, ho, e5, uF, uG, bW, hp, hq int32
	var uH, uI, uJ, hr, hs, e6, uK, uL, bX, ht, hu, uM, uN, uO, hv, hw int32
	var hx, uP, uQ, ba, hy, uR, hz, bY, hA, uS, uT, uU, hB, hC, hD, hE int32
	var bb, uV, uW, uX, bZ, hF, hG, uY, uZ, u0, hH, hI, hJ, ad, hK, hL int32
	var u1, u2, u3, hM, u4, u5, u6, hN, hO, u7, u8, u9, hP, hQ, c, an int32
	var p, hR, hS, va, vb, vc, hT, hU, vd, ve, vf, hV, hW, vg, vh, vi int32
	var hX, hY, vj, vk, vl, hZ, h0, vm, vn, vo, h1, h2, vp, vq, vr, h3 int32
	var h4, vs, vt, vu, h5, h6, vv, vw, vx, h7, vy, vz, vA, h8, h9, ao int32
	var q, ia, ib, vB, vC, vD, ic, id, vE, vF, vG, ie, ig, vH, vI, vJ int32
	var ih, ii, vK, vL, vM, ij, ik, vN, vO, vP, il, im, vQ, vR, vS, in int32
	var io, vT, vU, vV, ip, iq, vW, vX, vY, ir, vZ, v0, v1, is, it, ap int32
	var r, iu, iv, v2, v3, v4, iw, ix, v5, v6, v7, iy, iz, v8, v9, wa int32
	var iA, iB, wb, wc, wd, iC, iD, we, wf, wg, iE, iF, wh, wi, wj, iG int32
	var iH, wk, wl, wm, iI, iJ, wn, wo, wp, iK, wq, wr, ws, iL, iM, aq int32
	var s, iN, iO, wt, wu, wv, iP, iQ, ww, wx, wy, iR, iS, wz, wA, wB int32
	var iT, iU, wC, wD, wE, iV, iW, wF, wG, wH, iX, iY, wI, wJ, wK, iZ int32
	var i0, wL, wM, wN, i1, i2, wO, wP, wQ, i3, wR, wS, wT, i4, i5, ar int32
	var t, i6, i7, wU, wV, wW, i8, i9, wX, wY, wZ, ja, jb, w0, w1, w2 int32
	var jc, jd, w3, w4, w5, je, jf, w6, w7, w8, jg, jh, w9, xa, xb, ji int32
	var jj, xc, xd, xe, jk, jl, xf, xg, xh, jm, xi, xj, xk, jn, jo, jp int32
	var jq, xl, xm, xn, jr, js, xo, xp, aA, xq, jt, xr, ju, xs, xt, bc int32
	var jv, jw, jx, xu, xv, jy, jz, jA, xw, xx, z, jB, xy, xz, jC, xA int32
	var xB, xC, aB, jD, jE, jF, xD, xE, b0, jG, jH, xF, xG, xH, jI, jJ int32
	var jK, jL, jM, jN, xI, xJ, jO, xK, xL, xM, aC, jP, jQ, jR, xN, xO int32
	var b1, jS, jT, xP, xQ, xR, jU, jV, jW, jX, jY, cG, xS, xT, xU, xV int32
	var bd, xW, jZ, j0, xX, xY, xZ, j1, j2, cH, x0, x1, x2, x3, be, x4 int32
	var j3, j4, x5, x6, x7, j5, j6, x8, x9, e7, j7, j8, cI, e8, j9, ka int32
	var e9, kb, kc, ya, yb, yc, aD, kd, ke, kf, yd, ye, yf, kg, kh, ki int32
	var yg, yh, ae, yi, yj, yk, yl, kj, kk, kl, km, kn, ym, yn, W, ko int32
	var kp, u, kq, bf, kr, yo, yp, yq, ks, kt, yr, ys, yt, ku, kv, yu int32
	var yv, yw, kw, kx, yx, yy, yz, ky, kz, yA, yB, yC, kA, kB, yD, yE int32
	var yF, kC, kD, yG, yH, yI, yJ, kE, fa, yK, yL, yM, kF, kG, D, kH int32
	var kI, yN, yO, yP, kJ, kK, yQ, yR, yS, kL, kM, yT, yU, yV, kN, kO int32
	var yW, yX, yY, kP, kQ, yZ, y0, y1, kR, kS, y2, y3, y4, kT, kU, y5 int32
	var y6, y7, y8, kV, y9, za, zb, kW, kX, E, kY, kZ, zc, zd, ze, k0 int32
	var k1, zf, zg, zh, k2, k3, zi, zj, zk, k4, k5, zl, zm, zn, k6, k7 int32
	var zo, zp, zq, k8, k9, zr, zs, zt, la, lb, zu, zv, zw, zx, lc, zy int32
	var zz, zA, ld, le, zB, b2, lf, lg, fb, lh, li, fc, lj, zC, zD, zE int32
	var lk, ll, fd, fe, zF, zG, zH, zI, zJ, zK, aE, zL, lm, zM, ln, zN int32
	var zO, as, lo, lp, lq, zP, lr, dV, zQ, zR, b3, zS, ls, lt, ff, b4 int32
	var lu, lv, lw, lx, zT, zU, zV, ly, lz, lA, fg, zW, zX, aF, zY, lB int32
	var zZ, lC, z0, z1, bg, lD, lE, b5, dW, N, lF, lG, fh, z2, lH, lI int32
	var z3, z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, dX, Ae, fi, dY, lJ int32
	var F, Af, Ag, aG, Ah, lK, Ai, lL, Aj, Ak, fj, lM, lN, fk, Al, X int32
	var fl, lO, lP, fm, Am, lQ, An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw int32
	var Ax, dZ, lR, lS, fn, Ay, Az, lT, AA, AB, lU, lV, lW, lX, lY, b6 int32
	var lZ, l1, fo, l2, l3, fp, l4, AC, AD, AE, l5, l6, AF, AG, aH, AH int32
	var l7, AI, l8, AJ, AK, fq, l9, ma, fr, d0, AL, Y, fs, mb, mc, ft int32
	var AM, md, AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, d1, me, mf int32
	var fu, AY, AZ, aI, A0, mg, A1, mh, A2, A3, bh, mi, mj, d2, mk, O int32
	var ml, mm, fv, A4, mn, mo, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be int32
	var Bf, d3, Bg, fw, d4, mp, aJ, b7, fx, mq, mr, ms, mt, mu, mv, Bh int32
	var Bi, Bj, mw, mx, Bk, Bl, cJ, Bm, my, Bn, mz, Bo, Bp, P, fy, mA int32
	var mB, fz, mC, Bq, Br, cK, mD, Bs, mE, Bt, mF, Bu, Bv, b8, fA, mG int32
	var mH, mI, Bw, Bx, b9, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, By, Bz int32
	var BA, mS, mT, mU, fB, BB, BC, aK, BD, mV, BE, mW, BF, BG, G, mX int32
	var mY, mZ, fC, m0, BH, BI, aL, BJ, m1, BK, m2, BL, BM, fD, m3, m4 int32
	var BN, BO, BP, ca, m5, m6, fE, m7, m8, m9, na, nb, nc, nd, ne, BQ int32
	var BR, BS, nf, ng, BT, BU, cL, BV, nh, BW, ni, BX, BY, cb, fF, fG int32
	var nj, nk, nl, cc, nm, nn, no, np, BZ, B0, B1, nq, nr, ns, nt, B2 int32
	var B3, B4, B5, nu, nv, B6, B7, B8, B9, fH, nw, Ca, Cb, Cc, Cd, nx int32
	var cM, Ce, Cf, Cg, Ch, bi, Ci, ny, nz, Cj, Ck, Cl, nA, nB, nC, cN int32
	var Cm, Cn, aM, Co, nD, Cp, nE, Cq, Cr, ac, nF, nG, Cs, Ct, Cu, Cv int32
	var nH, nI, nJ, nK, nL, Cw, Cx, aN, Cy, nM, Cz, nN, CA, CB, fI, nO int32
	var nP, bj, nQ, fJ, CC, CD, cd, CE, CF, cO, CG, nR, CH, nS, CI, CJ int32
	var ce, fK, nT, nU, nV, cP, nW, nX, nY, nZ, CK, CL, cf, n0, n1, fL int32
	var n2, n3, n4, n5, n6, CM, CN, CO, n7, n8, n9, CP, CQ, aO, d5, fM int32
	var CR, CS, aP, CT, oa, CU, ob, CV, CW, cg, oc, od, cQ, oe, of, CX int32
	var ch, CY, og, oh, oi, oj, ok, ol, CZ, C0, C1, om, on, oo, C2, C3 int32
	var ci, C4, C5, C6, cj, op, oq, or, os, C7, C8, C9, ot, ou, fN, Da int32
	var Db, af, Dc, Dd, De, Df, ov, ow, ox, oy, oz, Dg, Dh, ck, oA, oB int32
	var Di, Dj, Dk, oC, oD, Dl, Dm, aQ, Dn, oE, Do, oF, Dp, Dq, bk, oG int32
	var oH, oI, Dr, Ds, oJ, oK, oL, d6, d7, Dt, Du, cl, Dv, Dw, cR, Dx int32
	var ag, Dy, oM, oN, oO, oP, oQ, Dz, DA, oR, cS, DB, DC, Z, fO, DD int32
	var oS, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, d8, oT, oU, DP int32
	var DQ, cT, fP, oV, oW, oX, DR, cU, oY, oZ, fQ, o0, o1, fR, DS, DT int32
	var ah, o2, o3, o4, o5, fS, DU, DV, DW, DX, o6, o7, o8, o9, pa, DY int32
	var DZ, cm, pb, pc, D0, D1, D2, pd, pe, D3, D4, aR, D5, pf, D6, pg int32
	var D7, D8, bl, ph, pi, pj, D9, Ea, pk, pl, pm, pn, fT, Eb, Ec, aS int32
	var Ed, Ee, aT, Ef, po, Eg, pp, Eh, Ei, fU, pq, pr, fV, ps, Ej, Ek int32
	var pt, El, Em, En, cn, fW, pu, fX, pv, pw, px, co, py, pz, pA, pB int32
	var pC, pD, Eo, Ep, Eq, pE, pF, pG, cV, Er, Es, Et, Eu, bm, Ev, pH int32
	var pI, Ew, Ex, Ey, pJ, pK, fY, fZ, Ez, EA, cW, cp, pL, pM, pN, pO int32
	var EB, EC, ED, pP, pQ, pR, f0, EE, EF, ai, EG, EH, EI, EJ, pS, pT int32
	var pU, pV, EK, y, pW, pX, pY, aj, pZ, p0, EL, EM, p1, EN, EO, EP int32
	var EQ, p2, p3, ER, ES, ET, p4, p5, EU, EV, bn, f1, p6, EW, EX, cq int32
	var cr, p7, p8, p9, qa, qb, qc, EY, EZ, E0, qd, qe, E1, E2, aU, qf int32
	var E3, E4, qg, E5, E6, E7, aV, qh, qi, E8, E9, cs, qj, Fa, Fb, Fc int32
	var qk, ql, qm, qn, qo, Fd, Fe, ct, qp, Ff, Fg, Fh, qq, qr, qs, Fi int32
	var Fj, cu, qt, Fk, Fl, Fm, qu, qv, qw, qx, qy, qz, qA, f2, Fn, qB int32
	var Fo, Fp, qC, qD, qE, cX, Fq, Fr, Fs, Ft, bo, Fu, qF, qG, Fv, Fw int32
	var Fx, qH, qI, qJ, cY, Fy, Fz, FA, FB, bp, FC, qK, qL, FD, FE, FF int32
	var qM, qN, qO, cZ, FG, FH, FI, FJ, bq, FK, qP, qQ, FL, FM, FN, qR int32
	var qS, qT, c0, FO, FP, FQ, FR, br, FS, qU, qV, FT, FU, FV, qW, qX int32
	var qY, c1, FW, FX, FY, FZ, bs, F0, qZ, q0, F1, F2, F3, q1, q2, q3 int32
	var c2, F4, F5, F6, F7, bt, F8, q4, q5, F9, Ga, Gb, q6, q7, q8, c3 int32
	var Gc, Gd, Ge, Gf, bu, Gg, q9, ra, Gh, Gi, Gj, rb, rc, rd, c4, Gk int32
	var Gl, Gm, Gn, bv, Go, re, rf, Gp, Gq, Gr, rg, rh, ri, c5, Gs, Gt int32
	var Gu, Gv, bw, Gw, rj, rk, Gx, Gy, Gz, rl, rm, rn, c6, GA, GB, GC int32
	var GD, bx, GE, ro, rp, GF, GG, GH, rq, rr, rs, c7, GI, GJ, GK, GL int32
	var by, GM, rt, ru, GN, GO, GP, rv, rw, rx, c8, GQ, GR, GS, GT, bz int32
	var GU, ry, rz, GV, GW, GX, rA, rB, rC, c9, GY, GZ, G4, Ha, bA, Hb int32
	var rD, rE, Hc, Hd, He, rF, rG, rH, da, Hf, Hg, Hh, Hi, aW, Hj, Hk int32
	var f3, rI, rJ, rK, Hl, Hm, Hn, rL, rM, rN, db, Ho, Hp, Hq, Hr, bB int32
	var Hs, rO, rP, Ht, Hu, Hv, rQ, rR, rS, dc, Hw, Hx, Hy, Hz, bC, HA int32
	var rT, rU, HB, HC, HD, rV, rW, rX, dd, HE, HF, HG, HH, bD, HI, rY int32
	var rZ, HJ, HK, HL, r0, r1, r2, de, HM, HN, HO, HP, ak, HQ, df, HR int32
	var HS, r3, HT, HU, dg, r4, r5, r6, HV, HW, r7, r8, HX, HY, HZ, r9 int32
	var sa, sb, dh, H0, H1, H2, H3, al, H4, di, H5, H6, sc, H7, H8, dj int32
	var sd, se, sf, H9, Ia, sg, sh, Ib, Ic, Id, si, sj, sk, dk, Ie, If int32
	var Ig, Ih, bE, Ii, sl, sm, Ij, Ik, Il, sn, so, sp, dl, Im, In, Io int32
	var Ip, bF, Iq, sq, sr, Ir, Is, It, ss, st, su, dm, Iu, Iv, Iw, Ix int32
	var bG, Iy, sv, sw, Iz, IA, IB, sx, sy, sz, dn, IC, ID, IE, IF, bH int32
	var IG, sA, sB, IH, II, IJ, sC, sD, sE, do, IK, IL, IM, IN, bI, IO int32
	var sF, sG, IP, IQ, IR, sH, sI, sJ, dp, IS, IT, IU, IV, bJ, IW, sK int32
	var sL, IX, IY, IZ, sM, sN, sO, dq, I0, I1, I2, I3, bK, I4, sP, sQ int32
	var I5, I6, I7, sR, sS, cv, sT, sU, I8, I9, Ja, sV, sW, d9, ea, eb int32
	var ec, sX, sY, sZ, l, s0, s1, s2, s3, f4, f5, ed, s4, dr, ds, s5 int32
	var s6, f6, cw, cx, cy, ee, ef, eg, eh, s7, at, au, av, aw, s8, f7 int32
	var f8, bL, bM, s9, ta, bN, dt, du, dv, tb, cz, aX, aY, aZ, tc, f9 int32
	var ga, gb, td, bO, bP, te, H, I, J, K, ei, ej, h, i, j, k int32
	var tf, bQ, bR, A, B, C, ek, el, em, en, tg, Q, R, S, T, U int32
	var V, th, ti, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, gc, tj, tk int32
	var eo, ep, eq, er, es, dG, dH, dI, gd, ge, gf, gg, tl, a0, n, o int32
	var v, w, x, d, e, f, g, Jb, Jc, Jd, gh, tm, tn, to, gi, gj int32
	var et, aa, a1, a2, eu, a3, a4, a5, a6, a7, a8, ev, tp, tq, ew, ex int32
	var ey, ez, eA, eB, tr, ts, eC, eD, bS, bT, eE, eF, tt, tu, tv, tw int32
	var ab, cA, cB, ax, eG, tx, ty, tz, tA, Je, tB, Jf, Jg, gk, tC, eH int32
	var Jh, tD, tE, Ji, Jj, Jk, Jl, ay, Jm, Jn, tF, gl, gm int32
	var Jo, Jp, Jq, Jr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tP, xW, x4, Ci, Ev, EQ, Fu, FC, FK, FS, F0, F8, Gg, Go, Gw, GE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GM, GU, Hb, Hj, Hs, HA, HI, HQ, H4, Ii, Iq, Iy, IG, IO, IW, I4
	dJ = 0
	tG = m.G0
	b = tG - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dJ
	tH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[18])))
	if gn == dJ {
		goto cW
	}
	if gn == l0 {
		gl = b
		gm = dJ
		goto aa
	}
	tI = m.G1
	tJ = m.G6
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	m.Env.PyErr_SetString(m, tK, tI+87669)
	a = m.M
	gl = b
	gm = -1
aa:
	m.G0 = gl + 288
	return gm
cW:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gp {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gp + 1
cX:
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[18]))) = l0
	dK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[19]))) = dK
	az = 1
	if dK == 0 {
		aa = az
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < gr {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = gr + 1
cY:
	gs = m.G1
	gt = m.Env.PyImport_AddModuleRef(m, gs+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[20]))) = gt
	if gt == 0 {
		aa = az
		goto h
	}
	gu = m.G1
	gv = m.Env.PyImport_AddModuleRef(m, gu+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[21]))) = gv
	if gv == 0 {
		aa = az
		goto h
	}
	gw = 0
	eI = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[18])))
	tM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[20])))
	tN = m.Env.PyObject_SetAttrString(m, tL, eI+71284, tM)
	a = m.M
	if tN < gw {
		a1 = gw
		a2 = az
		goto k
	}
	tO = m.G7
	eJ = *(*int32)(unsafe.Add(a, uint32(tO)))
	if eJ&-65536 == 51314688 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(eJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(eJ)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eK + 40033
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK + 38923
	gx = b + 80
	tP = m.Env.PyOS_snprintf(m, gx, int32(200), eK+58098, b+32)
	a = m.M
	eL = 0
	tQ = m.Env.PyErr_WarnEx(m, eL, gx, int32(1))
	a = m.M
	if eL <= tQ {
		goto ab
	}
	dL = 0
	a3 = eL
	a4 = 1
	a5 = dL
	a6 = dL
	a7 = dL
	a8 = dL
s:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ev == 0 {
		goto L
	}
	tp = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < tp {
		goto L
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = tq
	if tq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
L:
	if a3 == 0 {
		eC = b
		eD = a4
		bS = a5
		bT = a6
		eE = a7
		eF = a8
		goto M
	}
	ew = a3
	ex = a4
	ey = a5
	ez = a6
	eA = a7
	eB = a8
cZ:
	tr = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < tr {
		eC = b
		eD = ex
		bS = ey
		bT = ez
		eE = eA
		eF = eB
		goto M
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ts
	if ts != 0 {
		eC = b
		eD = ex
		bS = ey
		bT = ez
		eE = eA
		eF = eB
		goto M
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	eC = b
	eD = ex
	bS = ey
	bT = ez
	eE = eA
	eF = eB
M:
	if bS == 0 {
		goto N
	}
	tt = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tt {
		goto N
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tu
	if tu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
N:
	if bT == 0 {
		goto O
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tv {
		goto O
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tw
	if tw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
O:
	ab = eC
	cA = eD
	cB = eF
	ax = eE
v:
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if eG == 0 {
		goto P
	}
	tx = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < tx {
		goto P
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = ty
	if ty != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
P:
	if ax == 0 {
		goto Q
	}
	tz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < tz {
		goto Q
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = tA
	if tA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Q:
	Je = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[18])))
	if tB == 0 {
		goto c0
	}
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[19])))
	if cB^1|base.B2i32(Jg == 0) != 0 {
		eH = tB
		goto c1
	}
	gk = m.G1
	Fn7350(m, gk+40028, cA, gk+2462)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[18])))
	if tC == 0 {
		ay = ab
		goto l
	}
	eH = tC
c1:
	Jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[18]))) = 0
	tD = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < tD {
		ay = ab
		goto l
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = tE
	if tE != 0 {
		ay = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	ay = ab
l:
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[18])))
	if Jn != 0 {
		goto c2
	}
	tF = -1
c3:
	gl = ay
	gm = tF
	goto aa
k:
	eu = 0
	a3 = a1
	a4 = a2
	a5 = eu
	a6 = eu
	a7 = eu
	a8 = eu
	goto s
h:
	a1 = 0
	a2 = aa
	goto k
ab:
	eM = 0
	tR = m.G1
	gy = m.Env.PyTuple_New(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[22]))) = gy
	if gy == eM {
		a1 = eM
		a2 = az
		goto k
	}
	eN = 0
	gz = m.G1
	gA = m.Env.PyBytes_FromStringAndSize(m, gz+89434, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[23]))) = gA
	if gA == eN {
		a1 = eN
		a2 = az
		goto k
	}
	eO = 0
	gB = m.G1
	gC = m.Env.PyUnicode_FromStringAndSize(m, gB+89434, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[24]))) = gC
	if gC == eO {
		a1 = eO
		a2 = az
		goto k
	}
	eP = 0
	L = m.Env.PyBytes_FromStringAndSize(m, eP, int32(7807))
	a = m.M
	if L == eP {
		a1 = eP
		a2 = az
		goto k
	}
	cC = L + 16
	gD = 0
	gE = gD
	eQ = gD
c4:
	tS = m.G1
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(tS+420640+eQ))))
	bU = gE
	dM = tT | 65280
	a9 = eQ + 1
c5:
	if dM&1 == 0 {
		goto c6
	}
	tU = m.G1
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(tU+420640+a9))))
	*(*uint8)(unsafe.Add(a, uint32(cC+bU))) = uint8(tV)
	gF = 1
	dO = bU + gF
	dP = a9 + gF
c7:
	if 7807 <= uint32(dO) {
		goto c8
	}
	if dM&512 == 0 {
		gE = dO
		eQ = dP
		goto c4
	}
	bU = dO
	dM = int32(uint32(dM) >> 1)
	a9 = dP
	goto c5
c8:
	if dP != 5159 {
		goto c9
	}
	eV = 0
	eW = eV
	dQ = eV
	eX = eV
da:
	tZ = m.G1
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(tZ+419088+dQ))))
	gJ = t0 & 127
	gK = 0
	dR = m.Env.PyUnicode_DecodeUTF8(m, cC+eW, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dR
	if dR == gK {
		dS = dR
		goto ac
	}
	if uint32(eX) < 65 {
		dS = dR
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dS = t1
ac:
	if dS != 0 {
		goto db
	}
	gL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gL {
		goto ad
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gM
	if gM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	a1 = 0
	a2 = 1
	goto k
c6:
	gG = a9 + 2
	tW = m.G1
	gH = tW + 420640 + a9
	gI = int32(*(*int8)(unsafe.Add(a, uint32(gH))))
	eR = gI & 255
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(gH+1))))
	if gI <= -1 {
		goto dc
	}
	eS = gG
	eT = eR
	dN = cD
ae:
	eU = dN + 3
	if eU == 0 {
		goto dd
	}
	base.MemoryCopy(m, cC+bU, cC+(bU-(eT+dN))+-3, eU)
dd:
	dO = eU + bU
	dP = eS
	goto c7
dc:
	if !(base.I32_extend8_s(cD) < 0) {
		eS = gG
		eT = cD<<2&384 + eR
		dN = cD & 31
		goto ae
	}
	tX = m.G1
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(tX+420640+a9+2))))
	eS = a9 + 3
	eT = cD<<7&16256 + eR
	dN = tY
	goto ae
R:
	et = 0
	a3 = et
	a4 = gi
	a5 = et
	a6 = gj
	a7 = et
	a8 = et
	goto s
af:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	a1 = 0
	a2 = to
	goto k
c9:
	Jb = m.G1
	Jc = m.G6
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)))
	m.Env.PyErr_SetString(m, Jd, Jb+57320)
	a = m.M
	gh = 1
	tm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tm {
		gi = gh
		gj = 0
		goto R
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tn
	if tn != 0 {
		gi = gh
		gj = 0
		goto R
	}
	to = gh
	goto af
de:
	eY = gN
	dT = -120
df:
	gP = m.G1
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(gP+420512+dT+120))))
	gQ = t3 & 1023
	gR = m.Env.PyBytes_FromStringAndSize(m, cC+eY, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gP+815476+dT+1820))) = gR
	if gR != 0 {
		goto dg
	}
	eZ = 1
	gS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gS {
		gi = eZ
		gj = 0
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gT
	gU = 0
	if gT == gU {
		to = eZ
		goto af
	}
	dG = 0
	dH = eZ
	dI = gU
B:
	gd = dG
	ge = dH
	gf = 0
	gg = dI
ag:
	tl = 0
	a3 = gd
	a4 = ge
	a5 = gf
	a6 = tl
	a7 = tl
	a8 = gg
	goto s
db:
	t2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(t2+815476+dQ+288))) = dS
	gN = eW + gJ
	gO = eX + 1
	if gO != 353 {
		eW = gN
		dQ = dQ + 4
		eX = gO
		goto da
	}
	goto de
a:
	a3 = d
	a4 = e
	a5 = f
	a6 = g
	a7 = 0
	a8 = 1
	goto s
e:
	d = v
	e = w
	f = x
	g = 0
	goto a
d:
	v = n
	w = o
	x = 0
	goto e
m:
	n = a0
	o = 1
	goto d
dh:
	gW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gW {
		goto ah
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gX
	if gX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	e0 = 288
di:
	am = 1
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4+815476+e0)))
	t6 = m.Env.PyObject_Hash(m, t5)
	a = m.M
	if t6 == -1 {
		aa = am
		goto h
	}
	gY = e0 + 4
	if gY != 1820 {
		e0 = gY
		goto di
	}
	t7 = m.G1
	gZ = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[25]))) = gZ
	if gZ == 0 {
		aa = am
		goto h
	}
	t8 = m.G1
	g0 = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[26]))) = g0
	if g0 == 0 {
		aa = am
		goto h
	}
	t9 = m.G1
	g1 = m.Env.PyLong_FromLongLong(m, int64(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[27]))) = g1
	if g1 == 0 {
		aa = am
		goto h
	}
	ua = m.G1
	g2 = m.Env.PyLong_FromLongLong(m, int64(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[28]))) = g2
	if g2 == 0 {
		aa = am
		goto h
	}
	ub = m.G1
	g3 = m.Env.PyLong_FromLongLong(m, int64(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[29]))) = g3
	if g3 == 0 {
		aa = am
		goto h
	}
	uc = m.G1
	g4 = m.Env.PyLong_FromLongLong(m, int64(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[30]))) = g4
	if g4 == 0 {
		aa = am
		goto h
	}
	ud = m.G1
	g5 = m.Env.PyLong_FromLongLong(m, int64(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[31]))) = g5
	if g5 == 0 {
		aa = am
		goto h
	}
	ue = m.G1
	g6 = m.Env.PyLong_FromLongLong(m, int64(9223372036854775807))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[32]))) = g6
	if g6 == 0 {
		aa = am
		goto h
	}
	dU = 0
	uf = m.Env.PyErr_Occurred(m)
	a = m.M
	if uf != 0 {
		a0 = dU
		goto m
	}
	ug = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ug
	g7 = 1
	cE = m.Env.PyTuple_Pack(m, g7, b+16)
	a = m.M
	if cE == 0 {
		goto dj
	}
	g8 = m.G1
	g9 = Fn7329(m, 0, g8+706928, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[33]))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ha {
		hc = g9
		goto dk
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hb
	if hb != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dl:
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[33])))
	hc = ui
dk:
	if hc != 0 {
		goto dm
	}
dj:
	uj = m.Env.PyErr_Occurred(m)
	a = m.M
	if uj != 0 {
		n = dU
		o = g7
		goto d
	}
dm:
	uk = m.Env.PyErr_Occurred(m)
	a = m.M
	if uk != 0 {
		a0 = dU
		goto m
	}
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[34])))
	if um == 0 {
		goto ai
	}
	hd = 0
	e1 = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[18])))
	uo = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[35])))
	up = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[36])))
	uq = m.Env.PyObject_SetAttr(m, un, uo, up)
	a = m.M
	if hd <= uq {
		goto ai
	}
	v = 0
	w = 1
	x = hd
	goto e
dg:
	gV = dT + 4
	if gV != 0 {
		eY = eY + gQ
		dT = gV
		goto df
	}
	goto dh
ai:
	e2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if e2 == 0 {
		a0 = dU
		goto m
	}
	ur = m.G1
	us = m.Env.PyDict_GetItemString(m, e2, ur+40033)
	a = m.M
	if us != 0 {
		goto dn
	}
	he = 0
	hf = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[18])))
	uu = m.Env.PyDict_SetItemString(m, e2, hf+40033, ut)
	a = m.M
	if uu < he {
		a0 = he
		goto m
	}
dn:
	hg = 0
	uv = Fn7330(m)
	a = m.M
	if uv < hg {
		a0 = hg
		goto m
	}
	hh = 0
	uw = Fn7331(m)
	a = m.M
	if uw < hh {
		a0 = hh
		goto m
	}
	hi = 0
	ux = Fn7332(m)
	a = m.M
	if ux < hi {
		a0 = hi
		goto m
	}
	hj = 0
	uy = Fn7333(m)
	a = m.M
	if uy < hj {
		a0 = hj
		goto m
	}
	hk = 0
	cF = 1
	uz = Fn7334(m)
	a = m.M
	if !(hk <= uz) {
		e3 = 0
		a3 = hk
		a4 = 1
		a5 = e3
		a6 = e3
		a7 = e3
		a8 = cF
		goto s
	}
	e4 = 0
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[37])))
	bV = Fn7335(m, uB, e4, e4)
	a = m.M
	if bV == 0 {
		dG = e4
		dH = 3
		dI = cF
		goto B
	}
	hl = 0
	hm = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[19])))
	uD = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[37])))
	uE = m.Env.PyDict_SetItem(m, uC, uD, bV)
	a = m.M
	if hl <= uE {
		goto do
	}
	A = 3
	B = hl
	C = bV
f:
	ek = A
	el = 0
	em = B
	en = C
S:
	tg = 0
	Q = ek
	R = el
	S = em
	T = tg
	U = tg
	V = en
i:
	th = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < th {
		dw = Q
		dx = R
		dy = S
		dz = T
		dA = U
		goto T
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ti
	if ti != 0 {
		dw = Q
		dx = R
		dy = S
		dz = T
		dA = U
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	dw = Q
	dx = R
	dy = S
	dz = T
	dA = U
T:
	if dA == 0 {
		goto dp
	}
	dB = dw
	dC = dx
	dD = dy
	dE = dz
	dF = dA
aj:
	gc = 0
	tj = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < tj {
		eo = dB
		ep = dC
		eq = gc
		er = dD
		es = dE
		goto U
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = tk
	if tk != 0 {
		eo = dB
		ep = dC
		eq = gc
		er = dD
		es = dE
		goto U
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	eo = dB
	ep = dC
	eq = gc
	er = dD
	es = dE
U:
	a3 = es
	a4 = eo
	a5 = ep
	a6 = eq
	a7 = er
	a8 = cF
	goto s
dp:
	eo = dw
	ep = dx
	eq = 0
	er = dy
	es = dz
	goto U
do:
	hn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hn {
		goto ak
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ho
	if ho != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ak:
	e5 = 0
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[38])))
	bW = Fn7335(m, uG, e5, e5)
	a = m.M
	if bW == 0 {
		dG = e5
		dH = 4
		dI = cF
		goto B
	}
	hp = 0
	hq = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[19])))
	uI = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[38])))
	uJ = m.Env.PyDict_SetItem(m, uH, uI, bW)
	a = m.M
	if !(hp <= uJ) {
		A = 4
		B = hp
		C = bW
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hr {
		goto al
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hs
	if hs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
al:
	e6 = 0
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[39])))
	bX = Fn7335(m, uL, e6, e6)
	a = m.M
	if bX == 0 {
		dG = e6
		dH = 5
		dI = cF
		goto B
	}
	ht = 0
	hu = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[19])))
	uN = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[39])))
	uO = m.Env.PyDict_SetItem(m, uM, uN, bX)
	a = m.M
	if !(ht <= uO) {
		A = 5
		B = ht
		C = bX
		goto f
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hv {
		goto am
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hw
	if hw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
am:
	hx = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uP
	uQ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[41])))
	ba = Fn7335(m, uQ, b+80, 1)
	a = m.M
	if ba == 0 {
		n = 0
		o = 6
		goto d
	}
	hy = 6
	uR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[40])))
	bY = Fn7336(m, ba, hz)
	a = m.M
	if bY == 0 {
		bQ = hy
		bR = ba
		goto o
	}
	hA = 0
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[19])))
	uU = m.Env.PyDict_SetItem(m, uT, hz, bY)
	a = m.M
	if uU < hA {
		at = hy
		au = hA
		av = bY
		aw = ba
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hB {
		goto an
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hC
	if hC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
an:
	hD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hD {
		goto ao
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hE
	if hE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	bb = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uV
	Jo = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = Jo
	uW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = uW
	Jp = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Jp
	Jq = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Jr
	uX = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uX
	bZ = Fn7337(m, b+80, 11)
	a = m.M
	if bZ != 0 {
		goto dq
	}
	n = 0
	o = 8
	goto d
o:
	A = bQ
	B = 0
	C = bR
	goto f
b:
	tf = 0
	Q = h
	R = tf
	S = i
	T = tf
	U = j
	V = k
	goto i
C:
	h = 29
	i = ei
	j = ej
	k = c
	goto b
g:
	dB = H
	dC = I
	dD = 0
	dE = J
	dF = K
	goto aj
p:
	te = 0
	H = bO
	I = te
	J = te
	K = bP
	goto g
V:
	td = 0
	dw = f9
	dx = td
	dy = ga
	dz = td
	dA = gb
	goto T
n:
	tc = 0
	Q = aX
	R = tc
	S = aY
	T = tc
	U = W
	V = aZ
	goto i
t:
	aX = 153
	aY = cz
	aZ = D
	goto n
w:
	tb = 0
	Q = dt
	R = tb
	S = tb
	T = du
	U = W
	V = dv
	goto i
q:
	dt = 162
	du = bN
	dv = E
	goto w
ap:
	n = ta
	o = 175
	goto d
r:
	s9 = 0
	d = s9
	e = bL
	f = s9
	g = bM
	goto a
W:
	h = dW
	i = 0
	j = f7
	k = f8
	goto b
j:
	s8 = 0
	Q = at
	R = s8
	S = s8
	T = au
	U = av
	V = aw
	goto i
dq:
	hF = 0
	hG = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[19])))
	uZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[49])))
	u0 = m.Env.PyDict_SetItem(m, uY, uZ, bZ)
	a = m.M
	if !(hF <= u0) {
		A = 8
		B = hF
		C = bZ
		goto f
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hH {
		goto aq
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hI
	if hI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	hJ = 0
	ad = m.Env.PySet_New(m, hJ)
	a = m.M
	if ad == 0 {
		n = hJ
		o = 24
		goto d
	}
	hK = 0
	hL = 24
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[50])))
	u3 = m.Env.PySet_Add(m, ad, u2)
	a = m.M
	if u3 < hK {
		A = hL
		B = hK
		C = ad
		goto f
	}
	hM = 0
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[51])))
	u6 = m.Env.PySet_Add(m, ad, u5)
	a = m.M
	if u6 < hM {
		cw = hL
		cx = hM
		cy = ad
		goto u
	}
	hN = 0
	hO = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[19])))
	u8 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[52])))
	u9 = m.Env.PyDict_SetItem(m, u7, u8, ad)
	a = m.M
	if hN <= u9 {
		goto dr
	}
	A = 23
	B = hN
	C = ad
	goto f
D:
	s7 = 0
	Q = ee
	R = s7
	S = ef
	T = eg
	U = s7
	V = eh
	goto i
u:
	ee = cw
	ef = 0
	eg = cx
	eh = cy
	goto D
dr:
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hP {
		goto ar
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hQ
	if hQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ar:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = 0
		o = 29
		goto d
	}
	an = 30
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		bQ = an
		bR = c
		goto o
	}
	hR = 0
	hS = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[53])))
	vb = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[54])))
	vc = m.Env.PyDict_SetItem(m, p, va, vb)
	a = m.M
	if vc < hR {
		h = an
		i = hR
		j = p
		k = c
		goto b
	}
	hT = 0
	hU = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[55])))
	ve = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[56])))
	vf = m.Env.PyDict_SetItem(m, p, vd, ve)
	a = m.M
	if vf < hT {
		h = an
		i = hT
		j = p
		k = c
		goto b
	}
	hV = 0
	hW = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[57])))
	vh = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[58])))
	vi = m.Env.PyDict_SetItem(m, p, vg, vh)
	a = m.M
	if vi < hV {
		h = an
		i = hV
		j = p
		k = c
		goto b
	}
	hX = 0
	hY = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[59])))
	vk = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[60])))
	vl = m.Env.PyDict_SetItem(m, p, vj, vk)
	a = m.M
	if vl < hX {
		h = an
		i = hX
		j = p
		k = c
		goto b
	}
	hZ = 0
	h0 = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[61])))
	vn = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[62])))
	vo = m.Env.PyDict_SetItem(m, p, vm, vn)
	a = m.M
	if vo < hZ {
		h = an
		i = hZ
		j = p
		k = c
		goto b
	}
	h1 = 0
	h2 = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[63])))
	vq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[64])))
	vr = m.Env.PyDict_SetItem(m, p, vp, vq)
	a = m.M
	if vr < h1 {
		h = an
		i = h1
		j = p
		k = c
		goto b
	}
	h3 = 0
	h4 = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[65])))
	vt = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[66])))
	vu = m.Env.PyDict_SetItem(m, p, vs, vt)
	a = m.M
	if vu < h3 {
		h = an
		i = h3
		j = p
		k = c
		goto b
	}
	h5 = 0
	h6 = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[67])))
	vw = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[68])))
	vx = m.Env.PyDict_SetItem(m, p, vv, vw)
	a = m.M
	if vx < h5 {
		at = an
		au = h5
		av = p
		aw = c
		goto j
	}
	h7 = 0
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[69])))
	vA = m.Env.PyDict_SetItem(m, c, vz, p)
	a = m.M
	if vA < h7 {
		ei = h7
		ej = p
		goto C
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h8 {
		goto as
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h9
	if h9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	ao = 42
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		bQ = ao
		bR = c
		goto o
	}
	ia = 0
	ib = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[53])))
	vC = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[70])))
	vD = m.Env.PyDict_SetItem(m, q, vB, vC)
	a = m.M
	if vD < ia {
		h = ao
		i = ia
		j = q
		k = c
		goto b
	}
	ic = 0
	id = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[55])))
	vF = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[71])))
	vG = m.Env.PyDict_SetItem(m, q, vE, vF)
	a = m.M
	if vG < ic {
		h = ao
		i = ic
		j = q
		k = c
		goto b
	}
	ie = 0
	ig = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[57])))
	vI = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[71])))
	vJ = m.Env.PyDict_SetItem(m, q, vH, vI)
	a = m.M
	if vJ < ie {
		h = ao
		i = ie
		j = q
		k = c
		goto b
	}
	ih = 0
	ii = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[59])))
	vL = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[71])))
	vM = m.Env.PyDict_SetItem(m, q, vK, vL)
	a = m.M
	if vM < ih {
		h = ao
		i = ih
		j = q
		k = c
		goto b
	}
	ij = 0
	ik = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[61])))
	vO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[72])))
	vP = m.Env.PyDict_SetItem(m, q, vN, vO)
	a = m.M
	if vP < ij {
		h = ao
		i = ij
		j = q
		k = c
		goto b
	}
	il = 0
	im = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[63])))
	vR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[72])))
	vS = m.Env.PyDict_SetItem(m, q, vQ, vR)
	a = m.M
	if vS < il {
		h = ao
		i = il
		j = q
		k = c
		goto b
	}
	in = 0
	io = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[65])))
	vU = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[66])))
	vV = m.Env.PyDict_SetItem(m, q, vT, vU)
	a = m.M
	if vV < in {
		h = ao
		i = in
		j = q
		k = c
		goto b
	}
	ip = 0
	iq = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[67])))
	vX = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[68])))
	vY = m.Env.PyDict_SetItem(m, q, vW, vX)
	a = m.M
	if vY < ip {
		at = ao
		au = ip
		av = q
		aw = c
		goto j
	}
	ir = 0
	vZ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[73])))
	v1 = m.Env.PyDict_SetItem(m, c, v0, q)
	a = m.M
	if v1 < ir {
		ei = ir
		ej = q
		goto C
	}
	is = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < is {
		goto at
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = it
	if it != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	ap = 52
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		bQ = ap
		bR = c
		goto o
	}
	iu = 0
	iv = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[53])))
	v3 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[74])))
	v4 = m.Env.PyDict_SetItem(m, r, v2, v3)
	a = m.M
	if v4 < iu {
		h = ap
		i = iu
		j = r
		k = c
		goto b
	}
	iw = 0
	ix = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[55])))
	v6 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[75])))
	v7 = m.Env.PyDict_SetItem(m, r, v5, v6)
	a = m.M
	if v7 < iw {
		h = ap
		i = iw
		j = r
		k = c
		goto b
	}
	iy = 0
	iz = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[57])))
	v9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[76])))
	wa = m.Env.PyDict_SetItem(m, r, v8, v9)
	a = m.M
	if wa < iy {
		h = ap
		i = iy
		j = r
		k = c
		goto b
	}
	iA = 0
	iB = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[59])))
	wc = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[76])))
	wd = m.Env.PyDict_SetItem(m, r, wb, wc)
	a = m.M
	if wd < iA {
		h = ap
		i = iA
		j = r
		k = c
		goto b
	}
	iC = 0
	iD = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[61])))
	wf = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[77])))
	wg = m.Env.PyDict_SetItem(m, r, we, wf)
	a = m.M
	if wg < iC {
		h = ap
		i = iC
		j = r
		k = c
		goto b
	}
	iE = 0
	iF = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[63])))
	wi = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[77])))
	wj = m.Env.PyDict_SetItem(m, r, wh, wi)
	a = m.M
	if wj < iE {
		h = ap
		i = iE
		j = r
		k = c
		goto b
	}
	iG = 0
	iH = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[65])))
	wl = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[78])))
	wm = m.Env.PyDict_SetItem(m, r, wk, wl)
	a = m.M
	if wm < iG {
		h = ap
		i = iG
		j = r
		k = c
		goto b
	}
	iI = 0
	iJ = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[67])))
	wo = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[68])))
	wp = m.Env.PyDict_SetItem(m, r, wn, wo)
	a = m.M
	if wp < iI {
		at = ap
		au = iI
		av = r
		aw = c
		goto j
	}
	iK = 0
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[79])))
	ws = m.Env.PyDict_SetItem(m, c, wr, r)
	a = m.M
	if ws < iK {
		ei = iK
		ej = r
		goto C
	}
	iL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iL {
		goto au
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iM
	if iM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	aq = 80
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		bQ = aq
		bR = c
		goto o
	}
	iN = 0
	iO = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[53])))
	wu = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[54])))
	wv = m.Env.PyDict_SetItem(m, s, wt, wu)
	a = m.M
	if wv < iN {
		h = aq
		i = iN
		j = s
		k = c
		goto b
	}
	iP = 0
	iQ = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[55])))
	wx = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[56])))
	wy = m.Env.PyDict_SetItem(m, s, ww, wx)
	a = m.M
	if wy < iP {
		h = aq
		i = iP
		j = s
		k = c
		goto b
	}
	iR = 0
	iS = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[57])))
	wA = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[58])))
	wB = m.Env.PyDict_SetItem(m, s, wz, wA)
	a = m.M
	if wB < iR {
		h = aq
		i = iR
		j = s
		k = c
		goto b
	}
	iT = 0
	iU = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[59])))
	wD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[60])))
	wE = m.Env.PyDict_SetItem(m, s, wC, wD)
	a = m.M
	if wE < iT {
		h = aq
		i = iT
		j = s
		k = c
		goto b
	}
	iV = 0
	iW = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[61])))
	wG = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[62])))
	wH = m.Env.PyDict_SetItem(m, s, wF, wG)
	a = m.M
	if wH < iV {
		h = aq
		i = iV
		j = s
		k = c
		goto b
	}
	iX = 0
	iY = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[63])))
	wJ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[64])))
	wK = m.Env.PyDict_SetItem(m, s, wI, wJ)
	a = m.M
	if wK < iX {
		h = aq
		i = iX
		j = s
		k = c
		goto b
	}
	iZ = 0
	i0 = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[65])))
	wM = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[66])))
	wN = m.Env.PyDict_SetItem(m, s, wL, wM)
	a = m.M
	if wN < iZ {
		h = aq
		i = iZ
		j = s
		k = c
		goto b
	}
	i1 = 0
	i2 = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[67])))
	wP = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[68])))
	wQ = m.Env.PyDict_SetItem(m, s, wO, wP)
	a = m.M
	if wQ < i1 {
		at = aq
		au = i1
		av = s
		aw = c
		goto j
	}
	i3 = 0
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[80])))
	wT = m.Env.PyDict_SetItem(m, c, wS, s)
	a = m.M
	if wT < i3 {
		ei = i3
		ej = s
		goto C
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i4 {
		goto av
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i5
	if i5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	ar = 92
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bQ = ar
		bR = c
		goto o
	}
	i6 = 0
	i7 = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[53])))
	wV = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[74])))
	wW = m.Env.PyDict_SetItem(m, t, wU, wV)
	a = m.M
	if wW < i6 {
		h = ar
		i = i6
		j = t
		k = c
		goto b
	}
	i8 = 0
	i9 = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[55])))
	wY = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[75])))
	wZ = m.Env.PyDict_SetItem(m, t, wX, wY)
	a = m.M
	if wZ < i8 {
		h = ar
		i = i8
		j = t
		k = c
		goto b
	}
	ja = 0
	jb = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[57])))
	w1 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[76])))
	w2 = m.Env.PyDict_SetItem(m, t, w0, w1)
	a = m.M
	if w2 < ja {
		h = ar
		i = ja
		j = t
		k = c
		goto b
	}
	jc = 0
	jd = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[59])))
	w4 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[76])))
	w5 = m.Env.PyDict_SetItem(m, t, w3, w4)
	a = m.M
	if w5 < jc {
		h = ar
		i = jc
		j = t
		k = c
		goto b
	}
	je = 0
	jf = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[61])))
	w7 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[77])))
	w8 = m.Env.PyDict_SetItem(m, t, w6, w7)
	a = m.M
	if w8 < je {
		h = ar
		i = je
		j = t
		k = c
		goto b
	}
	jg = 0
	jh = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[63])))
	xa = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[77])))
	xb = m.Env.PyDict_SetItem(m, t, w9, xa)
	a = m.M
	if xb < jg {
		h = ar
		i = jg
		j = t
		k = c
		goto b
	}
	ji = 0
	jj = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[65])))
	xd = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[78])))
	xe = m.Env.PyDict_SetItem(m, t, xc, xd)
	a = m.M
	if xe < ji {
		h = ar
		i = ji
		j = t
		k = c
		goto b
	}
	jk = 0
	jl = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[67])))
	xg = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[68])))
	xh = m.Env.PyDict_SetItem(m, t, xf, xg)
	a = m.M
	if xh < jk {
		at = ar
		au = jk
		av = t
		aw = c
		goto j
	}
	jm = 0
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[81])))
	xk = m.Env.PyDict_SetItem(m, c, xj, t)
	a = m.M
	if !(jm <= xk) {
		at = 29
		au = jm
		av = t
		aw = c
		goto j
	}
	jn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jn {
		goto aw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jo
	if jo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	jp = 0
	jq = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[19])))
	xm = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[82])))
	xn = m.Env.PyDict_SetItem(m, xl, xm, c)
	a = m.M
	if !(jp <= xn) {
		A = 28
		B = jp
		C = c
		goto f
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jr {
		goto ax
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	if js != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[37])))
	aA = Fn7338(m, xp)
	a = m.M
	if aA == 0 {
		n = 0
		o = 104
		goto d
	}
	xq = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[83])))
	xr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(xr)+72))
	if ju == 0 {
		goto ds
	}
	xs = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, aA, jt)
	a = m.M
	bc = xs
dt:
	if bc != 0 {
		goto du
	}
	A = 104
	B = 0
	C = aA
	goto f
ds:
	xt = m.Env.PyObject_GetAttr(m, aA, jt)
	a = m.M
	bc = xt
	goto dt
du:
	jv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jv {
		goto ay
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jw
	if jw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	jx = 0
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[79])))
	jy = Fn7339(m, bc, xv)
	a = m.M
	if !(jx <= jy) {
		H = 104
		I = 0
		J = jx
		K = bc
		goto g
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jz {
		goto az
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jA
	if jA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
az:
	xw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[82])))
	z = Fn7338(m, xx)
	a = m.M
	if jy == 0 {
		goto dv
	}
	if z != 0 {
		goto dw
	}
	n = 0
	o = 105
	goto d
x:
	cG = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[84])))
	xT = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[85])))
	xU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[19])))
	xV = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[86])))
	bd = Fn7341(m, cG+706448, xS, xT, xU, xV)
	a = m.M
	if bd != 0 {
		goto dx
	}
	n = 0
	o = 109
	goto d
aA:
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
	goto x
dv:
	if z != 0 {
		goto dy
	}
	n = 0
	o = 107
	goto d
dw:
	jB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	xy = m.G9
	xz = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[81])))
	if jB == xy {
		goto dz
	}
	xA = m.G22
	if jB != xA {
		goto dA
	}
dz:
	xB = Fn7340(m, z, jC)
	a = m.M
	aB = xB
dB:
	if aB != 0 {
		goto dC
	}
	bO = 105
	bP = z
	goto p
dA:
	xC = m.Env.PyObject_GetItem(m, z, jC)
	a = m.M
	aB = xC
	goto dB
dC:
	jD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jD {
		goto aB
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jE
	if jE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	jF = 105
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[82])))
	b0 = Fn7338(m, xE)
	a = m.M
	if b0 == 0 {
		jG = 0
		ek = jF
		el = jG
		em = jG
		en = aB
		goto S
	}
	jH = 0
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[87])))
	xH = m.Env.PyObject_SetItem(m, b0, xG, aB)
	a = m.M
	if !(jH <= xH) {
		jI = 0
		Q = jF
		R = jI
		S = jI
		T = jH
		U = b0
		V = aB
		goto i
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jJ {
		goto aC
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jK
	if jK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aC:
	jL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jL {
		goto x
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jM
	if jM == 0 {
		jY = aB
		goto aA
	}
	goto x
dy:
	jN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	xI = m.G9
	xJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[80])))
	if jN == xI {
		goto dD
	}
	xK = m.G22
	if jN != xK {
		goto dE
	}
dD:
	xL = Fn7340(m, z, jO)
	a = m.M
	aC = xL
dF:
	if aC != 0 {
		goto dG
	}
	jP = 0
	ek = 107
	el = jP
	em = jP
	en = z
	goto S
dE:
	xM = m.Env.PyObject_GetItem(m, z, jO)
	a = m.M
	aC = xM
	goto dF
dG:
	jQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jQ {
		goto aD
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jR
	if jR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[82])))
	b1 = Fn7338(m, xO)
	a = m.M
	if b1 == 0 {
		jS = 0
		H = 107
		I = jS
		J = jS
		K = aC
		goto g
	}
	jT = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[87])))
	xR = m.Env.PyObject_SetItem(m, b1, xQ, aC)
	a = m.M
	if !(jT <= xR) {
		h = 107
		i = jT
		j = aC
		k = b1
		goto b
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jU {
		goto aE
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jV
	if jV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aE:
	jW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jW {
		goto x
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jX
	if jX != 0 {
		goto x
	}
	jY = aC
	goto aA
dx:
	xW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	jZ = 0
	j0 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[19])))
	xY = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[84])))
	xZ = m.Env.PyDict_SetItem(m, xX, xY, bd)
	a = m.M
	if !(jZ <= xZ) {
		H = 109
		I = 0
		J = jZ
		K = bd
		goto g
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j1 {
		goto aF
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j2
	if j2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aF:
	cH = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[88])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[85])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[19])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[89])))
	be = Fn7341(m, cH+706464, x0, x1, x2, x3)
	a = m.M
	if be == 0 {
		n = 0
		o = 114
		goto d
	}
	x4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	j3 = 0
	j4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[19])))
	x6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[88])))
	x7 = m.Env.PyDict_SetItem(m, x5, x6, be)
	a = m.M
	if !(j3 <= x7) {
		H = 114
		I = 0
		J = j3
		K = be
		goto g
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j5 {
		goto aG
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = j6
	if j6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aG:
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[88])))
	e7 = Fn7338(m, x9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e7
	j7 = 1
	j8 = 138
	if e7 == 0 {
		ab = b
		cA = j8
		cB = j7
		ax = 0
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cI = Fn7342(m, e7, b+84, -2147483648)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < j9 {
		goto aH
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = ka
	if ka != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
aH:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	if cI == e9 {
		ab = b
		cA = j8
		cB = j7
		ax = e9
		goto v
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kb {
		goto aI
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kc
	if kc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aI:
	ya = m.G5
	yb = m.G11
	yc = m.G12
	if cI == ya {
		goto dH
	}
	aD = yb
dI:
	kd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kd {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kd + 1
dJ:
	ke = 0
	kf = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[19])))
	ye = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[90])))
	yf = m.Env.PyDict_SetItem(m, yd, ye, aD)
	a = m.M
	if ke <= yf {
		goto dK
	}
	H = 138
	I = 0
	J = ke
	K = aD
	goto g
dH:
	aD = yc
	goto dI
dK:
	kg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kg {
		goto aJ
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kh
	if kh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	ki = 0
	yg = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[90])))
	ae = Fn7338(m, yh)
	a = m.M
	if ae == 0 {
		n = ki
		o = 140
		goto d
	}
	yi = m.G11
	if ae == yi {
		goto aK
	}
	yj = m.G12
	if ae == yj {
		goto aK
	}
	yk = m.G5
	if ae != yk {
		goto dL
	}
aK:
	yl = m.G11
	kl = base.B2i32(ae == yl)
dM:
	km = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < km {
		goto aL
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kn
	if kn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	if kl == 0 {
		goto E
	}
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[82])))
	W = Fn7338(m, yn)
	a = m.M
	if W != 0 {
		goto dN
	}
	n = ki
	o = 141
	goto d
dL:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if kj <= kk {
		kl = kk
		goto dM
	}
	f9 = 140
	ga = kj
	gb = ae
	goto V
E:
	fd = 0
	fe = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[19])))
	zG = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[91])))
	zH = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[92])))
	zI = m.Env.PyDict_SetItem(m, zF, zG, zH)
	a = m.M
	if fd <= zI {
		goto dO
	}
	n = fd
	o = 172
	goto d
dN:
	ko = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ko
	kp = 0
	if ko == 0 {
		H = 143
		I = 0
		J = kp
		K = W
		goto g
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		H = 144
		I = 0
		J = kp
		K = W
		goto g
	}
	kq = 0
	bf = 144
	kr = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[53])))
	yp = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[93])))
	yq = m.Env.PyDict_SetItem(m, u, yo, yp)
	a = m.M
	if yq < kq {
		aX = bf
		aY = kq
		aZ = u
		goto n
	}
	ks = 0
	kt = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[55])))
	ys = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[93])))
	yt = m.Env.PyDict_SetItem(m, u, yr, ys)
	a = m.M
	if yt < ks {
		aX = bf
		aY = ks
		aZ = u
		goto n
	}
	ku = 0
	kv = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[57])))
	yv = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[94])))
	yw = m.Env.PyDict_SetItem(m, u, yu, yv)
	a = m.M
	if yw < ku {
		aX = bf
		aY = ku
		aZ = u
		goto n
	}
	kw = 0
	kx = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[59])))
	yy = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[94])))
	yz = m.Env.PyDict_SetItem(m, u, yx, yy)
	a = m.M
	if yz < kw {
		aX = bf
		aY = kw
		aZ = u
		goto n
	}
	ky = 0
	kz = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[61])))
	yB = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[95])))
	yC = m.Env.PyDict_SetItem(m, u, yA, yB)
	a = m.M
	if yC < ky {
		aX = bf
		aY = ky
		aZ = u
		goto n
	}
	kA = 0
	kB = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[65])))
	yE = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[96])))
	yF = m.Env.PyDict_SetItem(m, u, yD, yE)
	a = m.M
	if yF < kA {
		aX = bf
		aY = kA
		aZ = u
		goto n
	}
	kC = 0
	kD = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[67])))
	yH = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[97])))
	yI = m.Env.PyDict_SetItem(m, u, yG, yH)
	a = m.M
	if yI < kC {
		dt = bf
		du = kC
		dv = u
		goto w
	}
	yJ = m.G1
	kE = 0
	fa = 143
	yK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	yL = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[98])))
	yM = m.Env.PyDict_SetItem(m, yK, yL, u)
	a = m.M
	if yM < kE {
		aX = fa
		aY = kE
		aZ = u
		goto n
	}
	kF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kF {
		goto aM
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kG
	if kG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		bO = 153
		bP = W
		goto p
	}
	kH = 0
	kI = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[53])))
	yO = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[99])))
	yP = m.Env.PyDict_SetItem(m, D, yN, yO)
	a = m.M
	if yP < kH {
		cz = kH
		goto t
	}
	kJ = 0
	kK = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[55])))
	yR = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[99])))
	yS = m.Env.PyDict_SetItem(m, D, yQ, yR)
	a = m.M
	if yS < kJ {
		cz = kJ
		goto t
	}
	kL = 0
	kM = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[57])))
	yU = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[100])))
	yV = m.Env.PyDict_SetItem(m, D, yT, yU)
	a = m.M
	if yV < kL {
		cz = kL
		goto t
	}
	kN = 0
	kO = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[59])))
	yX = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[100])))
	yY = m.Env.PyDict_SetItem(m, D, yW, yX)
	a = m.M
	if yY < kN {
		cz = kN
		goto t
	}
	kP = 0
	kQ = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[61])))
	y0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[101])))
	y1 = m.Env.PyDict_SetItem(m, D, yZ, y0)
	a = m.M
	if y1 < kP {
		cz = kP
		goto t
	}
	kR = 0
	kS = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[65])))
	y3 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[102])))
	y4 = m.Env.PyDict_SetItem(m, D, y2, y3)
	a = m.M
	if y4 < kR {
		cz = kR
		goto t
	}
	kT = 0
	kU = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[67])))
	y6 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[97])))
	y7 = m.Env.PyDict_SetItem(m, D, y5, y6)
	a = m.M
	if !(kT <= y7) {
		dt = 153
		du = kT
		dv = D
		goto w
	}
	y8 = m.G1
	kV = 0
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	za = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[103])))
	zb = m.Env.PyDict_SetItem(m, y9, za, D)
	a = m.M
	if zb < kV {
		dt = fa
		du = kV
		dv = D
		goto w
	}
	kW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kW {
		goto aN
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kX
	if kX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bO = 162
		bP = W
		goto p
	}
	kY = 0
	kZ = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[53])))
	zd = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[104])))
	ze = m.Env.PyDict_SetItem(m, E, zc, zd)
	a = m.M
	if ze < kY {
		bN = kY
		goto q
	}
	k0 = 0
	k1 = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[55])))
	zg = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[104])))
	zh = m.Env.PyDict_SetItem(m, E, zf, zg)
	a = m.M
	if zh < k0 {
		bN = k0
		goto q
	}
	k2 = 0
	k3 = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[57])))
	zj = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[105])))
	zk = m.Env.PyDict_SetItem(m, E, zi, zj)
	a = m.M
	if zk < k2 {
		bN = k2
		goto q
	}
	k4 = 0
	k5 = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[59])))
	zm = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[105])))
	zn = m.Env.PyDict_SetItem(m, E, zl, zm)
	a = m.M
	if zn < k4 {
		bN = k4
		goto q
	}
	k6 = 0
	k7 = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[61])))
	zp = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[106])))
	zq = m.Env.PyDict_SetItem(m, E, zo, zp)
	a = m.M
	if zq < k6 {
		bN = k6
		goto q
	}
	k8 = 0
	k9 = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[65])))
	zs = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[102])))
	zt = m.Env.PyDict_SetItem(m, E, zr, zs)
	a = m.M
	if zt < k8 {
		bN = k8
		goto q
	}
	la = 0
	lb = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[67])))
	zv = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[97])))
	zw = m.Env.PyDict_SetItem(m, E, zu, zv)
	a = m.M
	if zw < la {
		bN = la
		goto q
	}
	zx = m.G1
	lc = 0
	zy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	zz = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[107])))
	zA = m.Env.PyDict_SetItem(m, zy, zz, E)
	a = m.M
	if zA < lc {
		dt = fa
		du = lc
		dv = E
		goto w
	}
	ld = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ld {
		goto aO
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = le
	if le != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	zB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b2 = m.Env.PyNumber_InPlaceOr(m, W, zB)
	a = m.M
	if b2 == 0 {
		bO = 141
		bP = W
		goto p
	}
	lf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lf {
		goto aP
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lg
	if lg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aP:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lh = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lh {
		goto aQ
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = li
	if li != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aQ:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fc
	lj = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[19])))
	zD = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[82])))
	zE = m.Env.PyDict_SetItem(m, zC, zD, b2)
	a = m.M
	if !(fc <= zE) {
		A = 141
		B = fc
		C = b2
		goto f
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lk {
		goto E
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ll
	if ll != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto E
dO:
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[38])))
	aE = Fn7338(m, zK)
	a = m.M
	if aE == 0 {
		ta = fd
		goto ap
	}
	zL = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[108])))
	zM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(zM)+72))
	if ln == 0 {
		goto dP
	}
	zN = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, aE, lm)
	a = m.M
	as = zN
dQ:
	if as != 0 {
		goto dR
	}
	bO = 175
	bP = aE
	goto p
dP:
	zO = m.Env.PyObject_GetAttr(m, aE, lm)
	a = m.M
	as = zO
	goto dQ
dR:
	lo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lo {
		goto aR
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lp
	if lp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	lq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lq {
		lr = as
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lq + 1
	zP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lr = zP
dS:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lr
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[109])))
	b3 = m.Env.PyObject_VectorcallMethod(m, zR, b+80, int32(-2147483647), dV)
	a = m.M
	zS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7327(m, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	ls = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ls {
		goto aS
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lt
	if lt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aS:
	if b3 == 0 {
		ta = dV
		goto ap
	}
	ff = 0
	b4 = Fn7343(m, b3, ff, ff)
	a = m.M
	if b4 == 0 {
		A = 175
		B = ff
		C = b3
		goto f
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lu {
		goto aT
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lv
	if lv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aT:
	lw = 0
	lx = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[19])))
	zU = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[110])))
	zV = m.Env.PyDict_SetItem(m, zT, zU, b4)
	a = m.M
	if !(lw <= zV) {
		v = b4
		w = 175
		x = lw
		goto e
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ly {
		goto aU
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lz
	if lz != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aU:
	lA = 176
	fg = 0
	zW = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[38])))
	aF = Fn7338(m, zX)
	a = m.M
	if aF == fg {
		bL = lA
		bM = fg
		goto r
	}
	zY = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[111])))
	zZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(zZ)+72))
	if lC == 0 {
		goto dT
	}
	z0 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, aF, lB)
	a = m.M
	bg = z0
dU:
	if bg != 0 {
		goto dV
	}
	d = aF
	e = lA
	f = 0
	g = fg
	goto a
dT:
	z1 = m.Env.PyObject_GetAttr(m, aF, lB)
	a = m.M
	bg = z1
	goto dU
dV:
	lD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lD {
		goto aV
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lE
	if lE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aV:
	b5 = 0
	dW = 176
	N = Fn7343(m, bg, b5, b5)
	a = m.M
	if N == b5 {
		f7 = b5
		f8 = bg
		goto W
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lF {
		goto aW
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lG
	if lG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aW:
	fh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	z2 = m.G10
	if fh != z2 {
		goto dW
	}
	lH = *(*int32)(unsafe.Add(a, uint32(N)))
	if lH <= 1073741823 {
		goto dX
	}
	F = N
X:
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[38])))
	aG = Fn7338(m, Ag)
	a = m.M
	if aG == 0 {
		f7 = b5
		f8 = F
		goto W
	}
	Ah = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[111])))
	Ai = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(Ai)+72))
	if lL == 0 {
		goto dY
	}
	Aj = m.T0[lL].(func(*base.Module, int32, int32) int32)(m, aG, lK)
	a = m.M
	fj = Aj
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fj
	if fj == 0 {
		at = dW
		au = aG
		av = b5
		aw = F
		goto j
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lM {
		goto aX
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lN
	if lN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aX:
	fk = 0
	Al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = Fn7343(m, Al, 1, fk)
	a = m.M
	if X == fk {
		f7 = fk
		f8 = F
		goto W
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lO = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lO {
		goto aY
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = lP
	if lP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Am = m.G10
	if fm != Am {
		goto d0
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = lQ + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
d2:
	lR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lR {
		goto aZ
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lS
	if lS != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fn
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Az
	lT = *(*int32)(unsafe.Add(a, uint32(fn)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	AA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	AB = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	lU = 25
	lV = 31
	lW = 2
	lX = 7
	lY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	b6 = Fn7344(m, b+80, 3, AA+AB+1, lT<<(uint(lU)%32)>>(uint(lV)%32)+int32(uint32(lT)>>(uint(lW)%32))&lX|(lY<<(uint(lU)%32)>>(uint(lV)%32)+int32(uint32(lY)>>(uint(lW)%32))&lX))
	a = m.M
	if b6 == 0 {
		bQ = dW
		bR = F
		goto o
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lZ {
		goto a0
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	if l1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < l2 {
		goto a1
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = l3
	if l3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
a1:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fp
	l4 = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[19])))
	AD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[113])))
	AE = m.Env.PyDict_SetItem(m, AC, AD, b6)
	a = m.M
	if fp <= AE {
		goto d3
	}
	v = b6
	w = 176
	x = fp
	goto e
a2:
	if 1073741823 < fi {
		F = dY
		goto X
	}
	lJ = fi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lJ
	if lJ != 0 {
		F = dY
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = dY
	goto X
dW:
	z3 = m.G26
	if fh != z3 {
		goto d4
	}
	z4 = m.G26
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+44))
	z6 = m.T0[z5].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	dX = z6
a3:
	if dX != 0 {
		goto d5
	}
	n = N
	o = 176
	goto d
dX:
	lI = lH + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = lI
	fi = lI
	dY = N
	goto a2
d4:
	z7 = m.G27
	if fh == z7 {
		z8 = m.G27
		z9 = *(*int32)(unsafe.Add(a, uint32(z8)+44))
		Aa = m.T0[z9].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		dX = Aa
		goto a3
	}
	Ab = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[24])))
	Ad = m.Env.PyObject_Format(m, N, Ac)
	a = m.M
	dX = Ad
	goto a3
d5:
	Ae = *(*int32)(unsafe.Add(a, uint32(N)))
	fi = Ae
	dY = dX
	goto a2
dY:
	Ak = m.Env.PyObject_GetAttr(m, aG, lK)
	a = m.M
	fj = Ak
	goto dZ
d0:
	An = m.G26
	if fm != An {
		goto d6
	}
	Ao = m.G26
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+44))
	Aq = m.T0[Ap].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	dZ = Aq
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ == 0 {
		cw = dW
		cx = X
		cy = F
		goto u
	}
	goto d2
d6:
	Ar = m.G27
	if fm == Ar {
		As = m.G27
		At = *(*int32)(unsafe.Add(a, uint32(As)+44))
		Au = m.T0[At].(func(*base.Module, int32) int32)(m, X)
		a = m.M
		dZ = Au
		goto a4
	}
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[24])))
	Ax = m.Env.PyObject_Format(m, X, Aw)
	a = m.M
	dZ = Ax
	goto a4
d3:
	l5 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < l5 {
		goto a5
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = l6
	if l6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a5:
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[38])))
	aH = Fn7338(m, AG)
	a = m.M
	if aH == 0 {
		n = 0
		o = 177
		goto d
	}
	AH = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[111])))
	AI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(AI)+72))
	if l8 == 0 {
		goto d7
	}
	AJ = m.T0[l8].(func(*base.Module, int32, int32) int32)(m, aH, l7)
	a = m.M
	fq = AJ
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fq
	if fq == 0 {
		s6 = aH
		goto a6
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < l9 {
		goto a7
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ma
	if ma != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a7:
	fr = 177
	d0 = 0
	AL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = Fn7343(m, AL, d0, d0)
	a = m.M
	if Y == d0 {
		dr = fr
		ds = d0
		goto y
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mb = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < mb {
		goto a8
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = mc
	if mc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	AM = m.G10
	if ft != AM {
		goto d9
	}
	md = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < md {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = md + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
eb:
	me = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < me {
		goto a9
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mf
	if mf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a9:
	fu = 0
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[38])))
	aI = Fn7338(m, AZ)
	a = m.M
	if aI == fu {
		bL = fr
		bM = fu
		goto r
	}
	A0 = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[111])))
	A1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(A1)+72))
	if mh == 0 {
		goto ec
	}
	A2 = m.T0[mh].(func(*base.Module, int32, int32) int32)(m, aI, mg)
	a = m.M
	bh = A2
ed:
	if bh != 0 {
		goto ee
	}
	d = aI
	e = fr
	f = 0
	g = fu
	goto a
d7:
	AK = m.Env.PyObject_GetAttr(m, aH, l7)
	a = m.M
	fq = AK
	goto d8
a6:
	f6 = 0
	ew = s6
	ex = 177
	ey = f6
	ez = f6
	eA = f6
	eB = 1
	goto cZ
y:
	s5 = 0
	d = s5
	e = dr
	f = s5
	g = ds
	goto a
d9:
	AN = m.G26
	if ft != AN {
		goto ef
	}
	AO = m.G26
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+44))
	AQ = m.T0[AP].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	d1 = AQ
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d1
	if d1 == 0 {
		s6 = Y
		goto a6
	}
	goto eb
ef:
	AR = m.G27
	if ft == AR {
		AS = m.G27
		AT = *(*int32)(unsafe.Add(a, uint32(AS)+44))
		AU = m.T0[AT].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		d1 = AU
		goto ba
	}
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[24])))
	AX = m.Env.PyObject_Format(m, Y, AW)
	a = m.M
	d1 = AX
	goto ba
ec:
	A3 = m.Env.PyObject_GetAttr(m, aI, mg)
	a = m.M
	bh = A3
	goto ed
ee:
	mi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mi {
		goto bb
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mj
	if mj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bb:
	d2 = 0
	mk = 177
	O = Fn7343(m, bh, 1, d2)
	a = m.M
	if O == d2 {
		cw = mk
		cx = d2
		cy = bh
		goto u
	}
	ml = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ml {
		goto bc
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mm
	if mm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bc:
	fv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	A4 = m.G10
	if fv != A4 {
		goto eg
	}
	mn = *(*int32)(unsafe.Add(a, uint32(O)))
	if mn <= 1073741823 {
		goto eh
	}
	aJ = O
Y:
	b7 = Fn7345(m, b+76, aJ)
	a = m.M
	if b7 == 0 {
		cw = mk
		cx = d2
		cy = aJ
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mq = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mq {
		goto bd
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = mr
	if mr != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bd:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mt {
		goto be
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mu
	if mu != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	mv = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[19])))
	Bi = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[114])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, b7)
	a = m.M
	if 0 <= Bj {
		goto ei
	}
	gd = b7
	ge = 177
	gf = ms
	gg = 1
	goto ag
bf:
	if 1073741823 < fw {
		aJ = d4
		goto Y
	}
	mp = fw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mp
	if mp != 0 {
		aJ = d4
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aJ = d4
	goto Y
eg:
	A5 = m.G26
	if fv != A5 {
		goto ej
	}
	A6 = m.G26
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+44))
	A8 = m.T0[A7].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	d3 = A8
bg:
	if d3 != 0 {
		goto ek
	}
	dG = O
	dH = 177
	dI = 1
	goto B
eh:
	mo = mn + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = mo
	fw = mo
	d4 = O
	goto bf
ej:
	A9 = m.G27
	if fv == A9 {
		Ba = m.G27
		Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+44))
		Bc = m.T0[Bb].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		d3 = Bc
		goto bg
	}
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[24])))
	Bf = m.Env.PyObject_Format(m, O, Be)
	a = m.M
	d3 = Bf
	goto bg
ek:
	Bg = *(*int32)(unsafe.Add(a, uint32(O)))
	fw = Bg
	d4 = d3
	goto bf
ei:
	mw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mw {
		goto bh
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mx
	if mx != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bh:
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[37])))
	cJ = Fn7338(m, Bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cJ
	if cJ == 0 {
		ab = b
		cA = 178
		cB = 1
		ax = 0
		goto v
	}
	Bm = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[115])))
	Bn = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(Bn)+72))
	if mz == 0 {
		goto el
	}
	Bo = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, cJ, my)
	a = m.M
	P = Bo
em:
	if P != 0 {
		goto en
	}
	n = 0
	o = 178
	goto d
el:
	Bp = m.Env.PyObject_GetAttr(m, cJ, my)
	a = m.M
	P = Bp
	goto em
en:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mA = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mA {
		goto bi
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = mB
	if mB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bi:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fz
	mC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mC {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = mC + 1
eo:
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[38])))
	cK = Fn7338(m, Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	mD = 178
	if cK == 0 {
		f4 = mD
		f5 = fz
		ed = P
		goto Z
	}
	Bs = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[116])))
	Bt = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(Bt)+72))
	if mF == 0 {
		goto ep
	}
	Bu = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, cK, mE)
	a = m.M
	b8 = Bu
eq:
	if b8 == 0 {
		f4 = mD
		f5 = fz
		ed = P
		goto Z
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mG = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mG {
		goto bj
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = mH
	if mH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bj:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	b9 = m.Env.PyObject_VectorcallMethod(m, Bx, b+64, int32(-2147483646), mI)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mJ {
		goto bk
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mK
	if mK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bk:
	mL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mL {
		goto bl
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mM
	if mM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bl:
	mN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mN {
		goto bm
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mO
	if mO != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bm:
	mP = 178
	if b9 == 0 {
		s3 = mP
		goto bn
	}
	mQ = 0
	mR = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[19])))
	Bz = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[118])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, b9)
	a = m.M
	if mQ <= BA {
		goto er
	}
	d = b9
	e = mP
	f = 0
	g = mQ
	goto a
Z:
	s4 = 0
	Q = f4
	R = s4
	S = s4
	T = f5
	U = ed
	V = ed
	goto i
ep:
	Bv = m.Env.PyObject_GetAttr(m, cK, mE)
	a = m.M
	b8 = Bv
	goto eq
bn:
	n = 0
	o = s3
	goto d
er:
	mS = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mS {
		goto bo
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mT
	if mT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bo:
	mU = 179
	fB = 0
	BB = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[37])))
	aK = Fn7338(m, BC)
	a = m.M
	if aK == fB {
		bL = mU
		bM = fB
		goto r
	}
	BD = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[115])))
	BE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(BE)+72))
	if mW == 0 {
		goto es
	}
	BF = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, aK, mV)
	a = m.M
	G = BF
et:
	if G != 0 {
		goto eu
	}
	d = 0
	e = mU
	f = aK
	g = fB
	goto a
es:
	BG = m.Env.PyObject_GetAttr(m, aK, mV)
	a = m.M
	G = BG
	goto et
eu:
	mX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mX {
		goto bp
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mY
	if mY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bp:
	mZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mZ {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = mZ + 1
ev:
	fC = 0
	m0 = 179
	BH = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[38])))
	aL = Fn7338(m, BI)
	a = m.M
	if aL == fC {
		f4 = m0
		f5 = fC
		ed = G
		goto Z
	}
	BJ = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[119])))
	BK = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(BK)+72))
	if m2 == 0 {
		goto ew
	}
	BL = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, aL, m1)
	a = m.M
	fD = BL
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fD
	if fD != 0 {
		goto ey
	}
	Q = m0
	R = aL
	S = 0
	T = fC
	U = G
	V = G
	goto i
ew:
	BM = m.Env.PyObject_GetAttr(m, aL, m1)
	a = m.M
	fD = BM
	goto ex
ey:
	m3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m3 {
		goto bq
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = m4
	if m4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bq:
	BN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BN
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	ca = m.Env.PyObject_VectorcallMethod(m, BP, b+64, int32(-2147483646), int32(0))
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m5 {
		goto br
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = m6
	if m6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
br:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m7 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < m7 {
		goto bs
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = m8
	if m8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bs:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < na {
		goto bt
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nb
	if nb != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bt:
	nc = 179
	if ca == 0 {
		dr = nc
		ds = m9
		goto y
	}
	nd = 0
	ne = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[19])))
	BR = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[120])))
	BS = m.Env.PyDict_SetItem(m, BQ, BR, ca)
	a = m.M
	if !(nd <= BS) {
		d = ca
		e = nc
		f = 0
		g = nd
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nf {
		goto bu
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ng
	if ng != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bu:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[39])))
	cL = Fn7338(m, BU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	if cL == 0 {
		ab = b
		cA = 181
		cB = 1
		ax = 0
		goto v
	}
	BV = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[121])))
	BW = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(BW)+72))
	if ni == 0 {
		goto ez
	}
	BX = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, cL, nh)
	a = m.M
	cb = BX
eA:
	fF = 181
	if cb == 0 {
		s3 = fF
		goto bn
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nj = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < nj {
		goto bv
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = nk
	if nk != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bv:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cc = Fn7342(m, cb, b+68, -2147483648)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nm {
		goto bw
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nn
	if nn != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bw:
	if cc == 0 {
		dr = fF
		ds = nl
		goto y
	}
	no = 0
	np = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[19])))
	B0 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[122])))
	B1 = m.Env.PyDict_SetItem(m, BZ, B0, cc)
	a = m.M
	if no <= B1 {
		goto eB
	}
	d = cc
	e = fF
	f = 0
	g = no
	goto a
ez:
	BY = m.Env.PyObject_GetAttr(m, cL, nh)
	a = m.M
	cb = BY
	goto eA
eB:
	nq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nq {
		goto bx
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nr
	if nr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bx:
	ns = 0
	nt = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[19])))
	B3 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[123])))
	B4 = m.G5
	B5 = m.Env.PyDict_SetItem(m, B2, B3, B4)
	a = m.M
	if !(ns <= B5) {
		n = ns
		o = 182
		goto d
	}
	nu = 0
	nv = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[19])))
	B7 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[124])))
	B8 = m.G12
	B9 = m.Env.PyDict_SetItem(m, B6, B7, B8)
	a = m.M
	if !(nu <= B9) {
		n = nu
		o = 184
		goto d
	}
	fH = 0
	nw = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[19])))
	Cb = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[125])))
	Cc = m.G5
	Cd = m.Env.PyDict_SetItem(m, Ca, Cb, Cc)
	a = m.M
	if !(fH <= Cd) {
		n = fH
		o = 185
		goto d
	}
	nx = 188
	cM = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[126])))
	Cf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[85])))
	Cg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[19])))
	Ch = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[127])))
	bi = Fn7341(m, cM+706480, Ce, Cf, Cg, Ch)
	a = m.M
	if bi == 0 {
		v = fH
		w = nx
		x = 0
		goto e
	}
	Ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	ny = 0
	nz = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[19])))
	Ck = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[126])))
	Cl = m.Env.PyDict_SetItem(m, Cj, Ck, bi)
	a = m.M
	if !(ny <= Cl) {
		d = bi
		e = nx
		f = 0
		g = ny
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nA {
		goto by
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nB
	if nB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
by:
	nC = 194
	cN = 0
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[38])))
	aM = Fn7338(m, Cn)
	a = m.M
	if aM == cN {
		s1 = nC
		s2 = cN
		goto bz
	}
	Co = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[128])))
	Cp = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(Cp)+72))
	if nE == 0 {
		goto eC
	}
	Cq = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, aM, nD)
	a = m.M
	ac = Cq
eD:
	if ac != 0 {
		goto eE
	}
	v = aM
	w = nC
	x = cN
	goto e
bz:
	v = 0
	w = s1
	x = s2
	goto e
eC:
	Cr = m.Env.PyObject_GetAttr(m, aM, nD)
	a = m.M
	ac = Cr
	goto eD
eE:
	nF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nF {
		goto bA
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nG
	if nG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bA:
	Cs = m.G11
	if ac == Cs {
		goto bB
	}
	Ct = m.G12
	if ac == Ct {
		goto bB
	}
	Cu = m.G5
	if ac != Cu {
		goto eF
	}
bB:
	Cv = m.G11
	nJ = base.B2i32(ac == Cv)
eG:
	nK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nK {
		goto bC
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = nL
	if nL != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bC:
	if nJ == 0 {
		goto eH
	}
	Cw = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[37])))
	aN = Fn7338(m, Cx)
	a = m.M
	if aN != 0 {
		goto eI
	}
	v = 0
	w = 195
	x = cN
	goto e
eF:
	nH = 0
	nI = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if nH <= nI {
		nJ = nI
		goto eG
	}
	f9 = 194
	ga = nH
	gb = ac
	goto V
bD:
	d = bj
	e = fJ
	f = 0
	g = cd
	goto a
z:
	C2 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[38])))
	ci = Fn7338(m, C3)
	a = m.M
	if ci != 0 {
		goto eJ
	}
	v = 0
	w = 204
	x = cN
	goto e
bE:
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
	goto z
eH:
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n9
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[126])))
	aO = Fn7338(m, CQ)
	a = m.M
	if aO != 0 {
		goto eK
	}
	n = n9
	o = 199
	goto d
eI:
	Cy = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[115])))
	Cz = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(Cz)+72))
	if nN == 0 {
		goto eL
	}
	CA = m.T0[nN].(func(*base.Module, int32, int32) int32)(m, aN, nM)
	a = m.M
	fI = CA
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fI
	if fI != 0 {
		goto eN
	}
	A = 195
	B = 0
	C = aN
	goto f
eL:
	CB = m.Env.PyObject_GetAttr(m, aN, nM)
	a = m.M
	fI = CB
	goto eM
eN:
	nO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nO {
		goto bF
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nP
	if nP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bF:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nQ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = nQ + 1
eO:
	fJ = 195
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[126])))
	cd = Fn7338(m, CD)
	a = m.M
	if cd == 0 {
		n = bj
		o = fJ
		goto d
	}
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[38])))
	cO = Fn7338(m, CF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	if cO == 0 {
		goto bD
	}
	CG = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[128])))
	CH = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(CH)+72))
	if nS == 0 {
		goto eP
	}
	CI = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, cO, nR)
	a = m.M
	ce = CI
eQ:
	if ce == 0 {
		goto bD
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nT = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < nT {
		goto bG
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = nU
	if nU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bG:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	cP = Fn7342(m, cd, b+68, -2147483647)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nW {
		goto bH
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = nX
	if nX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bH:
	nY = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nY {
		goto bI
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nZ
	if nZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bI:
	if cP == 0 {
		n = bj
		o = fJ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	CK = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	cf = m.Env.PyObject_VectorcallMethod(m, CL, b+64, int32(-2147483646), int32(0))
	a = m.M
	Fn7327(m, bj)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < n0 {
		goto bJ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = n1
	if n1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bJ:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < n2 {
		goto bK
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = n3
	if n3 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bK:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n4
	if cf != 0 {
		goto eR
	}
	ab = b
	cA = 195
	cB = 1
	ax = n4
	goto v
eP:
	CJ = m.Env.PyObject_GetAttr(m, cO, nR)
	a = m.M
	ce = CJ
	goto eQ
eR:
	n5 = 0
	n6 = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[19])))
	CN = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[130])))
	CO = m.Env.PyDict_SetItem(m, CM, CN, cf)
	a = m.M
	if !(n5 <= CO) {
		H = 195
		I = 0
		J = n5
		K = cf
		goto g
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < n7 {
		goto z
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = n8
	if n8 == 0 {
		oo = cf
		goto bE
	}
	goto z
eK:
	d5 = 0
	fM = 199
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[37])))
	aP = Fn7338(m, CS)
	a = m.M
	if aP == d5 {
		cw = fM
		cx = d5
		cy = aO
		goto u
	}
	CT = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[131])))
	CU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(CU)+72))
	if ob == 0 {
		goto eS
	}
	CV = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, aP, oa)
	a = m.M
	cg = CV
eT:
	if cg != 0 {
		goto eU
	}
	ee = fM
	ef = aP
	eg = d5
	eh = aO
	goto D
eS:
	CW = m.Env.PyObject_GetAttr(m, aP, oa)
	a = m.M
	cg = CW
	goto eT
eU:
	oc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oc {
		goto bL
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = od
	if od != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cQ = Fn7342(m, cg, b+68, -2147483648)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oe {
		goto bM
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = of
	if of != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bM:
	if cQ == 0 {
		cw = fM
		cx = d5
		cy = aO
		goto u
	}
	CX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	ch = Fn7342(m, aO, b+68, -2147483647)
	a = m.M
	CY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7327(m, CY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	og = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < og {
		goto bN
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = oh
	if oh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bN:
	oi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oi {
		goto bO
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oj
	if oj != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bO:
	if ch == 0 {
		n = 0
		o = 199
		goto d
	}
	ok = 0
	ol = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[19])))
	C0 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[130])))
	C1 = m.Env.PyDict_SetItem(m, CZ, C0, ch)
	a = m.M
	if !(ok <= C1) {
		H = 199
		I = 0
		J = ok
		K = ch
		goto g
	}
	om = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < om {
		goto z
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = on
	if on != 0 {
		goto z
	}
	oo = ch
	goto bE
eJ:
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[132])))
	C6 = m.G5
	cj = Fn7346(m, ci, C5, C6)
	a = m.M
	if cj == 0 {
		bO = 204
		bP = ci
		goto p
	}
	op = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < op {
		goto bP
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = oq
	if oq != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bP:
	or = 0
	os = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[19])))
	C8 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[133])))
	C9 = m.Env.PyDict_SetItem(m, C7, C8, cj)
	a = m.M
	if !(or <= C9) {
		A = 204
		B = or
		C = cj
		goto f
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ot {
		goto bQ
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ou
	if ou != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bQ:
	fN = 0
	Da = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[133])))
	af = Fn7338(m, Db)
	a = m.M
	if af == 0 {
		v = 0
		w = 205
		x = fN
		goto e
	}
	Dc = m.G11
	if af == Dc {
		goto bR
	}
	Dd = m.G12
	if af == Dd {
		goto bR
	}
	De = m.G5
	if af != De {
		goto eV
	}
bR:
	Df = m.G11
	ox = base.B2i32(af == Df)
eW:
	oy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oy {
		goto bS
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oz
	if oz != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	if ox == 0 {
		goto F
	}
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[133])))
	ck = Fn7338(m, Dh)
	a = m.M
	if ck != 0 {
		goto eX
	}
	v = 0
	w = 206
	x = fN
	goto e
eV:
	ov = 0
	ow = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if ov <= ow {
		ox = ow
		goto eW
	}
	A = 205
	B = ov
	C = af
	goto f
F:
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[37])))
	aQ = Fn7338(m, Dm)
	a = m.M
	if aQ != 0 {
		goto eY
	}
	v = 0
	w = 208
	x = fN
	goto e
eX:
	oA = 0
	oB = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[19])))
	Dj = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[130])))
	Dk = m.Env.PyDict_SetItem(m, Di, Dj, ck)
	a = m.M
	if !(oA <= Dk) {
		A = 206
		B = oA
		C = ck
		goto f
	}
	oC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < oC {
		goto F
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = oD
	if oD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto F
eY:
	Dn = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[83])))
	Do = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(Do)+72))
	if oF == 0 {
		goto eZ
	}
	Dp = m.T0[oF].(func(*base.Module, int32, int32) int32)(m, aQ, oE)
	a = m.M
	bk = Dp
e0:
	if bk != 0 {
		goto e1
	}
	A = 208
	B = 0
	C = aQ
	goto f
eZ:
	Dq = m.Env.PyObject_GetAttr(m, aQ, oE)
	a = m.M
	bk = Dq
	goto e0
e1:
	oG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oG {
		goto bT
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oH
	if oH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bT:
	oI = 0
	Dr = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[79])))
	oJ = Fn7339(m, bk, Ds)
	a = m.M
	if !(oI <= oJ) {
		H = 208
		I = 0
		J = oI
		K = bk
		goto g
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oK {
		goto bU
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oL
	if oL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bU:
	if oJ == 0 {
		goto A
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d6
	d7 = 214
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[126])))
	cl = Fn7338(m, Du)
	a = m.M
	if cl == d6 {
		bL = d7
		bM = d6
		goto r
	}
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[130])))
	cR = Fn7338(m, Dw)
	a = m.M
	if cR != 0 {
		goto e2
	}
	d = 0
	e = d7
	f = cl
	g = d6
	goto a
c:
	s0 = 0
	v = s0
	w = l
	x = s0
	goto e
bV:
	Q = sX
	R = 0
	S = sY
	T = ag
	U = sZ
	V = ag
	goto i
G:
	sX = 215
	sY = 0
	sZ = ec
	goto bV
A:
	D3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[37])))
	aR = Fn7338(m, D4)
	a = m.M
	if aR != 0 {
		goto e3
	}
	l = 219
	goto c
e2:
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Dx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	ag = Fn7342(m, cl, b+68, -2147483647)
	a = m.M
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7327(m, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	oM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < oM {
		goto bW
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = oN
	if oN != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bW:
	oO = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < oO {
		goto bX
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = oP
	if oP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bX:
	if ag == 0 {
		l = d7
		goto c
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < oQ {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = oQ + 1
e4:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[126])))
	oR = Fn7338(m, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oR
	cS = 0
	if oR == cS {
		ec = cS
		goto G
	}
	DB = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[118])))
	Z = Fn7338(m, DC)
	a = m.M
	if Z == 0 {
		ec = cS
		goto G
	}
	fO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	DD = m.G10
	if fO != DD {
		goto e5
	}
	oS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oS {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = oS + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
e7:
	oT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oT {
		goto bY
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oU
	if oU != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bY:
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[134])))
	cT = Fn7345(m, b+72, DQ)
	a = m.M
	if cT == 0 {
		ec = cS
		goto G
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oV = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < oV {
		goto bZ
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = oW
	if oW != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bZ:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	DR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = Fn7342(m, DR, b+68, -2147483647)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < oY {
		goto b0
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oZ
	if oZ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b0:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o0 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < o0 {
		goto b1
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = o1
	if o1 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
b1:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fR
	if cU == fR {
		ec = fR
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	DS = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	ah = m.Env.PyObject_VectorcallMethod(m, DT, b+64, int32(-2147483646), int32(0))
	a = m.M
	Fn7327(m, ag)
	a = m.M
	o2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < o2 {
		goto b2
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = o3
	if o3 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
b2:
	o4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < o4 {
		goto b3
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = o5
	if o5 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b3:
	fS = 0
	if ah == fS {
		s1 = d7
		s2 = fS
		goto bz
	}
	DU = m.G11
	if ah == DU {
		goto b4
	}
	DV = m.G12
	if ah == DV {
		goto b4
	}
	DW = m.G5
	if ah != DW {
		goto e8
	}
b4:
	DX = m.G11
	o8 = base.B2i32(ah == DX)
e9:
	o9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o9 {
		goto b5
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = pa
	if pa != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b5:
	if o8 == 0 {
		goto A
	}
	DY = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[118])))
	cm = Fn7338(m, DZ)
	a = m.M
	if cm != 0 {
		goto fa
	}
	v = 0
	w = 216
	x = fS
	goto e
e5:
	DE = m.G26
	if fO != DE {
		goto fb
	}
	DF = m.G26
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+44))
	DH = m.T0[DG].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	d8 = DH
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d8
	if d8 != 0 {
		goto e7
	}
	sX = 215
	sY = Z
	sZ = cS
	goto bV
fb:
	DI = m.G27
	if fO == DI {
		DJ = m.G27
		DK = *(*int32)(unsafe.Add(a, uint32(DJ)+44))
		DL = m.T0[DK].(func(*base.Module, int32) int32)(m, Z)
		a = m.M
		d8 = DL
		goto b6
	}
	DM = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[24])))
	DO = m.Env.PyObject_Format(m, Z, DN)
	a = m.M
	d8 = DO
	goto b6
e8:
	o6 = 0
	o7 = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if o6 <= o7 {
		o8 = o7
		goto e9
	}
	f9 = 214
	ga = o6
	gb = ah
	goto V
fa:
	pb = 0
	pc = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[19])))
	D1 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[130])))
	D2 = m.Env.PyDict_SetItem(m, D0, D1, cm)
	a = m.M
	if !(pb <= D2) {
		H = 216
		I = 0
		J = pb
		K = cm
		goto g
	}
	pd = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < pd {
		goto A
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = pe
	if pe != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto A
e3:
	D5 = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[136])))
	D6 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(D6)+72))
	if pg == 0 {
		goto fc
	}
	D7 = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, aR, pf)
	a = m.M
	bl = D7
fd:
	if bl != 0 {
		goto fe
	}
	bO = 219
	bP = aR
	goto p
fc:
	D8 = m.Env.PyObject_GetAttr(m, aR, pf)
	a = m.M
	bl = D8
	goto fd
fe:
	ph = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ph {
		goto b7
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pi
	if pi != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b7:
	pj = 0
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[137])))
	pk = m.Env.PySequence_Contains(m, bl, Ea)
	a = m.M
	if !(pj <= pk) {
		v = bl
		w = 219
		x = pj
		goto e
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pl {
		goto b8
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pm
	if pm != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b8:
	if pk != 1 {
		goto H
	}
	pn = 220
	fT = 0
	Eb = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[126])))
	aS = Fn7338(m, Ec)
	a = m.M
	if aS == fT {
		bL = pn
		bM = fT
		goto r
	}
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[37])))
	aT = Fn7338(m, Ee)
	a = m.M
	if aT != 0 {
		goto ff
	}
	d = 0
	e = pn
	f = aS
	g = fT
	goto a
H:
	pG = 222
	cV = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[138])))
	Es = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[85])))
	Et = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[19])))
	Eu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[139])))
	bm = Fn7341(m, cV+706496, Er, Es, Et, Eu)
	a = m.M
	if bm == 0 {
		l = pG
		goto c
	}
	Ev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	pH = 0
	pI = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[19])))
	Ex = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[138])))
	Ey = m.Env.PyDict_SetItem(m, Ew, Ex, bm)
	a = m.M
	if pH <= Ey {
		goto fg
	}
	d = bm
	e = pG
	f = 0
	g = pH
	goto a
ff:
	Ef = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[136])))
	Eg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(Eg)+72))
	if pp == 0 {
		goto fh
	}
	Eh = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, aT, po)
	a = m.M
	fU = Eh
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fU
	if fU != 0 {
		goto fj
	}
	ek = 220
	el = aS
	em = 0
	en = aT
	goto S
fh:
	Ei = m.Env.PyObject_GetAttr(m, aT, po)
	a = m.M
	fU = Ei
	goto fi
fj:
	pq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pq {
		goto b9
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = pr
	if pr != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
b9:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ps = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	Ej = m.G9
	Ek = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[137])))
	if ps == Ej {
		goto fk
	}
	El = m.G22
	if ps != El {
		goto fl
	}
fk:
	Em = Fn7340(m, fV, pt)
	a = m.M
	cn = Em
fm:
	fW = 220
	if cn != 0 {
		goto fn
	}
	pu = 0
	d = pu
	e = fW
	f = aS
	g = pu
	goto a
fl:
	En = m.Env.PyObject_GetItem(m, fV, pt)
	a = m.M
	cn = En
	goto fm
fn:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pv = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < pv {
		goto ca
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = pw
	if pw != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
ca:
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = px
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = px
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	co = Fn7342(m, aS, b+68, -2147483647)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < py {
		goto cb
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = pz
	if pz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cb:
	pA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pA {
		goto cc
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pB
	if pB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cc:
	if co == 0 {
		l = fW
		goto c
	}
	pC = 0
	pD = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[19])))
	Ep = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[130])))
	Eq = m.Env.PyDict_SetItem(m, Eo, Ep, co)
	a = m.M
	if !(pC <= Eq) {
		d = co
		e = fW
		f = 0
		g = pC
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pE {
		goto H
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pF
	if pF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto H
fg:
	pJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pJ {
		goto cd
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pK
	if pK != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cd:
	fY = 228
	fZ = 0
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[138])))
	cW = Fn7338(m, EA)
	a = m.M
	if cW == fZ {
		bL = fY
		bM = fZ
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cp = Fn7342(m, cW, b+68, -2147483648)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pL {
		goto ce
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = pM
	if pM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ce:
	if cp == 0 {
		dr = fY
		ds = fZ
		goto y
	}
	pN = 0
	pO = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[19])))
	EC = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[140])))
	ED = m.Env.PyDict_SetItem(m, EB, EC, cp)
	a = m.M
	if !(pN <= ED) {
		d = cp
		e = fY
		f = 0
		g = pN
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pP {
		goto cf
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pQ
	if pQ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cf:
	pR = 230
	f0 = 0
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[140])))
	ai = Fn7338(m, EF)
	a = m.M
	if ai == f0 {
		bL = pR
		bM = f0
		goto r
	}
	EG = m.G11
	if ai == EG {
		goto cg
	}
	EH = m.G12
	if ai == EH {
		goto cg
	}
	EI = m.G5
	if ai != EI {
		goto fo
	}
cg:
	EJ = m.G11
	pT = base.B2i32(ai == EJ)
fp:
	pU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pU {
		goto ch
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pV
	if pV != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ch:
	if pT == 0 {
		goto ci
	}
	EK = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[141])))
	pW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pW {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = pW + 1
fq:
	pX = 0
	pY = 1
fr:
	aj = *(*int32)(unsafe.Add(a, uint32(y+16+pX<<2)))
	pZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pZ {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = pZ + 1
fs:
	p0 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	EL = m.G10
	if p0 == EL {
		goto cj
	}
	EM = m.G5
	if aj == EM {
		goto cj
	}
	p1 = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(p0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = p1 + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = EN
	EO = m.G13
	EP = *(*int32)(unsafe.Add(a, uint32(EO)))
	EQ = m.Env.PyErr_Format(m, EP, p1+18399, b)
	a = m.M
	ee = 231
	ef = 0
	eg = y
	eh = aj
	goto D
fo:
	pS = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if 0 <= pS {
		pT = pS
		goto fp
	}
	n = ai
	o = pR
	goto d
I:
	v = y
	w = eb
	x = 0
	goto e
ci:
	qE = 243
	cX = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[142])))
	Fr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[85])))
	Fs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[19])))
	Ft = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[143])))
	bo = Fn7341(m, cX+706512, Fq, Fr, Fs, Ft)
	a = m.M
	if bo == 0 {
		dr = qE
		ds = f0
		goto y
	}
	Fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	qF = 0
	qG = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[19])))
	Fw = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[142])))
	Fx = m.Env.PyDict_SetItem(m, Fv, Fw, bo)
	a = m.M
	if qF <= Fx {
		goto ft
	}
	d = bo
	e = qE
	f = 0
	g = qF
	goto a
fu:
	qx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qx {
		goto ck
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qy
	if qy != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ck:
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[144])))
	f2 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[18])))
	Fn = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(Fn)+76))
	if qB == 0 {
		goto fv
	}
	Fo = m.T0[qB].(func(*base.Module, int32, int32, int32) int32)(m, f2, qA, 0)
	a = m.M
	qC = Fo
fw:
	qD = 0
	if qD <= qC {
		goto ci
	}
	gd = 0
	ge = 240
	gf = qD
	gg = 1
	goto ag
cj:
	p2 = 0
	p3 = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[19])))
	ES = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[144])))
	ET = m.Env.PyDict_SetItem(m, ER, ES, aj)
	a = m.M
	if !(p2 <= ET) {
		ee = 231
		ef = p2
		eg = y
		eh = aj
		goto D
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < p4 {
		goto cl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = p5
	if p5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cl:
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[82])))
	bn = Fn7338(m, EV)
	a = m.M
	if bn == 0 {
		eb = 236
		goto I
	}
	f1 = 0
	p6 = 236
	EW = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[144])))
	cq = Fn7338(m, EX)
	a = m.M
	if cq == f1 {
		at = p6
		au = y
		av = f1
		aw = bn
		goto j
	}
	cr = Fn7347(m, bn, cq)
	a = m.M
	if cr == 0 {
		Q = p6
		R = cq
		S = 0
		T = y
		U = f1
		V = bn
		goto i
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p7 {
		goto cm
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p8
	if p8 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cm:
	p9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < p9 {
		goto cn
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qa
	if qa != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cn:
	qb = 0
	qc = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[19])))
	EZ = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[144])))
	E0 = m.Env.PyDict_SetItem(m, EY, EZ, cr)
	a = m.M
	if !(qb <= E0) {
		H = 236
		I = qb
		J = y
		K = cr
		goto g
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qd {
		goto co
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qe
	if qe != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
co:
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[144])))
	aU = Fn7338(m, E2)
	a = m.M
	if aU == 0 {
		eb = 237
		goto I
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	E3 = m.G9
	E4 = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[61])))
	if qf == E3 {
		goto fx
	}
	E5 = m.G22
	if qf != E5 {
		goto fy
	}
fx:
	E6 = Fn7340(m, aU, qg)
	a = m.M
	aV = E6
fz:
	if aV != 0 {
		goto fA
	}
	H = 237
	I = 0
	J = y
	K = aU
	goto g
fy:
	E7 = m.Env.PyObject_GetItem(m, aU, qg)
	a = m.M
	aV = E7
	goto fz
fA:
	qh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qh {
		goto cp
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qi
	if qi != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cp:
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[144])))
	cs = Fn7338(m, E9)
	a = m.M
	if cs == 0 {
		d = y
		e = 237
		f = aV
		g = 0
		goto a
	}
	qj = 0
	Fa = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[145])))
	Fc = m.Env.PyObject_SetItem(m, cs, Fb, aV)
	a = m.M
	if !(qj <= Fc) {
		dB = 237
		dC = aV
		dD = qj
		dE = y
		dF = cs
		goto aj
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qk {
		goto cq
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ql
	if ql != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cq:
	qm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qm {
		goto cr
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qn
	if qn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cr:
	qo = 238
	Fd = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[144])))
	ct = Fn7338(m, Fe)
	a = m.M
	if ct == 0 {
		eb = qo
		goto I
	}
	qp = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[61])))
	Fg = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[146])))
	Fh = m.Env.PyObject_SetItem(m, ct, Ff, Fg)
	a = m.M
	if !(0 <= Fh) {
		v = y
		w = qo
		x = ct
		goto e
	}
	qq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qq {
		goto cs
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qr
	if qr != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cs:
	qs = 239
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[144])))
	cu = Fn7338(m, Fj)
	a = m.M
	if cu == 0 {
		eb = qs
		goto I
	}
	qt = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[63])))
	Fl = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[147])))
	Fm = m.Env.PyObject_SetItem(m, cu, Fk, Fl)
	a = m.M
	if !(0 <= Fm) {
		v = y
		w = qs
		x = cu
		goto e
	}
	qu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qu {
		goto ct
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qv
	if qv != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ct:
	qw = 1
	if pY&qw != 0 {
		pX = qw
		pY = 0
		goto fr
	}
	goto fu
fv:
	Fp = m.Env.PyObject_SetAttr(m, f2, qA, int32(0))
	a = m.M
	qC = Fp
	goto fw
ft:
	qH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qH {
		goto cu
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qI
	if qI != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cu:
	qJ = 252
	cY = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[148])))
	Fz = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[85])))
	FA = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[19])))
	FB = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[149])))
	bp = Fn7341(m, cY+706528, Fy, Fz, FA, FB)
	a = m.M
	if bp == 0 {
		l = qJ
		goto c
	}
	FC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	qK = 0
	qL = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[19])))
	FE = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[148])))
	FF = m.Env.PyDict_SetItem(m, FD, FE, bp)
	a = m.M
	if !(qK <= FF) {
		d = bp
		e = qJ
		f = 0
		g = qK
		goto a
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qM {
		goto cv
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qN
	if qN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cv:
	qO = 260
	cZ = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[150])))
	FH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[85])))
	FI = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[19])))
	FJ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[151])))
	bq = Fn7341(m, cZ+706544, FG, FH, FI, FJ)
	a = m.M
	if bq == 0 {
		l = qO
		goto c
	}
	FK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	qP = 0
	qQ = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[19])))
	FM = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[150])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, bq)
	a = m.M
	if !(qP <= FN) {
		d = bq
		e = qO
		f = 0
		g = qP
		goto a
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qR {
		goto cw
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qS
	if qS != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cw:
	qT = 278
	c0 = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[152])))
	FP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[85])))
	FQ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[19])))
	FR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[153])))
	br = Fn7341(m, c0+706560, FO, FP, FQ, FR)
	a = m.M
	if br == 0 {
		l = qT
		goto c
	}
	FS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	qU = 0
	qV = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[19])))
	FU = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[152])))
	FV = m.Env.PyDict_SetItem(m, FT, FU, br)
	a = m.M
	if !(qU <= FV) {
		d = br
		e = qT
		f = 0
		g = qU
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qW {
		goto cx
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qX
	if qX != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cx:
	qY = 299
	c1 = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[154])))
	FX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[85])))
	FY = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[19])))
	FZ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[155])))
	bs = Fn7341(m, c1+706576, FW, FX, FY, FZ)
	a = m.M
	if bs == 0 {
		l = qY
		goto c
	}
	F0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	qZ = 0
	q0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[19])))
	F2 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[154])))
	F3 = m.Env.PyDict_SetItem(m, F1, F2, bs)
	a = m.M
	if !(qZ <= F3) {
		d = bs
		e = qY
		f = 0
		g = qZ
		goto a
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < q1 {
		goto cy
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = q2
	if q2 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cy:
	q3 = 311
	c2 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[156])))
	F5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[85])))
	F6 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[19])))
	F7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[157])))
	bt = Fn7341(m, c2+706592, F4, F5, F6, F7)
	a = m.M
	if bt == 0 {
		l = q3
		goto c
	}
	F8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	q4 = 0
	q5 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[19])))
	Ga = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[156])))
	Gb = m.Env.PyDict_SetItem(m, F9, Ga, bt)
	a = m.M
	if !(q4 <= Gb) {
		d = bt
		e = q3
		f = 0
		g = q4
		goto a
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < q6 {
		goto cz
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = q7
	if q7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cz:
	q8 = 315
	c3 = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[44])))
	Gd = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[85])))
	Ge = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[19])))
	Gf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[158])))
	bu = Fn7341(m, c3+706608, Gc, Gd, Ge, Gf)
	a = m.M
	if bu == 0 {
		l = q8
		goto c
	}
	Gg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	q9 = 0
	ra = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[19])))
	Gi = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[44])))
	Gj = m.Env.PyDict_SetItem(m, Gh, Gi, bu)
	a = m.M
	if !(q9 <= Gj) {
		d = bu
		e = q8
		f = 0
		g = q9
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rb {
		goto cA
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rc
	if rc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cA:
	rd = 336
	c4 = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[159])))
	Gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[85])))
	Gm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[19])))
	Gn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[160])))
	bv = Fn7341(m, c4+706624, Gk, Gl, Gm, Gn)
	a = m.M
	if bv == 0 {
		l = rd
		goto c
	}
	Go = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	re = 0
	rf = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[19])))
	Gq = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[159])))
	Gr = m.Env.PyDict_SetItem(m, Gp, Gq, bv)
	a = m.M
	if !(re <= Gr) {
		d = bv
		e = rd
		f = 0
		g = re
		goto a
	}
	rg = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rg {
		goto cB
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rh
	if rh != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cB:
	ri = 348
	c5 = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[161])))
	Gt = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[85])))
	Gu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[19])))
	Gv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[162])))
	bw = Fn7341(m, c5+706640, Gs, Gt, Gu, Gv)
	a = m.M
	if bw == 0 {
		l = ri
		goto c
	}
	Gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	rj = 0
	rk = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[19])))
	Gy = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[161])))
	Gz = m.Env.PyDict_SetItem(m, Gx, Gy, bw)
	a = m.M
	if !(rj <= Gz) {
		d = bw
		e = ri
		f = 0
		g = rj
		goto a
	}
	rl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rl {
		goto cC
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rm
	if rm != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cC:
	rn = 356
	c6 = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[163])))
	GB = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[85])))
	GC = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[19])))
	GD = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[164])))
	bx = Fn7341(m, c6+706656, GA, GB, GC, GD)
	a = m.M
	if bx == 0 {
		l = rn
		goto c
	}
	GE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	ro = 0
	rp = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[19])))
	GG = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[163])))
	GH = m.Env.PyDict_SetItem(m, GF, GG, bx)
	a = m.M
	if !(ro <= GH) {
		d = bx
		e = rn
		f = 0
		g = ro
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < rq {
		goto cD
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rr
	if rr != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cD:
	rs = 366
	c7 = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[165])))
	GJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[85])))
	GK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[19])))
	GL = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[166])))
	by = Fn7341(m, c7+706672, GI, GJ, GK, GL)
	a = m.M
	if by == 0 {
		l = rs
		goto c
	}
	GM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	rt = 0
	ru = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[19])))
	GO = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[165])))
	GP = m.Env.PyDict_SetItem(m, GN, GO, by)
	a = m.M
	if !(rt <= GP) {
		d = by
		e = rs
		f = 0
		g = rt
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rv {
		goto cE
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rw
	if rw != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cE:
	rx = 378
	c8 = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[167])))
	GR = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[85])))
	GS = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[19])))
	GT = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[168])))
	bz = Fn7341(m, c8+706688, GQ, GR, GS, GT)
	a = m.M
	if bz == 0 {
		l = rx
		goto c
	}
	GU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	ry = 0
	rz = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[19])))
	GW = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[167])))
	GX = m.Env.PyDict_SetItem(m, GV, GW, bz)
	a = m.M
	if !(ry <= GX) {
		d = bz
		e = rx
		f = 0
		g = ry
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rA {
		goto cF
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rB
	if rB != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cF:
	rC = 384
	c9 = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[169])))
	GZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[85])))
	G4 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[19])))
	Ha = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[170])))
	bA = Fn7341(m, c9+706704, GY, GZ, G4, Ha)
	a = m.M
	if bA == 0 {
		l = rC
		goto c
	}
	Hb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	rD = 0
	rE = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[19])))
	Hd = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[169])))
	He = m.Env.PyDict_SetItem(m, Hc, Hd, bA)
	a = m.M
	if !(rD <= He) {
		d = bA
		e = rC
		f = 0
		g = rD
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rF {
		goto cG
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rG
	if rG != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cG:
	rH = 428
	da = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[48])))
	Hg = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[85])))
	Hh = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[19])))
	Hi = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[171])))
	aW = Fn7341(m, da+706720, Hf, Hg, Hh, Hi)
	a = m.M
	if aW == 0 {
		l = rH
		goto c
	}
	Hj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	Hk = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(aW)+64)) = f3
	rI = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rI {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = rI + 1
fB:
	rJ = 0
	rK = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[19])))
	Hm = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[48])))
	Hn = m.Env.PyDict_SetItem(m, Hl, Hm, aW)
	a = m.M
	if !(rJ <= Hn) {
		d = aW
		e = rH
		f = 0
		g = rJ
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rL {
		goto cH
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rM
	if rM != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cH:
	rN = 466
	db = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[42])))
	Hp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[85])))
	Hq = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[19])))
	Hr = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[173])))
	bB = Fn7341(m, db+706736, Ho, Hp, Hq, Hr)
	a = m.M
	if bB == 0 {
		l = rN
		goto c
	}
	Hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	rO = 0
	rP = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[19])))
	Hu = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[42])))
	Hv = m.Env.PyDict_SetItem(m, Ht, Hu, bB)
	a = m.M
	if !(rO <= Hv) {
		d = bB
		e = rN
		f = 0
		g = rO
		goto a
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rQ {
		goto cI
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = rR
	if rR != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cI:
	rS = 478
	dc = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[174])))
	Hx = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[85])))
	Hy = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[19])))
	Hz = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[175])))
	bC = Fn7341(m, dc+706752, Hw, Hx, Hy, Hz)
	a = m.M
	if bC == 0 {
		l = rS
		goto c
	}
	HA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	rT = 0
	rU = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[19])))
	HC = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[174])))
	HD = m.Env.PyDict_SetItem(m, HB, HC, bC)
	a = m.M
	if !(rT <= HD) {
		d = bC
		e = rS
		f = 0
		g = rT
		goto a
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < rV {
		goto cJ
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = rW
	if rW != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cJ:
	rX = 483
	dd = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[176])))
	HF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[85])))
	HG = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[19])))
	HH = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[177])))
	bD = Fn7341(m, dd+706768, HE, HF, HG, HH)
	a = m.M
	if bD == 0 {
		l = rX
		goto c
	}
	HI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	rY = 0
	rZ = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[19])))
	HK = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[176])))
	HL = m.Env.PyDict_SetItem(m, HJ, HK, bD)
	a = m.M
	if !(rY <= HL) {
		d = bD
		e = rX
		f = 0
		g = rY
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < r0 {
		goto cK
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = r1
	if r1 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cK:
	r2 = 488
	de = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[46])))
	HN = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[85])))
	HO = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[19])))
	HP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[178])))
	ak = Fn7341(m, de+706784, HM, HN, HO, HP)
	a = m.M
	if ak == 0 {
		l = r2
		goto c
	}
	HQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	df = 0
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[179])))
	r3 = m.Env.PyObject_CallObject(m, HS, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = r3
	if r3 == df {
		ea = df
		goto J
	}
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[156])))
	dg = Fn7338(m, HU)
	a = m.M
	if dg == 0 {
		ea = df
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	r4 = Fn7342(m, dg, b+68, -2147483648)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < r5 {
		goto cL
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = r6
	if r6 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cL:
	if r4 == 0 {
		ea = df
		goto J
	}
	HV = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(HV)+8)) = r4
	HW = m.G2
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = HW + 4024
	r7 = 0
	r8 = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[19])))
	HY = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[46])))
	HZ = m.Env.PyDict_SetItem(m, HX, HY, ak)
	a = m.M
	if HZ < r7 {
		ea = r7
		goto J
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < r9 {
		goto cM
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = sa
	if sa != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cM:
	sb = 500
	dh = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[45])))
	H1 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[85])))
	H2 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[19])))
	H3 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[180])))
	al = Fn7341(m, dh+706800, H0, H1, H2, H3)
	a = m.M
	if al == 0 {
		l = sb
		goto c
	}
	H4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	di = 0
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[179])))
	sc = m.Env.PyObject_CallObject(m, H6, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = sc
	if sc == di {
		d9 = di
		goto K
	}
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[156])))
	dj = Fn7338(m, H8)
	a = m.M
	if dj == 0 {
		d9 = di
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	sd = Fn7342(m, dj, b+68, -2147483648)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < se {
		goto cN
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = sf
	if sf != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cN:
	if sd == 0 {
		d9 = di
		goto K
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(al)+56))
	*(*int32)(unsafe.Add(a, uint32(H9)+8)) = sd
	Ia = m.G2
	*(*int32)(unsafe.Add(a, uint32(al)+72)) = Ia + 4025
	sg = 0
	sh = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[19])))
	Ic = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[45])))
	Id = m.Env.PyDict_SetItem(m, Ib, Ic, al)
	a = m.M
	if Id < sg {
		d9 = sg
		goto K
	}
	si = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < si {
		goto cO
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = sj
	if sj != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cO:
	sk = 508
	dk = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[181])))
	If = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[85])))
	Ig = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[19])))
	Ih = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[182])))
	bE = Fn7341(m, dk+706816, Ie, If, Ig, Ih)
	a = m.M
	if bE == 0 {
		l = sk
		goto c
	}
	Ii = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	sl = 0
	sm = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[19])))
	Ik = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[181])))
	Il = m.Env.PyDict_SetItem(m, Ij, Ik, bE)
	a = m.M
	if sl <= Il {
		goto fC
	}
	d = bE
	e = sk
	f = 0
	g = sl
	goto a
J:
	d = ak
	e = r2
	f = 0
	g = ea
	goto a
K:
	d = al
	e = sb
	f = 0
	g = d9
	goto a
fC:
	sn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < sn {
		goto cP
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = so
	if so != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cP:
	sp = 593
	dl = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[183])))
	In = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[85])))
	Io = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[19])))
	Ip = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[184])))
	bF = Fn7341(m, dl+706832, Im, In, Io, Ip)
	a = m.M
	if bF == 0 {
		l = sp
		goto c
	}
	Iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	sq = 0
	sr = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[19])))
	Is = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[183])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, bF)
	a = m.M
	if !(sq <= It) {
		d = bF
		e = sp
		f = 0
		g = sq
		goto a
	}
	ss = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ss {
		goto cQ
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = st
	if st != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cQ:
	su = 633
	dm = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[43])))
	Iv = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[85])))
	Iw = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[19])))
	Ix = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[185])))
	bG = Fn7341(m, dm+706848, Iu, Iv, Iw, Ix)
	a = m.M
	if bG == 0 {
		l = su
		goto c
	}
	Iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	sv = 0
	sw = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[19])))
	IA = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[43])))
	IB = m.Env.PyDict_SetItem(m, Iz, IA, bG)
	a = m.M
	if !(sv <= IB) {
		d = bG
		e = su
		f = 0
		g = sv
		goto a
	}
	sx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < sx {
		goto cR
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = sy
	if sy != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cR:
	sz = 642
	dn = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[186])))
	ID = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[85])))
	IE = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[19])))
	IF = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[187])))
	bH = Fn7341(m, dn+706864, IC, ID, IE, IF)
	a = m.M
	if bH == 0 {
		l = sz
		goto c
	}
	IG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	sA = 0
	sB = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[19])))
	II = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[186])))
	IJ = m.Env.PyDict_SetItem(m, IH, II, bH)
	a = m.M
	if !(sA <= IJ) {
		d = bH
		e = sz
		f = 0
		g = sA
		goto a
	}
	sC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < sC {
		goto cS
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = sD
	if sD != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cS:
	sE = 754
	do = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[47])))
	IL = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[85])))
	IM = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[19])))
	IN = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[188])))
	bI = Fn7341(m, do+706880, IK, IL, IM, IN)
	a = m.M
	if bI == 0 {
		l = sE
		goto c
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	sF = 0
	sG = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[19])))
	IQ = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[47])))
	IR = m.Env.PyDict_SetItem(m, IP, IQ, bI)
	a = m.M
	if !(sF <= IR) {
		d = bI
		e = sE
		f = 0
		g = sF
		goto a
	}
	sH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < sH {
		goto cT
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = sI
	if sI != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cT:
	sJ = 758
	dp = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[189])))
	IT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[85])))
	IU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[19])))
	IV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[190])))
	bJ = Fn7341(m, dp+706896, IS, IT, IU, IV)
	a = m.M
	if bJ == 0 {
		l = sJ
		goto c
	}
	IW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	sK = 0
	sL = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[19])))
	IY = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[189])))
	IZ = m.Env.PyDict_SetItem(m, IX, IY, bJ)
	a = m.M
	if !(sK <= IZ) {
		d = bJ
		e = sJ
		f = 0
		g = sK
		goto a
	}
	sM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sM {
		goto cU
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sN
	if sN != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cU:
	sO = 762
	dq = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[191])))
	I1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[85])))
	I2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[19])))
	I3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[192])))
	bK = Fn7341(m, dq+706912, I0, I1, I2, I3)
	a = m.M
	if bK == 0 {
		l = sO
		goto c
	}
	I4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	sP = 0
	sQ = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[19])))
	I6 = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[191])))
	I7 = m.Env.PyDict_SetItem(m, I5, I6, bK)
	a = m.M
	if !(sP <= I7) {
		d = bK
		e = sO
		f = 0
		g = sP
		goto a
	}
	sR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sR {
		goto cV
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sS
	if sS != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cV:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		l = 1
		goto c
	}
	sT = 0
	sU = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[19])))
	I9 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[193])))
	Ja = m.Env.PyDict_SetItem(m, I8, I9, cv)
	a = m.M
	if !(sT <= Ja) {
		v = cv
		w = 1
		x = sT
		goto e
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sV {
		ay = b
		goto l
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sW
	if sW != 0 {
		ay = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	ay = b
	goto l
c0:
	Ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ji != 0 {
		ay = ab
		goto l
	}
	Jj = m.G1
	Jk = m.G3
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)))
	m.Env.PyErr_SetString(m, Jl, Jj+40028)
	a = m.M
	ay = ab
	goto l
c2:
	tF = 0
	goto c3
}
func Fn9797(m *base.Module, l0 int32) int32 {
	a := m.M
	var hf, DU, b, DV, lN, DW, lO, DX, DY, g, f, U, eZ, DZ, hg, bM int32
	var D0, lP, hh, lQ, hi, lR, D1, cl, aH, aI, lS, lT, D2, hj, D3, de int32
	var lU, lV, D4, D5, D6, hk, aT, D7, D8, hl, cm, lW, lX, hm, hn, lY int32
	var lZ, e0, e1, e2, D9, Ea, e3, l1, l2, ho, l3, l4, l5, j, l6, l7 int32
	var l8, l9, ma, mb, mc, Eb, Ec, Ed, Ee, md, me, mf, hp, Ef, Eg, df int32
	var mg, Eh, Ei, hq, dg, mh, mi, hr, hs, ht, mj, mk, dh, e4, e5, Ej int32
	var Ek, El, Em, hu, ml, mm, hv, mn, e6, hw, mo, mp, En, mq, Eo, mr int32
	var Ep, Eq, e7, ms, mt, Er, Es, mu, hx, mv, mw, mx, hy, Et, Eu, my int32
	var e8, mz, mA, Ev, di, mB, mC, mD, mE, Ew, hz, Ex, dj, mF, mG, Ey int32
	var Ez, EA, mH, hA, e9, mI, mJ, mK, mL, EB, EC, ED, EE, fa, mM, hB int32
	var mN, mO, mP, EF, mQ, mR, EG, mS, EH, EI, mT, mU, hC, mV, mW, hD int32
	var mX, EJ, hE, EK, dk, mY, mZ, EL, EM, EN, hF, hG, m0, aU, EO, m1 int32
	var EP, m2, EQ, ER, cn, co, ES, ET, hH, cp, m3, m4, hI, hJ, m5, m6 int32
	var fb, fc, fd, EU, EV, fe, m7, m8, m9, na, hK, nb, nc, dl, aJ, nd int32
	var EW, EX, ne, nf, dm, ng, EY, nh, hL, ni, nj, dn, EZ, E0, E1, E2 int32
	var hM, nk, nl, E3, E4, E5, do, nm, hN, nn, no, hO, np, dp, dq, hP int32
	var nq, nr, hQ, ns, nt, hR, nu, E6, hS, cq, E7, dr, nv, hT, nw, nx int32
	var hU, E8, ny, nz, E9, Fa, Fb, nA, Fc, Fd, Fe, hV, nB, nC, nD, nE int32
	var nF, nG, nH, nI, nJ, ds, u, w, dt, ff, nK, Ff, nL, Fg, nM, Fh int32
	var Fi, nN, nO, hW, nP, nQ, nR, Fj, nS, Fk, nT, Fl, Fm, fg, nU, nV int32
	var Fn, Fo, nW, hX, nX, nY, fh, Fp, Fq, aK, hY, Fr, Fs, fi, hZ, nZ int32
	var n0, n1, n2, h0, du, n3, n4, Ft, Fu, Fv, n5, n6, h1, n7, fj, h2 int32
	var n8, n9, oa, ob, Fw, oc, Fx, od, Fy, Fz, cr, oe, of, FA, FB, FC int32
	var og, oh, oi, oj, fk, ok, ol, h3, FD, FE, h4, om, on, V, oo, h5 int32
	var op, oq, or, FF, os, h6, FG, FH, aV, FI, l, h7, FJ, FK, aW, ot int32
	var FL, ou, FM, ov, FN, FO, h8, ow, ox, h9, FP, FQ, ia, ib, oy, oz int32
	var ic, id, ie, oA, oB, fl, fm, FR, FS, i, FT, ig, oC, oD, oE, n int32
	var oF, oG, FU, ih, oH, FV, FW, fn, oI, oJ, q, oK, bN, oL, O, x int32
	var bO, y, aX, aY, aL, W, oM, FX, FY, ii, oN, oO, FZ, F0, F1, oP int32
	var bP, F2, ij, oQ, oR, cs, ik, oS, ct, F3, F4, il, oT, oU, oV, oW int32
	var im, oX, oY, oZ, F5, F6, dv, o0, o1, F7, F8, in, dw, o2, o3, io int32
	var ip, iq, o4, o5, dx, fo, fp, F9, Ga, Gb, Gc, ir, o6, o7, o8, o9 int32
	var cu, fq, is, pa, pb, pc, dy, fr, Gd, Ge, aZ, Gf, pd, Gg, pe, Gh int32
	var Gi, ag, pf, pg, Gj, Gk, dz, Gl, Gm, it, cv, ph, pi, iu, iv, pj int32
	var pk, fs, ft, fu, Gn, Go, Gp, pl, pm, iw, pn, po, pp, d, bQ, pq int32
	var pr, fv, Gq, Gr, ix, fw, cw, iy, ps, pt, iz, Gs, Gt, iA, iB, pu int32
	var pv, pw, iC, px, py, pz, iD, iE, Gu, Gv, a0, Gw, Gx, dA, dB, pA int32
	var pB, iF, iG, pC, pD, dC, bR, fx, fy, Gy, Gz, GA, pE, pF, pG, fz int32
	var iH, pH, pI, pJ, GB, pK, GC, pL, GD, GE, fA, pM, iI, GF, GG, pN int32
	var iJ, pO, pP, pQ, iK, GH, GI, GJ, fB, pR, pS, pT, GK, GL, cx, pU int32
	var pV, pW, pX, pY, GM, GN, GO, GP, iL, pZ, p0, p1, o, bS, fC, p2 int32
	var GQ, GR, a1, X, GS, GT, iM, dD, p3, p4, iN, iO, p5, p6, bT, fD int32
	var fE, GU, GV, GW, p7, p8, bU, Y, iP, GX, GY, iQ, p9, Z, bV, aa int32
	var iR, qa, qb, fF, iS, GZ, G2, cy, qc, qd, qe, G3, cz, G4, G6, G7 int32
	var qf, qg, G8, qh, fG, qi, qj, fH, qk, G9, ql, Ha, Hb, fI, iT, qm int32
	var qn, Hc, qo, Hd, qp, He, Hf, s, qq, Hg, Hh, Hi, Hj, qr, qs, qt int32
	var fJ, qu, Hk, iU, qv, Hl, Hm, iV, qw, qx, Hn, qy, Ho, Hp, Hq, iW int32
	var qz, qA, iX, fK, qB, qC, qD, a2, dE, Hr, Hs, a3, Ht, Hu, iY, dF int32
	var qE, qF, iZ, i0, qG, qH, bW, fL, fM, Hv, Hw, Hx, qI, qJ, c, qK int32
	var Hy, Hz, i1, i2, cA, i3, qL, qM, qN, HA, HB, HC, qO, qP, i4, i5 int32
	var HD, qQ, HE, qR, HF, HG, qS, fN, i6, qT, qU, qV, fO, HH, HI, cB int32
	var qW, qX, qY, HJ, HK, HL, qZ, HM, i7, q0, q1, i8, i9, HN, q2, HO int32
	var q3, HP, HQ, q4, q5, bX, ja, q6, q7, fP, HR, HS, jb, jc, q8, jd int32
	var q9, ra, rb, HT, rc, rd, HU, re, HV, HW, rf, dG, je, rg, rh, ri int32
	var rj, rk, rl, HX, HY, HZ, H0, H1, fQ, H2, H3, e, a4, rm, H4, H5 int32
	var rn, ro, jf, rp, H6, jg, dH, rq, H7, jh, fR, rr, H8, ji, fS, rs int32
	var H9, jj, fT, rt, Ia, jk, fU, ru, Ib, jl, fV, rv, Ic, jm, fW, rw int32
	var Id, jn, fX, rx, Ie, jo, fY, ry, If, rz, jp, rA, rB, dI, Ig, Ih int32
	var Ii, Ij, jq, rC, rD, rE, Ik, Il, Im, jr, rF, dJ, rG, fZ, rH, f0 int32
	var rI, f1, rJ, f2, rK, f3, rL, f4, rM, f5, rN, f6, rO, js, rP, rQ int32
	var rR, rS, rT, rU, rV, rW, jt, rX, rY, rZ, ju, jv, jw, jx, jy, jz int32
	var jA, jB, jC, jD, jE, r0, r1, jF, k, r2, jG, r3, r4, r5, In, Io int32
	var P, r6, a5, Ip, jH, dK, Iq, z, Ir, Q, Is, ab, It, ah, Iu, aM int32
	var Iv, a6, Iw, bY, Ix, cC, Iy, dL, r7, Iz, IA, r8, r9, dM, ai, aN int32
	var aO, aP, aj, ac, ak, al, R, IB, sa, sb, IC, sc, ID, IE, sd, se int32
	var jI, sf, sg, sh, IF, si, IG, sj, IH, II, sk, sl, jJ, sm, sn, so int32
	var IJ, sp, IK, sq, IL, IM, sr, ss, st, su, IN, sv, IO, sw, IP, IQ int32
	var sx, sy, sz, sA, IR, sB, IS, sC, IT, IU, sD, sE, sF, sG, sH, sI int32
	var IV, sJ, IW, sK, IX, IY, sL, sM, jK, sN, sO, IZ, sP, I0, sQ, I1 int32
	var I2, sR, sS, dN, sT, sU, I3, sV, I4, sW, I5, I6, sX, sY, cD, sZ int32
	var s0, I7, s1, I8, s2, I9, Ja, s3, s4, bZ, s5, s6, Jb, s7, Jc, s8 int32
	var Jd, Je, jL, jM, jN, Jf, Jg, cE, f7, s9, Jh, ta, jO, tb, tc, td int32
	var te, tf, Ji, tg, Jj, th, Jk, Jl, b0, ti, f8, Jm, Jn, a7, f9, tj int32
	var tk, Jo, jP, Jp, tl, Jq, Jr, Js, Jt, cF, dO, tm, tn, Ju, Jv, Jw int32
	var dP, Jx, to, tp, tq, cG, tr, ts, tt, tu, tv, Jy, Jz, JA, JB, JC int32
	var jQ, b1, ga, JD, JE, r, tw, JF, JG, tx, ty, gb, tz, JH, jR, jS int32
	var tA, JI, tB, jT, tC, tD, dQ, JJ, JK, JL, JM, jU, tE, tF, JN, JO int32
	var JP, gc, tG, jV, tH, jW, tI, tJ, tK, jX, dR, dS, tL, tM, A, tN int32
	var tO, JQ, JR, gd, cH, tP, JS, JT, dT, tQ, JU, JV, ge, tR, tS, tT int32
	var tU, tV, am, S, JW, tW, JX, tX, JY, JZ, tY, tZ, dU, t0, t1, J0 int32
	var t2, t3, J1, t4, J2, J3, t5, t6, jY, t7, t8, t9, J4, ua, J5, ub int32
	var J6, J7, uc, ud, ue, uf, J8, ug, J9, uh, Ka, Kb, ui, uj, b2, jZ int32
	var Kc, Kd, cI, j0, Ke, Kf, an, uk, ul, dV, Kg, Kh, cJ, Ki, Kj, um int32
	var cK, un, uo, Kk, Kl, b3, up, Km, Kn, cL, cM, dW, Ko, Kp, cN, dX int32
	var Kq, Kr, dY, dZ, uq, ur, Ks, Kt, cO, gf, us, ut, uu, uv, uw, Ku int32
	var Kv, j1, gg, ux, uy, B, gh, Kw, uz, Kx, uA, Ky, uB, Kz, KA, uC int32
	var uD, uE, uF, uG, j2, KB, KC, gi, uH, uI, KD, uJ, KE, uK, KF, KG int32
	var b4, j3, uL, j4, b5, uM, uN, KH, uO, KI, uP, KJ, KK, uQ, uR, j5 int32
	var uS, uT, KL, uU, KM, uV, KN, KO, b6, uW, d0, KP, j6, uX, uY, KQ int32
	var uZ, KR, u0, KS, KT, a8, j7, KU, u1, KV, u2, KW, KX, b7, j8, u3 int32
	var KY, j9, u4, u5, u6, u7, d1, KZ, K0, cP, ka, a9, u8, u9, va, K1 int32
	var K2, cQ, kb, cR, kc, vb, vc, vd, ba, gj, ve, vf, vg, vh, kd, vi int32
	var K3, K4, cS, gk, gl, gm, d2, cT, gn, vj, vk, vl, bb, gp, vm, vn int32
	var vo, vp, ke, vq, K5, K6, cU, kf, kg, kh, gq, cV, ki, vr, vs, vt int32
	var d3, gr, vu, vv, vw, vx, vy, vz, K7, vA, K8, vB, K9, La, b8, vC int32
	var vD, Lb, Lc, vE, kj, vF, vG, kk, vH, Ld, Le, gs, vI, vJ, vK, vL int32
	var bc, Lf, vM, Lg, vN, Lh, Li, gt, vO, Lj, vP, Lk, vQ, Ll, Lm, bd int32
	var kl, d4, km, d5, Ln, Lo, Lp, Lq, kn, vR, ko, Lr, b9, vS, Ls, Lt int32
	var d6, vT, vU, kp, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6 int32
	var d7, gu, Lu, Lv, T, v7, v8, gv, v9, Lw, Lx, wa, wb, wc, gw, kq int32
	var Ly, wd, kr, Lz, gx, ks, gy, gz, we, gA, C, d8, aQ, cW, ao, LA int32
	var LB, LC, LD, kt, wf, LE, ku, wg, kv, wh, kw, wi, wj, LF, LG, LH int32
	var aR, wk, wl, wm, wn, wo, wp, gB, ad, LI, wq, LJ, wr, LK, LL, ws int32
	var wt, LM, wu, LN, wv, LO, LP, d9, ww, wx, wy, be, wz, wA, wB, wC int32
	var wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, kx, ky, kz, kA, kB int32
	var kC, kD, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, gC int32
	var w1, w2, w3, w4, w5, w6, gD, w7, w8, w9, xa, xb, xc, xd, xe, xf int32
	var xg, kE, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu int32
	var xv, xw, xx, xy, xz, xA, xB, kF, kG, kH, ea, kI, kJ, xC, xD, LQ int32
	var LR, LS, LT, LU, gE, gF, eb, ca, cb, xE, kK, kL, kM, kN, xF, xG int32
	var xH, cX, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, ec, xT, xU int32
	var xV, xW, xX, xY, xZ, x0, x1, gG, gH, gI, cc, cd, ce, cf, cg, ch int32
	var ed, ee, ef, eg, eh, ei, ej, bf, bg, bh, bi, bj, bk, bl, bm, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, x2, x3, x4, x5, x6, x7, x8, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, x9, kO, ya, yb, kP, kQ, kR, kS, kT, yc, yd, ye int32
	var yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu int32
	var yv, yw, yx, yy, yz, yA, yB, yC, yD, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, yE, yF, LV, LW, LX, LY, LZ, gS, gT, yG, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, yH, yI, c8, yJ, yK, yL, yM, yN, yO int32
	var yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4 int32
	var y5, y6, y7, y8, y9, za, zb, zc, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, ld, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq int32
	var zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, zG int32
	var zH, zI, zJ, zK, zL, zM, zN, zO, ae, zP, zQ, zR, zS, zT, zU, zV int32
	var zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, af, le, lf, lg int32
	var z8, z9, Aa, Ab, Ac, Ad, bn, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am int32
	var An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC int32
	var AD, AE, AF, lh, li, lj, lk, AG, AH, c9, AI, AJ, AK, AL, AM, AN int32
	var ll, lm, gU, gV, gW, AO, AP, AQ, AR, AS, AT, ln, AU, AV, AW, AX int32
	var AY, AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, gX, gY, gZ int32
	var g0, lo, lp, lq, lr, Bb, Bc, Bd, Be, Bf, Bg, ls, lt, lu, lv, lw int32
	var lx, ly, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu int32
	var Bv, Bw, Bx, By, Bz, g1, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, p, BA, BB, BC, BD, BE int32
	var lz, lA, lB, lC, lD, BF, BG, ci, g2, g3, eF, BH, BI, BJ, BK, BL int32
	var BM, BN, BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, v, g4, BY, BZ int32
	var B0, B1, cj, da, db, bI, bJ, bK, B2, B3, B4, B5, g5, B6, dc, B7 int32
	var B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn int32
	var t, g6, Co, Cp, Cq, g7, Cr, Cs, lE, Ct, L0, g8, ck, bL, L3, Cu int32
	var L7, Ma, Mb, Mc, Md, lF, Cv, Cw, lG, Me, Cx, lH, Cy, Mf, Mg, lI int32
	var g9, Mh, lJ, Mi, eG, Cz, CA, Mj, Mk, Ml, CB, aS, Mm, Mn, lK, lL int32
	var CC, CD, CE, CF, dd, eH, CG, CH, Mo, Mp, eI, CI, CJ, CK, CL, ha int32
	var lM, CM, CN, ap, CO, hb, CP, CQ, CR, CS, CT, CU, CV, h, aq, D int32
	var ar, as, E, F, G, H, I, J, K, L, N, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, hc, CW, CX, hd, CY, CZ, he int32
	var C0, C1, C2, C3, C4, C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df int32
	var Dg, Dh, Di, Dj, Dk, Dl, Dm, eJ, Dn, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv int32
	var Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL int32
	var DM, DN, DO, DP, DQ, DR, DS, DT int32
	_, _, _, _, _, _, _, _, _, _, _ = E2, E5, Fb, H1, Ij, Im, JC, JM, JP, LU, LZ
	hf = 0
	DU = m.G0
	b = DU - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hf
	DV = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[194])))
	DW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(DW)+72))
	if lO == hf {
		goto dV
	}
	DX = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, l0, lN)
	a = m.M
	g = DX
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	if g != 0 {
		goto dX
	}
	f = 0
	aq = f
	D = f
	ar = f
	as = 1566
	E = f
	F = f
	G = f
	H = f
	I = f
	J = f
	K = f
	L = f
	N = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
	aE = f
	aF = f
	aG = f
a:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if hc == 0 {
		goto C
	}
	CW = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < CW {
		goto C
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = CX
	if CX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
C:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if hd == 0 {
		goto D
	}
	CY = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < CY {
		goto D
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = CZ
	if CZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
D:
	he = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if he == 0 {
		goto E
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < C0 {
		goto E
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = C1
	if C1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
E:
	if E == 0 {
		goto F
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < C2 {
		goto F
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = C3
	if C3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < C4 {
		goto G
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = C5
	if C5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if F == 0 {
		goto H
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < C6 {
		goto H
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = C7
	if C7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	if H == 0 {
		goto I
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < C8 {
		goto I
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = C9
	if C9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if I == 0 {
		goto J
	}
	Da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Da {
		goto J
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Db
	if Db != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Dc {
		goto K
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Dd
	if Dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	De = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < De {
		goto L
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Df
	if Df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	if D == 0 {
		goto M
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Dg {
		goto M
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Dh
	if Dh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	Di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Di {
		goto N
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = Dj
	if Dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if N == 0 {
		goto O
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Dk {
		goto O
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Dl
	if Dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	Dm = m.G1
	Fn9467(m, Dm+10766, as, Dm+2593)
	a = m.M
	eJ = aq
	Dn = 0
	eK = ar
	eL = at
	eM = au
	eN = av
	eO = aw
	eP = ax
	eQ = ay
	eR = az
	eS = aA
	eT = aB
	eU = aC
	eV = aD
	eW = aE
	eX = aF
	eY = aG
dY:
	if eK == 0 {
		goto P
	}
	Do = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Do {
		goto P
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Dp
	if Dp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
P:
	if eJ == 0 {
		goto Q
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < Dq {
		goto Q
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Dr
	if Dr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
Q:
	if eY == 0 {
		goto R
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Ds {
		goto R
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Dt
	if Dt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
R:
	if eX == 0 {
		goto S
	}
	Du = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Du {
		goto S
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Dv
	if Dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
S:
	if eW == 0 {
		goto T
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Dw {
		goto T
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Dx
	if Dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
T:
	if eV == 0 {
		goto U
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Dy {
		goto U
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Dz
	if Dz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
U:
	if eU == 0 {
		goto V
	}
	DA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < DA {
		goto V
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = DB
	if DB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
V:
	if eT == 0 {
		goto W
	}
	DC = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < DC {
		goto W
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = DD
	if DD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
W:
	if eS == 0 {
		goto X
	}
	DE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < DE {
		goto X
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = DF
	if DF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
X:
	if eR == 0 {
		goto Y
	}
	DG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < DG {
		goto Y
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = DH
	if DH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
Y:
	if eQ == 0 {
		goto Z
	}
	DI = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < DI {
		goto Z
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = DJ
	if DJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
Z:
	if eP == 0 {
		goto aa
	}
	DK = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < DK {
		goto aa
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = DL
	if DL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
aa:
	if eO == 0 {
		goto ab
	}
	DM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < DM {
		goto ab
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = DN
	if DN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
ab:
	if eN == 0 {
		goto ac
	}
	DO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < DO {
		goto ac
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = DP
	if DP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
ac:
	if eM == 0 {
		goto ad
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < DQ {
		goto ad
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = DR
	if DR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ad:
	if eL == 0 {
		goto ae
	}
	DS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < DS {
		goto ae
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = DT
	if DT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ae:
	m.G0 = b + 192
	return Dn
dV:
	DY = m.Env.PyObject_GetAttr(m, l0, lN)
	a = m.M
	g = DY
	goto dW
dX:
	U = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	eZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	DZ = *(*int32)(unsafe.Add(a, uint32(eZ)+92))
	hg = DZ
dZ:
	bM = *(*int32)(unsafe.Add(a, uint32(hg)))
	if bM == 0 {
		goto d0
	}
	D0 = m.G5
	if bM != D0 {
		goto d1
	}
d0:
	lP = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if lP != 0 {
		hg = lP
		goto dZ
	}
	hh = 0
	cl = hh
	aH = hh
	aI = hh
d2:
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lS
	lT = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[195])))
	hj = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[196])))
	D3 = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, D2, hj, D3)
	a = m.M
	if de == lS {
		goto d3
	}
	lU = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lU {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = lU + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = de
	aT = de
d5:
	D7 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	D8 = m.G28
	if D7 == D8 {
		goto d6
	}
	e0 = aT
	e1 = U
	e2 = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D9
	Ea = Fn9476(m, e0, e1, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ea
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if e3 == 0 {
		goto ag
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < l1 {
		goto ag
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = l2
	if l2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(b)+180))
	l3 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < l3 {
		goto aR
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = l4
	if l4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aR:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l5
	j = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if j == l5 {
		goto i
	}
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l6
	if aH == l6 {
		goto ah
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < l7 {
		goto ah
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = l8
	if l8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	if cl == 0 {
		goto ai
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < l9 {
		goto ai
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ma
	if ma != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ai:
	if aI == 0 {
		goto aj
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mb {
		goto aj
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mc
	if mc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	Eb = m.G11
	if j == Eb {
		goto aS
	}
	Ec = m.G12
	if j == Ec {
		goto aS
	}
	Ed = m.G5
	if j != Ed {
		goto d7
	}
aS:
	Ee = m.G11
	mf = base.B2i32(j == Ee)
d8:
	if mf != 0 {
		goto d9
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hp
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[197])))
	df = Fn9465(m, Eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	mg = 1572
	if df == hp {
		B6 = hp
		goto aT
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(df)+4))
	Ei = m.G28
	if Eh != Ei {
		dh = 0
		e4 = U
		e5 = -2147483647
		goto ak
	}
	hq = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	mh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mh {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = mh + 1
ea:
	mi = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < mi {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = mi + 1
eb:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hq
	hs = 2
	ht = b + 168
	mj = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < mj {
		dh = dg
		e4 = ht
		e5 = hs
		goto ak
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = mk
	if mk != 0 {
		dh = dg
		e4 = ht
		e5 = hs
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	dh = dg
	e4 = ht
	e5 = hs
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ek
	El = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Em = Fn9476(m, El, e4, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Em
	Fn9445(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ml = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ml {
		goto aU
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = mm
	if mm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
aU:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hv
	mn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if mn == hv {
		B6 = hv
		goto aT
	}
	e6 = 0
	Fn9517(m, mn, e6, e6, e6)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mo = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < mo {
		goto aV
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = mp
	if mp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	da = mg
	db = e6
j:
	bI = da
	bJ = db
	bK = 0
e:
	B2 = bI
	B3 = bJ
	B4 = bK
	B5 = 0
ec:
	g5 = 0
	B7 = B2
	B8 = B3
	B9 = B4
	Ca = B5
	Cb = g5
	Cc = g5
	Cd = g5
	Ce = g5
ed:
	Cf = 0
	Cg = B7
	Ch = B8
	Ci = B9
	Cj = Ca
	Ck = Cb
	Cl = Cc
	Cm = Cd
	Cn = Ce
ee:
	t = 0
	aq = j
	D = Cf
	ar = g
	as = Cg
	E = Ch
	F = Ci
	G = Cj
	H = Ck
	I = Cl
	J = Cm
	K = Cn
	L = t
	N = t
	at = t
	au = t
	av = t
	aw = t
	ax = t
	ay = t
	az = t
	aA = t
	aB = t
	aC = t
	aD = t
	aE = t
	aF = t
	aG = t
	goto a
d1:
	lQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lQ {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = lQ + 1
ef:
	hi = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < lR {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = lR + 1
eg:
	D1 = m.Env.PyException_GetTraceback(m, bM)
	a = m.M
	cl = bM
	aH = hi
	aI = D1
	goto d2
i:
	Cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Cq
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if g7 == Cq {
		goto al
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Cr {
		goto al
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Cs
	if Cs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
al:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lE
	Ct = *(*int32)(unsafe.Add(a, uint32(eZ)+88))
	L0 = m.G54
	g8 = 1568
	if Ct == lE {
		ap = g8
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Ct)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(L0)))
	if ck == bL {
		goto am
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	Cu = *(*int32)(unsafe.Add(a, uint32(L3)+84))
	if Cu&67108864 == 0 {
		goto eh
	}
	L7 = Fn9487(m, ck, bL)
	a = m.M
	lI = L7
aW:
	if lI == 0 {
		ap = g8
		goto b
	}
am:
	g9 = m.G1
	Fn9467(m, g9+10766, 1568, g9+2593)
	a = m.M
	Fn9468(m, eZ, b+188, b+180, b+184)
	a = m.M
	Mh = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[195])))
	lJ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[197])))
	Mi = *(*int32)(unsafe.Add(a, uint32(lJ)+12))
	eG = m.Env.X_PyDict_GetItem_KnownHash(m, Mh, lJ, Mi)
	a = m.M
	if eG == 0 {
		goto ei
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Cz {
		aS = eG
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = Cz + 1
	aS = eG
aX:
	Mm = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Mn = m.G28
	if Mm == Mn {
		goto ej
	}
	dd = 0
	eH = aS
	CG = -2147483647
	CH = U
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	Mo = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Mp
	eI = Fn9476(m, eH, CH, CG)
	a = m.M
	if dd == 0 {
		goto an
	}
	CI = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < CI {
		goto an
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = CJ
	if CJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
an:
	CK = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < CK {
		goto aY
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = CL
	if CL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
aY:
	ha = 1570
	if eI == 0 {
		ap = ha
		goto b
	}
	lM = 0
	Fn9517(m, eI, lM, lM, lM)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < CM {
		ap = ha
		goto b
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = CN
	if CN != 0 {
		ap = ha
		goto b
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	ap = ha
b:
	CO = *(*int32)(unsafe.Add(a, uint32(eZ)+92))
	hb = *(*int32)(unsafe.Add(a, uint32(CO)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = cl
	if hb == 0 {
		goto ao
	}
	CP = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < CP {
		goto ao
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = CQ
	if CQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
ao:
	if aH == 0 {
		goto ap
	}
	CR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < CR {
		goto ap
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = CS
	if CS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ap:
	CT = 0
	if aI == CT {
		goto aq
	}
	CU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < CU {
		goto aq
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = CV
	if CV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	h = 0
	aq = h
	D = h
	ar = g
	as = ap
	E = CT
	F = h
	G = h
	H = h
	I = h
	J = h
	K = h
	L = h
	N = h
	at = h
	au = h
	av = h
	aw = h
	ax = h
	ay = h
	az = h
	aA = h
	aB = h
	aC = h
	aD = h
	aE = h
	aF = h
	aG = h
	goto a
aZ:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if g6 == 0 {
		goto i
	}
	Co = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < Co {
		goto i
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = Cp
	if Cp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	goto i
d3:
	lV = m.Env.PyErr_Occurred(m)
	a = m.M
	if lV == 0 {
		goto a0
	}
	D4 = m.G15
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	D6 = m.Env.PyErr_GivenExceptionMatches(m, lV, D5)
	a = m.M
	if D6 != 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	goto aZ
a0:
	hk = Fn9486(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hk
	if hk == 0 {
		goto aZ
	}
	aT = hk
	goto d5
el:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
d6:
	hl = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hl
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < lW {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = lW + 1
em:
	lX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lX {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = lX + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cm
	hm = 2
	hn = b + 168
	lY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lY {
		e0 = cm
		e1 = hn
		e2 = hm
		goto af
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lZ
	if lZ != 0 {
		e0 = cm
		e1 = hn
		e2 = hm
		goto af
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	e0 = cm
	e1 = hn
	e2 = hm
	goto af
aT:
	dc = 0
	B7 = mg
	B8 = dc
	B9 = dc
	Ca = dc
	Cb = dc
	Cc = dc
	Cd = dc
	Ce = B6
	goto ed
d7:
	md = 0
	me = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if md <= me {
		mf = me
		goto d8
	}
	da = 1571
	db = md
	goto j
d9:
	En = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[199])))
	Eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(Eo)+72))
	if mr == 0 {
		goto eo
	}
	Ep = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, l0, mq)
	a = m.M
	e7 = Ep
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e7
	ms = 1573
	if e7 != 0 {
		goto eq
	}
	da = ms
	db = 0
	goto j
eo:
	Eq = m.Env.PyObject_GetAttr(m, l0, mq)
	a = m.M
	e7 = Eq
	goto ep
eq:
	mt = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[200])))
	mu = Fn9666(m, e7, Es)
	a = m.M
	if mu < mt {
		B0 = mt
		B1 = ms
		goto a1
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mv = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < mv {
		goto a2
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = mw
	if mw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
a2:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mx
	if mu == mx {
		goto a3
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hy
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[201])))
	my = Fn9476(m, Eu, b+172, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = my
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if e8 == hy {
		di = my
		goto er
	}
	mz = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mz {
		goto a4
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mA
	if mA != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
a4:
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+184))
	di = Ev
er:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mB
	if di != 0 {
		goto es
	}
	da = 1574
	db = mB
	goto j
a1:
	cj = 0
	Cf = B0
	Cg = B1
	Ch = cj
	Ci = cj
	Cj = cj
	Ck = cj
	Cl = cj
	Cm = cj
	Cn = cj
	goto ee
a3:
	mE = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[195])))
	hz = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[202])))
	Ex = *(*int32)(unsafe.Add(a, uint32(hz)+12))
	dj = m.Env.X_PyDict_GetItem_KnownHash(m, Ew, hz, Ex)
	a = m.M
	if dj == 0 {
		goto et
	}
	mF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mF {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = mF + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dj
	e9 = dj
ev:
	mI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+52))
	mK = *(*int32)(unsafe.Add(a, uint32(mI)+56))
	if mK == 0 {
		goto a5
	}
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	if mL == 0 {
		goto a5
	}
	EB = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, j, e9)
	a = m.M
	fa = EB
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fa
	mM = 1575
	if fa == 0 {
		BY = mM
		goto a7
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mN = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < mN {
		goto a8
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = mO
	if mO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
a8:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mP
	EF = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[203])))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	EG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(EG)+76))
	if mS == mP {
		goto ew
	}
	EH = m.T0[mS].(func(*base.Module, int32, int32, int32) int32)(m, l0, mQ, mR)
	a = m.M
	mT = EH
ex:
	mU = 0
	if mT < mU {
		B0 = mU
		B1 = mM
		goto a1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	mV = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < mV {
		goto a9
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = mW
	if mW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
a9:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hD
	mX = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[195])))
	hE = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[204])))
	EK = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, EJ, hE, EK)
	a = m.M
	if dk == hD {
		goto ey
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mY {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = mY + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dk
	aU = dk
eA:
	EO = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[199])))
	EP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(EP)+72))
	if m2 == 0 {
		goto eB
	}
	EQ = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, l0, m1)
	a = m.M
	cn = EQ
eC:
	co = 1577
	if cn == 0 {
		BY = co
		goto a7
	}
	ES = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ET = m.G28
	if ES == ET {
		goto eD
	}
	fb = aU
	fc = -2147483646
	fd = U
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	EU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = EU
	EV = Fn9476(m, fb, fd, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = EV
	fe = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fe == 0 {
		goto as
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < m7 {
		goto as
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = m8
	if m8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < m9 {
		goto ba
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = na
	if na != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ba:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nb = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < nb {
		goto bb
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = nc
	if nc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
bb:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aJ == dl {
		g4 = dl
		goto o
	}
	nd = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	EW = m.G21
	if nd == EW {
		goto eE
	}
	EX = m.G20
	if nd != EX {
		goto eF
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if ne != 2 {
		dn = ne
		goto bc
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ng {
		nh = nf
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = ng + 1
	EY = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	nh = EY
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dm
	hL = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(hL)))
	if ni <= 1073741823 {
		no = ni
		hO = hL
		np = dm
		goto bd
	}
	dp = hL
	dq = dm
be:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nq = *(*int32)(unsafe.Add(a, uint32(hP)))
	if nq <= 1073741823 {
		goto eH
	}
	ds = b + 188
	u = dp
	w = dq
p:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dt
	ff = Fn9667(m, w, u, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ff
	nK = 1580
	if ff == dt {
		g2 = nK
		g3 = dt
		goto q
	}
	Ff = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[205])))
	Fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(Fg)+76))
	if nM == 0 {
		goto eI
	}
	Fh = m.T0[nM].(func(*base.Module, int32, int32, int32) int32)(m, l0, nL, ff)
	a = m.M
	nN = Fh
eJ:
	nO = 0
	if nN < nO {
		BF = nO
		BG = nK
		goto bf
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nP = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < nP {
		goto bg
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = nQ
	if nQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
bg:
	nR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nR
	Fj = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[205])))
	Fk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(Fk)+72))
	if nT == nR {
		goto eK
	}
	Fl = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, l0, nS)
	a = m.M
	fg = Fl
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fg
	nU = 1582
	if fg == 0 {
		BA = nU
		goto bh
	}
	nV = 0
	Fn = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[206])))
	nW = Fn9673(m, fg, Fo)
	a = m.M
	if nW < nV {
		BF = nV
		BG = nU
		goto bf
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nX = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < nX {
		goto bi
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = nY
	if nY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
bi:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fh
	if nW == fh {
		goto eM
	}
	Fp = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[197])))
	aK = Fn9465(m, Fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aK
	hY = 1583
	if aK == 0 {
		g2 = hY
		g3 = fh
		goto q
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Fs = m.G28
	if Fr == Fs {
		goto eN
	}
	h0 = 0
	du = aK
	n3 = -2147483647
	n4 = U
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h0
	Ft = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Fu
	Fv = Fn9476(m, du, n4, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Fv
	Fn9445(m, h0)
	a = m.M
	n5 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < n5 {
		goto bj
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = n6
	if n6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bj:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h1
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if n7 == h1 {
		g2 = hY
		g3 = h1
		goto q
	}
	fj = 0
	Fn9517(m, n7, fj, fj, fj)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	n8 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < n8 {
		goto bk
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = n9
	if n9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
bk:
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oa
	BC = hY
	BD = fj
	BE = oa
eP:
	lz = BC
	lA = BD
	lB = BE
	lC = 0
bl:
	lD = 0
	BH = lz
	BI = lA
	BJ = lB
	BK = lC
	BL = lD
	BM = lD
	BN = lD
eQ:
	BO = 0
	BP = BO
	BQ = BH
	BR = BI
	BS = BJ
	BT = BK
	BU = BL
	BV = BM
	BW = BN
	BX = BO
eR:
	v = 0
	aq = j
	D = BP
	ar = g
	as = BQ
	E = BR
	F = BS
	G = BT
	H = BU
	I = BV
	J = BW
	K = BX
	L = v
	N = v
	at = v
	au = v
	av = v
	aw = v
	ax = v
	ay = v
	az = v
	aA = v
	aB = v
	aC = v
	aD = v
	aE = v
	aF = u
	aG = w
	goto a
es:
	mC = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mC {
		goto bm
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mD
	if mD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto a3
et:
	mG = m.Env.PyErr_Occurred(m)
	a = m.M
	if mG == 0 {
		goto bn
	}
	Ey = m.G15
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	EA = m.Env.PyErr_GivenExceptionMatches(m, mG, Ez)
	a = m.M
	if EA != 0 {
		goto eS
	}
	mH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mH
	da = 1575
	db = mH
	goto j
bn:
	hA = Fn9486(m, hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hA
	if hA != 0 {
		e9 = hA
		goto ev
	}
	da = 1575
	db = 0
	goto j
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
a5:
	if mJ == 0 {
		goto eT
	}
	EC = *(*int32)(unsafe.Add(a, uint32(mJ)+12))
	if EC != 0 {
		ED = Fn9638(m, j, e9)
		a = m.M
		fa = ED
		goto a6
	}
eT:
	EE = Fn9639(m, j, e9)
	a = m.M
	fa = EE
	goto a6
a7:
	BZ = 0
	bI = BY
	bJ = BZ
	bK = BZ
	goto e
ew:
	EI = m.Env.PyObject_SetAttr(m, l0, mQ, mR)
	a = m.M
	mT = EI
	goto ex
ey:
	mZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mZ == 0 {
		goto bo
	}
	EL = m.G15
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	EN = m.Env.PyErr_GivenExceptionMatches(m, mZ, EM)
	a = m.M
	if EN != 0 {
		goto eU
	}
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hF
	bI = 1577
	bJ = hF
	bK = hF
	goto e
bo:
	hG = Fn9486(m, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hG
	if hG != 0 {
		aU = hG
		goto eA
	}
	m0 = 0
	bI = 1577
	bJ = m0
	bK = m0
	goto e
eU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
eB:
	ER = m.Env.PyObject_GetAttr(m, l0, m1)
	a = m.M
	cn = ER
	goto eC
eD:
	hH = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hH
	cp = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < m3 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = m3 + 1
eV:
	m4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < m4 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = m4 + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cp
	hI = 3
	hJ = b + 168
	m5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < m5 {
		fb = cp
		fc = hI
		fd = hJ
		goto ar
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = m6
	if m6 != 0 {
		fb = cp
		fc = hI
		fd = hJ
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	fb = cp
	fc = hI
	fd = hJ
	goto ar
o:
	bI = co
	bJ = 0
	bK = g4
	goto e
bp:
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
	ds = nG
	u = nI
	w = nJ
	goto p
eH:
	nE = nq + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = nE
	nF = b + 188
	if nE != 0 {
		ds = nF
		u = dp
		w = dq
		goto p
	}
	nG = nF
	nH = hP
	nI = dp
	nJ = dq
	goto bp
eF:
	nr = m.Env.PyObject_GetIter(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nr
	if nr == 0 {
		g4 = dl
		goto o
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ns = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ns {
		goto bq
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = nt
	if nt != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
bq:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hR
	nu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	E6 = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(E6)+112))
	cq = m.T0[hS].(func(*base.Module, int32) int32)(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cq
	if cq == hR {
		nv = hR
		goto eX
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dr = m.T0[hS].(func(*base.Module, int32) int32)(m, E7)
	a = m.M
	if dr != 0 {
		goto eY
	}
	nv = 1
eX:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nw = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < nw {
		goto br
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = nx
	if nx != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
br:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hU
	E8 = Fn9628(m)
	a = m.M
	if E8 != 0 {
		g4 = hU
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nv
	ny = m.G1
	if cq != 0 {
		goto eZ
	}
	nz = 18628
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ny + nz
	E9 = m.G38
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)))
	Fb = m.Env.PyErr_Format(m, Fa, ny+37992, b+160)
	a = m.M
	bI = co
	bJ = 0
	bK = hU
	goto e
bd:
	*(*int32)(unsafe.Add(a, uint32(hO))) = no + 1
	dp = hO
	dq = np
	goto be
e1:
	do = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = do
	nm = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nm {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = nm + 1
e2:
	hN = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	nn = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741824 <= nn {
		dp = hN
		dq = do
		goto be
	}
	no = nn
	hO = hN
	np = do
	goto bd
bc:
	if dn < 3 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	EZ = m.G1
	E0 = m.G38
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	E2 = m.Env.PyErr_Format(m, E1, EZ+88972, b+128)
	a = m.M
	bI = co
	bJ = 0
	bK = dl
	goto e
eE:
	nj = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if nj == 2 {
		goto e1
	}
	dn = nj
	goto bc
e3:
	hM = 0
	if dn < hM {
		g4 = hM
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	nk = m.G1
	if dn == 1 {
		goto e4
	}
	nl = 18628
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nk + nl
	E3 = m.G38
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	E5 = m.Env.PyErr_Format(m, E4, nk+37992, b+144)
	a = m.M
	bI = co
	bJ = 0
	bK = hM
	goto e
e4:
	nl = 89434
	goto e5
eY:
	nA = 0
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fd = m.T0[hS].(func(*base.Module, int32) int32)(m, Fc)
	a = m.M
	Fe = Fn9627(m, Fd, 2)
	a = m.M
	if nA <= Fe {
		goto e6
	}
	B2 = co
	B3 = dr
	B4 = 0
	B5 = nA
	goto ec
eZ:
	nz = 89434
	goto e0
e6:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nB = *(*int32)(unsafe.Add(a, uint32(hV)))
	if !(nB <= 1073741823) {
		ds = b + 184
		u = dr
		w = cq
		goto p
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = nC
	nD = b + 184
	if nC == 0 {
		nG = nD
		nH = hV
		nI = dr
		nJ = cq
		goto bp
	}
	ds = nD
	u = dr
	w = cq
	goto p
q:
	eF = 0
	BH = g2
	BI = eF
	BJ = eF
	BK = eF
	BL = eF
	BM = eF
	BN = g3
	goto eQ
eI:
	Fi = m.Env.PyObject_SetAttr(m, l0, nL, ff)
	a = m.M
	nN = Fi
	goto eJ
bf:
	ci = 0
	BP = BF
	BQ = BG
	BR = ci
	BS = ci
	BT = ci
	BU = ci
	BV = ci
	BW = ci
	BX = ci
	goto eR
eK:
	Fm = m.Env.PyObject_GetAttr(m, l0, nS)
	a = m.M
	fg = Fm
	goto eL
bh:
	BB = 0
	BC = BA
	BD = BB
	BE = BB
	goto eP
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	ob = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ob {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ob + 1
e7:
	Fw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[205])))
	Fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	od = *(*int32)(unsafe.Add(a, uint32(Fx)+72))
	if od == 0 {
		goto e8
	}
	Fy = m.T0[od].(func(*base.Module, int32, int32) int32)(m, l0, oc)
	a = m.M
	cr = Fy
e9:
	oe = 1584
	if cr == 0 {
		g2 = oe
		g3 = fh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cr
	of = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = FA
	FB = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	FC = m.Env.PyObject_VectorcallMethod(m, FB, b+168, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = FC
	og = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < og {
		goto bs
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = oh
	if oh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < oi {
		goto bt
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = oj
	if oj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bt:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fk == 0 {
		BA = oe
		goto bh
	}
	ok = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < ok {
		goto bu
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ol
	if ol != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bu:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h3
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[209])))
	h4 = Fn9465(m, FE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h4
	om = 1585
	if h4 != 0 {
		goto fa
	}
	on = 0
	lz = om
	lA = on
	lB = on
	lC = h3
	goto bl
eN:
	fi = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < nZ {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = nZ + 1
fb:
	n0 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < n0 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = n0 + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fi
	n1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < n1 {
		goto bv
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = n2
	if n2 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bv:
	h0 = hZ
	du = fi
	n3 = 2
	n4 = b + 168
	goto eO
e8:
	Fz = m.Env.PyObject_GetAttr(m, l0, oc)
	a = m.M
	cr = Fz
	goto e9
fa:
	V = Fn9649(m, j, h4)
	a = m.M
	if V == 0 {
		oo = 0
		lz = om
		lA = oo
		lB = oo
		lC = h3
		goto bl
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	op = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < op {
		goto bw
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = oq
	if oq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	or = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < or {
		os = g
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = or + 1
	FF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	os = FF
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = os
	h6 = 0
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[210])))
	aV = m.Env.PyObject_VectorcallMethod(m, FH, b+168, int32(-2147483646), h6)
	a = m.M
	FI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn9445(m, FI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h6
	if aV == 0 {
		l = 0
		aq = j
		D = l
		ar = g
		as = 1586
		E = l
		F = h6
		G = l
		H = l
		I = l
		J = l
		K = l
		L = l
		N = l
		at = l
		au = l
		av = l
		aw = l
		ax = l
		ay = l
		az = l
		aA = l
		aB = l
		aC = l
		aD = l
		aE = V
		aF = u
		aG = w
		goto a
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h7
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[211])))
	aW = Fn9465(m, FK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	ot = 1587
	if aW == h7 {
		goto bx
	}
	FL = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[212])))
	FM = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(FM)+72))
	if ov == 0 {
		goto fe
	}
	FN = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, aW, ou)
	a = m.M
	h8 = FN
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	if h8 == 0 {
		goto bx
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ow {
		goto by
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ox
	if ox != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	FP = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	FQ = m.G28
	if FP != FQ {
		fl = -2147483647
		fm = U
		goto at
	}
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < oy {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = oy + 1
fg:
	oz = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < oz {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = oz + 1
fh:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ib
	id = 2
	ie = b + 168
	oA = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < oA {
		fl = id
		fm = ie
		goto at
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = oB
	if oB != 0 {
		fl = id
		fm = ie
		goto at
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
	fl = id
	fm = ie
at:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	FR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = FR
	FS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	i = Fn9476(m, FS, fm, fl)
	a = m.M
	FT = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn9445(m, FT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oC = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < oC {
		goto bz
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = oD
	if oD != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
bz:
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oE
	if i != 0 {
		goto fi
	}
	n = 0
	aq = j
	D = oE
	ar = g
	as = ot
	E = n
	F = n
	G = n
	H = n
	I = n
	J = n
	K = n
	L = n
	N = n
	at = n
	au = n
	av = n
	aw = n
	ax = n
	ay = n
	az = n
	aA = n
	aB = n
	aC = n
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
bx:
	p = 0
	aq = j
	D = p
	ar = g
	as = ot
	E = p
	F = p
	G = h7
	H = p
	I = p
	J = p
	K = p
	L = p
	N = p
	at = p
	au = p
	av = p
	aw = p
	ax = p
	ay = p
	az = p
	aA = p
	aB = p
	aC = p
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
fe:
	FO = m.Env.PyObject_GetAttr(m, aW, ou)
	a = m.M
	h8 = FO
	goto ff
fi:
	oF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oF {
		goto bA
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = oG
	if oG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bA:
	FU = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[206])))
	oH = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < oH {
		fn = ih
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = oH + 1
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[206])))
	fn = FW
fj:
	oI = 0
	oJ = Fn9771(m, fn, V)
	a = m.M
	if oI <= oJ {
		goto fk
	}
	q = 0
	xh = q
	xi = 1589
	xj = q
	xk = q
	xl = q
	xm = q
	xn = q
	xo = q
	xp = oI
	xq = q
	xr = q
	xs = q
	xt = q
	xu = q
	xv = q
	xw = q
	xx = q
	xy = q
	xz = q
	xA = q
	xB = fn
fl:
	aq = j
	D = xh
	ar = i
	as = xi
	E = xj
	F = xk
	G = xl
	H = xm
	I = xn
	J = xo
	K = xp
	L = xq
	N = xr
	at = xs
	au = xt
	av = xu
	aw = xv
	ax = xw
	ay = xx
	az = xy
	aA = xz
	aB = xA
	aC = xB
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
c:
	aq = j
	D = bo
	ar = i
	as = bp
	E = bq
	F = br
	G = bs
	H = bt
	I = bu
	J = bv
	K = bw
	L = bx
	N = by
	at = bz
	au = bA
	av = bB
	aw = bC
	ax = bD
	ay = bE
	az = bF
	aA = bG
	aB = bH
	aC = aX
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
bB:
	g1 = 0
	bo = Bq
	bp = Br
	bq = Bs
	br = Bt
	bs = Bu
	bt = Bv
	bu = Bw
	bv = Bx
	bw = By
	bx = g1
	by = g1
	bz = g1
	bA = g1
	bB = x
	bC = y
	bD = O
	bE = W
	bF = aL
	bG = bO
	bH = Bz
	goto c
bC:
	Bq = 0
	Br = Bh
	Bs = Bi
	Bt = Bj
	Bu = Bk
	Bv = Bl
	Bw = Bm
	Bx = Bn
	By = Bo
	Bz = Bp
	goto bB
au:
	ly = 0
	Bh = ls
	Bi = lt
	Bj = lu
	Bk = lv
	Bl = lw
	Bm = ly
	Bn = ly
	Bo = ly
	Bp = lx
	goto bC
bD:
	Bg = 0
	ls = Bc
	lt = Bd
	lu = Be
	lv = Bg
	lw = Bg
	lx = Bf
	goto au
av:
	Bb = 0
	ls = lo
	lt = lp
	lu = Bb
	lv = Bb
	lw = lq
	lx = lr
	goto au
r:
	lo = gY
	lp = 0
	lq = gZ
	lr = g0
	goto av
bE:
	gX = 0
	aq = j
	D = A2
	ar = i
	as = A3
	E = A4
	F = A5
	G = A6
	H = A7
	I = A8
	J = A9
	K = Ba
	L = gX
	N = gX
	at = gX
	au = gX
	av = x
	aw = y
	ax = O
	ay = W
	az = aL
	aA = bO
	aB = bP
	aC = aX
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
bF:
	A2 = 0
	A3 = AU
	A4 = AV
	A5 = AW
	A6 = AX
	A7 = AY
	A8 = AZ
	A9 = A0
	Ba = A1
	goto bE
bG:
	ln = 0
	AU = AP
	AV = AQ
	AW = AR
	AX = AS
	AY = AT
	AZ = ln
	A0 = ln
	A1 = ln
	goto bF
s:
	AO = 0
	AP = gU
	AQ = gV
	AR = AO
	AS = AO
	AT = gW
	goto bG
aw:
	gU = ll
	gV = 0
	gW = lm
	goto s
bH:
	gU = ik
	gV = ct
	gW = AN
	goto s
bI:
	AM = 0
	AP = o0
	AQ = AK
	AR = AL
	AS = AM
	AT = AM
	goto bG
bJ:
	lo = AI
	lp = 0
	lq = AJ
	lr = d
	goto av
bK:
	c9 = 0
	Bh = AG
	Bi = c9
	Bj = c9
	Bk = c9
	Bl = c9
	Bm = c9
	Bn = c9
	Bo = AH
	Bp = d
	goto bC
ax:
	lk = 0
	ls = lh
	lt = lk
	lu = lk
	lv = li
	lw = lk
	lx = lj
	goto au
bL:
	lo = pU
	lp = i
	lq = iI
	lr = d
	goto av
bM:
	bo = As
	bp = At
	bq = Au
	br = Av
	bs = Aw
	bt = Ax
	bu = Ay
	bv = Az
	bw = AA
	bx = AB
	by = AC
	bz = AD
	bA = AE
	bB = x
	bC = y
	bD = O
	bE = AF
	bF = bU
	bG = o
	bH = d
	goto c
bN:
	bo = Ae
	bp = Af
	bq = Ag
	br = Ah
	bs = Ai
	bt = Aj
	bu = Ak
	bv = Al
	bw = Am
	bx = An
	by = Ao
	bz = Ap
	bA = Aq
	bB = x
	bC = y
	bD = O
	bE = Ar
	bF = bU
	bG = o
	bH = d
	goto c
bO:
	bn = 0
	Ae = bn
	Af = z9
	Ag = Aa
	Ah = Ab
	Ai = Ac
	Aj = Ad
	Ak = bn
	Al = bn
	Am = bn
	An = bn
	Ao = bn
	Ap = bn
	Aq = bn
	Ar = bV
	goto bN
ay:
	z8 = 0
	z9 = le
	Aa = lf
	Ab = z8
	Ac = z8
	Ad = lg
	goto bO
bP:
	af = 0
	As = z6
	At = z7
	Au = af
	Av = af
	Aw = af
	Ax = af
	Ay = af
	Az = af
	AA = af
	AB = af
	AC = af
	AD = af
	AE = af
	AF = bV
	goto bM
bQ:
	le = qq
	lf = o
	lg = z5
	goto ay
bR:
	bo = zP
	bp = zQ
	bq = zR
	br = zS
	bs = zT
	bt = zU
	bu = zV
	bv = zW
	bw = zX
	bx = zY
	by = zZ
	bz = z0
	bA = z1
	bB = z2
	bC = z3
	bD = z4
	bE = bV
	bF = bU
	bG = a2
	bH = d
	goto c
bS:
	ae = 0
	zP = ae
	zQ = 1608
	zR = ae
	zS = ae
	zT = ae
	zU = dE
	zV = ae
	zW = ae
	zX = ae
	zY = ae
	zZ = ae
	z0 = ae
	z1 = ae
	z2 = x
	z3 = y
	z4 = O
	goto bR
bT:
	zP = zA
	zQ = zB
	zR = zC
	zS = zD
	zT = zE
	zU = zF
	zV = zG
	zW = zH
	zX = zI
	zY = zJ
	zZ = zK
	z0 = zL
	z1 = zM
	z2 = zN
	z3 = zO
	z4 = c
	goto bR
bU:
	zA = zo
	zB = zp
	zC = zq
	zD = zr
	zE = zs
	zF = zt
	zG = zu
	zH = zv
	zI = zw
	zJ = zx
	zK = zy
	zL = zz
	zM = 0
	zN = x
	zO = y
	goto bT
bV:
	zo = zd
	zp = ze
	zq = zf
	zr = zg
	zs = zh
	zt = zi
	zu = zj
	zv = zk
	zw = zl
	zx = zm
	zy = zn
	zz = 0
	goto bU
az:
	zd = k4
	ze = k5
	zf = k6
	zg = k7
	zh = k8
	zi = k9
	zj = la
	zk = lb
	zl = lc
	zm = ld
	zn = 0
	goto bV
bW:
	k4 = y4
	k5 = y5
	k6 = y6
	k7 = y7
	k8 = y8
	k9 = y9
	la = za
	lb = zb
	lc = zc
	ld = 0
	goto az
bX:
	y4 = 0
	y5 = yW
	y6 = yX
	y7 = yY
	y8 = yZ
	y9 = y0
	za = y1
	zb = y2
	zc = y3
	goto bW
bY:
	yV = 0
	yW = yP
	yX = yQ
	yY = yR
	yZ = yS
	y0 = yT
	y1 = yU
	y2 = yV
	y3 = yV
	goto bX
bZ:
	yP = yK
	yQ = yL
	yR = yM
	yS = yN
	yT = yO
	yU = 0
	goto bY
b0:
	yJ = 0
	yK = i2
	yL = i
	yM = yJ
	yN = yJ
	yO = dE
	goto bZ
b1:
	c8 = 0
	yW = yH
	yX = c8
	yY = c8
	yZ = c8
	y0 = c8
	y1 = c8
	y2 = c8
	y3 = yI
	goto bX
aA:
	k3 = 0
	yP = k0
	yQ = k1
	yR = k3
	yS = k3
	yT = k3
	yU = k2
	goto bY
aB:
	k0 = kY
	k1 = 0
	k2 = kZ
	goto aA
aC:
	yK = kU
	yL = kV
	yM = kW
	yN = kX
	yO = 0
	goto bZ
t:
	yG = 0
	kU = gS
	kV = yG
	kW = yG
	kX = gT
	goto aC
k:
	yE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < yE {
		goto b2
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = yF
	if yF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b2:
	LV = Fn9628(m)
	a = m.M
	if LV != 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ew
	LW = m.G1
	LX = m.G38
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	LZ = m.Env.PyErr_Format(m, LY, LW+37992, b+112)
	a = m.M
fm:
	k4 = ev
	k5 = jF
	k6 = eB
	k7 = eA
	k8 = ey
	k9 = ez
	la = eE
	lb = eD
	lc = eC
	ld = 0
	goto az
b3:
	yD = 0
	ev = jH
	ew = yw
	ex = yx
	ey = yy
	ez = yz
	eA = yA
	eB = yB
	eC = yD
	eD = yD
	eE = yC
	goto k
b4:
	yw = yq
	yx = yr
	yy = ys
	yz = yt
	yA = yu
	yB = yv
	yC = 0
	goto b3
b5:
	yq = yl
	yr = ym
	ys = yn
	yt = 0
	yu = yo
	yv = yp
	goto b4
b6:
	yl = yh
	ym = yi
	yn = 0
	yo = yj
	yp = yk
	goto b5
b7:
	yh = ye
	yi = yf
	yj = 0
	yk = yg
	goto b6
b8:
	ye = yc
	yf = yd
	yg = 0
	goto b7
aD:
	zd = ak
	ze = kP
	zf = kQ
	zg = kR
	zh = kS
	zi = aN
	zj = R
	zk = al
	zl = aj
	zm = ac
	zn = kT
	goto bV
b9:
	kP = 1612
	kQ = ya
	kR = aO
	kS = ai
	kT = yb
	goto aD
aE:
	ya = aP
	yb = kO
	goto b9
l:
	x9 = 0
	zA = ek
	zB = el
	zC = em
	zD = en
	zE = eo
	zF = ep
	zG = eq
	zH = er
	zI = es
	zJ = et
	zK = eu
	zL = x9
	zM = x9
	zN = al
	zO = R
	goto bT
h:
	ek = cY
	el = cZ
	em = c0
	en = c1
	eo = c2
	ep = c3
	eq = c4
	er = c5
	es = c6
	et = c7
	eu = 0
	goto l
ca:
	cY = ak
	cZ = 1614
	c0 = x2
	c1 = x3
	c2 = x4
	c3 = x5
	c4 = x6
	c5 = x7
	c6 = x8
	c7 = ac
	goto h
u:
	cY = gJ
	cZ = gK
	c0 = gL
	c1 = gM
	c2 = gN
	c3 = gO
	c4 = gP
	c5 = gQ
	c6 = gR
	c7 = 0
	goto h
d:
	gJ = 0
	gK = bf
	gL = bg
	gM = bh
	gN = bi
	gO = bj
	gP = bk
	gQ = bl
	gR = bm
	goto u
m:
	bf = ed
	bg = ee
	bh = ef
	bi = eg
	bj = eh
	bk = ei
	bl = ej
	bm = 0
	goto d
f:
	ed = cc
	ee = cd
	ef = ce
	eg = cf
	eh = cg
	ei = ch
	ej = 0
	goto m
v:
	gI = 0
	cc = gG
	cd = gI
	ce = gI
	cf = gI
	cg = gI
	ch = gH
	goto f
cb:
	x1 = 0
	cY = x1
	cZ = xT
	c0 = xU
	c1 = xV
	c2 = xW
	c3 = xX
	c4 = xY
	c5 = xZ
	c6 = x1
	c7 = x0
	goto h
cc:
	ec = 0
	xT = xQ
	xU = ec
	xV = ec
	xW = ec
	xX = ec
	xY = ec
	xZ = xR
	x0 = xS
	goto cb
cd:
	xP = 0
	gJ = xI
	gK = xJ
	gL = xK
	gM = xL
	gN = xM
	gO = xN
	gP = xO
	gQ = xP
	gR = xP
	goto u
ce:
	cX = 0
	bf = xG
	bg = cX
	bh = cX
	bi = cX
	bj = cX
	bk = cX
	bl = cX
	bm = xH
	goto d
aF:
	xF = 0
	cc = kK
	cd = kL
	ce = kM
	cf = kN
	cg = xF
	ch = xF
	goto f
g:
	xE = 0
	kK = ca
	kL = xE
	kM = xE
	kN = cb
	goto aF
w:
	eb = 0
	xT = b1
	xU = eb
	xV = eb
	xW = gF
	xX = eb
	xY = eb
	xZ = eb
	x0 = r
	goto cb
aG:
	xC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < xC {
		goto cf
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = xD
	if xD != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cf:
	LQ = Fn9628(m)
	a = m.M
	if LQ != 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kI
	LR = m.G1
	LS = m.G38
	LT = *(*int32)(unsafe.Add(a, uint32(LS)))
	LU = m.Env.PyErr_Format(m, LT, LR+37992, b+64)
	a = m.M
fn:
	gE = 0
	xI = cH
	xJ = b1
	xK = gE
	xL = gE
	xM = 0
	xN = gE
	xO = gE
	goto cd
aH:
	ea = 0
	bf = kF
	bg = ea
	bh = ea
	bi = ea
	bj = ea
	bk = kG
	bl = ea
	bm = kH
	goto d
fk:
	oK = b + 172
	bN = 0
	oL = oJ
	O = bN
	x = bN
	bO = bN
	y = bN
	aX = fn
	aY = bN
	aL = bN
	W = bN
fo:
	if oL == 0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	oM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oM {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = oM + 1
fq:
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[213])))
	ii = Fn9465(m, FY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ii
	oN = 1590
	if ii != 0 {
		goto fr
	}
	oO = 0
	Bc = oN
	Bd = oO
	Be = oO
	Bf = aY
	goto bD
cg:
	kE = 0
	xh = w7
	xi = w8
	xj = w9
	xk = xa
	xl = xb
	xm = xc
	xn = xd
	xo = xe
	xp = xf
	xq = xg
	xr = kE
	xs = kE
	xt = kE
	xu = al
	xv = R
	xw = c
	xx = bV
	xy = bU
	xz = a2
	xA = d
	xB = d3
	goto fl
ch:
	gD = 0
	w7 = gD
	w8 = w1
	w9 = w2
	xa = w3
	xb = w4
	xc = w5
	xd = w6
	xe = gD
	xf = gD
	xg = gD
	goto cg
ci:
	gC = 0
	w1 = wZ
	w2 = gC
	w3 = gC
	w4 = w0
	w5 = gC
	w6 = gC
	goto ch
fp:
	Lf = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[205])))
	Lg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vN = *(*int32)(unsafe.Add(a, uint32(Lg)+72))
	if vN == 0 {
		goto fs
	}
	Lh = m.T0[vN].(func(*base.Module, int32, int32) int32)(m, l0, vM)
	a = m.M
	gt = Lh
ft:
	vO = 0
	if gt != 0 {
		goto fu
	}
	lh = 1636
	li = vO
	lj = aY
	goto ax
fv:
	bc = 0
	w7 = bc
	w8 = 1589
	w9 = bc
	xa = bc
	xb = bc
	xc = bc
	xd = bc
	xe = bc
	xf = vK
	xg = bc
	goto cg
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ii
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = FZ
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[210])))
	oP = 0
	bP = m.Env.PyObject_VectorcallMethod(m, F1, b+168, int32(-2147483646), oP)
	a = m.M
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9445(m, F2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oP
	ij = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oQ = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < oQ {
		goto cj
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = oR
	if oR != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
cj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cs
	if bP == cs {
		gY = oN
		gZ = cs
		g0 = aY
		goto r
	}
	Fn9445(m, aY)
	a = m.M
	ik = 1591
	oS = m.Env.PyObject_Size(m, bP)
	a = m.M
	if oS == -1 {
		ll = ik
		lm = cs
		goto aw
	}
	ct = m.Env.PyLong_FromSsize_t(m, oS)
	a = m.M
	if ct == 0 {
		ll = ik
		lm = cs
		goto aw
	}
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[213])))
	il = Fn9465(m, F4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = il
	if il == 0 {
		AN = cs
		goto bH
	}
	oT = 0
	oU = Fn9678(m, ct, il)
	a = m.M
	if oU < oT {
		AN = oT
		goto bH
	}
	oV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oV {
		goto ck
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = oW
	if oW != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ck:
	im = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oX = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < oX {
		goto cl
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = oY
	if oY != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cl:
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oZ
	if oU == oZ {
		goto fw
	}
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[197])))
	dv = Fn9465(m, F6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dv
	o0 = 1592
	if dv != 0 {
		goto fx
	}
	o1 = 0
	AK = o1
	AL = o1
	goto bI
fw:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dy
	fr = 1593
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[214])))
	aZ = Fn9465(m, Ge)
	a = m.M
	if aZ == dy {
		ll = fr
		lm = dy
		goto aw
	}
	Gf = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[215])))
	Gg = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(Gg)+72))
	if pe == 0 {
		goto fy
	}
	Gh = m.T0[pe].(func(*base.Module, int32, int32) int32)(m, aZ, pd)
	a = m.M
	ag = Gh
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	if ag != 0 {
		goto fA
	}
	gU = fr
	gV = aZ
	gW = dy
	goto s
fx:
	F7 = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	F8 = m.G28
	if F7 == F8 {
		goto fB
	}
	dx = 0
	fo = -2147483647
	fp = U
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dx
	F9 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Gc = Fn9476(m, Gb, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Gc
	Fn9445(m, dx)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+184))
	o6 = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < o6 {
		goto cm
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = o7
	if o7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cm:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o9 != 0 {
		goto fC
	}
	cu = 0
	AU = o0
	AV = cu
	AW = cu
	AX = cu
	AY = cu
	AZ = cu
	A0 = cu
	A1 = o8
	goto bF
fB:
	in = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	o2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < o2 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = o2 + 1
fD:
	o3 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < o3 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = o3 + 1
fE:
	io = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = in
	ip = 2
	iq = b + 168
	o4 = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < o4 {
		dx = dw
		fo = ip
		fp = iq
		goto aI
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = o5
	if o5 != 0 {
		dx = dw
		fo = ip
		fp = iq
		goto aI
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
	dx = dw
	fo = ip
	fp = iq
	goto aI
fC:
	fq = 0
	Fn9517(m, o9, fq, fq, fq)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pa = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < pa {
		goto cn
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = pb
	if pb != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cn:
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pc
	AK = fq
	AL = pc
	goto bI
fy:
	Gi = m.Env.PyObject_GetAttr(m, aZ, pd)
	a = m.M
	ag = Gi
	goto fz
fA:
	pf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pf {
		goto co
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pg
	if pg != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
co:
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[217])))
	dz = Fn9465(m, Gk)
	a = m.M
	if dz == 0 {
		gU = fr
		gV = 0
		gW = dy
		goto s
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Gm = m.G28
	if Gl == Gm {
		goto fF
	}
	fs = -2147483646
	ft = ag
	fu = U
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Gn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	Go = Fn9476(m, ft, fu, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Go
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9445(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	pl = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pl {
		goto cp
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pm
	if pm != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cp:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	pn = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < pn {
		goto cq
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = po
	if po != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
cq:
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = pp
	d = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d != 0 {
		goto fG
	}
	bQ = 0
	A2 = pp
	A3 = fr
	A4 = bQ
	A5 = bQ
	A6 = bQ
	A7 = bQ
	A8 = bQ
	A9 = bQ
	Ba = bQ
	goto bE
fF:
	it = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = it
	cv = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < ph {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = ph + 1
fH:
	pi = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pi {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = pi + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cv
	iu = 3
	iv = b + 168
	pj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pj {
		fs = iu
		ft = cv
		fu = iv
		goto aJ
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pk
	if pk != 0 {
		fs = iu
		ft = cv
		fu = iv
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	fs = iu
	ft = cv
	fu = iv
	goto aJ
fG:
	pq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pq {
		goto cr
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pr
	if pr != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cr:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fv
	Gq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[218])))
	ix = Fn9465(m, Gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ix
	fw = 1594
	if ix == fv {
		gY = fw
		gZ = fv
		g0 = d
		goto r
	}
	cw = Fn9649(m, d, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	if cw == 0 {
		AI = fw
		AJ = fv
		goto bJ
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ps = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ps {
		goto cs
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = pt
	if pt != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cs:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iz
	Gs = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[219])))
	iA = Fn9465(m, Gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iA
	if iA == iz {
		AG = fw
		AH = iz
		goto bK
	}
	iB = 0
	pu = Fn9675(m, cw, iA)
	a = m.M
	if pu < iB {
		gY = fw
		gZ = iB
		g0 = d
		goto r
	}
	pv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pv {
		goto ct
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = pw
	if pw != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	iC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	px = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < px {
		goto cu
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = py
	if py != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
cu:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pz
	if pu == pz {
		goto fJ
	}
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iD
	iE = 1595
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[197])))
	a0 = Fn9465(m, Gv)
	a = m.M
	if a0 == iD {
		AG = iE
		AH = iD
		goto bK
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Gx = m.G28
	if Gw == Gx {
		goto fK
	}
	dC = 0
	bR = a0
	fx = -2147483647
	fy = U
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dC
	Gy = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Gz
	GA = Fn9476(m, bR, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GA
	Fn9445(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	pE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < pE {
		goto cv
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = pF
	if pF != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cv:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if pG != 0 {
		goto fL
	}
	lh = iE
	li = 0
	lj = d
	goto ax
fJ:
	GB = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[199])))
	GC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(GC)+72))
	if pL == 0 {
		goto fM
	}
	GD = m.T0[pL].(func(*base.Module, int32, int32) int32)(m, l0, pK)
	a = m.M
	fA = GD
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fA
	pM = 1596
	if fA == 0 {
		AI = pM
		AJ = iB
		goto bJ
	}
	iI = 0
	GF = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[221])))
	pN = Fn9666(m, fA, GG)
	a = m.M
	if pN < iI {
		gY = pM
		gZ = iI
		g0 = d
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pO = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < pO {
		goto cw
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = pP
	if pP != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
cw:
	pQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pQ
	if pN == pQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iK
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[201])))
	GJ = Fn9476(m, GI, oK, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GJ
	Fn9445(m, iK)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fB != 0 {
		goto fO
	}
	lh = 1597
	li = iK
	lj = d
	goto ax
fK:
	dA = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pA {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = pA + 1
fP:
	pB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pB {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = pB + 1
fQ:
	iF = 2
	iG = b + 168
	pC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pC {
		dC = dB
		bR = dA
		fx = iF
		fy = iG
		goto aK
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pD
	if pD != 0 {
		dC = dB
		bR = dA
		fx = iF
		fy = iG
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	dC = dB
	bR = dA
	fx = iF
	fy = iG
	goto aK
fL:
	fz = 0
	Fn9517(m, pG, fz, fz, fz)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pH = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < pH {
		goto cy
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = pI
	if pI != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
cy:
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pJ
	Bc = iE
	Bd = fz
	Be = pJ
	Bf = d
	goto bD
fM:
	GE = m.Env.PyObject_GetAttr(m, l0, pK)
	a = m.M
	fA = GE
	goto fN
cx:
	pT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < pT {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = pT + 1
fR:
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[222])))
	cx = Fn9465(m, GL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	pU = 1598
	if cx == 0 {
		goto bL
	}
	pV = Fn9649(m, d, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = pV
	if pV == 0 {
		goto bL
	}
	pW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pW {
		goto cz
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pX
	if pX != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cz:
	pY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = pY
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	GM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = GM
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[210])))
	GP = m.Env.PyObject_VectorcallMethod(m, GO, b+168, int32(-2147483646), pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GP
	Fn9445(m, i)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pZ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < pZ {
		goto cA
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = p0
	if p0 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
cA:
	p1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p1
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o != 0 {
		goto fS
	}
	bS = 0
	Bq = p1
	Br = pU
	Bs = bS
	Bt = bS
	Bu = bS
	Bv = bS
	Bw = bS
	Bx = bS
	By = bS
	Bz = d
	goto bB
fO:
	pR = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pR {
		goto cB
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pS
	if pS != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	goto cx
fS:
	Fn9445(m, bO)
	a = m.M
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fC
	p2 = 1599
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[223])))
	a1 = Fn9465(m, GR)
	a = m.M
	if a1 == 0 {
		X = 0
		bo = X
		bp = p2
		bq = X
		br = X
		bs = X
		bt = fC
		bu = X
		bv = X
		bw = X
		bx = X
		by = X
		bz = X
		bA = X
		bB = x
		bC = y
		bD = O
		bE = W
		bF = aL
		bG = o
		bH = d
		goto c
	}
	GS = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	GT = m.G28
	if GS == GT {
		goto fT
	}
	bT = a1
	fD = -2147483647
	fE = U
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	GU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = GU
	GV = Fn9476(m, bT, fE, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9445(m, GW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	p7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < p7 {
		goto cC
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = p8
	if p8 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cC:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bU != 0 {
		goto fU
	}
	Y = 0
	bo = Y
	bp = p2
	bq = Y
	br = Y
	bs = Y
	bt = fC
	bu = Y
	bv = Y
	bw = Y
	bx = Y
	by = Y
	bz = Y
	bA = Y
	bB = x
	bC = y
	bD = O
	bE = W
	bF = aL
	bG = o
	bH = d
	goto c
fT:
	iM = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iM
	dD = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < p3 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = p3 + 1
fV:
	p4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < p4 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = p4 + 1
fW:
	iN = 2
	iO = b + 168
	p5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < p5 {
		bT = dD
		fD = iN
		fE = iO
		goto aL
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = p6
	if p6 != 0 {
		bT = dD
		fD = iN
		fE = iO
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	bT = dD
	fD = iN
	fE = iO
	goto aL
fU:
	Fn9445(m, aL)
	a = m.M
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iP
	GX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[224])))
	iQ = Fn9465(m, GY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iQ
	p9 = 1600
	if iQ == 0 {
		Z = 0
		Ae = Z
		Af = p9
		Ag = Z
		Ah = Z
		Ai = Z
		Aj = iP
		Ak = Z
		Al = Z
		Am = Z
		An = Z
		Ao = Z
		Ap = Z
		Aq = Z
		Ar = W
		goto bN
	}
	bV = Fn9649(m, d, iQ)
	a = m.M
	if bV == 0 {
		aa = 0
		As = aa
		At = p9
		Au = aa
		Av = aa
		Aw = aa
		Ax = iP
		Ay = aa
		Az = aa
		AA = aa
		AB = aa
		AC = aa
		AD = aa
		AE = aa
		AF = W
		goto bM
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qa = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < qa {
		goto cD
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = qb
	if qb != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
cD:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fF
	Fn9445(m, W)
	a = m.M
	iS = 1601
	GZ = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[225])))
	cy = Fn9465(m, G2)
	a = m.M
	if cy == 0 {
		le = iS
		lf = 0
		lg = fF
		goto ay
	}
	qc = Fn9710(m, bV, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qc
	if qc == 0 {
		le = iS
		lf = cy
		lg = fF
		goto ay
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qd {
		goto cE
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qe
	if qe != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cE:
	G3 = m.G11
	cz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if G3 == cz {
		goto cF
	}
	G4 = m.G12
	if cz == G4 {
		goto cF
	}
	G6 = m.G5
	if cz != G6 {
		goto fX
	}
cF:
	G7 = m.G11
	qh = base.B2i32(cz != G7)
	fG = cz
fY:
	qi = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < qi {
		goto cG
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = qj
	if qj != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	if qh != 0 {
		goto fZ
	}
	if 1073741823 < fH {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fH + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	qk = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G9
	ql = 0
	Ha = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[227])))
	Hb = m.Env.PyObject_VectorcallMethod(m, Ha, b+168, int32(-2147483646), ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Hb
	Fn9445(m, o)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fI != 0 {
		goto f1
	}
	iT = 0
	z9 = 1603
	Aa = iT
	Ab = iT
	Ac = ql
	Ad = iT
	goto bO
fX:
	qf = 0
	qg = m.Env.PyObject_IsTrue(m, cz)
	a = m.M
	if qg < qf {
		z6 = qf
		z7 = iS
		goto bP
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qh = base.B2i32(qg == 0)
	fG = G8
	goto fY
n:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[228])))
	a3 = Fn9465(m, Hs)
	a = m.M
	if a3 == dE {
		goto bS
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	Hu = m.G28
	if Ht == Hu {
		goto f2
	}
	bW = a3
	fL = U
	fM = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Hv
	Hw = Fn9476(m, bW, fL, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Hw
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9445(m, Hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qI {
		goto cH
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qJ
	if qJ != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cH:
	c = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if c == 0 {
		goto bS
	}
	Fn9445(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	qK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qK {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = qK + 1
f3:
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[229])))
	i1 = Fn9465(m, Hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i1
	i2 = 1609
	if i1 == 0 {
		goto b0
	}
	cA = Fn9649(m, d, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	if cA == 0 {
		goto b0
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	qL = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < qL {
		goto cI
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = qM
	if qM != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
cI:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cA
	HC = m.Env.PyObject_VectorcallMethod(m, HB, b+168, int32(-2147483646), qN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = HC
	Fn9445(m, i)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qO {
		goto cJ
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qP
	if qP != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cJ:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if i5 == i4 {
		yH = i2
		yI = i4
		goto b1
	}
	HD = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[230])))
	HE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(HE)+76))
	if qR == 0 {
		goto f4
	}
	HF = m.T0[qR].(func(*base.Module, int32, int32, int32) int32)(m, c, qQ, i5)
	a = m.M
	qS = HF
f5:
	fN = 0
	if qS < fN {
		kY = i2
		kZ = fN
		goto aB
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qT = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < qT {
		goto cK
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = qU
	if qU != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	qV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qV {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = qV + 1
f6:
	fO = 1610
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[231])))
	cB = Fn9465(m, HI)
	a = m.M
	if cB == 0 {
		kY = fO
		kZ = fN
		goto aB
	}
	qW = Fn9649(m, d, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qW
	if qW != 0 {
		goto f7
	}
	k0 = fO
	k1 = cB
	k2 = fN
	goto aA
cL:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a2 = qD
	goto n
fZ:
	if 1073741823 < fH {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fH + 1
f8:
	Hc = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[232])))
	Hd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(Hd)+72))
	if qp == 0 {
		goto f9
	}
	He = m.T0[qp].(func(*base.Module, int32, int32) int32)(m, l0, qo)
	a = m.M
	s = He
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	qq = 1606
	if s == 0 {
		z5 = fF
		goto bQ
	}
	Hg = m.G11
	if s == Hg {
		goto cM
	}
	Hh = m.G12
	if s == Hh {
		goto cM
	}
	Hi = m.G5
	if s != Hi {
		goto gb
	}
cM:
	Hj = m.G11
	qt = base.B2i32(s == Hj)
gc:
	fJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if qt != 0 {
		goto gd
	}
	if 1073741823 < fJ {
		goto cN
	}
	qu = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qu
	if qu != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Hk = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[233])))
	qv = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < qv {
		iV = iU
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = qv + 1
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[233])))
	iV = Hm
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iV
	qy = iV
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qy
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[227])))
	Hq = m.Env.PyObject_VectorcallMethod(m, Hp, b+168, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Hq
	Fn9445(m, o)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	qz = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < qz {
		goto cO
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = qA
	if qA != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cO:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iX
	fK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fK == iX {
		z6 = iX
		z7 = qq
		goto bP
	}
	qB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qB {
		a2 = fK
		goto n
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qC
	if qC != 0 {
		a2 = fK
		goto n
	}
	qD = fK
	goto cL
f1:
	qm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qm {
		a2 = fI
		goto n
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qn
	if qn == 0 {
		qD = fI
		goto cL
	}
	a2 = fI
	goto n
f9:
	Hf = m.Env.PyObject_GetAttr(m, l0, qo)
	a = m.M
	s = Hf
	goto ga
gb:
	qr = 0
	qs = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if qs < qr {
		z5 = qr
		goto bQ
	}
	qt = qs
	goto gc
gd:
	if 1073741823 < fJ {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	qw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qw {
		goto cP
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qx
	if qx != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	qy = Hn
	goto gf
f2:
	iY = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iY
	dF = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < qE {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = qE + 1
gh:
	qF = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qF {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = qF + 1
gi:
	iZ = 2
	i0 = b + 168
	qG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < qG {
		bW = dF
		fL = i0
		fM = iZ
		goto aM
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = qH
	if qH != 0 {
		bW = dF
		fL = i0
		fM = iZ
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bW = dF
	fL = i0
	fM = iZ
	goto aM
f4:
	HG = m.Env.PyObject_SetAttr(m, c, qQ, i5)
	a = m.M
	qS = HG
	goto f5
f7:
	qX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qX {
		goto cQ
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qY
	if qY != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = HJ
	HK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[210])))
	qZ = 0
	HM = m.Env.PyObject_VectorcallMethod(m, HL, b+168, int32(-2147483646), qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = HM
	Fn9445(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qZ
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	q0 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < q0 {
		goto cR
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = q1
	if q1 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
cR:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if i9 == i8 {
		yH = fO
		yI = i8
		goto b1
	}
	HN = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[234])))
	HO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q3 = *(*int32)(unsafe.Add(a, uint32(HO)+76))
	if q3 == 0 {
		goto gj
	}
	HP = m.T0[q3].(func(*base.Module, int32, int32, int32) int32)(m, c, q2, i9)
	a = m.M
	q4 = HP
gk:
	q5 = 0
	if q5 <= q4 {
		goto gl
	}
	bX = 0
	y4 = q5
	y5 = fO
	y6 = bX
	y7 = bX
	y8 = bX
	y9 = bX
	za = bX
	zb = bX
	zc = bX
	goto bW
gj:
	HQ = m.Env.PyObject_SetAttr(m, c, q2, i9)
	a = m.M
	q4 = HQ
	goto gk
gl:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+188))
	q6 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < q6 {
		goto cS
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = q7
	if q7 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
cS:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fP
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[235])))
	jb = Fn9465(m, HS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jb
	jc = 1611
	if jb == fP {
		kY = jc
		kZ = fP
		goto aB
	}
	q8 = Fn9649(m, d, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q8
	if q8 == 0 {
		k0 = jc
		k1 = 0
		k2 = fP
		goto aA
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	q9 = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < q9 {
		goto cT
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = ra
	if ra != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cT:
	rb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rb
	HT = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[236])))
	rd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	HU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	re = *(*int32)(unsafe.Add(a, uint32(HU)+76))
	if re == rb {
		goto gm
	}
	HV = m.T0[re].(func(*base.Module, int32, int32, int32) int32)(m, c, rc, rd)
	a = m.M
	rf = HV
gn:
	dG = 0
	if rf < dG {
		gS = jc
		gT = dG
		goto t
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+184))
	rg = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < rg {
		goto cU
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = rh
	if rh != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
cU:
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+56))
	if rk == ri {
		goto gp
	}
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+4))
	if rl != 0 {
		goto gq
	}
gp:
	HX = *(*int32)(unsafe.Add(a, uint32(rj)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = HX
	HY = m.G1
	HZ = m.G13
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)))
	H1 = m.Env.PyErr_Format(m, H0, HY+52105, b)
	a = m.M
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fQ
	kU = 1614
	kV = fQ
	kW = fQ
	kX = fQ
	goto aC
gm:
	HW = m.Env.PyObject_SetAttr(m, c, rc, rd)
	a = m.M
	rf = HW
	goto gn
gq:
	H2 = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[237])))
	e = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, d, H3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	if e == 0 {
		a4 = 0
		k4 = a4
		k5 = 1614
		k6 = a4
		k7 = a4
		k8 = dG
		k9 = a4
		la = a4
		lb = a4
		lc = a4
		ld = a4
		goto az
	}
	rm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H4 = m.G21
	if rm == H4 {
		goto gr
	}
	H5 = m.G20
	if rm != H5 {
		goto gs
	}
	rn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if rn != 11 {
		dI = rn
		goto cV
	}
	ro = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < rp {
		jg = ro
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = rp + 1
	H6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jg = H6
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jf
	dH = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < rq {
		jh = jg
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = rq + 1
	H7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jh = H7
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dH
	fR = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	rr = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < rr {
		ji = jh
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = rr + 1
	H8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ji = H8
gv:
	fS = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	rs = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < rs {
		jj = ji
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = rs + 1
	H9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jj = H9
gw:
	fT = *(*int32)(unsafe.Add(a, uint32(jj)+16))
	rt = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < rt {
		jk = jj
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = rt + 1
	Ia = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jk = Ia
gx:
	fU = *(*int32)(unsafe.Add(a, uint32(jk)+20))
	ru = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < ru {
		jl = jk
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = ru + 1
	Ib = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jl = Ib
gy:
	fV = *(*int32)(unsafe.Add(a, uint32(jl)+24))
	rv = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < rv {
		jm = jl
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = rv + 1
	Ic = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jm = Ic
gz:
	fW = *(*int32)(unsafe.Add(a, uint32(jm)+28))
	rw = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < rw {
		jn = jm
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = rw + 1
	Id = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jn = Id
gA:
	fX = *(*int32)(unsafe.Add(a, uint32(jn)+32))
	rx = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < rx {
		jo = jn
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = rx + 1
	Ie = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jo = Ie
gB:
	fY = *(*int32)(unsafe.Add(a, uint32(jo)+36))
	ry = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < ry {
		rz = jo
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = ry + 1
	If = *(*int32)(unsafe.Add(a, uint32(e)+12))
	rz = If
gC:
	jp = *(*int32)(unsafe.Add(a, uint32(rz)+40))
	rA = *(*int32)(unsafe.Add(a, uint32(jp)))
	if rA <= 1073741823 {
		rQ = rA
		rR = dH
		rS = fT
		rT = fU
		rU = fS
		rV = fR
		rW = fX
		jt = jp
		rX = fY
		rY = fW
		rZ = fV
		goto cW
	}
	ju = dH
	jv = fT
	jw = fU
	jx = fS
	jy = fR
	jz = fX
	jA = jp
	jB = fY
	jC = fW
	jD = fV
cX:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	r0 = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < r0 {
		goto cY
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = r1
	if r1 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	dM = ju
	ai = jv
	aN = jw
	aO = jx
	aP = jy
	aj = jz
	ac = jA
	ak = jB
	al = jC
	R = jD
aN:
	IB = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[238])))
	sb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	IC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(IC)+76))
	if sc == 0 {
		goto gD
	}
	ID = m.T0[sc].(func(*base.Module, int32, int32, int32) int32)(m, c, sa, sb)
	a = m.M
	sd = ID
gE:
	se = 0
	if sd < se {
		kO = se
		goto aE
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sf = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < sf {
		goto cZ
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = sg
	if sg != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
cZ:
	sh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sh
	IF = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[239])))
	IG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(IG)+76))
	if sj == sh {
		goto gF
	}
	IH = m.T0[sj].(func(*base.Module, int32, int32, int32) int32)(m, c, si, dM)
	a = m.M
	sk = IH
gG:
	sl = 0
	if sk < sl {
		kO = sl
		goto aE
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	sm = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < sm {
		goto c0
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = sn
	if sn != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
c0:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = so
	IJ = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[240])))
	IK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(IK)+76))
	if sq == so {
		goto gH
	}
	IL = m.T0[sq].(func(*base.Module, int32, int32, int32) int32)(m, c, sp, aP)
	a = m.M
	sr = IL
gI:
	ss = 0
	if sr < ss {
		kO = ss
		goto aE
	}
	st = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < st {
		goto c1
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = su
	if su != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
c1:
	IN = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[241])))
	IO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(IO)+76))
	if sw == 0 {
		goto gJ
	}
	IP = m.T0[sw].(func(*base.Module, int32, int32, int32) int32)(m, c, sv, aO)
	a = m.M
	sx = IP
gK:
	sy = 0
	if sy <= sx {
		goto gL
	}
	ya = 0
	yb = sy
	goto b9
gs:
	jF = 1612
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto gM
	}
	r2 = 0
	kU = jF
	kV = r2
	kW = r2
	kX = dG
	goto aC
cW:
	*(*int32)(unsafe.Add(a, uint32(jt))) = rQ + 1
	ju = rR
	jv = rS
	jw = rT
	jx = rU
	jy = rV
	jz = rW
	jA = jt
	jB = rX
	jC = rY
	jD = rZ
	goto cX
gN:
	jr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jr
	rF = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < rF {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = rF + 1
gO:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dJ
	rG = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < rG {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = rG + 1
gP:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	rH = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < rH {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = rH + 1
gQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	rI = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < rI {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = rI + 1
gR:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	rJ = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < rJ {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = rJ + 1
gS:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	rK = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < rK {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = rK + 1
gT:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	rL = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rL {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = rL + 1
gU:
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	rM = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < rM {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = rM + 1
gV:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	rN = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < rN {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = rN + 1
gW:
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	rO = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < rO {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = rO + 1
gX:
	js = *(*int32)(unsafe.Add(a, uint32(e)+56))
	rP = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741824 <= rP {
		ju = dJ
		jv = f1
		jw = f2
		jx = f0
		jy = fZ
		jz = f5
		jA = js
		jB = f6
		jC = f4
		jD = f3
		goto cX
	}
	rQ = rP
	rR = dJ
	rS = f1
	rT = f2
	rU = f0
	rV = fZ
	rW = f5
	jt = js
	rX = f6
	rY = f4
	rZ = f3
	goto cW
cV:
	if dI < 12 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 11
	Ig = m.G1
	Ih = m.G38
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)))
	Ij = m.Env.PyErr_Format(m, Ii, Ig+88972, b+80)
	a = m.M
	gS = 1612
	gT = dG
	goto t
gr:
	rB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if rB == 11 {
		goto gN
	}
	dI = rB
	goto cV
gY:
	jq = 0
	rC = 1612
	if dI < jq {
		gS = rC
		gT = jq
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dI
	rD = m.G1
	if dI == 1 {
		goto gZ
	}
	rE = 18628
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rD + rE
	Ik = m.G38
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)))
	Im = m.Env.PyErr_Format(m, Il, rD+37992, b+96)
	a = m.M
	gS = rC
	gT = jq
	goto t
gZ:
	rE = 89434
	goto g0
gM:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	r3 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < r3 {
		goto c2
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = r4
	if r4 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
c2:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r5
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = *(*int32)(unsafe.Add(a, uint32(Io)+112))
	r6 = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if r6 == 0 {
		a5 = 0
		ev = a5
		ew = In + 18628
		ex = a5
		ey = a5
		ez = a5
		eA = a5
		eB = r5
		eC = a5
		eD = a5
		eE = a5
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r6
	Ip = m.G1
	jH = 0
	dK = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if dK == 0 {
		yc = Ip + 89434
		yd = 1
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dK
	Iq = m.G1
	z = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if z == 0 {
		yc = Iq + 18628
		yd = 2
		goto b8
	}
	Ir = m.G1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Q == 0 {
		ye = Ir + 18628
		yf = 3
		yg = z
		goto b7
	}
	Is = m.G1
	ab = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ab == 0 {
		yh = Is + 18628
		yi = 4
		yj = Q
		yk = z
		goto b6
	}
	It = m.G1
	ah = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ah == 0 {
		yl = It + 18628
		ym = 5
		yn = ab
		yo = Q
		yp = z
		goto b5
	}
	Iu = m.G1
	aM = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aM == 0 {
		yq = Iu + 18628
		yr = 6
		ys = ab
		yt = ah
		yu = Q
		yv = z
		goto b4
	}
	Iv = m.G1
	a6 = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if a6 == 0 {
		yw = Iv + 18628
		yx = 7
		yy = ab
		yz = ah
		yA = Q
		yB = z
		yC = aM
		goto b3
	}
	Iw = m.G1
	bY = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if bY == 0 {
		ev = jH
		ew = Iw + 18628
		ex = 8
		ey = ab
		ez = ah
		eA = Q
		eB = z
		eC = 0
		eD = a6
		eE = aM
		goto k
	}
	Ix = m.G1
	cC = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cC == 0 {
		ev = jH
		ew = Ix + 18628
		ex = 9
		ey = ab
		ez = ah
		eA = Q
		eB = z
		eC = bY
		eD = a6
		eE = aM
		goto k
	}
	Iy = m.G1
	dL = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if dL == 0 {
		ev = cC
		ew = Iy + 18628
		ex = 10
		ey = ab
		ez = ah
		eA = Q
		eB = z
		eC = bY
		eD = a6
		eE = aM
		goto k
	}
	r7 = 0
	Iz = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	IA = Fn9627(m, Iz, 11)
	a = m.M
	if !(r7 <= IA) {
		zo = cC
		zp = jF
		zq = z
		zr = Q
		zs = ab
		zt = ah
		zu = aM
		zv = a6
		zw = bY
		zx = dL
		zy = k
		zz = r7
		goto bU
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r8 {
		dM = dK
		ai = ab
		aN = ah
		aO = Q
		aP = z
		aj = bY
		ac = dL
		ak = cC
		al = a6
		R = aM
		goto aN
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = r9
	if r9 != 0 {
		dM = dK
		ai = ab
		aN = ah
		aO = Q
		aP = z
		aj = bY
		ac = dL
		ak = cC
		al = a6
		R = aM
		goto aN
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dM = dK
	ai = ab
	aN = ah
	aO = Q
	aP = z
	aj = bY
	ac = dL
	ak = cC
	al = a6
	R = aM
	goto aN
gD:
	IE = m.Env.PyObject_SetAttr(m, c, sa, sb)
	a = m.M
	sd = IE
	goto gE
gF:
	II = m.Env.PyObject_SetAttr(m, c, si, dM)
	a = m.M
	sk = II
	goto gG
gH:
	IM = m.Env.PyObject_SetAttr(m, c, sp, aP)
	a = m.M
	sr = IM
	goto gI
gJ:
	IQ = m.Env.PyObject_SetAttr(m, c, sv, aO)
	a = m.M
	sx = IQ
	goto gK
gL:
	sz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sz {
		goto c3
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sA
	if sA != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
c3:
	IR = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[242])))
	IS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(IS)+76))
	if sC == 0 {
		goto g1
	}
	IT = m.T0[sC].(func(*base.Module, int32, int32, int32) int32)(m, c, sB, ai)
	a = m.M
	sD = IT
g2:
	sE = 0
	sF = 1613
	if sE <= sD {
		goto g3
	}
	sG = 0
	kP = sF
	kQ = sG
	kR = sG
	kS = ai
	kT = sE
	goto aD
g1:
	IU = m.Env.PyObject_SetAttr(m, c, sB, ai)
	a = m.M
	sD = IU
	goto g2
g3:
	sH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < sH {
		goto c4
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = sI
	if sI != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
c4:
	IV = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[243])))
	IW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sK = *(*int32)(unsafe.Add(a, uint32(IW)+76))
	if sK == 0 {
		goto g4
	}
	IX = m.T0[sK].(func(*base.Module, int32, int32, int32) int32)(m, c, sJ, aN)
	a = m.M
	sL = IX
g5:
	sM = 0
	if sM <= sL {
		goto g6
	}
	jK = 0
	kP = sF
	kQ = jK
	kR = jK
	kS = jK
	kT = sM
	goto aD
g4:
	IY = m.Env.PyObject_SetAttr(m, c, sJ, aN)
	a = m.M
	sL = IY
	goto g5
g6:
	sN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sN {
		goto c5
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sO
	if sO != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
c5:
	Fn9445(m, y)
	a = m.M
	Fn9445(m, x)
	a = m.M
	IZ = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[244])))
	I0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(I0)+76))
	if sQ == 0 {
		goto g7
	}
	I1 = m.T0[sQ].(func(*base.Module, int32, int32, int32) int32)(m, c, sP, aj)
	a = m.M
	sR = I1
g8:
	sS = 0
	if sS <= sR {
		goto g9
	}
	dN = 0
	x2 = dN
	x3 = dN
	x4 = dN
	x5 = dN
	x6 = dN
	x7 = sS
	x8 = aj
	goto ca
g7:
	I2 = m.Env.PyObject_SetAttr(m, c, sP, aj)
	a = m.M
	sR = I2
	goto g8
g9:
	sT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sT {
		goto c6
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = sU
	if sU != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
c6:
	I3 = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[245])))
	I4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(I4)+76))
	if sW == 0 {
		goto ha
	}
	I5 = m.T0[sW].(func(*base.Module, int32, int32, int32) int32)(m, c, sV, ak)
	a = m.M
	sX = I5
hb:
	sY = 0
	if sY <= sX {
		goto hc
	}
	cD = 0
	x2 = cD
	x3 = cD
	x4 = cD
	x5 = cD
	x6 = cD
	x7 = sY
	x8 = cD
	goto ca
ha:
	I6 = m.Env.PyObject_SetAttr(m, c, sV, ak)
	a = m.M
	sX = I6
	goto hb
hc:
	sZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < sZ {
		goto c7
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = s0
	if s0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
c7:
	I7 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[246])))
	I8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(I8)+76))
	if s2 == 0 {
		goto hd
	}
	I9 = m.T0[s2].(func(*base.Module, int32, int32, int32) int32)(m, c, s1, ac)
	a = m.M
	s3 = I9
he:
	s4 = 0
	if s4 <= s3 {
		goto hf
	}
	bZ = 0
	cY = bZ
	cZ = 1614
	c0 = bZ
	c1 = bZ
	c2 = bZ
	c3 = bZ
	c4 = bZ
	c5 = s4
	c6 = bZ
	c7 = ac
	goto h
hd:
	Ja = m.Env.PyObject_SetAttr(m, c, s1, ac)
	a = m.M
	s3 = Ja
	goto he
hf:
	s5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < s5 {
		goto c8
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = s6
	if s6 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
c8:
	Jb = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[240])))
	Jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(Jc)+72))
	if s8 == 0 {
		goto hg
	}
	Jd = m.T0[s8].(func(*base.Module, int32, int32) int32)(m, c, s7)
	a = m.M
	jL = Jd
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jL
	jM = 1615
	jN = 0
	if jL == jN {
		gG = jM
		gH = jN
		goto v
	}
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[247])))
	cE = Fn9465(m, Jg)
	a = m.M
	if cE != 0 {
		goto hi
	}
	f7 = 0
	cc = jM
	cd = f7
	ce = f7
	cf = f7
	cg = f7
	ch = jN
	goto f
hg:
	Je = m.Env.PyObject_GetAttr(m, c, s7)
	a = m.M
	jL = Je
	goto hh
hi:
	s9 = 0
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ta = Fn9677(m, Jh, cE)
	a = m.M
	if ta < s9 {
		xQ = jM
		xR = s9
		xS = cE
		goto cc
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	tb = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < tb {
		goto c9
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = tc
	if tc != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	td = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < td {
		goto da
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = te
	if te != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
da:
	if ta == 0 {
		goto hj
	}
	tf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = tf
	Ji = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[240])))
	Jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	th = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if th == tf {
		goto hk
	}
	Jk = m.T0[th].(func(*base.Module, int32, int32) int32)(m, c, tg)
	a = m.M
	b0 = Jk
hl:
	ti = 1617
	f8 = 0
	if b0 == f8 {
		gG = ti
		gH = f8
		goto v
	}
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[248])))
	a7 = Fn9798(m, b0, Jn)
	a = m.M
	if a7 != 0 {
		goto hm
	}
	f9 = 0
	xI = b0
	xJ = ti
	xK = f9
	xL = f9
	xM = f9
	xN = f9
	xO = f8
	goto cd
hj:
	tt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+56))
	if tu == 0 {
		goto hn
	}
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+4))
	if tv != 0 {
		goto ho
	}
hn:
	Jy = *(*int32)(unsafe.Add(a, uint32(tt)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Jy
	Jz = m.G1
	JA = m.G13
	JB = *(*int32)(unsafe.Add(a, uint32(JA)))
	JC = m.Env.PyErr_Format(m, JB, Jz+52105, b+16)
	a = m.M
	jQ = 0
	kK = 1618
	kL = jQ
	kM = jQ
	kN = jQ
	goto aF
hk:
	Jl = m.Env.PyObject_GetAttr(m, c, tg)
	a = m.M
	b0 = Jl
	goto hl
hm:
	tj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < tj {
		goto db
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = tk
	if tk != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
db:
	Jo = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[249])))
	Jp = m.G5
	if jP == Jp {
		goto hp
	}
	tl = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Jq = *(*int32)(unsafe.Add(a, uint32(tl)+84))
	Jr = m.G10
	if tl == Jr {
		goto dc
	}
	if Jq&268435456 == 0 {
		goto dc
	}
hp:
	Js = m.Env.PyNumber_Remainder(m, jP, a7)
	a = m.M
	cF = Js
hq:
	dO = 1616
	if cF == 0 {
		kF = dO
		kG = f8
		kH = a7
		goto aH
	}
	tm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < tm {
		goto dd
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = tn
	if tn != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dd:
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Ju
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	Jv = m.G59
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	dP = Fn9476(m, Jw, b+172, -2147483647)
	a = m.M
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9445(m, Jx)
	a = m.M
	to = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = to
	tp = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < tp {
		goto de
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = tq
	if tq != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
de:
	if dP == 0 {
		xG = dO
		xH = to
		goto ce
	}
	cG = 0
	Fn9517(m, dP, cG, cG, cG)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < tr {
		ca = dO
		cb = cG
		goto g
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ts
	if ts != 0 {
		ca = dO
		cb = cG
		goto g
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	ca = dO
	cb = cG
	goto g
dc:
	Jt = m.Env.PyUnicode_Format(m, jP, a7)
	a = m.M
	cF = Jt
	goto hq
ho:
	b1 = 1618
	ga = 0
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[250])))
	r = m.T0[tv].(func(*base.Module, int32, int32) int32)(m, d, JE)
	a = m.M
	if r == ga {
		ca = b1
		cb = ga
		goto g
	}
	tw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	JF = m.G21
	if tw == JF {
		goto hr
	}
	JG = m.G20
	if tw != JG {
		goto hs
	}
	tx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if tx != 3 {
		dQ = tx
		goto df
	}
	ty = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ty)))
	tz = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < tz {
		jR = ty
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = tz + 1
	JH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jR = JH
ht:
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < tA {
		tB = jR
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = tA + 1
	JI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	tB = JI
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(tB)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(jT)))
	if tC <= 1073741823 {
		tJ = gb
		tK = tC
		jX = jT
		goto dg
	}
	dR = gb
	dS = jT
dh:
	tL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < tL {
		am = dR
		S = dS
		goto x
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = tM
	if tM == 0 {
		tT = dR
		tU = dS
		tV = r
		goto di
	}
	am = dR
	S = dS
x:
	JW = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[251])))
	JX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tX = *(*int32)(unsafe.Add(a, uint32(JX)+76))
	if tX == 0 {
		goto hv
	}
	JY = m.T0[tX].(func(*base.Module, int32, int32, int32) int32)(m, c, tW, am)
	a = m.M
	tY = JY
hw:
	tZ = 0
	if tZ <= tY {
		goto hx
	}
	dU = 0
	gJ = am
	gK = b1
	gL = dU
	gM = dU
	gN = dU
	gO = dU
	gP = dU
	gQ = tZ
	gR = S
	goto u
di:
	m.Env.X_Py_Dealloc(m, tV)
	a = m.M
	am = tT
	S = tU
	goto x
hs:
	A = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if A == 0 {
		gF = ga
		goto w
	}
	tN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < tN {
		goto dj
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = tO
	if tO != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dj:
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(JR)+112))
	cH = m.T0[gd].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cH != 0 {
		goto hy
	}
	kI = JQ + 18628
	kJ = 0
	goto aG
dg:
	*(*int32)(unsafe.Add(a, uint32(jX))) = tK + 1
	dR = tJ
	dS = jX
	goto dh
hz:
	gc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	tG = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tG {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = tG + 1
hA:
	jV = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jV
	tH = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < tH {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = tH + 1
hB:
	jW = *(*int32)(unsafe.Add(a, uint32(r)+24))
	tI = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741824 <= tI {
		dR = gc
		dS = jW
		goto dh
	}
	tJ = gc
	tK = tI
	jX = jW
	goto dg
df:
	if dQ < 4 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	JJ = m.G1
	JK = m.G38
	JL = *(*int32)(unsafe.Add(a, uint32(JK)))
	JM = m.Env.PyErr_Format(m, JL, JJ+88972, b+32)
	a = m.M
	gF = ga
	goto w
hr:
	tD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if tD == 3 {
		goto hz
	}
	dQ = tD
	goto df
hC:
	jU = 0
	if dQ < jU {
		gF = jU
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dQ
	tE = m.G1
	if dQ == 1 {
		goto hD
	}
	tF = 18628
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tE + tF
	JN = m.G38
	JO = *(*int32)(unsafe.Add(a, uint32(JN)))
	JP = m.Env.PyErr_Format(m, JO, tE+37992, b+48)
	a = m.M
	gF = jU
	goto w
hD:
	tF = 89434
	goto hE
hy:
	tP = m.T0[gd].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = tP
	JS = m.G1
	if tP == 0 {
		kI = JS + 89434
		kJ = 1
		goto aG
	}
	JT = m.G1
	dT = m.T0[gd].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if dT == 0 {
		kI = JT + 18628
		kJ = 2
		goto aG
	}
	tQ = 0
	JU = m.T0[gd].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	JV = Fn9627(m, JU, 3)
	a = m.M
	if !(tQ <= JV) {
		ge = 0
		gJ = cH
		gK = b1
		gL = ge
		gM = ge
		gN = ge
		gO = ge
		gP = tQ
		gQ = A
		gR = dT
		goto u
	}
	tR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < tR {
		am = cH
		S = dT
		goto x
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = tS
	if tS != 0 {
		am = cH
		S = dT
		goto x
	}
	tT = cH
	tU = dT
	tV = A
	goto di
hv:
	JZ = m.Env.PyObject_SetAttr(m, c, tW, am)
	a = m.M
	tY = JZ
	goto hw
hx:
	t0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < t0 {
		goto dk
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = t1
	if t1 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dk:
	J0 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[252])))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	J1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t4 = *(*int32)(unsafe.Add(a, uint32(J1)+76))
	if t4 == 0 {
		goto hF
	}
	J2 = m.T0[t4].(func(*base.Module, int32, int32, int32) int32)(m, c, t2, t3)
	a = m.M
	t5 = J2
hG:
	t6 = 0
	if t5 < t6 {
		gk = b1
		gl = t6
		gm = S
		goto y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	t7 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < t7 {
		goto dl
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = t8
	if t8 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
dl:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t9
	J4 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[253])))
	J5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(J5)+76))
	if ub == t9 {
		goto hH
	}
	J6 = m.T0[ub].(func(*base.Module, int32, int32, int32) int32)(m, c, ua, S)
	a = m.M
	uc = J6
hI:
	ud = 0
	if uc < ud {
		gk = b1
		gl = ud
		gm = S
		goto y
	}
	ue = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ue {
		goto dm
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = uf
	if uf != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
dm:
	J8 = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[254])))
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uh = *(*int32)(unsafe.Add(a, uint32(J9)+76))
	if uh == 0 {
		goto hJ
	}
	Ka = m.T0[uh].(func(*base.Module, int32, int32, int32) int32)(m, c, ug, R)
	a = m.M
	ui = Ka
hK:
	uj = 0
	if uj <= ui {
		goto hL
	}
	ca = 1620
	cb = uj
	goto g
hF:
	J3 = m.Env.PyObject_SetAttr(m, c, t2, t3)
	a = m.M
	t5 = J3
	goto hG
hM:
	cV = Fn9649(m, d, cU)
	a = m.M
	if cV != 0 {
		goto hN
	}
	ki = 0
	ed = ke
	ee = ki
	ef = ki
	eg = ki
	eh = cU
	ei = bb
	ej = vq
	goto m
aO:
	gq = 0
	ed = kf
	ee = gq
	ef = gq
	eg = gq
	eh = gq
	ei = kg
	ej = kh
	goto m
hO:
	cT = Fn9649(m, d, cS)
	a = m.M
	if cT != 0 {
		goto hP
	}
	gn = 0
	bf = kd
	bg = gn
	bh = gn
	bi = gn
	bj = gn
	bk = cS
	bl = ba
	bm = vi
	goto d
y:
	d2 = 0
	bf = gk
	bg = d2
	bh = d2
	bi = d2
	bj = d2
	bk = d2
	bl = gl
	bm = gm
	goto d
hH:
	J7 = m.Env.PyObject_SetAttr(m, c, ua, S)
	a = m.M
	uc = J7
	goto hI
hJ:
	Kb = m.Env.PyObject_SetAttr(m, c, ug, R)
	a = m.M
	ui = Kb
	goto hK
hL:
	b2 = 1621
	jZ = 0
	Kc = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[255])))
	cI = Fn9704(m, al, Kd, 9, jZ)
	a = m.M
	if cI == jZ {
		xG = b2
		xH = jZ
		goto ce
	}
	j0 = 0
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[256])))
	an = Fn9679(m, cI, Kf, 1980, j0)
	a = m.M
	if an == j0 {
		xQ = b2
		xR = j0
		xS = cI
		goto cc
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < uk {
		goto dn
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ul
	if ul != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dn:
	dV = 0
	Kg = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[257])))
	cJ = Fn9704(m, al, Kh, 5, dV)
	a = m.M
	if cJ == dV {
		kF = b2
		kG = dV
		kH = an
		goto aH
	}
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[258])))
	um = Fn9705(m, cJ, Kj, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = um
	if um == 0 {
		cK = 0
		cY = cK
		cZ = b2
		c0 = cK
		c1 = cK
		c2 = cK
		c3 = cK
		c4 = dV
		c5 = cK
		c6 = an
		c7 = cJ
		goto h
	}
	un = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < un {
		goto do
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = uo
	if uo != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
do:
	Kk = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[259])))
	b3 = Fn9705(m, al, Kl, 31)
	a = m.M
	if b3 == 0 {
		kF = b2
		kG = dV
		kH = an
		goto aH
	}
	up = 0
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[260])))
	cL = Fn9704(m, R, Kn, 11, up)
	a = m.M
	if cL == 0 {
		cM = 0
		cY = cM
		cZ = 1622
		c0 = cM
		c1 = cM
		c2 = cM
		c3 = cM
		c4 = cM
		c5 = up
		c6 = an
		c7 = b3
		goto h
	}
	dW = 0
	Ko = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[257])))
	cN = Fn9704(m, R, Kp, 5, dW)
	a = m.M
	if cN != 0 {
		goto hQ
	}
	dX = 0
	us = dX
	ut = dX
	uu = dX
	uv = dX
	uw = dX
hR:
	ek = cL
	el = 1622
	em = us
	en = ut
	eo = uu
	ep = uv
	eq = uw
	er = 0
	es = an
	et = b3
	eu = dW
	goto l
hS:
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[221])))
	j1 = Fn9733(m, cO, Kv, 2)
	a = m.M
	if j1 != 0 {
		goto hT
	}
	gg = 0
	ek = cL
	el = 1622
	em = gg
	en = gg
	eo = gg
	ep = gg
	eq = dY
	er = cO
	es = an
	et = b3
	eu = dW
	goto l
hQ:
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[261])))
	dY = Fn9705(m, cN, Kr, 63)
	a = m.M
	if dY == 0 {
		dZ = 0
		ek = cL
		el = 1622
		em = dZ
		en = dZ
		eo = dZ
		ep = dZ
		eq = dZ
		er = cN
		es = an
		et = b3
		eu = dW
		goto l
	}
	uq = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < uq {
		goto dp
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ur
	if ur != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dp:
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[259])))
	cO = Fn9705(m, R, Kt, 31)
	a = m.M
	if cO != 0 {
		goto hS
	}
	gf = 0
	us = gf
	ut = gf
	uu = gf
	uv = gf
	uw = dY
	goto hR
hT:
	ux = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ux {
		goto dq
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = uy
	if uy != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dq:
	B = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if B == 0 {
		gh = 0
		ek = cL
		el = b2
		em = gh
		en = gh
		eo = gh
		ep = j1
		eq = dY
		er = gh
		es = an
		et = b3
		eu = dW
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = j1
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = dY
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = cL
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = b3
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = Kw
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = an
	uz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uz
	Kx = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[262])))
	Ky = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(Ky)+76))
	if uB == uz {
		goto hU
	}
	Kz = m.T0[uB].(func(*base.Module, int32, int32, int32) int32)(m, c, uA, B)
	a = m.M
	uC = Kz
hV:
	uD = 0
	if uC < uD {
		kf = b2
		kg = uD
		kh = B
		goto aO
	}
	uE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < uE {
		goto dr
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = uF
	if uF != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
dr:
	uG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < uG {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = uG + 1
hW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	j2 = 0
	KB = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[263])))
	gi = m.Env.PyObject_VectorcallMethod(m, KC, b+168, int32(-2147483646), j2)
	a = m.M
	Fn9445(m, c)
	a = m.M
	if gi != 0 {
		goto hX
	}
	ca = 1623
	cb = j2
	goto g
hU:
	KA = m.Env.PyObject_SetAttr(m, c, uA, B)
	a = m.M
	uC = KA
	goto hV
hX:
	uH = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < uH {
		goto ds
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = uI
	if uI != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
ds:
	KD = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[236])))
	KE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(KE)+72))
	if uK == 0 {
		goto hY
	}
	KF = m.T0[uK].(func(*base.Module, int32, int32) int32)(m, c, uJ)
	a = m.M
	b4 = KF
hZ:
	j3 = 1624
	if b4 != 0 {
		goto h0
	}
	uL = 0
	kK = j3
	kL = uL
	kM = uL
	kN = j2
	goto aF
hY:
	KG = m.Env.PyObject_GetAttr(m, c, uJ)
	a = m.M
	b4 = KG
	goto hZ
h0:
	j4 = 0
	b5 = Fn9667(m, b4, u, j4)
	a = m.M
	if b5 == j4 {
		kf = j3
		kg = j4
		kh = b4
		goto aO
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < uM {
		goto dt
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = uN
	if uN != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dt:
	KH = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[236])))
	KI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(KI)+76))
	if uP == 0 {
		goto h1
	}
	KJ = m.T0[uP].(func(*base.Module, int32, int32, int32) int32)(m, c, uO, b5)
	a = m.M
	uQ = KJ
h2:
	uR = 0
	if uR <= uQ {
		goto h3
	}
	j5 = 0
	cc = j3
	cd = j5
	ce = j5
	cf = j5
	cg = b5
	ch = uR
	goto f
h1:
	KK = m.Env.PyObject_SetAttr(m, c, uO, b5)
	a = m.M
	uQ = KK
	goto h2
h3:
	uS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < uS {
		goto du
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = uT
	if uT != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
du:
	KL = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[264])))
	KM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(KM)+72))
	if uV == 0 {
		goto h4
	}
	KN = m.T0[uV].(func(*base.Module, int32, int32) int32)(m, l0, uU)
	a = m.M
	b6 = KN
h5:
	uW = 1625
	d0 = 0
	if b6 == d0 {
		gG = uW
		gH = d0
		goto v
	}
	KP = Fn9692(m, b6, c)
	a = m.M
	if KP != -1 {
		goto h6
	}
	j6 = 0
	cc = uW
	cd = j6
	ce = j6
	cf = j6
	cg = b6
	ch = d0
	goto f
h4:
	KO = m.Env.PyObject_GetAttr(m, l0, uU)
	a = m.M
	b6 = KO
	goto h5
h6:
	uX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < uX {
		goto dv
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = uY
	if uY != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dv:
	KQ = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[265])))
	KR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(KR)+72))
	if u0 == 0 {
		goto h7
	}
	KS = m.T0[u0].(func(*base.Module, int32, int32) int32)(m, l0, uZ)
	a = m.M
	a8 = KS
h8:
	j7 = 1626
	if a8 == 0 {
		gG = j7
		gH = d0
		goto v
	}
	KU = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[266])))
	KV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(KV)+72))
	if u2 == 0 {
		goto h9
	}
	KW = m.T0[u2].(func(*base.Module, int32, int32) int32)(m, c, u1)
	a = m.M
	b7 = KW
ia:
	if b7 != 0 {
		goto ib
	}
	j8 = 0
	cc = j7
	cd = j8
	ce = j8
	cf = j8
	cg = a8
	ch = d0
	goto f
h7:
	KT = m.Env.PyObject_GetAttr(m, l0, uZ)
	a = m.M
	a8 = KT
	goto h8
h9:
	KX = m.Env.PyObject_GetAttr(m, c, u1)
	a = m.M
	b7 = KX
	goto ia
ib:
	u3 = 0
	KY = m.Env.PyObject_SetItem(m, a8, b7, c)
	a = m.M
	if !(u3 <= KY) {
		j9 = 0
		ed = j7
		ee = j9
		ef = j9
		eg = j9
		eh = a8
		ei = u3
		ej = b7
		goto m
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < u4 {
		goto dw
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = u5
	if u5 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dw:
	u6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < u6 {
		goto dx
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = u7
	if u7 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dx:
	d1 = 1629
	KZ = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[213])))
	cP = Fn9465(m, K0)
	a = m.M
	if cP == 0 {
		ca = d1
		cb = 0
		goto g
	}
	ka = 0
	a9 = Fn9667(m, aX, cP, ka)
	a = m.M
	if a9 == ka {
		gk = d1
		gl = cP
		gm = ka
		goto y
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < u8 {
		goto dy
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = u9
	if u9 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dy:
	va = 0
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[222])))
	cQ = Fn9465(m, K2)
	a = m.M
	if cQ == 0 {
		kb = 0
		cc = d1
		cd = kb
		ce = kb
		cf = kb
		cg = a9
		ch = va
		goto f
	}
	cR = Fn9649(m, d, cQ)
	a = m.M
	if cR == 0 {
		kc = 0
		ed = d1
		ee = kc
		ef = kc
		eg = kc
		eh = a9
		ei = va
		ej = cQ
		goto m
	}
	vb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < vb {
		goto dz
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = vc
	if vc != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dz:
	vd = 0
	ba = Fn9667(m, a9, cR, vd)
	a = m.M
	if ba == 0 {
		gj = 0
		bf = d1
		bg = gj
		bh = gj
		bi = gj
		bj = a9
		bk = cR
		bl = gj
		bm = vd
		goto d
	}
	ve = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ve {
		goto dA
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = vf
	if vf != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
dA:
	vg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < vg {
		goto dB
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = vh
	if vh != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dB:
	kd = 1630
	vi = 0
	K3 = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[229])))
	cS = Fn9465(m, K4)
	a = m.M
	if cS != 0 {
		goto hO
	}
	gk = kd
	gl = ba
	gm = vi
	goto y
hP:
	vj = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vj {
		goto dC
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = vk
	if vk != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dC:
	vl = 0
	bb = Fn9667(m, ba, cT, vl)
	a = m.M
	if bb == 0 {
		gp = 0
		bf = kd
		bg = gp
		bh = gp
		bi = gp
		bj = cT
		bk = gp
		bl = ba
		bm = vl
		goto d
	}
	vm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < vm {
		goto dD
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = vn
	if vn != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
dD:
	vo = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < vo {
		goto dE
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = vp
	if vp != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dE:
	ke = 1631
	vq = 0
	K5 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[231])))
	cU = Fn9465(m, K6)
	a = m.M
	if cU != 0 {
		goto hM
	}
	kf = ke
	kg = bb
	kh = vq
	goto aO
hN:
	vr = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < vr {
		goto dF
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = vs
	if vs != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dF:
	vt = 0
	d3 = Fn9667(m, bb, cV, vt)
	a = m.M
	if d3 == 0 {
		gr = 0
		bf = ke
		bg = gr
		bh = gr
		bi = gr
		bj = gr
		bk = bb
		bl = cV
		bm = vt
		goto d
	}
	vu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < vu {
		goto dG
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = vv
	if vv != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
dG:
	vw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < vw {
		goto dH
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = vx
	if vx != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dH:
	vy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vy {
		goto dI
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vz
	if vz != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dI:
	K7 = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[199])))
	K8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(K8)+72))
	if vB == 0 {
		goto ic
	}
	K9 = m.T0[vB].(func(*base.Module, int32, int32) int32)(m, l0, vA)
	a = m.M
	b8 = K9
id:
	vC = 1633
	if b8 != 0 {
		goto ie
	}
	wZ = vC
	w0 = 0
	goto ci
ic:
	La = m.Env.PyObject_GetAttr(m, l0, vA)
	a = m.M
	b8 = La
	goto id
ie:
	vD = 0
	Lb = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[221])))
	vE = Fn9666(m, b8, Lc)
	a = m.M
	if !(vD <= vE) {
		kj = 0
		w1 = vC
		w2 = kj
		w3 = kj
		w4 = kj
		w5 = b8
		w6 = vD
		goto ch
	}
	vF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < vF {
		goto dJ
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = vG
	if vG != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dJ:
	if vE == 0 {
		goto z
	}
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d3
	vH = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ld
	Le = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[201])))
	gs = Fn9476(m, Le, oK, -2147483646)
	a = m.M
	Fn9445(m, kk)
	a = m.M
	if gs != 0 {
		goto ig
	}
	wZ = 1634
	w0 = kk
	goto ci
z:
	vK = 0
	vL = Fn9771(m, d3, V)
	a = m.M
	if vK <= vL {
		oL = vL
		O = c
		x = al
		bO = a2
		y = R
		aX = d3
		aY = d
		aL = bU
		W = bV
		goto fo
	}
	goto fv
ig:
	vI = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < vI {
		goto z
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = vJ
	if vJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	goto z
fs:
	Li = m.Env.PyObject_GetAttr(m, l0, vM)
	a = m.M
	gt = Li
	goto ft
fu:
	Lj = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[264])))
	Lk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vQ = *(*int32)(unsafe.Add(a, uint32(Lk)+72))
	if vQ == 0 {
		goto ih
	}
	Ll = m.T0[vQ].(func(*base.Module, int32, int32) int32)(m, l0, vP)
	a = m.M
	bd = Ll
ii:
	kl = 1637
	if bd != 0 {
		goto ij
	}
	d4 = 0
	kx = d4
	ky = d4
	kz = vO
	kA = d4
	kB = d4
	kC = d4
dK:
	kD = 0
	wO = kD
	wP = kl
	wQ = kx
	wR = ky
	wS = kz
	wT = kA
	wU = kB
	wV = kC
	wW = kD
	wX = kD
ik:
	wY = 0
	bo = wO
	bp = wP
	bq = wQ
	br = wR
	bs = wS
	bt = wT
	bu = wU
	bv = wV
	bw = wW
	bx = wX
	by = wY
	bz = wY
	bA = gt
	bB = x
	bC = y
	bD = O
	bE = W
	bF = aL
	bG = bO
	bH = aY
	goto c
ih:
	Lm = m.Env.PyObject_GetAttr(m, l0, vP)
	a = m.M
	bd = Lm
	goto ii
ij:
	km = 0
	d5 = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[268])))
	Lo = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[269])))
	Lp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[195])))
	Lq = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[270])))
	kn = Fn9477(m, d5+742276, km, Ln, km, Lo, Lp, Lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kn
	if kn != 0 {
		goto il
	}
	vR = 0
	v2 = 1638
	v3 = vR
	v4 = vR
	v5 = km
	v6 = bd
im:
	d7 = 0
	wO = d7
	wP = v2
	wQ = v3
	wR = v4
	wS = v5
	wT = d7
	wU = d7
	wV = d7
	wW = d7
	wX = v6
	goto ik
in:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gu
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	T = Fn9476(m, Lv, b+172, -2147483647)
	a = m.M
	Fn9445(m, gu)
	a = m.M
	v7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < v7 {
		goto dL
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = v8
	if v8 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
dL:
	if T != 0 {
		goto io
	}
	gv = 0
	wK = gv
	wL = gv
	wM = gv
	wN = gv
ip:
	kx = wK
	ky = wL
	kz = wM
	kA = wN
	kB = 0
	kC = gu
	goto dK
il:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bd
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	Lr = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[272])))
	if b9 == ko {
		v0 = bd
		goto iq
	}
	vS = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vS {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = vS + 1
ir:
	Ls = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[273])))
	d6 = m.Env.PyObject_Vectorcall(m, Lt, b+172, int32(-2147483647), b9)
	a = m.M
	Fn9445(m, 0)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < vT {
		goto dM
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = vU
	if vU != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dM:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	vV = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < vV {
		goto dN
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = vW
	if vW != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
dN:
	vX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = vX
	vY = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vY {
		goto dO
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vZ
	if vZ != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dO:
	if d6 != 0 {
		goto in
	}
	v0 = vX
iq:
	v1 = 0
	v2 = kl
	v3 = ko
	v4 = v1
	v5 = v1
	v6 = v0
	goto im
io:
	v9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Lw = m.G20
	if v9 == Lw {
		goto is
	}
	Lx = m.G21
	if v9 != Lx {
		goto it
	}
is:
	wa = *(*int32)(unsafe.Add(a, uint32(T)))
	if wa <= 1073741823 {
		goto iu
	}
	gA = 0
	C = T
	d8 = 0
aP:
	aQ = gA
	cW = 0
	ao = gt
aQ:
	if d8 != 0 {
		goto iv
	}
	LA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	LB = m.G20
	if LA != LB {
		goto iw
	}
	LC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if LC <= aQ {
		goto A
	}
	LD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(LD+aQ<<2)))
	wf = *(*int32)(unsafe.Add(a, uint32(kt)))
	if wf < 1073741824 {
		kv = kt
		wh = wf
		goto dP
	}
	kw = kt
dQ:
	gB = aQ + 1
	ad = kw
ix:
	Fn9445(m, cW)
	a = m.M
	LI = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[274])))
	LJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wr = *(*int32)(unsafe.Add(a, uint32(LJ)+76))
	if wr == 0 {
		goto iy
	}
	LK = m.T0[wr].(func(*base.Module, int32, int32, int32) int32)(m, ad, wq, ao)
	a = m.M
	ws = LK
iz:
	wt = 0
	if wt <= ws {
		goto iA
	}
	wy = 1639
iB:
	be = 0
	wz = be
	wA = wy
	wB = be
	wC = be
	wD = wt
	wE = be
	wF = be
	wG = be
	wH = be
	wI = be
	wJ = ad
iC:
	bo = wz
	bp = wA
	bq = wB
	br = wC
	bs = wD
	bt = wE
	bu = C
	bv = wF
	bw = wG
	bx = wH
	by = wI
	bz = wJ
	bA = ao
	bB = x
	bC = y
	bD = O
	bE = W
	bF = aL
	bG = bO
	bH = aY
	goto c
dR:
	if 1073741823 < ks {
		gA = gx
		C = gy
		d8 = gz
		goto aP
	}
	we = ks + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = we
	if we != 0 {
		gA = gx
		C = gy
		d8 = gz
		goto aP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	gA = gx
	C = gy
	d8 = gz
	goto aP
it:
	gw = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if gw != 0 {
		goto iD
	}
	kq = 0
	wK = kq
	wL = kq
	wM = kq
	wN = T
	goto ip
iu:
	wb = wa + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = wb
	wc = 0
	gx = wc
	ks = wb
	gy = T
	gz = wc
	goto dR
iD:
	Ly = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(Ly)+112))
	if wd == 0 {
		kr = 0
		kx = kr
		ky = kr
		kz = kr
		kA = T
		kB = gw
		kC = gu
		goto dK
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(T)))
	gx = -1
	ks = Lz
	gy = gw
	gz = wd
	goto dR
A:
	wk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < wk {
		goto dS
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = wl
	if wl != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dS:
	wm = m.G5
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	if 1073741823 < wn {
		wp = wm
		goto iE
	}
	wo = m.G5
	*(*int32)(unsafe.Add(a, uint32(wo))) = wn + 1
	wp = wo
iE:
	eJ = j
	Dn = wp
	eK = i
	eL = cW
	eM = ao
	eN = x
	eO = y
	eP = O
	eQ = W
	eR = aL
	eS = bO
	eT = aY
	eU = aX
	eV = aV
	eW = V
	eX = u
	eY = w
	goto dY
iv:
	wi = m.T0[d8].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if wi != 0 {
		gB = aQ
		ad = wi
		goto ix
	}
	wj = m.Env.PyErr_Occurred(m)
	a = m.M
	if wj == 0 {
		goto A
	}
	LF = m.G37
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	LH = Fn9507(m, wj, LG)
	a = m.M
	if LH != 0 {
		goto iF
	}
	aR = 0
	wz = aR
	wA = kl
	wB = aR
	wC = aR
	wD = aR
	wE = aR
	wF = aR
	wG = aR
	wH = aR
	wI = aR
	wJ = cW
	goto iC
dP:
	*(*int32)(unsafe.Add(a, uint32(kv))) = wh + 1
	kw = kv
	goto dQ
iw:
	LE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if LE <= aQ {
		goto A
	}
	ku = *(*int32)(unsafe.Add(a, uint32(C+16+aQ<<2)))
	wg = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < wg {
		kw = ku
		goto dQ
	}
	kv = ku
	wh = wg
	goto dP
iF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
iy:
	LL = m.Env.PyObject_SetAttr(m, ad, wq, ao)
	a = m.M
	ws = LL
	goto iz
iA:
	LM = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[236])))
	LN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wv = *(*int32)(unsafe.Add(a, uint32(LN)+72))
	if wv == 0 {
		goto iG
	}
	LO = m.T0[wv].(func(*base.Module, int32, int32) int32)(m, ad, wu)
	a = m.M
	d9 = LO
iH:
	if d9 != 0 {
		goto iI
	}
	wy = 1640
	goto iB
iG:
	LP = m.Env.PyObject_GetAttr(m, ad, wu)
	a = m.M
	d9 = LP
	goto iH
iI:
	ww = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ww {
		aQ = gB
		cW = ad
		ao = d9
		goto aQ
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = wx
	if wx != 0 {
		aQ = gB
		cW = ad
		ao = d9
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aQ = gB
	cW = ad
	ao = d9
	goto aQ
eh:
	Ma = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+84))
	if -1 < Mb {
		goto B
	}
	if -1 < Cu {
		goto B
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	if Mc&1073741824 == 0 {
		goto B
	}
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+87)))
	if Md&64 == 0 {
		goto B
	}
	lF = *(*int32)(unsafe.Add(a, uint32(ck)+172))
	if lF == 0 {
		goto iJ
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(lF)+8))
	if Cv < 1 {
		ap = g8
		goto b
	}
	Cw = Cv
	lG = lF + 16
iK:
	Me = *(*int32)(unsafe.Add(a, uint32(lG)))
	if Me == bL {
		goto am
	}
	Cx = Cw + -1
	if Cx == 0 {
		ap = g8
		goto b
	}
	Cw = Cx
	lG = lG + 4
	goto iK
B:
	Mg = m.Env.PyErr_GivenExceptionMatches(m, ck, bL)
	a = m.M
	lI = Mg
	goto aW
iJ:
	lH = ck
iL:
	if lH == 0 {
		goto iM
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(lH)+128))
	if Cy != bL {
		lH = Cy
		goto iL
	}
	goto am
iM:
	Mf = m.G18
	lI = base.B2i32(bL == Mf)
	goto aW
ei:
	CA = m.Env.PyErr_Occurred(m)
	a = m.M
	if CA == 0 {
		goto dT
	}
	Mj = m.G15
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)))
	Ml = m.Env.PyErr_GivenExceptionMatches(m, CA, Mk)
	a = m.M
	if Ml != 0 {
		goto iN
	}
	ap = 1570
	goto b
dT:
	CB = Fn9486(m, lJ)
	a = m.M
	if CB != 0 {
		aS = CB
		goto aX
	}
	ap = 1570
	goto b
iN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dT
ej:
	lK = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	CC = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < CC {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = CC + 1
iO:
	CD = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < CD {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = CD + 1
iP:
	CE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < CE {
		goto dU
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = CF
	if CF != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dU:
	dd = lL
	eH = lK
	CG = 2
	CH = b + 168
	goto ek
}
