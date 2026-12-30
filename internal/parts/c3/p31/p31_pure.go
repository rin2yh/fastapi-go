//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p30"
	"unsafe"
)

func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iV, b, dd, iW, bj, de, b8, df, b9, dg, iX, dh, iY, ca, di, cb int32
	var dj, bk, iZ, i0, i1, i2, dk, i3, dl, cc, cd, dm, i4, dn, do, ce int32
	var am, an, i5, i6, i7, i8, dp, o, p, q, bl, dq, bm, i9, cf, V int32
	var ja, dr, cg, ds, ch, dt, jb, ao, v, w, du, dv, jc, jd, W, dw int32
	var dx, dy, dz, je, jf, r, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, jg, ci, jh, aQ, dL, dM, ji, jj, jk, dN, cj, E, jl, jm, ap int32
	var aq, dO, dP, ck, cl, dQ, dR, F, bn, X, bo, dS, x, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, jn, cm, d2, jo, jp, d3, c, h, ar, jq int32
	var cn, Y, jr, d4, co, d5, cp, d6, js, Z, i, j, d7, d8, jt, cq int32
	var ju, aR, d9, ea, jv, jw, jx, cr, aa, jy, eb, jz, ec, jA, jB, s int32
	var ed, ee, jC, jD, bp, bq, ef, eg, eh, ei, aS, ab, ej, ek, jE, G int32
	var el, em, en, eo, ep, eq, er, es, jF, aT, et, eu, ev, br, ew, ex int32
	var f, ey, ez, jG, cs, eA, jH, jI, jJ, jK, eB, eC, bs, eD, eE, eF int32
	var bt, eG, eH, aU, eI, eJ, jL, bu, ac, H, jM, eK, jN, jO, jP, jQ int32
	var jR, ct, eL, cu, eM, jS, eN, cv, eO, jT, jU, cw, eP, g, eQ, jV int32
	var eR, jW, eS, jX, jY, I, eT, jZ, eU, j0, eV, j1, j2, eW, cx, eX int32
	var eY, j3, eZ, j4, e0, j5, j6, J, e1, j7, e2, j8, e3, j9, ka, e4 int32
	var as, e5, e6, kb, e7, kc, e8, kd, ke, ad, aV, e9, kf, cy, kg, aW int32
	var fa, fb, kh, ki, kj, fc, y, kk, fd, kl, fe, km, kn, ae, ff, fg int32
	var fh, fi, fj, fk, fl, fm, cz, ko, kp, fn, fo, kq, kr, ks, fp, kt int32
	var fq, cA, fr, fs, ku, cB, kv, aX, ft, fu, kw, kx, ky, fv, z, kz int32
	var fw, kA, fx, kB, kC, n, fy, at, fz, fA, fB, kD, cC, kE, aY, fC int32
	var fD, kF, kG, kH, fE, A, kI, fF, kJ, fG, kK, kL, au, fH, fI, kM int32
	var kN, av, aZ, fJ, fK, cD, cE, fL, fM, af, bv, bw, bx, kO, kP, fN int32
	var t, by, fO, fP, fQ, fR, fS, fT, cF, kQ, fU, fV, kR, kS, kT, fW int32
	var kU, fX, bz, fY, fZ, a0, kV, kW, K, kX, kY, a1, a2, f0, f1, cG int32
	var cH, f2, f3, ag, a3, bA, bB, a4, f4, f5, f6, aw, f7, f8, bC, d int32
	var e, f9, ga, gb, L, a5, N, O, a6, ah, gc, gd, ge, gf, gg, gh int32
	var bD, gi, gj, gk, B, kZ, cI, k0, gl, gm, cJ, gn, a7, gp, cK, gq int32
	var cL, ax, ay, gr, gs, gt, bE, gu, gv, gw, gx, gy, gz, az, bF, bG int32
	var k1, k2, bH, gA, gB, gC, gD, gE, gF, aA, cM, k3, k4, cN, aB, gG int32
	var k5, k6, k7, k8, gH, aC, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var cO, gS, bI, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, k9, cP, la int32
	var a8, g3, g4, lb, lc, ld, cQ, g5, P, le, lf, aD, a9, g6, g7, cR int32
	var cS, g8, g9, Q, bJ, ai, bK, cT, aE, ha, hb, hc, hd, he, hf, cU int32
	var hg, hh, hi, hj, k, u, l, hk, bL, hl, hm, hn, ho, hp, hq, aF int32
	var cV, hr, lg, aj, R, lh, hs, li, lj, lk, ll, lm, cW, ht, cX, hu int32
	var ln, hv, cY, hw, lo, lp, cZ, hx, aG, hy, hz, lq, c0, lr, ba, hA int32
	var hB, ls, lt, lu, hC, C, lv, lw, bb, bc, hD, hE, c1, c2, hF, hG int32
	var ak, S, bM, bN, hH, lx, hI, hJ, hK, hL, bd, c3, hM, hN, be, hO int32
	var D, bO, ly, hP, hQ, c4, hR, bf, hS, c5, hT, aH, aI, c6, hU, hV int32
	var hW, bP, hX, hY, hZ, h0, h1, h2, aJ, bQ, bR, lz, lA, bS, h3, h4 int32
	var h5, h6, h7, h8, aK, al, h9, bT, ia, ib, ic, id, ie, ig, ih, T int32
	var ii, ij, ik, il, im, in, c7, c8, c9, da, db, dc, bU, bV, bW, bX int32
	var bY, bZ, io, ip, iq, ir, is, it, iu, b0, iv, iw, b1, ix, iy, b2 int32
	var iz, iA, iB, aL, aM, aN, U, aO, aP, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, b3, iM, iN, b4, iO, iP, bg, b5, lB, lC, lD, b6, iQ int32
	var iR, b7, iS, iT, iU, bh, bi int32
	var lE int64
	var lF, lG, lH, lI float64
	_, _, _, _ = i1, k2, lA, lD
	iV = m.G0
	b = iV - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dd = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iW
	lE = *(*int64)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lE
	if l3 == 0 {
		goto ax
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto ax
	}
	de = l1 + l2<<2
	switch l2 {
	case 0:
		goto bo
	case 1:
		goto ay
	case 2:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk + 58858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk + 20997
	iZ = m.G15
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_Format(m, i0, bk+99579, b)
	a = m.M
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b7 == 0 {
		goto p
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iS {
		goto p
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iT
	if iT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
p:
	iU = m.G1
	Fn4056(m, iU+58851, 137, iU+2134)
	a = m.M
	bh = b
	bi = 0
g:
	m.G0 = bh + 128
	return bi
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == 0 {
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iQ {
		goto f
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iR
	if iR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5 + 58858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5 + 20997
	lB = m.G15
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, b5+99579, b+32)
	a = m.M
	goto e
br:
	bg = am + 2
	goto c
bs:
	bg = am + 3
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	bl = b + 68
	dq = b + 64 | 4
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	cf = i9
bt:
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	if V == 0 {
		goto bu
	}
	ja = m.G5
	if V != ja {
		goto bv
	}
bu:
	dr = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if dr != 0 {
		cf = dr
		goto bt
	}
	cg = 0
	ao = cg
	v = cg
	w = cg
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = du + 1
bx:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = m.Env.PyObject_VectorcallMethod(m, jd, b+64, int32(-2147483647), dv)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	if W != 0 {
		goto by
	}
	aF = 145
bz:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cV
	hr = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	lg = m.G18
	if hr == cV {
		al = aF
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	R = *(*int32)(unsafe.Add(a, uint32(lg)))
	if aj == R {
		goto q
	}
	lh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(lh)+84))
	if hs&67108864 == 0 {
		goto bA
	}
	li = Fn4078(m, aj, R)
	a = m.M
	cZ = li
aA:
	if cZ == 0 {
		al = aF
		goto i
	}
q:
	hx = m.G1
	Fn4056(m, hx+58851, aF, hx+2134)
	a = m.M
	Fn4057(m, bm, b+124, b+120, b+116)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = hy + 1
bB:
	hz = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[3])))
	c0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[4])))
	lr = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c0, lr)
	a = m.M
	if ba == 0 {
		goto bC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hA {
		C = ba
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hA + 1
	C = ba
aB:
	lv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lw = m.G23
	if lv == lw {
		goto bD
	}
	ak = C
	S = 0
	bM = bl
	bN = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	hH = 0
	lx = Fn4081(m, ak, bM, bN, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lx
	if S == hH {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hI {
		goto s
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hJ
	if hJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	hK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hK {
		goto aC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hL
	if hL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto d
	}
	c3 = 0
	Fn4110(m, bd, c3, c3, c3)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hM {
		goto d
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hN
	if hN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
d:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(be)+92))
	D = *(*int32)(unsafe.Add(a, uint32(hO)))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(hO))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	if D == bO {
		goto bE
	}
	ly = m.G5
	if D != ly {
		goto bF
	}
bE:
	if D == 0 {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hP {
		goto t
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hQ
	if hQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	hT = 0
	aH = hT
	aI = hT
	c6 = bO
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn4057(m, be, b+108, b+104, b+100)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hU {
		goto aD
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hV
	if hV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	hW = *(*int32)(unsafe.Add(a, uint32(be)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c6
	if bP == 0 {
		goto u
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hX {
		goto u
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hY
	if hY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	if aI == 0 {
		goto v
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hZ {
		goto v
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h0
	if h0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if aH == 0 {
		goto w
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h1 {
		goto w
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h2
	if h2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bR == 0 {
		goto aE
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if lz == aJ {
		goto aE
	}
	lA = m.Env.PyException_SetTraceback(m, bR, aJ)
	a = m.M
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(be)+88))
	*(*int32)(unsafe.Add(a, uint32(be)+88)) = bR
	if bS == 0 {
		goto x
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h3 {
		goto x
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h4
	if h4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bQ == 0 {
		goto y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h5 {
		goto y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h6
	if h6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto z
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h8
	if h8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	al = 148
i:
	h9 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ao
	if bT == 0 {
		goto A
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ia {
		goto A
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib
	if ib != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	ic = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ic {
		goto B
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = id
	if id != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	ie = 0
	if w == ie {
		goto aF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ig {
		goto aF
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ih
	T = 0
	if ih != 0 {
		bU = T
		bV = T
		bW = T
		bX = al
		bY = T
		goto C
	}
	ii = T
	ij = T
	ik = w
	il = al
	im = T
	in = T
bH:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	c7 = ii
	c8 = ij
	c9 = il
	da = im
	db = in
aG:
	bU = db
	bV = c8
	bW = c7
	bX = c9
	bY = da
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ == 0 {
		goto D
	}
	io = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < io {
		goto D
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ip
	if ip != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	iq = bU
	ir = bW
	is = bV
	it = bX
	iu = bY
bI:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == 0 {
		goto E
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iv {
		goto E
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iw
	if iw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b1 == 0 {
		goto F
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ix {
		goto F
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iy
	if iy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 == 0 {
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iz {
		goto G
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iA
	if iA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	iB = m.G1
	Fn4056(m, iB+58851, it, iB+2134)
	a = m.M
	aL = iq
	aM = ir
	aN = is
	U = b
	aO = 0
	aP = iu
aH:
	if W == 0 {
		goto H
	}
	iC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iC {
		goto H
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iD
	if iD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	if aP == 0 {
		goto I
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto I
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
I:
	if aL == 0 {
		goto J
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iG {
		goto J
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iH
	if iH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iI {
		goto K
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iJ
	if iJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aN == 0 {
		goto L
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iK {
		goto L
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iL
	if iL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if b3 == 0 {
		goto M
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iM {
		goto M
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iN
	if iN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if b4 == 0 {
		bh = U
		bi = aO
		goto g
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iO {
		bh = U
		bi = aO
		goto g
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iP
	if iP != 0 {
		bh = U
		bi = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	bh = U
	bi = aO
	goto g
aI:
	dl = (2 - l2) & 3
	if dl == 0 {
		ce = l2
		goto bJ
	}
	cc = l2
	cd = b + 56 + l2<<2
	dm = dl
bK:
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if i4 == 0 {
		bg = cc
		goto c
	}
	dn = cc + 1
	do = dm + -1
	if do != 0 {
		cc = dn
		cd = cd + 4
		dm = do
		goto bK
	}
	ce = dn
bJ:
	if uint32(l2+1) < 3 {
		goto h
	}
	am = ce
	an = b + 56 + ce<<2
bL:
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if i5 == 0 {
		bg = am
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if i6 != 0 {
		goto bM
	}
	bg = am + 1
	goto c
bo:
	i2 = m.G1
	dk = 0
	i3 = Fn4199(m, l3, de, b+64, b+56, l2, bj, i2+58858, dk)
	a = m.M
	if i3 < dk {
		goto e
	}
	goto aI
ax:
	if l2 != 2 {
		goto bq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < di {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = di + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dj {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dj + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	goto h
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dg {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dg + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	iX = m.G1
	dh = 0
	iY = Fn4199(m, l3, de, b+64, b+56, l2, bj, iX+58858, dh)
	a = m.M
	if iY < dh {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto aI
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = df + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	goto ay
bM:
	i7 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if i7 == 0 {
		goto br
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if i8 == 0 {
		goto bs
	}
	dp = am + 4
	if dp != 2 {
		am = dp
		an = an + 16
		goto bL
	}
	goto h
bv:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ds {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ds + 1
bR:
	ch = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dt {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dt + 1
bS:
	jb = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	ao = V
	v = ch
	w = jb
	goto bw
aF:
	dc = 0
	bU = dc
	bV = dc
	bW = dc
	bX = al
	bY = ie
	goto C
by:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dy + 1
bT:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	r = m.Env.PyObject_VectorcallMethod(m, jf, b+64, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto aJ
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	if dB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	if r == 0 {
		aF = 146
		goto bz
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dC
	if v == dC {
		goto N
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if ao == 0 {
		goto O
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	if w == 0 {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto P
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[3])))
	ci = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[5])))
	jh = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jg, ci, jh)
	a = m.M
	if aQ == dJ {
		goto bU
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	E = aQ
bW:
	jl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jm = m.G23
	if jl == jm {
		goto bX
	}
	F = 0
	bn = bl
	X = E
	bo = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dS = 0
	x = Fn4081(m, X, bn, bo, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if F == dS {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto aK
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if x != 0 {
		goto bY
	}
	dY = dV
bZ:
	dZ = dY
	d0 = 150
b0:
	d1 = 0
	iq = dZ
	ir = d1
	is = d1
	it = d0
	iu = r
	goto bI
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jn = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[6])))
	d2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < d2 {
		d3 = cm
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = d2 + 1
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[6])))
	d3 = jp
b1:
	c = d3
	h = 0
j:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	cn = jq
b2:
	Y = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Y == 0 {
		goto b3
	}
	jr = m.G5
	if Y != jr {
		goto b4
	}
b3:
	d4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if d4 != 0 {
		cn = d4
		goto b2
	}
	co = 0
	Z = co
	i = co
	j = co
b5:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	d8 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[3])))
	cq = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[7])))
	ju = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cq, ju)
	a = m.M
	if aR == d7 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d9 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	aa = aR
b8:
	jy = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[8])))
	jz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if ec == 0 {
		goto b9
	}
	jA = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aa, eb)
	a = m.M
	s = jA
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	if s == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ed {
		goto aL
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ee
	if ee != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	jC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jD = m.G23
	if jC == jD {
		goto cb
	}
	aS = s
	ab = 0
	ej = -2147483645
	ek = dq
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	jE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if G == 0 {
		aT = ab
		goto cd
	}
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = el + 1
ce:
	em = m.Env.PyObject_Vectorcall(m, aS, ek, ej, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	if ab == 0 {
		goto S
	}
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto aM
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eq
	if eq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < er {
		goto aN
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = es
	if es != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if em != 0 {
		goto cf
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aT = jF
cd:
	if aT == 0 {
		goto k
	}
	et = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < et {
		goto k
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eu
	if eu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
k:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == ev {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ew {
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ex
	if ex != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
l:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eC
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == eC {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eF
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt == eF {
		goto U
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
U:
	aU = ar + 92
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	jL = m.G54
	bu = 154
	if eJ == eI {
		k = h
		u = aU
		l = bu
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	H = *(*int32)(unsafe.Add(a, uint32(jL)))
	if ac == H {
		goto V
	}
	jM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jM)+84))
	if eK&67108864 == 0 {
		goto cg
	}
	jN = Fn4078(m, ac, H)
	a = m.M
	cw = jN
aO:
	if cw == 0 {
		k = h
		u = aU
		l = bu
		goto b
	}
V:
	eP = m.G1
	Fn4056(m, eP+58851, 154, eP+2134)
	a = m.M
	Fn4057(m, ar, b+116, b+120, b+112)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eQ + 1
ch:
	jV = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[10])))
	jW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if eS == 0 {
		goto ci
	}
	jX = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, p, eR)
	a = m.M
	I = jX
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	eT = 157
	if I == 0 {
		f6 = eT
		goto aP
	}
	jZ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[11])))
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if eV == 0 {
		goto ck
	}
	j1 = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, g, eU, I)
	a = m.M
	eW = j1
cl:
	cx = 0
	if eW < cx {
		d = eT
		e = cx
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto aQ
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aQ:
	j3 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[10])))
	j4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e0 == 0 {
		goto cm
	}
	j5 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, o, eZ)
	a = m.M
	J = j5
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	e1 = 158
	if J == 0 {
		d = e1
		e = cx
		goto a
	}
	j7 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[12])))
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if e3 == 0 {
		goto co
	}
	j9 = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, g, e2, J)
	a = m.M
	e4 = j9
cp:
	as = 0
	if e4 < as {
		d = e1
		e = as
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e5 {
		goto aR
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e6
	if e6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	kb = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[13])))
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if e8 == 0 {
		goto cq
	}
	kd = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, g, e7)
	a = m.M
	ad = kd
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	aV = 160
	if ad == 0 {
		d = aV
		e = as
		goto a
	}
	e9 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[3])))
	cy = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[13])))
	kg = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cy, kg)
	a = m.M
	if aW == 0 {
		goto cs
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fa {
		y = aW
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa + 1
	y = aW
aS:
	kk = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[14])))
	kl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fe == 0 {
		goto ct
	}
	km = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, y, fd)
	a = m.M
	ae = km
cu:
	if ae == 0 {
		f9 = y
		ga = aV
		gb = as
		goto aT
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto aU
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	fh = 0
	fi = Fn4200(m, ad, ae)
	a = m.M
	if fh <= fi {
		goto cv
	}
	L = 0
	a5 = aV
	N = ae
	O = fh
m:
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if N == ah {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if L == 0 {
		goto X
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto X
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	if gf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	if O == 0 {
		goto Y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gg {
		goto Y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gh
	if gh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bD == 0 {
		goto Z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gi {
		goto Z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gj
	if gj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	gk = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	B = *(*int32)(unsafe.Add(a, uint32(gk)))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(gk))) = kZ
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	if B == cI {
		goto cw
	}
	k0 = m.G5
	if B != k0 {
		goto cx
	}
cw:
	if B == 0 {
		goto aa
	}
	gl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gl {
		goto aa
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gm
	if gm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	gq = 0
	cL = cI
	ax = gq
	ay = gq
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	Fn4057(m, a6, b+88, b+92, b+96)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto aV
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gs
	if gs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	gt = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cL
	if bE == 0 {
		goto ab
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gu {
		goto ab
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gv
	if gv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ab:
	if ay == 0 {
		goto ac
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gw {
		goto ac
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gx
	if gx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ac:
	if ax == 0 {
		goto ad
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gy {
		goto ad
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gz
	if gz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bG == 0 {
		goto aW
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if k1 == az {
		goto aW
	}
	k2 = m.Env.PyException_SetTraceback(m, bG, az)
	a = m.M
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	*(*int32)(unsafe.Add(a, uint32(a6)+88)) = bG
	if bH == 0 {
		goto ae
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gA {
		goto ae
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gB
	if gB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ae:
	if bF == 0 {
		goto af
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gC {
		goto af
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gD
	if gD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
af:
	if az == 0 {
		goto ag
	}
	gE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gE {
		goto ag
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gF
	if gF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ag:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	k = h
	u = aU
	l = a5
b:
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = Z
	if bL == 0 {
		goto ah
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hl {
		goto ah
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hm
	if hm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ah:
	if j == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if i == 0 {
		c7 = c
		c8 = k
		c9 = l
		da = r
		db = x
		goto aG
	}
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hp {
		c7 = c
		c8 = k
		c9 = l
		da = r
		db = x
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	if hq != 0 {
		bU = x
		bV = k
		bW = c
		bX = l
		bY = r
		goto C
	}
	ii = c
	ij = k
	ik = i
	il = l
	im = r
	in = x
	goto bH
bU:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto aX
	}
	ji = m.G18
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dM, jj)
	a = m.M
	if jk != 0 {
		goto cz
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dN
	dY = dN
	goto bZ
aX:
	cj = Fn4080(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if cj != 0 {
		E = cj
		goto bW
	}
	dZ = 0
	d0 = 150
	goto b0
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bX:
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO + 1
cA:
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dP + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	ck = 2
	cl = b + 64
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dQ {
		F = ap
		bn = cl
		X = aq
		bo = ck
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dR
	if dR != 0 {
		F = ap
		bn = cl
		X = aq
		bo = ck
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	F = ap
	bn = cl
	X = aq
	bo = ck
	goto Q
aY:
	k = f
	u = hi
	l = hj
	goto b
aZ:
	le = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lf = m.G23
	if le == lf {
		goto cC
	}
	Q = 0
	bJ = bl
	ai = P
	bK = -2147483648
aj:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	aE = Fn4081(m, ai, bJ, bK, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	if Q == cT {
		goto ak
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ha {
		goto ak
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hb
	if hb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = he
	hf = 174
	if aE == he {
		hi = aB
		hj = hf
		goto aY
	}
	cU = 0
	Fn4110(m, aE, cU, cU, cU)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hg {
		goto a1
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hh
	if hh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k = f
	u = aB
	l = hf
	goto b
cD:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = g0 + 1
	aL = x
	aM = c
	aN = f
	U = b
	aO = g5
	aP = r
	goto aH
a2:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g1
	g2 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[3])))
	cP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[4])))
	la = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cP, la)
	a = m.M
	if a8 == g1 {
		goto cE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g3 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	P = a8
	goto aZ
cG:
	if cO != 0 {
		goto a2
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = Z
	if bI == 0 {
		goto al
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gT {
		goto al
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gU
	if gU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
al:
	if j == 0 {
		goto am
	}
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gV {
		goto am
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gW
	if gW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if i == 0 {
		goto an
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		goto an
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	gZ = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 <= 1073741823 {
		goto cD
	}
	aL = x
	aM = c
	aN = f
	U = b
	aO = gZ
	aP = r
	goto aH
b4:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5 + 1
cH:
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < d6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = d6 + 1
cI:
	js = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	i = js
	j = cp
	goto b5
ao:
	goto cG
cJ:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a3:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gL
	if j == gL {
		goto ap
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if Z == 0 {
		goto aq
	}
	gO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	if i == 0 {
		c = aC
		h = f
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gQ {
		c = aC
		h = f
		goto j
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gR
	if gR != 0 {
		c = aC
		h = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = aC
	h = f
	goto j
a4:
	hi = ar + 92
	hj = gI
	goto aY
cK:
	aC = Fn4219(m, c, f, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if aC != 0 {
		goto cJ
	}
	gI = 176
	goto a4
a5:
	aB = ar + 92
	if c == cN {
		goto a2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k5 = m.G12
	if gG != k5 {
		goto cL
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = k6 & 1
	goto ao
ar:
	if cM == 0 {
		goto cK
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[6])))
	cN = k4
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto l
b6:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cM
	}
	jv = m.G18
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ea, jw)
	a = m.M
	if jx == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	cr = Fn4080(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	if cr == 0 {
		goto a6
	}
	aa = cr
	goto b8
b9:
	jB = m.Env.PyObject_GetAttr(m, aa, eb)
	a = m.M
	s = jB
	goto ca
cf:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto as
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto as
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jG = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[6])))
	if f == cs {
		cN = cs
		goto a5
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jH = m.G12
	if eA != jH {
		goto cN
	}
	jI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cM = jI & 1
	goto ar
cb:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ef {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ef + 1
cO:
	eg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eg {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eg + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto a7
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a7:
	aS = bq
	ab = bp
	ej = 4
	ek = b + 64
	goto cc
cN:
	jJ = m.G34
	if eA == jJ {
		lF = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cM = base.F64_eq(lF, float64(0))
		goto ar
	}
	jK = m.Env.PyObject_RichCompare(m, f, cs, int32(2))
	a = m.M
	eB = Fn4197(m, jK)
	a = m.M
	if 0 <= eB {
		cM = eB
		goto ar
	}
	gI = 169
	goto a4
cg:
	jO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+84))
	if -1 < jP {
		goto n
	}
	if -1 < eK {
		goto n
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if jQ&1073741824 == 0 {
		goto n
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if jR&64 == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if ct == 0 {
		goto cQ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if eL < 1 {
		k = h
		u = aU
		l = bu
		goto b
	}
	cu = ct + 16
	eM = eL
cR:
	jS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if jS == H {
		goto V
	}
	eN = eM + -1
	if eN == 0 {
		k = h
		u = aU
		l = bu
		goto b
	}
	cu = cu + 4
	eM = eN
	goto cR
n:
	jU = m.Env.PyErr_GivenExceptionMatches(m, ac, H)
	a = m.M
	cw = jU
	goto aO
cQ:
	cv = ac
cS:
	if cv == 0 {
		goto cT
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if eO != H {
		cv = eO
		goto cS
	}
	goto V
cT:
	jT = m.G21
	cw = base.B2i32(H == jT)
	goto aO
ci:
	jY = m.Env.PyObject_GetAttr(m, p, eR)
	a = m.M
	I = jY
	goto cj
aT:
	L = f9
	a5 = ga
	N = 0
	O = gb
	goto m
a:
	f9 = 0
	ga = d
	gb = e
	goto aT
a8:
	bC = 0
	Fn4110(m, g, bC, bC, bC)
	a = m.M
	d = 167
	e = bC
	goto a
a9:
	d = 164
	e = 0
	goto a
cU:
	aw = 0
	Fn4110(m, a4, aw, aw, aw)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f7 {
		d = a0
		e = aw
		goto a
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f8
	if f8 != 0 {
		d = a0
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = a0
	e = aw
	goto a
aP:
	d = f6
	e = 0
	goto a
ck:
	j2 = m.Env.PyObject_SetAttr(m, g, eU, I)
	a = m.M
	eW = j2
	goto cl
cm:
	j6 = m.Env.PyObject_GetAttr(m, o, eZ)
	a = m.M
	J = j6
	goto cn
co:
	ka = m.Env.PyObject_SetAttr(m, g, e2, J)
	a = m.M
	e4 = ka
	goto cp
cq:
	ke = m.Env.PyObject_GetAttr(m, g, e7)
	a = m.M
	ad = ke
	goto cr
cs:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto cV
	}
	kh = m.G18
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, fb, ki)
	a = m.M
	if kj == 0 {
		d = aV
		e = as
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	fc = Fn4080(m, cy)
	a = m.M
	if fc == 0 {
		d = aV
		e = as
		goto a
	}
	y = fc
	goto aS
ct:
	kn = m.Env.PyObject_GetAttr(m, y, fd)
	a = m.M
	ae = kn
	goto cu
cv:
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fj {
		goto ba
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fk
	if fk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fl {
		goto bb
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fm
	if fm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	if fi != 0 {
		cz = 0
		ko = m.G5
		Fn4110(m, g, cz, cz, ko)
		a = m.M
		d = 161
		e = cz
		goto a
	}
	kp = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[6])))
	if c == fn {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kq = m.G12
	if fo != kq {
		goto cX
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = kr & 1
bc:
	if cA == 0 {
		goto a8
	}
cW:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fr
	fs = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[3])))
	cB = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[7])))
	kv = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cB, kv)
	a = m.M
	if aX == fr {
		goto cY
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		z = aX
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft + 1
	z = aX
bd:
	kz = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[15])))
	kA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fx == 0 {
		goto cZ
	}
	kB = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, z, fw)
	a = m.M
	n = kB
c0:
	fy = 0
	at = 164
	if n != 0 {
		goto c1
	}
	L = z
	a5 = at
	N = fy
	O = 0
	goto m
cX:
	ks = m.G34
	if fo == ks {
		lG = *(*float64)(unsafe.Add(a, uint32(c)+8))
		cA = base.F64_eq(lG, float64(0))
		goto bc
	}
	fp = 0
	kt = m.Env.PyObject_RichCompare(m, c, fn, int32(2))
	a = m.M
	fq = Fn4197(m, kt)
	a = m.M
	if fp <= fq {
		cA = fq
		goto bc
	}
	d = 164
	e = fp
	goto a
cY:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto c2
	}
	kw = m.G18
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, fu, kx)
	a = m.M
	if ky == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	fv = Fn4080(m, cB)
	a = m.M
	if fv == 0 {
		goto a9
	}
	z = fv
	goto bd
cZ:
	kC = m.Env.PyObject_GetAttr(m, z, fw)
	a = m.M
	n = kC
	goto c0
c1:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto be
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fA
	if fA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	fB = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[7])))
	kE = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cC, kE)
	a = m.M
	if aY == 0 {
		goto c3
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fC {
		A = aY
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fC + 1
	A = aY
bf:
	kI = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[16])))
	kJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if fG == 0 {
		goto c4
	}
	kK = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	au = kK
c5:
	if au == 0 {
		L = A
		a5 = at
		N = fy
		O = n
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto bg
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bg:
	kM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kN = m.G23
	if kM == kN {
		goto c6
	}
	af = n
	bv = -2147483645
	bw = dq
	bx = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kP
	fN = 0
	t = Fn4081(m, af, bw, bv, fN)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if by == fN {
		goto au
	}
	fO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fO {
		goto au
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fP
	if fP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fQ {
		goto bh
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fR
	if fR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fS {
		goto bi
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fT
	if fT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bi:
	cF = 0
	if t == cF {
		d = at
		e = cF
		goto a
	}
	kQ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[6])))
	if t != fU {
		goto c7
	}
	bz = 1
av:
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fY {
		goto bj
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fZ
	if fZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	if bz == 0 {
		goto a8
	}
	a0 = 165
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[4])))
	K = Fn4060(m, kW)
	a = m.M
	if K == 0 {
		d = a0
		e = cF
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kY = m.G23
	if kX == kY {
		goto c8
	}
	ag = K
	a3 = 0
	bA = bl
	bB = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = Fn4081(m, ag, bA, bB, 0)
	a = m.M
	Fn4038(m, a3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto bk
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f5
	if f5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bk:
	if a4 != 0 {
		goto cU
	}
	f6 = a0
	goto aP
c3:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c9
	}
	kF = m.G18
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, fD, kG)
	a = m.M
	if kH == 0 {
		d = at
		e = n
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fE = Fn4080(m, cC)
	a = m.M
	if fE == 0 {
		d = at
		e = n
		goto a
	}
	A = fE
	goto bf
c4:
	kL = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	au = kL
	goto c5
c6:
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fJ + 1
da:
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fK + 1
db:
	cD = 4
	cE = b + 64
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		af = aZ
		bv = cD
		bw = cE
		bx = av
		goto at
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		af = aZ
		bv = cD
		bw = cE
		bx = av
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	af = aZ
	bv = cD
	bw = cE
	bx = av
	goto at
c7:
	fV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kR = m.G12
	if fV == kR {
		kS = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bz = kS & 1
		goto av
	}
	kT = m.G34
	if fV == kT {
		lH = *(*float64)(unsafe.Add(a, uint32(t)+8))
		bz = base.F64_eq(lH, float64(0))
		goto av
	}
	fW = 0
	kU = m.Env.PyObject_RichCompare(m, t, fU, int32(2))
	a = m.M
	fX = Fn4197(m, kU)
	a = m.M
	if fW <= fX {
		bz = fX
		goto av
	}
	L = fW
	a5 = at
	N = t
	O = 0
	goto m
c8:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0 + 1
dc:
	f1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1 + 1
dd:
	cG = 2
	cH = b + 64
	f2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f2 {
		ag = a1
		a3 = a2
		bA = cH
		bB = cG
		goto aw
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f3
	if f3 != 0 {
		ag = a1
		a3 = a2
		bA = cH
		bB = cG
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ag = a1
	a3 = a2
	bA = cH
	bB = cG
	goto aw
cx:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
de:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a7 != 0 {
		goto df
	}
	cK = 0
bl:
	cL = B
	ax = cK
	ay = cJ
	goto cy
df:
	gp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gp {
		cK = a7
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp + 1
	cK = a7
	goto bl
cL:
	k7 = m.G34
	if gG == k7 {
		lI = *(*float64)(unsafe.Add(a, uint32(c)+8))
		cO = base.F64_eq(lI, float64(0))
		goto ao
	}
	k8 = m.Env.PyObject_RichCompare(m, c, cN, int32(2))
	a = m.M
	gH = Fn4197(m, k8)
	a = m.M
	if 0 <= gH {
		cO = gH
		goto ao
	}
	k = f
	u = aB
	l = 173
	goto b
cE:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto bm
	}
	lb = m.G18
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, g4, lc)
	a = m.M
	if ld != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = f
	u = aB
	l = 174
	goto b
bm:
	cQ = Fn4080(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	if cQ != 0 {
		P = cQ
		goto aZ
	}
	k = f
	u = aB
	l = 174
	goto b
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
cC:
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < g6 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = g6 + 1
dh:
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = g7 + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	cR = 1
	cS = b + 64
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		Q = a9
		bJ = cS
		ai = aD
		bK = cR
		goto aj
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		Q = a9
		bJ = cS
		ai = aD
		bK = cR
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Q = a9
	bJ = cS
	ai = aD
	bK = cR
	goto aj
bA:
	lj = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+84))
	if -1 < lk {
		goto o
	}
	if -1 < hs {
		goto o
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if ll&1073741824 == 0 {
		goto o
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if lm&64 == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if cW == 0 {
		goto dj
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if ht < 1 {
		al = aF
		goto i
	}
	cX = cW + 16
	hu = ht
dk:
	ln = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ln == R {
		goto q
	}
	hv = hu + -1
	if hv == 0 {
		al = aF
		goto i
	}
	cX = cX + 4
	hu = hv
	goto dk
o:
	lp = m.Env.PyErr_GivenExceptionMatches(m, aj, R)
	a = m.M
	cZ = lp
	goto aA
dj:
	cY = aj
dl:
	if cY == 0 {
		goto dm
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	if hw != R {
		cY = hw
		goto dl
	}
	goto q
dm:
	lo = m.G21
	cZ = base.B2i32(R == lo)
	goto aA
bC:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dn
	}
	ls = m.G18
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, hB, lt)
	a = m.M
	if lu == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hC = Fn4080(m, c0)
	a = m.M
	if hC == 0 {
		goto d
	}
	C = hC
	goto aB
bD:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hD + 1
do:
	hE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hE {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE + 1
dp:
	c1 = 2
	c2 = b + 64
	hF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hF {
		ak = bb
		S = bc
		bM = c2
		bN = c1
		goto r
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hG
	if hG != 0 {
		ak = bb
		S = bc
		bM = c2
		bN = c1
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ak = bb
	S = bc
	bM = c2
	bN = c1
	goto r
bF:
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hR {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hR + 1
dq:
	bf = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bf != 0 {
		goto dr
	}
	c5 = 0
bn:
	aH = c5
	aI = c4
	c6 = D
	goto bG
dr:
	hS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hS {
		c5 = bf
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hS + 1
	c5 = bf
	goto bn
}
func Fn4859(m *base.Module, l0 int32) int32 {
	a := m.M
	var ne, b, nf, ex, ng, nh, ni, ey, ez, c2, dB, eA, eB, eC, eD, eE int32
	var eF, dC, nj, nk, nl, nm, dD, eG, dE, eH, nn, eI, dF, no, eJ, np int32
	var eK, eL, eM, eN, eO, eP, eQ, dG, R, cd, eR, eS, dH, nq, nr, bh int32
	var c3, aP, ns, nt, eT, eU, nu, eV, eW, dI, ce, nv, nw, dJ, c4, dK int32
	var dL, c5, c6, dM, dN, c7, dO, nx, eX, eY, c8, ny, c9, eZ, e0, nz int32
	var e1, e2, dP, da, e3, nA, e4, e5, dQ, dR, e6, e7, e8, e9, fa, dS int32
	var db, dc, nB, nC, nD, fb, nE, fc, nF, fd, nG, fe, nH, ff, cf, fg int32
	var fh, fi, fj, nI, nJ, dT, nK, nL, nM, fk, fl, fm, fn, fo, fp, fq int32
	var nN, nO, nP, nQ, dU, nR, fr, fs, ft, dV, fu, fv, dW, fw, fx, fy int32
	var fz, nS, nT, nU, dX, nV, nW, nX, nY, dY, nZ, n0, fA, n1, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, al, oa, dZ, ob, oc, bi, fB, od, oe, of int32
	var fC, fD, d0, og, oh, bj, fE, oi, oj, ok, fF, fG, dd, ol, om, bk int32
	var fH, on, oo, op, fI, fJ, d1, oq, E, de, fK, fL, fM, aF, fN, bl int32
	var fO, or, os, ot, fP, fQ, bm, fR, ou, ov, ow, fS, fT, bn, fU, ox int32
	var oy, oz, fV, fW, bo, fX, oA, oB, oC, fY, fZ, f0, f1, d2, oD, oE int32
	var oF, am, f2, f3, df, f4, bp, f5, oG, oH, oI, f6, f7, bq, f8, oJ int32
	var oK, oL, f9, ga, gb, gc, gd, oM, oN, aQ, ge, oO, gf, br, gg, oP int32
	var oQ, oR, gh, gi, gj, gk, d3, oS, oT, oU, an, gl, gm, dg, gn, bs int32
	var gp, oV, oW, oX, gq, gr, bt, gs, oY, oZ, o0, gt, gu, gv, gw, bu int32
	var o1, o2, o3, o4, o5, o6, x, cg, gx, gy, gz, gA, ao, gB, bv, gC int32
	var o7, o8, o9, gD, gE, bw, gF, pa, pb, pc, gG, gH, bx, gI, pd, pe int32
	var pf, gJ, gK, by, gL, pg, ph, pi, gM, gN, bz, gO, pj, pk, pl, gP int32
	var gQ, gR, gS, dh, pm, pn, bA, gT, po, pp, pq, gU, gV, gW, pr, ps int32
	var aR, gX, pt, gY, bB, gZ, pu, pv, pw, g0, g1, g2, g3, px, py, aG int32
	var pz, g4, pA, g5, pB, pC, aS, g6, g7, g8, di, pD, pE, pF, g9, ha int32
	var hb, hc, pG, pH, aT, pI, hd, bC, he, pJ, pK, pL, hf, hg, hh, hi int32
	var hj, pM, pN, aU, pO, hk, bD, hl, pP, pQ, pR, hm, hn, ho, hp, hq int32
	var pS, pT, aV, pU, hr, bE, hs, pV, pW, pX, ht, hu, hv, hw, hx, pY int32
	var pZ, aW, p0, hy, bF, hz, p1, p2, p3, hA, hB, hC, hD, hE, hF, p4 int32
	var p5, ch, p6, p7, bG, hG, hH, dj, hI, p8, p9, qa, hJ, hK, qb, qc int32
	var ap, hL, qd, qe, aX, qf, qg, bH, bI, hM, hN, hO, hP, qh, bJ, hQ int32
	var hR, bK, hS, hT, hU, hV, hW, hX, qi, qj, qk, hY, hZ, ql, qm, aH int32
	var qn, h0, qo, h1, qp, qq, aI, h2, h3, qr, qs, aJ, qt, h4, qu, h5 int32
	var qv, qw, bL, h6, h7, qx, qy, bM, h8, h9, ia, ib, ic, id, qz, qA int32
	var qB, ie, ig, ih, d4, qC, ii, qD, l, ab, ij, d5, ik, qE, qF, qG int32
	var il, im, qH, qI, qJ, qK, qL, qM, in, qN, qO, io, ip, iq, ir, ar int32
	var is, it, iu, qP, qQ, qR, d6, ci, qS, qT, qU, qV, aY, qW, cj, iv int32
	var qX, qY, aZ, iw, ix, qZ, q0, q1, iy, q2, q3, iz, iA, iB, iC, dk int32
	var as, iD, iE, q4, q5, q6, d7, ck, q7, q8, q9, ra, a0, rb, cl, iF int32
	var rc, rd, a1, iG, iH, re, rf, rg, iI, rh, ri, iJ, iK, iL, iM, iN int32
	var rj, rk, rl, ac, rm, dl, rn, ro, bN, iO, iP, dm, rp, a2, iQ, cm int32
	var iR, iS, iT, iU, iV, bO, iW, iX, iY, iZ, rq, rr, rs, i0, i1, i2 int32
	var i3, i4, i5, rt, ru, at, dn, ad, i6, i7, rv, rw, rx, i8, i9, ry int32
	var rz, rA, d8, cn, rB, rC, rD, rE, a3, rF, co, bP, ja, jb, jc, jd int32
	var je, jf, rG, rH, rI, jg, jh, rJ, rK, au, do, ae, ji, jj, rL, rM int32
	var rN, jk, jl, rO, rP, rQ, jm, cp, rR, rS, rT, rU, a4, rV, cq, bQ int32
	var jn, jo, jp, jq, jr, js, rW, rX, rY, jt, ju, af, jv, d9, jw, rZ int32
	var r0, r1, jx, jy, r2, r3, r4, jz, cr, r5, r6, r7, r8, aK, r9, cs int32
	var jA, jB, sa, sb, sc, jC, jD, sd, se, bR, ea, sf, jE, sg, a5, jF int32
	var bS, jG, jH, jI, jJ, jK, dp, jL, sh, si, sj, jM, jN, sk, sl, a6 int32
	var jO, sm, sn, bT, ag, jP, jQ, jR, jS, dq, ct, so, sp, a7, sq, sr int32
	var bU, aL, jT, jU, jV, jW, jX, ss, st, bV, jY, su, sv, bW, bX, jZ int32
	var j0, j1, j2, j3, F, j4, j5, j6, j7, j8, j9, ka, V, kb, kc, aq int32
	var kd, ke, sw, av, kf, sx, sy, kg, kh, ki, sz, sA, a8, kj, sB, kk int32
	var kl, sC, sD, sE, km, kn, ko, kp, kq, kr, ks, kt, sF, sG, bY, y int32
	var ku, kv, kw, z, kx, ky, kz, kA, S, kB, kC, sH, G, kD, sI, sJ int32
	var kE, kF, dr, aw, eb, kG, sK, sL, sM, cu, sN, sO, sP, sQ, ax, sR int32
	var cv, sS, sT, sU, kH, sV, sW, kI, kJ, kK, kL, sX, sY, a9, kM, sZ int32
	var kN, kO, s0, s1, s2, kP, kQ, kR, kS, kT, kU, kV, kW, s3, s4, ba int32
	var s5, s6, bZ, ec, s7, kX, s8, bb, kY, b0, kZ, k0, k1, k2, k3, k4 int32
	var k5, k6, k7, ds, k8, s9, ta, tb, k9, la, tc, td, bc, lb, te, tf int32
	var b1, b2, lc, ld, le, lf, lg, lh, H, li, lj, lk, ll, lm, ln, lo int32
	var n, lp, ed, lq, lr, ls, lt, o, lu, lv, tg, e, lw, th, ti, lx int32
	var ly, tj, tk, lz, lA, lB, tl, tm, lC, ee, cw, ah, lD, lE, tn, to int32
	var tp, lF, lG, tq, tr, ts, lH, cx, tt, tu, tv, tw, ay, tx, cy, ty int32
	var tz, tA, lI, tB, tC, lJ, lK, lL, lM, dt, az, lN, lO, tD, tE, tF int32
	var ef, cz, tG, tH, tI, tJ, aA, tK, cA, tL, tM, tN, lP, tO, tP, lQ int32
	var lR, lS, lT, du, aB, eg, lU, tQ, tR, tS, cB, tT, tU, tV, tW, aC int32
	var tX, cC, tY, tZ, t0, lV, t1, t2, lW, lX, lY, lZ, cD, ai, l1, l2 int32
	var t3, t4, t5, eh, l3, t6, t7, t8, cE, t9, ua, ub, uc, aD, ud, cF int32
	var ue, uf, ug, l4, uh, ui, l5, l6, l7, l8, uj, uk, bd, ul, l9, ma int32
	var um, un, uo, mb, mc, md, me, mf, mg, mh, mi, up, uq, aM, ei, aE int32
	var ej, mj, ur, us, ut, cG, uu, uv, uw, ux, be, uy, cH, b3, mk, ml int32
	var mm, mn, mo, mp, uz, uA, uB, mq, mr, aj, ms, ek, mt, uC, uD, uE int32
	var mu, mv, uF, uG, uH, el, cI, uI, uJ, uK, uL, aN, uM, cJ, mw, mx int32
	var uN, uO, uP, my, mz, ak, mA, em, mB, uQ, uR, uS, mC, mD, uT, uU int32
	var uV, en, cK, uW, uX, uY, uZ, aO, u0, cL, mE, mF, u1, u2, u3, mG int32
	var mH, b4, mI, mJ, u4, u5, u6, mK, mL, eo, mM, mN, O, P, Q, mO int32
	var dv, dw, mP, b5, b6, b7, b8, b9, ep, eq, er, mQ, T, U, mR, p int32
	var q, r, s, mS, cM, cN, cO, t, u, v, w, mT, f, g, h, i int32
	var j, k, mU, mV, cP, cQ, cR, cS, cT, W, X, Y, Z, aa, mW, mX int32
	var cU, cV, cW, cX, es, I, J, K, L, N, mY, mZ, cY, cZ, c0, c1 int32
	var A, B, C, D, m0, m1, ca, cb, cc, dx, dy, dz, m2, m3, bf, bg int32
	var m4, m5, m6, u7, u8, u9, et, eu, m7, m8, c, d, va, m9, vb, vc int32
	var ev, na, dA, vd, nb, nc, ve, vf, vg, vh, vi, vj, nd, ew int32
	var vk, vl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nn, qW, rb, rm, rF, rV, r9, sB, sR, sZ, tx, tK, tX, ud, ul, uy
	_, _ = uM, u0
	ne = m.G0
	b = ne - 256
	m.G0 = b
	nf = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[17])))
	if ex == 0 {
		goto bV
	}
	if ex != l0 {
		goto bW
	}
	ew = 0
K:
	m.G0 = b + 256
	return ew
bV:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ey {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ey + 1
bX:
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[17]))) = l0
	c2 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[18]))) = c2
	dB = 0
	if c2 != 0 {
		goto bY
	}
	c = dB
	d = 1
a:
	va = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[17])))
	if m9 == 0 {
		goto bZ
	}
	vb = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[18])))
	if c^1|base.B2i32(vc == 0) != 0 {
		dA = m9
		goto b0
	}
	ev = m.G1
	Fn4880(m, ev+16336, d, ev+1518)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[17])))
	if na == 0 {
		goto k
	}
	dA = na
b0:
	vd = m.G1
	*(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[17]))) = 0
	nb = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nb {
		goto k
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nc
	if nc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
k:
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[17])))
	if vj != 0 {
		goto b1
	}
	nd = -1
b2:
	ew = nd
	goto K
bW:
	ng = m.G1
	nh = m.G6
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	m.Env.PyErr_SetString(m, ni, ng+96026)
	a = m.M
	ew = -1
	goto K
bY:
	eA = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eA {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = eA + 1
b3:
	eB = m.G1
	eC = m.Env.PyImport_AddModuleRef(m, eB+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[19]))) = eC
	if eC == 0 {
		c = dB
		d = 1
		goto a
	}
	eD = m.G1
	eE = m.Env.PyImport_AddModuleRef(m, eD+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[20]))) = eE
	if eE == 0 {
		c = dB
		d = 1
		goto a
	}
	eF = 0
	dC = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[17])))
	nk = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[19])))
	nl = m.Env.PyObject_SetAttrString(m, nj, dC+80526, nk)
	a = m.M
	if !(eF <= nl) {
		c = eF
		d = 1
		goto a
	}
	nm = m.G7
	dD = *(*int32)(unsafe.Add(a, uint32(nm)))
	if dD&-65536 == 51314688 {
		goto b4
	}
	eG = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dD)>>(uint(eG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dE + 16341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dE + 43845
	eH = b + 48
	nn = m.Env.PyOS_snprintf(m, eH, int32(200), dE+65154, b+eG)
	a = m.M
	eI = 1
	dF = 0
	no = m.Env.PyErr_WarnEx(m, dF, eH, eI)
	a = m.M
	if no < dF {
		c = dF
		d = eI
		goto a
	}
b4:
	eJ = 0
	np = m.G1
	eK = m.Env.PyTuple_New(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[21]))) = eK
	if eK == 0 {
		c = eJ
		d = 1
		goto a
	}
	eL = 0
	eM = m.G1
	eN = m.Env.PyBytes_FromStringAndSize(m, eM+100125, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[22]))) = eN
	if eN == 0 {
		c = eL
		d = 1
		goto a
	}
	eO = 0
	eP = m.G1
	eQ = m.Env.PyUnicode_FromStringAndSize(m, eP+100125, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23]))) = eQ
	if eQ == 0 {
		c = eO
		d = 1
		goto a
	}
	dG = 0
	R = m.Env.PyBytes_FromStringAndSize(m, dG, int32(2258))
	a = m.M
	if R == dG {
		c = dG
		d = 1
		goto a
	}
	cd = R + 16
	eR = 0
	eS = eR
	dH = eR
b5:
	nq = m.G1
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq+398480+dH))))
	bh = eS
	c3 = nr | 65280
	aP = dH + 1
