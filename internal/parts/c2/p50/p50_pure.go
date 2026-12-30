//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p49"
	"unsafe"
)

func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, h1, b, b9, aO, ca, bt, cb, bu, cc, bv, cd, h2, h3, bw, ce int32
	var bx, cf, by, cg, aP, h4, h5, h6, h7, h8, ch, ci, bz, bA, h9, bB int32
	var bC, ad, ae, ia, ib, ic, id, cj, ie, A, c, ck, cl, cm, ig, ih int32
	var aw, cn, co, cp, cq, cr, ii, cs, ij, ct, ik, il, F, cu, cv, cw int32
	var im, in, cx, io, cy, ip, iq, p, ir, cz, cA, is, it, iu, cB, iv int32
	var cC, aQ, cD, cE, cF, iw, cG, ix, cH, iy, iz, t, iA, cI, cJ, G int32
	var iB, cK, cL, iC, iD, cM, f, cN, iE, cO, cP, H, cQ, cR, cS, aR int32
	var iF, I, cT, iG, aS, aT, cU, cV, cW, cX, ax, af, cY, cZ, c0, ay int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, az, iH, bD, J, iI, da, bE int32
	var db, bF, dc, iJ, aU, j, k, iK, dd, iL, de, iM, iN, h, df, iO int32
	var iP, ag, bG, dg, dh, di, iQ, iR, iS, iT, iU, iV, iW, iX, dj, dk int32
	var iY, K, ah, dl, dm, dn, iZ, do, i0, dp, i1, i2, dq, dr, ds, i3 int32
	var dt, i4, du, aV, dv, dw, dx, dy, dz, dA, i5, dB, i6, dC, i7, dD int32
	var aW, dE, dF, aX, dG, dH, dI, ai, aj, ak, L, i8, dJ, i9, ja, jb int32
	var dK, jc, jd, je, jf, q, dL, dM, dN, dO, dP, jg, jh, ji, jj, jk int32
	var bH, dQ, dR, jl, bI, dS, aY, dT, dU, dV, dW, aA, aZ, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, a0, d8, d9, ea, eb, ec, ed, ee int32
	var jm, jn, ef, jo, jp, jq, jr, al, eg, eh, ei, js, ej, jt, ju, jv int32
	var jw, bJ, bK, ek, el, jx, jy, jz, jA, em, en, eo, jB, jC, ep, eq int32
	var jD, bL, jE, aB, er, es, jF, jG, jH, et, bM, eu, ev, jI, bN, jJ int32
	var aC, ew, ex, jK, jL, jM, ey, bO, B, jN, ez, jO, eA, jP, jQ, N int32
	var jR, jS, a1, a2, eB, eC, eD, eE, aD, eF, am, eG, l, eH, eI, eJ int32
	var eK, eL, eM, jT, eN, jU, eO, jV, jW, u, C, jX, eP, eQ, O, jY int32
	var eR, eS, jZ, j0, eT, n, eU, j1, eV, eW, P, eX, eY, eZ, a3, j2 int32
	var Q, e0, j3, a4, a5, e1, e2, e3, e4, aE, an, e5, e6, e7, aF, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, a6, j4, bP, R, j5, fh, bQ, fi int32
	var bR, fj, j6, S, T, U, fk, j7, j8, a7, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, j9, ka, a8, fx, fy, fz, fA, fB, bS, bT int32
	var bU, ao, z, fC, fD, fE, fF, fG, kb, kc, kd, ke, kf, bV, fH, fI int32
	var kg, bW, kh, ki, fJ, fK, bX, fL, fM, fN, V, kj, fO, kk, fP, kl int32
	var km, v, fQ, fR, fS, fT, kn, ko, a9, ba, fU, fV, fW, fX, aG, ap int32
	var fY, fZ, kp, kq, aH, f0, f1, aI, f2, f3, f4, f5, f6, kr, f7, ks int32
	var f8, kt, ku, w, r, kv, f9, ga, W, kw, gb, gc, gd, g, ge, kx int32
	var gf, gg, X, gh, gi, gj, bb, ky, Y, gk, kz, bc, bd, gl, gm, gn int32
	var gp, aJ, aq, gq, gr, gs, aK, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var be, kA, bY, Z, kB, gC, bZ, gD, b0, gE, kC, aa, x, y, kD, gF int32
	var kE, gG, kF, kG, i, gH, kH, kI, ar, b1, gI, gJ, gK, kJ, kK, kL int32
	var kM, kN, kO, kP, kQ, gL, gM, kR, ab, as, gN, gO, gP, kS, gQ, kT int32
	var gR, kU, kV, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, kW, g2, kX int32
	var g3, kY, bf, g4, g5, bg, g6, g7, g8, b2, b3, b4, ac, kZ, g9, k0 int32
	var k1, k2, ha, k3, k4, k5, k6, s, hb, hc, hd, he, hf, k7, k8, k9 int32
	var la, lb, b5, hg, hh, lc, b6, hi, bh, hj, hk, hl, hm, aL, hn, ho int32
	var ld, le, hp, lf, lg, lh, li, at, hq, hr, hs, ht, lj, lk, b7, hu int32
	var hv, hw, hx, hy, ll, lm, d, e, bi, hz, hA, D, E, bj, hB, hC int32
	var bk, hD, hE, bl, hF, hG, hH, au, av, hI, hJ, o, bm, hK, hL, bn int32
	var hM, hN, bo, hO, hP, aM, bp, ln, lo, lp, bq, hQ, hR, br, hS, hT int32
	var bs, hU, hV, hW, aN int32
	var lq, lr, ls, lt, hX, hY, lu, lv, hZ, h0 int64
	var lw, lx, ly float64
	_, _ = h6, lp
	b8 = 0
	h1 = m.G0
	b = h1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b9 = m.G1
	lq = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lr
	if l3 == b8 {
		goto ad
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto k
	}
	if aO == 0 {
		goto ad
	}
	ca = l1 + l2<<2
	switch l2 {
	case 0:
		goto bf
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 101609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP + 27635
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, aP+124861, b)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if br == 0 {
		goto p
	}
	hS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hS {
		goto p
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hT
	if hT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bs == 0 {
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hU {
		goto q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hV
	if hV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
q:
	hW = m.G1
	Fn764(m, hW+101566, 176, hW+3943)
	a = m.M
	aN = 0
m:
	m.G0 = b + 112
	return aN
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bq == 0 {
		goto l
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hQ {
		goto l
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hR
	if hR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp + 101609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp + 27635
	ln = m.G15
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, bp+124861, b+32)
	a = m.M
	goto k
bi:
	aM = ae + 2
	goto e
bj:
	aM = ae + 3
	goto e
bk:
	aM = l2 + bA
	goto e
n:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
bl:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, ih, b+64, int32(-2147483647), cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ag
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if aw != 0 {
		goto bm
	}
	d = cp
	e = 177
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi == 0 {
		D = d
		E = e
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hz {
		D = d
		E = e
		goto c
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hA
	if hA != 0 {
		D = d
		E = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	D = d
	E = e
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj == 0 {
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hB {
		goto r
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hC
	if hC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bk == 0 {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hD {
		goto s
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hE
	if hE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bl == 0 {
		goto t
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hF {
		goto t
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hG
	if hG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	hH = m.G1
	Fn764(m, hH+101566, E, hH+3943)
	a = m.M
	au = 0
	av = D
ah:
	if av == 0 {
		o = au
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hI {
		o = au
		goto b
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hJ
	if hJ != 0 {
		o = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	o = au
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == 0 {
		goto u
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hK {
		goto u
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hL
	if hL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bn == 0 {
		goto v
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hM {
		goto v
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hN
	if hN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == 0 {
		aN = o
		goto m
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hO {
		aN = o
		goto m
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hP
	if hP != 0 {
		aN = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aN = o
	goto m
ai:
	ch = 3
	ci = l2 & ch
	if ci == ch {
		bC = l2
		goto bn
	}
	bz = b + 80 + l2<<2
	bA = 0
bo:
	h9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if h9 == 0 {
		goto bk
	}
	bB = bA + 1
	if ci^bB != 3 {
		bz = bz + 4
		bA = bB
		goto bo
	}
	bC = l2 + bB
bn:
	if uint32(l2) < 3 {
		goto n
	}
	ad = b + 80 + bC<<2
	ae = bC
bp:
	ia = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ia == 0 {
		aM = ae
		goto e
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if ib != 0 {
		goto bq
	}
	aM = ae + 1
	goto e
bf:
	h7 = m.G1
	h8 = Fn852(m, l3, ca, b+64, b+80, l2, aO, h7+101609)
	a = m.M
	if h8 < 0 {
		goto k
	}
	goto ai
ad:
	if l2 != 3 {
		goto bh
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cg {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cg + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	goto n
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cd {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cd + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	h2 = m.G1
	h3 = Fn852(m, l3, ca, b+64, b+80, l2, aO, h2+101609)
	a = m.M
	if h3 < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto ai
af:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cc {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cc + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	goto ae
bg:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cb {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cb + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	goto af
bq:
	ic = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if ic == 0 {
		goto bi
	}
	id = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	if id == 0 {
		goto bj
	}
	cj = ae + 4
	if cj != 3 {
		ad = ad + 16
		ae = cj
		goto bp
	}
	goto n
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cq {
		goto aj
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cr
	if cr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	ii = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[3])))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if ct == 0 {
		goto bx
	}
	ik = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	F = ik
by:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	cu = 178
	if F != 0 {
		goto bz
	}
	D = 0
	E = cu
	goto c
bx:
	il = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	F = il
	goto by
bz:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	im = m.G5
	if F == im {
		goto d
	}
	in = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[3])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if cy == 0 {
		goto bA
	}
	ip = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	p = ip
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto bC
	}
	D = 0
	E = cu
	goto c
d:
	jx = m.G18
	if A == jx {
		goto al
	}
	jy = m.G17
	if A == jy {
		goto al
	}
	jz = m.G5
	if A != jz {
		goto bD
	}
al:
	jA = m.G18
	eo = base.B2i32(A == jA)
bE:
	if eo == 0 {
		goto bF
	}
	jB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+87)))
	if jC&16 != 0 {
		goto bG
	}
bF:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ep
	eq = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[4])))
	bL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[5])))
	jE = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jD, bL, jE)
	a = m.M
	if aB == ep {
		goto bH
	}
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = er + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	V = aB
bJ:
	kj = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[6])))
	kk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fP == 0 {
		goto bK
	}
	kl = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, V, fO)
	a = m.M
	v = kl
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	fQ = 183
	if v != 0 {
		goto bM
	}
	d = 0
	e = fQ
	goto a
bA:
	iq = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	p = iq
	goto bB
bC:
	ir = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[7])))
	if p != cz {
		goto bN
	}
	aQ = 1
w:
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto am
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	if aQ == cF {
		goto d
	}
	iw = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[8])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if cH == 0 {
		goto bO
	}
	iy = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	t = iy
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	if t != 0 {
		goto bQ
	}
	D = 0
	E = 179
	goto c
bN:
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	is = m.G26
	if cA == is {
		it = *(*int32)(unsafe.Add(a, uint32(p)+8))
		aQ = it & 1
		goto w
	}
	iu = m.G10
	if cA == iu {
		lw = *(*float64)(unsafe.Add(a, uint32(p)+8))
		aQ = base.F64_eq(lw, float64(0))
		goto w
	}
	cB = 0
	iv = m.Env.PyObject_RichCompare(m, p, cz, int32(2))
	a = m.M
	cC = Fn866(m, iv)
	a = m.M
	if cB <= cC {
		aQ = cC
		goto w
	}
	d = cB
	e = 178
	goto a
bO:
	iz = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	t = iz
	goto bP
bQ:
	iA = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[9])))
	G = m.Env.X_PyType_Lookup(m, cI, cJ)
	a = m.M
	if G == 0 {
		goto bR
	}
	iB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(iB)+136))
	if cK != 0 {
		goto bS
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		f = G
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cL + 1
	f = G
an:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cN
	iE = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[10])))
	H = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if H == cN {
		goto bT
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bU
	}
	cS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cS + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = H
	cT = cQ
bW:
	iG = m.G12
	if cT == iG {
		goto bX
	}
	ax = I
	af = 0
	cY = b + 68
	cZ = -2147483648
bY:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ay = Fn757(m, ax, cY, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if af == c0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c5
	if ay == c5 {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto aq
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bD = iH
bZ:
	J = *(*int32)(unsafe.Add(a, uint32(bD)))
	if J == 0 {
		goto b0
	}
	iI = m.G5
	if J != iI {
		goto b1
	}
b0:
	da = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if da != 0 {
		bD = da
		goto bZ
	}
	bE = 0
	aU = bE
	j = bE
	k = bE
b2:
	iK = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[11])))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if de == 0 {
		goto b3
	}
	iM = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	h = iM
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if h == 0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iO = m.G26
	iP = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[12])))
	if df != iO {
		goto b5
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bG&1 == 0 {
		goto b6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = ag
b8:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dn
	iZ = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[11])))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(i0)+76))
	if dp == dn {
		goto b9
	}
	i1 = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, ah)
	a = m.M
	dq = i1
ca:
	if dq < 0 {
		goto cb
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	i3 = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < dt {
		goto cc
	}
	i4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i4))) = dt + 1
cc:
	du = *(*int32)(unsafe.Add(a, uint32(az)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aU
	if aV == 0 {
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dv {
		goto z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dw
	if dw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto A
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto B
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	i5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[13])))
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(i6)+64))
	if dC != 0 {
		goto cd
	}
	i7 = m.Env.PyObject_Call(m, f, dB, int32(0))
	a = m.M
	al = i7