b6:
	if c3&1 == 0 {
		goto b7
	}
	ns = m.G1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ns+398480+aP))))
	*(*uint8)(unsafe.Add(a, uint32(cd+bh))) = uint8(nt)
	eT = 1
	c5 = bh + eT
	c6 = aP + eT
b8:
	if 2258 <= uint32(c5) {
		goto b9
	}
	if c3&512 == 0 {
		eS = c5
		dH = c6
		goto b5
	}
	bh = c5
	c3 = int32(uint32(c3) >> 1)
	aP = c6
	goto b6
b9:
	if c6 != 1574 {
		goto ca
	}
	dM = 0
	dN = dM
	c7 = dM
	dO = dM
cb:
	nx = m.G1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(nx+397824+c7))))
	eY = 0
	c8 = m.Env.PyUnicode_DecodeUTF8(m, cd+dN, eX, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c8
	if c8 == eY {
		c9 = c8
		goto L
	}
	if uint32(dO) < 21 {
		c9 = c8
		goto L
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c9 = ny
L:
	if c9 != 0 {
		goto cc
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eZ {
		goto M
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e0
	if e0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	c = 0
	d = 1
	goto a
b7:
	eU = aP + 2
	nu = m.G1
	eV = nu + 398480 + aP
	eW = int32(*(*int8)(unsafe.Add(a, uint32(eV))))
	dI = eW & 255
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(eV+1))))
	if eW <= -1 {
		goto cd
	}
	dJ = eU
	c4 = ce
	dK = dI
N:
	dL = c4 + 3
	if dL == 0 {
		goto ce
	}
	base.MemoryCopy(m, cd+bh, cd+(bh-(dK+c4))+-3, dL)
ce:
	c5 = dL + bh
	c6 = dJ
	goto b8
cd:
	if !(base.I32_extend8_s(ce) < 0) {
		dJ = eU
		c4 = ce & 31
		dK = ce<<2&384 + dI
		goto N
	}
	nv = m.G1
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(nv+398480+aP+2))))
	dJ = aP + 3
	c4 = nw
	dK = ce<<7&16256 + dI
	goto N
ca:
	u7 = m.G1
	u8 = m.G6
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	m.Env.PyErr_SetString(m, u9, u7+64376)
	a = m.M
	et = 0
	eu = 1
	m7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < m7 {
		c = et
		d = eu
		goto a
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = m8
	if m8 != 0 {
		c = et
		d = eu
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = et
	d = eu
	goto a
cf:
	dP = e1
	da = -52
cg:
	e3 = m.G1
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(e3+398416+da+52))))
	e4 = nA & 127
	e5 = m.Env.PyBytes_FromStringAndSize(m, cd+dP, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3+879604+da+840))) = e5
	if e5 != 0 {
		goto ch
	}
	dQ = 0
	dR = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		c = dQ
		d = dR
		goto a
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		c = dQ
		d = dR
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = dQ
	d = dR
	goto a
cc:
	nz = m.G1
	*(*int32)(unsafe.Add(a, uint32(nz+879604+c7+196))) = c9
	e1 = dN + eX
	e2 = dO + 1
	if e2 != 148 {
		dN = e1
		c7 = c7 + 4
		dO = e2
		goto cb
	}
	goto cf
ci:
	e9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e9 {
		goto O
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fa
	if fa != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	dS = 196
cj:
	db = 0
	dc = 1
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB+879604+dS)))
	nD = m.Env.PyObject_Hash(m, nC)
	a = m.M
	if nD == -1 {
		c = db
		d = dc
		goto a
	}
	fb = dS + 4
	if fb != 840 {
		dS = fb
		goto cj
	}
	nE = m.G1
	fc = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[24]))) = fc
	if fc == 0 {
		c = db
		d = dc
		goto a
	}
	nF = m.G1
	fd = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[25]))) = fd
	if fd == 0 {
		c = db
		d = dc
		goto a
	}
	nG = m.G1
	fe = m.Env.PyLong_FromLong(m, int32(65535))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[26]))) = fe
	if fe == 0 {
		c = db
		d = dc
		goto a
	}
	nH = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = nH
	ff = 1
	cf = m.Env.PyTuple_Pack(m, ff, b)
	a = m.M
	if cf == 0 {
		goto ck
	}
	fg = m.G1
	fh = Fn4860(m, 0, fg+722384, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[27]))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fi {
		dT = fh
		goto cl
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fj
	if fj != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cm:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[27])))
	dT = nJ
cl:
	if dT != 0 {
		fk = dT
		goto P
	}
ck:
	nK = m.Env.PyErr_Occurred(m)
	a = m.M
	if nK == 0 {
		goto cn
	}
	c = 1
	d = ff
	goto a
ch:
	e8 = da + 4
	if e8 != 0 {
		dP = dP + e4
		da = e8
		goto cg
	}
	goto ci
P:
	fl = m.G1
	fm = 0
	fn = Fn4860(m, fk, fl+722472, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[28]))) = fn
	if fn == fm {
		goto co
	}
	fo = m.G1
	fp = 0
	fq = Fn4860(m, fp, fo+722492, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[29]))) = fq
	if fq != 0 {
		goto cp
	}
co:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN != 0 {
		goto e
	}
cp:
	nO = m.Env.PyErr_Occurred(m)
	a = m.M
	if nO != 0 {
		goto e
	}
	nP = m.Env.PyErr_Occurred(m)
	a = m.M
	if nP != 0 {
		goto e
	}
	nQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nQ != 0 {
		goto e
	}
	dU = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[27])))
	fr = 0
	fs = Fn4860(m, nR, dU+723056, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[30]))) = fs
	if fs == fr {
		goto q
	}
	ft = m.G1
	dV = 0
	fu = Fn4860(m, dV, ft+723076, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[31]))) = fu
	if fu == dV {
		goto q
	}
	fv = m.G1
	dW = 0
	fw = Fn4860(m, dW, fv+723096, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[32]))) = fw
	if fw == dW {
		goto q
	}
	fx = m.G1
	fy = 0
	fz = Fn4860(m, fy, fx+723116, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[33]))) = fz
	if fz != 0 {
		goto cq
	}
q:
	nS = m.Env.PyErr_Occurred(m)
	a = m.M
	if nS != 0 {
		goto e
	}
cq:
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[34])))
	if nU == 0 {
		goto cr
	}
	dX = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[17])))
	nW = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[35])))
	nX = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[36])))
	nY = m.Env.PyObject_SetAttr(m, nV, nW, nX)
	a = m.M
	if nY < 0 {
		goto e
	}
cr:
	dY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dY == 0 {
		goto e
	}
	nZ = m.G1
	n0 = m.Env.PyDict_GetItemString(m, dY, nZ+16341)
	a = m.M
	if n0 != 0 {
		goto cs
	}
	fA = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[17])))
	n2 = m.Env.PyDict_SetItemString(m, dY, fA+16341, n1)
	a = m.M
	if n2 < 0 {
		goto e
	}
cs:
	n3 = Fn4861(m)
	a = m.M
	if n3 < 0 {
		goto e
	}
	n4 = Fn4862(m)
	a = m.M
	if n4 < 0 {
		goto e
	}
	n5 = Fn4863(m)
	a = m.M
	if n5 < 0 {
		goto e
	}
	n6 = Fn4864(m)
	a = m.M
	if n6 < 0 {
		goto e
	}
	n7 = Fn4865(m)
	a = m.M
	if n7 < 0 {
		goto e
	}
	n8 = Fn4866(m)
	a = m.M
	if n8 < 0 {
		goto e
	}
	n9 = Fn4867(m)
	a = m.M
	if n9 < 0 {
		goto e
	}
	al = 1
	oa = Fn4868(m)
	a = m.M
	if 0 <= oa {
		goto ct
	}
	c = al
	d = 1
	goto a
cn:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[27])))
	fk = nM
	goto P
e:
	m6 = 1
	c = m6
	d = m6
	goto a
ct:
	dZ = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[37])))
	bi = Fn4869(m, oc, dZ, dZ)
	a = m.M
	if bi == 0 {
		c = al
		d = 3
		goto a
	}
	fB = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[18])))
	oe = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[37])))
	of = m.Env.PyDict_SetItem(m, od, oe, bi)
	a = m.M
	if 0 <= of {
		goto cu
	}
	t = bi
	u = 3
	v = dZ
	w = 0
d:
	mT = 0
	f = t
	g = u
	h = v
	i = mT
	j = mT
	k = w
b:
	mU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mU {
		cP = g
		cQ = h
		cR = i
		cS = j
		cT = k
		goto r
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mV
	if mV != 0 {
		cP = g
		cQ = h
		cR = i
		cS = j
		cT = k
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	cP = g
	cQ = h
	cR = i
	cS = j
	cT = k
r:
	if cR == 0 {
		cU = cP
		cV = cQ
		cW = cS
		cX = cT
		goto s
	}
	W = cP
	X = cQ
	Y = cR
	Z = cS
	aa = cT
j:
	mW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mW {
		cU = W
		cV = X
		cW = Z
		cX = aa
		goto s
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mX
	if mX != 0 {
		cU = W
		cV = X
		cW = Z
		cX = aa
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	cU = W
	cV = X
	cW = Z
	cX = aa
s:
	es = 0
	if cW == es {
		cY = cU
		cZ = cV
		c0 = es
		c1 = cX
		goto t
	}
	I = cU
	J = cV
	K = es
	L = cW
	N = cX
i:
	mY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mY {
		cY = I
		cZ = J
		c0 = K
		c1 = N
		goto t
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mZ
	if mZ != 0 {
		cY = I
		cZ = J
		c0 = K
		c1 = N
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cY = I
	cZ = J
	c0 = K
	c1 = N
t:
	if c1 == 0 {
		ca = cY
		cb = cZ
		cc = c0
		goto o
	}
	A = cY
	B = cZ
	C = c0
	D = c1
f:
	m0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < m0 {
		ca = A
		cb = B
		cc = C
		goto o
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = m1
	if m1 != 0 {
		ca = A
		cb = B
		cc = C
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ca = A
	cb = B
	cc = C
o:
	if cb == 0 {
		bf = ca
		bg = cc
		goto u
	}
	dx = ca
	dy = cb
	dz = cc
cv:
	m2 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < m2 {
		bf = dx
		bg = dz
		goto u
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = m3
	if m3 != 0 {
		bf = dx
		bg = dz
		goto u
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	bf = dx
	bg = dz
u:
	if bg == 0 {
		c = al
		d = bf
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < m4 {
		c = al
		d = bf
		goto a
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = m5
	if m5 != 0 {
		c = al
		d = bf
		goto a
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	c = al
	d = bf
	goto a
cu:
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto Q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
Q:
	d0 = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[38])))
	bj = Fn4869(m, oh, d0, d0)
	a = m.M
	if bj == 0 {
		c = al
		d = 4
		goto a
	}
	fE = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[18])))
	oj = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[38])))
	ok = m.Env.PyDict_SetItem(m, oi, oj, bj)
	a = m.M
	if !(0 <= ok) {
		t = bj
		u = 4
		v = d0
		w = 0
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto R
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fG
	if fG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
R:
	dd = 0
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[39])))
	bk = Fn4869(m, om, dd, dd)
	a = m.M
	if bk == 0 {
		c = al
		d = 5
		goto a
	}
	fH = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[18])))
	oo = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[39])))
	op = m.Env.PyDict_SetItem(m, on, oo, bk)
	a = m.M
	if !(0 <= op) {
		t = bk
		u = 5
		v = dd
		w = 0
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fI {
		goto S
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fJ
	if fJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
S:
	d1 = m.G1
	vk = *(*int64)(unsafe.Add(a, uint32(d1)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(d1)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vl
	oq = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[42])))
	E = Fn4869(m, oq, b+48, 4)
	a = m.M
	if E == 0 {
		c = al
		d = 6
		goto a
	}
	de = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[43])))
	fL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[41])))
	fM = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[44])))
	aF = 6
	fN = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[40])))
	bl = Fn4870(m, E, fN)
	a = m.M
	if bl == 0 {
		cM = E
		cN = aF
		cO = dd
		goto m
	}
	fO = 0
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[18])))
	ot = m.Env.PyDict_SetItem(m, os, fN, bl)
	a = m.M
	if ot < fO {
		p = E
		q = aF
		r = fO
		s = bl
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fP {
		goto T
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fQ
	if fQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
T:
	bm = Fn4870(m, E, fM)
	a = m.M
	if bm == 0 {
		T = E
		U = aF
		goto g
	}
	fR = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[18])))
	ow = m.Env.PyDict_SetItem(m, ov, fM, bm)
	a = m.M
	if ow < fR {
		p = E
		q = aF
		r = fR
		s = bm
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fS {
		goto U
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fT
	if fT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
U:
	bn = Fn4870(m, E, fL)
	a = m.M
	if bn == 0 {
		T = E
		U = aF
		goto g
	}
	fU = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[18])))
	oz = m.Env.PyDict_SetItem(m, oy, fL, bn)
	a = m.M
	if oz < fU {
		p = E
		q = aF
		r = fU
		s = bn
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fV {
		goto V
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fW
	if fW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
V:
	bo = Fn4870(m, E, fK)
	a = m.M
	if bo == 0 {
		T = E
		U = aF
		goto g
	}
	fX = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[18])))
	oC = m.Env.PyDict_SetItem(m, oB, fK, bo)
	a = m.M
	if oC < fX {
		p = E
		q = aF
		r = fX
		s = bo
		goto c
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
W:
	f0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f0 {
		goto X
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f1
	if f1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	d2 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[47])))
	am = Fn4869(m, oF, b+48, 2)
	a = m.M
	if am != 0 {
		goto cw
	}
	c = al
	d = 7
	goto a
m:
	t = cM
	u = cN
	v = cO
	w = 0
	goto d
c:
	mS = 0
	f = p
	g = q
	h = r
	i = s
	j = mS
	k = mS
	goto b
g:
	mR = 0
	t = T
	u = U
	v = mR
	w = mR
	goto d
cw:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[46])))
	df = 7
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[45])))
	bp = Fn4870(m, am, f4)
	a = m.M
	if bp == 0 {
		T = am
		U = df
		goto g
	}
	f5 = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[18])))
	oI = m.Env.PyDict_SetItem(m, oH, f4, bp)
	a = m.M
	if oI < f5 {
		p = am
		q = df
		r = f5
		s = bp
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f6 {
		goto Y
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f7
	if f7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Y:
	bq = Fn4870(m, am, f3)
	a = m.M
	if bq == 0 {
		T = am
		U = df
		goto g
	}
	f8 = 0
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[18])))
	oL = m.Env.PyDict_SetItem(m, oK, f3, bq)
	a = m.M
	if oL < f8 {
		p = am
		q = df
		r = f8
		s = bq
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f9 {
		goto Z
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ga
	if ga != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
Z:
	gb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gb {
		goto aa
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gc
	if gc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	gd = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[49])))
	aQ = Fn4869(m, oN, b+48, 1)
	a = m.M
	if aQ == 0 {
		c = 1
		d = 8
		goto a
	}
	ge = 8
	oO = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[48])))
	br = Fn4870(m, aQ, gf)
	a = m.M
	if br == 0 {
		T = aQ
		U = ge
		goto g
	}
	gg = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[18])))
	oR = m.Env.PyDict_SetItem(m, oQ, gf, br)
	a = m.M
	if oR < gg {
		p = aQ
		q = ge
		r = gg
		s = br
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gh {
		goto ab
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gi
	if gi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ab:
	gj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ac:
	d3 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[52])))
	an = Fn4869(m, oU, b+48, 2)
	a = m.M
	if an == 0 {
		c = 1
		d = 9
		goto a
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[51])))
	dg = 9
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[50])))
	bs = Fn4870(m, an, gn)
	a = m.M
	if bs == 0 {
		T = an
		U = dg
		goto g
	}
	gp = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[18])))
	oX = m.Env.PyDict_SetItem(m, oW, gn, bs)
	a = m.M
	if oX < gp {
		p = an
		q = dg
		r = gp
		s = bs
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gq {
		goto ad
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gr
	if gr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ad:
	bt = Fn4870(m, an, gm)
	a = m.M
	if bt == 0 {
		T = an
		U = dg
		goto g
	}
	gs = 0
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[18])))
	o0 = m.Env.PyDict_SetItem(m, oZ, gm, bt)
	a = m.M
	if o0 < gs {
		p = an
		q = dg
		r = gs
		s = bt
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ae:
	gv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gv {
		goto af
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gw
	if gw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
af:
	bu = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[58])))
	x = Fn4869(m, o6, b+48, 5)
	a = m.M
	if x == 0 {
		c = 1
		d = 10
		goto a
	}
	cg = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[57])))
	gy = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[56])))
	gz = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[55])))
	gA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[54])))
	ao = 10
	gB = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[53])))
	bv = Fn4870(m, x, gB)
	a = m.M
	if bv == 0 {
		T = x
		U = ao
		goto g
	}
	gC = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[18])))
	o9 = m.Env.PyDict_SetItem(m, o8, gB, bv)
	a = m.M
	if o9 < gC {
		p = x
		q = ao
		r = gC
		s = bv
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gD {
		goto ag
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gE
	if gE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ag:
	bw = Fn4870(m, x, gA)
	a = m.M
	if bw == 0 {
		T = x
		U = ao
		goto g
	}
	gF = 0
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[18])))
	pc = m.Env.PyDict_SetItem(m, pb, gA, bw)
	a = m.M
	if pc < gF {
		p = x
		q = ao
		r = gF
		s = bw
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gG {
		goto ah
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gH
	if gH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ah:
	bx = Fn4870(m, x, gz)
	a = m.M
	if bx == 0 {
		T = x
		U = ao
		goto g
	}
	gI = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[18])))
	pf = m.Env.PyDict_SetItem(m, pe, gz, bx)
	a = m.M
	if pf < gI {
		p = x
		q = ao
		r = gI
		s = bx
		goto c
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gJ {
		goto ai
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gK
	if gK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ai:
	by = Fn4870(m, x, gy)
	a = m.M
	if by == 0 {
		T = x
		U = ao
		goto g
	}
	gL = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[18])))
	pi = m.Env.PyDict_SetItem(m, ph, gy, by)
	a = m.M
	if pi < gL {
		p = x
		q = ao
		r = gL
		s = by
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gM {
		goto aj
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gN
	if gN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bz = Fn4870(m, x, gx)
	a = m.M
	if bz == 0 {
		T = x
		U = ao
		goto g
	}
	gO = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[18])))
	pl = m.Env.PyDict_SetItem(m, pk, gx, bz)
	a = m.M
	if pl < gO {
		p = x
		q = ao
		r = gO
		s = bz
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gP {
		goto ak
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gQ
	if gQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ak:
	gR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gR {
		goto al
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gS
	if gS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	dh = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[59])))
	bA = Fn4869(m, pn, dh, dh)
	a = m.M
	if bA == 0 {
		c = 1
		d = 12
		goto a
	}
	gT = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[18])))
	pp = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[60])))
	pq = m.Env.PyDict_SetItem(m, po, pp, bA)
	a = m.M
	if !(0 <= pq) {
		t = bA
		u = 12
		v = dh
		w = 0
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gU {
		goto am
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gV
	if gV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
am:
	gW = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[62])))
	aR = Fn4869(m, ps, b+48, 1)
	a = m.M
	if aR == 0 {
		c = 1
		d = 14
		goto a
	}
	gX = 14
	pt = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[61])))
	bB = Fn4870(m, aR, gY)
	a = m.M
	if bB == 0 {
		cM = aR
		cN = gX
		cO = dh
		goto m
	}
	gZ = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[18])))
	pw = m.Env.PyDict_SetItem(m, pv, gY, bB)
	a = m.M
	if pw < gZ {
		p = aR
		q = gX
		r = gZ
		s = bB
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g0 {
		goto an
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g1
	if g1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
an:
	g2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g2 {
		goto ao
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g3
	if g3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ao:
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[39])))
	aG = Fn4871(m, py)
	a = m.M
	if aG == 0 {
		c = 1
		d = 16
		goto a
	}
	pz = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[63])))
	pA = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if g5 == 0 {
		goto cx
	}
	pB = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, aG, g4)
	a = m.M
	aS = pB
cy:
	if aS != 0 {
		goto cz
	}
	g6 = 0
	t = aG
	u = 16
	v = g6
	w = g6
	goto d
cx:
	pC = m.Env.PyObject_GetAttr(m, aG, g4)
	a = m.M
	aS = pC
	goto cy
cz:
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g7 {
		goto ap
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g8
	if g8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ap:
	di = 0
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[64])))
	pF = m.Env.PyObject_RichCompare(m, aS, pE, int32(5))
	a = m.M
	g9 = Fn4872(m, pF)
	a = m.M
	if di <= g9 {
		goto cA
	}
	O = 16
	P = aS
	Q = di
h:
	mO = 0
	W = O
	X = mO
	Y = P
	Z = Q
	aa = mO
	goto j
v:
	mQ = 0
	W = ep
	X = mQ
	Y = eq
	Z = mQ
	aa = er
	goto j
l:
	f = b5
	g = b6
	h = b7
	i = b8
	j = b9
	k = 0
	goto b
aq:
	c = 1
	d = 29
	goto a
p:
	mP = 0
	A = dv
	B = mP
	C = mP
	D = dw
	goto f
ar:
	c = 1
	d = 53
	goto a
as:
	c = 1
	d = 57
	goto a
cA:
	ha = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ha {
		goto at
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hb
	if hb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
at:
	if g9 == 0 {
		goto cB
	}
	hc = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pG
	pH = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[66])))
	aT = Fn4869(m, pH, b+48, 1)
	a = m.M
	if aT != 0 {
		goto cC
	}
	c = 1
	d = 17
	goto a
n:
	hF = 25
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[56])))
	ch = Fn4871(m, p5)
	a = m.M
	if ch != 0 {
		goto cD
	}
	c = 1
	d = hF
	goto a
au:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	goto n
cB:
	hq = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[67])))
	aV = Fn4869(m, pT, b+48, 1)
	a = m.M
	if aV != 0 {
		goto cE
	}
	c = 1
	d = 20
	goto a
cC:
	pI = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[65])))
	bC = Fn4870(m, aT, hd)
	a = m.M
	if bC == 0 {
		O = 17
		P = aT
		Q = di
		goto h
	}
	he = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[18])))
	pL = m.Env.PyDict_SetItem(m, pK, hd, bC)
	a = m.M
	if !(he <= pL) {
		p = bC
		q = 17
		r = he
		s = aT
		goto c
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hf {
		goto av
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hg
	if hg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
av:
	hh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hh {
		goto aw
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hi
	if hi != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aw:
	hj = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[58])))
	aU = Fn4869(m, pN, b+48, 1)
	a = m.M
	if aU == 0 {
		c = 1
		d = 18
		goto a
	}
	pO = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[68])))
	bD = Fn4870(m, aU, hk)
	a = m.M
	if bD == 0 {
		O = 18
		P = aU
		Q = 0
		goto h
	}
	hl = 0
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[18])))
	pR = m.Env.PyDict_SetItem(m, pQ, hk, bD)
	a = m.M
	if !(hl <= pR) {
		p = bD
		q = 18
		r = hl
		s = aU
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hm {
		goto ax
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hn
	if hn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ax:
	ho = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ho {
		goto n
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hp
	if hp == 0 {
		hE = aU
		goto au
	}
	goto n
cE:
	pU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[65])))
	bE = Fn4870(m, aV, hr)
	a = m.M
	if bE == 0 {
		O = 20
		P = aV
		Q = di
		goto h
	}
	hs = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[18])))
	pX = m.Env.PyDict_SetItem(m, pW, hr, bE)
	a = m.M
	if !(hs <= pX) {
		p = bE
		q = 20
		r = hs
		s = aV
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ht {
		goto ay
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hu
	if hu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ay:
	hv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hv {
		goto az
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hw
	if hw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
az:
	hx = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[69])))
	aW = Fn4869(m, pZ, b+48, 1)
	a = m.M
	if aW == 0 {
		c = 1
		d = 22
		goto a
	}
	p0 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[68])))
	bF = Fn4870(m, aW, hy)
	a = m.M
	if bF == 0 {
		O = 22
		P = aW
		Q = 0
		goto h
	}
	hz = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[18])))
	p3 = m.Env.PyDict_SetItem(m, p2, hy, bF)
	a = m.M
	if !(hz <= p3) {
		p = bF
		q = 22
		r = hz
		s = aW
		goto c
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hA {
		goto aA
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hB
	if hB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aA:
	hC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hC {
		goto n
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hD
	if hD != 0 {
		goto n
	}
	hE = aW
	goto au
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p7
	bG = Fn4873(m, ch, b+52, -2147483647)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hG {
		goto aB
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hH
	if hH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aB:
	if bG == 0 {
		c = 1
		d = hF
		goto a
	}
	dj = 0
	hI = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[18])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[70])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, bG)
	a = m.M
	if !(dj <= qa) {
		ep = 25
		eq = bG
		er = dj
		goto v
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hJ {
		goto aC
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hK
	if hK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aC:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[41])))
	ap = Fn4871(m, qc)
	a = m.M
	if ap == 0 {
		c = 1
		d = 26
		goto a
	}
	hL = 26
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[44])))
	aX = Fn4871(m, qe)
	a = m.M
	if aX == 0 {
		ep = hL
		eq = ap
		er = dj
		goto v
	}
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[70])))
	bH = Fn4871(m, qg)
	a = m.M
	if bH == 0 {
		W = hL
		X = 0
		Y = ap
		Z = aX
		aa = dj
		goto j
	}
	bI = Fn4874(m, aX, bH)
	a = m.M
	if bI == 0 {
		b5 = bH
		b6 = 26
		b7 = 0
		b8 = ap
		b9 = aX
		goto l
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hM {
		goto aD
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hN
	if hN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	hO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hO {
		goto aE
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hP
	if hP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	qh = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qh
	bJ = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bJ == 0 {
		ep = 26
		eq = ap
		er = bI
		goto v
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hQ {
		goto aF
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hR
	if hR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aF:
	bK = Fn4874(m, ap, bJ)
	a = m.M
	if bK == 0 {
		p = bJ
		q = 26
		r = 0
		s = ap
		goto c
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hS {
		goto aG
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hT
	if hT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	hU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hU {
		goto aH
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hV
	if hV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aH:
	hW = 0
	hX = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[18])))
	qj = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[71])))
	qk = m.Env.PyDict_SetItem(m, qi, qj, bK)
	a = m.M
	if !(hW <= qk) {
		A = 26
		B = hW
		C = 0
		D = bK
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hY {
		goto aI
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hZ
	if hZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aI:
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[38])))
	aH = Fn4871(m, qm)
	a = m.M
	if aH == 0 {
		goto aq
	}
	qn = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[72])))
	qo = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if h1 == 0 {
		goto cF
	}
	qp = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, aH, h0)
	a = m.M
	aI = qp
cG:
	if aI != 0 {
		goto cH
	}
	O = 29
	P = aH
	Q = 0
	goto h
cF:
	qq = m.Env.PyObject_GetAttr(m, aH, h0)
	a = m.M
	aI = qq
	goto cG
cH:
	h2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h2 {
		goto aJ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h3
	if h3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[38])))
	aJ = Fn4871(m, qs)
	a = m.M
	if aJ != 0 {
		goto cI
	}
	li = 32
	lj = 0
	lk = aI
cJ:
	ll = 0
	I = li
	J = ll
	K = lj
	L = lk
	N = ll
	goto i
aK:
	O = mM
	P = mN
	Q = 0
	goto h
cK:
	lr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lr {
		goto aL
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ls
	if ls != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	lt = 0
	o = Fn4879(m, n)
	a = m.M
	if o != 0 {
		goto cL
	}
	t = n
	u = 83
	v = H
	w = lt
	goto d
aM:
	I = lp
	J = ed
	K = lq
	L = ed
	N = 0
	goto i
cM:
	lm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lm {
		goto aN
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ln
	if ln != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aN:
	lo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lo {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = lo + 1
cN:
	n = Fn4878(m, H)
	a = m.M
	if n != 0 {
		goto cK
	}
	lp = lh
	ed = H
	lq = lg
	goto aM
cI:
	qt = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[73])))
	qu = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(qu)+72))
	if h5 == 0 {
		goto cO
	}
	qv = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, aJ, h4)
	a = m.M
	bL = qv
cP:
	if bL != 0 {
		goto cQ
	}
	O = 32
	P = aJ
	Q = aI
	goto h
cO:
	qw = m.Env.PyObject_GetAttr(m, aJ, h4)
	a = m.M
	bL = qw
	goto cP
cQ:
	h6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h6 {
		goto aO
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h7
	if h7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = Fn4873(m, aI, b+52, -2147483646)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h8 {
		goto aP
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h9
	if h9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aP:
	ia = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ia {
		goto aQ
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ib
	if ib != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	if bM == 0 {
		goto aq
	}
	ic = 0
	id = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[18])))
	qA = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[75])))
	qB = m.Env.PyDict_SetItem(m, qz, qA, bM)
	a = m.M
	if !(ic <= qB) {
		A = 29
		B = ic
		C = 0
		D = bM
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ie {
		goto aR
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ig
	if ig != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aR:
	ih = 0
	d4 = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[21])))
	ii = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[76])))
	qD = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[77])))
	l = Fn4875(m, ih, qC, ii, ii, qD)
	a = m.M
	if l == 0 {
		c = 1
		d = 37
		goto a
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		A = 37
		B = ih
		C = 0
		D = l
		goto f
	}
	ij = 0
	d5 = 37
	ik = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[78])))
	qF = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[79])))
	qG = m.Env.PyDict_SetItem(m, ab, qE, qF)
	a = m.M
	if !(ij <= qG) {
		I = d5
		J = 0
		K = ij
		L = ab
		N = l
		goto i
	}
	il = 0
	im = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[80])))
	qI = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[81])))
	qJ = m.Env.PyDict_SetItem(m, ab, qH, qI)
	a = m.M
	if !(il <= qJ) {
		I = d5
		J = 0
		K = il
		L = ab
		N = l
		goto i
	}
	qK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qL = m.G11
	qM = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[82])))
	if qK != qL {
		goto cR
	}
	qN = m.Env.PyDict_SetItem(m, l, in, ab)
	a = m.M
	io = qN
cS:
	ip = 0
	if ip <= io {
		goto cT
	}
	I = d5
	J = 0
	K = ip
	L = ab
	N = l
	goto i
cR:
	qO = m.Env.PyObject_SetItem(m, l, in, ab)
	a = m.M
	io = qO
	goto cS
cT:
	iq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iq {
		goto aS
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ir
	if ir != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aS:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		dv = 41
		dw = l
		goto p
	}
	is = 0
	it = 41
	iu = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[83])))
	qQ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[79])))
	qR = m.Env.PyDict_SetItem(m, ar, qP, qQ)
	a = m.M
	if qR < is {
		t = ar
		u = it
		v = is
		w = l
		goto d
	}
	d6 = 0
	ci = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[84])))
	qT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[77])))
	qU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[18])))
	qV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[85])))
	aY = Fn4876(m, ci+722176, d6, qS, qT, qU, qV)
	a = m.M
	if aY == d6 {
		t = ar
		u = it
		v = d6
		w = l
		goto d
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = ar
	cj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cj + 1
	if cj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cj
	if cj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iv
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	aZ = Fn4873(m, qY, b+52, -2147483647)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iw {
		goto aT
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ix
	if ix != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aT:
	if aZ == 0 {
		A = 41
		B = iv
		C = 0
		D = l
		goto f
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q0 = m.G11
	q1 = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[87])))
	if qZ != q0 {
		goto cU
	}
	q2 = m.Env.PyDict_SetItem(m, l, iy, aZ)
	a = m.M
	iz = q2
cV:
	iA = 0
	if iA <= iz {
		goto cW
	}
	I = 41
	J = 0
	K = iA
	L = aZ
	N = l
	goto i
cU:
	q3 = m.Env.PyObject_SetItem(m, l, iy, aZ)
	a = m.M
	iz = q3
	goto cV
cW:
	iB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iB {
		goto aU
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iC
	if iC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aU:
	dk = 45
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		dv = dk
		dw = l
		goto p
	}
	iD = 0
	iE = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[83])))
	q5 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[88])))
	q6 = m.Env.PyDict_SetItem(m, as, q4, q5)
	a = m.M
	if q6 < iD {
		A = dk
		B = as
		C = iD
		D = l
		goto f
	}
	d7 = 0
	ck = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[89])))
	q8 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[77])))
	q9 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[18])))
	ra = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[90])))
	a0 = Fn4876(m, ck+722192, d7, q7, q8, q9, ra)
	a = m.M
	if a0 == d7 {
		A = dk
		B = as
		C = d7
		D = l
		goto f
	}
	rb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = as
	cl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cl {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cl + 1
	if cl == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cl
	if cl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iF
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	a1 = Fn4873(m, rd, b+52, -2147483647)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iG {
		goto aV
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iH
	if iH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aV:
	if a1 == 0 {
		A = dk
		B = iF
		C = 0
		D = l
		goto f
	}
	re = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rf = m.G11
	rg = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[91])))
	if re != rf {
		goto cX
	}
	rh = m.Env.PyDict_SetItem(m, l, iI, a1)
	a = m.M
	iJ = rh
cY:
	iK = 0
	if iK <= iJ {
		goto cZ
	}
	I = 45
	J = 0
	K = iK
	L = a1
	N = l
	goto i
cX:
	ri = m.Env.PyObject_SetItem(m, l, iI, a1)
	a = m.M
	iJ = ri
	goto cY
cZ:
	iL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iL {
		goto aW
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iM
	if iM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aW:
	iN = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[21])))
	rk = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[76])))
	rl = m.G8
	ac = Fn4877(m, rl, rk, rj, l)
	a = m.M
	if ac == 0 {
		dv = 37
		dw = l
		goto p
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	dl = 36
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[48])))
	bN = Fn4871(m, ro)
	a = m.M
	if bN == 0 {
		iO = 0
		I = dl
		J = iO
		K = iO
		L = ac
		N = l
		goto i
	}
	iP = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iP
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	rp = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[92])))
	if a2 == dm {
		I = dl
		J = dm
		K = bN
		L = ac
		N = l
		goto i
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iQ {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = iQ + 1
c0:
	cm = m.Env.PyObject_Vectorcall(m, bN, b+52, int32(-2147483648), a2)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iR {
		goto aX
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iS
	if iS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aX:
	iT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iT {
		goto aY
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iU
	if iU != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aY:
	if cm == 0 {
		I = dl
		J = dm
		K = 0
		L = ac
		N = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iV
	bO = Fn4873(m, cm, b+52, -2147483647)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iW {
		goto aZ
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iX
	if iX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aZ:
	if bO == 0 {
		I = dl
		J = 0
		K = iV
		L = ac
		N = l
		goto i
	}
	iY = 0
	iZ = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[18])))
	rr = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[76])))
	rs = m.Env.PyDict_SetItem(m, rq, rr, bO)
	a = m.M
	if !(iY <= rs) {
		f = bO
		g = 37
		h = iY
		i = 0
		j = ac
		k = l
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < i0 {
		goto a0
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = i1
	if i1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a0:
	i2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i2 {
		goto a1
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i3
	if i3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a1:
	i4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i4 {
		goto a2
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i5
	if i5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a2:
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[57])))
	at = Fn4871(m, ru)
	a = m.M
	if at == 0 {
		goto ar
	}
	dn = 53
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		T = at
		U = dn
		goto g
	}
	i6 = 0
	i7 = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[93])))
	rw = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[94])))
	rx = m.Env.PyDict_SetItem(m, ad, rv, rw)
	a = m.M
	if rx < i6 {
		t = at
		u = dn
		v = ad
		w = i6
		goto d
	}
	i8 = 0
	i9 = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[83])))
	rz = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[95])))
	rA = m.Env.PyDict_SetItem(m, ad, ry, rz)
	a = m.M
	if rA < i8 {
		t = at
		u = dn
		v = ad
		w = i8
		goto d
	}
	d8 = 0
	cn = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[96])))
	rC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[77])))
	rD = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[18])))
	rE = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[97])))
	a3 = Fn4876(m, cn+722208, d8, rB, rC, rD, rE)
	a = m.M
	if a3 == d8 {
		t = at
		u = dn
		v = ad
		w = d8
		goto d
	}
	rF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = ad
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = co + 1
	if co == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	bP = Fn4873(m, at, b+52, -2147483647)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ja {
		goto a3
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jb
	if jb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a3:
	jc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jc {
		goto a4
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jd
	if jd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a4:
	if bP == 0 {
		goto ar
	}
	je = 0
	jf = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[18])))
	rH = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[96])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, bP)
	a = m.M
	if !(je <= rI) {
		A = 53
		B = je
		C = 0
		D = bP
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jg {
		goto a5
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jh
	if jh != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a5:
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[57])))
	au = Fn4871(m, rK)
	a = m.M
	if au == 0 {
		goto as
	}
	do = 57
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		mM = do
		mN = au
		goto aK
	}
	ji = 0
	jj = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[93])))
	rM = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[53])))
	rN = m.Env.PyDict_SetItem(m, ae, rL, rM)
	a = m.M
	if !(ji <= rN) {
		W = do
		X = 0
		Y = au
		Z = ae
		aa = ji
		goto j
	}
	jk = 0
	jl = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[83])))
	rP = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[98])))
	rQ = m.Env.PyDict_SetItem(m, ae, rO, rP)
	a = m.M
	if !(jk <= rQ) {
		W = do
		X = 0
		Y = au
		Z = ae
		aa = jk
		goto j
	}
	jm = 0
	cp = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[96])))
	rS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[77])))
	rT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[18])))
	rU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[99])))
	a4 = Fn4876(m, cp+722224, jm, rR, rS, rT, rU)
	a = m.M
	if a4 == 0 {
		W = do
		X = 0
		Y = au
		Z = ae
		aa = jm
		goto j
	}
	rV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = ae
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq + 1
	if cq == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	bQ = Fn4873(m, au, b+52, -2147483647)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jn {
		goto a6
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jo
	if jo != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a6:
	jp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jp {
		goto a7
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jq
	if jq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a7:
	if bQ == 0 {
		goto as
	}
	jr = 0
	js = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[18])))
	rX = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[96])))
	rY = m.Env.PyDict_SetItem(m, rW, rX, bQ)
	a = m.M
	if !(jr <= rY) {
		A = 57
		B = jr
		C = 0
		D = bQ
		goto f
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jt {
		goto a8
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ju
	if ju != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a8:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		c = 1
		d = 61
		goto a
	}
	jv = 0
	d9 = 61
	jw = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[93])))
	r0 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[53])))
	r1 = m.Env.PyDict_SetItem(m, af, rZ, r0)
	a = m.M
	if !(jv <= r1) {
		A = d9
		B = jv
		C = 0
		D = af
		goto f
	}
	jx = 0
	jy = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[83])))
	r3 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[53])))
	r4 = m.Env.PyDict_SetItem(m, af, r2, r3)
	a = m.M
	if !(jx <= r4) {
		A = d9
		B = jx
		C = 0
		D = af
		goto f
	}
	jz = 0
	cr = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[96])))
	r6 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[77])))
	r7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	r8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[100])))
	aK = Fn4876(m, cr+722240, jz, r5, r6, r7, r8)
	a = m.M
	if aK == 0 {
		A = d9
		B = jz
		C = 0
		D = af
		goto f
	}
	r9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = af
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	if cs == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	jA = 0
	jB = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[18])))
	sb = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[96])))
	sc = m.Env.PyDict_SetItem(m, sa, sb, aK)
	a = m.M
	if !(jA <= sc) {
		O = 61
		P = aK
		Q = jA
		goto h
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jC {
		goto a9
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jD
	if jD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a9:
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[56])))
	bR = Fn4871(m, se)
	a = m.M
	if bR == 0 {
		c = 1
		d = 68
		goto a
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	sf = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sf
	jE = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sg
	a5 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[102])))
	if a5 == ea {
		jK = bR
		goto c1
	}
	jF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jF {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = jF + 1
c2:
	bS = m.Env.PyObject_Vectorcall(m, bR, b+52, int32(-2147483647), a5)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jG {
		goto ba
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jH
	if jH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ba:
	jI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jI {
		goto bb
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jJ
	if jJ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bb:
	if bS != 0 {
		goto c3
	}
	jK = 0
c1:
	ca = 68
	cb = jK
	cc = ea
	goto o
c3:
	dp = 0
	jL = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[18])))
	si = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[101])))
	sj = m.Env.PyDict_SetItem(m, sh, si, bS)
	a = m.M
	if !(dp <= sj) {
		O = 68
		P = bS
		Q = dp
		goto h
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jM {
		goto bc
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jN
	if jN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bc:
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[44])))
	a6 = Fn4871(m, sl)
	a = m.M
	if a6 == 0 {
		c = 1
		d = 72
		goto a
	}
	jO = 72
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[101])))
	bT = Fn4871(m, sn)
	a = m.M
	if bT == 0 {
		O = jO
		P = a6
		Q = dp
		goto h
	}
	ag = Fn4874(m, a6, bT)
	a = m.M
	if ag == 0 {
		W = jO
		X = bT
		Y = a6
		Z = dp
		aa = 0
		goto j
	}
	jP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jP {
		goto bd
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jQ
	if jQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	jR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jR {
		goto be
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jS
	if jS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
be:
	dq = 0
	ct = 72
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[45])))
	a7 = Fn4871(m, sp)
	a = m.M
	if a7 == 0 {
		p = ag
		q = ct
		r = 0
		s = dq
		goto c
	}
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[101])))
	bU = Fn4871(m, sr)
	a = m.M
	if bU == 0 {
		p = ag
		q = ct
		r = a7
		s = dq
		goto c
	}
	aL = Fn4874(m, a7, bU)
	a = m.M
	if aL == 0 {
		jT = 0
		f = ag
		g = ct
		h = a7
		i = bU
		j = jT
		k = jT
		goto b
	}
	jU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jU {
		goto bf
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jV
	if jV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bf:
	jW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jW {
		goto bg
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jX
	if jX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bg:
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[55])))
	bV = Fn4871(m, st)
	a = m.M
	if bV == 0 {
		jY = 0
		f = ag
		g = ct
		h = jY
		i = dq
		j = jY
		k = aL
		goto b
	}
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[101])))
	bW = Fn4871(m, sv)
	a = m.M
	if bW != 0 {
		goto c4
	}
	jZ = 0
c5:
	f = ag
	g = ct
	h = jZ
	i = bV
	j = 0
	k = aL
	goto b
c6:
	j0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < j0 {
		goto bh
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j1
	if j1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bh:
	j2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < j2 {
		goto bi
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = j3
	if j3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	F = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if F != 0 {
		goto c7
	}
	f = ag
	g = 71
	h = 0
	i = dq
	j = bX
	k = aL
	goto b
c4:
	bX = Fn4874(m, bV, bW)
	a = m.M
	if bX != 0 {
		goto c6
	}
	jZ = bW
	goto c5
c7:
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < j4 {
		goto bj
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j5
	if j5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bj:
	j6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j6 {
		goto bk
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j7
	if j7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bk:
	j8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < j8 {
		goto bl
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = j9
	if j9 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bl:
	ka = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ka {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ka + 1
c8:
	V = Fn4878(m, F)
	a = m.M
	if V == 0 {
		lp = 71
		ed = F
		lq = 0
		goto aM
	}
	kb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kb {
		goto bm
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kc
	if kc != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	aq = Fn4879(m, V)
	a = m.M
	if aq == 0 {
		A = 71
		B = F
		C = 0
		D = V
		goto f
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[103])))
	sw = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[77])))
	av = Fn4875(m, aq, V, ke, ke, sw)
	a = m.M
	if av == 0 {
		I = 71
		J = F
		K = 0
		L = aq
		N = V
		goto i
	}
	if V == F {
		goto c9
	}
	kf = 0
	sx = m.G1
	sy = m.Env.PyDict_SetItemString(m, av, sx+80962, F)
	a = m.M
	if !(kf <= sy) {
		f = av
		g = 71
		h = F
		i = kf
		j = aq
		k = V
		goto b
	}
c9:
	kg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kg {
		goto bn
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kh
	if kh != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bn:
	ki = 71
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[103])))
	a8 = Fn4877(m, aq, sA, V, av)
	a = m.M
	if a8 == 0 {
		kj = 0
		f = av
		g = ki
		h = kj
		i = kj
		j = aq
		k = V
		goto b
	}
	sB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	kk = 0
	kl = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[18])))
	sD = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[103])))
	sE = m.Env.PyDict_SetItem(m, sC, sD, a8)
	a = m.M
	if sE < kk {
		f = av
		g = ki
		h = a8
		i = kk
		j = aq
		k = V
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < km {
		goto bo
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kn
	if kn != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bo:
	ko = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ko {
		goto bp
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kp
	if kp != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bp:
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		goto bq
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	ks = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ks {
		goto br
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kt
	if kt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
br:
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[55])))
	bY = Fn4871(m, sG)
	a = m.M
	if bY == 0 {
		c = 1
		d = 76
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if y == 0 {
		dv = 76
		dw = bY
		goto p
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ku {
		goto bs
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kv
	if kv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bs:
	kw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kw {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kw + 1
da:
	z = Fn4878(m, y)
	a = m.M
	if z == 0 {
		kx = 0
		I = 76
		J = kx
		K = kx
		L = y
		N = y
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ky {
		goto bt
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kz
	if kz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bt:
	kA = 0
	S = Fn4879(m, z)
	a = m.M
	if S == 0 {
		b5 = z
		b6 = 76
		b7 = 0
		b8 = kA
		b9 = y
		goto l
	}
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[104])))
	sH = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[77])))
	G = Fn4875(m, S, z, kC, kC, sH)
	a = m.M
	if G == 0 {
		f = z
		g = 76
		h = 0
		i = kA
		j = y
		k = S
		goto b
	}
	if z == y {
		goto db
	}
	kD = 0
	sI = m.G1
	sJ = m.Env.PyDict_SetItemString(m, G, sI+80962, y)
	a = m.M
	if !(kD <= sJ) {
		f = z
		g = 76
		h = G
		i = kD
		j = y
		k = S
		goto b
	}
db:
	kE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kE {
		goto bu
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kF
	if kF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bu:
	dr = 77
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		t = z
		u = dr
		v = G
		w = S
		goto d
	}
	eb = 0
	kG = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[83])))
	sL = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[105])))
	sM = m.Env.PyDict_SetItem(m, aw, sK, sL)
	a = m.M
	if sM < eb {
		f = z
		g = dr
		h = G
		i = eb
		j = aw
		k = S
		goto b
	}
	cu = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[106])))
	sO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[77])))
	sP = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[18])))
	sQ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[107])))
	ax = Fn4876(m, cu+722256, 8, sN, sO, sP, sQ)
	a = m.M
	if ax == 0 {
		f = z
		g = dr
		h = G
		i = eb
		j = aw
		k = S
		goto b
	}
	sR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = aw
	cv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cv {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cv + 1
	if cv == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	sS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	sT = m.G11
	sU = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[108])))
	if sS != sT {
		goto dc
	}
	sV = m.Env.PyDict_SetItem(m, G, kH, ax)
	a = m.M
	kI = sV
dd:
	kJ = 0
	if kJ <= kI {
		goto de
	}
	f = z
	g = dr
	h = G
	i = ax
	j = kJ
	k = S
	goto b
dc:
	sW = m.Env.PyObject_SetItem(m, G, kH, ax)
	a = m.M
	kI = sW
	goto dd
de:
	kK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kK {
		goto bv
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kL
	if kL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bv:
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[104])))
	a9 = Fn4877(m, S, sY, z, G)
	a = m.M
	if a9 == 0 {
		kM = 0
		f = z
		g = 76
		h = G
		i = kM
		j = kM
		k = S
		goto b
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	kN = 0
	kO = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[18])))
	s1 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[104])))
	s2 = m.Env.PyDict_SetItem(m, s0, s1, a9)
	a = m.M
	if !(kN <= s2) {
		f = z
		g = 76
		h = G
		i = a9
		j = kN
		k = S
		goto b
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kP {
		goto bw
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kQ
	if kQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bw:
	kR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kR {
		goto bx
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kS
	if kS != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bx:
	kT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kT {
		goto by
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kU
	if kU != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
by:
	kV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kV {
		goto bz
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kW
	if kW != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bz:
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[56])))
	ba = Fn4871(m, s4)
	a = m.M
	if ba == 0 {
		c = 1
		d = 80
		goto a
	}
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[104])))
	bZ = Fn4871(m, s6)
	a = m.M
	if bZ == 0 {
		dx = 80
		dy = ba
		dz = 0
		goto cv
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	s7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	kX = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s8
	bb = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[110])))
	if bb == ec {
		k6 = ba
		k7 = bZ
		goto df
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = kY + 1
dg:
	b0 = m.Env.PyObject_Vectorcall(m, ba, b+48|4, int32(-2147483647), bb)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kZ {
		goto bA
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = k0
	if k0 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bA:
	k1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k1 {
		goto bB
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k2
	if k2 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bB:
	k3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k3 {
		goto bC
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = k4
	if k4 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bC:
	if b0 != 0 {
		goto dh
	}
	k5 = 0
	k6 = k5
	k7 = k5
df:
	cP = 80
	cQ = k6
	cR = k7
	cS = 0
	cT = ec
	goto r
dh:
	ds = 0
	k8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[18])))
	ta = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[109])))
	tb = m.Env.PyDict_SetItem(m, s9, ta, b0)
	a = m.M
	if !(ds <= tb) {
		t = b0
		u = 80
		v = 0
		w = ds
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < k9 {
		goto bD
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = la
	if la != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bD:
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[54])))
	bc = Fn4871(m, td)
	a = m.M
	if bc == 0 {
		c = 1
		d = 83
		goto a
	}
	lb = 83
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[109])))
	b1 = Fn4871(m, tf)
	a = m.M
	if b1 == 0 {
		t = bc
		u = lb
		v = 0
		w = ds
		goto d
	}
	b2 = Fn4874(m, bc, b1)
	a = m.M
	if b2 == 0 {
		t = bc
		u = lb
		v = b1
		w = ds
		goto d
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lc {
		goto bE
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ld
	if ld != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bE:
	le = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < le {
		goto bF
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lf
	if lf != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	lg = 0
	lh = 83
	H = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if H != 0 {
		goto cM
	}
	li = lh
	lj = lg
	lk = b2
	goto cJ
cL:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[111])))
	tg = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[77])))
	e = Fn4875(m, o, n, lv, lv, tg)
	a = m.M
	if e == 0 {
		f = n
		g = 83
		h = H
		i = 0
		j = o
		k = lt
		goto b
	}
	if n == H {
		goto di
	}
	lw = 0
	th = m.G1
	ti = m.Env.PyDict_SetItemString(m, e, th+80962, H)
	a = m.M
	if !(lw <= ti) {
		f = n
		g = 83
		h = H
		i = e
		j = o
		k = lw
		goto b
	}
di:
	lx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lx {
		goto bG
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ly
	if ly != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bG:
	tj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tk = m.G11
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[112])))
	lB = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[113])))
	if tj != tk {
		goto dj
	}
	tl = m.Env.PyDict_SetItem(m, e, lB, lA)
	a = m.M
	lC = tl
dk:
	ee = 0
	if ee <= lC {
		goto dl
	}
	b5 = n
	b6 = 84
	b7 = ee
	b8 = e
	b9 = o
	goto l
dj:
	tm = m.Env.PyObject_SetItem(m, e, lB, lA)
	a = m.M
	lC = tm
	goto dk
dl:
	cw = 86
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		b5 = n
		b6 = cw
		b7 = ee
		b8 = e
		b9 = o
		goto l
	}
	lD = 0
	lE = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[114])))
	to = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[115])))
	tp = m.Env.PyDict_SetItem(m, ah, tn, to)
	a = m.M
	if !(lD <= tp) {
		f = n
		g = cw
		h = ah
		i = e
		j = o
		k = lD
		goto b
	}
	lF = 0
	lG = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[83])))
	tr = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[105])))
	ts = m.Env.PyDict_SetItem(m, ah, tq, tr)
	a = m.M
	if !(lF <= ts) {
		f = n
		g = cw
		h = ah
		i = e
		j = o
		k = lF
		goto b
	}
	lH = 0
	cx = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[116])))
	tu = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[77])))
	tv = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[18])))
	tw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[117])))
	ay = Fn4876(m, cx+722272, lH, tt, tu, tv, tw)
	a = m.M
	if ay == 0 {
		f = n
		g = cw
		h = ah
		i = e
		j = o
		k = lH
		goto b
	}
	tx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ah
	cy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cy {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy + 1
	if cy == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	ty = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tz = m.G11
	tA = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[118])))
	if ty != tz {
		goto dm
	}
	tB = m.Env.PyDict_SetItem(m, e, lI, ay)
	a = m.M
	lJ = tB
dn:
	lK = 0
	if lK <= lJ {
		goto do
	}
	f = n
	g = cw
	h = lK
	i = e
	j = o
	k = ay
	goto b
dm:
	tC = m.Env.PyObject_SetItem(m, e, lI, ay)
	a = m.M
	lJ = tC
	goto dn
do:
	lL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lL {
		goto bH
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lM
	if lM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bH:
	dt = 89
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		eo = dt
		goto D
	}
	lN = 0
	lO = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[83])))
	tE = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[119])))
	tF = m.Env.PyDict_SetItem(m, az, tD, tE)
	a = m.M
	if tF < lN {
		f = n
		g = dt
		h = lN
		i = e
		j = o
		k = az
		goto b
	}
	ef = 0
	cz = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[120])))
	tH = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[77])))
	tI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[18])))
	tJ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[121])))
	aA = Fn4876(m, cz+722288, ef, tG, tH, tI, tJ)
	a = m.M
	if aA == ef {
		f = n
		g = dt
		h = ef
		i = e
		j = o
		k = az
		goto b
	}
	tK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = az
	cA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cA {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cA + 1
	if cA == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cA
	if cA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	tL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tM = m.G11
	tN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[122])))
	if tL != tM {
		goto dp
	}
	tO = m.Env.PyDict_SetItem(m, e, lP, aA)
	a = m.M
	lQ = tO
dq:
	lR = 0
	if lR <= lQ {
		goto dr
	}
	f = n
	g = dt
	h = aA
	i = e
	j = o
	k = lR
	goto b
D:
	b5 = n
	b6 = eo
	b7 = 0
	b8 = e
	b9 = o
	goto l
dp:
	tP = m.Env.PyObject_SetItem(m, e, lP, aA)
	a = m.M
	lQ = tP
	goto dq
dr:
	lS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lS {
		goto bI
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lT
	if lT != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bI:
	du = 92
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		eo = du
		goto D
	}
	eg = 0
	lU = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[83])))
	tR = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[109])))
	tS = m.Env.PyDict_SetItem(m, aB, tQ, tR)
	a = m.M
	if tS < eg {
		f = n
		g = du
		h = aB
		i = e
		j = o
		k = eg
		goto b
	}
	cB = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[123])))
	tU = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[77])))
	tV = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[18])))
	tW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[124])))
	aC = Fn4876(m, cB+722304, 8, tT, tU, tV, tW)
	a = m.M
	if aC == 0 {
		f = n
		g = du
		h = aB
		i = e
		j = o
		k = eg
		goto b
	}
	tX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = aB
	cC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cC {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cC + 1
	if cC == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cC
	if cC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
F:
	tY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tZ = m.G11
	t0 = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[125])))
	if tY != tZ {
		goto ds
	}
	t1 = m.Env.PyDict_SetItem(m, e, lV, aC)
	a = m.M
	lW = t1
dt:
	lX = 0
	if lX <= lW {
		goto du
	}
	f = n
	g = du
	h = lX
	i = e
	j = o
	k = aC
	goto b
ds:
	t2 = m.Env.PyObject_SetItem(m, e, lV, aC)
	a = m.M
	lW = t2
	goto dt