at:
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	if al == 0 {
		goto C
	}
	ei = *(*int32)(unsafe.Add(a, uint32(al)))
	js = m.G5
	if 1073741823 < ei {
		o = js
		goto b
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ej
	jt = m.G5
	if ej != 0 {
		o = jt
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ju = m.G5
	o = ju
	goto b
C:
	d = 0
	e = 179
	goto a
bS:
	cM = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, G, t, cI)
	a = m.M
	if cM == 0 {
		goto C
	}
	f = cM
	goto an
bR:
	iC = m.G4
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	m.Env.PyErr_SetObject(m, iD, cJ)
	a = m.M
	goto C
y:
	bJ = 0
	bK = 179
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		d = bJ
		e = bK
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		d = bJ
		e = bK
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = bJ
	e = bK
	goto a
bT:
	jv = m.G4
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	m.Env.PyErr_SetObject(m, jw, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto y
bU:
	aR = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, H, t, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	if aR == 0 {
		goto y
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	I = aR
	cT = iF
	goto bW
bX:
	aS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cU {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cU + 1
ce:
	cV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cV {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cV + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto av
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	ax = aT
	af = aS
	cY = b + 64
	cZ = 1
	goto bY
b1:
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = db + 1
cg:
	bF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dc {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dc + 1
ch:
	iJ = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aU = J
	j = bF
	k = iJ
	goto b2
b3:
	iN = m.Env.PyObject_GetAttr(m, c, dd)
	a = m.M
	h = iN
	goto b4
cd:
	jm = m.G1
	jn = m.Env.Py_EnterRecursiveCall(m, jm+12782)
	a = m.M
	if jn != 0 {
		goto aw
	}
	ef = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, f, dB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ef != 0 {
		al = ef
		goto at
	}
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo != 0 {
		goto aw
	}
	jp = m.G1
	jq = m.G20
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, jp+51519)
	a = m.M
aw:
	al = 0
	goto at
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto D
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dG {
		goto D
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dH
	if dH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	dI = m.G1
	Fn764(m, dI+101566, 180, dI+3943)
	a = m.M
	Fn871(m, az, b+104, b+108, b+96)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	L = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	if L == 0 {
		goto E
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(i8)+64))
	if dJ != 0 {
		goto ci
	}
	i9 = m.Env.PyObject_Call(m, f, L, int32(0))
	a = m.M
	q = i9
ax:
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto ay
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dP
	if q == dP {
		goto E
	}
	jg = m.G18
	if q == jg {
		goto aA
	}
	jh = m.G17
	if q == jh {
		goto aA
	}
	ji = m.G5
	if q != ji {
		goto cj
	}
aA:
	jj = m.G18
	bH = base.B2i32(q == jj)
ck:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto aB
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if dR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	if bH < 0 {
		goto E
	}
	if bH != 0 {
		goto cl
	}
	jl = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn789(m, jl, ai, aj, ak)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
E:
	dS = *(*int32)(unsafe.Add(a, uint32(az)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aU
	if aY == 0 {
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		goto G
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	aA = 0
	aZ = 179
	if k == aA {
		d = aA
		e = aZ
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		d = aA
		e = aZ
		goto a
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		d = aA
		e = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = aA
	e = aZ
	goto a
aC:
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	if K == 0 {
		aW = h
		goto aC
	}
	ah = K
	goto b8
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dh != 0 {
		goto cn
	}
	dk = dj
co:
	iY = m.Env.PyLong_FromLong(m, dk+1)
	a = m.M
	K = iY
	goto g
b5:
	iV = m.G10
	if df != iV {
		goto cp
	}
	lx = *(*float64)(unsafe.Add(a, uint32(h)+8))
	iW = m.Env.PyFloat_FromDouble(m, base.F64_add(lx, float64(1)))
	a = m.M
	K = iW
	goto g
b6:
	dh = bG & 2
	di = int32(uint32(bG) >> 3)
	if di == 1 {
		goto cm
	}
	if di != 2 {
		goto cq
	}
	ls = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	lt = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	hX = ls<<30 | lt
	if dh != 0 {
		goto cr
	}
	hY = hX
cs:
	iQ = m.Env.PyLong_FromLongLong(m, hY+1)
	a = m.M
	K = iQ
	goto g
cq:
	iR = m.G26
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+48))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	K = iU
	goto g
cr:
	hY = 0 - hX
	goto cs
cp:
	iX = m.Env.PyNumber_InPlaceAdd(m, h, ag)
	a = m.M
	K = iX
	goto g
cn:
	dk = 0 - dj
	goto co
b9:
	i2 = m.Env.PyObject_SetAttr(m, c, do, ah)
	a = m.M
	dq = i2
	goto ca
cb:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dD == 0 {
		goto f
	}
	aW = dD
	goto aC
cl:
	if ai == 0 {
		goto H
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto H
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d0
	if d0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d1
	if aj == d1 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	if ak == d4 {
		goto J
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d6
	if d6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aU
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	if a0 == d8 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto L
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if k == 0 {
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
ci:
	ja = m.G1
	jb = m.Env.Py_EnterRecursiveCall(m, ja+12782)
	a = m.M
	if jb != 0 {
		goto aD
	}
	dK = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, f, L, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dK != 0 {
		q = dK
		goto ax
	}
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc != 0 {
		goto aD
	}
	jd = m.G1
	je = m.G20
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+51519)
	a = m.M
aD:
	q = 0
	goto ax
cj:
	jk = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bH = jk
	goto ck
bD:
	em = 0
	en = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if em <= en {
		eo = en
		goto bE
	}
	d = em
	e = 182
	goto a
bG:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eu
	ev = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[14])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jI, bN, jJ)
	a = m.M
	if aC == eu {
		goto ct
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ew {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ew + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	B = aC
cv:
	jN = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[15])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eA == 0 {
		goto cw
	}
	jP = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	N = jP
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	if N != 0 {
		goto cy
	}
	D = 0
	E = 190
	goto c
bH:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto aE
	}
	jF = m.G22
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, es, jG)
	a = m.M
	if jH != 0 {
		goto cz
	}
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	d = et
	e = 183
	goto a
aE:
	bM = Fn767(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	if bM != 0 {
		V = bM
		goto bJ
	}
	d = 0
	e = 183
	goto a
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
ct:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto aF
	}
	jK = m.G22
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, ex, jL)
	a = m.M
	if jM != 0 {
		goto cA
	}
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	d = ey
	e = 190
	goto a
aF:
	bO = Fn767(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	if bO != 0 {
		B = bO
		goto cv
	}
	d = 0
	e = 190
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cw:
	jQ = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	N = jQ
	goto cx
cy:
	jR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jS = m.G12
	if jR == jS {
		goto cB
	}
	aD = B
	eF = b + 68
	am = 0
	eG = -2147483646
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	l = Fn757(m, aD, eF, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if am == 0 {
		goto M
	}
	eH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eH {
		goto M
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eI
	if eI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if l != 0 {
		goto cD
	}
	d = 0
	e = 190
	goto a
cB:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eB {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eB + 1
cE:
	eC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eC + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	eD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eD {
		goto aI
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eE
	if eE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	aD = a2
	eF = b + 64
	am = a1
	eG = 3
	goto cC
cD:
	jT = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[8])))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jU)+72))
	if eO == 0 {
		goto cG
	}
	jV = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	u = jV
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	C = 191
	if u == 0 {
		d = l
		e = C
		goto a
	}
	jX = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[9])))
	O = m.Env.X_PyType_Lookup(m, eP, eQ)
	a = m.M
	if O == 0 {
		goto cI
	}
	jY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jY)+136))
	if eR != 0 {
		goto cJ
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		n = O
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eS + 1
	n = O
aJ:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eU
	j1 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[10])))
	P = m.Env.X_PyType_Lookup(m, eV, eW)
	a = m.M
	if P == eU {
		goto cK
	}
	eX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+136))
	if eY != 0 {
		goto cL
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eZ + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = P
	e0 = eX
cN:
	j3 = m.G12
	if e0 == j3 {
		goto cO
	}
	aE = Q
	an = 0
	e5 = b + 68
	e6 = -2147483648
cP:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aF = Fn757(m, aE, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	if an == e7 {
		goto N
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e8 {
		goto N
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e9
	if e9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fa {
		goto aK
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fb
	if fb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc
	if aF == fc {
		goto O
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fd {
		goto aL
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aL:
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ff {
		goto aM
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fg
	if fg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bP = j4
cQ:
	R = *(*int32)(unsafe.Add(a, uint32(bP)))
	if R == 0 {
		goto cR
	}
	j5 = m.G5
	if R != j5 {
		goto cS
	}
cR:
	fh = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if fh != 0 {
		bP = fh
		goto cQ
	}
	bQ = 0
	S = bQ
	T = bQ
	U = bQ
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fk + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a7 = m.Env.PyObject_VectorcallMethod(m, j8, b+64, int32(-2147483645), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aN
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn
	if a7 == fn {
		goto cV
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fo {
		goto aO
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fp
	if fp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aO:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fq
	if T == fq {
		goto P
	}
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto P
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if S == 0 {
		goto Q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ft {
		goto Q
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fu
	if fu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	if U == 0 {
		goto R
	}
	fv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fv {
		goto R
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fw
	if fw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[13])))
	a8 = Fn800(m, n, ka)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fx {
		goto aP
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fy
	if fy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	if a8 == 0 {
		d = l
		e = C
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
S:
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < fM {
		au = fL
		av = l
		goto ah
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	au = fN
	av = l
	goto ah
cG:
	jW = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	u = jW
	goto cH
cJ:
	eT = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, O, u, eP)
	a = m.M
	if eT == 0 {
		d = l
		e = C
		goto a
	}
	n = eT
	goto aJ
cI:
	jZ = m.G4
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetObject(m, j0, eQ)
	a = m.M
	d = l
	e = C
	goto a
cW:
	Fn745(m, bS)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	Fn745(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	Fn745(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	Fn883(m, a6, T, S, U)
	a = m.M
	goto S
O:
	fJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fJ {
		d = l
		e = C
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fK
	if fK != 0 {
		d = l
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = l
	e = C
	goto a
cK:
	kh = m.G4
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetObject(m, ki, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto O
cL:
	a3 = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, P, u, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	if a3 == 0 {
		goto O
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	Q = a3
	e0 = j2
	goto cN
cO:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e1 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1 + 1
cX:
	e2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e2 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = e2 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto aQ
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aQ:
	aE = a5
	an = a4
	e5 = b + 64
	e6 = 1
	goto cP
cS:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fi + 1
cZ:
	bR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fj {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fj + 1
c0:
	j6 = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	S = R
	T = bR
	U = j6
	goto cT
cV:
	fB = m.G1
	Fn764(m, fB+101566, 192, fB+3943)
	a = m.M
	Fn871(m, a6, b+104, b+100, b+96)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	ao = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if ao == 0 {
		goto T
	}
	z = Fn800(m, n, ao)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fC {
		goto aR
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fD
	if fD != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	fE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fE {
		goto aS
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fF
	if fF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fG
	if z == fG {
		goto T
	}
	kb = m.G18
	if z == kb {
		goto aT
	}
	kc = m.G17
	if z == kc {
		goto aT
	}
	kd = m.G5
	if z != kd {
		goto c1
	}
aT:
	ke = m.G18
	bV = base.B2i32(z == ke)
c2:
	fH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fH {
		goto aU
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fI
	if fI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	if bV < 0 {
		goto T
	}
	if bV != 0 {
		goto cW
	}
	kg = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn789(m, kg, bS, bT, bU)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
T:
	Fn883(m, a6, T, S, U)
	a = m.M
	d = l
	e = C
	goto a
c1:
	kf = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bV = kf
	goto c2
bK:
	km = m.Env.PyObject_GetAttr(m, V, fO)
	a = m.M
	v = km
	goto bL
bM:
	fR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fR {
		goto aV
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fS
	if fS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aV:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fT
	kn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ko = m.G12
	if kn == ko {
		goto c3
	}
	aG = v
	ap = fT
	fY = b + 68
	fZ = -2147483646
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kq
	aH = Fn757(m, aG, fY, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if ap == 0 {
		goto U
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f0 {
		goto U
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f1
	if f1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f2 {
		goto aW
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f3
	if f3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f4
	if aH == f4 {
		d = aI
		e = fQ
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f5 {
		goto aX
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6
	if f6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	kr = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[8])))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if f8 == 0 {
		goto c5
	}
	kt = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, c, f7)
	a = m.M
	w = kt
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	r = 187
	if w == 0 {
		d = aI
		e = r
		goto a
	}
	kv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[9])))
	W = m.Env.X_PyType_Lookup(m, f9, ga)
	a = m.M
	if W == 0 {
		goto c7
	}
	kw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kw)+136))
	if gb != 0 {
		goto c8
	}
	gc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gc {
		g = W
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gc + 1
	g = W
aY:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ge
	kx = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[10])))
	X = m.Env.X_PyType_Lookup(m, gf, gg)
	a = m.M
	if X == ge {
		goto c9
	}
	gh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+136))
	if gi != 0 {
		goto da
	}
	gj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gj {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gj + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	Y = X
	gk = gh
dc:
	kz = m.G12
	if gk == kz {
		goto dd
	}
	aJ = Y
	aq = 0
	gq = b + 68
	gr = -2147483648
de:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aK = Fn757(m, aJ, gq, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	if aq == gs {
		goto V
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gt {
		goto V
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gu
	if gu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gx
	if aK == gx {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(be)+92))
	bY = kA
df:
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	if Z == 0 {
		goto dg
	}
	kB = m.G5
	if Z != kB {
		goto dh
	}
dg:
	gC = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if gC != 0 {
		bY = gC
		goto df
	}
	bZ = 0
	aa = bZ
	x = bZ
	y = bZ
di:
	kD = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[11])))
	kE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if gG == 0 {
		goto dj
	}
	kF = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, c, gF)
	a = m.M
	i = kF
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	if i == 0 {
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kH = m.G26
	kI = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[12])))
	if gH != kH {
		goto dl
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b1&1 == 0 {
		goto dm
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gI {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gI + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = ar
do:
	gN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gN {
		goto a2
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gO
	if gO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gP
	kS = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[11])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kT)+76))
	if gR == gP {
		goto dp
	}
	kU = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, c, gQ, as)
	a = m.M
	gS = kU
dq:
	if gS < 0 {
		goto dr
	}
	gT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gT {
		goto a3
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gU
	if gU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a3:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gV
	if x == gV {
		goto X
	}
	gW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gW {
		goto X
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gX
	if gX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if aa == 0 {
		goto Y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gY {
		goto Y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gZ
	if gZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	if y == 0 {
		goto Z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g0 {
		goto Z
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g1
	if g1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	kW = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[13])))
	kX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(kX)+64))
	if g3 != 0 {
		goto ds
	}
	kY = m.Env.PyObject_Call(m, g, g2, int32(0))
	a = m.M
	at = kY
a4:
	hq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hq {
		goto a5
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hr
	if hr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	if at != 0 {
		goto dt
	}
	d = 0
	e = r
	goto a
c3:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fU + 1
du:
	fV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fV {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fV + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	fW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fW {
		goto a6
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fX
	if fX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a6:
	aG = ba
	ap = a9
	fY = b + 64
	fZ = 3
	goto c4
c5:
	ku = m.Env.PyObject_GetAttr(m, c, f7)
	a = m.M
	w = ku
	goto c6
c7:
	ll = m.G4
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	m.Env.PyErr_SetObject(m, lm, ga)
	a = m.M
	d = aI
	e = r
	goto a
c8:
	gd = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, W, w, f9)
	a = m.M
	if gd == 0 {
		d = aI
		e = r
		goto a
	}
	g = gd
	goto aY
o:
	hw = m.G5
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < hx {
		o = hw
		goto b
	}
	hy = m.G5
	*(*int32)(unsafe.Add(a, uint32(hy))) = hx + 1
	o = hy
	goto b
dw:
	Fn745(m, b2)
	a = m.M
	Fn745(m, b3)
	a = m.M
	Fn745(m, b4)
	a = m.M
	Fn883(m, be, x, aa, y)
	a = m.M
	goto o
W:
	b7 = 0
	hu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hu {
		d = b7
		e = r
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hv
	if hv != 0 {
		d = b7
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b7
	e = r
	goto a
c9:
	lj = m.G4
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetObject(m, lk, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto W
da:
	bb = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, X, w, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	if bb == 0 {
		goto W
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	Y = bb
	gk = ky
	goto dc
dd:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gl {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gl + 1
dx:
	gm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gm {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gm + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gn {
		goto a7
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gp
	if gp != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	aJ = bd
	aq = bc
	gq = b + 64
	gr = 1
	goto de
dh:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gD {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gD + 1
dz:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gE {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gE + 1
dA:
	kC = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aa = Z
	x = b0
	y = kC
	goto di
dj:
	kG = m.Env.PyObject_GetAttr(m, c, gF)
	a = m.M
	i = kG
	goto dk
ds:
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+12782)
	a = m.M
	if le != 0 {
		goto a8
	}
	hp = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, g, g2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hp != 0 {
		at = hp
		goto a4
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		goto a8
	}
	lg = m.G1
	lh = m.G20
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+51519)
	a = m.M
a8:
	at = 0
	goto a4
h:
	g8 = m.G1
	Fn764(m, g8+101566, 188, g8+3943)
	a = m.M
	Fn871(m, be, b+100, b+96, b+104)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	ac = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	if ac == 0 {
		goto aa
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(kZ)+64))
	if g9 != 0 {
		goto dB
	}
	k0 = m.Env.PyObject_Call(m, g, ac, int32(0))
	a = m.M
	s = k0
a9:
	hb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hb {
		goto ba
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hc
	if hc != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ba:
	hd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hd {
		goto bb
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = he
	if he != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bb:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hf
	if s == hf {
		goto aa
	}
	k7 = m.G18
	if s == k7 {
		goto bc
	}
	k8 = m.G17
	if s == k8 {
		goto bc
	}
	k9 = m.G5
	if s != k9 {
		goto dC
	}
bc:
	la = m.G18
	b5 = base.B2i32(s == la)
dD:
	hg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hg {
		goto bd
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hh
	if hh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bd:
	if b5 < 0 {
		goto aa
	}
	if b5 != 0 {
		goto dw
	}
	lc = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn789(m, lc, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
aa:
	hi = *(*int32)(unsafe.Add(a, uint32(be)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = aa
	if bh == 0 {
		goto ab
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ab:
	if x == 0 {
		goto ac
	}
	hl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hl {
		goto ac
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	if hm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	aL = 0
	if y == aL {
		d = aL
		e = r
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hn {
		d = aL
		e = r
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ho
	if ho != 0 {
		d = aL
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = aL
	e = r
	goto a
i:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bg == 0 {
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g6 {
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g7
	if g7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab == 0 {
		goto i
	}
	as = ab
	goto do
dE:
	gL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gJ != 0 {
		goto dF
	}
	gM = gL
dG:
	kR = m.Env.PyLong_FromLong(m, gM+1)
	a = m.M
	ab = kR
	goto j
dl:
	kO = m.G10
	if gH != kO {
		goto dH
	}
	ly = *(*float64)(unsafe.Add(a, uint32(i)+8))
	kP = m.Env.PyFloat_FromDouble(m, base.F64_add(ly, float64(1)))
	a = m.M
	ab = kP
	goto j
dm:
	gJ = b1 & 2
	gK = int32(uint32(b1) >> 3)
	if gK == 1 {
		goto dE
	}
	if gK != 2 {
		goto dI
	}
	lu = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	lv = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	hZ = lu<<30 | lv
	if gJ != 0 {
		goto dJ
	}
	h0 = hZ
dK:
	kJ = m.Env.PyLong_FromLongLong(m, h0+1)
	a = m.M
	ab = kJ
	goto j
dI:
	kK = m.G26
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+48))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, i, ar)
	a = m.M
	ab = kN
	goto j
dJ:
	h0 = 0 - hZ
	goto dK
dH:
	kQ = m.Env.PyNumber_InPlaceAdd(m, i, ar)
	a = m.M
	ab = kQ
	goto j
dF:
	gM = 0 - gL
	goto dG
dp:
	kV = m.Env.PyObject_SetAttr(m, c, gQ, as)
	a = m.M
	gS = kV
	goto dq
dr:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == 0 {
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g4 {
		goto i
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g5
	if g5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto i
dB:
	k1 = m.G1
	k2 = m.Env.Py_EnterRecursiveCall(m, k1+12782)
	a = m.M
	if k2 != 0 {
		goto be
	}
	ha = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, g, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ha != 0 {
		s = ha
		goto a9
	}
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		goto be
	}
	k4 = m.G1
	k5 = m.G20
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	m.Env.PyErr_SetString(m, k6, k4+51519)
	a = m.M
be:
	s = 0
	goto a9
dC:
	lb = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	b5 = lb
	goto dD
dt:
	hs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hs {
		goto o
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ht
	if ht != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto o
}
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var oi, b, ff, oj, gF, fg, fh, gG, fi, gH, fj, gI, fk, gJ, ok, ol int32
	var gK, om, gL, on, gM, c8, gN, c9, gO, da, oo, fl, op, fm, db, gP int32
	var gQ, dc, gR, fn, fo, fp, gS, fq, gT, oq, gU, or, gV, fr, dd, gW int32
	var aX, os, gX, gY, ot, ou, ov, k, T, gZ, l, g0, ow, g1, ox, fs int32
	var oy, aY, g2, g3, oz, oA, oB, oC, oD, g4, K, oE, oF, ft, fu, g5 int32
	var g6, g7, g8, an, aZ, g9, ha, hb, de, hc, hd, he, hf, oG, oH, hg int32
	var oI, hh, oJ, d, hi, oK, hj, oL, hk, oM, oN, ao, oO, oP, e, hl int32
	var hm, hn, ho, hp, U, oQ, oR, oS, oT, hq, hr, hs, ht, hu, ap, hv int32
	var hw, hx, A, oU, hy, oV, hz, oW, oX, B, oY, fv, hA, oZ, a0, fw int32
	var hB, fx, hC, hD, hE, hF, a1, hG, fy, fz, fA, o0, o1, fB, hH, o2 int32
	var o3, o4, o5, fC, hI, L, o6, o7, a2, hJ, df, a3, hK, hL, hM, hN int32
	var o8, hO, o9, fD, pa, a4, hP, hQ, pb, pc, pd, hR, N, pe, hS, pf int32
	var hT, pg, ph, G, hU, hV, hW, aq, hX, hY, pi, hZ, pj, h0, pk, pl int32
	var ar, C, pm, pn, fE, fF, h1, h2, h3, h4, h5, as, h6, a5, po, pp int32
	var dg, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, pq, fG, pr, a6, ii int32
	var ij, ps, pt, pu, ik, O, pv, il, pw, im, px, py, E, V, in, io int32
	var pz, ip, pA, iq, pB, pC, ae, ir, fH, a7, af, pD, pE, fI, fJ, is int32
	var it, iu, iv, iw, a8, at, ix, c, iy, iz, iA, iB, iC, iD, iE, iF int32
	var pF, pG, pH, pI, iG, iH, iI, iJ, iK, iL, pJ, pK, iM, f, iN, iO int32
	var iP, iQ, pL, pM, iR, g, iS, iT, a9, iU, iV, pN, pO, iW, h, iX int32
	var iY, dh, iZ, i0, pP, pQ, i1, i, i2, i3, fK, i4, i5, pR, pS, i6 int32
	var i7, pT, pU, i8, i9, ja, jb, pV, pW, jc, jd, je, pX, pY, jf, H int32
	var jg, jh, pZ, p0, p1, p2, ji, jj, ba, jk, jl, jm, jn, jo, jp, p3 int32
	var p4, jq, jr, js, jt, p5, ju, p6, jv, p7, p8, au, jw, p9, qa, j int32
	var jx, jy, jz, jA, fL, qb, jB, jC, jD, bb, jE, qc, qd, W, jF, jG int32
	var jH, jI, jJ, av, aw, jK, jL, jM, jN, qe, qf, ag, bc, jO, jP, jQ int32
	var qg, qh, ax, jR, jS, di, jT, jU, jV, jW, qi, qj, X, qk, jX, ql int32
	var jY, qm, qn, I, jZ, j0, qo, qp, bd, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, qq, qr, fM, fN, ka, kb, kc, kd, be, ke, fO, kf, qs, qt int32
	var dj, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, qu, qv, Y, qw, kq int32
	var qx, kr, qy, qz, P, ks, kt, qA, qB, fP, fQ, ku, kv, kw, kx, fR int32
	var bf, ky, kz, kA, kB, kC, n, qC, qD, Z, qE, kD, qF, kE, qG, qH int32
	var D, kF, kG, kH, qI, qJ, qK, kI, aa, bg, dk, qL, qM, qN, ah, dl int32
	var qO, qP, ab, qQ, kJ, qR, kK, qS, qT, J, kL, kM, kN, qU, qV, qW int32
	var bh, qX, qY, fS, fT, kO, kP, kQ, kR, bi, fU, kS, kT, ay, kU, kV int32
	var kW, kX, kY, qZ, q0, fV, fW, kZ, k0, k1, k2, dm, k3, k4, az, q1 int32
	var q2, ai, k5, aj, k6, k7, k8, k9, la, lb, lc, ld, le, lf, bj, lg int32
	var lh, li, lj, lk, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, q3, q4, ac, q5, ll, q6, lm, q7, q8, F, ln, lo, q9, ra int32
	var ad, rb, lp, rc, lq, rd, re, Q, lr, ls, lt, rf, rg, gb, gc, lu int32
	var lv, lw, lx, bk, gd, ly, lz, bl, lA, lB, rh, ri, ge, gf, lC, lD int32
	var lE, lF, gg, lG, lH, bm, lI, lJ, lK, lL, lM, lN, dn, do, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, gh, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, mr, ms, mt, mu, mv, mw, dp, dq, dr, aA, aB, mx, aC, aD int32
	var my, mz, mA, aE, aF, ds, ak, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var mB, mC, mD, mE, bn, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, gi, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var nk, nl, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, al, bU, bV, bW, nm, nn, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, no, np, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, nq int32
	var nr, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, ns, nt, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, nu, nv, am, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, nw, nx, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var ny, nz, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, nA, gC int32
	var gD, nB, nC, nD, aW, gE, R, o, p, q, r, s, t, u, v, w int32
	var x, y, z, nE, cW, cX, cY, S, e5, cZ, c0, c1, c2, c3, c4, c5 int32
	var nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU int32
	var nV, nW, nX, nY, e6, nZ, n0, e7, n1, n2, e8, n3, n4, e9, n5, n6 int32
	var n7, fa, rj, rk, rl, fb, n8, n9, fc, oa, ob, fd, oc, od, fe, oe int32
	var of, og, c6, c7 int32
	var oh, rm, rn int64
	_, _, _ = os, ov, rl
	oi = m.G0
	b = oi - 112
	m.G0 = b
	oh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oh
	ff = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oj
	rm = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rn
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto U
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fg < 0 {
		goto o
	}
	if fg == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 27635
	os = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bC
	}
	gX = aX + 6745
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	if l2 < 2 {
		goto bE
	}
	gY = 4
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gY
	ot = m.G15
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_Format(m, ou, aX+124861, b)
	a = m.M
g:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fc == 0 {
		goto p
	}
	oa = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < oa {
		goto p
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ob
	if ob != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
p:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fd == 0 {
		goto q
	}
	oc = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < oc {
		goto q
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = od
	if od != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
q:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fe == 0 {
		goto r
	}
	oe = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oe {
		goto r
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = of
	if of != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
r:
	og = m.G1
	Fn2317(m, og+13017, 31, og+1281)
	a = m.M
	c6 = 0
	c7 = b
h:
	m.G0 = c7 + 112
	return c6
o:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fb == 0 {
		goto g
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < n8 {
		goto g
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = n9
	if n9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fa + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fa + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa + 27635
	rj = m.G15
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.Env.PyErr_Format(m, rk, fa+124861, b+32)
	a = m.M
	goto o
d:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = g0 + 1
bG:
	ow = m.G5
	if T != ow {
		d = T
		goto s
	}
	g1 = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[21])))
	fs = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[22])))
	oy = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ox, fs, oy)
	a = m.M
	if aY == 0 {
		goto bH
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g2 {
		K = aY
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = g2 + 1
	K = aY
aa:
	oE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oF = m.G12
	if oE == oF {
		goto bI
	}
	an = 0
	aZ = K
	g9 = b + 84
	ha = -2147483648
bJ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	de = Fn2309(m, aZ, g9, ha)
	a = m.M
	if an == hb {
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hc {
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hd
	if hd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	he = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	oG = m.G5
	if de == 0 {
		gE = oG
		goto u
	}
	oH = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < hg {
		d = de
		goto s
	}
	oI = m.G5
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = hh
	if hh != 0 {
		d = de
		goto s
	}
	oJ = m.G5
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
	d = de
s:
	hi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hi + 1
bK:
	oK = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[23])))
	oL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if hk == 0 {
		goto bL
	}
	oM = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, l, hj)
	a = m.M
	ao = oM
bM:
	if ao != 0 {
		goto bN
	}
	hU = 0
	hV = k
	hW = 44
bO:
	aq = 0
	j1 = aq
	j2 = hU
	j3 = hV
	j4 = hW
	j5 = aq
	j6 = aq
	j7 = aq
	j8 = aq
	j9 = aq
bP:
	lQ = j1
	lR = j2
	lS = j3
	lT = 0
	lU = j4
	lV = j5
	lW = j6
	lX = j7
	lY = j8
	lZ = j9
bQ:
	l4 = lQ
	l5 = lR
	l6 = lS
	l7 = 0
	l8 = lT
	l9 = lU
	ma = lV
	mb = lW
	mc = lX
	md = lY
	me = lZ
bR:
	gh = 0
	mf = l4
	mg = l5
	mh = l6
	mi = b
	mj = d
	mk = l7
	ml = gh
	mm = l8
	mn = l9
	mo = ma
	mp = mb
	mq = mc
	mr = md
	ms = me
	mt = gh
	mu = gh
bS:
	mv = 0
	dC = mv
	dD = mf
	dE = mg
	dF = mh
	dG = mi
	dH = mj
	dI = mk
	dJ = ml
	dK = mm
	dL = mn
	dM = mo
	dN = mp
	dO = mq
	dP = mr
	dQ = ms
	dR = mt
	dS = mv
	dT = mu
bT:
	no = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < no {
		bX = dC
		bY = dD
		bZ = dE
		b0 = dG
		b1 = dH
		b2 = dI
		b3 = dJ
		b4 = dK
		b5 = dL
		b6 = dM
		b7 = dN
		b8 = dO
		b9 = dP
		ca = dQ
		cb = dR
		cc = dS
		cd = dT
		goto v
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = np
	if np != 0 {
		bX = dC
		bY = dD
		bZ = dE
		b0 = dG
		b1 = dH
		b2 = dI
		b3 = dJ
		b4 = dK
		b5 = dL
		b6 = dM
		b7 = dN
		b8 = dO
		b9 = dP
		ca = dQ
		cb = dR
		cc = dS
		cd = dT
		goto v
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	bX = dC
	bY = dD
	bZ = dE
	b0 = dG
	b1 = dH
	b2 = dI
	b3 = dJ
	b4 = dK
	b5 = dL
	b6 = dM
	b7 = dN
	b8 = dO
	b9 = dP
	ca = dQ
	cb = dR
	cc = dS
	cd = dT
v:
	if b3 == 0 {
		ce = bX
		cf = bY
		cg = bZ
		ch = b0
		ci = b1
		cj = b2
		ck = b4
		cl = b5
		cm = b6
		cn = b7
		co = b8
		cp = b9
		cq = ca
		cr = cb
		cs = cc
		ct = cd
		goto w
	}
	dU = bX
	dV = bY
	dW = bZ
	dX = b0
	dY = b1
	dZ = b2
	d0 = b3
	d1 = b4
	d2 = b5
	d3 = b6
	d4 = b7
	d5 = b8
	d6 = b9
	d7 = ca
	d8 = cb
	d9 = cc
	ea = cd
bU:
	nq = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nq {
		ce = dU
		cf = dV
		cg = dW
		ch = dX
		ci = dY
		cj = dZ
		ck = d1
		cl = d2
		cm = d3
		cn = d4
		co = d5
		cp = d6
		cq = d7
		cr = d8
		cs = d9
		ct = ea
		goto w
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nr
	if nr != 0 {
		ce = dU
		cf = dV
		cg = dW
		ch = dX
		ci = dY
		cj = dZ
		ck = d1
		cl = d2
		cm = d3
		cn = d4
		co = d5
		cp = d6
		cq = d7
		cr = d8
		cs = d9
		ct = ea
		goto w
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	ce = dU
	cf = dV
	cg = dW
	ch = dX
	ci = dY
	cj = dZ
	ck = d1
	cl = d2
	cm = d3
	cn = d4
	co = d5
	cp = d6
	cq = d7
	cr = d8
	cs = d9
	ct = ea
w:
	if ct == 0 {
		cu = ce
		cv = cf
		cw = cg
		cx = ch
		cy = ci
		cz = cj
		cA = ck
		cB = cl
		cC = cm
		cD = cn
		cE = co
		cF = cp
		cG = cq
		cH = cr
		cI = cs
		goto x
	}
	eb = ce
	ec = cf
	ed = cg
	ee = ch
	ef = ci
	eg = cj
	eh = ck
	ei = cl
	ej = cm
	ek = cn
	el = co
	em = cp
	en = cq
	eo = cr
	ep = cs
	eq = ct
bV:
	ns = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ns {
		cu = eb
		cv = ec
		cw = ed
		cx = ee
		cy = ef
		cz = eg
		cA = eh
		cB = ei
		cC = ej
		cD = ek
		cE = el
		cF = em
		cG = en
		cH = eo
		cI = ep
		goto x
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = nt
	if nt != 0 {
		cu = eb
		cv = ec
		cw = ed
		cx = ee
		cy = ef
		cz = eg
		cA = eh
		cB = ei
		cC = ej
		cD = ek
		cE = el
		cF = em
		cG = en
		cH = eo
		cI = ep
		goto x
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	cu = eb
	cv = ec
	cw = ed
	cx = ee
	cy = ef
	cz = eg
	cA = eh
	cB = ei
	cC = ej
	cD = ek
	cE = el
	cF = em
	cG = en
	cH = eo
	cI = ep
x:
	if cH == 0 {
		am = cu
		cJ = cv
		cK = cw
		cL = cx
		cM = cy
		cN = cz
		cO = cA
		cP = cB
		cQ = cC
		cR = cD
		cS = cE
		cT = cF
		cU = cG
		cV = cI
		goto y
	}
	er = cu
	es = cv
	et = cw
	eu = cx
	ev = cy
	ew = cz
	ex = cA
	ey = cB
	ez = cC
	eA = cD
	eB = cE
	eC = cF
	eD = cG
	eE = cH
	eF = cI
bW:
	nu = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < nu {
		am = er
		cJ = es
		cK = et
		cL = eu
		cM = ev
		cN = ew
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eB
		cT = eC
		cU = eD
		cV = eF
		goto y
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = nv
	if nv != 0 {
		am = er
		cJ = es
		cK = et
		cL = eu
		cM = ev
		cN = ew
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eB
		cT = eC
		cU = eD
		cV = eF
		goto y
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	am = er
	cJ = es
	cK = et
	cL = eu
	cM = ev
	cN = ew
	cO = ex
	cP = ey
	cQ = ez
	cR = eA
	cS = eB
	cT = eC
	cU = eD
	cV = eF
y:
	if am == 0 {
		goto z
	}
	nw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nw {
		goto z
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nx
	if nx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if cV == 0 {
		eT = cJ
		eU = cK
		eV = cL
		eW = cM
		eX = cN
		eY = cO
		eZ = cP
		e0 = cQ
		e1 = cR
		e2 = cS
		e3 = cT
		e4 = cU
		goto A
	}
	eG = cJ
	eH = cK
	eI = cL
	eJ = cM
	eK = cN
	eL = cO
	eM = cP
	eN = cQ
	eO = cR
	eP = cS
	eQ = cT
	eR = cU
	eS = cV
bX:
	ny = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ny {
		eT = eG
		eU = eH
		eV = eI
		eW = eJ
		eX = eK
		eY = eL
		eZ = eM
		e0 = eN
		e1 = eO
		e2 = eP
		e3 = eQ
		e4 = eR
		goto A
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = nz
	if nz != 0 {
		eT = eG
		eU = eH
		eV = eI
		eW = eJ
		eX = eK
		eY = eL
		eZ = eM
		e0 = eN
		e1 = eO
		e2 = eP
		e3 = eQ
		e4 = eR
		goto A
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
	e4 = eR
A:
	o = eT
	p = eU
	q = eV
	r = eW
	s = eX
	t = eY
	u = eZ
	v = e0
	w = e1
	x = e2
	y = e3
	z = e4
a:
	nE = m.G1
	Fn2317(m, nE+13017, u, nE+1281)
	a = m.M
	cW = o
	cX = p
	cY = 0
	S = q
	e5 = r
	cZ = s
	c0 = t
	c1 = v
	c2 = w
	c3 = x
	c4 = y
	c5 = z
bY:
	if cX == 0 {
		goto B
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nF {
		goto B
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nG
	if nG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
B:
	if cW == 0 {
		goto C
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < nH {
		goto C
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = nI
	if nI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
C:
	if c5 == 0 {
		goto D
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nJ {
		goto D
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nK
	if nK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
D:
	if c4 == 0 {
		goto E
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nL {
		goto E
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nM
	if nM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
E:
	if c3 == 0 {
		goto F
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < nN {
		goto F
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = nO
	if nO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
F:
	if c2 == 0 {
		goto G
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < nP {
		goto G
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nQ
	if nQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
G:
	if c1 == 0 {
		goto H
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < nR {
		goto H
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = nS
	if nS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
H:
	if c0 == 0 {
		goto I
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nT {
		goto I
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = nU
	if nU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
I:
	if cZ == 0 {
		goto J
	}
	nV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nV {
		goto J
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nW
	if nW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
J:
	nX = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < nX {
		goto ac
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = nY
	if nY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if e6 == 0 {
		goto K
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < nZ {
		goto K
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = n0
	if n0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
K:
	e7 = *(*int32)(unsafe.Add(a, uint32(S)+68))
	if e7 == 0 {
		goto L
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < n1 {
		goto L
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = n2
	if n2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
L:
	e8 = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if e8 == 0 {
		goto M
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < n3 {
		goto M
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = n4
	if n4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
M:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+76))
	if e9 == 0 {
		c6 = cY
		c7 = S
		goto h
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < n5 {
		c6 = cY
		c7 = S
		goto h
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = n6
	if n6 != 0 {
		c6 = cY
		c7 = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	c6 = cY
	c7 = S
	goto h
U:
	fm = 0
	switch l2 + -2 {
	case 0:
		fn = fm
		fo = fm
		goto ad
	case 1:
		gQ = fm
		goto ae
	case 2:
		goto bZ
	default:
		goto bB
	}
V:
	ok = m.G1
	ol = Fn2401(m, l3, l1+l2<<2, b+80, b+64, l2, fg, ok+13311)
	a = m.M
	if ol < 0 {
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gK != 0 {
		c8 = gK
		goto b0
	}
	om = m.G5
	gL = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < gL {
		goto b1
	}
	on = m.G5
	*(*int32)(unsafe.Add(a, uint32(on))) = gL + 1
b1:
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gM
	c8 = gM
b0:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gN != 0 {
		da = gN
		goto b2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gO + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	da = c9
b2:
	if 1 < uint32(l2) {
		k = da
		T = c8
		goto d
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if oo == 0 {
		n7 = l2
		goto Z
	}
	fl = l2 + 1
	if fl == 2 {
		k = da
		T = c8
		goto d
	}
	op = *(*int32)(unsafe.Add(a, uint32(b+64+fl<<2)))
	if op == 0 {
		n7 = fl
		goto Z
	}
	k = da
	T = c8
	goto d
W:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	gJ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < gJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = gJ + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fk
	goto V
X:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < gI {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = gI + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	goto W
Y:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = gH + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fi
	goto X
bA:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < gG {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = gG + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fh
	goto Y
ad:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < gS {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = gS + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(l1)))
	gT = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < gT {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = gT + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fq
	if fo != 0 {
		fr = fo
		goto ca
	}
	oq = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < gU {
		goto cb
	}
	or = m.G5
	*(*int32)(unsafe.Add(a, uint32(or))) = gU + 1
cb:
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	fr = gV
ca:
	if fn != 0 {
		k = fn
		T = fr
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gW + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	k = dd
	T = fr
	goto d
ae:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gR {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gR + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	fn = gQ
	fo = dc
	goto ad
bZ:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gP {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gP + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
	gQ = db
	goto ae
bC:
	gX = aX + 7219
	goto bD
bE:
	gY = 2
	goto bF
u:
	R = 0
	o = R
	p = R
	q = b
	r = gE
	s = R
	t = R
	u = 42
	v = R
	w = R
	x = R
	y = R
	z = R
	goto a
bH:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cf
	}
	oz = m.G22
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.G5
	oC = m.Env.PyErr_GivenExceptionMatches(m, g3, oA)
	a = m.M
	if oC == 0 {
		gE = oB
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	oD = m.G5
	g4 = Fn2320(m, fs)
	a = m.M
	if g4 == 0 {
		gE = oD
		goto u
	}
	K = g4
	goto aa
bI:
	ft = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < g5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = g5 + 1
cg:
	g6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < g6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = g6 + 1
ch:
	g7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g7 {
		goto af
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g8
	if g8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	an = fu
	aZ = ft
	g9 = b + 80
	ha = 1
	goto bJ
bL:
	oN = m.Env.PyObject_GetAttr(m, l, hj)
	a = m.M
	ao = oN
	goto bM
ag:
	aW = 0
	o = aW
	p = e
	q = b
	r = d
	s = nB
	t = nC
	u = nD
	v = aW
	w = aW
	x = aW
	y = aW
	z = aW
	goto a
N:
	nB = gC
	nC = 0
	nD = gD
	goto ag
ah:
	gC = nA
	gD = 49
	goto N
ai:
	gB = 0
	if gm == gB {
		bX = gj
		bY = gk
		bZ = gl
		b0 = gn
		b1 = gp
		b2 = gB
		b3 = gq
		b4 = gr
		b5 = gs
		b6 = gt
		b7 = gu
		b8 = gv
		b9 = gw
		ca = gx
		cb = gy
		cc = gz
		cd = gA
		goto v
	}
	dC = gj
	dD = gk
	dE = gl
	dF = gm
	dG = gn
	dH = gp
	dI = gB
	dJ = gq
	dK = gr
	dL = gs
	dM = gt
	dN = gu
	dO = gv
	dP = gw
	dQ = gx
	dR = gy
	dS = gz
	dT = gA
	goto bT
e:
	nm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nm {
		goto aj
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nn
	if nn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	gj = bL
	gk = bG
	gl = bH
	gm = bI
	gn = bJ
	gp = bK
	gq = bM
	gr = bN
	gs = bO
	gt = bP
	gu = bQ
	gv = bR
	gw = bS
	gx = bT
	gy = bU
	gz = bV
	gA = bW
	goto ai
f:
	bF = 0
	if aT == bF {
		gj = bF
		gk = aG
		gl = aH
		gm = aI
		gn = aJ
		gp = aK
		gq = aL
		gr = aM
		gs = aN
		gt = aO
		gu = aP
		gv = aQ
		gw = aR
		gx = aS
		gy = aU
		gz = bF
		gA = aV
		goto ai
	}
	bG = aG
	bH = aH
	bI = aI
	bJ = aJ
	bK = aK
	bL = bF
	bM = aL
	bN = aM
	bO = aN
	bP = aO
	bQ = aP
	bR = aQ
	bS = aR
	bT = aS
	al = aT
	bU = aU
	bV = bF
	bW = aV
	goto e
O:
	nk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nk {
		aG = bo
		aH = bp
		aI = bq
		aJ = br
		aK = bs
		aL = bu
		aM = bv
		aN = bw
		aO = bx
		aP = by
		aQ = bz
		aR = bA
		aS = bB
		aT = bC
		aU = bD
		aV = bE
		goto f
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nl
	if nl != 0 {
		aG = bo
		aH = bp
		aI = bq
		aJ = br
		aK = bs
		aL = bu
		aM = bv
		aN = bw
		aO = bx
		aP = by
		aQ = bz
		aR = bA
		aS = bB
		aT = bC
		aU = bD
		aV = bE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aG = bo
	aH = bp
	aI = bq
	aJ = br
	aK = bs
	aL = bu
	aM = bv
	aN = bw
	aO = bx
	aP = by
	aQ = bz
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	goto f
ak:
	gi = 0
	bo = m6
	bp = m7
	bq = m8
	br = m9
	bs = na
	bt = nb
	bu = gi
	bv = nc
	bw = nd
	bx = ne
	by = nf
	bz = ng
	bA = nh
	bB = ni
	bC = nj
	bD = gi
	bE = gi
	goto O
al:
	m6 = mW
	m7 = e
	m8 = 0
	m9 = b
	na = d
	nb = mX
	nc = mY
	nd = mZ
	ne = m0
	nf = m1
	ng = m2
	nh = m3
	ni = m4
	nj = m5
	goto ak
am:
	mW = mN
	mX = mO
	mY = mP
	mZ = mQ
	m0 = mR
	m1 = mS
	m2 = mT
	m3 = mU
	m4 = mV
	m5 = 0
	goto al
an:
	mN = mF
	mO = mG
	mP = 0
	mQ = mH
	mR = mI
	mS = mJ
	mT = mK
	mU = mL
	mV = mM
	goto am
ao:
	bn = 0
	mF = mC
	mG = mD
	mH = mE
	mI = bn
	mJ = bn
	mK = bn
	mL = bn
	mM = bn
	goto an
ap:
	mC = 0
	mD = mB
	mE = 49
	goto ao
P:
	gC = 0
	gD = 50
	goto N
i:
	cW = dt
	cX = e
	cY = du
	S = b
	e5 = d
	cZ = dv
	c0 = dw
	c1 = dx
	c2 = dy
	c3 = dz
	c4 = dA
	c5 = dB
	goto bY
j:
	ak = 0
	dt = ak
	du = d
	dv = ds
	dw = ak
	dx = ak
	dy = ak
	dz = ak
	dA = ak
	dB = ak
	goto i
Q:
	gC = 0
	gD = 56
	goto N
aq:
	aF = 0
	dt = c
	du = d
	dv = 0
	dw = aF
	dx = aF
	dy = aF
	dz = aF
	dA = aF
	dB = aF
	goto i
ar:
	aE = 0
	o = c
	p = e
	q = b
	r = d
	s = mz
	t = aE
	u = mA
	v = aE
	w = aE
	x = aE
	y = aE
	z = aE
	goto a
b:
	my = 0
	o = c
	p = e
	q = b
	r = d
	s = aC
	t = my
	u = aD
	v = my
	w = i
	x = h
	y = g
	z = f
	goto a
c:
	mx = 0
	dt = c
	du = d
	dv = aB
	dw = mx
	dx = mx
	dy = i
	dz = h
	dA = g
	dB = f
	goto i
k:
	aA = 0
	bG = c
	bH = e
	bI = aA
	bJ = b
	bK = d
	bL = aA
	bM = aA
	bN = aA
	bO = dp
	bP = j
	bQ = i
	bR = h
	bS = g
	bT = f
	al = dq
	bU = aA
	bV = dr
	bW = aA
	goto e
as:
	mw = 0
	o = c
	p = e
	q = b
	r = d
	s = mw
	t = mw
	u = 82
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
at:
	lP = 0
	o = c
	p = e
	q = b
	r = d
	s = lP
	t = lP
	u = 88
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
l:
	lO = 0
	bG = c
	bH = e
	bI = aa
	bJ = b
	bK = d
	bL = dn
	bM = ah
	bN = n
	bO = 94
	bP = j
	bQ = i
	bR = h
	bS = g
	bT = f
	al = D
	bU = lO
	bV = do
	bW = lO
	goto e
ci:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[24])))
	ac = Fn2308(m, q4)
	a = m.M
	if ac == 0 {
		goto au
	}
	q5 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[25])))
	q6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if lm == 0 {
		goto cj
	}
	q7 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, ac, ll)
	a = m.M
	F = q7
ck:
	if F != 0 {
		goto cl
	}
	eG = c
	eH = e
	eI = b
	eJ = d
	eK = aj
	eL = n
	eM = 97
	eN = j
	eO = i
	eP = h
	eQ = g
	eR = f
	eS = ac
	goto bX
av:
	ga = 0
	if fZ == ga {
		aG = fX
		aH = e
		aI = fY
		aJ = b
		aK = d
		aL = f0
		aM = f1
		aN = f2
		aO = f3
		aP = f4
		aQ = f5
		aR = f6
		aS = f7
		aT = f8
		aU = f9
		aV = ga
		goto f
	}
	bo = fX
	bp = e
	bq = fY
	br = b
	bs = d
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	bx = f3
	by = f4
	bz = f5
	bA = f6
	bB = f7
	bC = f8
	bD = f9
	bE = ga
	goto O
m:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[24])))
	Z = Fn2308(m, qD)
	a = m.M
	if Z != 0 {
		goto cm
	}
	o = c
	p = e
	q = b
	r = d
	s = fL
	t = n
	u = 90
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
cn:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[26])))
	Y = Fn2308(m, qv)
	a = m.M
	if Y == 0 {
		goto at
	}
	qw = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[27])))
	qx = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if kr == 0 {
		goto co
	}
	qy = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, Y, kq)
	a = m.M
	P = qy
cp:
	if P != 0 {
		goto cq
	}
	dp = 88
	dq = Y
	dr = 0
	goto k
aw:
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = ko + 1
	n = kp
	goto m
cr:
	qq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qr = m.G12
	if qq == qr {
		goto cs
	}
	be = I
	ke = b + 84
	fO = 0
	kf = -2147483646
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fO
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qt
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	dj = Fn2309(m, be, ke, kf)
	a = m.M
	Fn2297(m, fO)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kg {
		goto ax
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kh
	if kh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ax:
	ki = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ki {
		goto ay
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kj
	if kj != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	if dj == 0 {
		goto as
	}
	kk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kk {
		goto az
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kl
	if kl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
az:
	km = m.G5
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741824 <= kn {
		n = km
		goto m
	}
	ko = kn
	goto aw
cu:
	pq = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[29])))
	pr = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, hO, fG, pr)
	a = m.M
	if a6 == 0 {
		goto cv
	}
	ii = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ii {
		O = a6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ii + 1
	O = a6
aA:
	pv = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[30])))
	pw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	im = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if im == 0 {
		goto cw
	}
	px = m.T0[im].(func(*base.Module, int32, int32) int32)(m, O, il)
	a = m.M
	E = px
cx:
	if E != 0 {
		goto cy
	}
	V = 0
	l4 = V
	l5 = e
	l6 = O
	l7 = V
	l8 = V
	l9 = 56
	ma = V
	mb = V
	mc = V
	md = V
	me = V
	goto bR
cz:
	hX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hX {
		goto aB
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hY
	if hY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	pi = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[31])))
	pj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if h0 == 0 {
		goto cA
	}
	pk = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l, hZ)
	a = m.M
	ar = pk
cB:
	if ar != 0 {
		goto cC
	}
	C = 0
	dU = C
	dV = C
	dW = e
	dX = b
	dY = d
	dZ = C
	d0 = G
	d1 = C
	d2 = 52
	d3 = C
	d4 = C
	d5 = C
	d6 = C
	d7 = C
	d8 = C
	d9 = C
	ea = C
	goto bU
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gZ
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	e = m.Env.PyObject_VectorcallMethod(m, oP, b+80, int32(-2147483645), int32(0))
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hl {
		goto aC
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hm
	if hm != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	hn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hn {
		goto aD
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ho
	if ho != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	hp = 0
	if e == 0 {
		U = 0
		o = U
		p = U
		q = b
		r = d
		s = hp
		t = U
		u = 44
		v = U
		w = U
		x = U
		y = U
		z = U
		goto a
	}
	oQ = m.G18
	if e == oQ {
		goto aE
	}
	oR = m.G17
	if e == oR {
		goto aE
	}
	oS = m.G5
	if e != oS {
		goto cD
	}
aE:
	oT = m.G18
	hs = base.B2i32(e == oT)
cE:
	if hs != 0 {
		goto cF
	}
	ht = 0
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hu {
		ds = ht
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hu + 1
	ds = ht
	goto j
cD:
	hq = 0
	hr = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hq <= hr {
		hs = hr
		goto cE
	}
	nB = 0
	nC = hq
	nD = 46
	goto ag
cF:
	ap = Fn2402(m, e)
	a = m.M
	if ap == 0 {
		nA = hp
		goto ah
	}
	hv = m.Env.PyObject_Size(m, ap)
	a = m.M
	if hv == -1 {
		mB = ap
		goto ap
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hw {
		goto aF
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hx
	if hx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aF:
	A = m.Env.PyLong_FromSsize_t(m, hv)
	a = m.M
	if A == 0 {
		nA = 0
		goto ah
	}
	oU = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[31])))
	oV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if hz == 0 {
		goto cG
	}
	oW = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, l, hy)
	a = m.M
	B = oW
cH:
	if B == 0 {
		mB = A
		goto ap
	}
	oY = m.G5
	if A == oY {
		goto aG
	}
	fv = 0
	if A == B {
		a3 = fv
		goto n
	}
	hA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	oZ = m.G26
	if hA != oZ {
		goto cI
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if a0 != fw {
		goto cJ
	}
	a1 = int32(uint32(a0) >> 3)
cK:
	if a1 == 0 {
		a3 = fv
		goto n
	}
	if a1 == 1 {
		goto cL
	}
	hG = a1<<2 + 8
	fy = a1
	fz = A + hG
	fA = B + hG
cM:
	o0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	o1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = o0 - o1
	if uint32(fy) < 2 {
		a2 = fB
		goto aH
	}
	hH = -4
	if fB == 0 {
		fy = fy + -1
		fz = fz + hH
		fA = fA + hH
		goto cM
	}
	a2 = fB
aH:
	if a2 == 0 {
		a3 = fv
		goto n
	}
	if a0&2 != 0 {
		goto cN
	}
	hJ = a2
cO:
	df = hJ
R:
	a3 = base.B2i32(0 < df)
n:
	hK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hK {
		goto aI
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hL
	if hL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	hM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hM {
		goto aJ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hN
	if hN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	o8 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[21])))
	if a3 == 0 {
		goto cu
	}
	o9 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[33])))
	pa = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, hO, fD, pa)
	a = m.M
	if a4 == 0 {
		goto cP
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hP {
		N = a4
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hP + 1
	N = a4
aK:
	pe = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[34])))
	pf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if hT == 0 {
		goto cQ
	}
	pg = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	G = pg
cR:
	if G != 0 {
		goto cz
	}
	hU = e
	hV = N
	hW = 50
	goto bO
cG:
	oX = m.Env.PyObject_GetAttr(m, l, hy)
	a = m.M
	B = oX
	goto cH
cL:
	o6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a2 = o6 - o7
	goto aH
aL:
	hI = 0
	if hI <= fC {
		a3 = fC
		goto n
	}
	L = 0
	fX = L
	fY = L
	fZ = A
	f0 = L
	f1 = L
	f2 = 49
	f3 = L
	f4 = L
	f5 = L
	f6 = L
	f7 = L
	f8 = B
	f9 = hI
	goto av
aG:
	o4 = m.Env.PyObject_RichCompare(m, A, B, int32(4))
	a = m.M
	o5 = Fn2404(m, o4)
	a = m.M
	fC = o5
	goto aL
cI:
	o2 = m.G10
	if hA != o2 {
		goto aG
	}
	o3 = Fn2403(m, A, B)
	a = m.M
	fC = o3
	goto aL
cJ:
	hB = 3
	fx = a0 & hB
	hC = fw & hB
	if !(uint32(fx) <= uint32(hC)) {
		df = -1
		goto R
	}
	if !(uint32(hC) <= uint32(fx)) {
		df = 1
		goto R
	}
	hD = 3
	hE = int32(uint32(a0) >> (uint(hD) % 32))
	hF = (hE - int32(uint32(fw)>>(uint(hD)%32))) * (1 - fx)
	if hF != 0 {
		df = hF
		goto R
	}
	a1 = hE
	goto cK
cN:
	hJ = 0 - a2
	goto cO
cP:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto cS
	}
	pb = m.G22
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_GivenExceptionMatches(m, hQ, pc)
	a = m.M
	if pd == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	hR = Fn2320(m, fD)
	a = m.M
	if hR == 0 {
		goto P
	}
	N = hR
	goto aK
cQ:
	ph = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	G = ph
	goto cR
cA:
	pl = m.Env.PyObject_GetAttr(m, l, hZ)
	a = m.M
	ar = pl
	goto cB
cC:
	pm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pn = m.G12
	if pm == pn {
		goto cT
	}
	h5 = b + 84
	as = 0
	h6 = -2147483646
	a5 = G
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pp
	dg = Fn2309(m, a5, h5, h6)
	a = m.M
	if as == 0 {
		goto S
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h7 {
		goto S
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h8
	if h8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto aM
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	ib = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aN:
	if dg == 0 {
		goto P
	}
	id = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < id {
		goto aO
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ie
	if ie != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aO:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		ds = ig
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ih + 1
	ds = ig
	goto j
cT:
	fE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < h1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = h1 + 1
cV:
	h2 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < h2 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = h2 + 1
cW:
	h3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h3 {
		goto aP
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h4
	if h4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	h5 = b + 80
	as = fF
	h6 = 3
	a5 = fE
	goto cU
cv:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij == 0 {
		goto cX
	}
	ps = m.G22
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_GivenExceptionMatches(m, ij, pt)
	a = m.M
	if pu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	ik = Fn2320(m, fG)
	a = m.M
	if ik == 0 {
		goto Q
	}
	O = ik
	goto aA
cw:
	py = m.Env.PyObject_GetAttr(m, O, il)
	a = m.M
	E = py
	goto cx
cy:
	in = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < in {
		goto aQ
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = io
	if io != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	pz = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[36])))
	pA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if iq == 0 {
		goto cY
	}
	pB = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, l, ip)
	a = m.M
	ae = pB
cZ:
	ir = 56
	fH = 0
	if ae == fH {
		mC = fH
		mD = E
		mE = ir
		goto ao
	}
	a7 = Fn2402(m, e)
	a = m.M
	if a7 != 0 {
		goto c0
	}
	af = 0
	m6 = fH
	m7 = e
	m8 = ae
	m9 = b
	na = d
	nb = E
	nc = af
	nd = ir
	ne = af
	nf = af
	ng = af
	nh = af
	ni = af
	nj = af
	goto ak
cY:
	pC = m.Env.PyObject_GetAttr(m, l, ip)
	a = m.M
	ae = pC
	goto cZ
c0:
	pD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pE = m.G12
	if pD == pE {
		goto c1
	}
	iw = b + 84
	a8 = E
	at = 0
	ix = -2147483646
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	c = Fn2309(m, a8, iw, ix)
	a = m.M
	if at == 0 {
		goto T
	}
	iy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iy {
		goto T
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iz
	if iz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	iA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iA {
		goto aR
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iB
	if iB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	iC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iC {
		goto aS
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iD
	if iD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aS:
	iE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iE {
		goto aT
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iF
	if iF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aT:
	if c == 0 {
		goto Q
	}
	pF = m.G18
	if c == pF {
		goto aU
	}
	pG = m.G17
	if c == pG {
		goto aU
	}
	pH = m.G5
	if c != pH {
		goto c3
	}
aU:
	pI = m.G18
	iI = base.B2i32(c == pI)
c4:
	if iI != 0 {
		goto c5
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ + 1
	goto aq
c1:
	fI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	is = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < is {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = is + 1
c6:
	it = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < it {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = it + 1
c7:
	iu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iu {
		goto aV
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iv
	if iv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	iw = b + 80
	a8 = fI
	at = fJ
	ix = 3
	goto c2
c3:
	iG = 0
	iH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if iG <= iH {
		iI = iH
		goto c4
	}
	mz = iG
	mA = 57
	goto ar
c5:
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iK + 1
c8:
	iL = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iM = 0
	f = m.Env.PyObject_VectorcallMethod(m, pK, b+80, int32(-2147483646), iM)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iN {
		goto aW
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iO
	if iO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	if f == 0 {
		mz = iM
		mA = 60
		goto ar
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iP {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iP + 1
c9:
	iQ = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iR = 0
	g = m.Env.PyObject_VectorcallMethod(m, pM, b+80, int32(-2147483646), iR)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iS {
		goto aX
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iT
	if iT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	if g == 0 {
		a9 = 0
		o = c
		p = e
		q = b
		r = d
		s = iR
		t = a9
		u = 61
		v = a9
		w = a9
		x = a9
		y = a9
		z = f
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iU {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iU + 1
da:
	iV = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iW = 0
	h = m.Env.PyObject_VectorcallMethod(m, pO, b+80, int32(-2147483646), iW)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		goto aY
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iY
	if iY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if h == 0 {
		dh = 0
		o = c
		p = e
		q = b
		r = d
		s = iW
		t = dh
		u = 62
		v = dh
		w = dh
		x = dh
		y = g
		z = f
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iZ {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ + 1
db:
	i0 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	i1 = 0
	i = m.Env.PyObject_VectorcallMethod(m, pQ, b+80, int32(-2147483646), i1)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto aZ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	if i == 0 {
		fK = 0
		o = c
		p = e
		q = b
		r = d
		s = i1
		t = fK
		u = 63
		v = fK
		w = fK
		x = h
		y = g
		z = f
		goto a
	}
	i4 = 0
	i5 = 65
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[42])))
	i6 = Fn2405(m, g, pS)
	a = m.M
	if i6 < i4 {
		aC = i4
		aD = i5
		goto b
	}
	if i6 != 0 {
		goto dc
	}
	i7 = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[43])))
	i8 = Fn2405(m, h, pU)
	a = m.M
	if i8 < i7 {
		aC = i7
		aD = i5
		goto b
	}
	if i8 == 0 {
		goto dd
	}
dc:
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		aB = i9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ja + 1
	aB = i9
	goto c
dd:
	jb = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[44])))
	jc = Fn2405(m, f, pW)
	a = m.M
	if !(jb <= jc) {
		aC = jb
		aD = 68
		goto b
	}
	if jc == 0 {
		goto a0
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
de:
	je = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	jf = 0
	H = m.Env.PyObject_VectorcallMethod(m, pY, b+80, int32(-2147483646), jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jg {
		goto a1
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jh
	if jh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	if H != 0 {
		goto df
	}
	aC = jf
	aD = 69
	goto b
a0:
	jp = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[46])))
	jq = Fn2405(m, f, p4)
	a = m.M
	if jp <= jq {
		goto dg
	}
	aC = jp
	aD = 71
	goto b
df:
	pZ = m.G18
	if H == pZ {
		goto a2
	}
	p0 = m.G17
	if H == p0 {
		goto a2
	}
	p1 = m.G5
	if H != p1 {
		goto dh
	}
a2:
	p2 = m.G18
	jk = base.B2i32(H == p2)
di:
	jl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jl {
		goto a3
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jm
	if jm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a3:
	if jk == 0 {
		goto a0
	}
	jn = 0
	jo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jo {
		aB = jn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jo + 1
	aB = jn
	goto c
dh:
	ji = 0
	jj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if ji <= jj {
		jk = jj
		goto di
	}
	ba = 0
	aG = c
	aH = e
	aI = ba
	aJ = b
	aK = d
	aL = ba
	aM = ba
	aN = 69
	aO = ji
	aP = i
	aQ = h
	aR = g
	aS = f
	aT = H
	aU = ba
	aV = ba
	goto f
dg:
	if jq == 0 {
		goto dj
	}
	jr = 0
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		aB = jr
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = js + 1
	aB = jr
	goto c
dj:
	jt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jt {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jt + 1
dk:
	p5 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[47])))
	p6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jv == 0 {
		goto dl
	}
	p7 = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l, ju)
	a = m.M
	au = p7
dm:
	if au != 0 {
		goto dn
	}
	jw = 0
	mN = c
	mO = k
	mP = jw
	mQ = 74
	mR = jw
	mS = i
	mT = h
	mU = g
	mV = f
	goto am
dl:
	p8 = m.Env.PyObject_GetAttr(m, l, ju)
	a = m.M
	au = p8
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gZ
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	j = m.Env.PyObject_VectorcallMethod(m, qa, b+80, int32(-2147483645), int32(0))
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jx {
		goto a4
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jy
	if jy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	jz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jz {
		goto a5
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jA
	if jA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a5:
	fL = 0
	if j == 0 {
		aC = fL
		aD = 74
		goto b
	}
	qb = m.G5
	if j != qb {
		goto do
	}
	jB = m.G5
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	if jC < 1073741824 {
		ko = jC
		goto aw
	}
	n = jB
	goto m
do:
	jD = 79
	bb = Fn2406(m, j)
	a = m.M
	if bb == 0 {
		o = c
		p = e
		q = b
		r = d
		s = fL
		t = 0
		u = jD
		v = j
		w = i
		x = h
		y = g
		z = f
		goto a
	}
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jE
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	W = Fn2309(m, qd, b+84, -2147483647)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jF {
		goto a6
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jG
	if jG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a6:
	if W == 0 {
		o = c
		p = e
		q = b
		r = d
		s = 0
		t = jE
		u = jD
		v = j
		w = i
		x = h
		y = g
		z = f
		goto a
	}
	jH = 0
	jI = 79
	jJ = m.Env.PyObject_Size(m, j)
	a = m.M
	if jJ == -1 {
		dp = jI
		dq = W
		dr = jH
		goto k
	}
	av = m.Env.PyLong_FromSsize_t(m, jJ)
	a = m.M
	if av == 0 {
		dp = jI
		dq = W
		dr = jH
		goto k
	}
	aw = Fn2407(m, W, av)
	a = m.M
	if aw == 0 {
		mW = c
		mX = av
		mY = 0
		mZ = 79
		m0 = j
		m1 = i
		m2 = h
		m3 = g
		m4 = f
		m5 = W
		goto al
	}
	jK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jK {
		goto a7
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jL
	if jL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	jM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jM {
		goto a8
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jN
	if jN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[37])))
	ag = Fn2408(m, aw, qf)
	a = m.M
	if ag == 0 {
		bc = 0
		eb = bc
		ec = c
		ed = e
		ee = b
		ef = d
		eg = bc
		eh = bc
		ei = 79
		ej = j
		ek = i
		el = h
		em = g
		en = f
		eo = bc
		ep = bc
		eq = aw
		goto bV
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jO {
		goto a9
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jP
	if jP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a9:
	jQ = 80
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[49])))
	ax = Fn2308(m, qh)
	a = m.M
	if ax == 0 {
		mF = c
		mG = ag
		mH = jQ
		mI = j
		mJ = i
		mK = h
		mL = g
		mM = f
		goto an
	}
	jR = 0
	jS = Fn2409(m, ag, ax)
	a = m.M
	if !(jR <= jS) {
		di = 0
		bo = c
		bp = e
		bq = di
		br = b
		bs = d
		bt = ag
		bu = di
		bv = jR
		bw = jQ
		bx = j
		by = i
		bz = h
		bA = g
		bB = f
		bC = di
		bD = di
		bE = ax
		goto O
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jT {
		goto ba
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jU
	if jU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ba:
	jV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jV {
		goto bb
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jW
	if jW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bb:
	if jS == 0 {
		goto cn
	}
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[33])))
	X = Fn2308(m, qj)
	a = m.M
	if X == 0 {
		goto as
	}
	qk = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[34])))
	ql = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(ql)+72))
	if jY == 0 {
		goto dp
	}
	qm = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, X, jX)
	a = m.M
	I = qm
dq:
	if I != 0 {
		goto dr
	}
	dp = 82
	dq = X
	dr = 0
	goto k
dp:
	qn = m.Env.PyObject_GetAttr(m, X, jX)
	a = m.M
	I = qn
	goto dq
dr:
	jZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jZ {
		goto bc
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j0
	if j0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bc:
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[49])))
	bd = Fn2308(m, qp)
	a = m.M
	if bd != 0 {
		goto cr
	}
	j1 = c
	j2 = e
	j3 = I
	j4 = 84
	j5 = j
	j6 = i
	j7 = h
	j8 = g
	j9 = f
	goto bP
cs:
	fM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ka {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = ka + 1
ds:
	kb = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < kb {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = kb + 1
dt:
	kc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kc {
		goto bd
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kd
	if kd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	be = fM
	ke = b + 80
	fO = fN
	kf = 3
	goto ct
co:
	qz = m.Env.PyObject_GetAttr(m, Y, kq)
	a = m.M
	P = qz
	goto cp
cq:
	ks = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ks {
		goto be
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kt
	if kt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	qA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	qB = m.G12
	if qA == qB {
		goto du
	}
	fR = 0
	bf = P
	ky = b + 84
	kz = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	kA = Fn2309(m, bf, ky, kz)
	a = m.M
	Fn2297(m, fR)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kB {
		goto bf
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kC
	if kC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bf:
	if kA == 0 {
		goto at
	}
	n = kA
	goto m
du:
	fP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < ku {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ku + 1
dw:
	kv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < kv {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = kv + 1
dx:
	kw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kw {
		goto bg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kx
	if kx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	fR = fQ
	bf = fP
	ky = b + 80
	kz = 2
	goto dv
cm:
	qE = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[50])))
	qF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if kE == 0 {
		goto dy
	}
	qG = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, Z, kD)
	a = m.M
	D = qG
dz:
	if D != 0 {
		goto dA
	}
	lQ = c
	lR = e
	lS = Z
	lT = n
	lU = 90
	lV = j
	lW = i
	lX = h
	lY = g
	lZ = f
	goto bQ
dy:
	qH = m.Env.PyObject_GetAttr(m, Z, kD)
	a = m.M
	D = qH
	goto dz
dA:
	kF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kF {
		goto bh
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kG
	if kG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kH
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qJ
	qK = m.G26
	kI = b + 84
	aa = Fn2309(m, qK, kI, -2147483646)
	a = m.M
	if aa == 0 {
		bg = 0
		bG = c
		bH = e
		bI = bg
		bJ = b
		bK = d
		bL = bg
		bM = bg
		bN = n
		bO = 91
		bP = j
		bQ = i
		bR = h
		bS = g
		bT = f
		al = D
		bU = bg
		bV = kH
		bW = bg
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qM
	qN = m.G26
	ah = Fn2309(m, qN, kI, -2147483646)
	a = m.M
	if ah == 0 {
		dl = 0
		bG = c
		bH = e
		bI = aa
		bJ = b
		bK = d
		bL = dl
		bM = dl
		bN = n
		bO = 92
		bP = j
		bQ = i
		bR = h
		bS = g
		bT = f
		al = D
		bU = dl
		bV = dk
		bW = dl
		goto e
	}
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[24])))
	ab = Fn2308(m, qP)
	a = m.M
	if ab == 0 {
		dn = 0
		do = dk
		goto l
	}
	qQ = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[52])))
	qR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qR)+72))
	if kK == 0 {
		goto dB
	}
	qS = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, ab, kJ)
	a = m.M
	J = qS
dC:
	if J == 0 {
		dn = ab
		do = dk
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kL {
		goto bi
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kM
	if kM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kN
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qV
	qW = m.G26
	bh = Fn2309(m, qW, b+84, -2147483646)
	a = m.M
	if bh != 0 {
		goto dD
	}
	dn = kN
	do = J
	goto l
dB:
	qT = m.Env.PyObject_GetAttr(m, ab, kJ)
	a = m.M
	J = qT
	goto dC
dD:
	qX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qY = m.G12
	if qX == qY {
		goto dE
	}
	bi = J
	fU = 0
	kS = -2147483647
	kT = b + 84
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	ay = Fn2309(m, bi, kT, kS)
	a = m.M
	Fn2297(m, fU)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	kW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kW {
		goto bk
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kX
	if kX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bk:
	if ay != 0 {
		goto dG
	}
	kY = 0
	dn = kY
	do = kY
	goto l
dE:
	fS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < kO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = kO + 1
dH:
	kP = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < kP {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = kP + 1
dI:
	kQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kQ {
		goto bl
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kR
	if kR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bl:
	bi = fS
	fU = fT
	kS = 2
	kT = b + 80
	goto dF
dG:
	qZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q0 = m.G12
	if qZ == q0 {
		goto dJ
	}
	dm = 0
	k3 = b + 80 | 4
	k4 = -2147483648
	az = D
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	q1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm
	q2 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[53])))
	if ai == 0 {
		lg = aa
		lh = dm
		li = ah
		lj = az
		lk = ay
		goto dL
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k5 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = k5 + 1
dM:
	aj = m.Env.PyObject_Vectorcall(m, az, k3, k4, ai)
	a = m.M
	Fn2297(m, dm)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k6 {
		goto bm
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k7
	if k7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bm:
	k8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k8 {
		goto bn
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k9
	if k9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bn:
	la = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < la {
		goto bo
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lb
	if lb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bo:
	lc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lc {
		goto bp
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ld
	if ld != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bp:
	le = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < le {
		goto bq
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lf
	if lf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bq:
	if aj != 0 {
		goto ci
	}
	bj = 0
	lg = bj
	lh = bj
	li = bj
	lj = bj
	lk = bj
dL:
	fX = c
	fY = lg
	fZ = lh
	f0 = li
	f1 = n
	f2 = 90
	f3 = j
	f4 = i
	f5 = h
	f6 = g
	f7 = f
	f8 = lj
	f9 = lk
	goto av
dJ:
	fV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < kZ {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = kZ + 1
dN:
	k0 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < k0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = k0 + 1
dO:
	k1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k1 {
		goto br
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k2
	if k2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
br:
	dm = fW
	k3 = b + 80
	k4 = 1
	az = fV
	goto dK
au:
	o = c
	p = e
	q = b
	r = d
	s = aj
	t = n
	u = 97
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
cj:
	q8 = m.Env.PyObject_GetAttr(m, ac, ll)
	a = m.M
	F = q8
	goto ck
cl:
	ln = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ln {
		goto bs
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lo
	if lo != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bs:
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[24])))
	ad = Fn2308(m, ra)
	a = m.M
	if ad == 0 {
		goto bt
	}
	rb = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[54])))
	rc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if lq == 0 {
		goto dP
	}
	rd = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, ad, lp)
	a = m.M
	Q = rd
dQ:
	if Q != 0 {
		goto dR
	}
	lr = 0
	mf = c
	mg = e
	mh = ad
	mi = b
	mj = d
	mk = aj
	ml = lr
	mm = n
	mn = 97
	mo = j
	mp = i
	mq = h
	mr = g
	ms = f
	mt = F
	mu = lr
	goto bS
bt:
	lN = 0
	er = lN
	es = c
	et = e
	eu = b
	ev = d
	ew = aj
	ex = n
	ey = 97
	ez = j
	eA = i
	eB = h
	eC = g
	eD = f
	eE = F
	eF = lN
	goto bW
dP:
	re = m.Env.PyObject_GetAttr(m, ad, lp)
	a = m.M
	Q = re
	goto dQ
dR:
	ls = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ls {
		goto bu
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lt
	if lt != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bu:
	rf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rg = m.G12
	if rf == rg {
		goto dS
	}
	bk = Q
	gd = 0
	ly = b + 84
	lz = -2147483647
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	bl = Fn2309(m, bk, ly, lz)
	a = m.M
	Fn2297(m, gd)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lA {
		goto bv
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lB
	if lB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bv:
	if bl == 0 {
		goto bt
	}
	rh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ri = m.G12
	if rh == ri {
		goto dU
	}
	gg = 0
	lG = b + 84
	lH = -2147483646
	bm = F
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	lI = Fn2309(m, bm, lG, lH)
	a = m.M
	Fn2297(m, gg)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lJ {
		goto bw
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lK
	if lK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	lL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lL {
		goto bx
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lM
	if lM != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bx:
	if lI == 0 {
		goto au
	}
	dt = c
	du = lI
	dv = aj
	dw = n
	dx = j
	dy = i
	dz = h
	dA = g
	dB = f
	goto i
dS:
	gb = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lu {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = lu + 1
dW:
	lv = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < lv {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = lv + 1
dX:
	lw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lw {
		goto by
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lx
	if lx != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
by:
	bk = gb
	gd = gc
	ly = b + 80
	lz = 2
	goto dT
dU:
	ge = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lC {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = lC + 1
dY:
	lD = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = lD + 1
dZ:
	lE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lE {
		goto bz
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lF
	if lF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	gg = gf
	lG = b + 80
	lH = 3
	bm = ge
	goto dV
}
func Fn4799(m *base.Module, l0 int32) int32 {
	a := m.M
	var hw, k, hx, ch, hy, hz, hA, ci, cj, bh, bx, ck, cl, cm, cn, co int32
	var cp, by, hB, hC, hD, hE, bz, cq, bA, cr, hF, cs, bB, hG, ct, hH int32
	var cu, cv, cw, cx, cy, cz, cA, bC, v, aV, cB, cC, bD, hI, hJ, aC int32
	var bi, as, hK, hL, cD, cE, hM, cF, cG, bE, aW, hN, hO, bF, bj, bG int32
	var bH, bk, bl, bI, bm, bJ, bK, hP, hQ, cH, cI, bn, hR, bo, cJ, cK int32
	var hS, cL, cM, hT, aD, cN, hU, cO, hV, cP, hW, cQ, hX, cR, hY, cS int32
	var cT, cU, bL, hZ, h0, h1, cV, h2, h3, cW, aX, cX, cY, cZ, c0, h4 int32
	var h5, c1, h6, h7, h8, h9, bM, ia, ib, ic, id, bN, ie, ig, c2, ih int32
	var ii, K, bO, ij, ik, il, l, im, in, c3, aE, bP, c4, io, ip, iq int32
	var c5, c6, bQ, ir, is, it, G, c7, c8, bp, c9, aF, da, iu, iv, iw int32
	var db, dc, aG, dd, ix, iy, iz, de, df, dg, dh, bq, iA, iB, iC, s int32
	var br, di, dj, dk, T, dl, aH, dm, iD, iE, iF, dn, do, aI, dp, iG int32
	var iH, iI, dq, dr, aJ, ds, iJ, iK, iL, dt, du, aK, dv, iM, iN, iO int32
	var dw, dx, dy, dz, bR, iP, iQ, iR, H, dA, dB, bs, dC, aL, dD, iS int32
	var iT, iU, dE, dF, aM, dG, iV, iW, iX, dH, dI, dJ, dK, iY, iZ, I int32
	var i0, i1, i2, i3, dL, dM, dN, dO, dP, dQ, i4, i5, at, dR, i6, dS int32
	var aN, dT, i7, i8, i9, dU, dV, dW, dX, ja, jb, U, jc, dY, jd, dZ int32
	var je, jf, L, d0, d1, jg, jh, V, ji, d2, jj, d3, jk, jl, au, d4 int32
	var d5, W, d6, d7, d8, d9, ea, bS, jm, jn, X, jo, eb, jp, ec, jq int32
	var jr, av, ed, ee, Y, ef, eg, eh, ei, js, jt, Z, ju, ej, jv, ek int32
	var jw, jx, aw, el, em, aO, en, eo, ep, eq, bT, er, jy, jz, jA, es int32
	var et, jB, jC, aa, jD, eu, jE, ev, jF, jG, N, ew, ex, bU, jH, jI int32
	var ab, jJ, ey, jK, ez, jL, jM, ax, eA, eB, ac, eC, eD, eE, eF, eG int32
	var jN, jO, ad, jP, eH, jQ, eI, jR, jS, ay, eJ, eK, aP, eL, eM, eN int32
	var eO, eP, jT, jU, jV, eQ, eR, jW, jX, ae, jY, eS, jZ, eT, j0, j1 int32
	var O, eU, eV, eW, bV, j2, j3, af, j4, eX, j5, eY, j6, j7, az, eZ int32
	var e0, ag, e1, e2, e3, e4, j8, j9, ah, ka, e5, kb, e6, kc, kd, aA int32
	var e7, e8, ai, e9, fa, fb, fc, ke, kf, aj, kg, fd, kh, fe, ki, kj int32
	var aB, ff, fg, aQ, fh, fi, fj, fk, bt, fl, kk, kl, km, fm, fn, kn int32
	var ko, ak, kp, fo, kq, fp, kr, ks, al, fq, fr, kt, ku, aR, aS, fs int32
	var ft, fu, fv, fw, fx, kv, kw, kx, fy, fz, fA, t, aY, ky, kz, kA int32
	var fB, kB, kC, kD, fC, kE, kF, kG, fD, kH, kI, kJ, fE, fF, kK, kL int32
	var kM, fG, fH, fI, x, bu, kN, kO, kP, fJ, kQ, kR, kS, fK, kT, kU int32
	var kV, fL, fM, kW, kX, kY, fN, fO, fP, u, aZ, kZ, k0, k1, fQ, k2 int32
	var k3, k4, fR, k5, k6, k7, fS, k8, k9, la, fT, fU, lb, lc, ld, fV int32
	var fW, y, fX, bW, fY, le, lf, lg, bX, fZ, lh, li, lj, a0, lk, ll int32
	var lm, ln, am, lo, a1, f0, f1, lp, lq, lr, f2, f3, z, f4, bY, f5 int32
	var ls, lt, lu, bZ, f6, lv, lw, lx, a2, ly, lz, lA, lB, an, lC, a3 int32
	var f7, f8, lD, lE, lF, f9, ga, A, gb, b0, gc, lG, lH, lI, b1, gd int32
	var lJ, lK, lL, a4, lM, lN, lO, lP, ao, lQ, a5, ge, gf, lR, lS, lT int32
	var gg, gh, B, gi, b2, gj, lU, lV, lW, b3, gk, lX, lY, lZ, a6, l1 int32
	var l2, l3, l4, ap, l5, a7, gl, gm, l6, l7, l8, gn, gp, C, gq, b4 int32
	var gr, l9, ma, mb, b5, gs, mc, md, me, a8, mf, mg, mh, mi, aq, mj int32
	var a9, gt, gu, mk, ml, mm, gv, gw, D, gx, b6, gy, mn, mo, mp, b7 int32
	var gz, mq, mr, ms, ba, mt, mu, mv, mw, ar, mx, bb, gA, gB, my, mz int32
	var mA, gC, gD, w, gE, bv, gF, mB, mC, mD, gG, gH, mE, mF, mG, b8 int32
	var gI, mH, mI, mJ, bc, mK, mL, mM, mN, P, mO, mP, b9, gJ, bd, gK int32
	var gL, mQ, mR, mS, gM, gN, q, gO, J, mT, mU, mV, mW, gP, mX, mY int32
	var mZ, m0, ca, m1, m2, m3, m4, r, gQ, gR, m5, m6, m7, gS, gT, m8 int32
	var m9, na, gU, gV, nb, nc, nd, gW, gX, ne, nf, ng, gY, nh, ni, nj int32
	var be, nk, nl, nm, nn, Q, no, gZ, g0, g1, g2, g3, g4, g5, np, nq int32
	var nr, g6, g7, ns, nt, aT, g8, nu, nv, nw, g9, ha, aU, hb, nx, ny int32
	var nz, hc, hd, R, S, n, o, p, g, h, i, j, he, hf, b, c int32
	var d, hg, hh, bf, bg, E, F, hi, hj, hk, cb, cc, hl, hm, nA, nB int32
	var nC, cd, ce, hn, ho, hp, hq, e, f, nD, hr, nE, nF, cf, hs, bw int32
	var nG, ht, hu, nH, nI, nJ, nK, nL, nM, hv, cg int32
	var nN int64
	_, _, _, _, _, _, _, _, _ = hF, lo, lC, lQ, l5, mj, mx, mO, no
	hw = m.G0
	k = hw - 256
	m.G0 = k
	hx = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[55])))
	if ch == 0 {
		goto aL
	}
	if ch != l0 {
		goto aM
	}
	cg = 0
t:
	m.G0 = k + 256
	return cg
aL:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci + 1
aN:
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[55]))) = l0
	bh = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[56]))) = bh
	bx = 0
	if bh != 0 {
		goto aO
	}
	e = bx
	f = 1
a:
	nD = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[55])))
	if hr == 0 {
		goto aP
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[56])))
	if e^1|base.B2i32(nF == 0) != 0 {
		bw = hr
		goto aQ
	}
	cf = m.G1
	Fn4809(m, cf+20576, f, cf+1970)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[55])))
	if hs == 0 {
		goto g
	}
	bw = hs
aQ:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[55]))) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ht {
		goto g
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hu
	if hu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
g:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[55])))
	if nM != 0 {
		goto aR
	}
	hv = -1
aS:
	cg = hv
	goto t
aM:
	hy = m.G1
	hz = m.G6
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+119749)
	a = m.M
	cg = -1
	goto t
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ck {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ck + 1
aT:
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[57]))) = cm
	if cm == 0 {
		e = bx
		f = 1
		goto a
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[58]))) = co
	if co == 0 {
		e = bx
		f = 1
		goto a
	}
	cp = 0
	by = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[55])))
	hC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[57])))
	hD = m.Env.PyObject_SetAttrString(m, hB, by+95811, hC)
	a = m.M
	if !(cp <= hD) {
		e = cp
		f = 1
		goto a
	}
	hE = m.G7
	bz = *(*int32)(unsafe.Add(a, uint32(hE)))
	if bz&-65536 == 51314688 {
		goto aU
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(bz) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(bz)>>(uint(cq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bA + 20581
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bA + 54375
	cr = k + 48
	hF = m.Env.PyOS_snprintf(m, cr, int32(200), bA+72655, k+cq)
	a = m.M
	cs = 1
	bB = 0
	hG = m.Env.PyErr_WarnEx(m, bB, cr, cs)
	a = m.M
	if hG < bB {
		e = bB
		f = cs
		goto a
	}
aU:
	ct = 0
	hH = m.G1
	cu = m.Env.PyTuple_New(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[59]))) = cu
	if cu == 0 {
		e = ct
		f = 1
		goto a
	}
	cv = 0
	cw = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, cw+125320, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[60]))) = cx
	if cx == 0 {
		e = cv
		f = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyUnicode_FromStringAndSize(m, cz+125320, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[61]))) = cA
	if cA == 0 {
		e = cy
		f = 1
		goto a
	}
	bC = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bC, int32(2170))
	a = m.M
	if v == bC {
		e = bC
		f = 1
		goto a
	}
	aV = v + 16
	cB = 0
	cC = cB
	bD = cB
aV:
	hI = m.G1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+347888+bD))))
	aC = cC
	bi = hJ | 65280
	as = bD + 1
aW:
	if bi&1 == 0 {
		goto aX
	}
	hK = m.G1
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK+347888+as))))
	*(*uint8)(unsafe.Add(a, uint32(aV+aC))) = uint8(hL)
	cD = 1
	bk = aC + cD
	bl = as + cD
aY:
	if 2170 <= uint32(bk) {
		goto aZ
	}
	if bi&512 == 0 {
		cC = bk
		bD = bl
		goto aV
	}
	aC = bk
	bi = int32(uint32(bi) >> 1)
	as = bl
	goto aW
aZ:
	if bl != 1484 {
		goto a0
	}
	bI = 0
	bm = bI
	bJ = bI
	bK = bI
a1:
	hP = m.G1
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP+347408+bm))))
	cH = hQ & 127
	cI = 0
	bn = m.Env.PyUnicode_DecodeUTF8(m, aV+bJ, cH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bn
	if bn == cI {
		bo = bn
		goto u
	}
	if uint32(bK) < 21 {
		bo = bn
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(k)+48))
	bo = hR
u:
	if bo != 0 {
		goto a2
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	e = 0
	f = 1
	goto a
aX:
	cE = as + 2
	hM = m.G1
	cF = hM + 347888 + as
	cG = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	bE = cG & 255
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	if cG <= -1 {
		goto a3
	}
	bF = cE
	bj = aW
	bG = bE
v:
	bH = bj + 3
	if bH == 0 {
		goto a4
	}
	base.MemoryCopy(m, aV+aC, aV+(aC-(bG+bj))+-3, bH)
a4:
	bk = bH + aC
	bl = bF
	goto aY
a3:
	if !(base.I32_extend8_s(aW) < 0) {
		bF = cE
		bj = aW & 31
		bG = aW<<2&384 + bE
		goto v
	}
	hN = m.G1
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN+347888+as+2))))
	bF = as + 3
	bj = hO
	bG = aW<<7&16256 + bE
	goto v
w:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = hp
	f = hq
	goto a
a0:
	nA = m.G1
	nB = m.G6
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	m.Env.PyErr_SetString(m, nC, nA+71636)
	a = m.M
	cd = 1
	ce = 0
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		e = ce
		f = cd
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		e = ce
		f = cd
		goto a
	}
	hp = ce
	hq = cd
	goto w
a5:
	hT = m.G1
	aD = aV + cL
	cN = m.Env.PyBytes_FromStringAndSize(m, aD, int32(140))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[62]))) = cN
	if cN == 0 {
		goto i
	}
	hU = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, aD+140, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[63]))) = cO
	if cO == 0 {
		goto i
	}
	hV = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, aD+161, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[64]))) = cP
	if cP == 0 {
		goto i
	}
	hW = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, aD+182, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[65]))) = cQ
	if cQ == 0 {
		goto i
	}
	hX = m.G1
	cR = m.Env.PyBytes_FromStringAndSize(m, aD+204, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[66]))) = cR
	if cR == 0 {
		goto i
	}
	hY = m.G1
	cS = m.Env.PyBytes_FromStringAndSize(m, aD+304, int32(241))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[67]))) = cS
	if cS == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bL = 132
a6:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+991828+bL)))
	h1 = m.Env.PyObject_Hash(m, h0)
	a = m.M
	if h1 == -1 {
		goto k
	}
	cV = bL + 4
	if cV != 628 {
		bL = cV
		goto a6
	}
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		goto e
	}
	h3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = h3
	cW = 1
	aX = m.Env.PyTuple_Pack(m, cW, k)
	a = m.M
	if aX == 0 {
		goto a7
	}
	cX = m.G1
	cY = Fn4800(m, 0, cX+837424, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[68]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cZ {
		c1 = cY
		goto a8
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c0
	if c0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a9:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[68])))
	c1 = h5
a8:
	if c1 != 0 {
		goto y
	}
a7:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto y
	}
	e = cW
	f = 1
	goto a
a2:
	hS = m.G1
	*(*int32)(unsafe.Add(a, uint32(hS+991828+bm+132))) = bo
	cL = bJ + cH
	cM = bK + 1
	if cM != 118 {
		bm = bm + 4
		bJ = cL
		bK = cM
		goto a1
	}
	goto a5
i:
	cb = 1
	cc = 0
	hl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hl {
		e = cc
		f = cb
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hm
	if hm == 0 {
		hp = cc
		hq = cb
		goto w
	}
	e = cc
	f = cb
	goto a
e:
	hk = 1
	e = hk
	f = hk
	goto a
y:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto e
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[69])))
	if h9 == 0 {
		goto ba
	}
	bM = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[55])))
	ib = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[70])))
	ic = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[71])))
	id = m.Env.PyObject_SetAttr(m, ia, ib, ic)
	a = m.M
	if id < 0 {
		goto e
	}