du:
	lY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lY {
		goto bJ
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lZ
	if lZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bJ:
	cD = 96
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		eo = cD
		goto D
	}
	l1 = 0
	l2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[126])))
	t4 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	t5 = m.Env.PyDict_SetItem(m, ai, t3, t4)
	a = m.M
	if t5 < l1 {
		f = n
		g = cD
		h = l1
		i = e
		j = o
		k = ai
		goto b
	}
	eh = 0
	l3 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[83])))
	t7 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[127])))
	t8 = m.Env.PyDict_SetItem(m, ai, t6, t7)
	a = m.M
	if t8 < eh {
		f = n
		g = cD
		h = eh
		i = e
		j = o
		k = ai
		goto b
	}
	cE = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[128])))
	ua = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[77])))
	ub = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[18])))
	uc = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[129])))
	aD = Fn4876(m, cE+722320, 8, t9, ua, ub, uc)
	a = m.M
	if aD == 0 {
		f = n
		g = cD
		h = eh
		i = e
		j = o
		k = ai
		goto b
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = ai
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cF + 1
	if cF == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	ue = *(*int32)(unsafe.Add(a, uint32(e)+4))
	uf = m.G11
	ug = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[130])))
	if ue != uf {
		goto dv
	}
	uh = m.Env.PyDict_SetItem(m, e, l4, aD)
	a = m.M
	l5 = uh
dw:
	l6 = 0
	if l6 <= l5 {
		goto dx
	}
	f = n
	g = cD
	h = aD
	i = e
	j = o
	k = l6
	goto b
dv:
	ui = m.Env.PyObject_SetItem(m, e, l4, aD)
	a = m.M
	l5 = ui
	goto dw
dx:
	l7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < l7 {
		goto bK
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = l8
	if l8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bK:
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[111])))
	bd = Fn4877(m, o, uk, n, e)
	a = m.M
	if bd == 0 {
		b5 = n
		b6 = 83
		b7 = 0
		b8 = e
		b9 = o
		goto l
	}
	ul = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	l9 = 0
	ma = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[18])))
	un = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[111])))
	uo = m.Env.PyDict_SetItem(m, um, un, bd)
	a = m.M
	if !(l9 <= uo) {
		f = n
		g = 83
		h = bd
		i = e
		j = o
		k = l9
		goto b
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mb {
		goto bL
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mc
	if mc != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bL:
	md = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < md {
		goto bM
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = me
	if me != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bM:
	mf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mf {
		goto bN
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mg
	if mg != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bN:
	mh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mh {
		goto bO
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mi
	if mi != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bO:
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[46])))
	aM = Fn4871(m, uq)
	a = m.M
	if aM == 0 {
		goto bP
	}
	ei = 101
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		mM = ei
		mN = aM
		goto aK
	}
	ej = 0
	mj = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[83])))
	us = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[131])))
	ut = m.Env.PyDict_SetItem(m, aE, ur, us)
	a = m.M
	if ej <= ut {
		goto dy
	}
	W = ei
	X = aE
	Y = aM
	Z = ej
	aa = 0
	goto j
bP:
	c = 1
	d = 101
	goto a
dy:
	cG = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[132])))
	uv = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[77])))
	uw = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[18])))
	ux = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[133])))
	be = Fn4876(m, cG+722336, 8, uu, uv, uw, ux)
	a = m.M
	if be == 0 {
		W = ei
		X = aE
		Y = aM
		Z = ej
		aa = 0
		goto j
	}
	uy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = aE
	cH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cH {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cH + 1
	if cH == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	b3 = Fn4873(m, aM, b+52, -2147483647)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mk {
		goto bQ
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ml
	if ml != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bQ:
	mm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mm {
		goto bR
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mn
	if mn != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bR:
	if b3 == 0 {
		goto bP
	}
	mo = 0
	mp = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[18])))
	uA = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[132])))
	uB = m.Env.PyDict_SetItem(m, uz, uA, b3)
	a = m.M
	if !(mo <= uB) {
		t = b3
		u = 101
		v = mo
		w = 0
		goto d
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < mq {
		goto bS
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = mr
	if mr != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bS:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		c = 1
		d = 115
		goto a
	}
	ms = 0
	ek = 115
	mt = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[134])))
	uD = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[81])))
	uE = m.Env.PyDict_SetItem(m, aj, uC, uD)
	a = m.M
	if uE < ms {
		cM = aj
		cN = ek
		cO = ms
		goto m
	}
	mu = 0
	mv = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[83])))
	uG = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[135])))
	uH = m.Env.PyDict_SetItem(m, aj, uF, uG)
	a = m.M
	if uH < mu {
		cM = aj
		cN = ek
		cO = mu
		goto m
	}
	el = 0
	cI = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[136])))
	uJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[77])))
	uK = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[18])))
	uL = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[137])))
	aN = Fn4876(m, cI+722352, el, uI, uJ, uK, uL)
	a = m.M
	if aN == el {
		cM = aj
		cN = ek
		cO = el
		goto m
	}
	uM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = aj
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	if cJ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	mw = 0
	mx = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[18])))
	uO = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[136])))
	uP = m.Env.PyDict_SetItem(m, uN, uO, aN)
	a = m.M
	if !(mw <= uP) {
		O = 115
		P = aN
		Q = mw
		goto h
	}
	my = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < my {
		goto bT
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mz
	if mz != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bT:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		c = 1
		d = 137
		goto a
	}
	mA = 0
	em = 137
	mB = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[138])))
	uR = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[61])))
	uS = m.Env.PyDict_SetItem(m, ak, uQ, uR)
	a = m.M
	if uS < mA {
		O = em
		P = ak
		Q = mA
		goto h
	}
	mC = 0
	mD = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[83])))
	uU = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[79])))
	uV = m.Env.PyDict_SetItem(m, ak, uT, uU)
	a = m.M
	if uV < mC {
		O = em
		P = ak
		Q = mC
		goto h
	}
	en = 0
	cK = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[139])))
	uX = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[77])))
	uY = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[18])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[140])))
	aO = Fn4876(m, cK+722368, en, uW, uX, uY, uZ)
	a = m.M
	if aO == en {
		O = em
		P = ak
		Q = en
		goto h
	}
	u0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = ak
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cL {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL + 1
	if cL == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	mE = 0
	mF = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[18])))
	u2 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[139])))
	u3 = m.Env.PyDict_SetItem(m, u1, u2, aO)
	a = m.M
	if !(mE <= u3) {
		t = aO
		u = 137
		v = mE
		w = 0
		goto d
	}
	mG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mG {
		goto bU
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mH
	if mH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bU:
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		goto e
	}
	mI = 0
	mJ = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[18])))
	u5 = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[141])))
	u6 = m.Env.PyDict_SetItem(m, u4, u5, b4)
	a = m.M
	if !(mI <= u6) {
		t = b4
		u = 1
		v = mI
		w = 0
		goto d
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < mK {
		goto k
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = mL
	if mL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto k
bZ:
	ve = m.Env.PyErr_Occurred(m)
	a = m.M
	if ve != 0 {
		goto k
	}
	vf = m.G1
	vg = m.G3
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	m.Env.PyErr_SetString(m, vh, vf+16336)
	a = m.M
	goto k
b1:
	nd = 0
	goto b2
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dQ, mq, b, d, mr, ms, dR, mt, mu, mv, co, dS, mw, mx, dT, my int32
	var mz, mA, E, mB, bg, mC, mD, cp, mE, mF, mG, mH, dU, dV, dW, dX int32
	var F, mI, mJ, mK, mL, mM, cq, dY, dZ, d0, mN, d1, d2, cr, mO, d3 int32
	var mP, mQ, d4, aa, d5, d6, bh, d7, mR, mS, bZ, d8, d9, ea, eb, ec int32
	var ed, mT, mU, s, mV, ee, cs, mW, ef, mX, mY, G, eg, ct, eh, mZ int32
	var m0, ei, m1, m2, m3, ab, ej, ek, m4, m5, cu, cv, el, em, en, eo int32
	var ep, eq, aF, b0, m6, ac, er, cw, es, et, eu, ev, ew, ex, cx, ey int32
	var ez, eA, eB, m7, m8, eC, m9, na, H, eD, nb, eE, cy, nc, eF, nd int32
	var ne, eG, cz, eH, eI, cA, eJ, nf, ng, eK, nh, ni, nj, ad, nk, nl int32
	var ae, eL, eM, nm, eN, cB, nn, eO, no, np, eP, eQ, eR, eS, nq, eT int32
	var cC, nr, eU, ns, nt, P, bi, nu, nv, t, b1, eV, eW, eX, nw, nx int32
	var aG, eY, cD, eZ, e0, e1, u, cE, e2, e3, e4, e5, ny, nz, Q, e6 int32
	var cF, e7, e8, e9, fa, fb, fc, nA, nB, aH, fd, fe, ff, fg, nC, fh int32
	var nD, aI, aJ, fi, fj, nE, nF, R, fk, fl, cG, cH, aK, fm, nG, nH int32
	var fn, nI, fo, fp, b2, fq, fr, nJ, nK, v, nL, nM, nN, nO, fs, ft int32
	var cI, fu, nP, e, nQ, bj, nR, nS, cJ, nT, nU, nV, nW, fv, fw, I int32
	var nX, nY, nZ, n0, n1, cK, fx, fy, fz, fA, fB, n2, n3, fC, fD, fE int32
	var fF, fG, n4, fH, cL, n5, fI, n6, n7, g, cM, n8, n9, oa, ob, fJ int32
	var fK, fL, fM, fN, oc, fO, cN, od, fP, oe, of, h, og, oh, oi, oj int32
	var fQ, fR, fS, fT, fU, ok, fV, cO, ol, fW, om, on, i, oo, op, oq int32
	var or, fX, fY, fZ, f0, f1, b3, f2, os, ot, ou, f3, bk, f4, f5, f6 int32
	var f7, cP, f8, f9, ov, ga, ow, ox, gb, oy, gc, cQ, oz, gd, oA, oB int32
	var j, oC, oD, oE, oF, ge, gf, gg, gh, gi, oG, oH, oI, gj, oJ, gk int32
	var cR, oK, gl, oL, oM, oN, oO, gm, oP, gn, cS, oQ, gp, oR, oS, af int32
	var oT, oU, gq, gr, gs, oV, gt, cT, oW, gu, oX, oY, ag, oZ, o0, gv int32
	var gw, gx, gy, o1, gz, ah, o2, gA, cU, o3, gB, o4, o5, ai, gC, gD int32
	var gE, gF, gG, gH, aL, o6, o7, o8, o9, gI, pa, gJ, cV, pb, gK, pc int32
	var pd, aj, pe, pf, gL, gM, gN, pg, gO, cW, ph, gP, pi, pj, ak, pk int32
	var pl, cX, gQ, gR, bl, gS, pm, gT, pn, po, al, gU, pp, pq, bm, gV int32
	var gW, gX, gY, gZ, g0, pr, am, ps, g1, pt, pu, pv, g2, g3, aM, g4 int32
	var pw, px, py, bn, g5, g6, g7, g8, g9, ha, cY, hb, hc, b4, hd, he int32
	var cZ, hf, pz, k, hg, hh, pA, pB, hi, hj, pC, pD, hk, hl, hm, pE int32
	var pF, pG, hn, ho, hp, b5, hq, pH, pI, pJ, hr, bo, hs, ht, hu, hv int32
	var c0, hw, hx, aN, hy, pK, b6, pL, hz, pM, hA, pN, pO, aO, pP, pQ int32
	var bp, hB, hC, hD, hE, hF, hG, c1, hH, hI, aP, hJ, pR, pS, pT, bq int32
	var hK, hL, hM, hN, hO, hP, c2, hQ, hR, b7, hS, hT, hU, pU, aQ, pV int32
	var pW, pX, pY, aR, hV, pZ, b8, p0, hW, p1, hX, p2, p3, aS, p4, p5 int32
	var br, hY, hZ, h0, h1, h2, h3, c3, h4, h5, aT, h6, p6, p7, p8, bs int32
	var h7, h8, h9, ia, ib, ic, c4, id, ie, b9, ig, ih, ii, ij, J, ca int32
	var p9, qa, qb, an, ik, qc, qd, bt, il, im, in, io, ip, iq, ir, qe int32
	var c5, c6, is, it, iu, qf, c7, qg, bu, iv, iw, qh, qi, qj, ix, qk int32
	var ql, qm, ao, iy, qn, qo, bv, iz, iA, iB, iC, iD, iE, qp, c8, c9 int32
	var iF, iG, iH, qq, da, qr, bw, iI, iJ, qs, qt, qu, iK, l, qv, iL int32
	var db, qw, iM, qx, qy, K, iN, qz, qA, iO, qB, qC, qD, ap, iP, iQ int32
	var qE, qF, dc, dd, iR, iS, iT, iU, iV, aq, aU, iW, qG, ar, iX, S int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, de, i6, i7, i8, i9, ja, qH, qI int32
	var cb, jb, jc, jd, je, df, jf, qJ, qK, jg, qL, qM, qN, as, jh, qO int32
	var ji, jj, jk, qP, jl, dg, qQ, jm, qR, qS, at, qT, jn, qU, qV, qW int32
	var jo, jp, qX, qY, qZ, q0, q1, q2, q3, q4, q5, aV, jq, q6, cc, q7 int32
	var jr, q8, js, q9, ra, aW, rb, rc, bx, jt, ju, jv, jw, jx, jy, dh int32
	var jz, jA, aX, jB, rd, re, rf, by, jC, jD, jE, jF, jG, jH, di, jI int32
	var jJ, cd, jK, jL, n, rg, jM, dj, rh, jN, ri, rj, L, jO, jP, rk int32
	var rl, jQ, rm, rn, ro, au, jR, jS, rp, rq, dk, dl, jT, jU, jV, jW int32
	var aY, jX, av, jY, rr, aw, jZ, T, j0, j1, j2, j3, j4, j5, j6, j7 int32
	var dm, j8, j9, ka, kb, kc, kd, rs, rt, ce, ke, kf, kg, kh, dn, ki int32
	var ru, rv, kj, rw, rx, ry, ax, do, rz, kk, kl, km, rA, kn, dp, rB int32
	var ko, rC, rD, ay, rE, dq, rF, rG, rH, kp, kq, rI, kr, dr, rJ, ks int32
	var rK, rL, N, rM, kt, rN, ku, rO, rP, az, kv, kw, rQ, rR, w, kx int32
	var ky, rS, rT, rU, rV, kz, kA, ds, dt, du, dv, kB, kC, kD, rW, rX int32
	var rY, rZ, kE, r0, kF, o, r1, r2, kG, kH, kI, r3, cf, dw, kJ, U int32
	var r4, kK, r5, r6, r7, kL, kM, r8, r9, sa, sb, sc, aZ, kN, sd, cg int32
	var se, kO, sf, kP, sg, sh, a0, si, sj, bz, kQ, kR, kS, kT, kU, kV int32
	var dx, kW, kX, a1, kY, sk, sl, sm, bA, kZ, k0, k1, k2, k3, k4, dy int32
	var k5, k6, ch, k7, k8, dz, dA, k9, la, lb, sn, so, sp, sq, sr, lc int32
	var dB, ss, ld, st, su, aA, sv, f, le, lf, lg, sw, lh, sx, sy, sz int32
	var sA, sB, sC, sD, sE, li, lj, lk, ll, lm, sF, sG, O, ln, sH, lo int32
	var dC, sI, lp, sJ, sK, lq, lr, ls, lt, sL, lu, dD, sM, lv, sN, sO int32
	var p, dE, sP, sQ, sR, sS, lw, lx, ly, lz, lA, sT, lB, dF, sU, lC int32
	var sV, sW, q, sX, sY, sZ, s0, lD, lE, lF, lG, lH, s1, lI, dG, s2 int32
	var lJ, s3, s4, r, s5, s6, s7, s8, lK, lL, lM, lN, lO, a2, lP, s9 int32
	var ci, ta, lQ, tb, lR, tc, td, a3, te, tf, bB, lS, lT, lU, lV, lW int32
	var lX, dH, lY, lZ, V, l3, l4, tg, a4, a5, l5, dI, dJ, aB, aC, aD int32
	var dK, dL, dM, dN, dO, l6, a6, a7, a8, aE, bC, bD, bE, l7, l8, l9 int32
	var ma, mb, mc, md, bF, bG, bH, bI, bJ, bK, x, y, z, dP, bL, bM int32
	var bN, bO, bP, bQ, me, mf, bR, bS, bT, bU, bV, cj, ck, cl, cm, cn int32
	var mg, mh, A, B, C, D, W, X, Y, Z, mi, mj, a9, ba, bb, bW int32
	var bX, bY, mk, ml, bc, bd, be, bf, mm, mn, c, th, mo, ti, mp int32
	_ = sA
	dQ = 0
	mq = m.G0
	b = mq - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dQ
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mr {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2:
		goto cc
	case 3:
		goto cd
	case 4:
		goto ce
	case 5:
		goto cf
	case 6:
		goto cg
	case 7:
		goto ch
	case 8:
		goto ci
	case 9:
		goto cj
	case 10:
		goto ck
	case 11:
		goto cl
	case 12:
		goto cm
	case 13:
		goto cn
	case 14:
		goto co
	case 15:
		goto cp
	default:
		mp = dQ
	}
cq:
	m.G0 = b + 32
	return mp
c:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mp = ti
	goto cq
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6660(m, l0)
	a = m.M
	goto c
a:
	th = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if th == 0 {
		goto n
	}
	mo = m.G1
	Fn6791(m)
	a = m.M
	Fn6649(m, mo+38317, c, mo+1841)
	a = m.M
	goto n
o:
	mm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mm {
		c = be
		goto a
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mn
	if mn != 0 {
		c = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	c = be
	goto a
k:
	if bd == 0 {
		c = bc
		goto a
	}
	be = bc
	bf = bd
	goto o
y:
	mk = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mk {
		bc = bX
		bd = bY
		goto k
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ml
	if ml != 0 {
		bc = bX
		bd = bY
		goto k
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bc = bX
	bd = bY
	goto k
l:
	if a9 == 0 {
		bc = ba
		bd = bb
		goto k
	}
	bW = a9
	bX = ba
	bY = bb
	goto y
h:
	mi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mi {
		a9 = X
		ba = Y
		bb = Z
		goto l
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mj
	if mj != 0 {
		a9 = X
		ba = Y
		bb = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	a9 = X
	ba = Y
	bb = Z
	goto l
e:
	if A == 0 {
		a9 = B
		ba = C
		bb = D
		goto l
	}
	W = A
	X = B
	Y = C
	Z = D
	goto h
R:
	mg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mg {
		A = cj
		B = ck
		C = cl
		D = cm
		goto e
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mh
	if mh != 0 {
		A = cj
		B = ck
		C = cl
		D = cm
		goto e
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	A = cj
	B = ck
	C = cl
	D = cm
	goto e
p:
	if bV == 0 {
		A = bR
		B = bS
		C = bT
		D = bU
		goto e
	}
	cj = bR
	ck = bS
	cl = bT
	cm = bU
	cn = bV
	goto R
z:
	me = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < me {
		bR = bL
		bS = bM
		bT = bN
		bU = bO
		bV = bQ
		goto p
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mf
	if mf != 0 {
		bR = bL
		bS = bM
		bT = bN
		bU = bO
		bV = bQ
		goto p
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bR = bL
	bS = bM
	bT = bN
	bU = bO
	bV = bQ
	goto p
d:
	dP = 0
	bL = dP
	bM = dP
	bN = x
	bO = y
	bP = z
	bQ = dP
	goto z
q:
	if bJ == 0 {
		bR = bF
		bS = bG
		bT = bH
		bU = bI
		bV = bK
		goto p
	}
	bL = bF
	bM = bG
	bN = bH
	bO = bI
	bP = bJ
	bQ = bK
	goto z
S:
	md = 0
	bF = md
	bG = md
	bH = l9
	bI = ma
	bJ = mb
	bK = mc
	goto q
m:
	l7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < l7 {
		goto T
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = l8
	if l8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	l9 = bC
	ma = bD
	mb = bE
	mc = 0
	goto S
i:
	aE = a6
	bC = a7
	bD = 0
	bE = a8
	goto m
A:
	l6 = 0
	bL = dL
	bM = l6
	bN = dM
	bO = dN
	bP = dO
	bQ = l6
	goto z
g:
	dK = 0
	bF = dK
	bG = dK
	bH = aB
	bI = dK
	bJ = aC
	bK = aD
	goto q
B:
	aB = 121
	aC = dI
	aD = dJ
	goto g
j:
	l5 = 0
	W = a4
	X = l5
	Y = a5
	Z = l5
	goto h
b:
	l3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < l4 {
		goto n
	}
	tg = m.G5
	*(*int32)(unsafe.Add(a, uint32(tg))) = l4 + 1
	goto n
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto b
U:
	la = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < la {
		goto V
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lb
	if lb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if k9 == 0 {
		goto W
	}
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(d)+20))
	sp = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[143])))
	sq = m.Env.PySet_Add(m, so, sp)
	a = m.M
	if sq != -1 {
		goto W
	}
	c = 119
	goto a
C:
	aB = 124
	aC = dz
	aD = dA
	goto g
cr:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < k7 {
		goto D
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = k8
	if k8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	goto c
cs:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto c
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	kY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kY {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = kY + 1
ct:
	sk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sk
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	bA = m.Env.PyObject_VectorcallMethod(m, sm, b+16, int32(-2147483646), int32(0))
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kZ {
		goto Y
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = k0
	if k0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	k1 = 150
	if bA == 0 {
		c = k1
		goto a
	}
	k2 = Fn6790(m, l0, bA, b+28)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k3 {
		goto Z
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = k4
	if k4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Z:
	if k2 == 1 {
		goto cr
	}
	if k2 != 0 {
		c = k1
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k5 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < k5 {
		goto b
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = k6
	if k6 == 0 {
		V = dy
		goto f
	}
	goto b
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	kN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kN {
		cg = aZ
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kN + 1
	sd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cg = sd
cu:
	se = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[145])))
	sf = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(sf)+72))
	if kP == 0 {
		goto cv
	}
	sg = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, cg, kO)
	a = m.M
	a0 = sg
cw:
	if a0 != 0 {
		goto cx
	}
	a6 = aZ
	a7 = 149
	a8 = do
	goto i
ab:
	kC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kC {
		goto ac
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kD
	if kD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if kB == 0 {
		goto cy
	}
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	rY = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[146])))
	rZ = m.Env.PyObject_DelItem(m, rX, rY)
	a = m.M
	if 0 <= rZ {
		goto r
	}
	c = 144
	goto a
ad:
	if ds == 0 {
		goto cz
	}
	aE = ds
	bC = dt
	bD = du
	bE = dv
	goto m
E:
	rg = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[145])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	rh = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if jN == 0 {
		goto cA
	}
	ri = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, dj, jM)
	a = m.M
	L = ri
cB:
	jO = 139
	if L == 0 {
		a4 = n
		a5 = jO
		goto j
	}
	jP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	rk = m.G11
	rl = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[147])))
	if jP == rk {
		goto cC
	}
	rm = m.G33
	if jP != rm {
		goto cD
	}
cC:
	rn = Fn6789(m, L, jQ)
	a = m.M
	au = rn
cE:
	if au != 0 {
		goto cF
	}
	W = n
	X = 0
	Y = jO
	Z = L
	goto h
cG:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cd == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jK {
		goto F
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jL
	if jL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 10
	goto c
cH:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	goto c
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jB {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = jB + 1
cI:
	rd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rd
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	by = m.Env.PyObject_VectorcallMethod(m, rf, b+16, int32(-2147483646), int32(0))
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jC {
		goto af
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jD
	if jD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	jE = 163
	if by == 0 {
		c = jE
		goto a
	}
	jF = Fn6790(m, l0, by, b+28)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jG {
		goto ag
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jH
	if jH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ag:
	if jF == 1 {
		goto cG
	}
	if jF != 0 {
		c = jE
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < jI {
		goto b
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = jJ
	if jJ == 0 {
		V = di
		goto f
	}
	goto b
G:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c8
	iF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iF {
		goto ah
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = iG
	if iG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ah:
	iH = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[148])))
	da = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[149])))
	qr = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, qq, da, qr)
	a = m.M
	if bw == 0 {
		goto cJ
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iI {
		l = bw
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = iI + 1
	l = bw
ai:
	qv = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[145])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+36))
	qw = *(*int32)(unsafe.Add(a, uint32(db)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if iM == 0 {
		goto cK
	}
	qx = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, db, iL)
	a = m.M
	K = qx
cL:
	if K != 0 {
		goto cM
	}
	be = 155
	bf = l
	goto o
cN:
	if 1073741823 < ca {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ca + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	qk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ql = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ql
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qk
	qm = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[150])))
	if ao != 0 {
		goto cP
	}
	iB = J
cQ:
	bc = 153
	bd = iB
	goto k
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c5
	is = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < is {
		goto aj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = it
	if it != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aj:
	iu = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[148])))
	c7 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[149])))
	qg = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, qf, c7, qg)
	a = m.M
	if bu == 0 {
		goto cR
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iv {
		n = bu
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = iv + 1
	n = bu
	goto E
ak:
	J = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if ij != 0 {
		goto cN
	}
	if 1073741823 < ca {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ca + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qa = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p9
	qb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[150])))
	if an == 0 {
		in = J
		goto cT
	}
	ik = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ik {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ik + 1
cU:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[151])))
	bt = m.Env.PyObject_VectorcallMethod(m, qd, b+16, int32(-2147483646), an)
	a = m.M
	Fn6621(m, J)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < il {
		goto al
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = im
	if im != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	if bt != 0 {
		goto cV
	}
	in = 0
cT:
	io = 0
	A = in
	B = io
	C = 137
	D = io
	goto e
cW:
	ii = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if 0 <= ii {
		ij = ii
		goto ak
	}
	c = 135
	goto a
cX:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b9 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ig {
		goto I
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ih
	if ih != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
cY:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
am:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	h6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h6 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6 + 1
cZ:
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p6
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	bs = m.Env.PyObject_VectorcallMethod(m, p8, b+16, int32(-2147483646), int32(0))
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h7 {
		goto an
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h8
	if h8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	h9 = 134
	if bs == 0 {
		c = h9
		goto a
	}
	ia = Fn6790(m, l0, bs, b+28)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ib {
		goto ao
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ic
	if ic != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ao:
	if ia == 1 {
		goto cX
	}
	if ia != 0 {
		c = h9
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	id = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < id {
		goto b
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ie
	if ie == 0 {
		V = c4
		goto f
	}
	goto b
c0:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hV {
		b8 = aR
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hV + 1
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b8 = pZ
c1:
	p0 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[145])))
	p1 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if hX == 0 {
		goto c2
	}
	p2 = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, b8, hW)
	a = m.M
	aS = p2
c3:
	if aS != 0 {
		goto c4
	}
	x = 133
	y = 0
	z = aR
	goto d
ap:
	pV = m.G9
	if aQ == pV {
		goto aq
	}
	pW = m.G10
	if aQ == pW {
		goto aq
	}
	pX = m.G5
	if aQ != pX {
		goto cW
	}
aq:
	pY = m.G9
	ij = base.B2i32(aQ == pY)
	goto ak
ar:
	if hU == 0 {
		goto c0
	}
	pU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aQ = pU
	goto ap
c5:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hS {
		goto J
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hT
	if hT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 15
	goto c
c6:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 14
	goto c
as:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hJ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hJ + 1
c7:
	pR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pR
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	bq = m.Env.PyObject_VectorcallMethod(m, pT, b+16, int32(-2147483646), int32(0))
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hK {
		goto at
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hL
	if hL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	hM = 177
	if bq == 0 {
		c = hM
		goto a
	}
	hN = Fn6790(m, l0, bq, b+28)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hO {
		goto au
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hP
	if hP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
au:
	if hN == 1 {
		goto c5
	}
	if hN != 0 {
		c = hM
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hQ {
		goto b
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hR
	if hR == 0 {
		V = c2
		goto f
	}
	goto b
c8:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hf = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hf {
		k = cZ
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hf + 1
	pz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = pz
c9:
	hg = 0
	hh = 172
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[152])))
	hi = Fn6801(m, k, pB)
	a = m.M
	if hg <= hi {
		goto da
	}
	A = k
	B = hg
	C = hh
	D = 0
	goto e
K:
	ps = m.G1
	g1 = 0
	pt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	pu = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[153])))
	pv = m.Env.PyObject_SetItem(m, pt, pu, am)
	a = m.M
	if g1 <= pv {
		goto db
	}
	A = am
	B = g1
	C = 169
	D = 0
	goto e
av:
	ov = m.G1
	ga = 127
	ow = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ox = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[154])))
	gb = Fn6801(m, ow, ox)
	a = m.M
	if gb < 0 {
		c = ga
		goto a
	}
	if gb == 0 {
		goto dc
	}
	oy = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[155])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oz = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if gd == 0 {
		goto dd
	}
	oA = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, cQ, gc)
	a = m.M
	j = oA
de:
	if j == 0 {
		c = ga
		goto a
	}
	oC = m.G9
	if j == oC {
		goto aw
	}
	oD = m.G10
	if j == oD {
		goto aw
	}
	oE = m.G5
	if j != oE {
		goto df
	}
aw:
	oF = m.G9
	gg = base.B2i32(j == oF)
dg:
	gh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	if gg == 0 {
		goto dh
	}
dc:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[154])))
	gj = Fn6801(m, oH, oI)
	a = m.M
	if 0 <= gj {
		goto di
	}
	c = 164
	goto a
s:
	n4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[156])))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	n5 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if fI == 0 {
		goto dj
	}
	n6 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, cL, fH)
	a = m.M
	g = n6
dk:
	cM = 124
	if g == 0 {
		c = cM
		goto a
	}
	n8 = m.G9
	if g == n8 {
		goto ay
	}
	n9 = m.G10
	if g == n9 {
		goto ay
	}
	oa = m.G5
	if g != oa {
		goto dl
	}
ay:
	ob = m.G9
	fL = base.B2i32(g == ob)
dm:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto az
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	if fL != 0 {
		goto aA
	}
	oc = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[157])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	od = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if fP == 0 {
		goto dn
	}
	oe = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, cN, fO)
	a = m.M
	h = oe
do:
	if h == 0 {
		c = cM
		goto a
	}
	og = m.G9
	if h == og {
		goto aB
	}
	oh = m.G10
	if h == oh {
		goto aB
	}
	oi = m.G5
	if h != oi {
		goto dp
	}
aB:
	oj = m.G9
	fS = base.B2i32(h == oj)
dq:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	if fS != 0 {
		goto aA
	}
	ok = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[158])))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ol = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if fW == 0 {
		goto dr
	}
	om = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, cO, fV)
	a = m.M
	i = om
ds:
	if i == 0 {
		c = cM
		goto a
	}
	oo = m.G9
	if i == oo {
		goto aD
	}
	op = m.G10
	if i == op {
		goto aD
	}
	oq = m.G5
	if i != oq {
		goto dt
	}
aD:
	or = m.G9
	fZ = base.B2i32(i == or)
du:
	f0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f0 {
		goto aE
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f1
	if f1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	if fZ == 0 {
		goto av
	}
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	f2 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < f2 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = f2 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	os = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = os
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[144])))
	f3 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, ou, b+16, int32(-2147483646), f3)
	a = m.M
	Fn6621(m, b3)
	a = m.M
	f4 = 126
	if bk == f3 {
		c = f4
		goto a
	}
	f5 = Fn6790(m, l0, bk, b+28)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f6 {
		goto aF
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f7
	if f7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aF:
	if f5 == 1 {
		goto dw
	}
	if f5 != 0 {
		c = f4
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < f8 {
		goto b
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = f9
	if f9 != 0 {
		goto b
	}
	V = cP
	goto f
t:
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto s
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto s
aG:
	if fA != 0 {
		goto t
	}
	fB = 0
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[159])))
	fC = Fn6801(m, e, n3)
	a = m.M
	if fB <= fC {
		goto dx
	}
	aB = 123
	aC = e
	aD = fB
	goto g
u:
	fw = 123
	I = m.Env.PyObject_RichCompare(m, e, bj, int32(2))
	a = m.M
	if I != 0 {
		goto dy
	}
	aB = fw
	aC = e
	aD = 0
	goto g
dz:
	if 1073741823 < b1 {
		c = bi
		goto a
	}
	fv = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fv
	if fv != 0 {
		c = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = bi
	goto a
dA:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fu {
		e = cI
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fu + 1
	nP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = nP
dB:
	nQ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[154])))
	nR = m.G5
	if bj != nR {
		goto dC
	}
	nS = m.G5
	if e != nS {
		goto u
	}
	goto t
v:
	mN = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[145])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mO = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(mO)+76))
	if d3 == 0 {
		goto dD
	}
	mP = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, cr, d1, d2)
	a = m.M
	d4 = mP
dE:
	if 0 <= d4 {
		goto dF
	}
	c = 111
	goto a
aH:
	if d0 == 0 {
		goto dA
	}
	goto v
w:
	dX = 108
	F = m.Env.PyObject_RichCompare(m, E, bg, int32(2))
	a = m.M
	if F == 0 {
		c = dX
		goto a
	}
	mI = m.G9
	if F == mI {
		goto aI
	}
	mJ = m.G10
	if F == mJ {
		goto aI
	}
	mK = m.G5
	if F != mK {
		goto dG
	}
aI:
	mL = m.G9
	cq = base.B2i32(F == mL)
dH:
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto aJ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	if cq < 0 {
		c = dX
		goto a
	}
	d0 = cq
	goto aH
cp:
	if l2 != 0 {
		goto b
	}
	c = 177
	goto a
co:
	if l2 != 0 {
		goto as
	}
	c = 176
	goto a
cn:
	if l2 != 0 {
		goto b
	}
	c = 173
	goto a
cm:
	if l2 != 0 {
		goto b
	}
	c = 171
	goto a
cl:
	if l2 != 0 {
		goto dI
	}
	c = 169
	goto a
ck:
	if l2 != 0 {
		goto b
	}
	c = 163
	goto a
cj:
	if l2 != 0 {
		goto ae
	}
	c = 162
	goto a
ci:
	if l2 != 0 {
		goto dJ
	}
	c = 153
	goto a
ch:
	if l2 != 0 {
		goto b
	}
	c = 150
	goto a
cg:
	if l2 != 0 {
		goto X
	}
	c = 149
	goto a
cf:
	if l2 != 0 {
		goto dK
	}
	c = 137
	goto a
ce:
	if l2 != 0 {
		goto b
	}
	c = 134
	goto a
cd:
	if l2 != 0 {
		goto am
	}
	c = 133
	goto a
cc:
	if l2 != 0 {
		goto b
	}
	c = 126
	goto a
cb:
	if l2 != 0 {
		goto b
	}
	c = 122
	goto a
ca:
	ms = m.G5
	if l2 == ms {
		goto dL
	}
	dR = 106
	if l2 == 0 {
		c = dR
		goto a
	}
	mt = m.G1
	mu = m.G15
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	m.Env.PyErr_SetString(m, mv, mt+54604)
	a = m.M
	c = dR
	goto a
dL:
	co = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(co)+4))
	mw = m.G11
	mx = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[142])))
	if dS == mw {
		goto dM
	}
	my = m.G33
	if dS != my {
		goto dN
	}
dM:
	mz = Fn6789(m, co, dT)
	a = m.M
	E = mz
dO:
	if E != 0 {
		goto dP
	}
	c = 107
	goto a
dN:
	mA = m.Env.PyObject_GetItem(m, co, dT)
	a = m.M
	E = mA
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	mB = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[160])))
	mC = m.G5
	if bg != mC {
		goto dQ
	}
	mD = m.G5
	if E != mD {
		goto w
	}
	goto v