ba:
	bN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bN == 0 {
		goto e
	}
	ie = m.G1
	ig = m.Env.PyDict_GetItemString(m, bN, ie+20581)
	a = m.M
	if ig != 0 {
		goto bb
	}
	c2 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[55])))
	ii = m.Env.PyDict_SetItemString(m, bN, c2+20581, ih)
	a = m.M
	if ii < 0 {
		goto e
	}
bb:
	K = m.G1
	bO = m.G16
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[75]))) = K + 992428
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[76]))) = K + 992324
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[77]))) = K + 992276
	ij = Fn4801(m)
	a = m.M
	if ij < 0 {
		goto e
	}
	ik = Fn4802(m)
	a = m.M
	if ik < 0 {
		goto e
	}
	il = Fn4803(m)
	a = m.M
	if il < 0 {
		goto e
	}
	l = 1
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[78])))
	c3 = 0
	aE = Fn4804(m, in, c3, c3)
	a = m.M
	if aE == 0 {
		e = l
		f = 3
		goto a
	}
	bP = 0
	c4 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[56])))
	ip = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[78])))
	iq = m.Env.PyDict_SetItem(m, io, ip, aE)
	a = m.M
	if bP <= iq {
		goto bc
	}
	n = aE
	o = 3
	p = bP
d:
	g = n
	h = o
	i = p
	j = 0
c:
	he = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < he {
		goto z
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hf
	if hf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if j == 0 {
		bf = h
		bg = i
		goto l
	}
	b = h
	c = i
	d = j
b:
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hg {
		bf = b
		bg = c
		goto l
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hh
	if hh != 0 {
		bf = b
		bg = c
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bf = b
	bg = c
l:
	if bg == 0 {
		e = l
		f = bf
		goto a
	}
	E = bf
	F = bg
h:
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		e = l
		f = E
		goto a
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hj
	if hj != 0 {
		e = l
		f = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = l
	f = E
	goto a
bc:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		goto A
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	bQ = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[81])))
	G = Fn4804(m, it, k+48, 2)
	a = m.M
	if G == 0 {
		e = l
		f = 4
		goto a
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[80])))
	bp = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[79])))
	aF = Fn4805(m, G, c9)
	a = m.M
	if aF == 0 {
		n = G
		o = bp
		p = bP
		goto d
	}
	da = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[56])))
	iw = m.Env.PyDict_SetItem(m, iv, c9, aF)
	a = m.M
	if iw < da {
		g = G
		h = bp
		i = da
		j = aF
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	aG = Fn4805(m, G, c8)
	a = m.M
	if aG == 0 {
		R = G
		S = bp
		goto f
	}
	dd = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[56])))
	iz = m.Env.PyDict_SetItem(m, iy, c8, aG)
	a = m.M
	if iz < dd {
		g = G
		h = bp
		i = dd
		j = aG
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < de {
		goto C
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = df
	if df != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto D
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	bq = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = iB
	nN = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = nN
	iC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[85])))
	s = Fn4804(m, iC, k+48, 4)
	a = m.M
	if s != 0 {
		goto bd
	}
	e = l
	f = 5
	goto a
f:
	n = R
	o = S
	p = 0
	goto d
bd:
	br = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[86])))
	dj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[84])))
	dk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[83])))
	T = 5
	dl = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[82])))
	aH = Fn4805(m, s, dl)
	a = m.M
	if aH == 0 {
		R = s
		S = T
		goto f
	}
	dm = 0
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[56])))
	iF = m.Env.PyDict_SetItem(m, iE, dl, aH)
	a = m.M
	if iF < dm {
		g = s
		h = T
		i = dm
		j = aH
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	aI = Fn4805(m, s, dk)
	a = m.M
	if aI == 0 {
		R = s
		S = T
		goto f
	}
	dp = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[56])))
	iI = m.Env.PyDict_SetItem(m, iH, dk, aI)
	a = m.M
	if iI < dp {
		g = s
		h = T
		i = dp
		j = aI
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
F:
	aJ = Fn4805(m, s, dj)
	a = m.M
	if aJ == 0 {
		R = s
		S = T
		goto f
	}
	ds = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[56])))
	iL = m.Env.PyDict_SetItem(m, iK, dj, aJ)
	a = m.M
	if iL < ds {
		g = s
		h = T
		i = ds
		j = aJ
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	aK = Fn4805(m, s, di)
	a = m.M
	if aK == 0 {
		R = s
		S = T
		goto f
	}
	dv = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[56])))
	iO = m.Env.PyDict_SetItem(m, iN, di, aK)
	a = m.M
	if iO < dv {
		g = s
		h = T
		i = dv
		j = aK
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto I
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bR = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[89])))
	H = Fn4804(m, iR, k+48, 2)
	a = m.M
	if H == 0 {
		e = l
		f = 7
		goto a
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[88])))
	bs = 7
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[87])))
	aL = Fn4805(m, H, dC)
	a = m.M
	if aL == 0 {
		R = H
		S = bs
		goto f
	}
	dD = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[56])))
	iU = m.Env.PyDict_SetItem(m, iT, dC, aL)
	a = m.M
	if iU < dD {
		g = H
		h = bs
		i = dD
		j = aL
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	aM = Fn4805(m, H, dB)
	a = m.M
	if aM == 0 {
		R = H
		S = bs
		goto f
	}
	dG = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[56])))
	iX = m.Env.PyDict_SetItem(m, iW, dB, aM)
	a = m.M
	if iX < dG {
		g = H
		h = bs
		i = dG
		j = aM
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dI
	if dI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto L
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[82])))
	I = Fn4806(m, iZ)
	a = m.M
	if I == 0 {
		e = l
		f = 9
		goto a
	}
	i0 = m.G18
	if I == i0 {
		goto M
	}
	i1 = m.G17
	if I == i1 {
		goto M
	}
	i2 = m.G5
	if I != i2 {
		goto be
	}
M:
	i3 = m.G18
	dN = base.B2i32(I == i3)
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto N
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if dN == 0 {
		goto j
	}
	dQ = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[91])))
	at = Fn4804(m, i5, k+48, 1)
	a = m.M
	if at != 0 {
		goto bg
	}
	e = 1
	f = 10
	goto a
be:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bf
	}
	n = I
	o = 9
	p = dL
	goto d
j:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[88])))
	U = Fn4806(m, jb)
	a = m.M
	if U != 0 {
		goto bh
	}
	e = l
	f = 13
	goto a
bg:
	dR = 10
	i6 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[90])))
	aN = Fn4805(m, at, dS)
	a = m.M
	if aN == 0 {
		R = at
		S = dR
		goto f
	}
	dT = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[56])))
	i9 = m.Env.PyDict_SetItem(m, i8, dS, aN)
	a = m.M
	if i9 < dT {
		g = at
		h = dR
		i = dT
		j = aN
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dU {
		goto O
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dV
	if dV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto j
bh:
	jc = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[92])))
	jd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if dZ == 0 {
		goto bi
	}
	je = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, U, dY)
	a = m.M
	L = je
bj:
	if L != 0 {
		goto bk
	}
	n = U
	o = 13
	p = 0
	goto d
bi:
	jf = m.Env.PyObject_GetAttr(m, U, dY)
	a = m.M
	L = jf
	goto bj
bk:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[88])))
	V = Fn4806(m, jh)
	a = m.M
	if V == 0 {
		b = 14
		c = 0
		d = L
		goto b
	}
	ji = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[93])))
	jj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if d3 == 0 {
		goto bl
	}
	jk = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, V, d2)
	a = m.M
	au = jk
bm:
	if au != 0 {
		goto bn
	}
	g = V
	h = 14
	i = 0
	j = L
	goto c
bl:
	jl = m.Env.PyObject_GetAttr(m, V, d2)
	a = m.M
	au = jl
	goto bm
bn:
	d4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d4 {
		goto Q
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d5
	if d5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	W = Fn4807(m, L, au)
	a = m.M
	if W == 0 {
		b = 14
		c = au
		d = L
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto R
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d8 {
		goto S
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d9
	if d9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	ea = 0
	bS = 15
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[88])))
	X = Fn4806(m, jn)
	a = m.M
	if X == 0 {
		g = W
		h = bS
		i = 0
		j = ea
		goto c
	}
	jo = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[94])))
	jp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if ec == 0 {
		goto bo
	}
	jq = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, X, eb)
	a = m.M
	av = jq
bp:
	if av == 0 {
		g = W
		h = bS
		i = X
		j = ea
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	Y = Fn4807(m, W, av)
	a = m.M
	if Y != 0 {
		goto bq
	}
	g = W
	h = bS
	i = 0
	j = av
	goto c
bo:
	jr = m.Env.PyObject_GetAttr(m, X, eb)
	a = m.M
	av = jr
	goto bp
bq:
	ef = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ef {
		goto U
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eg
	if eg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
V:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[88])))
	Z = Fn4806(m, jt)
	a = m.M
	if Z == 0 {
		E = 16
		F = Y
		goto h
	}
	ju = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[95])))
	jv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ek == 0 {
		goto br
	}
	jw = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, Z, ej)
	a = m.M
	aw = jw
bs:
	if aw != 0 {
		goto bt
	}
	b = 16
	c = Y
	d = Z
	goto b
br:
	jx = m.Env.PyObject_GetAttr(m, Z, ej)
	a = m.M
	aw = jx
	goto bs
bt:
	el = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < el {
		goto W
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = em
	if em != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	aO = Fn4807(m, Y, aw)
	a = m.M
	if aO == 0 {
		n = aw
		o = 16
		p = Y
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < en {
		goto X
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eo
	if eo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto Y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Y:
	bT = 0
	er = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[56])))
	jz = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[96])))
	jA = m.Env.PyDict_SetItem(m, jy, jz, aO)
	a = m.M
	if !(bT <= jA) {
		b = 12
		c = bT
		d = aO
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto Z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[88])))
	aa = Fn4806(m, jC)
	a = m.M
	if aa == 0 {
		e = l
		f = 21
		goto a
	}
	jD = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[92])))
	jE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if ev == 0 {
		goto bu
	}
	jF = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, aa, eu)
	a = m.M
	N = jF
bv:
	if N != 0 {
		goto bw
	}
	b = 21
	c = bT
	d = aa
	goto b
bu:
	jG = m.Env.PyObject_GetAttr(m, aa, eu)
	a = m.M
	N = jG
	goto bv
bw:
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ew {
		goto aa
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ex
	if ex != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	bU = 22
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[88])))
	ab = Fn4806(m, jI)
	a = m.M
	if ab == 0 {
		R = N
		S = bU
		goto f
	}
	jJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[93])))
	jK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if ez == 0 {
		goto bx
	}
	jL = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, ab, ey)
	a = m.M
	ax = jL