dQ:
	cp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mE = m.G34
	if cp == mE {
		goto w
	}
	mF = m.G12
	if cp != mF {
		goto dR
	}
	if E == bg {
		goto v
	}
	goto w
dR:
	mG = m.G14
	if cp != mG {
		goto w
	}
	if E == bg {
		goto v
	}
	mH = m.Env.PyUnicode_Equal(m, E, bg)
	a = m.M
	d0 = base.B2i32(mH != 0)
	goto aH
dK:
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dU {
		c5 = l2
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dU + 1
	c5 = l2
	goto H
dJ:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dV {
		c8 = l2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dV + 1
	c8 = l2
	goto G
dI:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dW {
		am = l2
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dW + 1
	am = l2
	goto K
dG:
	mM = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	cq = mM
	goto dH
dD:
	mQ = m.Env.PyObject_SetAttr(m, cr, d1, d2)
	a = m.M
	d4 = mQ
	goto dE
dF:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d5 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d5 + 1
dS:
	d6 = 0
	bh = m.Env.PyList_New(m, d6)
	a = m.M
	if bh == 0 {
		x = 112
		y = d6
		z = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	d7 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	bZ = m.Env.PyObject_VectorcallMethod(m, mS, b+16, int32(-2147483645), int32(0))
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d8 {
		goto aK
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d9
	if d9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	ea = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ea {
		goto aL
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eb
	if eb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aL:
	if bZ == 0 {
		c = 112
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aM:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[162])))
	s = Fn6638(m, mU)
	a = m.M
	if s == 0 {
		c = 113
		goto a
	}
	mV = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[145])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mW = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if ef == 0 {
		goto dT
	}
	mX = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, cs, ee)
	a = m.M
	G = mX
dU:
	eg = 113
	ct = 0
	if G == ct {
		x = eg
		y = ct
		z = s
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mZ = m.G11
	m0 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[147])))
	if eh == mZ {
		goto dV
	}
	m1 = m.G33
	if eh != m1 {
		goto dW
	}
dV:
	m2 = Fn6789(m, G, ei)
	a = m.M
	ab = m2
dX:
	if ab == 0 {
		dL = G
		dM = eg
		dN = ct
		dO = s
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto aN
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aN:
	m4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m5 = m.G23
	if m4 == m5 {
		goto dY
	}
	ep = -2147483648
	eq = b + 20
	aF = s
	b0 = 0
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b0
	m6 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[163])))
	if ac == 0 {
		ey = ab
		ez = aF
		eA = b0
		goto d0
	}
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = er + 1
d1:
	cw = m.Env.PyObject_Vectorcall(m, aF, eq, ep, ac)
	a = m.M
	Fn6621(m, b0)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < es {
		goto aO
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = et
	if et != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	eu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eu {
		goto aP
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ev
	if ev != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	ew = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ew {
		goto aQ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ex
	if ex != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	if cw != 0 {
		goto d2
	}
	cx = 0
	ey = cx
	ez = cx
	eA = cx
d0:
	eB = 0
	bF = eB
	bG = ey
	bH = 113
	bI = eB
	bJ = ez
	bK = eA
	goto q
dT:
	mY = m.Env.PyObject_GetAttr(m, cs, ee)
	a = m.M
	G = mY
	goto dU
dW:
	m3 = m.Env.PyObject_GetItem(m, G, ei)
	a = m.M
	ab = m3
	goto dX
dY:
	cu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	el = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < el {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = el + 1
d3:
	em = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < em {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = em + 1
d4:
	en = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < en {
		goto aR
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	ep = 1
	eq = b + 16
	aF = cu
	b0 = cv
	goto dZ
d2:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cw
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[164])))
	eC = m.Env.PySequence_Contains(m, cw, m8)
	a = m.M
	if !(0 <= eC) {
		c = 114
		goto a
	}
	m9 = m.G10
	na = m.G9
	if eC == 1 {
		goto d5
	}
	H = m9
d6:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eD + 1
d7:
	nb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[156])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nc = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(nc)+76))
	if eF == 0 {
		goto d8
	}
	nd = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, cy, eE, H)
	a = m.M
	eG = nd
d9:
	cz = 0
	if cz <= eG {
		goto ea
	}
	a6 = H
	a7 = 114
	a8 = cz
	goto i
d5:
	H = na
	goto d6
d8:
	ne = m.Env.PyObject_SetAttr(m, cy, eE, H)
	a = m.M
	eG = ne
	goto d9
ea:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto aS
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	nf = m.G11
	ng = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[165])))
	if eJ == nf {
		goto eb
	}
	nh = m.G33
	if eJ != nh {
		goto ec
	}
eb:
	ni = Fn6789(m, cA, eK)
	a = m.M
	ad = ni
ed:
	if ad != 0 {
		goto ee
	}
	c = 115
	goto a
ec:
	nj = m.Env.PyObject_GetItem(m, cA, eK)
	a = m.M
	ad = nj
	goto ed
ee:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[166])))
	ae = Fn6799(m, ad, nl)
	a = m.M
	if ae == 0 {
		a6 = ad
		a7 = 115
		a8 = cz
		goto i
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	nm = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[157])))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nn = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(nn)+76))
	if eO == 0 {
		goto ef
	}
	no = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, cB, eN, ae)
	a = m.M
	eP = no
eg:
	eQ = 0
	if eQ <= eP {
		goto eh
	}
	x = 115
	y = eQ
	z = ae
	goto d
ef:
	np = m.Env.PyObject_SetAttr(m, cB, eN, ae)
	a = m.M
	eP = np
	goto eg
eh:
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eR {
		goto aU
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eS
	if eS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	nq = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[167])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if eU == 0 {
		goto ei
	}
	ns = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cC, eT)
	a = m.M
	P = ns
ej:
	bi = 116
	if P == 0 {
		c = bi
		goto a
	}
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[168])))
	t = Fn6684(m, P, nv)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if t == 0 {
		goto dz
	}
	if 1073741823 < b1 {
		goto aV
	}
	eV = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	eW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eW {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eW + 1
ek:
	eX = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aG = m.Env.PyObject_VectorcallMethod(m, nx, b+16, int32(-2147483646), int32(0))
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eY {
		goto L
	}
	cD = eY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		e0 = cD
		goto el
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eZ {
		goto L
	}
	e0 = eZ
el:
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e1
	if e1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if aG == 0 {
		c = bi
		goto a
	}
	u = Fn6800(m, aG)
	a = m.M
	if u != 0 {
		goto em
	}
	cE = 0
	cj = cE
	ck = cE
	cl = 116
	cm = cE
	cn = aG
	goto R
ei:
	nt = m.Env.PyObject_GetAttr(m, cC, eT)
	a = m.M
	P = nt
	goto ej
em:
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e2 {
		goto aW
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e3
	if e3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e4 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e4 + 1
en:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e5
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Q = m.Env.PyObject_VectorcallMethod(m, nz, b+16, int32(-2147483647), e5)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto M
	}
	cF = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		e8 = cF
		goto eo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto M
	}
	e8 = e7
eo:
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	fa = 116
	if Q == 0 {
		c = fa
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fb {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fb + 1
ep:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[172])))
	aH = m.Env.PyObject_VectorcallMethod(m, nB, b+16, int32(-2147483647), fc)
	a = m.M
	Fn6621(m, Q)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fd {
		goto aX
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fe
	if fe != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aX:
	if aH == 0 {
		c = fa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	ff = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ff {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ff + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	fg = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nC
	fh = 0
	nD = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[170])))
	aI = m.Env.PyObject_VectorcallMethod(m, nD, b+16, int32(-2147483646), fh)
	a = m.M
	Fn6621(m, aH)
	a = m.M
	if aI == 0 {
		c = 117
		goto a
	}
	aJ = Fn6800(m, aI)
	a = m.M
	if aJ == 0 {
		x = 117
		y = fh
		z = aI
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fi {
		goto aY
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fj
	if fj != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[174])))
	R = m.Env.PyNumber_Add(m, aJ, nF)
	a = m.M
	if R == 0 {
		a4 = aJ
		a5 = 117
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fk {
		goto aZ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fl
	if fl != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	cG = 117
	cH = 0
	aK = m.Env.PySet_New(m, cH)
	a = m.M
	if aK == cH {
		x = cG
		y = cH
		z = R
		goto d
	}
	fm = 0
	nG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nH = m.Env.PySet_Add(m, aK, nG)
	a = m.M
	if nH < fm {
		dL = aK
		dM = cG
		dN = fm
		dO = R
		goto A
	}
	fn = 0
	nI = m.Env.PySet_Add(m, aK, R)
	a = m.M
	if nI < fn {
		dL = aK
		dM = cG
		dN = fn
		dO = R
		goto A
	}
	fo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fo {
		goto a0
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fp
	if fp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fq {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fq + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	fr = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[176])))
	v = m.Env.PyObject_VectorcallMethod(m, nK, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6621(m, b2)
	a = m.M
	if v == 0 {
		c = 118
		goto a
	}
	nL = m.G9
	if v == nL {
		goto a1
	}
	nM = m.G10
	if v == nM {
		goto a1
	}
	nN = m.G5
	if v != nN {
		goto es
	}
a1:
	nO = m.G9
	k9 = base.B2i32(v == nO)
	goto U
es:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fs <= ft {
		k9 = ft
		goto U
	}
	A = v
	B = fs
	C = 118
	D = 0
	goto e
dC:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nT = m.G34
	if cJ == nT {
		goto u
	}
	nU = m.G12
	if cJ != nU {
		goto et
	}
	if e == bj {
		goto t
	}
	goto u
et:
	nV = m.G14
	if cJ != nV {
		goto u
	}
	if e == bj {
		goto t
	}
	nW = m.Env.PyUnicode_Equal(m, e, bj)
	a = m.M
	fA = base.B2i32(nW != 0)
	goto aG
dy:
	nX = m.G9
	if I == nX {
		goto a2
	}
	nY = m.G10
	if I == nY {
		goto a2
	}
	nZ = m.G5
	if I != nZ {
		goto eu
	}
a2:
	n0 = m.G9
	cK = base.B2i32(I == n0)
ev:
	fx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fx {
		goto a3
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fy
	if fy != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	fz = 0
	if cK < fz {
		aB = fw
		aC = e
		aD = fz
		goto g
	}
	fA = cK
	goto aG
eu:
	n1 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cK = n1
	goto ev
dx:
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fD {
		goto a4
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	if fE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a4:
	if fC == 0 {
		goto av
	}
	goto s
dj:
	n7 = m.Env.PyObject_GetAttr(m, cL, fH)
	a = m.M
	g = n7
	goto dk
dl:
	fJ = 0
	fK = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fK < fJ {
		dz = g
		dA = fJ
		goto C
	}
	fL = fK
	goto dm
dn:
	of = m.Env.PyObject_GetAttr(m, cN, fO)
	a = m.M
	h = of
	goto do
dp:
	fQ = 0
	fR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fR < fQ {
		dz = h
		dA = fQ
		goto C
	}
	fS = fR
	goto dq
dr:
	on = m.Env.PyObject_GetAttr(m, cO, fV)
	a = m.M
	i = on
	goto ds
dt:
	fX = 0
	fY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fY < fX {
		dz = i
		dA = fX
		goto C
	}
	fZ = fY
	goto du
dw:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
di:
	if gj == 0 {
		goto c8
	}
	pa = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[167])))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	pb = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if gK == 0 {
		goto ew
	}
	pc = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, cV, gJ)
	a = m.M
	aj = pc
ex:
	if aj != 0 {
		goto ey
	}
	c = 166
	goto a
dh:
	oJ = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[155])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oK = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(oK)+76))
	if gl == 0 {
		goto ez
	}
	oL = m.G9
	oM = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, cR, gk, oL)
	a = m.M
	gm = oM
eA:
	if 0 <= gm {
		goto eB
	}
	c = 128
	goto a
dd:
	oB = m.Env.PyObject_GetAttr(m, cQ, gc)
	a = m.M
	j = oB
	goto de
df:
	ge = 0
	gf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ge <= gf {
		gg = gf
		goto dg
	}
	aB = 127
	aC = j
	aD = ge
	goto g
ez:
	oN = m.G9
	oO = m.Env.PyObject_SetAttr(m, cR, gk, oN)
	a = m.M
	gm = oO
	goto eA
eB:
	oP = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[167])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	oQ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if gp == 0 {
		goto eC
	}
	oR = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, cS, gn)
	a = m.M
	af = oR
eD:
	if af != 0 {
		goto eE
	}
	c = 129
	goto a
eC:
	oS = m.Env.PyObject_GetAttr(m, cS, gn)
	a = m.M
	af = oS
	goto eD
eE:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[177])))
	gq = Fn6684(m, af, oU)
	a = m.M
	if gq == 0 {
		x = 129
		y = 0
		z = af
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gr {
		goto a5
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gs
	if gs != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gq
	oV = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[167])))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	oW = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if gu == 0 {
		goto eF
	}
	oX = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, cT, gt)
	a = m.M
	ag = oX
eG:
	if ag != 0 {
		goto eH
	}
	c = 130
	goto a
eF:
	oY = m.Env.PyObject_GetAttr(m, cT, gt)
	a = m.M
	ag = oY
	goto eG
eH:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[178])))
	gv = Fn6684(m, ag, o0)
	a = m.M
	if gv == 0 {
		a6 = ag
		a7 = 130
		a8 = 0
		goto i
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gw {
		goto a6
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gx
	if gx != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = gv
	gy = 131
	o1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gz = m.Env.PyObject_Size(m, o1)
	a = m.M
	if gz == -1 {
		c = gy
		goto a
	}
	ah = m.Env.PyLong_FromSsize_t(m, gz)
	a = m.M
	if ah == 0 {
		c = gy
		goto a
	}
	o2 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[179])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o3 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(o3)+72))
	if gB == 0 {
		goto eI
	}
	o4 = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, cU, gA)
	a = m.M
	ai = o4
eJ:
	if ai != 0 {
		goto eK
	}
	x = 131
	y = 0
	z = ah
	goto d
eI:
	o5 = m.Env.PyObject_GetAttr(m, cU, gA)
	a = m.M
	ai = o5
	goto eJ
eK:
	gC = 0
	gD = Fn6802(m, ah, ai)
	a = m.M
	if !(gC <= gD) {
		aE = ai
		bC = 131
		bD = gC
		bE = ah
		goto m
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gE {
		goto a7
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gF
	if gF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a7:
	gG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gG {
		goto a8
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gH
	if gH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if gD == 0 {
		aQ = aL
		goto ap
	}
	o6 = m.G9
	if aL == o6 {
		goto a9
	}
	o7 = m.G10
	if aL == o7 {
		goto a9
	}
	o8 = m.G5
	if aL != o8 {
		goto eL
	}
a9:
	o9 = m.G9
	hU = base.B2i32(aL == o9)
	goto ar
eL:
	gI = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if 0 <= gI {
		hU = gI
		goto ar
	}
	c = 131
	goto a
ew:
	pd = m.Env.PyObject_GetAttr(m, cV, gJ)
	a = m.M
	aj = pd
	goto ex
ey:
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[177])))
	gL = Fn6684(m, aj, pf)
	a = m.M
	if gL == 0 {
		a4 = aj
		a5 = 166
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gM {
		goto ba
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN
	if gN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gL
	pg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[167])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ph = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if gP == 0 {
		goto eM
	}
	pi = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, cW, gO)
	a = m.M
	ak = pi
eN:
	if ak != 0 {
		goto eO
	}
	c = 167
	goto a
eM:
	pj = m.Env.PyObject_GetAttr(m, cW, gO)
	a = m.M
	ak = pj
	goto eN
eO:
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[178])))
	cX = Fn6684(m, ak, pl)
	a = m.M
	if cX == 0 {
		bW = ak
		bX = 167
		bY = 0
		goto y
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gQ {
		goto bb
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gR
	if gR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cX
	bl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gS {
		gT = cX
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gS + 1
	pm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gT = pm
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bl
	pn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pn
	po = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[150])))
	if al == 0 {
		gX = bl
		goto eQ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gU {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gU + 1
eR:
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[151])))
	bm = m.Env.PyObject_VectorcallMethod(m, pq, b+16, int32(-2147483646), al)
	a = m.M
	Fn6621(m, bl)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gV {
		goto bc
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gW
	if gW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bc:
	if bm != 0 {
		goto eS
	}
	gX = 0
eQ:
	a9 = gX
	ba = 169
	bb = 0
	goto l
eS:
	gY = Fn6790(m, l0, bm, b+28)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gZ {
		goto bd
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g0
	if g0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bd:
	if gY == 1 {
		goto eT
	}
	if gY != 0 {
		c = 169
		goto a
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	am = pr
	goto K
eT:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 11
	goto c
db:
	g2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g2 {
		goto be
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g3
	if g3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
be:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	g4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g4 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = g4 + 1
eU:
	pw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pw
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	bn = m.Env.PyObject_VectorcallMethod(m, py, b+16, int32(-2147483646), int32(0))
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g5 {
		goto bf
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g6
	if g6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bf:
	g7 = 171
	if bn == 0 {
		c = g7
		goto a
	}
	g8 = Fn6790(m, l0, bn, b+28)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g9 {
		goto bg
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ha
	if ha != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bg:
	if g8 == 1 {
		goto eV
	}
	if g8 != 0 {
		c = g7
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hb {
		goto b
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hc
	if hc == 0 {
		V = cY
		goto f
	}
	goto b
eV:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b4 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hd {
		goto N
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = he
	if he != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 12
	goto c
da:
	if hi != 0 {
		goto eW
	}
	hj = 0
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[180])))
	hk = Fn6801(m, k, pD)
	a = m.M
	if hj <= hk {
		goto eX
	}
	A = k
	B = hj
	C = hh
	D = 0
	goto e
eY:
	if hn == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hy {
		b6 = aN
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hy + 1
	pK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b6 = pK
eZ:
	pL = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[145])))
	pM = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if hA == 0 {
		goto e0
	}
	pN = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, b6, hz)
	a = m.M
	aO = pN
e1:
	if aO != 0 {
		goto e2
	}
	be = 176
	bf = aN
	goto o
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hq {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = hq + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	pH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pH
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[144])))
	hr = 0
	bo = m.Env.PyObject_VectorcallMethod(m, pJ, b+16, int32(-2147483646), hr)
	a = m.M
	Fn6621(m, b5)
	a = m.M
	hs = 173
	if bo == hr {
		c = hs
		goto a
	}
	ht = Fn6790(m, l0, bo, b+28)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hu {
		goto bh
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hv
	if hv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bh:
	if ht == 1 {
		goto e4
	}
	if ht != 0 {
		c = hs
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hw = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hw {
		goto b
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hx
	if hx == 0 {
		V = c0
		goto f
	}
	goto b
eW:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ho {
		goto x
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hp
	if hp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto x
eX:
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hl {
		goto bi
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hm
	if hm != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bi:
	if hk != 0 {
		goto x
	}
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pG = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[159])))
	hn = Fn6801(m, pF, pG)
	a = m.M
	if 0 <= hn {
		goto eY
	}
	c = 174
	goto a
e4:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	goto c
e0:
	pO = m.Env.PyObject_GetAttr(m, b6, hz)
	a = m.M
	aO = pO
	goto e1
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	bp = m.Env.PyObject_VectorcallMethod(m, pQ, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6621(m, aN)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hB {
		goto bj
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hC
	if hC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bj:
	hD = 176
	if bp == 0 {
		c = hD
		goto a
	}
	hE = Fn6790(m, l0, bp, b+28)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hF {
		goto bk
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hG
	if hG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bk:
	if hE == 1 {
		goto c6
	}
	if hE != 0 {
		c = hD
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hH = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hH {
		goto bl
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hI
	if hI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto as
c2:
	p3 = m.Env.PyObject_GetAttr(m, b8, hW)
	a = m.M
	aS = p3
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	br = m.Env.PyObject_VectorcallMethod(m, p5, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6621(m, aR)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hY {
		goto bm
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hZ
	if hZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	h0 = 133
	if br == 0 {
		c = h0
		goto a
	}
	h1 = Fn6790(m, l0, br, b+28)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h2 {
		goto bn
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h3
	if h3 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bn:
	if h1 == 1 {
		goto cY
	}
	if h1 != 0 {
		c = h0
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h4 {
		goto bo
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = h5
	if h5 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto am
cV:
	ip = Fn6790(m, l0, bt, b+28)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iq {
		goto bp
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ir
	if ir != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bp:
	if ip == 1 {
		goto e5
	}
	if ip != 0 {
		c = 137
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c5 = qe
	goto H
e5:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
cR:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto bq
	}
	qh = m.G18
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, iw, qi)
	a = m.M
	if qj != 0 {
		goto e6
	}
	c = 139
	goto a
bq:
	ix = Fn6652(m, c7)
	a = m.M
	if ix != 0 {
		n = ix
		goto E
	}
	c = 139
	goto a
e6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
e7:
	iC = Fn6790(m, l0, bv, b+28)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iD {
		goto br
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iE
	if iE != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
br:
	if iC == 1 {
		goto e8
	}
	if iC == 0 {
		goto e9
	}
	c = 153
	goto a
cP:
	iy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iy {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = iy + 1
fa:
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[151])))
	bv = m.Env.PyObject_VectorcallMethod(m, qo, b+16, int32(-2147483646), ao)
	a = m.M
	Fn6621(m, J)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iz {
		goto bs
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iA
	if iA != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bs:
	if bv != 0 {
		goto e7
	}
	iB = 0
	goto cQ
e9:
	qp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c8 = qp
	goto G
e8:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	goto c
cJ:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ == 0 {
		goto bt
	}
	qs = m.G18
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, iJ, qt)
	a = m.M
	if qu != 0 {
		goto fb
	}
	c = 155
	goto a
bt:
	iK = Fn6652(m, da)
	a = m.M
	if iK != 0 {
		l = iK
		goto ai
	}
	c = 155
	goto a
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
cK:
	qy = m.Env.PyObject_GetAttr(m, db, iL)
	a = m.M
	K = qy
	goto cL
cM:
	iN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	qz = m.G11
	qA = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[147])))
	if iN == qz {
		goto fc
	}
	qB = m.G33
	if iN != qB {
		goto fd
	}
fc:
	qC = Fn6789(m, K, iO)
	a = m.M
	ap = qC
fe:
	if ap != 0 {
		goto ff
	}
	bW = K
	bX = 155
	bY = l
	goto y
fd:
	qD = m.Env.PyObject_GetItem(m, K, iO)
	a = m.M
	ap = qD
	goto fe
ff:
	iP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iP {
		goto bu
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iQ
	if iQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bu:
	qE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qF = m.G23
	if qE == qF {
		goto fg
	}
	iV = b + 20
	aq = 0
	aU = l
	iW = -2147483648
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	qG = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[163])))
	if ar == 0 {
		i6 = aq
		i7 = aU
		i8 = ap
		goto fi
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iX {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = iX + 1
fj:
	S = m.Env.PyObject_Vectorcall(m, aU, iV, iW, ar)
	a = m.M
	if aq == 0 {
		goto O
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iY {
		goto O
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iZ
	if iZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	i0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < i0 {
		goto bv
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = i1
	if i1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bv:
	i2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i2 {
		goto bw
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i3
	if i3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bw:
	i4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i4 {
		goto bx
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i5
	if i5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bx:
	if S != 0 {
		goto fk
	}
	de = 0
	i6 = de
	i7 = de
	i8 = de
fi:
	ds = i6
	dt = 155
	du = i7
	dv = i8
	goto ad
fg:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iR {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = iR + 1
fl:
	iS = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iS {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = iS + 1
fm:
	iT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iT {
		goto by
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iU
	if iU != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
by:
	iV = b + 16
	aq = dd
	aU = dc
	iW = 1
	goto fh
fk:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	i9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < i9 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = i9 + 1
fn:
	ja = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	cb = m.Env.PyObject_VectorcallMethod(m, qI, b+16, int32(-2147483646), int32(0))
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jb {
		goto bz
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jc
	if jc != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bz:
	if cb == 0 {
		c = 156
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jd {
		goto bA
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = je
	if je != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bA:
	df = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jf = *(*int32)(unsafe.Add(a, uint32(df)+4))
	qJ = m.G11
	qK = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[153])))
	if jf == qJ {
		goto fo
	}
	qL = m.G33
	if jf != qL {
		goto fp
	}
fo:
	qM = Fn6789(m, df, jg)
	a = m.M
	as = qM
fq:
	if as != 0 {
		goto fr
	}
	c = 157
	goto a
fp:
	qN = m.Env.PyObject_GetItem(m, df, jg)
	a = m.M
	as = qN
	goto fq
fr:
	jh = 0
	qO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ji = Fn6803(m, qO, as)
	a = m.M
	if !(jh <= ji) {
		W = as
		X = 0
		Y = 157
		Z = jh
		goto h
	}
	jj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jj {
		goto bB
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jk
	if jk != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bB:
	if ji == 0 {
		goto bC
	}
	qP = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[183])))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	qQ = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if jm == 0 {
		goto fs
	}
	qR = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, dg, jl)
	a = m.M
	at = qR
ft:
	if at != 0 {
		goto fu
	}
	c = 158
	goto a
bC:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jq {
		cc = aV
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jq + 1
	q6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cc = q6
fv:
	q7 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[145])))
	q8 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	js = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if js == 0 {
		goto fw
	}
	q9 = m.T0[js].(func(*base.Module, int32, int32) int32)(m, cc, jr)
	a = m.M
	aW = q9
fx:
	if aW != 0 {
		goto fy
	}
	be = 162
	bf = aV
	goto o
fs:
	qS = m.Env.PyObject_GetAttr(m, dg, jl)
	a = m.M
	at = qS
	goto ft
fu:
	qT = m.G1
	jn = 0
	qU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qV = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[184])))
	qW = m.Env.PyObject_SetItem(m, qU, qV, at)
	a = m.M
	if !(jn <= qW) {
		W = at
		X = 0
		Y = 158
		Z = jn
		goto h
	}
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		goto bD
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bD:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qZ = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[146])))
	q0 = m.Env.PyObject_DelItem(m, qY, qZ)
	a = m.M
	if !(0 <= q0) {
		c = 159
		goto a
	}
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q3 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[153])))
	q4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q5 = m.Env.PyObject_SetItem(m, q2, q3, q4)
	a = m.M
	if 0 <= q5 {
		goto bC
	}
	c = 160
	goto a
fw:
	ra = m.Env.PyObject_GetAttr(m, cc, jr)
	a = m.M
	aW = ra
	goto fx
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	bx = m.Env.PyObject_VectorcallMethod(m, rc, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6621(m, aV)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jt {
		goto bE
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ju
	if ju != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bE:
	jv = 162
	if bx == 0 {
		c = jv
		goto a
	}
	jw = Fn6790(m, l0, bx, b+28)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jx {
		goto bF
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jy
	if jy != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bF:
	if jw == 1 {
		goto cH
	}
	if jw != 0 {
		c = jv
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jz {
		goto bG
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jA
	if jA != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ae
cA:
	rj = m.Env.PyObject_GetAttr(m, dj, jM)
	a = m.M
	L = rj
	goto cB
cD:
	ro = m.Env.PyObject_GetItem(m, L, jQ)
	a = m.M
	au = ro
	goto cE
cF:
	jR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jR {
		goto bH
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jS
	if jS != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bH:
	rp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	rq = m.G23
	if rp == rq {
		goto fz
	}
	aY = n
	jX = b + 20
	av = 0
	jY = -2147483648
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	rr = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[163])))
	if aw == 0 {
		j8 = aY
		j9 = au
		ka = av
		goto fB
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jZ {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = jZ + 1
fC:
	T = m.Env.PyObject_Vectorcall(m, aY, jX, jY, aw)
	a = m.M
	if av == 0 {
		goto P
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j0 {
		goto P
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j1
	if j1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	j2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < j2 {
		goto bI
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = j3
	if j3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bI:
	j4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < j4 {
		goto bJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = j5
	if j5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bJ:
	j6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < j6 {
		goto bK
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = j7
	if j7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bK:
	if T != 0 {
		goto fD
	}
	dm = 0
	j8 = dm
	j9 = dm
	ka = dm
fB:
	kb = 0
	bF = j8
	bG = j9
	bH = 139
	bI = kb
	bJ = ka
	bK = kb
	goto q
fz:
	dk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jT {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jT + 1
fE:
	jU = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jU {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = jU + 1
fF:
	jV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jV {
		goto bL
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jW
	if jW != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bL:
	aY = dk
	jX = b + 16
	av = dl
	jY = 1
	goto fA
fD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	kc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kc {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = kc + 1
fG:
	kd = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	ce = m.Env.PyObject_VectorcallMethod(m, rt, b+16, int32(-2147483646), int32(0))
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ke {
		goto bM
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kf
	if kf != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bM:
	if ce == 0 {
		c = 140
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kg {
		goto bN
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kh
	if kh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bN:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ki = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	ru = m.G11
	rv = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[153])))
	if ki == ru {
		goto fH
	}
	rw = m.G33
	if ki != rw {
		goto fI
	}
fH:
	rx = Fn6789(m, dn, kj)
	a = m.M
	ax = rx
fJ:
	if ax != 0 {
		goto fK
	}
	c = 141
	goto a
fI:
	ry = m.Env.PyObject_GetItem(m, dn, kj)
	a = m.M
	ax = ry
	goto fJ
fK:
	do = 0
	rz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kk = Fn6803(m, rz, ax)
	a = m.M
	if !(do <= kk) {
		a6 = ax
		a7 = 141
		a8 = do
		goto i
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kl {
		goto bO
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = km
	if km != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bO:
	if kk == 0 {
		goto aa
	}
	rA = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[183])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	rB = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if ko == 0 {
		goto fL
	}
	rC = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, dp, kn)
	a = m.M
	ay = rC
fM:
	if ay != 0 {
		goto fN
	}
	c = 142
	goto a
fL:
	rD = m.Env.PyObject_GetAttr(m, dp, kn)
	a = m.M
	ay = rD
	goto fM
fN:
	rE = m.G1
	dq = 0
	rF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	rG = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[184])))
	rH = m.Env.PyObject_SetItem(m, rF, rG, ay)
	a = m.M
	if !(dq <= rH) {
		aE = ay
		bC = 142
		bD = dq
		bE = 0
		goto m
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kp {
		goto bP
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kq
	if kq != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bP:
	rI = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[145])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	rJ = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if ks == 0 {
		goto fO
	}
	rK = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, dr, kr)
	a = m.M
	N = rK
fP:
	if N != 0 {
		goto fQ
	}
	c = 143
	goto a
fO:
	rL = m.Env.PyObject_GetAttr(m, dr, kr)
	a = m.M
	N = rL
	goto fP
fQ:
	rM = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[167])))
	rN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if ku == 0 {
		goto fR
	}
	rO = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, N, kt)
	a = m.M
	az = rO
fS:
	if az != 0 {
		goto fT
	}
	aE = N
	bC = 143
	bD = dq
	bE = 0
	goto m
fR:
	rP = m.Env.PyObject_GetAttr(m, N, kt)
	a = m.M
	az = rP
	goto fS
fT:
	kv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kv {
		goto bQ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kw
	if kw != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bQ:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[185])))
	w = Fn6684(m, az, rR)
	a = m.M
	if w == 0 {
		a4 = az
		a5 = 143
		goto j
	}
	kx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kx {
		goto bR
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ky
	if ky != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bR:
	rS = m.G9
	if w == rS {
		goto bS
	}
	rT = m.G10
	if w == rT {
		goto bS
	}
	rU = m.G5
	if w != rU {
		goto fU
	}
bS:
	rV = m.G9
	kB = base.B2i32(w == rV)
	goto ab
fU:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if kz <= kA {
		kB = kA
		goto ab
	}
	ds = w
	dt = 143
	du = kz
	dv = 0
	goto ad
cz:
	l9 = dt
	ma = du
	mb = dv
	mc = 0
	goto S
r:
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	sa = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[153])))
	sb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	sc = m.Env.PyObject_SetItem(m, r9, sa, sb)
	a = m.M
	if 0 <= sc {
		goto aa
	}
	c = 147
	goto a
cy:
	kE = 146
	r0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kF = m.Env.PyObject_Size(m, r0)
	a = m.M
	if kF == -1 {
		c = kE
		goto a
	}
	o = m.Env.PyLong_FromSsize_t(m, kF)
	a = m.M
	if o == 0 {
		c = kE
		goto a
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r2 = m.G14
	if r1 != r2 {
		goto fV
	}
	kG = *(*int32)(unsafe.Add(a, uint32(o)))
	if kG <= 1073741823 {
		goto fW
	}
	U = o
Q:
	r4 = m.G1
	kK = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[146])))
	r7 = m.Env.PyObject_SetItem(m, r5, r6, U)
	a = m.M
	if kK <= r7 {
		goto fX
	}
	W = U
	X = 0
	Y = 146
	Z = kK
	goto h
bT:
	if 1073741823 < dw {
		U = cf
		goto Q
	}
	kJ = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kJ
	if kJ != 0 {
		U = cf
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	U = cf
	goto Q
fV:
	kI = m.Env.PyObject_Str(m, o)
	a = m.M
	if kI != 0 {
		goto fY
	}
	a6 = o
	a7 = 146
	a8 = 0
	goto i
fW:
	kH = kG + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kH
	cf = o
	dw = kH
	goto bT
fY:
	r3 = *(*int32)(unsafe.Add(a, uint32(o)))
	cf = kI
	dw = r3
	goto bT
fX:
	kL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kL {
		goto r
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kM
	if kM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto r
cv:
	sh = m.Env.PyObject_GetAttr(m, cg, kO)
	a = m.M
	a0 = sh
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	bz = m.Env.PyObject_VectorcallMethod(m, sj, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6621(m, aZ)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kQ {
		goto bU
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kR
	if kR != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bU:
	kS = 149
	if bz == 0 {
		c = kS
		goto a
	}
	kT = Fn6790(m, l0, bz, b+28)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kU {
		goto bV
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kV
	if kV != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bV:
	if kT == 1 {
		goto cs
	}
	if kT != 0 {
		c = kS
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kW {
		goto bW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kX
	if kX != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto X
W:
	sr = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[186])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ss = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if ld == 0 {
		goto fZ
	}
	st = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, dB, lc)
	a = m.M
	aA = st
f0:
	if aA != 0 {
		goto f1
	}
	c = 120
	goto a
fZ:
	su = m.Env.PyObject_GetAttr(m, dB, lc)
	a = m.M
	aA = su
	goto f0
f1:
	sv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = Fn6804(m, sv, aA)
	a = m.M
	if f == 0 {
		a4 = aA
		a5 = 120
		goto j
	}
	le = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < le {
		goto bX
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lf
	if lf != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bX:
	lg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sw = m.G43
	if lg != sw {
		lh = m.G1
		sx = *(*int32)(unsafe.Add(a, uint32(lg)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = lh + 40686
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = sx
		sy = m.G15
		sz = *(*int32)(unsafe.Add(a, uint32(sy)))
		sA = m.Env.PyErr_Format(m, sz, lh+20768, b)
		a = m.M
		x = 120
		y = 0
		z = f
		goto d
	}
	sB = m.G9
	if f == sB {
		goto bY
	}
	sC = m.G10
	if f == sC {
		goto bY
	}
	sD = m.G5
	if f != sD {
		goto f2
	}
bY:
	sE = m.G9
	lk = base.B2i32(f == sE)
f3:
	ll = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ll {
		goto bZ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lm
	if lm != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bZ:
	sF = m.G9
	sG = m.G10
	if lk != 0 {
		goto f4
	}
	O = sF
f5:
	ln = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ln {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ln + 1
f6:
	sH = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[158])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	sI = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(sI)+76))
	if lp == 0 {
		goto f7
	}
	sJ = m.T0[lp].(func(*base.Module, int32, int32, int32) int32)(m, dC, lo, O)
	a = m.M
	lq = sJ
f8:
	lr = 0
	if lr <= lq {
		goto f9
	}
	x = 120
	y = lr
	z = O
	goto d
f2:
	li = 0
	lj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if li <= lj {
		lk = lj
		goto f3
	}
	aB = 120
	aC = f
	aD = li
	goto g
f4:
	O = sG
	goto f5
f7:
	sK = m.Env.PyObject_SetAttr(m, dC, lo, O)
	a = m.M
	lq = sK
	goto f8
f9:
	ls = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ls {
		goto b0
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lt
	if lt != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b0:
	sL = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[156])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	sM = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(sM)+72))
	if lv == 0 {
		goto ga
	}
	sN = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, dD, lu)
	a = m.M
	p = sN
gb:
	dE = 121
	if p == 0 {
		c = dE
		goto a
	}
	sP = m.G9
	if p == sP {
		goto b1
	}
	sQ = m.G10
	if p == sQ {
		goto b1
	}
	sR = m.G5
	if p != sR {
		goto gc
	}
b1:
	sS = m.G9
	ly = base.B2i32(p == sS)
gd:
	lz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lz {
		goto b2
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lA
	if lA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b2:
	if ly != 0 {
		goto b3
	}
	sT = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[157])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	sU = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(sU)+72))
	if lC == 0 {
		goto ge
	}
	sV = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, dF, lB)
	a = m.M
	q = sV
gf:
	if q == 0 {
		c = dE
		goto a
	}
	sX = m.G9
	if q == sX {
		goto b4
	}
	sY = m.G10
	if q == sY {
		goto b4
	}
	sZ = m.G5
	if q != sZ {
		goto gg
	}
b4:
	s0 = m.G9
	lF = base.B2i32(q == s0)
gh:
	lG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lG {
		goto b5
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lH
	if lH != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b5:
	if lF != 0 {
		goto b3
	}
	s1 = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[158])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	s2 = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if lJ == 0 {
		goto gi
	}
	s3 = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, dG, lI)
	a = m.M
	r = s3
gj:
	if r == 0 {
		c = dE
		goto a
	}
	s5 = m.G9
	if r == s5 {
		goto b6
	}
	s6 = m.G10
	if r == s6 {
		goto b6
	}
	s7 = m.G5
	if r != s7 {
		goto gk
	}
b6:
	s8 = m.G9
	lM = base.B2i32(r == s8)
gl:
	lN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lN {
		goto b7
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lO
	if lO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
b7:
	if lM == 0 {
		goto b
	}
b3:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	lP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lP {
		ci = a2
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = lP + 1
	s9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ci = s9
gm:
	ta = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[145])))
	tb = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(tb)+72))
	if lR == 0 {
		goto gn
	}
	tc = m.T0[lR].(func(*base.Module, int32, int32) int32)(m, ci, lQ)
	a = m.M
	a3 = tc
gp:
	if a3 != 0 {
		goto gq
	}
	a4 = a2
	a5 = 122
	goto j
ga:
	sO = m.Env.PyObject_GetAttr(m, dD, lu)
	a = m.M
	p = sO
	goto gb
gc:
	lw = 0
	lx = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if lx < lw {
		dI = p
		dJ = lw
		goto B
	}
	ly = lx
	goto gd
ge:
	sW = m.Env.PyObject_GetAttr(m, dF, lB)
	a = m.M
	q = sW
	goto gf
gg:
	lD = 0
	lE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if lE < lD {
		dI = q
		dJ = lD
		goto B
	}
	lF = lE
	goto gh
gi:
	s4 = m.Env.PyObject_GetAttr(m, dG, lI)
	a = m.M
	r = s4
	goto gj
gk:
	lK = 0
	lL = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if lL < lK {
		dI = r
		dJ = lK
		goto B
	}
	lM = lL
	goto gl
gn:
	td = m.Env.PyObject_GetAttr(m, ci, lQ)
	a = m.M
	a3 = td
	goto gp
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	bB = m.Env.PyObject_VectorcallMethod(m, tf, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6621(m, a2)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lS {
		goto b8
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lT
	if lT != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
b8:
	lU = 122
	if bB == 0 {
		c = lU
		goto a
	}
	lV = Fn6790(m, l0, bB, b+28)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lW {
		goto b9
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = lX
	if lX != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b9:
	if lV == 1 {
		goto gr
	}
	if lV != 0 {
		c = lU
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	lY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < lY {
		goto b
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = lZ
	if lZ == 0 {
		V = dH
		goto f
	}
	goto b
gr:
	Fn6670(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
}
func Fn11815(m *base.Module, l0 int32) int32 {
	a := m.M
	var tL, b, iO, eQ, iP, tM, iQ, iR, bQ, tN, gy, tO, iS, iT, iU, iV int32
	var iW, g, iX, iY, tP, gz, tQ, cd, iZ, i0, tR, tS, tT, i1, ax, tU int32
	var i2, tV, i3, tW, tX, ay, ar, i4, i5, tY, tZ, gA, gB, i6, i7, i8 int32
	var i9, ce, ja, bR, jb, t0, l, jc, jd, je, jf, aN, t1, jg, t2, jh int32
	var t3, t4, ad, V, t5, ji, jj, t6, t7, t8, jk, t9, jl, jm, ua, cf int32
	var jn, jo, ub, gC, jp, uc, ud, gD, jq, ue, gE, jr, uf, ug, uh, gF int32
	var js, ui, uj, ae, uk, gG, jt, ul, um, af, un, ju, uo, jv, up, uq int32
	var P, ag, jw, ur, us, jx, gH, jy, jz, jA, jB, ut, uu, uv, uw, ux int32
	var uy, uz, uA, cg, uB, gI, eR, jC, as, uC, jD, uD, jE, uE, uF, Q int32
	var jF, uG, uH, jG, gJ, jH, jI, jJ, jK, uI, uJ, uK, uL, uM, uN, uO int32
	var uP, ch, uQ, gK, eS, jL, aO, a4, jM, jN, jO, jP, uR, jQ, uS, jR int32
	var uT, uU, a5, jS, jT, gL, gM, gN, gO, gP, bS, aP, jU, jV, jW, jX int32
	var uV, jY, uW, jZ, uX, uY, R, j0, uZ, u0, j1, gQ, j2, j3, j4, j5 int32
	var u1, u2, u3, u4, u5, u6, u7, u8, ci, u9, eT, gR, j6, aQ, a6, j7 int32
	var j8, j9, ka, va, kb, vb, kc, vc, vd, a7, eU, a8, kd, ke, kf, kg int32
	var ve, kh, vf, ki, vg, vh, a9, bT, kj, kk, kl, km, bU, kn, ko, vi int32
	var vj, kp, eV, kq, kr, ks, kt, ku, vk, gS, vl, cj, kv, kw, vm, vn int32
	var vo, kx, az, vp, ky, vq, kz, vr, vs, aA, Y, kA, kB, vt, vu, gT int32
	var gU, kC, kD, kE, kF, ck, bV, kG, kH, vv, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, f, h, n, e, vw, kQ, vx, kR, vy, vz, d, vA, kS, vB int32
	var kT, vC, vD, c, at, vE, kU, vF, kV, vG, vH, i, aB, vI, vJ, vK int32
	var vL, kW, kX, kY, kZ, vM, gV, vN, cl, k0, k1, vO, vP, vQ, k2, aC int32
	var vR, k3, vS, k4, vT, vU, ah, k5, k6, k7, k8, gW, vV, k9, vW, vX int32
	var vY, vZ, v0, v1, v2, v3, v4, v5, v6, eW, gX, v7, eX, la, v8, cm int32
	var lb, v9, wa, aD, wb, wc, lc, wd, we, ld, le, lf, lg, lh, aR, li int32
	var lj, aS, lk, ll, wf, wg, lm, wh, wi, ln, wj, lo, lp, wk, wl, wm int32
	var lq, wn, lr, wo, wp, ls, wq, wr, ws, wt, wu, lt, wv, lu, lv, lw int32
	var ww, lx, ly, wx, wy, lz, wz, lA, lB, wA, lC, lD, lE, wB, lF, wC int32
	var lG, wD, lH, wE, lI, gY, lJ, wF, wG, lK, wH, lL, wI, wJ, aT, wK int32
	var aU, lM, wL, lN, Z, ba, wM, wN, cn, lO, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, wO, wP, gZ, g0, lX, lY, lZ, l1, bW, l2, co, l3, T, l4 int32
	var l5, l6, l7, l8, l9, ma, mb, mc, md, wQ, g1, wR, cp, me, mf, wS int32
	var wT, wU, mg, aE, wV, mh, wW, mi, wX, wY, ai, mj, mk, ml, mm, g2 int32
	var wZ, mn, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, eY, aV, aF int32
	var mo, xb, xc, xd, mp, mq, bX, eZ, mr, ms, bY, mt, xe, xf, mu, cq int32
	var mv, mw, e0, xg, xh, g3, g4, mx, my, mz, mA, bZ, mB, mC, cr, aj int32
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, xi, xj, r, cs, xk, mN int32
	var xl, xm, xn, xo, e1, mO, xp, ct, g5, mP, g6, mQ, mR, mS, mT, cu int32
	var mU, g7, g8, g9, xq, xr, ha, mV, xs, hb, mW, xt, mX, mY, aG, xu int32
	var xv, xw, xx, xy, e2, mZ, m0, xz, xA, xB, m1, xC, xD, m2, xE, xF int32
	var xG, xH, xI, m3, xJ, xK, xL, xM, aH, xN, xO, xP, xQ, xR, e3, m4 int32
	var m5, aW, m6, xS, xT, cv, m7, e4, O, m8, m9, na, xU, xV, aa, hc int32
	var xW, nb, nc, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7, e5, x8 int32
	var e6, hd, nd, aX, x9, ya, cw, ne, nf, ng, nh, ni, nj, nk, nl, nm int32
	var nn, no, np, e7, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, yb, yc, cx, nJ, nK, nL, cy, nM, nN int32
	var j, k, yd, ye, yf, yg, nO, nP, nQ, nR, yh, au, nS, e8, nT, yi int32
	var nU, nV, bb, yj, yk, nW, nX, nY, nZ, yl, cz, n0, ym, bc, n1, yn int32
	var cA, n2, yo, yp, aY, n3, n4, yq, cB, yr, ys, yt, yu, yv, am, n5 int32
	var n6, n7, n8, yw, yx, n9, cC, e9, oa, he, ob, oc, od, oe, yy, hf int32
	var fa, of, ak, yz, hg, yA, og, hh, yB, yC, hi, oh, yD, yE, yF, yG int32
	var oi, oj, t, ok, ol, om, yH, yI, on, oo, fb, op, yJ, hj, fc, oq int32
	var yK, or, hk, os, ot, cD, yL, yM, yN, yO, hl, ou, ov, ow, yP, yQ int32
	var yR, fd, ox, fe, oy, hm, oz, hn, oA, oB, oC, cE, cF, cG, oD, oE int32
	var ab, oF, oG, yS, yT, ff, b0, oH, yU, b1, yV, cH, oI, yW, yX, oJ int32
	var oK, o, p, q, oL, b2, oM, yY, yZ, oN, oO, oP, oQ, b3, cI, y0 int32
	var y1, y2, y3, oR, oS, fg, oT, y4, oU, oV, bd, y5, y6, oW, oX, oY int32
	var oZ, aZ, o0, o1, y7, cJ, y8, y9, za, zb, zc, an, o2, o3, zd, ze int32
	var o4, cK, fh, o5, o6, o7, o8, o9, zf, ho, fi, pa, s, zg, pb, zh int32
	var pc, zi, zj, ac, zk, be, zl, pd, pe, zm, zn, zo, cL, hp, pf, hq int32
	var pg, ph, pi, pj, cM, pk, hr, hs, ht, zp, zq, hu, pl, zr, zs, hv int32
	var pm, zt, zu, cN, pn, fj, cO, po, pp, zv, pq, zw, pr, zx, zy, a0 int32
	var zz, ps, zA, pt, zB, zC, bf, pu, a1, pv, pw, px, py, pz, zD, pA int32
	var zE, pB, zF, zG, S, hw, pC, zH, zI, pD, hx, pE, pF, pG, pH, zJ int32
	var zK, zL, zM, zN, zO, zP, zQ, cP, zR, fk, hy, pI, a2, ao, pJ, pK int32
	var pL, pM, pN, pO, b4, pP, pQ, zS, zT, pR, fl, pS, pT, pU, pV, b5 int32
	var pW, pX, zU, zV, pY, ap, pZ, p0, zW, zX, hz, p1, zY, zZ, p2, cQ int32
	var fm, z0, z1, p3, p4, fn, p5, hA, z2, z3, W, p6, p7, z4, p8, z5 int32
	var av, z6, z7, z8, z9, p9, qa, hB, qb, qc, qd, qe, qf, qg, qh, hC int32
	var Aa, Ab, Ac, Ad, cR, cS, qi, qj, fo, qk, ql, Ae, hD, Af, qm, b6 int32
	var hE, hF, hG, a3, qn, qo, qp, qq, qr, qs, fp, qt, qu, qv, qw, qx int32
	var b7, b8, hH, hI, hJ, hK, qy, qz, Ag, Ah, Ai, Aj, Ak, bg, aI, aJ int32
	var aK, aL, aM, fq, qA, qB, qC, qD, qE, qF, qG, qH, qI, fr, hL, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, hM, qJ, qK, qL, qM int32
	var qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2 int32
	var q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, hN, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, re, hO, hP int32
	var hQ, hR, fJ, fK, fL, fM, fN, cT, rf, rg, rh, b9, ri, rj, rk, rl int32
	var rm, rn, ca, ro, rp, rq, rr, rs, bt, rt, hS, hT, hU, hV, hW, hX int32
	var hY, aw, ru, rv, rw, rx, al, ry, rz, rA, hZ, rB, rC, rD, rE, rF int32
	var rG, aq, h0, h1, h2, cU, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ int32
	var rR, cb, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si int32
	var sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, fO int32
	var sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN int32
	var sO, sP, sQ, sR, sS, sT, sU, sV, in, io, ip, iq, ir, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, sW, sX, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var sY, sZ, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, s0, iJ, iK, X, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, s1 int32
	var s2, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, s3, s4, bP, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, s5, s6 int32
	var s7, gt, gu, gv, U, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, s8, s9, ta, gw, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, tb, tc, td, te int32
	var tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu int32
	var tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI int32
	var iL, iM, gx int64
	var Al, Am, An, Ao, tJ, iN, tK, Ap, Aq, cc, Ar float64
	_, _, _, _, _, _ = tN, yj, yO, yR, y5, Ak
	tL = m.G0
	b = tL - 64
	m.G0 = b
	iO = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[187])))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[188])))
	if iP < 1 {
		goto aB
	}
	tM = *(*int32)(unsafe.Add(a, uint32(eQ)+16))
	if tM != 24 {
		goto aB
	}
	iQ = m.G1
	iR = iP + -1
	*(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[188]))) = iR
	bQ = *(*int32)(unsafe.Add(a, uint32(iQ+939764+iR<<2)+696))
	iL = 0
	*(*int64)(unsafe.Add(a, uint32(bQ)+16)) = iL
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = iL
	*(*int64)(unsafe.Add(a, uint32(bQ))) = iL
	tN = m.Env.PyObject_Init(m, bQ, eQ)
	a = m.M
	m.Env.PyObject_GC_Track(m, bQ)
	a = m.M
	g = bQ