by:
	if ax != 0 {
		goto bz
	}
	g = N
	h = bU
	i = 0
	j = ab
	goto c
bx:
	jM = m.Env.PyObject_GetAttr(m, ab, ey)
	a = m.M
	ax = jM
	goto by
bz:
	eA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eA {
		goto ab
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eB
	if eB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	ac = Fn4807(m, N, ax)
	a = m.M
	if ac == 0 {
		n = N
		o = bU
		p = ax
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eC {
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eD
	if eD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	eE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eE {
		goto ad
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eF
	if eF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ad:
	eG = 23
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[88])))
	ad = Fn4806(m, jO)
	a = m.M
	if ad == 0 {
		b = eG
		c = 0
		d = ac
		goto b
	}
	jP = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[94])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if eI == 0 {
		goto bA
	}
	jR = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, ad, eH)
	a = m.M
	ay = jR
bB:
	if ay == 0 {
		b = eG
		c = ad
		d = ac
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eJ {
		goto ae
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eK
	if eK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	aP = Fn4807(m, ac, ay)
	a = m.M
	if aP != 0 {
		goto bC
	}
	g = ay
	h = 23
	i = 0
	j = ac
	goto c
bA:
	jS = m.Env.PyObject_GetAttr(m, ad, eH)
	a = m.M
	ay = jS
	goto bB
bC:
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto ag
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ag:
	eP = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[56])))
	jU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[97])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, aP)
	a = m.M
	if !(0 <= jV) {
		E = 20
		F = aP
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ah:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[88])))
	ae = Fn4806(m, jX)
	a = m.M
	if ae == 0 {
		e = l
		f = 28
		goto a
	}
	jY = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[98])))
	jZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if eT == 0 {
		goto bD
	}
	j0 = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, ae, eS)
	a = m.M
	O = j0
bE:
	if O != 0 {
		goto bF
	}
	E = 28
	F = ae
	goto h
bD:
	j1 = m.Env.PyObject_GetAttr(m, ae, eS)
	a = m.M
	O = j1
	goto bE
bF:
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto ai
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	eW = 0
	bV = 28
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[88])))
	af = Fn4806(m, j3)
	a = m.M
	if af == 0 {
		g = O
		h = bV
		i = 0
		j = eW
		goto c
	}
	j4 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[99])))
	j5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eY == 0 {
		goto bG
	}
	j6 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, af, eX)
	a = m.M
	az = j6
bH:
	if az == 0 {
		g = O
		h = bV
		i = af
		j = eW
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eZ {
		goto aj
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e0
	if e0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	ag = Fn4807(m, O, az)
	a = m.M
	if ag != 0 {
		goto bI
	}
	g = O
	h = bV
	i = 0
	j = az
	goto c
bG:
	j7 = m.Env.PyObject_GetAttr(m, af, eX)
	a = m.M
	az = j7
	goto bH
bI:
	e1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e1 {
		goto ak
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e2
	if e2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	e3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e3 {
		goto al
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e4
	if e4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[88])))
	ah = Fn4806(m, j9)
	a = m.M
	if ah == 0 {
		E = 28
		F = ag
		goto h
	}
	ka = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[100])))
	kb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if e6 == 0 {
		goto bJ
	}
	kc = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, ah, e5)
	a = m.M
	aA = kc
bK:
	if aA != 0 {
		goto bL
	}
	b = 28
	c = ag
	d = ah
	goto b
bJ:
	kd = m.Env.PyObject_GetAttr(m, ah, e5)
	a = m.M
	aA = kd
	goto bK
bL:
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	ai = Fn4807(m, ag, aA)
	a = m.M
	if ai == 0 {
		n = aA
		o = 28
		p = ag
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e9 {
		goto an
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fa
	if fa != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	fb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ao:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[88])))
	aj = Fn4806(m, kf)
	a = m.M
	if aj == 0 {
		b = 28
		c = 0
		d = ai
		goto b
	}
	kg = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[101])))
	kh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fe == 0 {
		goto bM
	}
	ki = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aj, fd)
	a = m.M
	aB = ki
bN:
	if aB != 0 {
		goto bO
	}
	g = aj
	h = 28
	i = 0
	j = ai
	goto c
bM:
	kj = m.Env.PyObject_GetAttr(m, aj, fd)
	a = m.M
	aB = kj
	goto bN
bO:
	ff = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	aQ = Fn4807(m, ai, aB)
	a = m.M
	if aQ == 0 {
		b = 28
		c = aB
		d = ai
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	fj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ar:
	bt = 0
	fl = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[56])))
	kl = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[102])))
	km = m.Env.PyDict_SetItem(m, kk, kl, aQ)
	a = m.M
	if !(bt <= km) {
		g = aQ
		h = 27
		i = 0
		j = bt
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fm {
		goto as
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fn
	if fn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[88])))
	ak = Fn4806(m, ko)
	a = m.M
	if ak == 0 {
		e = l
		f = 31
		goto a
	}
	kp = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[87])))
	kq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fp == 0 {
		goto bP
	}
	kr = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ak, fo)
	a = m.M
	al = kr
bQ:
	if al != 0 {
		goto bR
	}
	g = ak
	h = 31
	i = 0
	j = bt
	goto c
bP:
	ks = m.Env.PyObject_GetAttr(m, ak, fo)
	a = m.M
	al = ks
	goto bQ
bR:
	fq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fq {
		goto at
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fr
	if fr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[102])))
	aR = Fn4806(m, ku)
	a = m.M
	if aR == 0 {
		E = 31
		F = al
		goto h
	}
	aS = Fn4807(m, al, aR)
	a = m.M
	if aS == 0 {
		g = aR
		h = 31
		i = al
		j = bt
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto au
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	fu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
av:
	fw = 0
	fx = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[56])))
	kw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[103])))
	kx = m.Env.PyDict_SetItem(m, kv, kw, aS)
	a = m.M
	if !(fw <= kx) {
		b = 31
		c = fw
		d = aS
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fy {
		goto aw
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fz
	if fz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	fA = 0
	t = m.Env.PySet_New(m, fA)
	a = m.M
	if t == 0 {
		e = l
		f = 33
		goto a
	}
	aY = 33
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[104])))
	kA = m.Env.PySet_Add(m, t, kz)
	a = m.M
	if kA < 0 {
		b = aY
		c = fA
		d = t
		goto b
	}
	fB = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[105])))
	kD = m.Env.PySet_Add(m, t, kC)
	a = m.M
	if kD < fB {
		b = aY
		c = fB
		d = t
		goto b
	}
	fC = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[106])))
	kG = m.Env.PySet_Add(m, t, kF)
	a = m.M
	if kG < fC {
		b = aY
		c = fC
		d = t
		goto b
	}
	fD = 0
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[107])))
	kJ = m.Env.PySet_Add(m, t, kI)
	a = m.M
	if kJ < fD {
		b = aY
		c = fD
		d = t
		goto b
	}
	fE = 0
	fF = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[56])))
	kL = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[108])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, t)
	a = m.M
	if kM < fE {
		b = aY
		c = fE
		d = t
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fG {
		goto ax
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fH
	if fH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	fI = 0
	x = m.Env.PySet_New(m, fI)
	a = m.M
	if x == 0 {
		e = l
		f = 34
		goto a
	}
	bu = 34
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[109])))
	kP = m.Env.PySet_Add(m, x, kO)
	a = m.M
	if kP < 0 {
		b = bu
		c = fI
		d = x
		goto b
	}
	fJ = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[110])))
	kS = m.Env.PySet_Add(m, x, kR)
	a = m.M
	if kS < fJ {
		b = bu
		c = fJ
		d = x
		goto b
	}
	fK = 0
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[111])))
	kV = m.Env.PySet_Add(m, x, kU)
	a = m.M
	if kV < fK {
		b = bu
		c = fK
		d = x
		goto b
	}
	fL = 0
	fM = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[56])))
	kX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[112])))
	kY = m.Env.PyDict_SetItem(m, kW, kX, x)
	a = m.M
	if kY < fL {
		b = bu
		c = fL
		d = x
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto ay
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	fP = 0
	u = m.Env.PySet_New(m, fP)
	a = m.M
	if u == 0 {
		e = l
		f = 35
		goto a
	}
	aZ = 35
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[113])))
	k1 = m.Env.PySet_Add(m, u, k0)
	a = m.M
	if k1 < 0 {
		b = aZ
		c = fP
		d = u
		goto b
	}
	fQ = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[114])))
	k4 = m.Env.PySet_Add(m, u, k3)
	a = m.M
	if k4 < fQ {
		b = aZ
		c = fQ
		d = u
		goto b
	}
	fR = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[115])))
	k7 = m.Env.PySet_Add(m, u, k6)
	a = m.M
	if k7 < fR {
		b = aZ
		c = fR
		d = u
		goto b
	}
	fS = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[116])))
	la = m.Env.PySet_Add(m, u, k9)
	a = m.M
	if la < fS {
		b = aZ
		c = fS
		d = u
		goto b
	}
	fT = 0
	fU = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[56])))
	lc = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[117])))
	ld = m.Env.PyDict_SetItem(m, lb, lc, u)
	a = m.M
	if ld < fT {
		b = aZ
		c = fT
		d = u
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto az
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		e = l
		f = 38
		goto a
	}
	fX = 0
	bW = 38
	fY = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[118])))
	lf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[103])))
	lg = m.Env.PyDict_SetItem(m, y, le, lf)
	a = m.M
	if lg < fX {
		b = bW
		c = fX
		d = y
		goto b
	}
	bX = 0
	fZ = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[119])))
	li = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[120])))
	lj = m.Env.PyDict_SetItem(m, y, lh, li)
	a = m.M
	if lj < bX {
		b = bW
		c = bX
		d = y
		goto b
	}
	a0 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[121])))
	ll = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[122])))
	lm = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	ln = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	am = Fn4808(m, a0+837296, lk, ll, lm, ln)
	a = m.M
	if am == 0 {
		b = bW
		c = bX
		d = y
		goto b
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1 + 1
	if a1 == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	f0 = 0
	f1 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[56])))
	lq = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[121])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, am)
	a = m.M
	if !(f0 <= lr) {
		n = am
		o = 38
		p = f0
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f2 {
		goto aA
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f3
	if f3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		e = l
		f = 44
		goto a
	}
	f4 = 0
	bY = 44
	f5 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[118])))
	lt = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[103])))
	lu = m.Env.PyDict_SetItem(m, z, ls, lt)
	a = m.M
	if lu < f4 {
		n = z
		o = bY
		p = f4
		goto d
	}
	bZ = 0
	f6 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[119])))
	lw = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[124])))
	lx = m.Env.PyDict_SetItem(m, z, lv, lw)
	a = m.M
	if lx < bZ {
		n = z
		o = bY
		p = bZ
		goto d
	}
	a2 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[125])))
	lz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[122])))
	lA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[56])))
	lB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[126])))
	an = Fn4808(m, a2+837312, ly, lz, lA, lB)
	a = m.M
	if an == 0 {
		n = z
		o = bY
		p = bZ
		goto d
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = z
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3 + 1
	if a3 == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	f7 = 0
	f8 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[56])))
	lE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[125])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, an)
	a = m.M
	if !(f7 <= lF) {
		b = 44
		c = f7
		d = an
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f9 {
		goto aB
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ga
	if ga != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aB:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		e = l
		f = 50
		goto a
	}
	gb = 0
	b0 = 50
	gc = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[118])))
	lH = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[103])))
	lI = m.Env.PyDict_SetItem(m, A, lG, lH)
	a = m.M
	if lI < gb {
		b = b0
		c = gb
		d = A
		goto b
	}
	b1 = 0
	gd = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[119])))
	lK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[127])))
	lL = m.Env.PyDict_SetItem(m, A, lJ, lK)
	a = m.M
	if lL < b1 {
		b = b0
		c = b1
		d = A
		goto b
	}
	a4 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[128])))
	lN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[122])))
	lO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[56])))
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[129])))
	ao = Fn4808(m, a4+837328, lM, lN, lO, lP)
	a = m.M
	if ao == 0 {
		b = b0
		c = b1
		d = A
		goto b
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = A
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
	if a5 == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	ge = 0
	gf = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[56])))
	lS = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[128])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, ao)
	a = m.M
	if !(ge <= lT) {
		n = ao
		o = 50
		p = ge
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gg {
		goto aC
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	if gh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		e = l
		f = 56
		goto a
	}
	gi = 0
	b2 = 56
	gj = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[118])))
	lV = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[87])))
	lW = m.Env.PyDict_SetItem(m, B, lU, lV)
	a = m.M
	if lW < gi {
		n = B
		o = b2
		p = gi
		goto d
	}
	b3 = 0
	gk = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[119])))
	lY = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[130])))
	lZ = m.Env.PyDict_SetItem(m, B, lX, lY)
	a = m.M
	if lZ < b3 {
		n = B
		o = b2
		p = b3
		goto d
	}
	a6 = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[131])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[122])))
	l3 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[56])))
	l4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[132])))
	ap = Fn4808(m, a6+837344, l1, l2, l3, l4)
	a = m.M
	if ap == 0 {
		n = B
		o = b2
		p = b3
		goto d
	}
	l5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = B
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
	if a7 == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	gl = 0
	gm = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[56])))
	l7 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[131])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, ap)
	a = m.M
	if !(gl <= l8) {
		b = 56
		c = gl
		d = ap
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gn {
		goto aD
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gp
	if gp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		e = l
		f = 79
		goto a
	}
	gq = 0
	b4 = 79
	gr = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[118])))
	ma = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[87])))
	mb = m.Env.PyDict_SetItem(m, C, l9, ma)
	a = m.M
	if mb < gq {
		b = b4
		c = gq
		d = C
		goto b
	}
	b5 = 0
	gs = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[119])))
	md = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[133])))
	me = m.Env.PyDict_SetItem(m, C, mc, md)
	a = m.M
	if me < b5 {
		b = b4
		c = b5
		d = C
		goto b
	}
	a8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[134])))
	mg = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[122])))
	mh = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[56])))
	mi = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[135])))
	aq = Fn4808(m, a8+837360, mf, mg, mh, mi)
	a = m.M
	if aq == 0 {
		b = b4
		c = b5
		d = C
		goto b
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
	if a9 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	gt = 0
	gu = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[56])))
	ml = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[134])))
	mm = m.Env.PyDict_SetItem(m, mk, ml, aq)
	a = m.M
	if !(gt <= mm) {
		n = aq
		o = 79
		p = gt
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gv {
		goto aE
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gw
	if gw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		e = l
		f = 85
		goto a
	}
	gx = 0
	b6 = 85
	gy = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[136])))
	mo = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[137])))
	mp = m.Env.PyDict_SetItem(m, D, mn, mo)
	a = m.M
	if mp < gx {
		n = D
		o = b6
		p = gx
		goto d
	}
	b7 = 0
	gz = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[119])))
	mr = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[138])))
	ms = m.Env.PyDict_SetItem(m, D, mq, mr)
	a = m.M
	if ms < b7 {
		n = D
		o = b6
		p = b7
		goto d
	}
	ba = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[139])))
	mu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[122])))
	mv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56])))
	mw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[140])))
	ar = Fn4808(m, ba+837376, mt, mu, mv, mw)
	a = m.M
	if ar == 0 {
		n = D
		o = b6
		p = b7
		goto d
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = D
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
	if bb == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	gA = 0
	gB = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[56])))
	mz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[139])))
	mA = m.Env.PyDict_SetItem(m, my, mz, ar)
	a = m.M
	if !(gA <= mA) {
		b = 85
		c = gA
		d = ar
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gC {
		goto aF
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gD
	if gD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		e = l
		f = 92
		goto a
	}
	gE = 0
	bv = 92
	gF = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[141])))
	mC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[83])))
	mD = m.Env.PyDict_SetItem(m, w, mB, mC)
	a = m.M
	if mD < gE {
		b = bv
		c = gE
		d = w
		goto b
	}
	gG = 0
	gH = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[142])))
	mF = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[143])))
	mG = m.Env.PyDict_SetItem(m, w, mE, mF)
	a = m.M
	if mG < gG {
		b = bv
		c = gG
		d = w
		goto b
	}
	b8 = 0
	gI = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[119])))
	mI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[83])))
	mJ = m.Env.PyDict_SetItem(m, w, mH, mI)
	a = m.M
	if mJ < b8 {
		b = bv
		c = b8
		d = w
		goto b
	}
	bc = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[144])))
	mL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[122])))
	mM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[56])))
	mN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[145])))
	P = Fn4808(m, bc+837392, mK, mL, mM, mN)
	a = m.M
	if P == 0 {
		b = bv
		c = b8
		d = w
		goto b
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mP = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = b9
	gJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gJ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = w
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd + 1
	if bd == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	gK = 0
	gL = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[56])))
	mR = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[144])))
	mS = m.Env.PyDict_SetItem(m, mQ, mR, P)
	a = m.M
	if !(gK <= mS) {
		n = P
		o = 92
		p = gK
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gM {
		goto aG
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gN
	if gN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		e = l
		f = 123
		goto a
	}
	gO = 0
	J = 123
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[147])))
	mV = m.G5
	mW = m.Env.PyDict_SetItem(m, q, mU, mV)
	a = m.M
	if mW < gO {
		n = q
		o = J
		p = gO
		goto d
	}
	gP = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[148])))
	mZ = m.G5
	m0 = m.Env.PyDict_SetItem(m, q, mY, mZ)
	a = m.M
	if m0 < gP {
		n = q
		o = J
		p = gP
		goto d
	}
	ca = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[142])))
	m3 = m.G18
	m4 = m.Env.PyDict_SetItem(m, q, m2, m3)
	a = m.M
	if m4 < ca {
		n = q
		o = J
		p = ca
		goto d
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		n = q
		o = J
		p = ca
		goto d
	}
	gQ = 0
	gR = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[149])))
	m6 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[83])))
	m7 = m.Env.PyDict_SetItem(m, r, m5, m6)
	a = m.M
	if m7 < gQ {
		g = q
		h = J
		i = gQ
		j = r
		goto c
	}
	gS = 0
	gT = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[147])))
	m9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[150])))
	na = m.Env.PyDict_SetItem(m, r, m8, m9)
	a = m.M
	if na < gS {
		g = q
		h = J
		i = gS
		j = r
		goto c
	}
	gU = 0
	gV = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[148])))
	nc = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[151])))
	nd = m.Env.PyDict_SetItem(m, r, nb, nc)
	a = m.M
	if nd < gU {
		g = q
		h = J
		i = gU
		j = r
		goto c
	}
	gW = 0
	gX = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[142])))
	nf = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[143])))
	ng = m.Env.PyDict_SetItem(m, r, ne, nf)
	a = m.M
	if ng < gW {
		g = q
		h = J
		i = gW
		j = r
		goto c
	}
	gY = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[119])))
	ni = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[152])))
	nj = m.Env.PyDict_SetItem(m, r, nh, ni)
	a = m.M
	if !(0 <= nj) {
		g = q
		h = J
		i = 0
		j = r
		goto c
	}
	be = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[153])))
	nl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[122])))
	nm = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[56])))
	nn = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[154])))
	Q = Fn4808(m, be+837408, nk, nl, nm, nn)
	a = m.M
	if Q == 0 {
		g = q
		h = J
		i = 0
		j = r
		goto c
	}
	no = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = q
	gZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = r
	g0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = g0 + 1
bU:
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto aH
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		goto aI
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	g5 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[56])))
	nq = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[153])))
	nr = m.Env.PyDict_SetItem(m, np, nq, Q)
	a = m.M
	if !(0 <= nr) {
		E = 123
		F = Q
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g6 {
		goto aJ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g7
	if g7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[153])))
	aT = Fn4806(m, nt)
	a = m.M
	if aT == 0 {
		e = l
		f = 156
		goto a
	}
	g8 = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[56])))
	nv = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[155])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, aT)
	a = m.M
	if !(0 <= nw) {
		E = 156
		F = aT
		goto h
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g9 {
		goto aK
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ha
	if ha != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		goto e
	}
	hb = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[56])))
	ny = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[156])))
	nz = m.Env.PyDict_SetItem(m, nx, ny, aU)
	a = m.M
	if !(0 <= nz) {
		E = 1
		F = aU
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hc {
		goto g
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hd
	if hd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto g
aP:
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		goto g
	}
	nI = m.G1
	nJ = m.G3
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	m.Env.PyErr_SetString(m, nK, nI+20576)
	a = m.M
	goto g
aR:
	hv = 0
	goto aS
}
func Fn6052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, in, b, cu, bh, cv, by, cw, bz, cx, bA, cy, io, ip, bB, cz int32
	var bC, cA, bD, cB, bi, iq, ir, is, it, iu, cC, cD, bE, bF, iv, bG int32
	var bH, aE, aF, iw, ix, iy, iz, cE, n, l, cF, cG, d, cH, iA, bI int32
	var iB, aN, cI, cJ, iC, iD, iE, cK, O, iF, cL, iG, cM, iH, iI, P int32
	var cN, cO, iJ, iK, bJ, bK, cP, cQ, cR, cS, cT, aO, aG, cU, E, cV int32
	var cW, cX, cY, aP, bL, iL, iM, iN, iO, cZ, c0, c1, c2, c3, c4, iP int32
	var bM, iQ, aQ, c5, c6, iR, iS, iT, c7, Q, iU, c8, iV, c9, iW, iX int32
	var R, da, db, dc, iY, iZ, bN, bO, dd, de, df, dg, dh, aR, aH, di int32
	var F, dj, dk, dl, dm, i0, i1, i2, i3, dn, do, dp, dq, dr, ds, i4 int32
	var bP, i5, aS, dt, du, i6, i7, i8, dv, S, i9, dw, ja, dx, jb, jc int32
	var T, dy, dz, dA, jd, je, bQ, bR, dB, dC, dD, dE, dF, aT, aI, dG int32
	var dH, dI, dJ, dK, dL, dM, jf, dN, jg, bS, jh, aU, dO, dP, ji, jj int32
	var jk, dQ, U, jl, dR, jm, dS, jn, jo, q, dT, dU, dV, dW, jp, jq int32
	var aV, jr, js, o, dX, dY, dZ, d0, d1, d2, bT, d3, d4, jt, ju, jv int32
	var jw, d5, d6, jx, bU, d7, d8, d9, ea, eb, jy, ec, jz, ed, ee, c int32
	var e, am, ab, jA, bV, an, jB, ef, bW, eg, bX, eh, jC, aW, aX, aY int32
	var jD, ei, jE, ej, jF, jG, w, ek, jH, jI, r, el, bY, em, en, eo int32
	var jJ, ep, jK, jL, aZ, a0, eq, er, bZ, b0, es, et, bj, ac, bk, ao int32
	var eu, ev, ew, ex, ey, b1, jM, b2, ez, ad, G, jN, eA, jO, jP, jQ int32
	var jR, jS, eB, b3, eC, b4, b5, eD, eE, b6, eF, jT, a1, eG, jU, b7 int32
	var eH, eI, bl, eJ, eK, jV, jW, f, eL, jX, b8, jY, a2, eM, eN, jZ int32
	var j0, j1, j2, j3, eO, eP, j4, j5, eQ, eR, eS, eT, V, j6, eU, j7 int32
	var eV, j8, j9, W, ka, eW, eX, kb, kc, b9, ca, eY, eZ, e0, e1, e2 int32
	var aJ, a3, e3, H, e4, e5, e6, e7, kd, ke, kf, kg, kh, e8, ki, e9 int32
	var fa, fb, fc, kj, kk, fd, fe, ff, fg, kl, km, kn, fh, ae, ko, kp int32
	var cb, cc, fi, fj, fk, fl, fm, cd, a4, fn, I, fo, fp, kq, kr, ks int32
	var kt, ku, fq, kv, fr, fs, ft, fu, kw, kx, ky, fv, fw, fx, fy, kz int32
	var kA, kB, af, kC, fz, kD, fA, kE, kF, X, kG, fB, fC, kH, kI, ce int32
	var cf, fD, fE, fF, fG, fH, cg, a5, fI, J, fJ, fK, kJ, fL, kK, kL int32
	var kM, kN, fM, kO, fN, fO, fP, kP, kQ, kR, aK, fQ, kS, fR, fS, fT int32
	var kT, kU, fU, fV, fW, fX, kV, kW, kX, ag, kY, fY, kZ, fZ, k0, k1 int32
	var Y, k2, f0, f1, k3, k4, ch, ci, f2, f3, f4, f5, f6, cj, a6, f7 int32
	var K, f8, f9, k5, k6, k7, k8, k9, ga, la, gb, gc, gd, ge, lb, lc int32
	var ld, gf, gg, gh, gi, le, lf, lg, ah, lh, gj, li, gk, lj, lk, Z int32
	var ll, gl, gm, lm, ln, ck, cl, gn, gp, gq, gr, gs, cm, a7, gt, L int32
	var gu, gv, lo, lp, lq, lr, ls, gw, lt, gx, gy, gz, gA, lu, gB, lv int32
	var gC, lw, lx, aL, ly, lz, lA, gD, gE, gF, gG, gH, gI, lB, lC, lD int32
	var ai, lE, gJ, lF, gK, lG, lH, ap, lI, gL, gM, gN, gO, lJ, gP, gQ int32
	var gR, lK, lL, gS, gT, gU, gV, lM, lN, lO, aM, gW, lP, gX, gY, gZ int32
	var lQ, lR, g0, g1, g2, g3, lS, lT, lU, aj, lV, g4, lW, g5, lX, lY int32
	var aa, lZ, g6, g7, l4, l5, cn, co, g8, g9, ha, hb, cp, hc, a8, hd int32
	var N, he, hf, l6, l7, l8, l9, ma, hg, hh, mb, hi, hj, hk, hl, mc int32
	var md, me, hm, hn, ho, hp, mf, hq, mg, hr, mh, mi, x, mj, mk, ml int32
	var mm, mn, hs, ht, mo, hu, hv, hw, bm, mp, mq, hx, hy, hz, hA, mr int32
	var ms, hB, hC, hD, hE, cq, cr, mt, hF, cs, hG, hH, hI, hJ, hK, hL int32
	var aq, ar, as, at, au, av, ak, hM, hN, aw, ax, ay, az, aA, aB, hO int32
	var hP, hQ, hR, y, z, A, B, C, D, hS, hT, hU, hV, hW, a9, ba int32
	var bb, bc, bd, be, hX, hY, hZ, g, h, i, j, k, h0, s, t, u int32
	var v, p, h1, h2, bn, bo, bp, bq, h3, h4, al, aC, aD, h5, h6, h7 int32
	var h8, br, h9, ia, bs, ib, ic, bt, id, ie, bf, bu, mu, mv, mw, bv int32
	var ig, ih, bw, ii, ij, bx, ik, il, im, bg int32
	var mx, my int64
	_, _ = is, mw
	ct = 0
	in = m.G0
	b = in - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cu = m.G1
	mx = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = my
	if l3 == ct {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto g
	}
	if bh == 0 {
		goto E
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto bg
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 61773
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 27635
	iq = m.G15
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, bi+124861, b)
	a = m.M
h:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bw == 0 {
		goto n
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ii {
		goto n
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ij
	if ij != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bx == 0 {
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ik {
		goto o
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = il
	if il != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
o:
	im = m.G1
	Fn5700(m, im+61722, 1183, im+3818)
	a = m.M
	bg = 0
i:
	m.G0 = b + 96
	return bg
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bv == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ig {
		goto h
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ih
	if ih != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 61773
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 27635
	mu = m.G15
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_Format(m, mv, bu+124861, b+32)
	a = m.M
	goto g
bj:
	bf = aF + 2
	goto d
bk:
	bf = aF + 3
	goto d
bl:
	bf = l2 + bF
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cF + 1
bm:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cG + 1
bn:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cH = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[159])))
	bI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[160])))
	iB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bI, iB)
	a = m.M
	if aN == 0 {
		goto bo
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cI {
		O = aN
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI + 1
	O = aN
H:
	iF = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[161])))
	iG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if cM == 0 {
		goto bp
	}
	iH = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, O, cL)
	a = m.M
	P = iH
bq:
	if P != 0 {
		goto br
	}
	hU = O
	hV = 0
	hW = 1196
bs:
	a9 = hU
	ba = l
	bb = hV
	bc = n
	bd = 0
	be = hW