cr:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
	iX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iX {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iX + 1
cs:
	iY = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[189])))
	gz = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[190])))
	tQ = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, tP, gz, tQ)
	a = m.M
	if cd == 0 {
		goto ct
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iZ {
		ax = cd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = iZ + 1
	ax = cd
aC:
	tU = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[191])))
	tV = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(tV)+72))
	if i3 == 0 {
		goto cu
	}
	tW = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, ax, i2)
	a = m.M
	ay = tW
cv:
	if ay != 0 {
		goto cw
	}
	ar = 0
	ne = ar
	nf = ax
	ng = 33
	nh = ar
	ni = ar
	nj = ar
	nk = ar
	nl = ar
	nm = ar
	nn = ar
	no = ar
	np = ar
cx:
	e7 = 0
	nq = ne
	nr = nf
	ns = ng
	nt = nh
	nu = ni
	nv = nj
	nw = nk
	nx = nl
	ny = nm
	nz = nn
	nA = no
	nB = np
	nC = e7
	nD = e7
	nE = e7
	nF = e7
cy:
	fs = nq
	ft = nr
	fu = ns
	fv = nt
	fw = nu
	fx = nv
	fy = nw
	fz = nx
	fA = ny
	fB = nz
	fC = nA
	fD = nB
	fE = 0
	fF = nC
	fG = nD
	fH = nE
	fI = nF
B:
	re = 0
	fP = b
	fQ = g
	fR = fs
	fS = ft
	fT = fu
	fU = fv
	fV = fw
	fW = fx
	fX = fy
	fY = fz
	fZ = fA
	f0 = fB
	f1 = fC
	f2 = fD
	f3 = fE
	f4 = re
	f5 = re
	f6 = fF
	f7 = fG
	f8 = fH
	f9 = fI
cz:
	sY = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < sY {
		dC = fP
		dD = fQ
		dE = fR
		dF = fT
		dG = fU
		dH = fV
		dI = fW
		dJ = fX
		dK = fY
		dL = fZ
		dM = f0
		dN = f1
		dO = f2
		dP = f3
		dQ = f4
		dR = f5
		dS = f6
		dT = f7
		dU = f8
		dV = f9
		goto C
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = sZ
	if sZ != 0 {
		dC = fP
		dD = fQ
		dE = fR
		dF = fT
		dG = fU
		dH = fV
		dI = fW
		dJ = fX
		dK = fY
		dL = fZ
		dM = f0
		dN = f1
		dO = f2
		dP = f3
		dQ = f4
		dR = f5
		dS = f6
		dT = f7
		dU = f8
		dV = f9
		goto C
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	dC = fP
	dD = fQ
	dE = fR
	dF = fT
	dG = fU
	dH = fV
	dI = fW
	dJ = fX
	dK = fY
	dL = fZ
	dM = f0
	dN = f1
	dO = f2
	dP = f3
	dQ = f4
	dR = f5
	dS = f6
	dT = f7
	dU = f8
	dV = f9
C:
	s0 = 0
	if dP != 0 {
		bu = s0
		bv = dC
		bw = dD
		bx = dE
		by = dF
		bz = dG
		bA = dH
		bB = dI
		bC = dJ
		bD = dK
		bE = dL
		bF = dM
		bG = dN
		bH = dO
		bI = dP
		bJ = dQ
		bK = dR
		bL = dS
		bM = dT
		bN = dU
		bO = dV
		goto j
	}
	dW = s0
	dX = dC
	dY = dD
	dZ = dE
	d0 = dF
	d1 = dG
	d2 = dH
	d3 = dI
	d4 = dJ
	d5 = dK
	d6 = dL
	d7 = dM
	d8 = dN
	d9 = dO
	ea = dQ
	eb = dR
	ec = dS
	ed = dT
	ee = dU
	ef = dV
D:
	if ed == 0 {
		bP = dW
		ga = dX
		gb = dY
		gc = dZ
		gd = d0
		ge = d1
		gf = d2
		gg = d3
		gh = d4
		gi = d5
		gj = d6
		gk = d7
		gl = d8
		gm = d9
		gn = ea
		gp = eb
		gq = ec
		gr = ee
		gs = ef
		goto E
	}
	eg = dW
	eh = dX
	ei = dY
	ej = dZ
	ek = d0
	el = d1
	em = d2
	en = d3
	eo = d4
	ep = d5
	eq = d6
	er = d7
	es = d8
	et = d9
	eu = ea
	ev = eb
	ew = ec
	ex = ed
	ey = ee
	ez = ef
aD:
	s3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < s3 {
		bP = eg
		ga = eh
		gb = ei
		gc = ej
		gd = ek
		ge = el
		gf = em
		gg = en
		gh = eo
		gi = ep
		gj = eq
		gk = er
		gl = es
		gm = et
		gn = eu
		gp = ev
		gq = ew
		gr = ey
		gs = ez
		goto E
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = s4
	if s4 != 0 {
		bP = eg
		ga = eh
		gb = ei
		gc = ej
		gd = ek
		ge = el
		gf = em
		gg = en
		gh = eo
		gi = ep
		gj = eq
		gk = er
		gl = es
		gm = et
		gn = eu
		gp = ev
		gq = ew
		gr = ey
		gs = ez
		goto E
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	bP = eg
	ga = eh
	gb = ei
	gc = ej
	gd = ek
	ge = el
	gf = em
	gg = en
	gh = eo
	gi = ep
	gj = eq
	gk = er
	gl = es
	gm = et
	gn = eu
	gp = ev
	gq = ew
	gr = ey
	gs = ez
E:
	s5 = 0
	if bP == s5 {
		goto F
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < s6 {
		goto F
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = s7
	if s7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
F:
	u = ga
	v = gb
	w = gc
	x = gr
	y = s5
	z = gd
	A = gf
	B = gg
	C = gh
	D = gi
	E = gj
	F = gk
	G = gl
	H = gm
	I = gn
	J = gp
	K = gq
	L = gs
	N = ge
a:
	s8 = m.G1
	Fn11713(m, s8+66380, z, s8+1896)
	a = m.M
	s9 = 0
	ta = u
	gw = v
	eA = w
	eB = x
	eC = y
	eD = A
	eE = B
	eF = C
	eG = D
	eH = E
	eI = F
	eJ = G
	eK = H
	eL = I
	eM = J
	eN = K
	eO = L
	eP = N
cA:
	if eA == 0 {
		goto G
	}
	tb = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < tb {
		goto G
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = tc
	if tc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
G:
	if eP == 0 {
		goto H
	}
	td = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < td {
		goto H
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = te
	if te != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
H:
	if eD == 0 {
		goto I
	}
	tf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < tf {
		goto I
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = tg
	if tg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
I:
	if eE == 0 {
		goto J
	}
	th = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < th {
		goto J
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = ti
	if ti != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
J:
	if eF == 0 {
		goto K
	}
	tj = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < tj {
		goto K
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = tk
	if tk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
K:
	if eG == 0 {
		goto L
	}
	tl = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < tl {
		goto L
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = tm
	if tm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
L:
	if eH == 0 {
		goto M
	}
	tn = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < tn {
		goto M
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = to
	if to != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
M:
	if eI == 0 {
		goto N
	}
	tp = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < tp {
		goto N
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = tq
	if tq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
N:
	if eJ == 0 {
		goto O
	}
	tr = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < tr {
		goto O
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ts
	if ts != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
O:
	if eK == 0 {
		goto P
	}
	tt = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < tt {
		goto P
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = tu
	if tu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
P:
	if eO == 0 {
		goto Q
	}
	tv = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < tv {
		goto Q
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = tw
	if tw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
Q:
	if eB == 0 {
		goto R
	}
	tx = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < tx {
		goto R
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = ty
	if ty != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
R:
	if eN == 0 {
		goto S
	}
	tz = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < tz {
		goto S
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = tA
	if tA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
S:
	if eM == 0 {
		goto T
	}
	tB = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < tB {
		goto T
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = tC
	if tC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
T:
	if eL == 0 {
		goto U
	}
	tD = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < tD {
		goto U
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = tE
	if tE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
U:
	if eC == 0 {
		goto V
	}
	tF = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < tF {
		goto V
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = tG
	if tG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
V:
	tH = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < tH {
		goto aE
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = tI
	if tI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
aE:
	m.G0 = ta + 64
	return s9
n:
	U = 0
	u = b
	v = gt
	w = U
	x = U
	y = gu
	z = gv
	A = U
	B = U
	C = U
	D = U
	E = U
	F = U
	G = U
	H = U
	I = U
	J = U
	K = U
	L = U
	N = U
	goto a
aB:
	gy = 0
	tO = *(*int32)(unsafe.Add(a, uint32(eQ)+152))
	iS = m.T0[tO].(func(*base.Module, int32, int32) int32)(m, eQ, gy)
	a = m.M
	if iS != 0 {
		g = iS
		goto cr
	}
	iT = 32
	iU = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < iV {
		gt = iU
		gu = gy
		gv = iT
		goto n
	}
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(iW))) = iV + 1
	gt = iW
	gu = gy
	gv = iT
	goto n
aF:
	gt = g
	gu = 0
	gv = 33
	goto n
ct:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto cB
	}
	tR = m.G18
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = m.Env.PyErr_GivenExceptionMatches(m, i0, tS)
	a = m.M
	if tT == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	i1 = Fn11738(m, gz)
	a = m.M
	if i1 == 0 {
		goto aF
	}
	ax = i1
	goto aC
cu:
	tX = m.Env.PyObject_GetAttr(m, ax, i2)
	a = m.M
	ay = tX
	goto cv
j:
	s1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < s1 {
		dW = bu
		dX = bv
		dY = bw
		dZ = bx
		d0 = by
		d1 = bz
		d2 = bA
		d3 = bB
		d4 = bC
		d5 = bD
		d6 = bE
		d7 = bF
		d8 = bG
		d9 = bH
		ea = bJ
		eb = bK
		ec = bL
		ed = bM
		ee = bN
		ef = bO
		goto D
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = s2
	if s2 != 0 {
		dW = bu
		dX = bv
		dY = bw
		dZ = bx
		d0 = by
		d1 = bz
		d2 = bA
		d3 = bB
		d4 = bC
		d5 = bD
		d6 = bE
		d7 = bF
		d8 = bG
		d9 = bH
		ea = bJ
		eb = bK
		ec = bL
		ed = bM
		ee = bN
		ef = bO
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	dW = bu
	dX = bv
	dY = bw
	dZ = bx
	d0 = by
	d1 = bz
	d2 = bA
	d3 = bB
	d4 = bC
	d5 = bD
	d6 = bE
	d7 = bF
	d8 = bG
	d9 = bH
	ea = bJ
	eb = bK
	ec = bL
	ed = bM
	ee = bN
	ef = bO
	goto D
W:
	X = 0
	bu = X
	bv = b
	bw = g
	bx = l
	by = iJ
	bz = ae
	bA = af
	bB = X
	bC = X
	bD = X
	bE = X
	bF = X
	bG = X
	bH = X
	bI = iK
	bJ = X
	bK = X
	bL = X
	bM = X
	bN = X
	bO = X
	goto j
o:
	if dk == 0 {
		dC = dh
		dD = di
		dE = dj
		dF = dl
		dG = dm
		dH = dn
		dI = do
		dJ = dp
		dK = dq
		dL = dr
		dM = ds
		dN = dt
		dO = du
		dP = dv
		dQ = dw
		dR = dx
		dS = dy
		dT = dz
		dU = dA
		dV = dB
		goto C
	}
	fP = dh
	fQ = di
	fR = dj
	fS = dk
	fT = dl
	fU = dm
	fV = dn
	fW = do
	fX = dp
	fY = dq
	fZ = dr
	f0 = ds
	f1 = dt
	f2 = du
	f3 = dv
	f4 = dw
	f5 = dx
	f6 = dy
	f7 = dz
	f8 = dA
	f9 = dB
	goto cz
X:
	sW = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < sW {
		dh = cV
		di = cW
		dj = cX
		dk = cY
		dl = cZ
		dm = c0
		dn = c1
		do = c2
		dp = c3
		dq = c4
		dr = c5
		ds = c6
		dt = c7
		du = c8
		dv = da
		dw = db
		dx = dc
		dy = dd
		dz = de
		dA = df
		dB = dg
		goto o
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = sX
	if sX != 0 {
		dh = cV
		di = cW
		dj = cX
		dk = cY
		dl = cZ
		dm = c0
		dn = c1
		do = c2
		dp = c3
		dq = c4
		dr = c5
		ds = c6
		dt = c7
		du = c8
		dv = da
		dw = db
		dx = dc
		dy = dd
		dz = de
		dA = df
		dB = dg
		goto o
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	dh = cV
	di = cW
	dj = cX
	dk = cY
	dl = cZ
	dm = c0
	dn = c1
	do = c2
	dp = c3
	dq = c4
	dr = c5
	ds = c6
	dt = c7
	du = c8
	dv = da
	dw = db
	dx = dc
	dy = dd
	dz = de
	dA = df
	dB = dg
	goto o
aG:
	if iB == 0 {
		dh = in
		di = io
		dj = ip
		dk = iq
		dl = ir
		dm = is
		dn = it
		do = iu
		dp = iv
		dq = iw
		dr = ix
		ds = iy
		dt = iz
		du = iA
		dv = iC
		dw = iD
		dx = iE
		dy = iF
		dz = iG
		dA = iH
		dB = iI
		goto o
	}
	cV = in
	cW = io
	cX = ip
	cY = iq
	cZ = ir
	c0 = is
	c1 = it
	c2 = iu
	c3 = iv
	c4 = iw
	c5 = ix
	c6 = iy
	c7 = iz
	c8 = iA
	c9 = iB
	da = iC
	db = iD
	dc = iE
	dd = iF
	de = iG
	df = iH
	dg = iI
	goto X
aH:
	sU = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sU {
		goto aI
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = sV
	if sV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
aI:
	in = sy
	io = sz
	ip = sA
	iq = sT
	ir = sC
	is = sQ
	it = sD
	iu = sE
	iv = sF
	iw = sG
	ix = sH
	iy = sI
	iz = sJ
	iA = sK
	iB = sL
	iC = sM
	iD = sN
	iE = sO
	iF = sP
	iG = sS
	iH = sB
	iI = sR
	goto aG
aJ:
	sx = 0
	fO = sc
	sy = sd
	sz = se
	sA = sf
	sB = sg
	sC = sh
	sD = si
	sE = sj
	sF = sk
	sG = sl
	sH = sm
	sI = sn
	sJ = so
	sK = sp
	sL = sq
	sM = sr
	sN = sx
	sO = sx
	sP = ss
	sQ = st
	sR = su
	sS = sv
	sT = sw
	goto aH
aK:
	sc = rS
	sd = rT
	se = rU
	sf = rV
	sg = rW
	sh = rX
	si = rY
	sj = rZ
	sk = r0
	sl = r1
	sm = r2
	sn = r3
	so = r4
	sp = r5
	sq = 0
	sr = r6
	ss = r7
	st = r8
	su = r9
	sv = sa
	sw = sb
	goto aJ
Y:
	rS = h3
	rT = h4
	rU = h5
	rV = h6
	rW = h7
	rX = h8
	rY = h9
	rZ = ia
	r0 = ib
	r1 = ic
	r2 = id
	r3 = ie
	r4 = ig
	r5 = ih
	r6 = ii
	r7 = ij
	r8 = ik
	r9 = il
	sa = im
	sb = 0
	goto aK
aL:
	cb = 0
	h3 = rH
	h4 = b
	h5 = g
	h6 = rI
	h7 = cb
	h8 = rJ
	h9 = rK
	ia = rL
	ib = rM
	ic = rN
	id = rO
	ie = rP
	ig = cb
	ih = cb
	ii = rQ
	ij = cb
	ik = rR
	il = cb
	im = cb
	goto Y
Z:
	cU = 0
	rH = h0
	rI = l
	rJ = h1
	rK = af
	rL = cU
	rM = cU
	rN = cU
	rO = cU
	rP = cU
	rQ = h2
	rR = ae
	goto aL
aM:
	aq = 0
	cV = b
	cW = g
	cX = l
	cY = rB
	cZ = rC
	c0 = ae
	c1 = af
	c2 = aq
	c3 = aq
	c4 = aq
	c5 = aq
	c6 = aq
	c7 = aq
	c8 = aq
	c9 = rD
	da = rE
	db = rF
	dc = rG
	dd = aq
	de = aq
	df = aq
	dg = aq
	goto X
aN:
	hZ = 0
	rB = hZ
	rC = ry
	rD = rz
	rE = rA
	rF = hZ
	rG = hZ
	goto aM
aO:
	al = 0
	sc = ru
	sd = b
	se = g
	sf = l
	sg = al
	sh = rv
	si = af
	sj = rw
	sk = al
	sl = al
	sm = al
	sn = al
	so = al
	sp = al
	sq = rx
	sr = al
	ss = al
	st = ae
	su = al
	sv = al
	sw = al
	goto aJ
aa:
	aw = 0
	u = b
	v = g
	w = hS
	x = aw
	y = hT
	z = hU
	A = hV
	B = hW
	C = aw
	D = aw
	E = aw
	F = aw
	G = aw
	H = aw
	I = hX
	J = aw
	K = aw
	L = aw
	N = hY
	goto a
aP:
	hS = l
	hT = 0
	hU = rt
	hV = af
	hW = bT
	hX = kp
	hY = ae
	goto aa
aQ:
	rt = 58
	goto aP
aR:
	bt = 0
	u = b
	v = g
	w = f
	x = bt
	y = rq
	z = rr
	A = h
	B = n
	C = d
	D = c
	E = i
	F = bt
	G = bt
	H = bt
	I = rs
	J = bt
	K = bt
	L = bt
	N = e
	goto a
aS:
	rq = 0
	rr = ro
	rs = rp
	goto aR
aT:
	rq = aN
	rr = 66
	rs = 0
	goto aR
aU:
	ca = 0
	bu = rj
	bv = b
	bw = g
	bx = f
	by = rk
	bz = e
	bA = h
	bB = n
	bC = d
	bD = c
	bE = i
	bF = ca
	bG = ca
	bH = ca
	bI = ah
	bJ = rl
	bK = rm
	bL = ca
	bM = rn
	bN = ca
	bO = ca
	goto j
ab:
	ri = 0
	rj = aS
	rk = 67
	rl = ri
	rm = ri
	rn = aR
	goto aU
aV:
	b9 = 0
	u = b
	v = g
	w = f
	x = b9
	y = rf
	z = rg
	A = h
	B = n
	C = d
	D = c
	E = i
	F = T
	G = b9
	H = b9
	I = rh
	J = b9
	K = b9
	L = b9
	N = e
	goto a
aW:
	rf = 0
	rg = 69
	rh = mc
	goto aV
p:
	cT = 0
	u = b
	v = g
	w = f
	x = cT
	y = fJ
	z = fK
	A = h
	B = n
	C = d
	D = c
	E = i
	F = fL
	G = fM
	H = cT
	I = fN
	J = cT
	K = cT
	L = cT
	N = e
	goto a
ac:
	fJ = 0
	fK = hO
	fL = hP
	fM = hQ
	fN = hR
	goto p
ad:
	fJ = hN
	fK = nL
	fL = T
	fM = aj
	fN = 0
	goto p
aX:
	h3 = qY
	h4 = b
	h5 = g
	h6 = qZ
	h7 = q0
	h8 = q1
	h9 = q2
	ia = q3
	ib = q4
	ic = q5
	id = q6
	ie = q7
	ig = q8
	ih = q9
	ii = 0
	ij = ra
	ik = rb
	il = rc
	im = rd
	goto Y
aY:
	qY = qJ
	qZ = qK
	q0 = qL
	q1 = qM
	q2 = qN
	q3 = qO
	q4 = qP
	q5 = qQ
	q6 = qR
	q7 = qS
	q8 = qT
	q9 = qU
	ra = qV
	rb = qW
	rc = qX
	rd = 0
	goto aX
f:
	hM = 0
	qJ = bh
	qK = bi
	qL = hM
	qM = bj
	qN = bk
	qO = bl
	qP = bm
	qQ = bn
	qR = bo
	qS = bp
	qT = bq
	qU = br
	qV = hM
	qW = bs
	qX = hM
	goto aY
ae:
	bh = hL
	bi = f
	bj = 80
	bk = h
	bl = n
	bm = d
	bn = c
	bo = i
	bp = j
	bq = k
	br = 0
	bs = e
	goto f
aZ:
	fr = 0
	cV = b
	cW = g
	cX = f
	cY = qA
	cZ = qB
	c0 = e
	c1 = h
	c2 = n
	c3 = d
	c4 = c
	c5 = i
	c6 = qC
	c7 = qD
	c8 = fr
	c9 = qE
	da = qF
	db = qG
	dc = qH
	dd = fr
	de = qI
	df = fr
	dg = fr
	goto X
e:
	fq = 0
	qA = fq
	qB = aI
	qC = aJ
	qD = aK
	qE = aL
	qF = fq
	qG = aM
	qH = fq
	qI = fq
	goto aZ
q:
	yd = m.G9
	if d == yd {
		goto a0
	}
	ye = m.G10
	if d == ye {
		goto a0
	}
	yf = m.G5
	if d != yf {
		goto cC
	}
a0:
	yg = m.G9
	nQ = base.B2i32(d == yg)
cD:
	if nQ == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	nR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nR
	yh = m.G49
	au = Fn11720(m, yh, b+44, -2147483647)
	a = m.M
	if au != 0 {
		goto cF
	}
	hO = 81
	hP = j
	hQ = k
	hR = nR
	goto ac
cG:
	nG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nG {
		goto a1
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nH
	if nH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a1:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw
	yb = m.G26
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	cx = Fn11720(m, yc, b+44, -2147483647)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nJ {
		goto a2
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nK
	if nK != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a2:
	nL = 72
	if cx == 0 {
		hN = nI
		goto ad
	}
	cy = 0
	Fn11747(m, cx, cy, cy)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < nM {
		hN = cy
		goto ad
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = nN
	if nN != 0 {
		hN = cy
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	fJ = cy
	fK = nL
	fL = T
	fM = aj
	fN = 0
	goto p
cw:
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i4 {
		goto a3
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i5
	if i5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a3:
	tY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	tZ = m.G23
	if tY == tZ {
		goto cH
	}
	ce = ay
	ja = b + 56
	bR = 0
	jb = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	t0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t0
	l = Fn11720(m, ce, ja, jb)
	a = m.M
	if bR == 0 {
		goto af
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jc {
		goto af
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jd
	if jd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	je = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < je {
		goto a4
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jf
	if jf != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
a4:
	aN = 0
	if l != 0 {
		goto cJ
	}
	gt = g
	gu = aN
	gv = 33
	goto n
cH:
	gA = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < i6 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = i6 + 1
cK:
	i7 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < i7 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = i7 + 1
cL:
	i8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i8 {
		goto a5
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i9
	if i9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a5:
	ce = gA
	ja = b + 52
	bR = gB
	jb = 2
	goto cI
cJ:
	t1 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[192])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(t2)+72))
	if jh == 0 {
		goto cM
	}
	t3 = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l, jg)
	a = m.M
	ad = t3
cN:
	if ad != 0 {
		goto cO
	}
	V = 0
	u = b
	v = g
	w = l
	x = V
	y = aN
	z = 35
	A = V
	B = V
	C = V
	D = V
	E = V
	F = V
	G = V
	H = V
	I = V
	J = V
	K = V
	L = V
	N = V
	goto a
cM:
	t4 = m.Env.PyObject_GetAttr(m, l, jg)
	a = m.M
	ad = t4
	goto cN
cO:
	t5 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[193])))
	if ad != ji {
		goto cP
	}
	cf = 1
r:
	jn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jn {
		goto a6
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jo
	if jo != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a6:
	if cf == 0 {
		goto cQ
	}
	ub = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[194])))
	jp = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < jp {
		gD = gC
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = jp + 1
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[194])))
	gD = ud
cR:
	jq = 0
	ue = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[195])))
	jr = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < jr {
		f = l
		h = gE
		n = jq
		e = gD
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = jr + 1
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[195])))
	f = l
	h = ug
	n = jq
	e = gD
a7:
	vw = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[196])))
	vx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(vx)+72))
	if kR == 0 {
		goto cS
	}
	vy = m.T0[kR].(func(*base.Module, int32, int32) int32)(m, f, kQ)
	a = m.M
	d = vy
cT:
	if d != 0 {
		goto cU
	}
	hS = f
	hT = aN
	hU = 60
	hV = h
	hW = n
	hX = 0
	hY = e
	goto aa
cV:
	aP = Fn11817(m, a4, a5)
	a = m.M
	if aP == 0 {
		ru = a4
		rv = jS
		rw = jT
		rx = a5
		goto aO
	}
	jU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jU {
		goto a8
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jV
	if jV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a8:
	jW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jW {
		goto a9
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jX
	if jX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a9:
	uV = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[197])))
	uW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if jZ == 0 {
		goto cW
	}
	uX = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, l, jY)
	a = m.M
	R = uX
cX:
	if R != 0 {
		goto cY
	}
	iJ = 49
	iK = aP
	goto W
ag:
	bS = 0
	bh = gL
	bi = l
	bj = gM
	bk = gN
	bl = gO
	bm = bS
	bn = bS
	bo = bS
	bp = bS
	bq = bS
	br = bS
	bs = gP
	goto f
cP:
	jj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	t6 = m.G12
	if jj != t6 {
		goto cZ
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if t7&-6 != 8 {
		cf = 0
		goto r
	}
	ua = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cf = base.B2i32(ua == 1)
	goto r
cZ:
	t8 = m.G34
	if jj == t8 {
		Al = *(*float64)(unsafe.Add(a, uint32(ad)+8))
		cf = base.F64_eq(Al, float64(1))
		goto r
	}
	jk = 0
	t9 = m.Env.PyObject_RichCompare(m, ad, ji, int32(2))
	a = m.M
	jl = Fn11816(m, t9)
	a = m.M
	if jk <= jl {
		cf = jl
		goto r
	}
	jm = 0
	gL = ad
	gM = 35
	gN = jm
	gO = jm
	gP = jk
	goto ag
cQ:
	uh = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[198])))
	js = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < js {
		ae = gF
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = js + 1
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[198])))
	ae = uj
c0:
	uk = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[199])))
	jt = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < jt {
		af = gG
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = jt + 1
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[199])))
	af = um
c1:
	un = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[200])))
	uo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if jv == 0 {
		goto c2
	}
	up = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l, ju)
	a = m.M
	P = up
c3:
	if P != 0 {
		goto c4
	}
	ag = 0
	u = b
	v = g
	w = l
	x = ag
	y = aN
	z = 46
	A = af
	B = ag
	C = ag
	D = ag
	E = ag
	F = ag
	G = ag
	H = ag
	I = ag
	J = ag
	K = ag
	L = ag
	N = ae
	goto a
c2:
	uq = m.Env.PyObject_GetAttr(m, l, ju)
	a = m.M
	P = uq
	goto c3
c4:
	jw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ur = m.G12
	us = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[201])))
	if jw != ur {
		goto c5
	}
	gH = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if gH&1 == 0 {
		goto c6
	}
	jy = *(*int32)(unsafe.Add(a, uint32(P)))
	if jy <= 1073741823 {
		goto c7
	}
	as = P
ah:
	uC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[196])))
	uD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(uD)+72))
	if jE == 0 {
		goto c8
	}
	uE = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, l, jD)
	a = m.M
	Q = uE
c9:
	if Q != 0 {
		goto da
	}
	iJ = 47
	iK = as
	goto W
ba:
	if 1073741823 < gI {
		as = eR
		goto ah
	}
	jC = gI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jC
	if jC != 0 {
		as = eR
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	as = eR
	goto ah
s:
	if cg != 0 {
		goto db
	}
	gL = P
	gM = 46
	gN = af
	gO = 0
	gP = ae
	goto ag
c5:
	uy = m.G34
	if jw != uy {
		goto dc
	}
	Am = *(*float64)(unsafe.Add(a, uint32(P)+8))
	uz = m.Env.PyFloat_FromDouble(m, base.F64_mul(Am, float64(5)))
	a = m.M
	cg = uz
	goto s
c6:
	if gH&-8 != 8 {
		goto dd
	}
	jA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if gH&2 != 0 {
		goto de
	}
	jB = jA
df:
	ut = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(jB)*5)
	a = m.M
	cg = ut
	goto s
c7:
	jz = jy + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = jz
	gI = jz
	eR = P
	goto ba
dd:
	uu = m.G12
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+48))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+8))
	ux = m.T0[uw].(func(*base.Module, int32, int32) int32)(m, P, jx)
	a = m.M
	cg = ux
	goto s
de:
	jB = 0 - jA
	goto df
dc:
	uA = m.Env.PyNumber_Multiply(m, P, jx)
	a = m.M
	cg = uA
	goto s
db:
	uB = *(*int32)(unsafe.Add(a, uint32(P)))
	gI = uB
	eR = cg
	goto ba
c8:
	uF = m.Env.PyObject_GetAttr(m, l, jD)
	a = m.M
	Q = uF
	goto c9
da:
	jF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	uG = m.G12
	uH = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[202])))
	if jF != uG {
		goto dg
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if gJ&1 == 0 {
		goto dh
	}
	jH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if jH <= 1073741823 {
		goto di
	}
	aO = Q
ai:
	a4 = Fn11817(m, as, aO)
	a = m.M
	if a4 != 0 {
		goto dj
	}
	ry = 47
	rz = aO
	rA = as
	goto aN
bb:
	if 1073741823 < gK {
		aO = eS
		goto ai
	}
	jL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jL
	if jL != 0 {
		aO = eS
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aO = eS
	goto ai
t:
	if ch != 0 {
		goto dk
	}
	h0 = Q
	h1 = 47
	h2 = as
	goto Z
dg:
	uN = m.G34
	if jF != uN {
		goto dl
	}
	An = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	uO = m.Env.PyFloat_FromDouble(m, base.F64_mul(An, float64(6)))
	a = m.M
	ch = uO
	goto t
dh:
	if gJ&-8 != 8 {
		goto dm
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if gJ&2 != 0 {
		goto dn
	}
	jK = jJ
do:
	uI = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(jK)*6)
	a = m.M
	ch = uI
	goto t
di:
	jI = jH + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jI
	gK = jI
	eS = Q
	goto bb
dm:
	uJ = m.G12
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+48))
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+8))
	uM = m.T0[uL].(func(*base.Module, int32, int32) int32)(m, Q, jG)
	a = m.M
	ch = uM
	goto t
dn:
	jK = 0 - jJ
	goto do
dl:
	uP = m.Env.PyNumber_Multiply(m, Q, jG)
	a = m.M
	ch = uP
	goto t
dk:
	uQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	gK = uQ
	eS = ch
	goto bb
dj:
	jM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jM {
		goto bc
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jN
	if jN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	jO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jO {
		goto bd
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jP
	if jP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bd:
	uR = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[203])))
	uS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if jR == 0 {
		goto dp
	}
	uT = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, l, jQ)
	a = m.M
	a5 = uT
dq:
	jS = 48
	jT = 0
	if a5 != 0 {
		goto cV
	}
	gL = a4
	gM = jS
	gN = af
	gO = jT
	gP = ae
	goto ag
dp:
	uU = m.Env.PyObject_GetAttr(m, l, jQ)
	a = m.M
	a5 = uU
	goto dq
cW:
	uY = m.Env.PyObject_GetAttr(m, l, jY)
	a = m.M
	R = uY
	goto cX
cY:
	j0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	uZ = m.G12
	u0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[198])))
	if j0 != uZ {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if gQ&1 == 0 {
		goto ds
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if j2 <= 1073741823 {
		goto dt
	}
	aQ = R
aj:
	a6 = Fn11817(m, aP, aQ)
	a = m.M
	if a6 != 0 {
		goto du
	}
	h0 = aQ
	h1 = 49
	h2 = aP
	goto Z
be:
	if 1073741823 < gR {
		aQ = eT
		goto aj
	}
	j6 = gR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = j6
	if j6 != 0 {
		aQ = eT
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aQ = eT
	goto aj
u:
	if ci != 0 {
		goto dv
	}
	ry = 49
	rz = R
	rA = aP
	goto aN
dr:
	u6 = m.G34
	if j0 != u6 {
		goto dw
	}
	Ao = *(*float64)(unsafe.Add(a, uint32(R)+8))
	u7 = m.Env.PyFloat_FromDouble(m, base.F64_mul(Ao, float64(8)))
	a = m.M
	ci = u7
	goto u
ds:
	if gQ&-8 != 8 {
		goto dx
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if gQ&2 != 0 {
		goto dy
	}
	j5 = j4
dz:
	u1 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(j5)<<3)
	a = m.M
	ci = u1
	goto u
dt:
	j3 = j2 + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = j3
	eT = R
	gR = j3
	goto be
dx:
	u2 = m.G12
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+48))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+8))
	u5 = m.T0[u4].(func(*base.Module, int32, int32) int32)(m, R, j1)
	a = m.M
	ci = u5
	goto u
dy:
	j5 = 0 - j4
	goto dz
dw:
	u8 = m.Env.PyNumber_Multiply(m, R, j1)
	a = m.M
	ci = u8
	goto u
dv:
	u9 = *(*int32)(unsafe.Add(a, uint32(R)))
	eT = ci
	gR = u9
	goto be
du:
	j7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j7 {
		goto bf
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j8
	if j8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bf:
	j9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j9 {
		goto bg
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ka
	if ka != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bg:
	va = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[204])))
	vb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if kc == 0 {
		goto dA
	}
	vc = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, l, kb)
	a = m.M
	a7 = vc
dB:
	if a7 != 0 {
		goto dC
	}
	eU = 0
	rB = eU
	rC = 50
	rD = a6
	rE = eU
	rF = eU
	rG = eU
	goto aM
dA:
	vd = m.Env.PyObject_GetAttr(m, l, kb)
	a = m.M
	a7 = vd
	goto dB
dC:
	a8 = Fn11817(m, a6, a7)
	a = m.M
	if a8 == 0 {
		ru = a7
		rv = 50
		rw = 0
		rx = a6
		goto aO
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kd {
		goto bh
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ke
	if ke != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bh:
	kf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kf {
		goto bi
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kg
	if kg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bi:
	ve = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[205])))
	vf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(vf)+72))
	if ki == 0 {
		goto dD
	}
	vg = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, l, kh)
	a = m.M
	a9 = vg
dE:
	if a9 != 0 {
		goto dF
	}
	iJ = 51
	iK = a8
	goto W
dD:
	vh = m.Env.PyObject_GetAttr(m, l, kh)
	a = m.M
	a9 = vh
	goto dE
dF:
	bT = Fn11817(m, a8, a9)
	a = m.M
	if bT == 0 {
		h0 = a9
		h1 = 51
		h2 = a8
		goto Z
	}
	kj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kj {
		goto bj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kk
	if kk != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bj:
	kl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kl {
		goto bk
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = km
	if km != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bk:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kn = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kn {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = kn + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	ko = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = vi
	vj = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	kp = 0
	eV = m.Env.PyObject_VectorcallMethod(m, vj, b+52, int32(-2147483645), kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kq {
		goto bl
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kr
	if kr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bl:
	if eV == 0 {
		rt = 54
		goto aP
	}
	ks = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ks {
		goto bm
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = kt
	if kt != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bm:
	ku = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[189])))
	gS = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[190])))
	vl = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, vk, gS, vl)
	a = m.M
	if cj == 0 {
		goto dH
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kv {
		az = cj
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = kv + 1
	az = cj
bn:
	vp = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[191])))
	vq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(vq)+72))
	if kz == 0 {
		goto dI
	}
	vr = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, az, ky)
	a = m.M
	aA = vr
dJ:
	if aA != 0 {
		goto dK
	}
	Y = 0
	bu = Y
	bv = b
	bw = g
	bx = l
	by = 58
	bz = ae
	bA = af
	bB = bT
	bC = Y
	bD = Y
	bE = Y
	bF = Y
	bG = Y
	bH = Y
	bI = az
	bJ = Y
	bK = Y
	bL = Y
	bM = Y
	bN = Y
	bO = Y
	goto j
dH:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw == 0 {
		goto dL
	}
	vm = m.G18
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, kw, vn)
	a = m.M
	if vo == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	kx = Fn11738(m, gS)
	a = m.M
	if kx == 0 {
		goto aQ
	}
	az = kx
	goto bn
dI:
	vs = m.Env.PyObject_GetAttr(m, az, ky)
	a = m.M
	aA = vs
	goto dJ
dK:
	kA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kA {
		goto bo
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kB
	if kB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bo:
	vt = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	vu = m.G23
	if vt == vu {
		goto dM
	}
	ck = aA
	bV = 0
	kG = -2147483647
	kH = b + 56
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	vv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vv
	kI = Fn11720(m, ck, kH, kG)
	a = m.M
	if bV == 0 {
		goto ak
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kJ {
		goto ak
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kK
	if kK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ak:
	kL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kL {
		goto bp
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kM
	if kM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bp:
	if kI != 0 {
		goto dO
	}
	kN = 0
	hS = l
	hT = kN
	hU = 58
	hV = af
	hW = bT
	hX = kN
	hY = ae
	goto aa
dM:
	gT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	kC = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < kC {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = kC + 1
dP:
	kD = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < kD {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = kD + 1
dQ:
	kE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kE {
		goto bq
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kF
	if kF != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bq:
	ck = gT
	bV = gU
	kG = 2
	kH = b + 52
	goto dN
dO:
	kO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kO {
		goto br
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kP
	if kP != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
br:
	f = kI
	h = af
	n = bT
	e = ae
	goto a7
cS:
	vz = m.Env.PyObject_GetAttr(m, f, kQ)
	a = m.M
	d = vz
	goto cT
cU:
	vA = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[200])))
	vB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if kT == 0 {
		goto dR
	}
	vC = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, f, kS)
	a = m.M
	c = vC
dS:
	if c != 0 {
		goto dT
	}
	at = 0
	u = b
	v = g
	w = f
	x = at
	y = aN
	z = 61
	A = h
	B = n
	C = d
	D = at
	E = at
	F = at
	G = at
	H = at
	I = at
	J = at
	K = at
	L = at
	N = e
	goto a
dR:
	vD = m.Env.PyObject_GetAttr(m, f, kS)
	a = m.M
	c = vD
	goto dS
dT:
	vE = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[203])))
	vF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(vF)+72))
	if kV == 0 {
		goto dU
	}
	vG = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, f, kU)
	a = m.M
	i = vG
dV:
	if i != 0 {
		goto dW
	}
	aB = 0
	u = b
	v = g
	w = f
	x = aB
	y = aN
	z = 62
	A = h
	B = n
	C = d
	D = c
	E = aB
	F = aB
	G = aB
	H = aB
	I = aB
	J = aB
	K = aB
	L = aB
	N = e
	goto a
dU:
	vH = m.Env.PyObject_GetAttr(m, f, kU)
	a = m.M
	i = vH
	goto dV
dW:
	vI = m.G9
	if c == vI {
		goto bs
	}
	vJ = m.G10
	if c == vJ {
		goto bs
	}
	vK = m.G5
	if c != vK {
		goto dX
	}
bs:
	vL = m.G9
	kY = base.B2i32(c == vL)
dY:
	if kY == 0 {
		goto dZ
	}
	kZ = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[189])))
	gV = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[207])))
	vN = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, vM, gV, vN)
	a = m.M
	if cl == 0 {
		goto d0
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k0 {
		aC = cl
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = k0 + 1
	aC = cl
bt:
	vR = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[208])))
	vS = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(vS)+72))
	if k4 == 0 {
		goto d1
	}
	vT = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, aC, k3)
	a = m.M
	ah = vT
d2:
	k5 = 0
	if ah != 0 {
		goto d3
	}
	k6 = 0
	bh = aC
	bi = f
	bj = 66
	bk = h
	bl = n
	bm = d
	bn = c
	bo = i
	bp = k5
	bq = k6
	br = k6
	bs = e
	goto f
dX:
	kW = 0
	kX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if kW <= kX {
		kY = kX
		goto dY
	}
	ro = 65
	rp = kW
	goto aS
d4:
	wO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	wP = m.G23
	if wO == wP {
		goto d5
	}
	bW = 0
	l2 = b + 44
	co = ah
	l3 = -2147483646
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	T = Fn11720(m, co, l2, l3)
	a = m.M
	if bW == 0 {
		goto al
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < l4 {
		goto al
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = l5
	if l5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
al:
	l6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < l6 {
		goto bu
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = l7
	if l7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bu:
	l8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < l8 {
		goto bv
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = l9
	if l9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bv:
	ma = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ma {
		goto bw
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = mb
	if mb != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bw:
	mc = 0
	if T != 0 {
		goto d7
	}
	ro = 66
	rp = mc
	goto aS
bx:
	rj = 0
	rk = lT
	rl = lU
	rm = lV
	rn = lW
	goto aU
am:
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	lc = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	wd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	we = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(h)+16))
	le = 25
	lf = 31
	lg = 2
	lh = 7
	aR = Fn11818(m, b+52, wd+we+1, ld<<(uint(le)%32)>>(uint(lf)%32)+int32(uint32(ld)>>(uint(lg)%32))&lh|(lc<<(uint(le)%32)>>(uint(lf)%32)+int32(uint32(lc)>>(uint(lg)%32))&lh))
	a = m.M
	if aR != 0 {
		goto d8
	}
	rH = aD
	rI = f
	rJ = 67
	rK = h
	rL = n
	rM = d
	rN = c
	rO = i
	rP = k5
	rQ = ah
	rR = e
	goto aL
dZ:
	v7 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[210])))
	la = *(*int32)(unsafe.Add(a, uint32(eX)))
	if la <= 1073741823 {
		goto d9
	}
	j = eX
	k = eX
	goto q
d0:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto ea
	}
	vO = m.G18
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, k1, vP)
	a = m.M
	if vQ == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	k2 = Fn11738(m, gV)
	a = m.M
	if k2 == 0 {
		goto aT
	}
	aC = k2
	goto bt
d1:
	vU = m.Env.PyObject_GetAttr(m, aC, k3)
	a = m.M
	ah = vU
	goto d2
d3:
	k7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < k7 {
		goto by
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = k8
	if k8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
by:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vV = m.G14
	if gW != vV {
		goto eb
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k9 {
		aD = c
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k9 + 1
	aD = c
	goto am
eb:
	vW = m.G12
	if gW != vW {
		goto ec
	}
	vX = m.G12
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+44))
	vZ = m.T0[vY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	eW = vZ
bz:
	if eW != 0 {
		aD = eW
		goto am
	}
	gX = 0
	lT = 67
	lU = gX
	lV = gX
	lW = gX
	goto bx
ec:
	v0 = m.G34
	if gW == v0 {
		v1 = m.G34
		v2 = *(*int32)(unsafe.Add(a, uint32(v1)+44))
		v3 = m.T0[v2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		eW = v3
		goto bz
	}
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[211])))
	v6 = m.Env.PyObject_Format(m, c, v5)
	a = m.M
	eW = v6
	goto bz
d9:
	*(*int32)(unsafe.Add(a, uint32(eX))) = la + 1
	v8 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[210])))
	lb = *(*int32)(unsafe.Add(a, uint32(cm)))
	if !(lb <= 1073741823) {
		j = cm
		k = cm
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = lb + 1
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[210])))
	j = cm
	k = wa
	goto q
d8:
	li = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < li {
		goto bA
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lj
	if lj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bA:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lk {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = lk + 1
ed:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wf = m.G34
	if ll != wf {
		goto ee
	}
	wg = m.G5
	if e == wg {
		goto ef
	}
	lm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(lm) {
		goto eg
	}
	wh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iN = base.F64_convert_i32_s(wh * (1 - lm&3))
bB:
	tK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(tK, float64(0)) != 0 {
		goto eh
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)))
	if lM < 1073741824 {
		lN = lM
		goto bC
	}
	ba = c
an:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	wM = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	cn = m.Env.PyObject_VectorcallMethod(m, wN, b+40, int32(-2147483646), int32(0))
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lO {
		goto bD
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lP
	if lP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bD:
	lQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lQ {
		goto bE
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lR
	if lR != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bE:
	if cn != 0 {
		goto d4
	}
	lS = 0
	lT = 67
	lU = lS
	lV = lS
	lW = aR
	goto bx
c:
	if Z == 0 {
		goto ab
	}
	ba = Z
	goto an
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = lN + 1
	ba = c
	goto an
g:
	wK = m.G1
	Fn11819(m, c, aT, wK+99495)
	a = m.M
	aU = 0
	bu = aS
	bv = b
	bw = g
	bx = f
	by = 67
	bz = aT
	bA = h
	bB = n
	bC = d
	bD = c
	bE = i
	bF = aU
	bG = aU
	bH = aU
	bI = ah
	bJ = aU
	bK = aU
	bL = aU
	bM = aR
	bN = aU
	bO = aU
	goto j
ee:
	wt = m.G12
	if ll != wt {
		goto ei
	}
	wu = m.G5
	if e == wu {
		goto ao
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(lt) {
		goto ej
	}
	wv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lu = wv * (1 - lt&3)
	if lu != 0 {
		goto ek
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= lv {
		ba = c
		goto an
	}
	lN = lv
	goto bC
ef:
	ln = m.G5
	wj = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(wj)+48))
	if lo == 0 {
		aT = ln
		goto g
	}
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+8))
	wk = m.G5
	if lp == 0 {
		aT = wk
		goto g
	}
	wl = m.G35
	wm = m.G5
	lq = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, c, wm)
	a = m.M
	if wl != lq {
		Z = lq
		goto c
	}
	wn = m.G35
	lr = *(*int32)(unsafe.Add(a, uint32(wn)))
	wo = m.G5
	if 1073741823 < lr {
		aT = wo
		goto g
	}
	wp = m.G35
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(wp))) = ls
	wq = m.G5
	if ls != 0 {
		aT = wq
		goto g
	}
	wr = m.G35
	m.Env.X_Py_Dealloc(m, wr)
	a = m.M
	ws = m.G5
	aT = ws
	goto g
eg:
	tJ = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(tJ, float64(-1)) != 0 {
		iN = tJ
		goto bB
	}
	wi = m.Env.PyErr_Occurred(m)
	a = m.M
	if wi == 0 {
		iN = float64(-1)
		goto bB
	}
	goto ab
ei:
	wJ = m.Env.PyNumber_Multiply(m, c, e)
	a = m.M
	Z = wJ
	goto c
ao:
	lC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+48))
	if lD == 0 {
		goto v
	}
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	if lE == 0 {
		goto v
	}
	wB = m.G35
	lF = m.T0[lE].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if wB != lF {
		Z = lF
		goto c
	}
	wC = m.G35
	lG = *(*int32)(unsafe.Add(a, uint32(wC)))
	if 1073741823 < lG {
		goto v
	}
	wD = m.G35
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = lH
	if lH != 0 {
		goto v
	}
	wE = m.G35
	m.Env.X_Py_Dealloc(m, wE)
	a = m.M
v:
	lI = *(*int32)(unsafe.Add(a, uint32(lC)+52))
	if lI != 0 {
		goto el
	}
	aT = e
	goto g
bF:
	wz = m.G12
	lA = *(*int32)(unsafe.Add(a, uint32(wz)+48))
	if lA == 0 {
		goto ao
	}
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	if lB == 0 {
		goto ao
	}
	wA = m.T0[lB].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	Z = wA
	goto c
ej:
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if wy&1 == 0 {
		goto bF
	}
	lz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lz {
		Z = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lz + 1
	Z = e
	goto c
ek:
	lw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(lw) {
		goto bF
	}
	ww = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lx = ww * (1 - lw&3)
	if lx != 0 {
		goto em
	}
	ly = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ly {
		Z = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ly + 1
	Z = e
	goto c
em:
	wx = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(lx)*base.I64_extend_i32_s(lu))
	a = m.M
	Z = wx
	goto c
el:
	gY = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	if gY == 0 {
		aT = e
		goto g
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(15 < uint32(lJ)) {
		wF = *(*int32)(unsafe.Add(a, uint32(c)+12))
		wG = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, e, wF*(1-lJ&3))
		a = m.M
		Z = wG
		goto c
	}
	lK = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	if lK != -1 {
		lL = lK
		goto en
	}
	wH = m.Env.PyErr_Occurred(m)
	a = m.M
	if wH != 0 {
		goto ab
	}
	lL = -1
en:
	wI = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, e, lL)
	a = m.M
	Z = wI
	goto c
eh:
	wL = m.Env.PyFloat_FromDouble(m, base.F64_mul(iN, tK))
	a = m.M
	Z = wL
	goto c
d5:
	gZ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < lX {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = lX + 1
eo:
	lY = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < lY {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = lY + 1
ep:
	lZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lZ {
		goto bG
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = l1
	if l1 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bG:
	bW = g0
	l2 = b + 40
	co = gZ
	l3 = 3
	goto d6
d7:
	md = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[189])))
	g1 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[207])))
	wR = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, wQ, g1, wR)
	a = m.M
	if cp == 0 {
		goto eq
	}
	me = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < me {
		aE = cp
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = me + 1
	aE = cp
bH:
	wV = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[208])))
	wW = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(wW)+72))
	if mi == 0 {
		goto er
	}
	wX = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, aE, mh)
	a = m.M
	ai = wX
es:
	mj = 69
	mk = 0
	if ai != 0 {
		goto et
	}
	bh = aE
	bi = f
	bj = mj
	bk = h
	bl = n
	bm = d
	bn = c
	bo = i
	bp = T
	bq = mk
	br = 0
	bs = e
	goto f
eq:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto eu
	}
	wS = m.G18
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	wU = m.Env.PyErr_GivenExceptionMatches(m, mf, wT)
	a = m.M
	if wU == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eu:
	mg = Fn11738(m, g1)
	a = m.M
	if mg == 0 {
		goto aW
	}
	aE = mg
	goto bH
er:
	wY = m.Env.PyObject_GetAttr(m, aE, mh)
	a = m.M
	ai = wY
	goto es
et:
	ml = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ml {
		goto bI
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mm
	if mm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bI:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wZ = m.G14
	if g2 != wZ {
		goto ev
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mn {
		aF = c
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mn + 1
	aF = c
bJ:
	mo = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xb
	xc = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = xc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	xd = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	mp = 2
	mq = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	bX = Fn11818(m, b+52, xd+mp, mq<<25>>31+int32(uint32(mq)>>(uint(mp)%32))&7)
	a = m.M
	if bX != 0 {
		goto ew
	}
	eZ = 0
	qY = aF
	qZ = f
	q0 = eZ
	q1 = mj
	q2 = h
	q3 = n
	q4 = d
	q5 = c
	q6 = i
	q7 = T
	q8 = mk
	q9 = eZ
	ra = eZ
	rb = e
	rc = eZ
	rd = ai
	goto aX
ev:
	w0 = m.G12
	if g2 != w0 {
		goto ex
	}
	w1 = m.G12
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+44))
	w3 = m.T0[w2].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	eY = w3
bK:
	if eY != 0 {
		aF = eY
		goto bJ
	}
	aV = 0
	eg = aV
	eh = b
	ei = g
	ej = f
	ek = 69
	el = e
	em = h
	en = n
	eo = d
	ep = c
	eq = i
	er = T
	es = aV
	et = aV
	eu = aV
	ev = aV
	ew = aV
	ex = ai
	ey = aV
	ez = aV
	goto aD
ex:
	w4 = m.G34
	if g2 == w4 {
		w5 = m.G34
		w6 = *(*int32)(unsafe.Add(a, uint32(w5)+44))
		w7 = m.T0[w6].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		eY = w7
		goto bK
	}
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[211])))
	xa = m.Env.PyObject_Format(m, c, w9)
	a = m.M
	eY = xa
	goto bK