I:
	hX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hX {
		g = ba
		h = bb
		i = bc
		j = bd
		k = be
		goto a
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hY
	if hY != 0 {
		g = ba
		h = bb
		i = bc
		j = bd
		k = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	g = ba
	h = bb
	i = bc
	j = bd
	k = be
a:
	h0 = m.G1
	Fn5700(m, h0+61722, k, h0+3818)
	a = m.M
	s = 0
	t = g
	u = h
	v = i
	p = j
b:
	if p == 0 {
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h1 {
		goto p
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h2
	if h2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if u == 0 {
		al = s
		aC = t
		aD = v
		goto k
	}
	bn = s
	bo = t
	bp = u
	bq = v
bt:
	h3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < h3 {
		al = bn
		aC = bo
		aD = bq
		goto k
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h4
	if h4 != 0 {
		al = bn
		aC = bo
		aD = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	al = bn
	aC = bo
	aD = bq
k:
	h5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h5 {
		goto J
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h6
	if h6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	h7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h7 {
		goto K
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h8
	if h8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == 0 {
		goto q
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h9 {
		goto q
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ia
	if ia != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		goto r
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ib {
		goto r
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ic
	if ic != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt == 0 {
		bg = al
		goto i
	}
	id = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < id {
		bg = al
		goto i
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ie
	if ie != 0 {
		bg = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	bg = al
	goto i
L:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bH = l2
		goto bu
	}
	bE = b + 80 + l2<<2
	bF = 0
bv:
	iv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if iv == 0 {
		goto bl
	}
	bG = bF + 1
	if cD^bG != 3 {
		bE = bE + 4
		bF = bG
		goto bv
	}
	bH = l2 + bG
bu:
	if uint32(l2) < 3 {
		goto j
	}
	aE = b + 80 + bH<<2
	aF = bH
bw:
	iw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if iw == 0 {
		bf = aF
		goto d
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if ix != 0 {
		goto bx
	}
	bf = aF + 1
	goto d
bg:
	it = m.G1
	iu = Fn5903(m, l3, cv, b+64, b+80, l2, bh, it+61773)
	a = m.M
	if iu < 0 {
		goto g
	}
	goto L
E:
	if l2 != 3 {
		goto bi
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cz + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cA + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cB {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cB + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	goto j
F:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cy + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	io = m.G1
	ip = Fn5903(m, l3, cv, b+64, b+80, l2, bh, io+61773)
	a = m.M
	if ip < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto L
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cx {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cx + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	goto F
bh:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cw {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cw + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	goto G
bx:
	iy = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if iy == 0 {
		goto bj
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if iz == 0 {
		goto bk
	}
	cE = aF + 4
	if cE != 3 {
		aE = aE + 16
		aF = cE
		goto bw
	}
	goto j
s:
	hZ = 0
	g = l
	h = hZ
	i = n
	j = hZ
	k = 1196
	goto a
bo:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bE
	}
	iC = m.G22
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, cJ, iD)
	a = m.M
	if iE == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cK = Fn5703(m, bI)
	a = m.M
	if cK == 0 {
		goto s
	}
	O = cK
	goto H
bp:
	iI = m.Env.PyObject_GetAttr(m, O, cL)
	a = m.M
	P = iI
	goto bq
br:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	iJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iK = m.G12
	if iJ == iK {
		goto bF
	}
	cT = b + 68
	aO = P
	aG = 0
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	E = Fn5687(m, aO, cT, cU)
	a = m.M
	if aG == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	cX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	aP = 0
	bL = 1196
	if E != 0 {
		goto bH
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
bF:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cP + 1
bI:
	cQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cQ + 1
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	cT = b + 64
	aO = bJ
	aG = bK
	cU = 2
	goto bG
bH:
	iL = m.G18
	if E == iL {
		goto P
	}
	iM = m.G17
	if E == iM {
		goto P
	}
	iN = m.G5
	if E != iN {
		goto bK
	}
P:
	iO = m.G18
	c1 = base.B2i32(E == iO)
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if c1 != 0 {
		goto R
	}
	c4 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[159])))
	bM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[160])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bM, iQ)
	a = m.M
	if aQ == 0 {
		goto bM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c5 {
		Q = aQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c5 + 1
	Q = aQ
S:
	iU = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[162])))
	iV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if c9 == 0 {
		goto bN
	}
	iW = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, Q, c8)
	a = m.M
	R = iW
bO:
	if R != 0 {
		goto bP
	}
	da = 0
	hG = l
	hH = da
	hI = n
	hJ = da
	hK = 1196
	hL = Q
bQ:
	aq = 0
	ar = hG
	as = hH
	at = hI
	au = hJ
	av = hK
	ak = hL
e:
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	if aq == 0 {
		g = ar
		h = as
		i = at
		j = au
		k = av
		goto a
	}
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
l:
	hO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hO {
		g = ax
		h = ay
		i = az
		j = aA
		k = aB
		goto a
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hP
	if hP != 0 {
		g = ax
		h = ay
		i = az
		j = aA
		k = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	g = ax
	h = ay
	i = az
	j = aA
	k = aB
	goto a
c:
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		g = z
		h = A
		i = B
		j = C
		k = D
		goto a
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hT
	if hT != 0 {
		g = z
		h = A
		i = B
		j = C
		k = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
	h = A
	i = B
	j = C
	k = D
	goto a
U:
	y = hQ
	z = l
	A = 0
	B = n
	C = hR
	D = 1196
	goto c
bK:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if c0 < cZ {
		hQ = E
		hR = cZ
		goto U
	}
	c1 = c0
	goto bL
u:
	g = l
	h = cs
	i = n
	j = 0
	k = 1199
	goto a
bR:
	jf = m.G5
	if n != jf {
		goto bS
	}
	c = l
	e = 0
bT:
	am = b + 68
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bV = jA
bU:
	an = *(*int32)(unsafe.Add(a, uint32(bV)))
	if an == 0 {
		goto bV
	}
	jB = m.G5
	if an != jB {
		goto bW
	}
bV:
	ef = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if ef != 0 {
		bV = ef
		goto bU
	}
	bW = 0
	aW = bW
	aX = bW
	aY = bW
bX:
	jD = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[163])))
	jE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if ej == 0 {
		goto bY
	}
	jF = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, d, ei)
	a = m.M
	w = jF
bZ:
	if w == 0 {
		goto V
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ek + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	r = m.Env.PyObject_VectorcallMethod(m, jI, b+64, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < el {
		goto v
	}
	bY = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		en = bY
		goto b1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < em {
		goto v
	}
	en = em
b1:
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if r == 0 {
		goto V
	}
	jJ = m.G5
	if r == jJ {
		goto b2
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ep + 1
b3:
	jK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jL = m.G12
	if jK == jL {
		goto b4
	}
	bj = -2147483646
	ac = 0
	bk = am
	ao = r
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	eu = Fn5687(m, ao, bk, bj)
	a = m.M
	if ac == 0 {
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ev {
		goto x
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ew
	if ew != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if eu != 0 {
		goto b5
	}
	cq = r
	cr = 1216
X:
	Fn6015(m, ab, aX, aW, aY)
	a = m.M
	mt = m.G5
	g = c
	h = e
	i = mt
	j = cq
	k = cr
	goto a
R:
	ds = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[159])))
	bP = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[165])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, i4, bP, i5)
	a = m.M
	if aS == 0 {
		goto b6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dt {
		S = aS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dt + 1
	S = aS
Y:
	i9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[166])))
	ja = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if dx == 0 {
		goto b7
	}
	jb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, S, dw)
	a = m.M
	T = jb
b8:
	if T != 0 {
		goto b9
	}
	dy = 0
	aw = S
	ax = l
	ay = dy
	az = n
	aA = dy
	aB = 1199
	goto l
bM:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto Z
	}
	iR = m.G22
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, c6, iS)
	a = m.M
	if iT != 0 {
		goto ca
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
Z:
	c7 = Fn5703(m, bM)
	a = m.M
	if c7 != 0 {
		Q = c7
		goto S
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bN:
	iX = m.Env.PyObject_GetAttr(m, Q, c8)
	a = m.M
	R = iX
	goto bO
bP:
	db = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < db {
		goto aa
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dc
	if dc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	iY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iZ = m.G12
	if iY == iZ {
		goto cb
	}
	dh = b + 68
	aR = R
	aH = 0
	di = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	F = Fn5687(m, aR, dh, di)
	a = m.M
	if aH == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	dl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	if F == 0 {
		goto s
	}
	i0 = m.G18
	if F == i0 {
		goto ac
	}
	i1 = m.G17
	if F == i1 {
		goto ac
	}
	i2 = m.G5
	if F != i2 {
		goto cd
	}
ac:
	i3 = m.G18
	dp = base.B2i32(F == i3)
ce:
	dq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dq {
		goto ad
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dr
	if dr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	if dp == 0 {
		goto bR
	}
	goto R
cb:
	bN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dd {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dd + 1
cf:
	de = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < de {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = de + 1
cg:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	dh = b + 64
	aR = bN
	aH = bO
	di = 2
	goto cc
cd:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if do < dn {
		hQ = F
		hR = dn
		goto U
	}
	dp = do
	goto ce
b6:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ch
	}
	i6 = m.G22
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, du, i7)
	a = m.M
	if i8 == 0 {
		cs = aP
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dv = Fn5703(m, bP)
	a = m.M
	if dv == 0 {
		cs = aP
		goto u
	}
	S = dv
	goto Y
b7:
	jc = m.Env.PyObject_GetAttr(m, S, dw)
	a = m.M
	T = jc
	goto b8
b9:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	jd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	je = m.G12
	if jd == je {
		goto ci
	}
	dF = b + 68
	aT = T
	aI = 0
	dG = -2147483648
cj:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	dI = Fn5687(m, aT, dF, dG)
	a = m.M
	if aI == dH {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	if dI != 0 {
		al = dI
		aC = l
		aD = n
		goto k
	}
	cs = 0
	goto u
ci:
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dB + 1
ck:
	dC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dC {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dC + 1
cl:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	dF = b + 64
	aT = bQ
	aI = bR
	dG = 1
	goto cj
A:
	hF = 0
	g = l
	h = hF
	i = n
	j = hF
	k = 1201
	goto a
B:
	j6 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[167])))
	j7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if eV == 0 {
		goto cm
	}
	j8 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, V, eU)
	a = m.M
	W = j8
cn:
	ka = m.G5
	if W != 0 {
		goto co
	}
	a9 = V
	ba = c
	bb = e
	bc = ka
	bd = f
	be = 1218
	goto I
cp:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eP + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eQ = 0
	eR = m.Env.PyObject_VectorcallMethod(m, j5, b+64, int32(-2147483645), eQ)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto ai
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if eR != 0 {
		bn = eR
		bo = l
		bp = o
		bq = n
		goto bt
	}
	g = l
	h = o
	i = n
	j = eQ
	k = 1240
	goto a
bS:
	dN = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[159])))
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[160])))
	jh = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bS, jh)
	a = m.M
	if aU == 0 {
		goto cr
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dO {
		U = aU
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO + 1
	U = aU
aj:
	jl = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[169])))
	jm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dS == 0 {
		goto cs
	}
	jn = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, U, dR)
	a = m.M
	q = jn
ct:
	if q != 0 {
		goto cu
	}
	hU = U
	hV = 0
	hW = 1201
	goto bs
cr:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cv
	}
	ji = m.G22
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dP, jj)
	a = m.M
	if jk == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dQ = Fn5703(m, bS)
	a = m.M
	if dQ == 0 {
		goto A
	}
	U = dQ
	goto aj
cs:
	jo = m.Env.PyObject_GetAttr(m, U, dR)
	a = m.M
	q = jo
	goto ct
cu:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dV + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dW
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[170])))
	aV = Fn5687(m, jq, b+68, -2147483647)
	a = m.M
	if aV == 0 {
		aq = q
		ar = l
		as = 0
		at = n
		au = dW
		av = 1201
		ak = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	o = m.Env.PyObject_VectorcallMethod(m, js, b+64, int32(-2147483646), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dZ {
		goto am
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d0
	if d0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if o == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		d4 = bT
		goto cx
	}
	d3 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	d4 = d3
cx:
	jt = m.G18
	if o == jt {
		goto ao
	}
	ju = m.G17
	if o == ju {
		goto ao
	}
	jv = m.G5
	if o != jv {
		goto cy
	}
ao:
	jw = m.G18
	bU = d4
	d7 = base.B2i32(o != jw)
cz:
	if 1073741823 < bU {
		goto ap
	}
	d8 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	if d7 != 0 {
		goto cp
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d9 + 1
cA:
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	jy = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ec {
		goto cB
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = ec + 1
cB:
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto ar
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	c = o
	e = o
	goto bT
cy:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if !(d5 <= d6) {
		y = o
		z = l
		A = o
		B = n
		C = d5
		D = 1201
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(o)))
	bU = jx
	d7 = base.B2i32(d6 == 0)
	goto cz
bW:
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eg + 1
cC:
	bX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eh {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eh + 1
cD:
	jC = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	aW = an
	aX = bX
	aY = jC
	goto bX
bY:
	jG = m.Env.PyObject_GetAttr(m, d, ei)
	a = m.M
	w = jG
	goto bZ
as:
	eL = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[159])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[160])))
	jY = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, b8, jY)
	a = m.M
	if a2 == 0 {
		goto cE
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eM {
		V = a2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eM + 1
	V = a2
	goto B
b2:
	Fn5650(m, aX)
	a = m.M
	Fn5650(m, aW)
	a = m.M
	Fn5650(m, aY)
	a = m.M
	jW = m.G5
	f = jW
	goto as
b5:
	Fn6015(m, ab, aX, aW, aY)
	a = m.M
	jV = m.G5
	s = eu
	t = c
	u = e
	v = jV
	p = r
	goto b
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	jM = m.G15
	b2 = 0
	ez = 1211
	if b1 == b2 {
		cq = b2
		cr = ez
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(jM)))
	if ad != G {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = 0
	bl = b1
cG:
	eJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eJ {
		goto C
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eK
	if eK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	Fn6015(m, ab, aX, aW, aY)
	a = m.M
	f = 0
	goto as
b4:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eq {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eq + 1
cH:
	er = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = er + 1
cI:
	bZ = 3
	b0 = b + 64
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		bj = bZ
		ac = a0
		bk = b0
		ao = aZ
		goto w
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		bj = bZ
		ac = a0
		bk = b0
		ao = aZ
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bj = bZ
	ac = a0
	bk = b0
	ao = aZ
	goto w
cF:
	jN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jN)+84))
	if eA&67108864 == 0 {
		goto cJ
	}
	jO = Fn6010(m, ad, G)
	a = m.M
	b7 = jO
at:
	if b7 == 0 {
		cq = b2
		cr = ez
		goto X
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = eI
	if eH == eI {
		goto C
	}
	bl = eH
	goto cG
cJ:
	jP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto m
	}
	if -1 < eA {
		goto m
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jR&1073741824 == 0 {
		goto m
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if jS&64 == 0 {
		goto m
	}
	eB = 1
	if ad == G {
		a1 = eB
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if b3 == 0 {
		goto cK
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if 1 <= eC {
		goto cL
	}
	eG = 0
cM:
	b7 = eG
	goto at
m:
	jU = m.Env.PyErr_GivenExceptionMatches(m, ad, G)
	a = m.M
	b7 = jU
	goto at
f:
	eG = a1
	goto cM
cK:
	b6 = ad
cN:
	if b6 == 0 {
		goto cO
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eF != G {
		b6 = eF
		goto cN
	}
	a1 = eB
	goto f
cL:
	b4 = b3 + 16
	b5 = eC + -1
cP:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	eE = base.B2i32(eD == G)
	if eD == G {
		a1 = eE
		goto f
	}
	if b5 != 0 {
		b4 = b4 + 4
		b5 = b5 + -1
		goto cP
	}
	a1 = eE
	goto f
cO:
	jT = m.G24
	a1 = base.B2i32(G == jT)
	goto f
cE:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto au
	}
	jZ = m.G22
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.G5
	j2 = m.Env.PyErr_GivenExceptionMatches(m, eN, j0)
	a = m.M
	if j2 != 0 {
		goto cQ
	}
	g = c
	h = e
	i = j1
	j = f
	k = 1218
	goto a
au:
	j3 = m.G5
	eO = Fn5703(m, b8)
	a = m.M
	if eO != 0 {
		V = eO
		goto B
	}
	g = c
	h = e
	i = j3
	j = f
	k = 1218
	goto a
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cm:
	j9 = m.Env.PyObject_GetAttr(m, V, eU)
	a = m.M
	W = j9
	goto cn
co:
	eW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	kb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kc = m.G12
	if kb == kc {
		goto cR
	}
	e2 = -2147483647
	aJ = 0
	a3 = W
	e3 = am
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	H = Fn5687(m, a3, e3, e2)
	a = m.M
	if aJ == 0 {
		goto D
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto D
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	kd = m.G5
	if H != 0 {
		goto cT
	}
	g = c
	h = e
	i = kd
	j = f
	k = 1218
	goto a
cR:
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eY {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eY + 1
cU:
	eZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eZ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eZ + 1
cV:
	e0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e0 {
		goto ax
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e1
	if e1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ax:
	e2 = 2
	aJ = ca
	a3 = b9
	e3 = b + 64
	goto cS
cT:
	ke = m.G18
	if H == ke {
		goto ay
	}
	kf = m.G17
	if H == kf {
		goto ay
	}
	kg = m.G5
	if H != kg {
		goto cW
	}
ay:
	kh = m.G18
	e9 = base.B2i32(H == kh)
cX:
	fa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if e9 == 0 {
		goto cY
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fc + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fd = m.Env.PyObject_VectorcallMethod(m, kk, b+64, int32(-2147483646), int32(0))
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto aA
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ff
	if ff != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	fg = m.G5
	if fd != 0 {
		s = fd
		t = c
		u = e
		v = fg
		p = f
		goto b
	}
	g = c
	h = e
	i = fg
	j = f
	k = 1219
	goto a
cW:
	e8 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ki = m.G5
	if 0 <= e8 {
		e9 = e8
		goto cX
	}
	y = H
	z = c
	A = e
	B = ki
	C = f
	D = 1218
	goto c
cY:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[172])))
	kn = m.G5
	fh = 1220
	ae = Fn5681(m, km)
	a = m.M
	if ae == 0 {
		g = c
		h = e
		i = kn
		j = f
		k = fh
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kp = m.G12
	if ko == kp {
		goto c0
	}
	fm = -2147483647
	cd = 0
	a4 = ae
	fn = am
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	I = Fn5687(m, a4, fn, fm)
	a = m.M
	Fn5650(m, cd)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aB:
	kq = m.G5
	if I == 0 {
		g = c
		h = e
		i = kq
		j = f
		k = fh
		goto a
	}
	kr = m.G18
	if I == kr {
		goto aC
	}
	ks = m.G17
	if I == ks {
		goto aC
	}
	kt = m.G5
	if I != kt {
		goto c2
	}
aC:
	ku = m.G18
	fr = base.B2i32(I == ku)
c3:
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	if fr == 0 {
		goto c4
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fu + 1
c5:
	kw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fv = m.Env.PyObject_VectorcallMethod(m, ky, b+64, int32(-2147483645), int32(0))
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto aE
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	fy = m.G5
	if fv != 0 {
		s = fv
		t = c
		u = e
		v = fy
		p = f
		goto b
	}
	g = c
	h = e
	i = fy
	j = f
	k = 1221
	goto a
c0:
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fi {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fi + 1
c6:
	fj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fj {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fj + 1
c7:
	fk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	fm = 2
	cd = cc
	a4 = cb
	fn = b + 64
	goto c1
c2:
	fq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	kv = m.G5
	if 0 <= fq {
		fr = fq
		goto c3
	}
	y = I
	z = c
	A = e
	B = kv
	C = f
	D = 1220
	goto c
c4:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[174])))
	kB = m.G5
	af = Fn5681(m, kA)
	a = m.M
	if af == 0 {
		g = c
		h = e
		i = kB
		j = f
		k = 1222
		goto a
	}
	kC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[175])))
	kD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fA == 0 {
		goto c8
	}
	kE = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, af, fz)
	a = m.M
	X = kE
c9:
	kG = m.G5
	if X != 0 {
		goto da
	}
	hG = c
	hH = e
	hI = kG
	hJ = f
	hK = 1222
	hL = af
	goto bQ
c8:
	kF = m.Env.PyObject_GetAttr(m, af, fz)
	a = m.M
	X = kF
	goto c9
da:
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto aG
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aG:
	kH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kI = m.G12
	if kH == kI {
		goto db
	}
	fH = -2147483647
	cg = 0
	a5 = X
	fI = am
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	J = Fn5687(m, a5, fI, fH)
	a = m.M
	Fn5650(m, cg)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fJ {
		goto aH
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	if fK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aH:
	kJ = m.G5
	fL = 1222
	if J == 0 {
		g = c
		h = e
		i = kJ
		j = f
		k = fL
		goto a
	}
	kK = m.G18
	if J == kK {
		goto aI
	}
	kL = m.G17
	if J == kL {
		goto aI
	}
	kM = m.G5
	if J != kM {
		goto dd
	}
aI:
	kN = m.G18
	fN = base.B2i32(J == kN)
de:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aJ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	if fN == 0 {
		goto aK
	}
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[176])))
	kR = m.G5
	aK = Fn5681(m, kQ)
	a = m.M
	if aK == 0 {
		g = c
		h = e
		i = kR
		j = f
		k = fL
		goto a
	}
	fQ = m.Env.PyObject_IsSubclass(m, c, aK)
	a = m.M
	kS = m.G5
	if fQ != -1 {
		goto df
	}
	y = aK
	z = c
	A = e
	B = kS
	C = f
	D = 1222
	goto c
db:
	ce = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fD {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fD + 1
dg:
	fE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fE {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fE + 1
dh:
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aL:
	fH = 2
	cg = cf
	a5 = ce
	fI = b + 64
	goto dc
dd:
	fM = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	kO = m.G5
	if 0 <= fM {
		fN = fM
		goto de
	}
	y = J
	z = c
	A = e
	B = kO
	C = f
	D = 1222
	goto c
aK:
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[177])))
	kX = m.G5
	ag = Fn5681(m, kW)
	a = m.M
	if ag != 0 {
		goto di
	}
	g = c
	h = e
	i = kX
	j = f
	k = 1226
	goto a
df:
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto aM
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aM:
	if fQ == 0 {
		goto aK
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fT + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fU = m.Env.PyObject_VectorcallMethod(m, kU, b+64, int32(-2147483646), int32(0))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto aN
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	fX = m.G5
	if fU != 0 {
		s = fU
		t = c
		u = e
		v = fX
		p = f
		goto b
	}
	g = c
	h = e
	i = fX
	j = f
	k = 1225
	goto a
di:
	kY = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[179])))
	kZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fZ == 0 {
		goto dk
	}
	k0 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, ag, fY)
	a = m.M
	Y = k0
dl:
	k2 = m.G5
	if Y != 0 {
		goto dm
	}
	aw = ag
	ax = c
	ay = e
	az = k2
	aA = f
	aB = 1226
	goto l
dk:
	k1 = m.Env.PyObject_GetAttr(m, ag, fY)
	a = m.M
	Y = k1
	goto dl
dm:
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	k3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k4 = m.G12
	if k3 == k4 {
		goto dn
	}
	f6 = -2147483647
	cj = 0
	a6 = Y
	f7 = am
do:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	K = Fn5687(m, a6, f7, f6)
	a = m.M
	Fn5650(m, cj)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f8 {
		goto aP
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9
	if f9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aP:
	k5 = m.G5
	if K != 0 {
		goto dp
	}
	g = c
	h = e
	i = k5
	j = f
	k = 1226
	goto a
dn:
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f2 + 1
dq:
	f3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = f3 + 1
dr:
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f4 {
		goto aQ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f5
	if f5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aQ:
	f6 = 2
	cj = ci
	a6 = ch
	f7 = b + 64
	goto do
dp:
	k6 = m.G18
	if K == k6 {
		goto aR
	}
	k7 = m.G17
	if K == k7 {
		goto aR
	}
	k8 = m.G5
	if K != k8 {
		goto ds
	}
aR:
	k9 = m.G18
	gb = base.B2i32(K == k9)
dt:
	gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gc {
		goto aS
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gd
	if gd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	if gb == 0 {
		goto du
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ge + 1
dv:
	lb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gf = m.Env.PyObject_VectorcallMethod(m, ld, b+64, int32(-2147483645), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	gi = m.G5
	if gf != 0 {
		s = gf
		t = c
		u = e
		v = gi
		p = f
		goto b
	}
	g = c
	h = e
	i = gi
	j = f
	k = 1227
	goto a
ds:
	ga = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	la = m.G5
	if 0 <= ga {
		gb = ga
		goto dt
	}
	y = K
	z = c
	A = e
	B = la
	C = f
	D = 1226
	goto c
du:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[160])))
	lg = m.G5
	ah = Fn5681(m, lf)
	a = m.M
	if ah == 0 {
		g = c
		h = e
		i = lg
		j = f
		k = 1228
		goto a
	}
	lh = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[181])))
	li = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if gk == 0 {
		goto dw
	}
	lj = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, ah, gj)
	a = m.M
	Z = lj
dx:
	ll = m.G5
	if Z != 0 {
		goto dy
	}
	a9 = ah
	ba = c
	bb = e
	bc = ll
	bd = f
	be = 1228
	goto I
dw:
	lk = m.Env.PyObject_GetAttr(m, ah, gj)
	a = m.M
	Z = lk
	goto dx
dy:
	gl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	lm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ln = m.G12
	if lm == ln {
		goto dz
	}
	gs = -2147483647
	cm = 0
	a7 = Z
	gt = am
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	L = Fn5687(m, a7, gt, gs)
	a = m.M
	Fn5650(m, cm)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gu {
		goto aV
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gv
	if gv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aV:
	lo = m.G5
	if L != 0 {
		goto dB
	}
	g = c
	h = e
	i = lo
	j = f
	k = 1228
	goto a
dz:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gn {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gn + 1
dC:
	gp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gp {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gp + 1
dD:
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gq {
		goto aW
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	gs = 2
	cm = cl
	a7 = ck
	gt = b + 64
	goto dA
dB:
	lp = m.G18
	if L == lp {
		goto aX
	}
	lq = m.G17
	if L == lq {
		goto aX
	}
	lr = m.G5
	if L != lr {
		goto dE
	}
aX:
	ls = m.G18
	gx = base.B2i32(L == ls)
dF:
	gy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gy {
		goto aY
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gz
	if gz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	if gx == 0 {
		goto dG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gA {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gA + 1
dH:
	lu = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[182])))
	lv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gC == 0 {
		goto dI
	}
	lw = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	aL = lw
dJ:
	ly = m.G5
	if aL != 0 {
		goto dK
	}
	aw = d
	ax = c
	ay = e
	az = ly
	aA = f
	aB = 1229
	goto l
dE:
	gw = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	lt = m.G5
	if 0 <= gw {
		gx = gw
		goto dF
	}
	y = L
	z = c
	A = e
	B = lt
	C = f
	D = 1228
	goto c
dG:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[183])))
	lD = m.G5
	ai = Fn5681(m, lC)
	a = m.M
	if ai != 0 {
		goto dL
	}
	g = c
	h = e
	i = lD
	j = f
	k = 1230
	goto a
dI:
	lx = m.Env.PyObject_GetAttr(m, c, gB)
	a = m.M
	aL = lx
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gD = m.Env.PyObject_VectorcallMethod(m, lA, b+64, int32(-2147483646), int32(0))
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gE {
		goto aZ
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gF
	if gF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	gG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gG {
		goto a0
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gH
	if gH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a0:
	gI = m.G5
	if gD != 0 {
		s = gD
		t = c
		u = e
		v = gI
		p = f
		goto b
	}
	g = c
	h = e
	i = gI
	j = f
	k = 1229
	goto a
dL:
	lE = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[185])))
	lF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if gK == 0 {
		goto dM
	}
	lG = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, ai, gJ)
	a = m.M
	ap = lG
dN:
	lI = m.G5
	if ap != 0 {
		goto dO
	}
	y = ai
	z = c
	A = e
	B = lI
	C = f
	D = 1230
	goto c
dM:
	lH = m.Env.PyObject_GetAttr(m, ai, gJ)
	a = m.M
	ap = lH
	goto dN
dO:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto a1
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	gN = m.Env.PyObject_IsInstance(m, c, ap)
	a = m.M
	gO = 0
	lJ = m.G5
	if gN == -1 {
		aq = gO
		ar = c
		as = e
		at = lJ
		au = f
		av = 1230
		ak = ap
		goto e
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a2:
	if gN == 0 {
		goto dP
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gR + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gS = m.Env.PyObject_VectorcallMethod(m, lL, b+64, int32(-2147483646), int32(0))
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto a3
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	gV = m.G5
	if gS != 0 {
		s = gS
		t = c
		u = e
		v = gV
		p = f
		goto b
	}
	g = c
	h = e
	i = gV
	j = f
	k = 1231
	goto a
dP:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[187])))
	lO = m.G5
	aM = Fn5681(m, lN)
	a = m.M
	if aM == 0 {
		g = c
		h = e
		i = lO
		j = f
		k = 1232
		goto a
	}
	gW = m.Env.PyObject_IsInstance(m, c, aM)
	a = m.M
	lP = m.G5
	if gW == -1 {
		aq = gO
		ar = c
		as = e
		at = lP
		au = f
		av = 1232
		ak = aM
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gX {
		goto a4
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gY
	if gY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	if gW == 0 {
		goto dR
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gZ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g0 = m.Env.PyObject_VectorcallMethod(m, lR, b+64, int32(-2147483646), int32(0))
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	g3 = m.G5
	if g0 != 0 {
		s = g0
		t = c
		u = e
		v = g3
		p = f
		goto b
	}
	g = c
	h = e
	i = g3
	j = f
	k = 1233
	goto a
dR:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[189])))
	lU = m.G5
	aj = Fn5681(m, lT)
	a = m.M
	if aj == 0 {
		g = c
		h = e
		i = lU
		j = f
		k = 1236
		goto a
	}
	lV = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[190])))
	lW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if g5 == 0 {
		goto dT
	}
	lX = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, aj, g4)
	a = m.M
	aa = lX