ew:
	mr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mr {
		goto bL
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ms
	if ms != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bL:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	mt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mt {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = mt + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	mu = 0
	cq = m.Env.PyObject_VectorcallMethod(m, xf, b+40, int32(-2147483646), mu)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mv {
		goto bM
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mw
	if mw != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bM:
	if cq == 0 {
		e0 = 0
		nq = f
		nr = bX
		ns = 69
		nt = e
		nu = h
		nv = n
		nw = d
		nx = c
		ny = i
		nz = T
		nA = mu
		nB = e0
		nC = e0
		nD = ai
		nE = e0
		nF = e0
		goto cy
	}
	xg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	xh = m.G23
	if xg == xh {
		goto ez
	}
	bZ = 0
	mB = b + 44
	mC = -2147483646
	cr = ai
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bZ
	aj = Fn11720(m, cr, mB, mC)
	a = m.M
	if bZ == 0 {
		goto ap
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mD {
		goto ap
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mE
	if mE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ap:
	mF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < mF {
		goto bN
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mG
	if mG != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bN:
	mH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mH {
		goto bO
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mI
	if mI != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bO:
	mJ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mJ {
		goto bP
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mK
	if mK != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bP:
	if aj != 0 {
		goto eB
	}
	mL = 0
	rf = mL
	rg = 69
	rh = mL
	goto aV
ez:
	g3 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < mx {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = mx + 1
eC:
	my = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < my {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = my + 1
eD:
	mz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mz {
		goto bQ
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mA
	if mA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bQ:
	bZ = g4
	mB = b + 40
	mC = 3
	cr = g3
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mM
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[214])))
	r = Fn11720(m, xj, b+44, -2147483647)
	a = m.M
	if r == 0 {
		hO = 71
		hP = T
		hQ = aj
		hR = mM
		goto ac
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	xk = m.G34
	if cs != xk {
		goto eE
	}
	mN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xl = m.G34
	if mN != xl {
		goto eF
	}
	Ap = *(*float64)(unsafe.Add(a, uint32(r)+8))
	Aq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(Ap, Aq) == 0 {
		goto k
	}
	O = 1
b:
	m8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < m8 {
		goto bR
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = m9
	if m9 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bR:
	if O == 0 {
		j = T
		k = aj
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = na
	xU = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[214])))
	aa = Fn11720(m, xV, b+44, -2147483647)
	a = m.M
	if aa != 0 {
		goto eG
	}
	fJ = na
	fK = 73
	fL = T
	fM = aj
	fN = 0
	goto p
w:
	O = int32(uint32(e4^-1) >> 31)
	goto b
aq:
	if cv != 0 {
		goto eH
	}
	O = 1
	goto b
k:
	O = 0
	goto b
ar:
	aI = 71
	aJ = T
	aK = aj
	aL = r
	aM = 0
	goto e
eI:
	xS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	xT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = xS - xT
	goto aq
h:
	m6 = 0
	if m6 <= aW {
		O = aW
		goto b
	}
	aI = 71
	aJ = T
	aK = aj
	aL = r
	aM = m6
	goto e
i:
	aH = m.Env.PyObject_RichCompare(m, r, d, int32(5))
	a = m.M
	if aH == 0 {
		goto ar
	}
	xN = m.G9
	if aH == xN {
		goto bS
	}
	xO = m.G10
	if aH == xO {
		goto bS
	}
	xP = m.G5
	if aH != xP {
		goto eJ
	}
bS:
	xQ = m.G9
	e3 = base.B2i32(aH == xQ)
eK:
	m4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < m4 {
		aW = e3
		goto h
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = m5
	if m5 != 0 {
		aW = e3
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aW = e3
	goto h
eE:
	xo = m.G12
	if cs != xo {
		goto eL
	}
	e1 = 1
	if r == d {
		O = e1
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xp = m.G12
	if mO != xp {
		goto eM
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ct != g5 {
		goto eN
	}
	cu = int32(uint32(ct) >> 3)
eO:
	if cu == 0 {
		O = e1
		goto b
	}
	if cu == 1 {
		goto eI
	}
	mU = cu<<2 + 8
	g7 = r + mU
	g8 = cu
	g9 = d + mU
eP:
	xq = *(*int32)(unsafe.Add(a, uint32(g7)))
	xr = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = xq - xr
	if uint32(g8) < 2 {
		cv = ha
		goto aq
	}
	mV = -4
	if ha == 0 {
		g7 = g7 + mV
		g8 = g8 + -1
		g9 = g9 + mV
		goto eP
	}
	cv = ha
	goto aq
eF:
	xm = m.G12
	if mN != xm {
		goto i
	}
	xn = Fn11820(m, r, d)
	a = m.M
	aW = xn
	goto h
eL:
	xz = m.G14
	if cs != xz {
		goto eQ
	}
	if r != d {
		goto eR
	}
	O = 1
	goto b
eM:
	xs = m.G34
	if mO != xs {
		goto i
	}
	cc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(hb) {
		goto eS
	}
	mW = 1
	xt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if base.F64_le(cc, base.F64_convert_i32_s(xt*(mW-hb&3))) != 0 {
		O = mW
		goto b
	}
	goto k
eN:
	mP = 3
	g6 = ct & mP
	mQ = g5 & mP
	if !(uint32(g6) <= uint32(mQ)) {
		e4 = -1
		goto w
	}
	if !(uint32(mQ) <= uint32(g6)) {
		e4 = 1
		goto w
	}
	mR = 3
	mS = int32(uint32(ct) >> (uint(mR) % 32))
	mT = (mS - int32(uint32(g5)>>(uint(mR)%32))) * (1 - g6)
	if mT != 0 {
		e4 = mT
		goto w
	}
	cu = mS
	goto eO
eS:
	if uint64(base.I64_reinterpret_f64(cc)<<1) < 18437736874454810624 {
		goto eT
	}
	if base.F64_le(cc, float64(0)) == 0 {
		goto k
	}
	O = e1
	goto b
eT:
	mX = hb & 3
	if base.F64_ge(cc, float64(0)) == 0 {
		goto eU
	}
	mY = 1
	if uint32(mY) < uint32(mX) {
		goto k
	}
	if base.F64_lt(cc, float64(1.073741824e+09)) != 0 {
		O = mY
		goto b
	}
eV:
	aG = m.Env.PyObject_RichCompare(m, r, d, int32(5))
	a = m.M
	if aG == 0 {
		goto ar
	}
	xu = m.G9
	if aG == xu {
		goto bT
	}
	xv = m.G10
	if aG == xv {
		goto bT
	}
	xw = m.G5
	if aG != xw {
		goto eW
	}
bT:
	xx = m.G9
	e2 = base.B2i32(aG == xx)
eX:
	mZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < mZ {
		aW = e2
		goto h
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = m0
	if m0 != 0 {
		aW = e2
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	aW = e2
	goto h
eU:
	if mX == 0 {
		O = e1
		goto b
	}
	if base.F64_gt(cc, float64(-1.073741824e+09)) != 0 {
		goto k
	}
	goto eV
eW:
	xy = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	e2 = xy
	goto eX
eQ:
	xD = m.G13
	if cs != xD {
		goto eY
	}
	if r != d {
		goto eZ
	}
	O = 1
	goto b
eR:
	xA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xB = m.G14
	if xA != xB {
		goto i
	}
	m1 = m.Env.PyUnicode_Compare(m, r, d)
	a = m.M
	if m1 != -1 {
		goto e0
	}
	xC = m.Env.PyErr_Occurred(m)
	a = m.M
	if xC != 0 {
		goto ar
	}
e0:
	O = int32(uint32(m1^-1) >> 31)
	goto b
eY:
	xI = m.G36
	if cs != xI {
		goto i
	}
	if r != d {
		goto e1
	}
	O = 1
	goto b
eZ:
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xE = m.G13
	if m2 == xE {
		xF = Fn11821(m, r, d)
		a = m.M
		O = xF
		goto b
	}
	xG = m.G36
	if m2 != xG {
		goto i
	}
	xH = Fn11822(m, r, d)
	a = m.M
	O = xH
	goto b
e1:
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xJ = m.G36
	if m3 == xJ {
		xK = Fn11823(m, r, d)
		a = m.M
		O = xK
		goto b
	}
	xL = m.G13
	if m3 != xL {
		goto i
	}
	xM = Fn11824(m, r, d)
	a = m.M
	O = xM
	goto b
eJ:
	xR = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	e3 = xR
	goto eK
eH:
	if ct&2 != 0 {
		goto e2
	}
	m7 = cv
e3:
	e4 = m7
	goto w
e2:
	m7 = 0 - cv
	goto e3
eG:
	hc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	xW = m.G14
	if hc != xW {
		goto e4
	}
	nb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if nb <= 1073741823 {
		goto e5
	}
	aX = aa
as:
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[215])))
	cw = m.Env.PyUnicode_Concat(m, ya, aX)
	a = m.M
	if cw != 0 {
		goto cG
	}
	ne = f
	nf = aX
	ng = 72
	nh = e
	ni = h
	nj = n
	nk = d
	nl = c
	nm = i
	nn = T
	no = aj
	np = 0
	goto cx
bU:
	if 1073741823 < hd {
		aX = e6
		goto as
	}
	nd = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nd
	if nd != 0 {
		aX = e6
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aX = e6
	goto as
e4:
	xX = m.G12
	if hc != xX {
		goto e6
	}
	xY = m.G12
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+44))
	x0 = m.T0[xZ].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	e5 = x0
bV:
	if e5 != 0 {
		goto e7
	}
	bh = aa
	bi = f
	bj = 73
	bk = h
	bl = n
	bm = d
	bn = c
	bo = i
	bp = T
	bq = aj
	br = 0
	bs = e
	goto f
e5:
	nc = nb + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nc
	e6 = aa
	hd = nc
	goto bU
e6:
	x1 = m.G34
	if hc == x1 {
		x2 = m.G34
		x3 = *(*int32)(unsafe.Add(a, uint32(x2)+44))
		x4 = m.T0[x3].(func(*base.Module, int32) int32)(m, aa)
		a = m.M
		e5 = x4
		goto bV
	}
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[211])))
	x7 = m.Env.PyObject_Format(m, aa, x6)
	a = m.M
	e5 = x7
	goto bV
e7:
	x8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e6 = e5
	hd = x8
	goto bU
cC:
	nO = 0
	nP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if nO <= nP {
		nQ = nP
		goto cD
	}
	hO = 79
	hP = j
	hQ = k
	hR = nO
	goto ac
at:
	qy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qy {
		goto bW
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qz
	if qz != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bW:
	Ag = Fn11830(m)
	a = m.M
	if Ag != 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hI
	Ah = m.G1
	Ai = m.G26
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	Ak = m.Env.PyErr_Format(m, Aj, Ah+42843, b+32)
	a = m.M
e8:
	bg = 0
	in = b
	io = g
	ip = f
	iq = bg
	ir = 80
	is = e
	it = h
	iu = n
	iv = d
	iw = c
	ix = i
	iy = j
	iz = k
	iA = 0
	iB = b0
	iC = bg
	iD = bg
	iE = bg
	iF = bg
	iG = hK
	iH = bg
	iI = bg
	goto aG
d:
	oL = m.Env.PyDict_New(m)
	a = m.M
	if oL != 0 {
		goto e9
	}
	b7 = aN
	b8 = 92
l:
	hH = 0
	u = b
	v = g
	w = f
	x = o
	y = b7
	z = b8
	A = h
	B = n
	C = d
	D = c
	E = i
	F = j
	G = k
	H = p
	I = hH
	J = hH
	K = hH
	L = q
	N = e
	goto a
x:
	yz = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[216])))
	yA = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	og = *(*int32)(unsafe.Add(a, uint32(yA)+64))
	if og == 0 {
		goto fa
	}
	hh = 80
	yB = m.G1
	yC = m.Env.Py_EnterRecursiveCall(m, yB+10430)
	a = m.M
	if yC == 0 {
		goto fb
	}
	aI = hh
	aJ = j
	aK = k
	aL = ak
	aM = 0
	goto e
bX:
	if 1073741823 < hf {
		ak = fa
		goto x
	}
	of = hf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = of
	if of != 0 {
		ak = fa
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ak = fa
	goto x
fc:
	oe = m.Env.PySequence_Tuple(m, am)
	a = m.M
	if oe == 0 {
		hL = am
		goto ae
	}
	yy = *(*int32)(unsafe.Add(a, uint32(am)))
	hf = yy
	fa = oe
	goto bX
fd:
	od = n9 + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = od
	hf = od
	fa = am
	goto bX
au:
	e9 = 81
	oa = m.G1
	Fn11713(m, oa+24998, e9, oa+1896)
	a = m.M
	he = 0
	ob = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ob {
		aI = e9
		aJ = j
		aK = k
		aL = au
		aM = he
		goto e
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = oc
	if oc != 0 {
		aI = e9
		aJ = j
		aK = k
		aL = au
		aM = he
		goto e
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aI = e9
	aJ = j
	aK = k
	aL = au
	aM = he
	goto e
bY:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = g
	n3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n3 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n3 + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = au
	n4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < n4 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = n4 + 1
ff:
	yq = m.G2
	cB = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[217])))
	ys = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[218])))
	yt = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[219])))
	yu = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[220])))
	yv = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[221])))
	am = Fn11826(m, yr, yq+6532, ys, aY, yt, yu, yv)
	a = m.M
	if am == 0 {
		cC = aY
		goto au
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < n5 {
		goto bZ
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = n6
	if n6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bZ:
	n7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < n7 {
		goto b0
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = n8
	if n8 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
b0:
	yw = *(*int32)(unsafe.Add(a, uint32(am)+4))
	yx = m.G32
	if yw != yx {
		goto fc
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if n9 <= 1073741823 {
		goto fd
	}
	ak = am
	goto x
cE:
	yl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[210])))
	n0 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if n0 <= 1073741823 {
		goto fg
	}
	o = cz
	p = cz
	q = cz
	goto d
cF:
	nS = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[222])))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[223])))
	if nT < 1 {
		goto fh
	}
	yi = *(*int32)(unsafe.Add(a, uint32(e8)+16))
	if yi == 28 {
		nU = m.G1
		nV = nT + -1
		*(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[223]))) = nV
		bb = *(*int32)(unsafe.Add(a, uint32(nU+939764+nV<<2)+732))
		*(*int32)(unsafe.Add(a, uint32(bb)+24)) = 0
		iM = 0
		*(*int64)(unsafe.Add(a, uint32(bb)+16)) = iM
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = iM
		*(*int64)(unsafe.Add(a, uint32(bb))) = iM
		yj = m.Env.PyObject_Init(m, bb, e8)
		a = m.M
		m.Env.PyObject_GC_Track(m, bb)
		a = m.M
		aY = bb
		goto bY
	}
fh:
	yk = *(*int32)(unsafe.Add(a, uint32(e8)+152))
	nW = m.T0[yk].(func(*base.Module, int32, int32) int32)(m, e8, 0)
	a = m.M
	if nW != 0 {
		aY = nW
		goto bY
	}
	nX = m.G5
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < nY {
		cC = nX
		goto au
	}
	nZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(nZ))) = nY + 1
	cC = nZ
	goto au
fg:
	*(*int32)(unsafe.Add(a, uint32(cz))) = n0 + 1
	ym = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[210])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if !(n1 <= 1073741823) {
		o = bc
		p = bc
		q = bc
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = n1 + 1
	yn = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[210])))
	n2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if !(n2 <= 1073741823) {
		o = cA
		p = bc
		q = cA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = n2 + 1
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[210])))
	o = yp
	p = bc
	q = cA
	goto d
b1:
	ok = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ok {
		goto b2
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ol
	if ol != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b2:
	om = *(*int32)(unsafe.Add(a, uint32(t)+4))
	yH = m.G32
	if om == yH {
		goto fi
	}
	yI = m.G31
	if om != yI {
		goto fj
	}
	on = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if on != 3 {
		cD = on
		goto b3
	}
	oo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < op {
		hj = oo
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = op + 1
	yJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hj = yJ
fk:
	fc = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < oq {
		or = hj
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = oq + 1
	yK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	or = yK
fl:
	hk = *(*int32)(unsafe.Add(a, uint32(or)+8))
	os = *(*int32)(unsafe.Add(a, uint32(hk)))
	if os <= 1073741823 {
		hn = hk
		oA = fb
		oB = os
		oC = fc
		goto b4
	}
	cE = hk
	cF = fb
	cG = fc
b5:
	oD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oD {
		o = cE
		p = cF
		q = cG
		goto d
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = oE
	if oE != 0 {
		o = cE
		p = cF
		q = cG
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = cE
	p = cF
	q = cG
	goto d
fa:
	oi = 0
	oj = m.Env.PyObject_Call(m, hg, ak, oi)
	a = m.M
	if oj != 0 {
		t = oj
		goto b1
	}
	aI = 80
	aJ = j
	aK = k
	aL = ak
	aM = oi
	goto e
fb:
	hi = 0
	oh = m.T0[og].(func(*base.Module, int32, int32, int32) int32)(m, hg, ak, hi)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if oh != 0 {
		t = oh
		goto b1
	}
	yD = m.Env.PyErr_Occurred(m)
	a = m.M
	if yD != 0 {
		aI = hh
		aJ = j
		aK = k
		aL = ak
		aM = hi
		goto e
	}
	yE = m.G1
	yF = m.G19
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	m.Env.PyErr_SetString(m, yG, yE+41256)
	a = m.M
	aI = hh
	aJ = j
	aK = k
	aL = ak
	aM = hi
	goto e
fj:
	ab = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if ab == 0 {
		hL = t
		goto ae
	}
	oF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oF {
		goto b6
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = oG
	if oG != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
b6:
	yS = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(yT)+112))
	b0 = m.T0[ff].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if b0 != 0 {
		goto fm
	}
	oH = 0
	hI = yS + 20997
	hJ = oH
	hK = oH
	goto at
b4:
	*(*int32)(unsafe.Add(a, uint32(hn))) = oB + 1
	cE = hn
	cF = oA
	cG = oC
	goto b5
fn:
	fd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < ox {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = ox + 1
fo:
	fe = *(*int32)(unsafe.Add(a, uint32(t)+20))
	oy = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oy {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = oy + 1
fp:
	hm = *(*int32)(unsafe.Add(a, uint32(t)+24))
	oz = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741824 <= oz {
		cE = hm
		cF = fd
		cG = fe
		goto b5
	}
	hn = hm
	oA = fd
	oB = oz
	oC = fe
	goto b4
b3:
	if cD < 4 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	yL = m.G1
	yM = m.G26
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = m.Env.PyErr_Format(m, yN, yL+99663, b)
	a = m.M
	hL = t
	goto ae
fi:
	ot = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ot == 3 {
		goto fn
	}
	cD = ot
	goto b3
fq:
	hl = 0
	ou = 80
	if cD < hl {
		bh = t
		bi = f
		bj = ou
		bk = h
		bl = n
		bm = d
		bn = c
		bo = i
		bp = j
		bq = k
		br = hl
		bs = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	ov = m.G1
	if cD == 1 {
		goto fr
	}
	ow = 20997
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ov + ow
	yP = m.G26
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_Format(m, yQ, ov+42843, b+16)
	a = m.M
	bh = t
	bi = f
	bj = ou
	bk = h
	bl = n
	bm = d
	bn = c
	bo = i
	bp = j
	bq = k
	br = hl
	bs = e
	goto f
fr:
	ow = 100125
	goto fs
fm:
	yU = m.G1
	b1 = m.T0[ff].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if b1 == 0 {
		hI = yU + 100125
		hJ = 1
		hK = 0
		goto at
	}
	yV = m.G1
	cH = m.T0[ff].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if cH == 0 {
		hI = yV + 20997
		hJ = 2
		hK = b1
		goto at
	}
	oI = 0
	yW = m.T0[ff].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	yX = Fn11827(m, yW, 3)
	a = m.M
	if !(oI <= yX) {
		qA = cH
		qB = 80
		qC = j
		qD = k
		qE = b0
		qF = ab
		qG = oI
		qH = 0
		qI = b1
		goto aZ
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < oJ {
		o = cH
		p = b0
		q = b1
		goto d
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = oK
	if oK != 0 {
		o = cH
		p = b0
		q = b1
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	o = cH
	p = b0
	q = b1
	goto d
e9:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = oL
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < oM {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = oM + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	oN = 0
	oO = m.Env.PyObject_VectorcallMethod(m, yZ, b+40, int32(-2147483646), oN)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < oP {
		goto b7
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = oQ
	if oQ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
b7:
	if oO == 0 {
		b7 = oN
		b8 = 93
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = oO
	b3 = 0
	cI = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[224])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[221])))
	y2 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[189])))
	y3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[225])))
	oR = Fn11706(m, cI+832352, b3, y0, g, y1, y2, y3)
	a = m.M
	if oR == 0 {
		b7 = b3
		b8 = 95
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = oR
	oS = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[226])))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[227])))
	if oT < 1 {
		goto b8
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(fg)+16))
	if y4 != 32 {
		goto b8
	}
	oU = m.G1
	oV = oT + -1
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[227]))) = oV
	bd = *(*int32)(unsafe.Add(a, uint32(oU+939764+oV<<2)+768))
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = gx
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = gx
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = gx
	*(*int64)(unsafe.Add(a, uint32(bd))) = gx
	y5 = m.Env.PyObject_Init(m, bd, fg)
	a = m.M
	m.Env.PyObject_GC_Track(m, bd)
	a = m.M
	aZ = bd
fu:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = g
	o0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o0 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o0 + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = o
	o1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < o1 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = o1 + 1
fw:
	y7 = m.G2
	cJ = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[217])))
	y9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[228])))
	za = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[219])))
	zb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[220])))
	zc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[221])))
	an = Fn11826(m, y8, y7+6533, y9, aZ, za, zb, zc)
	a = m.M
	if an == 0 {
		cK = aZ
		goto av
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < o2 {
		goto b9
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = o3
	if o3 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b9:
	zd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ze = m.G32
	if zd != ze {
		goto fx
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if o4 <= 1073741823 {
		goto fy
	}
	s = an
aw:
	zg = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[192])))
	zh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pc = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if pc == 0 {
		goto fz
	}
	zi = m.T0[pc].(func(*base.Module, int32, int32) int32)(m, f, pb)
	a = m.M
	ac = zi
fA:
	if ac != 0 {
		goto fB
	}
	qw = 117
fC:
	qx = 0
	u = b
	v = g
	w = f
	x = o
	y = b3
	z = qw
	A = h
	B = n
	C = d
	D = c
	E = i
	F = j
	G = k
	H = p
	I = qx
	J = qx
	K = s
	L = q
	N = e
	goto a
ca:
	if 1073741823 < ho {
		s = fi
		goto aw
	}
	pa = ho + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pa
	if pa != 0 {
		s = fi
		goto aw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	s = fi
	goto aw
fx:
	o9 = m.Env.PySequence_Tuple(m, an)
	a = m.M
	if o9 != 0 {
		goto fD
	}
	qJ = an
	qK = f
	qL = o
	qM = 112
	qN = h
	qO = n
	qP = d
	qQ = c
	qR = i
	qS = j
	qT = k
	qU = p
	qV = 0
	qW = e
	qX = q
	goto aY
fy:
	o8 = o4 + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = o8
	ho = o8
	fi = an
	goto ca
av:
	fh = 112
	o5 = m.G1
	Fn11713(m, o5+24998, fh, o5+1896)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < o6 {
		b7 = b3
		b8 = fh
		goto l
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = o7
	if o7 != 0 {
		b7 = b3
		b8 = fh
		goto l
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	b7 = b3
	b8 = fh
	goto l
b8:
	y6 = *(*int32)(unsafe.Add(a, uint32(fg)+152))
	oW = m.T0[y6].(func(*base.Module, int32, int32) int32)(m, fg, 0)
	a = m.M
	if oW != 0 {
		aZ = oW
		goto fu
	}
	oX = m.G5
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < oY {
		cK = oX
		goto av
	}
	oZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(oZ))) = oY + 1
	cK = oZ
	goto av
fD:
	zf = *(*int32)(unsafe.Add(a, uint32(an)))
	ho = zf
	fi = o9
	goto ca
fz:
	zj = m.Env.PyObject_GetAttr(m, f, pb)
	a = m.M
	ac = zj
	goto fA
fB:
	zk = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[229])))
	zl = m.G5
	if be == zl {
		goto cb
	}
	pd = 1
	if ac == be {
		cO = pd
		goto m
	}
	pe = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	zm = m.G34
	if pe != zm {
		goto fE
	}
	zn = Fn11820(m, ac, be)
	a = m.M
	hv = zn
fF:
	pm = 0
	if pm <= hv {
		cO = hv
		goto m
	}
	fs = f
	ft = ac
	fu = 117
	fv = e
	fw = h
	fx = n
	fy = d
	fz = c
	fA = i
	fB = j
	fC = k
	fD = p
	fE = pm
	fF = s
	fG = 0
	fH = o
	fI = q
	goto B
m:
	po = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < po {
		goto cc
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pp
	if pp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cc:
	if cO == 0 {
		goto fG
	}
	zv = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[205])))
	zw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(zw)+72))
	if pr == 0 {
		goto fH
	}
	zx = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, f, pq)
	a = m.M
	a0 = zx
fI:
	if a0 != 0 {
		goto fJ
	}
	qw = 119
	goto fC
y:
	cO = int32(uint32(fj^-1) >> 31)
	goto m
ax:
	if cN != 0 {
		goto fK
	}
	cO = 1
	goto m
fL:
	zt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	zu = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cN = zt - zu
	goto ax
cb:
	zr = m.Env.PyObject_RichCompare(m, ac, be, int32(5))
	a = m.M
	zs = Fn11816(m, zr)
	a = m.M
	hv = zs
	goto fF
fE:
	zo = m.G12
	if pe != zo {
		goto cb
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cL != hp {
		goto fM
	}
	cM = int32(uint32(cL) >> 3)
fN:
	if cM == 0 {
		cO = pd
		goto m
	}
	if cM == 1 {
		goto fL
	}
	pk = cM<<2 + 8
	hr = cM
	hs = ac + pk
	ht = be + pk
fO:
	zp = *(*int32)(unsafe.Add(a, uint32(hs)))
	zq = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = zp - zq
	if uint32(hr) < 2 {
		cN = hu
		goto ax
	}
	pl = -4
	if hu == 0 {
		hr = hr + -1
		hs = hs + pl
		ht = ht + pl
		goto fO
	}
	cN = hu
	goto ax
fM:
	pf = 3
	hq = cL & pf
	pg = hp & pf
	if !(uint32(hq) <= uint32(pg)) {
		fj = -1
		goto y
	}
	if !(uint32(pg) <= uint32(hq)) {
		fj = 1
		goto y
	}
	ph = 3
	pi = int32(uint32(cL) >> (uint(ph) % 32))
	pj = (pi - int32(uint32(hp)>>(uint(ph)%32))) * (1 - hq)
	if pj != 0 {
		fj = pj
		goto y
	}
	cM = pi
	goto fN
fK:
	if cL&2 != 0 {
		goto fP
	}
	pn = cN
fQ:
	fj = pn
	goto y
fP:
	pn = 0 - cN
	goto fQ
cd:
	qv = 0
	u = b
	v = g
	w = f
	x = o
	y = qt
	z = qu
	A = h
	B = ao
	C = d
	D = c
	E = i
	F = j
	G = k
	H = p
	I = qv
	J = qv
	K = s
	L = q
	N = e
	goto a
z:
	u = b
	v = g
	w = f
	x = o
	y = fp
	z = p1
	A = h
	B = ao
	C = d
	D = c
	E = i
	F = j
	G = k
	H = p
	I = 0
	J = ap
	K = s
	L = q
	N = e
	goto a
ce:
	a3 = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if a3 != 0 {
		goto fR
	}
	u = b
	v = g
	w = f
	x = o
	y = b6
	z = 132
	A = h
	B = hE
	C = d
	D = c
	E = i
	F = j
	G = k
	H = p
	I = hF
	J = hG
	K = s
	L = q
	N = e
	goto a
cf:
	qg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qg {
		goto cg
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qh
	if qh != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cg:
	if qf != 0 {
		goto fS
	}
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hC
	Aa = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ab
	Ac = m.G26
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	cR = Fn11720(m, Ad, b+44, -2147483647)
	a = m.M
	if cR == hC {
		fo = hC
		goto ay
	}
	cS = 0
	Fn11747(m, cR, cS, cS)
	a = m.M
	qi = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < qi {
		fo = cS
		goto ay
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = qj
	if qj != 0 {
		fo = cS
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	fo = cS
ay:
	u = b
	v = g
	w = f
	x = o
	y = fo
	z = 127
	A = h
	B = ao
	C = d
	D = c
	E = i
	F = j
	G = k
	H = p
	I = W
	J = ap
	K = s
	L = q
	N = e
	goto a
fG:
	qb = m.G5
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < qc {
		qe = qb
		goto fT
	}
	qd = m.G5
	*(*int32)(unsafe.Add(a, uint32(qd))) = qc + 1
	qe = qd
fT:
	b6 = qe
	hE = n
	hF = 0
	hG = 0
	goto ce
fH:
	zy = m.Env.PyObject_GetAttr(m, f, pq)
	a = m.M
	a0 = zy
	goto fI
fJ:
	zz = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[204])))
	zA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(zA)+72))
	if pt == 0 {
		goto fU
	}
	zB = m.T0[pt].(func(*base.Module, int32, int32) int32)(m, f, ps)
	a = m.M
	bf = zB
fV:
	if bf != 0 {
		goto fW
	}
	pu = 0
	fs = f
	ft = a0
	fu = 119
	fv = e
	fw = h
	fx = n
	fy = d
	fz = c
	fA = i
	fB = j
	fC = k
	fD = p
	fE = pu
	fF = s
	fG = pu
	fH = o
	fI = q
	goto B
fU:
	zC = m.Env.PyObject_GetAttr(m, f, ps)
	a = m.M
	bf = zC
	goto fV
fW:
	a1 = Fn11817(m, a0, bf)
	a = m.M
	if a1 == 0 {
		pv = 0
		rS = bf
		rT = b
		rU = g
		rV = f
		rW = o
		rX = 119
		rY = h
		rZ = n
		r0 = d
		r1 = c
		r2 = i
		r3 = j
		r4 = k
		r5 = p
		r6 = pv
		r7 = s
		r8 = e
		r9 = q
		sa = pv
		sb = a0
		goto aK
	}
	pw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pw {
		goto ch
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = px
	if px != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ch:
	py = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < py {
		goto ci
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pz
	if pz != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ci:
	zD = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[197])))
	zE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(zE)+72))
	if pB == 0 {
		goto fX
	}
	zF = m.T0[pB].(func(*base.Module, int32, int32) int32)(m, f, pA)
	a = m.M
	S = zF
fY:
	if S != 0 {
		goto fZ
	}
	hw = 0
	eg = hw
	eh = b
	ei = g
	ej = f
	ek = 119
	el = e
	em = h
	en = n
	eo = d
	ep = c
	eq = i
	er = j
	es = k
	et = p
	eu = hw
	ev = hw
	ew = s
	ex = a1
	ey = o
	ez = q
	goto aD
fX:
	zG = m.Env.PyObject_GetAttr(m, f, pA)
	a = m.M
	S = zG
	goto fY
fZ:
	pC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	zH = m.G12
	zI = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[231])))
	if pC != zH {
		goto f0
	}
	hx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if hx&1 == 0 {
		goto f1
	}
	pE = *(*int32)(unsafe.Add(a, uint32(S)))
	if pE <= 1073741823 {
		goto f2
	}
	a2 = S
az:
	ao = Fn11817(m, a1, a2)
	a = m.M
	if ao != 0 {
		goto f3
	}
	fs = f
	ft = a2
	fu = 119
	fv = e
	fw = h
	fx = n
	fy = d
	fz = c
	fA = i
	fB = j
	fC = k
	fD = p
	fE = 0
	fF = s
	fG = a1
	fH = o
	fI = q
	goto B
cj:
	if 1073741823 < hy {
		a2 = fk
		goto az
	}
	pI = hy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = pI
	if pI != 0 {
		a2 = fk
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	a2 = fk
	goto az
A:
	if cP != 0 {
		goto f4
	}
	h3 = S
	h4 = b
	h5 = g
	h6 = f
	h7 = o
	h8 = 119
	h9 = h
	ia = n
	ib = d
	ic = c
	id = i
	ie = j
	ig = k
	ih = p
	ii = 0
	ij = s
	ik = e
	il = q
	im = a1
	goto Y
f0:
	zO = m.G34
	if pC != zO {
		goto f5
	}
	Ar = *(*float64)(unsafe.Add(a, uint32(S)+8))
	zP = m.Env.PyFloat_FromDouble(m, base.F64_mul(Ar, float64(12)))
	a = m.M
	cP = zP
	goto A
f1:
	if hx&-8 != 8 {
		goto f6
	}
	pG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if hx&2 != 0 {
		goto f7
	}
	pH = pG
f8:
	zJ = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(pH)*12)
	a = m.M
	cP = zJ
	goto A
f2:
	pF = pE + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = pF
	fk = S
	hy = pF
	goto cj
f6:
	zK = m.G12
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+48))
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+8))
	zN = m.T0[zM].(func(*base.Module, int32, int32) int32)(m, S, pD)
	a = m.M
	cP = zN
	goto A
f7:
	pH = 0 - pG
	goto f8
f5:
	zQ = m.Env.PyNumber_Multiply(m, S, pD)
	a = m.M
	cP = zQ
	goto A
f4:
	zR = *(*int32)(unsafe.Add(a, uint32(S)))
	fk = cP
	hy = zR
	goto cj
f3:
	pJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pJ {
		goto ck
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pK
	if pK != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ck:
	pL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < pL {
		goto cl
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pM
	if pM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cl:
	if n == 0 {
		goto aA
	}
	pN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pN {
		goto aA
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pO
	if pO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aA:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	pP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < pP {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = pP + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	pQ = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zS
	zT = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b4
	pR = 0
	fl = m.Env.PyObject_VectorcallMethod(m, zT, b+40, int32(-2147483645), pR)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < pS {
		goto cm
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = pT
	if pT != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cm:
	if fl == 0 {
		qt = pR
		qu = 120
		goto cd
	}
	pU = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pU {
		goto cn
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pV
	if pV != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
cn:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	pW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < pW {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = pW + 1
ga:
	pX = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zU
	zV = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	pY = 0
	ap = m.Env.PyObject_VectorcallMethod(m, zV, b+40, int32(-2147483646), pY)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < pZ {
		goto co
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = p0
	if p0 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
co:
	if ap == 0 {
		qt = pY
		qu = 122
		goto cd
	}
	zW = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[232])))
	if zX == 0 {
		goto cp
	}
	hz = 0
	p1 = 123
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[233])))
	p2 = Fn11829(m, ap, zZ)
	a = m.M
	if p2 < hz {
		fp = hz
		goto z
	}
	if p2 != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	cQ = m.Env.PyTuple_FromArray(m, b+40, int32(1))
	a = m.M
	if cQ == 0 {
		fp = hz
		goto z
	}
	fm = 0
	z0 = m.G37
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	Fn11747(m, z1, cQ, fm)
	a = m.M
	p3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < p3 {
		fp = fm
		goto z
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = p4
	if p4 != 0 {
		fp = fm
		goto z
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	u = b
	v = g
	w = f
	x = o
	y = fm
	z = p1
	A = h
	B = ao
	C = d
	D = c
	E = i
	F = j
	G = k
	H = p
	I = 0
	J = ap
	K = s
	L = q
	N = e
	goto a
cp:
	fn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < p5 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = p5 + 1
gb:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fn
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[234])))
	W = m.Env.PyObject_VectorcallMethod(m, z3, b+40, int32(-2147483647), hA)
	a = m.M
	Fn11695(m, fn)
	a = m.M
	if W == 0 {
		u = b
		v = g
		w = f
		x = o
		y = hA
		z = 125
		A = h
		B = ao
		C = d
		D = c
		E = i
		F = j
		G = k
		H = p
		I = 0
		J = ap
		K = s
		L = q
		N = e
		goto a
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < p6 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = p6 + 1
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	p7 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z4
	p8 = 0
	z5 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[235])))
	av = m.Env.PyObject_VectorcallMethod(m, z5, b+40, int32(-2147483646), p8)
	a = m.M
	Fn11695(m, W)
	a = m.M
	if av == 0 {
		u = b
		v = g
		w = f
		x = o
		y = p8
		z = 126
		A = h
		B = ao
		C = d
		D = c
		E = i
		F = j
		G = k
		H = p
		I = W
		J = ap
		K = s
		L = q
		N = e
		goto a
	}
	z6 = m.G9
	if av == z6 {
		goto cq
	}
	z7 = m.G10
	if av == z7 {
		goto cq
	}
	z8 = m.G5
	if av != z8 {
		goto gd
	}
cq:
	z9 = m.G9
	qf = base.B2i32(av == z9)
	goto cf
gd:
	p9 = 0
	qa = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if p9 <= qa {
		qf = qa
		goto cf
	}
	hB = 0
	fO = av
	sy = b
	sz = g
	sA = f
	sB = o
	sC = 126
	sD = h
	sE = ao
	sF = d
	sG = c
	sH = i
	sI = j
	sJ = k
	sK = p
	sL = hB
	sM = hB
	sN = W
	sO = ap
	sP = s
	sQ = e
	sR = q
	sS = p9
	sT = hB
	goto aH
fS:
	qk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qk {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = qk + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	ql = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ae
	hD = 0
	Af = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[236])))
	qm = m.Env.PyObject_VectorcallMethod(m, Af, b+40, int32(-2147483646), hD)
	a = m.M
	Fn11695(m, W)
	a = m.M
	if qm != hD {
		b6 = qm
		hE = ao
		hF = W
		hG = ap
		goto ce
	}
	u = b
	v = g
	w = f
	x = o
	y = hD
	z = 128
	A = h
	B = ao
	C = d
	D = c
	E = i
	F = j
	G = k
	H = p
	I = W
	J = ap
	K = s
	L = q
	N = e
	goto a
fR:
	qn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qn {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = qn + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = k
	qo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qo {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qo + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = j
	qp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < qp {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = qp + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(a3)+24)) = p
	qq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < qq {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = qq + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(a3)+28)) = q
	qr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qr {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = qr + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(a3)+32)) = s
	qs = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < qs {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = qs + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(a3)+36)) = b6
	s9 = a3
	ta = b
	gw = g
	eA = f
	eB = o
	eC = b6
	eD = h
	eE = hE
	eF = d
	eG = c
	eH = i
	eI = j
	eJ = k
	eK = p
	eL = hF
	eM = hG
	eN = s
	eO = q
	eP = e
	goto cA
}