dU:
	lZ = m.G5
	if aa != 0 {
		goto dV
	}
	aw = aj
	ax = c
	ay = e
	az = lZ
	aA = f
	aB = 1236
	goto l
dT:
	lY = m.Env.PyObject_GetAttr(m, aj, g4)
	a = m.M
	aa = lY
	goto dU
dV:
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	l4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l5 = m.G12
	if l4 == l5 {
		goto dW
	}
	cp = 0
	hc = -2147483647
	a8 = aa
	hd = am
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	N = Fn5687(m, a8, hd, hc)
	a = m.M
	Fn5650(m, cp)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < he {
		goto a7
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hf
	if hf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a7:
	l6 = m.G5
	if N != 0 {
		goto dY
	}
	g = c
	h = e
	i = l6
	j = f
	k = 1236
	goto a
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g8 + 1
dZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g9 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g9 + 1
d0:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ha {
		goto a8
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb
	if hb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a8:
	cp = co
	hc = 2
	a8 = cn
	hd = b + 64
	goto dX
dY:
	l7 = m.G18
	if N == l7 {
		goto a9
	}
	l8 = m.G17
	if N == l8 {
		goto a9
	}
	l9 = m.G5
	if N != l9 {
		goto d1
	}
a9:
	ma = m.G18
	hi = base.B2i32(N == ma)
d2:
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hj {
		goto ba
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hk
	if hk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ba:
	if hi == 0 {
		goto d3
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hl {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hl + 1
d4:
	mc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hm = m.Env.PyObject_VectorcallMethod(m, me, b+64, int32(-2147483645), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hn {
		goto bb
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	if ho != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	hp = m.G5
	if hm != 0 {
		s = hm
		t = c
		u = e
		v = hp
		p = f
		goto b
	}
	g = c
	h = e
	i = hp
	j = f
	k = 1237
	goto a
d1:
	hg = 0
	hh = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	mb = m.G5
	if hg <= hh {
		hi = hh
		goto d2
	}
	aq = hg
	ar = c
	as = e
	at = mb
	au = f
	av = 1236
	ak = N
	goto e
d3:
	mf = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[192])))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hr == 0 {
		goto d5
	}
	mh = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, d, hq)
	a = m.M
	x = mh
d6:
	mj = m.G5
	if x != 0 {
		goto d7
	}
	g = c
	h = e
	i = mj
	j = f
	k = 1242
	goto a
d5:
	mi = m.Env.PyObject_GetAttr(m, d, hq)
	a = m.M
	x = mi
	goto d6
d7:
	mk = m.G18
	if x == mk {
		goto bc
	}
	ml = m.G17
	if x == ml {
		goto bc
	}
	mm = m.G5
	if x != mm {
		goto d8
	}
bc:
	mn = m.G18
	hu = base.B2i32(x == mn)
d9:
	hv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hv {
		goto bd
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hw
	if hw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bd:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if hu == 0 {
		goto ea
	}
	if 1073741823 < bm {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hx = m.Env.PyObject_VectorcallMethod(m, mq, b+64, int32(-2147483646), int32(0))
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto be
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
be:
	hA = m.G5
	if hx != 0 {
		s = hx
		t = c
		u = e
		v = hA
		p = f
		goto b
	}
	g = c
	h = e
	i = hA
	j = f
	k = 1243
	goto a
d8:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	mo = m.G5
	if hs <= ht {
		hu = ht
		goto d9
	}
	aq = hs
	ar = c
	as = e
	at = mo
	au = f
	av = 1242
	ak = x
	goto e
ea:
	if 1073741823 < bm {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hB = m.Env.PyObject_VectorcallMethod(m, ms, b+64, int32(-2147483646), int32(0))
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hC {
		goto bf
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hD
	if hD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	hE = m.G5
	if hB != 0 {
		s = hB
		t = c
		u = e
		v = hE
		p = f
		goto b
	}
	g = c
	h = e
	i = hE
	j = f
	k = 1244
	goto a
}
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h8, b, cZ, h9, bt, c0, b9, c1, ca, c2, ia, ib, cb, c3, cc, c4 int32
	var bu, ic, id, ie, ig, ih, c5, cd, ce, c6, ii, c7, c8, cf, am, an int32
	var ij, ik, il, im, c9, Y, c, e, da, in, cg, io, aI, db, dc, ip int32
	var iq, ir, dd, ch, de, Z, is, df, it, dg, iu, iv, s, dh, di, dj int32
	var dk, iw, ix, bv, ci, dl, dm, dn, do, aJ, dp, ao, dq, N, dr, ds int32
	var dt, du, E, dv, iy, dw, iz, dx, iA, iB, i, cj, ck, dy, iC, O int32
	var dz, iD, iE, F, dA, dB, dC, dD, dE, dF, iF, dG, dH, aa, iG, dI int32
	var dJ, iH, iI, dK, dL, dM, d, dN, iJ, dO, dP, ab, dQ, dR, dS, bw int32
	var iK, ac, dT, iL, bx, by, dU, dV, dW, dX, ap, aK, dY, dZ, d0, G int32
	var d1, d2, d3, d4, d5, d6, d7, aL, aM, iM, cl, ad, iN, d8, cm, d9 int32
	var cn, ea, iO, bz, j, k, eb, iP, ec, ed, iQ, co, iR, aN, ee, ef int32
	var iS, iT, iU, eg, cp, iV, iW, eh, ei, ej, P, iX, iY, bA, cq, ek int32
	var el, em, en, aq, aO, eo, ep, g, eq, er, es, et, eu, ev, cr, cs int32
	var bB, iZ, i0, i1, i2, ar, ew, ex, ae, ey, ez, f, ct, eA, i3, cu int32
	var i4, aP, eB, eC, i5, i6, i7, eD, cv, Q, i8, i9, bC, bD, eE, eF int32
	var eG, eH, as, aQ, eI, eJ, n, eK, eL, eM, eN, eO, eP, eQ, eR, cw int32
	var eS, ja, eT, jb, eU, jc, jd, p, eV, eW, eX, je, jf, af, eY, cx int32
	var eZ, e0, e1, e2, cy, jg, jh, o, cz, ji, jj, R, jk, jl, cA, cB int32
	var e3, e4, e5, e6, cC, aR, e7, e8, e9, aS, fa, fb, fc, fd, at, fe int32
	var ff, bE, bF, jm, jn, H, jo, fg, jp, fh, jq, jr, ag, fi, fj, js int32
	var fk, jt, fl, ju, jv, aT, I, jw, fm, jx, fn, jy, jz, l, jA, jB int32
	var cD, fo, fp, cE, jC, cF, aU, fq, fr, au, jD, fs, ft, fu, fv, ah int32
	var jE, fw, fx, fy, fz, fA, jF, bG, jG, jH, jI, jJ, J, fB, jK, jL int32
	var av, aV, fC, fD, cG, cH, fE, fF, ai, aW, bH, bI, K, fG, fH, fI int32
	var fJ, fK, fL, jM, jN, fM, q, fN, fO, fP, jO, jP, fQ, jQ, jR, fR int32
	var jS, jT, jU, S, cI, jV, jW, fS, fT, fU, fV, jX, jY, cJ, jZ, j0 int32
	var j1, fW, j2, cK, j3, j4, j5, j6, aX, fX, fY, fZ, f0, cL, f1, f2 int32
	var bJ, f3, bK, bL, bM, bN, bO, j7, bP, j8, j9, ka, f4, aj, f5, f6 int32
	var kb, kc, T, kd, f7, ke, f8, kf, kg, L, f9, ga, kh, ki, cM, cN int32
	var gb, gc, gd, ge, aY, gf, gg, cO, aZ, gh, gi, a0, gj, gk, gl, aw int32
	var bQ, gm, gn, kj, kk, kl, km, kn, ko, ax, gp, kp, kq, kr, ks, U int32
	var V, ak, al, kt, ku, gq, cP, ay, cQ, a1, t, gr, gs, gt, gu, kv int32
	var kw, kx, ky, kz, cR, gv, gw, gx, kA, bR, bS, kB, kC, kD, gy, kE int32
	var kF, kG, az, a2, kH, gz, kI, gA, kJ, kK, h, gB, gC, gD, kL, kM int32
	var kN, u, v, w, x, y, z, bT, gE, gF, gG, gH, gI, kO, kP, cS int32
	var gJ, cT, gK, gL, gM, gN, A, B, C, D, W, bU, gO, gP, gQ, aA int32
	var aB, aC, aD, kQ, gR, kR, kS, kT, gS, kU, kV, kW, kX, r, gT, gU int32
	var gV, gW, kY, kZ, k0, k1, k2, cU, gX, gY, k3, cV, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, bV, g8, g9, ha, hb, hc, hd, he, cW, hf, cX int32
	var hg, bW, hh, hi, hj, hk, k4, hl, hm, k5, hn, k6, k7, bX, cY, a3 int32
	var bY, a4, a5, a6, ho, bZ, hp, hq, hr, hs, ht, hu, k8, hv, k9, hw int32
	var la, lb, lc, hx, ld, le, lf, lg, aE, hy, hz, hA, hB, a7, a8, a9 int32
	var ba, bb, bc, aF, aG, b0, hC, hD, aH, bd, be, X, bf, bg, bh, bi int32
	var bj, b1, hE, hF, hG, hH, b2, hI, hJ, b3, hK, hL, hM, bk, bl, bm int32
	var bn, bo, bp, bq, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int32
	var b4, hZ, h0, b5, h1, h2, br, b6, lh, li, lj, b7, h3, h4, b8, h5 int32
	var h6, h7, bs int32
	var lk int64
	_, _, _ = ie, kN, lj
	h8 = m.G0
	b = h8 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cZ = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h9
	lk = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lk
	if l3 == 0 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto h
	}
	if bt == 0 {
		goto ab
	}
	c0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bc
	case 1:
		goto ac
	case 2:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu + 83105
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu + 27635
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bu+124861, b+16)
	a = m.M
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == 0 {
		goto o
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < h5 {
		goto o
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = h6
	if h6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
o:
	h7 = m.G1
	Fn5700(m, h7+83054, 1457, h7+3818)
	a = m.M
	bs = 0
j:
	m.G0 = b + 160
	return bs
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 == 0 {
		goto i
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < h3 {
		goto i
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = h4
	if h4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6 + 83105
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6 + 27635
	lh = m.G15
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, b6+124861, b+48)
	a = m.M
	goto h
bf:
	br = am + 2
	goto d
bg:
	br = am + 3
	goto d
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	da = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[159])))
	cg = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[197])))
	io = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, in, cg, io)
	a = m.M
	if aI == e {
		goto bh
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = db + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	Z = aI
bj:
	is = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[198])))
	it = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dg == 0 {
		goto bk
	}
	iu = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, Z, df)
	a = m.M
	s = iu
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	dh = 1458
	if s != 0 {
		goto bm
	}
	hC = 0
	hD = dh
bn:
	aH = 0
	bd = aH
	be = aH
	X = hC
	bf = aH
	bg = aH
	bh = aH
	bi = hD
	bj = aH
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b1 == 0 {
		goto p
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hE {
		goto p
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hF
	if hF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	hG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hG {
		goto q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hH
	if hH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b2 == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hI {
		goto r
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hJ
	if hJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b3 == 0 {
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
s:
	hM = m.G1
	Fn5700(m, hM+83054, bi, hM+3818)
	a = m.M
	bk = bd
	bl = be
	bm = 0
	bn = bf
	bo = bg
	bp = bh
	bq = bj
bo:
	if bk == 0 {
		goto t
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hN {
		goto t
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hO
	if hO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
t:
	if bn == 0 {
		goto u
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hP {
		goto u
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hQ
	if hQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if bp == 0 {
		goto v
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hR {
		goto v
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hS
	if hS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
v:
	if bo == 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hT {
		goto w
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hU
	if hU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
w:
	if bq == 0 {
		goto x
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hV {
		goto x
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hW
	if hW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
x:
	if bl == 0 {
		goto y
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hX {
		goto y
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hY
	if hY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b4 == 0 {
		goto z
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hZ {
		goto z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = h0
	if h0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b5 == 0 {
		bs = bm
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h1 {
		bs = bm
		goto j
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h2
	if h2 != 0 {
		bs = bm
		goto j
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bs = bm
	goto j
ad:
	c5 = (2 - l2) & 3
	if c5 == 0 {
		cf = l2
		goto bp
	}
	cd = l2
	ce = b + 80 + l2<<2
	c6 = c5
bq:
	ii = *(*int32)(unsafe.Add(a, uint32(ce)))
	if ii == 0 {
		br = cd
		goto d
	}
	c7 = cd + 1
	c8 = c6 + -1
	if c8 != 0 {
		cd = c7
		ce = ce + 4
		c6 = c8
		goto bq
	}
	cf = c7
bp:
	if uint32(l2+1) < 3 {
		goto k
	}
	am = cf
	an = b + 80 + cf<<2
br:
	ij = *(*int32)(unsafe.Add(a, uint32(an)))
	if ij == 0 {
		br = am
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if ik != 0 {
		goto bs
	}
	br = am + 1
	goto d
bc:
	ig = m.G1
	ih = Fn5903(m, l3, c0, b+88, b+80, l2, bt, ig+83105)
	a = m.M
	if ih < 0 {
		goto h
	}
	goto ad
ab:
	if l2 != 2 {
		goto be
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = c3 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < c4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = c4 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	goto k
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < c2 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = c2 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	ia = m.G1
	ib = Fn5903(m, l3, c0, b+88, b+80, l2, bt, ia+83105)
	a = m.M
	if ib < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto ad
bd:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < c1 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = c1 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	goto ac
bs:
	il = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if il == 0 {
		goto bf
	}
	im = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if im == 0 {
		goto bg
	}
	c9 = am + 4
	if c9 != 2 {
		am = c9
		an = an + 16
		goto br
	}
	goto k
bh:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto ae
	}
	ip = m.G22
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dc, iq)
	a = m.M
	if ir != 0 {
		goto bx
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	de = dd
by:
	hC = de
	hD = 1458
	goto bn
ae:
	ch = Fn5703(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	if ch != 0 {
		Z = ch
		goto bj
	}
	de = 0
	goto by
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bk:
	iv = m.Env.PyObject_GetAttr(m, Z, df)
	a = m.M
	s = iv
	goto bl
bm:
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto af
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ix = m.G12
	if iw == ix {
		goto bz
	}
	aJ = s
	dp = -2147483647
	ao = dk
	dq = b + 92
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	N = Fn5687(m, aJ, dq, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	if ao == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ag:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	if N == E {
		bd = E
		be = E
		X = E
		bf = E
		bg = E
		bh = E
		bi = dh
		bj = E
		goto l
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dv
	iy = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[199])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if dx == dv {
		goto bB
	}
	iA = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	i = iA
bC:
	cj = 0
	ck = 1459
	if i == cj {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dy + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	iC = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if O == 0 {
		aF = cj
		aG = i
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dz + 1
bF:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[201])))
	F = m.Env.PyObject_VectorcallMethod(m, iE, b+88, int32(-2147483647), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if F != 0 {
		goto bG
	}
bD:
	aF = cj
	aG = 0
e:
	b0 = 0
	bd = N
	be = aF
	X = aG
	bf = b0
	bg = b0
	bh = b0
	bi = ck
	bj = b0
	goto l
bz:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dl {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dl + 1
bH:
	dm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dm {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dm + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	aJ = bv
	dp = 2
	ao = ci
	dq = b + 88
	goto bA
bB:
	iB = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	i = iB
	goto bC
bG:
	iF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[202])))
	aa = m.Env.X_PyType_Lookup(m, dG, dH)
	a = m.M
	if aa == 0 {
		goto bJ
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iG)+136))
	if dI != 0 {
		goto bK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dJ {
		d = aa
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dJ + 1
	d = aa
al:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	iJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[203])))
	ab = m.Env.X_PyType_Lookup(m, dO, dP)
	a = m.M
	if ab == dN {
		goto bL
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+136))
	if dR != 0 {
		goto bM
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ac = ab
	dT = dQ
bO:
	iL = m.G12
	if dT == iL {
		goto bP
	}
	ap = 0
	aK = ac
	dY = b + 92
	dZ = -2147483648
bQ:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	G = Fn5687(m, aK, dY, dZ)
	a = m.M
	if ap == d0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto B
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d5
	if G == d5 {
		goto C
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto an
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	aL = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	cl = iM
bR:
	ad = *(*int32)(unsafe.Add(a, uint32(cl)))
	if ad == 0 {
		goto bS
	}
	iN = m.G5
	if ad != iN {
		goto bT
	}
bS:
	d8 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if d8 != 0 {
		cl = d8
		goto bR
	}
	cm = 0
	bz = cm
	j = cm
	k = cm
bU:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eb
	iP = m.G5
	if G == iP {
		goto bV
	}
	ec = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ec + 1
bW:
	cY = 0
	a3 = eb
	bY = G
	a4 = cY
	a5 = cY
	a6 = cY
bX:
	ho = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = bz
	if bZ == 0 {
		goto D
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hp {
		goto D
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hq
	if hq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	hr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hr {
		goto E
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hs
	if hs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		goto F
	}
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ht {
		goto F
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hu
	if hu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	k8 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[204])))
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(k9)+64))
	if hw != 0 {
		goto bY
	}
	la = m.Env.PyObject_Call(m, d, hv, int32(0))
	a = m.M
	aE = la
ao:
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto ap
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if aE != 0 {
		goto bZ
	}
	bd = N
	be = a3
	X = 0
	bf = G
	bg = a4
	bh = a5
	bi = ck
	bj = a6
	goto l
bK:
	dL = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, aa, F, dG)
	a = m.M
	if dL != 0 {
		d = dL
		goto al
	}
	dM = 0
	aF = dM
	aG = dM
	goto e
bJ:
	iH = m.G4
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	m.Env.PyErr_SetObject(m, iI, dH)
	a = m.M
	dK = 0
	aF = dK
	aG = dK
	goto e
f:
	bk = N
	bl = a7
	bm = a8
	bn = a9
	bo = ba
	bp = bb
	bq = bc
	goto bo
a:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU == 0 {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gO {
		goto G
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gP
	if gP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	gQ = m.G1
	Fn5700(m, gQ+83054, W, gQ+3818)
	a = m.M
	Fn6011(m, aM, b+148, b+156, b+152)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if aD == 0 {
		goto H
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kQ)+64))
	if gR != 0 {
		goto b0
	}
	kR = m.Env.PyObject_Call(m, d, aD, int32(0))
	a = m.M
	r = kR
aq:
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto ar
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	gV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gV {
		goto as
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gW
	if gW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
as:
	if r == 0 {
		goto H
	}
	kY = m.G18
	if r == kY {
		goto at
	}
	kZ = m.G17
	if r == kZ {
		goto at
	}
	k0 = m.G5
	if r != k0 {
		goto b1
	}
at:
	k1 = m.G18
	cU = base.B2i32(r == k1)
b2:
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gX {
		goto au
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	if gY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	if cU < 0 {
		goto H
	}
	if cU != 0 {
		goto b3
	}
	k3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5725(m, k3, aA, aB, aC)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
H:
	hg = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bz
	if bW == 0 {
		goto I
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hh {
		goto I
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hi
	if hi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hj {
		goto J
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hk
	if hk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	k4 = m.G5
	hl = 0
	if k == hl {
		bX = k4
		goto K
	}
	hm = *(*int32)(unsafe.Add(a, uint32(k)))
	k5 = m.G5
	if 1073741823 < hm {
		bX = k5
		goto K
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hn
	k6 = m.G5
	if hn != 0 {
		bX = k6
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	k7 = m.G5
	bX = k7
K:
	bd = N
	be = A
	X = hl
	bf = bX
	bg = B
	bh = C
	bi = ck
	bj = D
	goto l
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	cS = m.Env.PyObject_VectorcallMethod(m, kP, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
	gJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if gJ < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
L:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gN
	if cS == gN {
		A = az
		B = n
		C = f
		D = a2
		W = gB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a3 = az
	bY = cS
	a4 = n
	a5 = f
	a6 = a2
	goto bX
b:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bT == 0 {
		goto M
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gE {
		goto M
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gF
	if gF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
M:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gG
	if y == gG {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gH {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gI
	if gI != 0 {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	A = u
	B = v
	C = w
	D = x
	W = z
	goto a
b6:
	iZ = m.G18
	if g == iZ {
		goto av
	}
	i0 = m.G17
	if g == i0 {
		goto av
	}
	i1 = m.G5
	if g != i1 {
		goto b7
	}
av:
	i2 = m.G18
	ex = base.B2i32(g == i2)
b8:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ex != 0 {
		goto b9
	}
	if 1073741823 < ae {
		goto aw
	}
	ey = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ey
	if ey != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	ez = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ez {
		f = Y
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez + 1
	f = Y
ax:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ct
	eA = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[159])))
	cu = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[206])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, i3, cu, i4)
	a = m.M
	if aP == ct {
		goto ca
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	Q = aP
cc:
	i8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i9 = m.G12
	if i8 == i9 {
		goto cd
	}
	as = 0
	aQ = Q
	eI = -2147483647
	eJ = aL
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	n = Fn5687(m, aQ, eJ, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	if as == 0 {
		goto N
	}
	eK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eK {
		goto N
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eL
	if eL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if n != 0 {
		goto cf
	}
	eP = eM
cg:
	eQ = eP
	eR = 1464
ch:
	cw = 0
	u = cw
	v = cw
	w = f
	x = cw
	y = eQ
	z = eR
	goto b
O:
	bB = 0
	u = bB
	v = bB
	w = bB
	x = bB
	y = cr
	z = cs
	goto b
az:
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G12
	if iX == iY {
		goto ci
	}
	aq = 0
	aO = P
	eo = aL
	ep = -2147483647
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	g = Fn5687(m, aO, eo, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if aq == 0 {
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eq {
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = er
	if er != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
P:
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto aA
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eu
	ev = 1463
	if g != 0 {
		goto b6
	}
	cr = eu
	cs = ev
	goto O
C:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = 0
	aG = eh
	goto e
bL:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto C
bM:
	bw = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, ab, F, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	if bw == 0 {
		goto C
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ac = bw
	dT = iK
	goto bO
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dU + 1
ck:
	dV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dV {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dV + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto aC
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	ap = bx
	aK = by
	dY = b + 88
	dZ = 1
	goto bQ
bT:
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d9 + 1
cm:
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ea {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ea + 1
cn:
	iO = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	bz = ad
	j = cn
	k = iO
	goto bU
bV:
	ed = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[159])))
	co = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[207])))
	iR = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, co, iR)
	a = m.M
	if aN == 0 {
		goto co
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ee + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	P = aN
	goto az
co:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aD
	}
	iS = m.G22
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, ef, iT)
	a = m.M
	if iU != 0 {
		goto cq
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eg
	cr = eg
	cs = 1463
	goto O
aD:
	cp = Fn5703(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	if cp != 0 {
		P = cp
		goto az
	}
	cr = 0
	cs = 1463
	goto O
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
aB:
	aF = 0
	aG = eh
	goto e
ci:
	bA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ek {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ek + 1
cr:
	el = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < el {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = el + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	aq = cq
	aO = bA
	eo = b + 88
	ep = 2
	goto cj
b7:
	ar = 0
	ew = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ew < ar {
		u = ar
		v = ar
		w = ar
		x = ar
		y = ar
		z = ev
		goto b
	}
	ex = ew
	goto b8
b9:
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
	if ae == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	f = g
	goto ax
cf:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eS
	ja = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[208])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eU == eS {
		goto ct
	}
	jc = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	p = jc
cu:
	eV = 1466
	if p != 0 {
		goto cv
	}
	eW = 0
	A = eW
	B = n
	C = f
	D = eW
	W = eV
	goto a
ca:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto aF
	}
	i5 = m.G22
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eC, i6)
	a = m.M
	if i7 != 0 {
		goto cw
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eD
	eP = eD
	goto cg
aF:
	cv = Fn5703(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cv
	if cv != 0 {
		Q = cv
		goto cc
	}
	eQ = 0
	eR = 1464
	goto ch
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cd:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eE {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eE + 1
cx:
	eF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	eG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	as = bC
	aQ = bD
	eI = 2
	eJ = b + 88
	goto ce
ct:
	jd = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	p = jd
	goto cu
cv:
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	af = m.Env.PyObject_VectorcallMethod(m, jf, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if eY < 1073741824 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
R:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e2
	if af != 0 {
		goto cB
	}
	A = e2
	B = n
	C = f
	D = 0
	W = eV
	goto a
cA:
	cx = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e0 = cx
cD:
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto R
cC:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ
	goto cD
cB:
	cy = 1466
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[202])))
	o = Fn6021(m, af, jh)
	a = m.M
	if o != 0 {
		goto cE
	}
	bJ = 0
S:
	f3 = 0
	u = f3
	v = n
	w = f
	x = f3
	y = bJ
	z = cy
	goto b
aH:
	kH = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[199])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if gA == 0 {
		goto cF
	}
	kJ = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	h = kJ
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	gB = 1475
	if h == 0 {
		A = az
		B = n
		C = f
		D = a2
		W = gB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
cH:
	if az != 0 {
		goto b4
	}
	gD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gD + 85598
	kL = m.G41
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, gD+9038, b)
	a = m.M
	u = 0
	v = n
	w = f
	x = a2
	y = h
	z = 1475
	goto b
c:
	Fn5650(m, ak)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn5650(m, kt)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, ku)
	a = m.M
	gq = m.G1
	Fn5700(m, gq+83054, al, gq+3818)
	a = m.M
	Fn6011(m, bE, b+156, b+152, b+148)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
	ay = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cQ
	a1 = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if a1 == 0 {
		bS = ay
		goto T
	}
	t = Fn5736(m, o, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	gr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gr {
		goto aI
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gs
	if gs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto aJ
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aJ:
	if t == 0 {
		bS = ay
		goto T
	}
	kv = m.G18
	if t == kv {
		goto aK
	}
	kw = m.G17
	if t == kw {
		goto aK
	}
	kx = m.G5
	if t != kx {
		goto cI
	}
aK:
	ky = m.G18
	cR = base.B2i32(t == ky)
cJ:
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	if cR < gx {
		bS = ay
		goto T
	}
	if cR != 0 {
		goto cK
	}
	kA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5725(m, kA, cP, ay, cQ)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	bS = bR
T:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn6015(m, bE, kB, kC, kD)
	a = m.M
	u = U
	v = n
	w = f
	x = V
	y = bS
	z = cy
	goto b
m:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn5650(m, j7)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	Fn5650(m, bN)
	a = m.M
	Fn5650(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	Fn5650(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bP
	j8 = m.G11
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = Fn6013(m, bF, j9)
	a = m.M
	if ka != 0 {
		goto cL
	}
	gp = 1468
cM:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn6015(m, bF, kp, kq, kr)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(b)+156))
	U = bP
	V = 0
	ak = ks
	al = gp
	goto c
n:
	bM = bK
	bN = 0
	bO = bL
	goto m
aM:
	bK = 0
	bL = at
	goto n
cE:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cz
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[203])))
	R = Fn6021(m, af, jj)
	a = m.M
	if R == cz {
		goto aN
	}
	jk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jl = m.G12
	if jk == jl {
		goto cN
	}
	cC = cz
	aR = R
	e7 = aL
	e8 = -2147483648
cO:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	aS = Fn5687(m, aR, e7, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	Fn5650(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if aS == 0 {
		goto aN
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto aP
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aP:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fe {
		goto aQ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ff
	if ff != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, bE, b+144, b+140, b+136)
	a = m.M
	bF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, bF, b+132, b+128, b+124)
	a = m.M
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[177])))
	H = Fn5681(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	if H == 0 {
		goto aM
	}
	jo = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[210])))
	jp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fh == 0 {
		goto cP
	}
	jq = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, H, fg)
	a = m.M
	ag = jq
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	if ag == 0 {
		bK = H
		bL = at
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fi {
		goto aR
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fj
	if fj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aR:
	js = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[211])))
	jt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fl == 0 {
		goto cR
	}
	ju = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, f, fk)
	a = m.M
	aT = ju
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	if aT == 0 {
		goto aM
	}
	I = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if I == 0 {
		bK = aT
		bL = at
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aT
	jw = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[212])))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if fn == 0 {
		goto cT
	}
	jy = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	l = jy
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	if l != 0 {
		goto cV
	}
	bM = 0
	bN = I
	bO = at
	goto m
aN:
	cL = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f1 {
		bJ = cL
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f2
	if f2 != 0 {
		bJ = cL
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bJ = cL
	goto S
cN:
	cA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e3 + 1
cW:
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < e4 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = e4 + 1
cX:
	e5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e5 {
		goto aS
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e6
	if e6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	cC = cB
	aR = cA
	e7 = b + 88
	e8 = 1
	goto cO
cP:
	jr = m.Env.PyObject_GetAttr(m, H, fg)
	a = m.M
	ag = jr
	goto cQ
cR:
	jv = m.Env.PyObject_GetAttr(m, f, fk)
	a = m.M
	aT = jv
	goto cS
cT:
	jz = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	l = jz
	goto cU
cV:
	jA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jB = m.G13
	if jA != jB {
		goto cY
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		fp = cD
		goto cZ
	}
	fo = cD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = fo
	fp = fo
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	cF = fp
	aU = l
c0:
	if 1073741823 < cF {
		goto aT
	}
	fq = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aT:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fr
	au = m.Env.PyNumber_Add(m, I, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	if au != 0 {
		goto c1
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bM = fr
	bN = I
	bO = jD
	goto m
cY:
	cE = m.Env.PySequence_Tuple(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cE
	if cE == 0 {
		bM = l
		bN = I
		bO = at
		goto m
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = jC
	aU = cE
	goto c0
c1:
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		goto aU
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	fu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fu {
		goto aV
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fv
	if fv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aV:
	ah = Fn5736(m, ag, au)
	a = m.M
	if ah == 0 {
		jE = *(*int32)(unsafe.Add(a, uint32(b)+148))
		bK = jE
		bL = 0
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fz {
		goto aX
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fA
	if fA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5650(m, jF)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	jG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5650(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
	jH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5650(m, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[213])))
	J = Fn5681(m, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	fB = 1471
	if J == 0 {
		U = 0
		V = ah
		ak = fy
		al = fB
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jL = m.G12
	if jK == jL {
		goto c2
	}
	ai = J
	aW = 0
	bH = -2147483646
	bI = aL
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	K = Fn5687(m, ai, bI, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = K
	Fn5650(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fG {
		goto aY
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fH
	if fH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aY:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fI
	if K != 0 {
		goto c3
	}
	U = fI
	V = ah
	ak = 0
	al = fB
	goto c
c2:
	av = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fC {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fC + 1
c4:
	fD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fD {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fD + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	cG = 3
	cH = b + 88
	fE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fE {
		ai = av
		aW = aV
		bH = cG
		bI = cH
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fF
	if fF != 0 {
		ai = av
		aW = aV
		bH = cG
		bI = cH
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ai = av
	aW = aV
	bH = cG
	bI = cH
	goto U
c3:
	fJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fJ {
		goto aZ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fK
	if fK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fL + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	fM = 0
	q = m.Env.PyObject_VectorcallMethod(m, jN, b+88, int32(-2147483646), fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto a0
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if q == 0 {
		U = 0
		V = K
		ak = fM
		al = 1472
		goto c
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fP
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[214])))
	if jP == fP {
		goto a1
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jQ = m.G16
	jR = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[215])))
	if fQ == jQ {
		goto c7
	}
	jS = m.G35
	if fQ != jS {
		goto c8
	}
c7:
	jT = Fn5686(m, q, fR)
	a = m.M
	S = jT
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	cI = 1473
	if S == 0 {
		fW = cI
		goto a2
	}
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[216])))
	fS = Fn6063(m, S, jW)
	a = m.M
	if fS < 0 {
		U = q
		V = K
		ak = S
		al = cI
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fT {
		goto a3
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fU
	if fU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a3:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fV
	if fS != 0 {
		goto a1
	}
	jX = m.G57
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	cJ = 0
	Fn5735(m, jY, cJ, cJ, cJ)
	a = m.M
	U = q
	V = K
	ak = fV
	al = cI
	goto c
da:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5650(m, j2)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn5650(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5650(m, j4)
	a = m.M
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[204])))
	aX = Fn5736(m, o, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	fX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fX {
		goto a4
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fY
	if fY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a4:
	if aX == 0 {
		u = q
		v = n
		w = f
		x = K
		y = cK
		z = cy
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fZ {
		goto a5
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f0
	if f0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	az = q
	a2 = K
	goto aH
a2:
	U = q
	V = K
	ak = 0
	al = fW
	goto c
a1:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[217])))
	j1 = m.Env.PyObject_SetItem(m, q, j0, N)
	a = m.M
	if -1 < j1 {
		goto da
	}
	fW = 1474
	goto a2
c8:
	jU = m.Env.PyObject_GetItem(m, q, fR)
	a = m.M
	S = jU
	goto c9
cL:
	f4 = m.G1
	Fn5700(m, f4+83054, 1468, f4+3818)
	a = m.M
	Fn6011(m, bF, b+152, b+148, b+156)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f5 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = f5 + 1
db:
	f6 = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[218])))
	T = Fn5681(m, kc)
	a = m.M
	if T == f6 {
		aw = f6
		goto g
	}
	kd = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[219])))
	ke = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if f8 == 0 {
		goto dc
	}
	kf = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, T, f7)
	a = m.M
	L = kf
dd:
	if L != 0 {
		goto de
	}
	aw = T
g:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn5650(m, aw)
	a = m.M
	Fn6014(m, bQ, b+108, b+104, b+100)
	a = m.M
	Fn6011(m, bQ, b+120, b+116, b+112)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gm {
		goto a6
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gn
	if gn != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6015(m, bQ, kj, kk, kl)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5725(m, bQ, km, kn, ko)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	gp = 1470
	goto cM
dc:
	kg = m.Env.PyObject_GetAttr(m, T, f7)
	a = m.M
	L = kg
	goto dd
de:
	f9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	kh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ki = m.G12
	if kh == ki {
		goto df
	}
	aY = L
	gf = -2147483647
	gg = aL
	cO = 0
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	aZ = Fn5687(m, aY, gg, gf)
	a = m.M
	Fn5650(m, cO)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gh {
		goto a8
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gi
	if gi != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a8:
	a0 = 0
	if aZ == a0 {
		aw = a0
		goto g
	}
	gj = 0
	Fn5735(m, aZ, gj, gj, aj)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gk {
		aw = a0
		goto g
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gl
	if gl != 0 {
		aw = a0
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aw = a0
	goto g
df:
	cM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gb {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gb + 1
dh:
	gc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gc {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gc + 1
di:
	gd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gd {
		goto a9
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ge
	if ge != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	aY = cM
	gf = 2
	gg = b + 88
	cO = cN
	goto dg
cK:
	Fn5650(m, cP)
	a = m.M
	Fn5650(m, ay)
	a = m.M
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gy
	Fn5650(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gy
	kE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn6015(m, bE, kE, kF, kG)
	a = m.M
	az = U
	a2 = V
	goto aH
cI:
	kz = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	cR = kz
	goto cJ
cF:
	kK = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	h = kK
	goto cG
b5:
	cT = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gL = cT
dk:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto L
dj:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gK {
		goto L
	}
	gL = gK
	goto dk
b0:
	kS = m.G1
	kT = m.Env.Py_EnterRecursiveCall(m, kS+12782)
	a = m.M
	if kT != 0 {
		goto ba
	}
	gS = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, d, aD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gS != 0 {
		r = gS
		goto aq
	}
	kU = m.Env.PyErr_Occurred(m)
	a = m.M
	if kU != 0 {
		goto ba
	}
	kV = m.G1
	kW = m.G20
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	m.Env.PyErr_SetString(m, kX, kV+51519)
	a = m.M
ba:
	r = 0
	goto aq
b1:
	k2 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	cU = k2
	goto b2
b3:
	if aA == 0 {
		goto V
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gZ {
		goto V
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g0
	if g0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g1
	if aB == g1 {
		goto W
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g2 {
		goto W
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g3
	if g3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
W:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g4
	if aC == g4 {
		goto X
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto X
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
X:
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bz
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g8
	if bV == g8 {
		goto Y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < g9 {
		goto Y
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ha
	if ha != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	if j == 0 {
		goto Z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hb {
		goto Z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hc
	if hc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	if k == 0 {
		goto aa
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hd {
		goto aa
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = he
	if he != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cW = m.G5
	hf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if !(hf <= 1073741823) {
		a7 = A
		a8 = cW
		a9 = cW
		ba = B
		bb = C
		bc = D
		goto f
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = hf + 1
	a7 = A
	a8 = cX
	a9 = cX
	ba = B
	bb = C
	bc = D
	goto f
bY:
	lb = m.G1
	lc = m.Env.Py_EnterRecursiveCall(m, lb+12782)
	a = m.M
	if lc != 0 {
		goto bb
	}
	hx = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, d, hv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hx != 0 {
		aE = hx
		goto ao
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		goto bb
	}
	le = m.G1
	lf = m.G20
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	m.Env.PyErr_SetString(m, lg, le+51519)
	a = m.M
bb:
	aE = 0
	goto ao
bZ:
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		a7 = a3
		a8 = bY
		a9 = G
		ba = a4
		bb = a5
		bc = a6
		goto f
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		a7 = a3
		a8 = bY
		a9 = G
		ba = a4
		bb = a5
		bc = a6
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	a7 = a3
	a8 = bY
	a9 = G
	ba = a4
	bb = a5
	bc = a6
	goto f
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e1, b, bL, e2, aA, bM, aV, bN, aW, bO, e3, e4, aX, bP, aY, bQ int32
	var aB, e5, e6, e7, e8, e9, bR, aZ, a0, bS, fa, bT, bU, a1, S, T int32
	var fb, fc, fd, fe, bV, a2, i, bW, bX, ad, ff, a3, F, fg, bY, a4 int32
	var bZ, a5, b0, fh, a6, z, A, b1, fi, a7, fj, ae, b2, b3, fk, fl int32
	var fm, a8, a9, b4, C, fn, fo, aC, ba, b5, b6, b7, b8, b9, af, U int32
	var ca, h, cb, cc, cd, ce, ag, d, cf, fp, fq, cg, ch, ah, ci, fr int32
	var cj, bb, ck, cl, ai, fs, ft, fu, fv, bc, cm, cn, fw, fx, fy, aj int32
	var co, bd, cp, be, cq, cr, ak, al, cs, q, ct, cu, bf, fz, bg, V int32
	var am, cv, cw, cx, bh, fA, cy, cz, fB, fC, fD, cA, fE, fF, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, c, f, an, cK, fG, fH, cL, cM, bi int32
	var cN, fI, cO, bj, cP, cQ, ao, fJ, fK, fL, fM, bk, cR, cS, fN, fO int32
	var fP, bl, cT, bm, cU, cV, bn, bo, cW, cX, fQ, r, ap, cY, cZ, bp int32
	var fR, bq, aD, br, c0, c1, c2, c3, fS, c4, c5, fT, fU, fV, c6, fW int32
	var fX, c7, c8, w, e, c9, fY, fZ, da, db, bs, dc, f0, dd, bt, de int32
	var df, aq, f1, f2, f3, f4, bu, dg, dh, f5, f6, f7, aE, di, bv, dj int32
	var ar, dk, dl, s, dm, dn, f8, bw, D, do, dp, f9, ga, dq, dr, ds int32
	var dt, o, du, dv, x, bx, dw, dx, aF, dy, gb, gc, B, dz, G, dA int32
	var gd, ge, gf, gg, gh, aG, by, dB, dC, dD, dE, bz, as, dF, dG, gi int32
	var gj, W, dH, dI, dJ, dK, dL, bA, dM, dN, dO, dP, aH, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, gk, d0, d1, gl, gm, gn, bB, X, Y int32
	var Z, at, aa, d2, d3, au, d4, d5, t, u, v, d6, j, g, k, l int32
	var n, aI, d7, d8, d9, ea, eb, bC, bD, ab, bE, aJ, ec, ed, H, aK int32
	var ee, ef, eg, eh, gp, I, E, gq, ei, gr, gs, gt, gu, gv, bF, ej int32
	var ek, bG, gw, el, bH, em, gx, gy, bI, en, bJ, gz, eo, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, aL, J, av, gL, gM, aw, ep, eq int32
	var er, gN, gO, ax, es, et, ac, eu, ev, p, y, ew, aM, ex, ey, ez int32
	var eA, eB, eC, aN, eD, eE, aO, eF, eG, aP, eH, eI, eJ, eK, eL, bK int32
	var K, L, N, O, eM, eN, P, Q, R, eO, eP, eQ, eR, aQ, eS, eT int32
	var aR, eU, eV, ay, aS, gP, gQ, gR, aT, eW, eX, aU, eY, eZ, e0, az int32
	var gS int64
	_, _, _, _, _, _, _, _, _, _, _ = e7, fv, fy, fD, fM, fP, fV, f4, f7, gn, gR
	e1 = m.G0
	b = e1 - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	bL = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e2
	gS = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gS
	if l3 == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto I
	}
	bM = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto J
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB + 37212
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB + 27635
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aB+124861, b+144)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aU == 0 {
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto n
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	e0 = m.G1
	Fn7487(m, e0+37181, 388, e0+1676)
	a = m.M
	az = 0
h:
	m.G0 = b + 240
	return az
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aT == 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eW {
		goto g
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eX
	if eX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS + 37212
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aS + 27635
	gP = m.G15
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, aS+124861, b+176)
	a = m.M
	goto f
ax:
	ay = S + 2
	goto d
ay:
	ay = S + 3
	goto d
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	i = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bW
	bX = b + 220
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	a3 = ff
az:
	F = *(*int32)(unsafe.Add(a, uint32(a3)))
	if F == 0 {
		goto aA
	}
	fg = m.G5
	if F != fg {
		goto aB
	}
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bY != 0 {
		a3 = bY
		goto az
	}
	a4 = 0
	a6 = a4
	z = a4
	A = a4
aC:
	b1 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[222])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[223])))
	fj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fi, a7, fj)
	a = m.M
	if ae == 0 {
		goto aD
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	C = ae
aF:
	fn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fo = m.G12
	if fn == fo {
		goto aG
	}
	b9 = -2147483647
	af = C
	U = 0
	ca = bX
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	h = Fn7484(m, af, ca, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	if U == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
	d = 390
	if h == ag {
		ap = ag
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fp = m.G13
	if cf == fp {
		goto aI
	}
	fq = m.G14
	if cf != fq {
		goto aJ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cg != 2 {
		ai = cg
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		cj = ch
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ci + 1
	fr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = fr
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	bb = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ck <= 1073741823 {
		be = bb
		cq = ah
		cr = ck
		goto M
	}
	ak = bb
	al = ah
N:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if cs <= 1073741823 {
		goto aL
	}
	c = ak
	f = al
	an = b + 236
j:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fG = m.G13
	if cK == fG {
		goto aM
	}
	fH = m.G14
	if cK != fH {
		goto aN
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cL != 2 {
		ao = cL
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cN {
		cO = cM
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cN + 1
	fI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = fI
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cP <= 1073741823 {
		cV = cP
		bn = bj
		goto P
	}
	bo = bj
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto R
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	w = fQ
	e = bo
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G13
	if c9 == fY {
		goto aQ
	}
	fZ = m.G14
	if c9 != fZ {
		goto aR
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if da != 2 {
		aq = da
		goto S
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dc {
		dd = db
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dc + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = f0
aS:
	bt = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < de {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = de + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	ar = bs
T:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		o = ar
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl == 0 {
		ds = c
		dt = ar
		goto U
	}
	o = ar
k:
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < du {
		goto V
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dv
	if dv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	x = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	dw = 391
	dx = Fn7613(m, e, a2)
	a = m.M
	if bx <= dx {
		goto aU
	}
	j = o
	g = bx
	k = e
	l = x
	n = dw
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aI == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d9
	if g == d9 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bC = k
	bD = l
	ab = n
	bE = j
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aJ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	aK = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aK == H {
		goto s
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto s
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	gp = m.G15
	if eh == eg {
		p = H
		y = ab
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	E = *(*int32)(unsafe.Add(a, uint32(gp)))
	if I == E {
		goto t
	}
	gq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(gq)+84))
	if ei&67108864 == 0 {
		goto aW
	}
	gr = Fn7585(m, I, E)
	a = m.M
	bI = gr
W:
	if bI == 0 {
		p = H
		y = ab
		goto c
	}
t:
	en = m.G1
	Fn7487(m, en+37181, ab, en+1676)
	a = m.M
	Fn7586(m, ad, b+236, b+232, b+228)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gz = m.G27
	if bJ != gz {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		J = i
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eo + 1
	J = i
X:
	av = 398
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[224])))
	aw = m.Env.PyUnicode_Concat(m, gM, J)
	a = m.M
	if aw != 0 {
		goto aY
	}
	p = J
	y = av
c:
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = a6
	if aM == 0 {
		goto u
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ex {
		goto u
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ey
	if ey != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto v
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eA
	if eA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aN == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aO == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aP == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eH {
		goto z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eI
	if eI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if p == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto A
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eK
	if eK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	eL = m.G1
	Fn7487(m, eL+37181, y, eL+1676)
	a = m.M
	bK = 0
	if bE == bK {
		P = bK
		Q = bC
		R = bD
		goto B
	}
	K = bK
	L = bC
	N = bD
	O = bE
l:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		P = K
		Q = L
		R = N
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		P = K
		Q = L
		R = N
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = K
	Q = L
	R = N
B:
	if Q == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eO {
		goto C
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eP
	if eP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aQ == 0 {
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto E
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	if eT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aR == 0 {
		az = P
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		az = P
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		az = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	az = P
	goto h
Y:
	bR = (2 - l2) & 3
	if bR == 0 {
		a1 = l2
		goto aZ
	}
	aZ = l2
	a0 = b + 208 + l2<<2
	bS = bR
a0:
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fa == 0 {
		ay = aZ
		goto d
	}
	bT = aZ + 1
	bU = bS + -1
	if bU != 0 {
		aZ = bT
		a0 = a0 + 4
		bS = bU
		goto a0
	}
	a1 = bT
aZ:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = a1
	T = b + 208 + a1<<2
a1:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if fb == 0 {
		ay = S
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fc != 0 {
		goto a2
	}
	ay = S + 1
	goto d
au:
	e8 = m.G1
	e9 = Fn7579(m, l3, bM, b+216, b+208, l2, aA, e8+37212)
	a = m.M
	if e9 < 0 {
		goto f
	}
	goto Y
I:
	if l2 != 2 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	goto i
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aW
	e3 = m.G1
	e4 = Fn7579(m, l3, bM, b+216, b+208, l2, aA, e3+37212)
	a = m.M
	if e4 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto Y
av:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aV
	goto J
a2:
	fd = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fd == 0 {
		goto ax
	}
	fe = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fe == 0 {
		goto ay
	}
	bV = S + 4
	if bV != 2 {
		S = bV
		T = T + 16
		goto a1
	}
	goto i
aB:
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ + 1
a7:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b0 + 1
a8:
	fh = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	a6 = F
	z = a5
	A = fh
	goto aC
b:
	d6 = 0
	j = d6
	g = t
	k = d6
	l = u
	n = v
	goto a
aD:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto Z
	}
	fk = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, b3, fl)
	a = m.M
	if fm != 0 {
		goto a9
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a8
	t = a8
	u = a8
	v = 390
	goto b
Z:
	a9 = Fn7494(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a9
	if a9 != 0 {
		C = a9
		goto aF
	}
	b4 = 0
	t = b4
	u = b4
	v = 390
	goto b
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b5 + 1
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b6 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aC
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	b9 = 2
	af = aC
	U = ba
	ca = b + 216
	goto aH
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto ab
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	au = 0
	if aa == au {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d4 {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d5
	if d5 != 0 {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	j = X
	g = Y
	k = Z
	l = au
	n = d
	goto a
bc:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bp
	fR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	aD = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aD
	if aD == bp {
		c0 = bp
		goto bd
	}
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if br != 0 {
		goto be
	}
	c0 = 1
bd:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		goto ad
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	c3 = 0
	fS = Fn7596(m)
	a = m.M
	if fS != 0 {
		t = c
		u = c3
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	c4 = m.G1
	if aD != 0 {
		goto bf
	}
	c5 = 27635
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c4 + c5
	fT = m.G9
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, c4+53039, b+80)
	a = m.M
	t = c
	u = c3
	v = d
	goto b
e:
	t = ap
	u = 0
	v = d
	goto b
ae:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	c = cH
	f = cI
	an = cJ
	goto j
aL:
	cE = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	cF = b + 236
	if cE != 0 {
		c = ak
		f = al
		an = cF
		goto j
	}
	cG = h
	cH = ak
	cI = al
	cJ = cF
	goto ae
aJ:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	if q == 0 {
		ap = ag
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	fz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	V = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	if V == bf {
		cv = bf
		goto bh
	}
	am = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if am != 0 {
		goto bi
	}
	cv = 1
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bh
	fA = Fn7596(m)
	a = m.M
	if fA != 0 {
		ap = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cy = m.G1
	if V != 0 {
		goto bj
	}
	cz = 27635
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy + cz
	fB = m.G9
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, cy+53039, b+128)
	a = m.M
	t = bh
	u = 0
	v = d
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
	ak = be
	al = cq
	goto N
bl:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = co + 1
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cp {
		ak = bd
		al = aj
		goto N
	}
	be = bd
	cq = aj
	cr = cp
	goto M
L:
	if ai < 3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	fs = m.G1
	ft = m.G9
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+124945, b+96)
	a = m.M
	t = ag
	u = 0
	v = d
	goto b
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cl == 2 {
		goto bl
	}
	ai = cl
	goto L
bn:
	bc = 0
	if ai < bc {
		ap = bc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	cm = m.G1
	if ai != 0 {
		goto bo
	}
	cn = 27635
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm + cn
	fw = m.G9
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cm+53039, b+112)
	a = m.M
	t = bc
	u = 0
	v = d
	goto b
bo:
	cn = 125320
	goto bp
bi:
	cA = 0
	fE = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	fF = Fn7594(m, fE)
	a = m.M
	if fF < cA {
		t = am
		u = cA
		v = d
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if cB <= 1073741823 {
		goto bq
	}
	c = am
	f = V
	an = b + 228
	goto j
bj:
	cz = 125320
	goto bk
bq:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	cD = b + 228
	if cC == 0 {
		cG = q
		cH = am
		cI = V
		cJ = cD
		goto ae
	}
	c = am
	f = V
	an = cD
	goto j
aN:
	r = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if r != 0 {
		goto bc
	}
	ap = c
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cV + 1
	bo = bn
	goto Q
br:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bl
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cT {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cT + 1
bs:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cU {
		bo = bm
		goto Q
	}
	cV = cU
	bn = bm
	goto P
O:
	if ao < 3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fJ = m.G1
	fK = m.G9
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+124945, b+48)
	a = m.M
	t = c
	u = 0
	v = d
	goto b
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ == 2 {
		goto br
	}
	ao = cQ
	goto O
bt:
	bk = 0
	if ao < bk {
		t = c
		u = bk
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cR = m.G1
	if ao != 0 {
		goto bu
	}
	cS = 27635
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR + cS
	fN = m.G9
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, cR+53039, b+64)
	a = m.M
	t = c
	u = bk
	v = d
	goto b
bu:
	cS = 125320
	goto bv
be:
	c6 = 0
	fW = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	fX = Fn7594(m, fW)
	a = m.M
	if c6 <= fX {
		goto bw
	}
	X = 0
	Y = c
	Z = c6
	at = br
	aa = r
	goto F
bf:
	c5 = 125320
	goto bg
bw:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	w = aD
	e = br
	goto aP
ai:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto aj
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	gk = Fn7596(m)
	a = m.M
	if gk != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dX
	d0 = m.G1
	if D != 0 {
		goto by
	}
	d1 = 27635
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0 + d1
	gl = m.G9
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, d0+53039, b+32)
	a = m.M
bx:
	bB = 0
	if D != 0 {
		X = w
		Y = bB
		Z = e
		at = D
		aa = bB
		goto F
	}
	j = w
	g = bB
	k = e
	l = 0
	n = d
	goto a
U:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	o = dt
	goto k
aR:
	s = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if s != 0 {
		goto bA
	}
	j = w
	g = c
	k = e
	l = 0
	n = d
	goto a
bB:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = di + 1
bC:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bv
	dj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dj {
		ar = aE
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dj + 1
	ar = aE
	goto T
S:
	if aq < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f1 = m.G1
	f2 = m.G9
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, f1+124945, b)
	a = m.M
	j = w
	g = c
	k = e
	l = 0
	n = d
	goto a
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if df == 2 {
		goto bB
	}
	aq = df
	goto S
bD:
	bu = 0
	if aq < bu {
		j = w
		g = c
		k = e
		l = bu
		n = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	dg = m.G1
	if aq != 0 {
		goto bE
	}
	dh = 27635
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg + dh
	f5 = m.G9
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, dg+53039, b+16)
	a = m.M
	j = w
	g = c
	k = e
	l = bu
	n = d
	goto a
bE:
	dh = 125320
	goto bF
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(f8)+112))
	D = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if D == 0 {
		dX = 0
		goto ai
	}
	do = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = do
	if do == 0 {
		dX = 1
		goto ai
	}
	dp = 0
	f9 = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ga = Fn7594(m, f9)
	a = m.M
	if ga < dp {
		X = w
		Y = dp
		Z = e
		at = D
		aa = s
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dq {
		o = D
		goto k
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dr
	if dr != 0 {
		o = D
		goto k
	}
	ds = s
	dt = D
	goto U
aU:
	if dx == 0 {
		goto al
	}
	aF = 0
	dy = Fn7613(m, x, a2)
	a = m.M
	if aF <= dy {
		goto bG
	}
	j = o
	g = aF
	k = e
	l = x
	n = dw
	goto a
am:
	j = o
	g = dW
	k = e
	l = x
	n = 394
	goto a
al:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dO + 1
bH:
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a6
	if aH == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	if z == 0 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if A == 0 {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	K = i
	L = e
	N = x
	O = o
	goto l
bG:
	if dy == 0 {
		goto al
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[225])))
	B = Fn7483(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
	dz = 392
	if B == 0 {
		j = o
		g = aF
		k = e
		l = x
		n = dz
		goto a
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = G
	if G == 0 {
		dW = aF
		goto am
	}
	dA = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[226])))
	gf = m.Env.PyDict_SetItem(m, G, ge, a2)
	a = m.M
	if gf < dA {
		dW = dA
		goto am
	}
	gg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gh = m.G12
	if gg == gh {
		goto bI
	}
	bz = 0
	as = B
	dF = -2147483646
	dG = bX
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = G
	W = Fn7484(m, as, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	Fn7470(m, bz)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if W != 0 {
		goto bK
	}
	j = o
	g = dJ
	k = e
	l = x
	n = dz
	goto a
bI:
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aG
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	bz = by
	as = aG
	dF = 3
	dG = b + 216
	goto bJ
bK:
	bA = 0
	Fn7520(m, W, bA, bA, bA)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	bC = e
	bD = x
	ab = 392
	bE = o
	goto aV
by:
	d1 = 125320
	goto bz
aW:
	gs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+84))
	if -1 < gt {
		goto m
	}
	if -1 < ei {
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gu&1073741824 == 0 {
		goto m
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if gv&64 == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bF == 0 {
		goto bN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if ej < 1 {
		p = H
		y = ab
		goto c
	}
	ek = ej
	bG = bF + 16
bO:
	gw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gw == E {
		goto t
	}
	el = ek + -1
	if el == 0 {
		p = H
		y = ab
		goto c
	}
	ek = el
	bG = bG + 4
	goto bO
m:
	gy = m.Env.PyErr_GivenExceptionMatches(m, I, E)
	a = m.M
	bI = gy
	goto W
bN:
	bH = I
bP:
	if bH == 0 {
		goto bQ
	}
	em = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if em != E {
		bH = em
		goto bP
	}
	goto t
bQ:
	gx = m.G24
	bI = base.B2i32(E == gx)
	goto W
aX:
	gA = m.G26
	if bJ != gA {
		goto bR
	}
	gB = m.G26
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
	gD = m.T0[gC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aL = gD
ar:
	if aL == 0 {
		p = H
		y = 398
		goto c
	}
	J = aL
	goto X
bR:
	gE = m.G10
	if bJ == gE {
		gF = m.G10
		gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
		gH = m.T0[gG].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aL = gH
		goto ar
	}
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[228])))
	gK = m.Env.PyObject_Format(m, i, gJ)
	a = m.M
	aL = gK
	goto ar
aY:
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto as
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aw
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ax = Fn7484(m, gO, b+220, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < es {
		goto at
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = et
	if et != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	if ax == 0 {
		p = er
		y = av
		goto c
	}
	ac = 0
	Fn7520(m, ax, ac, ac, ac)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eu {
		p = ac
		y = av
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ev
	if ev != 0 {
		p = ac
		y = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	p = ac
	y = av
	goto c
}
