//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p38"
	"unsafe"
)

func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iZ, b, dR, i0, co, cp, dS, i1, i2, dT, i3, dU, i4, dV, cq, i5 int32
	var bs, i6, i7, i8, bt, dW, dX, cr, dY, i9, dZ, ja, d0, ab, j, d1 int32
	var jb, jc, jd, je, bu, jf, jg, jh, bv, d2, d3, d4, d5, d6, d7, d8 int32
	var ji, cs, jj, aE, d9, ea, jk, jl, jm, eb, J, jn, ec, jo, ed, jp int32
	var jq, G, ee, ef, eg, bw, eh, jr, ei, ej, ac, js, jt, ek, el, em int32
	var en, eo, l, ep, ju, jv, eq, er, es, et, eu, bx, by, jw, ev, ct int32
	var r, bz, aF, S, s, jx, jy, ew, jz, cu, ex, cv, ey, cw, ez, cx int32
	var eA, eB, jA, jB, jC, eC, eD, eE, eF, eG, eH, eI, jD, cy, jE, aG int32
	var eJ, eK, jF, jG, jH, eL, eM, K, jI, jJ, cz, cA, eN, eO, eP, eQ int32
	var ah, aH, eR, eS, d, eT, eU, eV, eW, cB, eX, eY, eZ, jK, cC, jL int32
	var aI, e0, e1, jM, jN, jO, e2, L, jP, e3, jQ, e4, jR, jS, N, e5 int32
	var e6, jT, jU, cD, cE, e7, e8, e9, fa, fb, ai, aJ, fc, f, fd, fe int32
	var ff, fg, cF, fh, jV, cG, jW, aK, fi, fj, jX, jY, jZ, fk, O, j0 int32
	var j1, cH, cI, fl, fm, fn, fo, fp, aj, aL, fq, g, fr, fs, ft, fu int32
	var fv, fw, j2, cJ, j3, aM, fx, fy, j4, j5, j6, fz, H, j7, fA, j8 int32
	var fB, j9, ka, ak, aN, kb, kc, cK, cL, fC, fD, fE, fF, fG, al, aO int32
	var fH, h, fI, fJ, fK, fL, fM, fN, fO, fP, kd, cM, fQ, ke, kf, bA int32
	var fR, kg, kh, fS, fT, fU, bB, ki, fV, i, cN, bC, n, c, P, kj int32
	var kk, fW, kl, cO, fX, cP, fY, fZ, cQ, cR, f0, f1, km, kn, ko, f2 int32
	var f3, f4, f5, t, kp, kq, f6, kr, bD, cS, f7, f8, f9, ga, gb, aP int32
	var gc, gd, cT, cU, cV, ks, kt, cW, ge, ku, kv, kw, kx, cX, gf, ky int32
	var kz, cY, ad, gg, gh, cZ, kA, c0, gi, kB, kC, gj, kD, gk, ae, bE int32
	var gl, gm, gn, kE, c1, kF, aQ, gp, gq, kG, kH, kI, gr, Q, kJ, kK int32
	var c2, c3, gs, gt, gu, gv, gw, aR, am, gx, k, gy, gz, gA, gB, o int32
	var gC, gD, gE, gF, kL, kM, p, gG, gH, q, gI, kN, kO, an, c4, gJ int32
	var gK, gL, kP, kQ, kR, kS, kT, kU, kV, kW, gM, gN, kX, ao, e, gO int32
	var gP, gQ, kY, bF, kZ, gR, k0, gS, k1, gT, gU, k2, gV, k3, k4, gW int32
	var gX, gY, gZ, g0, k5, g1, k6, g2, k7, g3, k8, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, c5, li, g4, lj, g5, g6, g7, lk, g8, g9, ha, ll int32
	var hb, lm, hc, hd, he, ln, hf, lo, hg, hh, lp, hi, hj, hk, lq, hl int32
	var lr, hm, ls, hn, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, bG, c6 int32
	var E, lD, c7, c8, bH, ho, af, hp, hq, c9, da, F, hr, hs, lE, lF int32
	var ht, hu, T, lG, db, lH, lI, hv, hw, hx, bI, hy, hz, hA, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, hB int32
	var bJ, u, v, w, x, y, z, A, B, C, D, hC, hD, hE, bK, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, hF, aS, ap, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, hG, hH, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var hI, hJ, a2, a3, a4, a5, a6, a7, a8, a9, ba, ag, hK, lJ, bb, lK int32
	var lL, lM, lN, lO, bc, hL, hM, lP, lQ, bd, hN, hO, hP, hQ, dC, dD int32
	var hR, hS, hT, hU, hV, aq, hW, be, bf, hX, hY, hZ, h0, h1, h2, h3 int32
	var lR, dE, lS, bg, h4, h5, lT, lU, lV, h6, R, lW, lX, dF, dG, h7 int32
	var h8, h9, ia, ib, ar, bh, ic, as, id, ie, ig, ih, lY, ii, lZ, ij int32
	var l4, l5, dH, ik, il, im, in, io, ip, iq, dI, bV, ir, is, it, at int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, iu, iv, bi, bj, bk, bl, bm int32
	var bn, bo, bp, b5, b6, b7, b8, b9, ca, cb, cc, cd, iw, ix, ce, cf int32
	var cg, ch, ci, cj, ck, cl, iy, au, av, aw, iz, iA, iB, iC, dJ, dK int32
	var dL, dM, dN, iD, ax, ay, az, aA, aB, aC, aD, iE, U, V, W, I int32
	var X, Y, Z, aa, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var cm, iR, iS, cn, iT, iU, bq, br int32
	var l6, dO, l7, l8, iV, iW int64
	var l9, ma, mb, iX, dP, mc, iY, dQ, md float64
	_, _, _, _, _ = i8, jh, js, lg, lB
	iZ = m.G0
	b = iZ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dR = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i0
	l6 = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l6
	if l3 == 0 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto q
	}
	if co == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 21127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 95378
	jf = m.G10
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, bu+94797, b+32)
	a = m.M
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bv == 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		goto r
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = d3
	if d3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	d4 = m.G1
	Fn481(m, d4+21115, 149, d4+2093)
	a = m.M
	bq = 0
	br = b
j:
	m.G0 = br + 112
	return bq
f:
	if Y == 0 {
		goto s
	}
	iF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iF {
		goto s
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iG
	if iG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if Z == 0 {
		goto t
	}
	iH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iH {
		goto t
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iI
	if iI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if aa == 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iJ {
		goto u
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iK
	if iK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iL {
		goto v
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iM
	if iM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if W == 0 {
		goto w
	}
	iN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iN {
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iO
	if iO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if X == 0 {
		goto x
	}
	iP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iP {
		goto x
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iQ
	if iQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	cm = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if cm == 0 {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(I)+108))
	if cn == 0 {
		bq = V
		br = I
		goto j
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iT {
		bq = V
		br = I
		goto j
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iU
	if iU != 0 {
		bq = V
		br = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bq = V
	br = I
	goto j
c:
	iE = m.G1
	Fn481(m, iE+21115, az, iE+2093)
	a = m.M
	U = ax
	V = 0
	W = ay
	I = b
	X = aA
	Y = aB
	Z = aC
	aa = aD
	goto f
z:
	iD = 0
	ax = iD
	ay = iD
	az = dJ
	aA = dK
	aB = dL
	aC = dM
	aD = dN
	goto c
ah:
	dJ = iz
	dK = iA
	dL = iB
	dM = iC
	dN = 0
	goto z
d:
	iz = au
	iA = av
	iB = aw
	iC = 0
	goto ah
ai:
	if d7 != 0 {
		goto bk
	}
	d8 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[2])))
	cs = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[3])))
	jj = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cs, jj)
	a = m.M
	if aE == 0 {
		goto bl
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		J = aE
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = d9 + 1
	J = aE
aj:
	jn = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[4])))
	jo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if ed == 0 {
		goto bm
	}
	jp = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, J, ec)
	a = m.M
	G = jp
bn:
	if G != 0 {
		goto bo
	}
	ir = J
	is = j
	it = 168
bp:
	at = 0
	bW = at
	bX = at
	bY = ir
	bZ = at
	b0 = is
	b1 = at
	b2 = it
	b3 = at
	b4 = at
bq:
	iu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iu {
		bi = bW
		bj = bX
		bk = bZ
		bl = b0
		bm = b1
		bn = b2
		bo = b3
		bp = b4
		goto A
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iv
	if iv != 0 {
		bi = bW
		bj = bX
		bk = bZ
		bl = b0
		bm = b1
		bn = b2
		bo = b3
		bp = b4
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	bi = bW
	bj = bX
	bk = bZ
	bl = b0
	bm = b1
	bn = b2
	bo = b3
	bp = b4
A:
	if bk == 0 {
		ce = bi
		cf = bj
		cg = b
		ch = bl
		ci = bm
		cj = bn
		ck = bo
		cl = bp
		goto B
	}
	b5 = bi
	b6 = bj
	b7 = b
	b8 = bk
	b9 = bl
	ca = bm
	cb = bn
	cc = bo
	cd = bp
br:
	iw = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iw {
		ce = b5
		cf = b6
		cg = b7
		ch = b9
		ci = ca
		cj = cb
		ck = cc
		cl = cd
		goto B
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ix
	if ix != 0 {
		ce = b5
		cf = b6
		cg = b7
		ch = b9
		ci = ca
		cj = cb
		ck = cc
		cl = cd
		goto B
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	ce = b5
	cf = b6
	cg = b7
	ch = b9
	ci = ca
	cj = cb
	ck = cc
	cl = cd
B:
	iy = m.G1
	Fn481(m, iy+21115, cj, iy+2093)
	a = m.M
	U = ce
	V = 0
	W = cf
	I = cg
	X = ch
	Y = ci
	Z = ck
	aa = cl
	goto f
bs:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if d5 <= d6 {
		d7 = d6
		goto ai
	}
	au = 167
	av = j
	aw = d5
	goto d
C:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d1 + 1
bt:
	jb = m.G12
	if ab == jb {
		goto ak
	}
	jc = m.G11
	if ab == jc {
		goto ak
	}
	jd = m.G5
	if ab != jd {
		goto bs
	}
ak:
	je = m.G12
	d7 = base.B2i32(ab == je)
	goto ai
af:
	if l2 != 1 {
		goto bj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dY + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	i9 = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < dZ {
		goto bv
	}
	ja = m.G12
	*(*int32)(unsafe.Add(a, uint32(ja))) = dZ + 1
bv:
	d0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d0
	ab = d0
	goto C
q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bt == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto i
ag:
	i1 = m.G1
	i2 = Fn569(m, l3, l1+l2<<2, b+88, b+104, l2, co, i1+21127)
	a = m.M
	if i2 < 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dT != 0 {
		cq = dT
		goto bw
	}
	i3 = m.G12
	dU = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < dU {
		goto bx
	}
	i4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(i4))) = dU + 1
bx:
	dV = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dV
	cq = dV
bw:
	if l2 != 0 {
		ab = cq
		goto C
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i5 != 0 {
		ab = cq
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs + 21127
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs + 95378
	i6 = m.G10
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bs+94797, b+64)
	a = m.M
	goto q
bi:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dS + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	goto ag
D:
	au = 168
	av = j
	aw = 0
	goto d
E:
	bV = 0
	b5 = bV
	b6 = 0
	b7 = b
	b8 = G
	b9 = j
	ca = bV
	cb = hN
	cc = bV
	cd = bV
	goto br
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bf = Fn479(m, be, hV, hW)
	a = m.M
	if aq == 0 {
		goto F
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hX {
		goto F
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hY
	if hY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	hZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hZ {
		goto am
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h0
	if h0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
am:
	h1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h1 {
		goto an
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = h2
	if h2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
an:
	if bf == 0 {
		goto D
	}
	h3 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[2])))
	dE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[5])))
	lS = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lR, dE, lS)
	a = m.M
	if bg == 0 {
		goto bz
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h4 {
		R = bg
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = h4 + 1
	R = bg
ao:
	lW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lX = m.G21
	if lW == lX {
		goto bA
	}
	ib = b + 92
	ar = 0
	bh = R
	ic = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = Fn479(m, bh, ib, ic)
	a = m.M
	if ar == 0 {
		goto G
	}
	id = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < id {
		goto G
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ie
	if ie != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	ig = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ig {
		goto ap
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ih
	if ih != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ap:
	if as == 0 {
		goto H
	}
	lY = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[6])))
	lZ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if ij == 0 {
		goto bC
	}
	l4 = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, as, ii)
	a = m.M
	dH = l4
bD:
	if dH != 0 {
		in = dH
		io = as
		goto bE
	}
	ik = 170
	il = as
bF:
	im = m.G1
	Fn481(m, im+21115, ik, im+2093)
	a = m.M
	in = 0
	io = il
bE:
	ip = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ip {
		goto aq
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iq
	if iq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aq:
	dI = 0
	U = dI
	V = in
	W = dI
	I = b
	X = j
	Y = io
	Z = 0
	aa = dI
	goto f
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hR + 1
bH:
	hS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hS + 1
bI:
	hT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hT {
		goto ar
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	hV = b + 88
	aq = dD
	hW = 2
	be = dC
	goto al
I:
	hN = 168
	hO = m.G1
	Fn481(m, hO+29757, hN, hO+2093)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hP {
		goto E
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hQ
	if hQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto E
as:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = j
	hK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hK + 1
bJ:
	lJ = m.G2
	bb = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
	lL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	lM = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[9])))
	lN = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	lO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[11])))
	bc = Fn585(m, lK, lJ+127, lL, ag, lM, lN, lO)
	a = m.M
	if bc == 0 {
		bd = ag
		goto I
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hL {
		goto at
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hM
	if hM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	lP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lQ = m.G21
	if lP == lQ {
		goto bG
	}
	hV = b + 92
	aq = 0
	hW = -2147483647
	be = G
	goto al
bk:
	eo = 0
	l = m.Env.PyList_New(m, eo)
	a = m.M
	if l != 0 {
		goto bK
	}
	au = 172
	av = j
	aw = eo
	goto d
bl:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto bL
	}
	jk = m.G15
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, ea, jl)
	a = m.M
	if jm == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	eb = Fn484(m, cs)
	a = m.M
	if eb == 0 {
		goto D
	}
	J = eb
	goto aj
bm:
	jq = m.Env.PyObject_GetAttr(m, J, ec)
	a = m.M
	G = jq
	goto bn
bo:
	ee = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	eg = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[12])))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[13])))
	if eh < 1 {
		goto bM
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if jr == 28 {
		ei = m.G1
		ej = eh + -1
		*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[13]))) = ej
		ac = *(*int32)(unsafe.Add(a, uint32(ei+816116+ej<<2)+1392))
		*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 0
		dO = 0
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = dO
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dO
		*(*int64)(unsafe.Add(a, uint32(ac))) = dO
		js = m.Env.PyObject_Init(m, ac, bw)
		a = m.M
		m.Env.PyObject_GC_Track(m, ac)
		a = m.M
		ag = ac
		goto as
	}
bM:
	jt = *(*int32)(unsafe.Add(a, uint32(bw)+152))
	ek = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, bw, 0)
	a = m.M
	if ek != 0 {
		ag = ek
		goto as
	}
	el = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < em {
		bd = el
		goto I
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = em + 1
	bd = en
	goto I
bK:
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ju = m.G30
	if ep == ju {
		goto bN
	}
	jv = m.G31
	if ep != jv {
		goto bO
	}
bN:
	eq = 0
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		ct = eq
		r = j
		bz = eq
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
	es = 0
	ct = es
	r = j
	bz = es
av:
	aF = b + 92
	S = ct
	s = 0
aw:
	if bz != 0 {
		goto bP
	}
	jx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jy = m.G30
	ew = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jx != jy {
		goto bQ
	}
	if ew <= S {
		goto k
	}
	jz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(jz+S<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ex < 1073741824 {
		cw = cu
		ez = ex
		goto ax
	}
	cx = cu
ay:
	da = S + 1
	F = cx
bR:
	if s == 0 {
		goto J
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hr {
		goto J
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hs
	if hs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	lE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lF = m.G20
	if lE != lF {
		goto bS
	}
	ht = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ht {
		T = F
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ht + 1
	T = F
az:
	lG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lG <= db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = db + 1
	lH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(lH+db<<2))) = T
	S = da
	s = F
	goto aw
l:
	if a4 == 0 {
		bi = a2
		bj = a3
		bk = a5
		bl = a6
		bm = a7
		bn = a8
		bo = a9
		bp = ba
		goto A
	}
	bW = a2
	bX = a3
	bY = a4
	bZ = a5
	b0 = a6
	b1 = a7
	b2 = a8
	b3 = a9
	b4 = ba
	goto bq
aA:
	hI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hI {
		a2 = bL
		a3 = bM
		a4 = bN
		a5 = bP
		a6 = bQ
		a7 = bR
		a8 = bS
		a9 = bT
		ba = bU
		goto l
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hJ
	if hJ != 0 {
		a2 = bL
		a3 = bM
		a4 = bN
		a5 = bP
		a6 = bQ
		a7 = bR
		a8 = bS
		a9 = bT
		ba = bU
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	a2 = bL
	a3 = bM
	a4 = bN
	a5 = bP
	a6 = bQ
	a7 = bR
	a8 = bS
	a9 = bT
	ba = bU
	goto l
m:
	hG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hG {
		goto aB
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hH
	if hH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	if aV == 0 {
		a2 = aS
		a3 = aT
		a4 = aU
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		goto l
	}
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
	bU = a1
	goto aA
K:
	hF = 0
	aS = dt
	ap = du
	aT = dv
	aU = dw
	aV = hF
	aW = hF
	aX = dx
	aY = dy
	aZ = dz
	a0 = dA
	a1 = dB
	goto m
aC:
	bK = 0
	dt = bK
	du = l
	dv = bK
	dw = hC
	dx = j
	dy = hD
	dz = hE
	dA = bK
	dB = bK
	goto K
a:
	aS = u
	ap = v
	aT = w
	aU = x
	aV = 0
	aW = y
	aX = z
	aY = A
	aZ = B
	a0 = C
	a1 = D
	goto m
L:
	bJ = 0
	u = bJ
	v = l
	w = bJ
	x = r
	y = hy
	z = j
	A = 0
	B = 172
	C = bJ
	D = bJ
	goto a
M:
	hB = 0
	aS = dk
	ap = dl
	aT = dm
	aU = hB
	aV = dn
	aW = hB
	aX = do
	aY = dp
	aZ = dq
	a0 = dr
	a1 = ds
	goto m
N:
	dk = dc
	dl = dd
	dm = de
	dn = 0
	do = df
	dp = dg
	dq = dh
	dr = di
	ds = dj
	goto M
bO:
	et = 172
	eu = 0
	bx = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bx == 0 {
		by = 0
		dc = by
		dd = l
		de = by
		df = j
		dg = eu
		dh = et
		di = by
		dj = by
		goto N
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jw)+112))
	if ev == 0 {
		hC = bx
		hD = eu
		hE = et
		goto aC
	}
	ct = -1
	r = bx
	bz = ev
	goto av
aD:
	hz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hz {
		goto L
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hA
	if hA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto L
aE:
	bI = hx
	hy = 0
	goto aD
O:
	jI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jJ = m.G21
	if jI == jJ {
		goto bU
	}
	ah = 0
	aH = K
	eR = -2147483647
	eS = aF
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	d = Fn479(m, aH, eS, eR)
	a = m.M
	if ah == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	cB = 0
	if d != 0 {
		goto bW
	}
	au = 173
	av = l
	aw = cB
	goto d
aG:
	au = 173
	av = l
	aw = 0
	goto d
bX:
	eM = 0
	if s == eM {
		goto bY
	}
	hx = s
	goto aE
k:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto aH
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	if s == 0 {
		goto Q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto aI
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	eI = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[2])))
	cy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[14])))
	jE = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jD, cy, jE)
	a = m.M
	if aG == 0 {
		goto bZ
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eJ {
		K = aG
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eJ + 1
	K = aG
	goto O
bP:
	eA = m.T0[bz].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if eA != 0 {
		da = S
		F = eA
		goto bR
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto k
	}
	jA = m.G25
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = Fn503(m, eB, jB)
	a = m.M
	if jC == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(cw))) = ez + 1
	cx = cw
	goto ay
bQ:
	if ew <= S {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r+16+S<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ey {
		cx = cv
		goto ay
	}
	cw = cv
	ez = ey
	goto ax
bZ:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto b0
	}
	jF = m.G15
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, eK, jG)
	a = m.M
	if jH == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eL = Fn484(m, cy)
	a = m.M
	if eL != 0 {
		K = eL
		goto O
	}
	goto aG
bY:
	hC = r
	hD = eM
	hE = 172
	goto aC
bU:
	cz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eN + 1
b1:
	eO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eO {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eO + 1
b2:
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto aJ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	ah = cA
	aH = cz
	eR = 2
	eS = b + 88
	goto bV
bW:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	eZ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[2])))
	cC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[3])))
	jL = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jK, cC, jL)
	a = m.M
	if aI == 0 {
		goto b3
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		L = aI
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e0 + 1
	L = aI
aL:
	jP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[4])))
	jQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if e4 == 0 {
		goto b4
	}
	jR = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, L, e3)
	a = m.M
	N = jR
b5:
	if N != 0 {
		goto b6
	}
	ir = L
	is = d
	it = 174
	goto bp
R:
	au = 174
	av = d
	aw = c9
	goto d
b3:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto b7
	}
	jM = m.G15
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_GivenExceptionMatches(m, e1, jN)
	a = m.M
	if jO == 0 {
		c9 = cB
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	e2 = Fn484(m, cC)
	a = m.M
	if e2 == 0 {
		c9 = cB
		goto R
	}
	L = e2
	goto aL
b4:
	jS = m.Env.PyObject_GetAttr(m, L, e3)
	a = m.M
	N = jS
	goto b5
b6:
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e5 {
		goto aM
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e6
	if e6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aM:
	jT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jU = m.G21
	if jT == jU {
		goto b8
	}
	fb = -2147483647
	ai = 0
	aJ = N
	fc = aF
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	f = Fn479(m, aJ, fc, fb)
	a = m.M
	if ai == 0 {
		goto S
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fd {
		goto S
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fe
	if fe != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
S:
	ff = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	cF = 0
	if f == cF {
		c9 = cF
		goto R
	}
	fh = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[2])))
	cG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[5])))
	jW = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jV, cG, jW)
	a = m.M
	if aK == 0 {
		goto ca
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		O = aK
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi + 1
	O = aK
aO:
	j0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j1 = m.G21
	if j0 == j1 {
		goto cb
	}
	fp = -2147483647
	aj = 0
	aL = O
	fq = aF
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	g = Fn479(m, aL, fq, fp)
	a = m.M
	if aj == 0 {
		goto T
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		goto T
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto aP
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aP:
	fv = 0
	if g != 0 {
		goto cd
	}
	dJ = 175
	dK = d
	dL = 0
	dM = f
	dN = fv
	goto z
b8:
	cD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < e7 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = e7 + 1
ce:
	e8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e8 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e8 + 1
cf:
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		goto aQ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	fb = 2
	ai = cE
	aJ = cD
	fc = b + 88
	goto b9
aR:
	iz = 175
	iA = d
	iB = cF
	iC = f
	goto ah
ca:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cg
	}
	jX = m.G15
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, fj, jY)
	a = m.M
	if jZ == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fk = Fn484(m, cG)
	a = m.M
	if fk == 0 {
		goto aR
	}
	O = fk
	goto aO
cb:
	cH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fl {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fl + 1
ch:
	fm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fm {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fm + 1
ci:
	fn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fn {
		goto aS
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fo
	if fo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	fp = 2
	aj = cI
	aL = cH
	fq = b + 88
	goto cc
cd:
	fw = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[2])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[15])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cJ, j3)
	a = m.M
	if aM == 0 {
		goto cj
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		H = aM
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fx + 1
	H = aM
aT:
	j7 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[6])))
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if fB == 0 {
		goto ck
	}
	j9 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, g, fA)
	a = m.M
	ak = j9
cl:
	if ak != 0 {
		goto cm
	}
	aN = 0
	bL = aN
	bM = aN
	bN = aN
	bO = H
	bP = aN
	bQ = d
	bR = g
	bS = 176
	bT = f
	bU = aN
	goto aA
aU:
	dJ = 176
	dK = d
	dL = g
	dM = f
	dN = fv
	goto z
cj:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto cn
	}
	j4 = m.G15
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, fy, j5)
	a = m.M
	if j6 == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fz = Fn484(m, cJ)
	a = m.M
	if fz == 0 {
		goto aU
	}
	H = fz
	goto aT
ck:
	ka = m.Env.PyObject_GetAttr(m, g, fA)
	a = m.M
	ak = ka
	goto cl
cm:
	kb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kc = m.G21
	if kb == kc {
		goto co
	}
	fG = -2147483647
	al = 0
	aO = H
	fH = aF
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	h = Fn479(m, aO, fH, fG)
	a = m.M
	if al == 0 {
		goto U
	}
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fI {
		goto U
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fJ
	if fJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
U:
	fK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fK {
		goto aV
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fL
	if fL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	fM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fM {
		goto aW
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fN
	if fN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aW:
	fO = 0
	if h != 0 {
		goto cq
	}
	fP = 0
	ax = fP
	ay = fO
	az = 176
	aA = d
	aB = g
	aC = f
	aD = fP
	goto c
co:
	cK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fC + 1
cr:
	fD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fD + 1
cs:
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fE {
		goto aX
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fF
	if fF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	fG = 2
	al = cL
	aO = cK
	fH = b + 88
	goto cp
cq:
	kd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[16])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fQ {
		bA = cM
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fQ + 1
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[16])))
	bA = kf
ct:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kg = m.G30
	if fR == kg {
		goto cu
	}
	kh = m.G31
	if fR != kh {
		goto cv
	}
cu:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		i = d
		cN = fS
		bC = fS
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fT + 1
	fU = 0
	i = d
	cN = fU
	bC = fU
aY:
	n = 0
	c = bA
	P = cN
V:
	if bC != 0 {
		goto cw
	}
	kj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kk = m.G30
	fW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kj != kk {
		goto cx
	}
	if fW <= P {
		goto n
	}
	kl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(kl+P<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fX < 1073741824 {
		fZ = fX
		cQ = cO
		goto aZ
	}
	cR = cO
a0:
	ae = cR
	bE = P + 1
cy:
	if n == 0 {
		goto W
	}
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		goto W
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	gn = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[2])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[17])))
	kF = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kE, c1, kF)
	a = m.M
	if aQ == 0 {
		goto cz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gp {
		Q = aQ
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gp + 1
	Q = aQ
a1:
	kJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kK = m.G21
	if kJ == kK {
		goto cA
	}
	gw = -2147483647
	aR = Q
	am = 0
	gx = aF
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	k = Fn479(m, aR, gx, gw)
	a = m.M
	if am == 0 {
		goto X
	}
	gy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gy {
		goto X
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	gA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gA {
		goto a2
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gB
	if gB != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	o = 0
	if k != 0 {
		goto cC
	}
	dt = c
	du = i
	dv = ae
	dw = o
	dx = d
	dy = g
	dz = 184
	dA = f
	dB = h
	goto K
cv:
	bB = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if bB == 0 {
		ax = bA
		ay = fO
		az = 181
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(ki)+112))
	if fV != 0 {
		i = bB
		cN = -1
		bC = fV
		goto aY
	}
	dc = bA
	dd = bB
	de = 0
	df = d
	dg = g
	dh = 181
	di = f
	dj = h
	goto N
cD:
	dk = c
	dl = i
	dm = ae
	dn = 0
	do = d
	dp = g
	dq = 184
	dr = f
	ds = h
	goto M
n:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	f4 = 187
	f5 = m.Env.PyObject_Size(m, h)
	a = m.M
	if f5 == -1 {
		ax = c
		ay = n
		az = f4
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	t = m.Env.PyLong_FromSsize_t(m, f5)
	a = m.M
	if t == 0 {
		ax = c
		ay = n
		az = f4
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	kp = m.G5
	if t != kp {
		goto cE
	}
	kq = m.G5
	if c != kq {
		goto a4
	}
	ad = 0
e:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gg {
		goto a5
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gh
	if gh != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a5:
	if ad == 0 {
		goto cF
	}
	cZ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cZ != 0 {
		goto cG
	}
	ax = c
	ay = n
	az = 188
	aA = d
	aB = g
	aC = f
	aD = h
	goto c
cw:
	f0 = m.T0[bC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if f0 != 0 {
		ae = f0
		bE = P
		goto cy
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto n
	}
	km = m.G25
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn503(m, f1, kn)
	a = m.M
	if ko != 0 {
		goto cH
	}
	dc = c
	dd = i
	de = n
	df = d
	dg = g
	dh = 181
	di = f
	dj = h
	goto N
aZ:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fZ + 1
	cR = cQ
	goto a0
cx:
	if fW <= P {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i+16+P<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fY {
		cR = cP
		goto a0
	}
	fZ = fY
	cQ = cP
	goto aZ
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
Y:
	ad = base.B2i32(cY != 0)
	goto e
cI:
	ky = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = ky - kz
	goto Y
a6:
	gf = 0
	if gf <= cX {
		ad = cX
		goto e
	}
	dk = c
	dl = t
	dm = n
	dn = gf
	do = d
	dp = g
	dq = 187
	dr = f
	ds = h
	goto M
a4:
	kw = m.Env.PyObject_RichCompare(m, t, c, int32(3))
	a = m.M
	kx = Fn586(m, kw)
	a = m.M
	cX = kx
	goto a6
cE:
	if t == c {
		ad = 0
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = m.G34
	if f6 != kr {
		goto cJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD != cS {
		goto cK
	}
	aP = int32(uint32(bD) >> 3)
cL:
	gc = 0
	if aP == gc {
		ad = gc
		goto e
	}
	if aP == 1 {
		goto cI
	}
	gd = aP<<2 + 8
	cT = aP
	cU = t + gd
	cV = c + gd
cM:
	ks = *(*int32)(unsafe.Add(a, uint32(cU)))
	kt = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = ks - kt
	if uint32(cT) < 2 {
		cY = cW
		goto Y
	}
	ge = -4
	if cW == 0 {
		cT = cT + -1
		cU = cU + ge
		cV = cV + ge
		goto cM
	}
	cY = cW
	goto Y
cJ:
	ku = m.G33
	if f6 != ku {
		goto a4
	}
	kv = Fn590(m, t, c)
	a = m.M
	cX = kv
	goto a6
cK:
	f7 = 3
	f8 = bD & f7
	if f8 != cS&f7 {
		ad = 1
		goto e
	}
	f9 = 1
	ga = 3
	gb = int32(uint32(bD) >> (uint(ga) % 32))
	if base.B2i32(gb-int32(uint32(cS)>>(uint(ga)%32)) != 0)&base.B2i32(f8 != f9) != 0 {
		ad = f9
		goto e
	}
	aP = gb
	goto cL
cF:
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gk {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gk + 1
cN:
	U = c
	V = h
	W = n
	I = b
	X = d
	Y = g
	Z = f
	aa = h
	goto f
cG:
	kA = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[18])))
	gi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gi {
		gj = c0
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gi + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[18])))
	gj = kC
cO:
	kD = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(kD))) = gj
	U = c
	V = cZ
	W = n
	I = b
	X = d
	Y = g
	Z = f
	aa = h
	goto f
a7:
	goto cD
cz:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cP
	}
	kG = m.G15
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, gq, kH)
	a = m.M
	if kI == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	gr = Fn484(m, c1)
	a = m.M
	if gr == 0 {
		goto a7
	}
	Q = gr
	goto a1
cA:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gs {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gs + 1
cQ:
	gt = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gt {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gt + 1
cR:
	gu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gu {
		goto a8
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gv
	if gv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a8:
	gw = 2
	aR = c2
	am = c3
	gx = b + 88
	goto cB
cC:
	gC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gC {
		goto a9
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gD
	if gD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	gE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gE {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gE + 1
cS:
	gF = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	p = m.Env.PyObject_VectorcallMethod(m, kM, b+88, int32(-2147483646), int32(0))
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gG {
		goto ba
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gH
	if gH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	q = 186
	if p == 0 {
		dt = c
		du = i
		dv = k
		dw = o
		dx = d
		dy = g
		dz = q
		dA = f
		dB = h
		goto K
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kN = m.G34
	kO = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[21])))
	if gI != kN {
		goto cT
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c4&1 == 0 {
		goto cU
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gJ {
		e = an
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gJ + 1
	e = an
bb:
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gO {
		goto bc
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gP
	if gP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bc:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = m.G33
	if gQ != kY {
		goto cV
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kZ = m.G33
	if bF != kZ {
		goto cW
	}
	ma = *(*float64)(unsafe.Add(a, uint32(e)+8))
	mb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gR = m.Env.PyFloat_FromDouble(m, base.F64_add(ma, mb))
	a = m.M
	if gR != 0 {
		E = gR
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
g:
	if ao != 0 {
		e = ao
		goto bb
	}
	aS = c
	ap = i
	aT = k
	aU = o
	aV = p
	aW = 0
	aX = d
	aY = g
	aZ = q
	a0 = f
	a1 = h
	goto m
cX:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gK != 0 {
		goto cY
	}
	gN = gM
cZ:
	kX = m.Env.PyLong_FromLong(m, gN+1)
	a = m.M
	ao = kX
	goto g
cT:
	kU = m.G33
	if gI != kU {
		goto c0
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kV = m.Env.PyFloat_FromDouble(m, base.F64_add(l9, float64(1)))
	a = m.M
	ao = kV
	goto g
cU:
	gK = c4 & 2
	gL = int32(uint32(c4) >> 3)
	if gL == 1 {
		goto cX
	}
	if gL != 2 {
		goto c1
	}
	l7 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	l8 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	iV = l7<<30 | l8
	if gK != 0 {
		goto c2
	}
	iW = iV
c3:
	kP = m.Env.PyLong_FromLongLong(m, iW+1)
	a = m.M
	ao = kP
	goto g
c1:
	kQ = m.G34
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+48))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, an, p)
	a = m.M
	ao = kT
	goto g
c2:
	iW = 0 - iV
	goto c3
c0:
	kW = m.Env.PyNumber_Add(m, an, p)
	a = m.M
	ao = kW
	goto g
cY:
	gN = 0 - gM
	goto cZ
h:
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hp {
		n = k
		c = af
		P = bE
		goto V
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hq
	if hq != 0 {
		n = k
		c = af
		P = bE
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = k
	c = af
	P = bE
	goto V
bd:
	if 1073741823 < c8 {
		af = bH
		goto h
	}
	ho = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		af = bH
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	af = bH
	goto h
be:
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	c8 = c7
	bH = e
	goto bd
b:
	lD = *(*int32)(unsafe.Add(a, uint32(e)))
	c8 = lD
	bH = E
	goto bd
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
	E = c
	goto b
aa:
	if bG != 0 {
		E = bG
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
cV:
	lh = m.G34
	if gQ != lh {
		goto c4
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	li = m.G34
	if c5 != li {
		goto c5
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(g4) {
		goto c6
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = lj * (1 - g4&3)
	if g5 != 0 {
		goto c7
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g6 <= 1073741823 {
		goto c8
	}
	af = e
	goto h
cW:
	k0 = m.G34
	if bF != k0 {
		goto c9
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(gS) {
		goto da
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gT = k1 * (1 - gS&3)
	if gT != 0 {
		goto db
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if gU < 1073741824 {
		c6 = gU
		goto Z
	}
	E = c
	goto b
c9:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if k3&1 == 0 {
		goto ab
	}
	k4 = m.G33
	gW = *(*int32)(unsafe.Add(a, uint32(k4)+48))
	if gW == 0 {
		goto ab
	}
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if gX == 0 {
		goto ab
	}
	gY = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gY != 0 {
		E = gY
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ac:
	mc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gV = m.Env.PyFloat_FromDouble(m, base.F64_add(dP, mc))
	a = m.M
	if gV != 0 {
		E = gV
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
db:
	dP = base.F64_convert_i32_s(gT)
	goto ac
da:
	iX = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(iX, float64(-1)) != 0 {
		dP = iX
		goto ac
	}
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		dP = float64(-1)
		goto ac
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ab:
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)+48))
	if gZ == 0 {
		goto o
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 == 0 {
		goto o
	}
	k5 = m.G38
	g1 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if k5 != g1 {
		bG = g1
		goto aa
	}
	k6 = m.G38
	g2 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < g2 {
		goto o
	}
	k7 = m.G38
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = g3
	if g3 != 0 {
		goto o
	}
	k8 = m.G38
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	la = *(*int32)(unsafe.Add(a, uint32(k9)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = la
	ld = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	le = m.G10
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, ld+95158, b)
	a = m.M
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c4:
	lC = m.Env.PyNumber_InPlaceAdd(m, c, e)
	a = m.M
	bG = lC
	goto aa
ad:
	hj = *(*int32)(unsafe.Add(a, uint32(c5)+48))
	if hj == 0 {
		goto p
	}
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	if hk == 0 {
		goto p
	}
	lq = m.G38
	hl = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if lq != hl {
		bG = hl
		goto aa
	}
	lr = m.G38
	hm = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < hm {
		goto p
	}
	ls = m.G38
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = hn
	if hn != 0 {
		goto p
	}
	lt = m.G38
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lv
	ly = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	lz = m.G10
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_Format(m, lA, ly+95158, b+16)
	a = m.M
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c5:
	ln = m.G33
	if c5 != ln {
		goto ad
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(hf) {
		goto dc
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hg = lo * (1 - hf&3)
	if hg != 0 {
		goto dd
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if hh <= 1073741823 {
		goto de
	}
	af = e
	goto h
bf:
	lm = m.G34
	hc = *(*int32)(unsafe.Add(a, uint32(lm)+48))
	if hc == 0 {
		goto ad
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if hd == 0 {
		goto ad
	}
	he = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if he != 0 {
		E = he
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c6:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ll&1 == 0 {
		goto bf
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if hb < 1073741824 {
		c6 = hb
		goto Z
	}
	E = c
	goto b
c7:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(g7) {
		goto bf
	}
	lk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g8 = lk * (1 - g7&3)
	if g8 != 0 {
		goto df
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= g9 {
		E = c
		goto b
	}
	c6 = g9
	goto Z
c8:
	c7 = g6 + 1
	goto be
df:
	ha = m.Env.PyLong_FromSsize_t(m, g8+g5)
	a = m.M
	if ha != 0 {
		E = ha
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ae:
	md = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hi = m.Env.PyFloat_FromDouble(m, base.F64_add(dQ, md))
	a = m.M
	if hi != 0 {
		E = hi
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
dd:
	dQ = base.F64_convert_i32_s(hg)
	goto ae
dc:
	iY = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(iY, float64(-1)) != 0 {
		dQ = iY
		goto ae
	}
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp == 0 {
		dQ = float64(-1)
		goto ae
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
de:
	c7 = hh + 1
	goto be
bS:
	hu = m.Env.PyObject_Str(m, F)
	a = m.M
	if hu == 0 {
		hx = F
		goto aE
	}
	T = hu
	goto az
bT:
	lI = m.Env.PyList_Append(m, l, T)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hv {
		goto bg
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hw
	if hw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bg:
	if lI == 0 {
		S = da
		s = F
		goto aw
	}
	bI = F
	hy = T
	goto aD
H:
	ik = 169
	il = 0
	goto bF
bz:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto dg
	}
	lT = m.G15
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, h5, lU)
	a = m.M
	if lV == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	h6 = Fn484(m, dE)
	a = m.M
	if h6 == 0 {
		goto H
	}
	R = h6
	goto ao
bA:
	dF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < h7 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = h7 + 1
dh:
	h8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < h8 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = h8 + 1
di:
	h9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h9 {
		goto bh
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ia
	if ia != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	ib = b + 88
	ar = dG
	bh = dF
	ic = 2
	goto bB
bC:
	l5 = m.Env.PyObject_GetAttr(m, as, ii)
	a = m.M
	dH = l5
	goto bD
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, hP, b, hQ, b0, b1, cR, hR, hS, O, bd, hT, hU, hV, be, cS int32
	var q, b2, cT, hW, b3, hX, aQ, cU, bf, hY, hZ, h0, cV, cW, cX, h1 int32
	var h2, h3, bg, b4, bh, P, h4, cY, h5, cZ, h6, h7, A, c0, c1, h8 int32
	var h9, bi, b5, c2, c3, c4, c5, c6, aR, as, c7, b6, r, c8, c9, da int32
	var db, b7, dc, dd, ia, de, df, Q, ib, dg, dh, di, f, ic, dj, dk int32
	var R, dl, dm, dn, bj, id, do, S, ie, bk, b8, dp, dq, dr, ds, at int32
	var aS, dt, du, b9, aT, dv, dw, dx, dy, dz, dA, dB, dC, dD, bl, bm int32
	var ig, ca, T, ih, dE, cb, dF, cc, dG, ii, B, bn, C, dH, ij, cd int32
	var ik, aU, dI, dJ, il, im, in, dK, E, io, dL, ip, dM, iq, ir, U int32
	var bo, dN, dO, dP, is, it, F, iu, iv, iw, ix, iy, ce, dQ, dR, aV int32
	var dS, dT, cf, dU, iz, cg, dV, iA, au, bp, iB, iC, s, aW, dW, dX int32
	var dY, dZ, iD, ch, iE, aX, d0, d1, iF, iG, iH, d2, ci, iI, iJ, d3 int32
	var d4, iK, iL, d5, d6, d7, av, V, iM, d8, iN, d9, iO, iP, G, ea int32
	var eb, iQ, iR, cj, ck, ec, ed, ee, ef, W, aw, eg, eh, ei, iS, aY int32
	var ej, iT, ek, el, cl, em, en, eo, ep, eq, bq, cm, cn, ax, er, es int32
	var et, d, eu, iU, co, iV, aZ, ev, ew, iW, iX, iY, ex, cp, I, iZ int32
	var ey, i0, ez, i1, i2, ay, eA, i3, i4, az, a0, eB, eC, cq, cr, eD int32
	var eE, br, J, X, bs, eF, c, eG, eH, eI, eJ, eK, eL, cs, eM, i5 int32
	var i6, eN, i7, i8, i9, bt, eO, eP, h, ja, eQ, jb, jc, eR, jd, je int32
	var jf, Y, eS, a1, jg, eT, eU, eV, jh, ct, ji, a2, eW, eX, jj, jk int32
	var jl, eY, i, eZ, jm, jn, e0, jo, jp, jq, g, a3, jr, e1, js, jt int32
	var ju, jv, a4, e2, e3, cu, jw, cv, e4, e5, H, jx, e6, jy, e7, jz int32
	var jA, e8, jB, cw, jC, jD, e9, Z, fa, fb, fc, fd, jE, cx, jF, jG int32
	var fe, ff, fg, fh, fi, fj, jH, e, fk, fl, fm, fn, fo, jI, cy, jJ int32
	var bu, fp, fq, jK, jL, jM, fr, fs, ft, jN, cz, jO, a5, fu, fv, jP int32
	var jQ, jR, fw, p, fx, jS, cA, jT, a6, fy, fz, jU, jV, jW, fA, K int32
	var fB, jX, cB, jY, a7, fC, fD, jZ, j0, j1, fE, D, fF, fG, fH, fI int32
	var j2, j3, j4, j5, a8, fJ, fK, j6, j7, a9, ba, fL, fM, cC, cD, fN int32
	var fO, bv, L, aa, bw, fP, ab, fQ, fR, fS, fT, cE, fU, fV, fW, fX int32
	var fY, j8, fZ, j9, f0, ka, kb, ac, ad, kc, kd, bx, cF, f1, f2, f3 int32
	var f4, by, f5, f6, bb, ke, N, f7, ae, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, cG, cH, cI, cJ, gh, kf, gi, kg, gj, kh, ki, gk, gl, gm int32
	var gn, gp, kj, gq, kk, gr, kl, km, kn, gs, ko, kp, kq, kr, af, gt int32
	var gu, gv, gw, gx, cK, ag, ah, ai, aj, ak, al, aA, bz, bA, bB, bC int32
	var bD, bE, gy, gz, bF, bG, bH, bI, bJ, bK, gA, am, bL, bM, aB, bN int32
	var bO, bP, an, gB, gC, gD, gE, gF, gG, gH, aC, aD, aE, gI, j, k int32
	var l, n, o, cL, cM, cN, t, u, v, ao, bQ, bR, gJ, gK, gL, gM int32
	var gN, bS, gO, gP, bT, gQ, gR, gS, aF, aG, aH, aI, ks, gT, kt, ku int32
	var kv, gU, kw, kx, ky, kz, w, gV, gW, gX, gY, kA, kB, kC, kD, kE int32
	var cO, gZ, g0, kF, cP, g1, bU, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, bV, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var hq, hr, ap, aq, ar, hs, ht, hu, hv, hw, hx, hy, x, y, z, bW int32
	var hz, hA, aJ, aK, aL, bX, hB, hC, bY, hD, hE, hF, aM, aN, aO, aP int32
	var hG, hH, hI, hJ, hK, hL, bZ, hM, hN, hO, bc int32
	var kG int64
	_, _ = hV, h0
	cQ = 0
	hP = m.G0
	b = hP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	hQ = m.G1
	kG = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kG
	if l3 == cQ {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto c
	}
	if b0 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 69252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 95378
	hY = m.G10
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, bf+94797, b)
	a = m.M
c:
	hO = m.G1
	Fn969(m, hO+69222, 141, hO+4316)
	a = m.M
	bc = 0
i:
	m.G0 = b + 80
	return bc
l:
	if aP == 0 {
		goto m
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hG {
		goto m
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hH
	if hH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	if aN == 0 {
		goto n
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hI {
		goto n
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hJ
	if hJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	if aO == 0 {
		goto o
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hK {
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hL
	if hL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bZ == 0 {
		bc = aM
		goto i
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hM {
		bc = aM
		goto i
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hN
	if hN != 0 {
		bc = aM
		goto i
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bc = aM
	goto i
d:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bX == 0 {
		goto p
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hB {
		goto p
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hC
	if hC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
p:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bY == 0 {
		goto q
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hD {
		goto q
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hE
	if hE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
q:
	hF = m.G1
	Fn969(m, hF+69222, 142, hF+4316)
	a = m.M
	aM = 0
	aN = aJ
	aO = aK
	aP = aL
	goto l
W:
	h4 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[23])))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if cZ == 0 {
		goto bh
	}
	h6 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, P, cY)
	a = m.M
	A = h6
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A != 0 {
		goto bj
	}
	dc = 0
bk:
	dd = 0
	x = dd
	y = dd
	z = dc
b:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bW == 0 {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hz {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hA
	if hA != 0 {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	aJ = x
	aK = y
	aL = z
	goto d
bl:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto X
	}
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_GivenExceptionMatches(m, cX, h2)
	a = m.M
	if h3 != 0 {
		goto bm
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	aJ = bg
	aK = bg
	aL = bg
	goto d
bn:
	if O == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
r:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	cT = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[24])))
	b3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[25])))
	hX = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, hW, b3, hX)
	a = m.M
	if aQ == b2 {
		goto bl
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cU + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	P = aQ
	goto W
U:
	if l2 != 1 {
		goto bg
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cS {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	q = be
	goto r
V:
	hR = m.G1
	hS = Fn1066(m, l3, l1+l2<<2, b+56, b+52, l2, b0, hR+69252)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hS < 0 {
		goto bn
	}
	if l2 != 0 {
		q = O
		goto r
	}
	if O != 0 {
		q = O
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 69252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 95378
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bd+94797, b+32)
	a = m.M
	goto c
bf:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cR {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cR + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	goto V
X:
	b4 = Fn972(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	bh = 0
	if b4 == bh {
		aJ = bh
		aK = bh
		aL = bh
		goto d
	}
	P = b4
	goto W
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bh:
	h7 = m.Env.PyObject_GetAttr(m, P, cY)
	a = m.M
	A = h7
	goto bi
br:
	ia = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[26])))
	Q = m.Env.X_PyType_Lookup(m, de, df)
	a = m.M
	if Q == 0 {
		goto bs
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ib)+136))
	if dg != 0 {
		goto bt
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		f = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh + 1
	f = Q
Y:
	ic = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[27])))
	R = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if R == 0 {
		goto bu
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+136))
	if dm != 0 {
		goto bv
	}
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	do = dl
	S = R
bx:
	ie = m.G21
	if do == ie {
		goto by
	}
	at = 0
	aS = S
	dt = b + 60
	du = -2147483648
bz:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	aT = Fn965(m, aS, dt, du, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if at == b9 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dv {
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dw
	if dw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	dx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dx {
		goto Z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dy
	if dy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
Z:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dz
	if aT == dz {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dA {
		goto aa
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dB
	if dB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ab
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	bl = b + 60
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	ca = ig
bA:
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	if T == 0 {
		goto bB
	}
	ih = m.G5
	if T != ih {
		goto bC
	}
bB:
	dE = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if dE != 0 {
		ca = dE
		goto bA
	}
	cb = 0
	B = cb
	bn = cb
	C = cb
bD:
	dH = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[24])))
	cd = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[28])))
	ik = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ij, cd, ik)
	a = m.M
	if aU == 0 {
		goto bE
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dI {
		E = aU
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dI + 1
	E = aU
ac:
	io = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[29])))
	ip = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dM == 0 {
		goto bF
	}
	iq = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, E, dL)
	a = m.M
	U = iq
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	if U != 0 {
		goto bH
	}
	bo = 0
	ag = E
	ah = bo
	ai = bo
	aj = bo
	ak = bo
	al = 147
e:
	aA = ag
	bz = ah
	bA = ai
	bB = aj
	bC = ak
	bD = al
	bE = 0
u:
	gy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gy {
		goto ad
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gz
	if gz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	bF = bz
	bG = bE
	bH = bA
	bI = bB
	bJ = bC
	bK = bD
ae:
	if bG != 0 {
		goto bI
	}
	j = bF
	k = bH
	l = bI
	n = bJ
	o = bK
a:
	t = j
	u = k
	v = n
	ao = l
	bQ = o
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bR == 0 {
		goto w
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gJ {
		goto w
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gK
	if gK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	if ao == gL {
		goto x
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gM {
		goto x
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gN
	if gN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bS == 0 {
		goto y
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gO {
		goto y
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gP
	if gP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
y:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT == 0 {
		goto z
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gQ {
		goto z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gR
	if gR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
z:
	gS = m.G1
	Fn969(m, gS+69222, bQ, gS+4316)
	a = m.M
	Fn1083(m, bm, b+72, b+76, b+68)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if aI == 0 {
		goto A
	}
	ks = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ks)+64))
	if gT != 0 {
		goto bJ
	}
	kt = m.Env.PyObject_Call(m, f, aI, int32(0))
	a = m.M
	w = kt
af:
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gV {
		goto ag
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gW
	if gW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	gX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gX {
		goto ah
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gY
	if gY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ah:
	if w == 0 {
		goto A
	}
	kA = m.G12
	if w == kA {
		goto ai
	}
	kB = m.G11
	if w == kB {
		goto ai
	}
	kC = m.G5
	if w != kC {
		goto bK
	}
ai:
	kD = m.G12
	cO = base.B2i32(w == kD)
bL:
	gZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gZ {
		goto aj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g0
	if g0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if cO < 0 {
		goto A
	}
	if cO != 0 {
		goto bM
	}
	kF = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn994(m, kF, aF, aG, aH)
	a = m.M
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
A:
	g1 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = bn
	if bU == 0 {
		goto B
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g2 {
		goto B
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = g3
	if g3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
B:
	if C == 0 {
		goto C
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g4 {
		goto C
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g5
	if g5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if B == 0 {
		x = t
		y = u
		z = v
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g6 {
		x = t
		y = u
		z = v
		goto b
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g7
	if g7 == 0 {
		hv = B
		hw = t
		hx = u
		hy = v
		goto ak
	}
	x = t
	y = u
	z = v
	goto b
bj:
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h9 = m.G21
	if h8 == h9 {
		goto bN
	}
	c6 = b + 60
	aR = A
	as = 0
	c7 = -2147483648
bO:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	r = Fn965(m, aR, c6, c7, b6)
	a = m.M
	if as == b6 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto D
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	da = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	if r != 0 {
		goto br
	}
	dc = b7
	goto bk
bN:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c2 + 1
bP:
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	c6 = b + 56
	aR = bi
	as = b5
	c7 = 1
	goto bO
ak:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	x = hw
	y = hx
	z = hy
	goto b
f:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		aM = hs
		aN = ap
		aO = aq
		aP = ar
		goto l
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	aM = hu
	aN = ap
	aO = aq
	aP = ar
	goto l
ao:
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
	ap = hp
	aq = hq
	ar = hr
	goto f
E:
	cN = 0
	t = cN
	u = cN
	v = cN
	ao = cL
	bQ = cM
	goto v
ap:
	cL = 0
	cM = 147
	goto E
g:
	gI = 0
	j = gI
	k = gI
	l = aC
	n = aD
	o = aE
	goto a
aq:
	aC = 0
	aD = s
	aE = 150
	goto g
ar:
	j = c
	k = 0
	l = eO
	n = d
	o = eP
	goto a
as:
	gH = 0
	j = c
	k = gH
	l = gH
	n = d
	o = 161
	goto a
j:
	gB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gB {
		goto at
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gC
	if gC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	if an == 0 {
		goto F
	}
	gD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gD {
		goto F
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gE
	if gE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if am == 0 {
		goto G
	}
	gF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gF {
		goto G
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gG
	if gG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	j = bL
	k = bM
	l = bN
	n = bO
	o = bP
	goto a
au:
	eu = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[24])))
	co = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[30])))
	iV = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, co, iV)
	a = m.M
	if aZ == 0 {
		goto bR
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ev {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ev + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	I = aZ
bT:
	iZ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[31])))
	i0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if ez == 0 {
		goto bU
	}
	i1 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, q, ey)
	a = m.M
	ay = i1
bV:
	eA = 155
	if ay != 0 {
		goto bW
	}
	aC = 0
	aD = d
	aE = eA
	goto g
av:
	iM = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[32])))
	iN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if d9 == 0 {
		goto bX
	}
	iO = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, V, d8)
	a = m.M
	G = iO
bY:
	if G == 0 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ea {
		goto aw
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eb
	if eb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	iQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iR = m.G21
	if iQ == iR {
		goto bZ
	}
	W = 0
	aw = G
	eg = -2147483647
	eh = bl
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ei = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iS
	aY = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	if aY != 0 {
		goto b1
	}
	cm = W
	cn = aw
b2:
	ax = 0
	er = 150
	if cm != 0 {
		aA = cm
		bz = ax
		bA = ax
		bB = cn
		bC = s
		bD = er
		bE = ax
		goto u
	}
	bF = ax
	bG = ax
	bH = ax
	bI = cn
	bJ = s
	bK = er
	goto ae
h:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		x = d5
		y = d5
		z = b7
		goto b
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	av = 0
	if d7 != 0 {
		x = av
		y = av
		z = av
		goto b
	}
	hv = r
	hw = av
	hx = av
	hy = av
	goto ak
bs:
	iK = m.G4
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	m.Env.PyErr_SetObject(m, iL, df)
	a = m.M
	goto h
bt:
	di = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, Q, r, de)
	a = m.M
	if di == 0 {
		goto h
	}
	f = di
	goto Y
t:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto h
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
bu:
	iI = m.G4
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetObject(m, iJ, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto t
bv:
	bj = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, R, r, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	if bj == 0 {
		goto t
	}
	id = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	do = id
	S = bj
	goto bx
by:
	bk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dp {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dp + 1
b3:
	dq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dq + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dr {
		goto ax
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ds
	if ds != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ax:
	at = b8
	aS = bk
	dt = b + 56
	du = 1
	goto bz
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
b5:
	cc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dG {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dG + 1
b6:
	ii = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	B = ii
	bn = T
	C = cc
	goto bD
bE:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto b7
	}
	il = m.G15
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dJ, im)
	a = m.M
	if in == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dK = Fn972(m, cd)
	a = m.M
	if dK == 0 {
		goto ap
	}
	E = dK
	goto ac
bF:
	ir = m.Env.PyObject_GetAttr(m, E, dL)
	a = m.M
	U = ir
	goto bG
bH:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	dP = 147
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[35])))
	F = m.Env.PyObject_RichCompare(m, U, it, int32(5))
	a = m.M
	if F == 0 {
		cL = 0
		cM = dP
		goto E
	}
	iu = m.G12
	if F == iu {
		goto az
	}
	iv = m.G11
	if F == iv {
		goto az
	}
	iw = m.G5
	if F != iw {
		goto b8
	}
az:
	ix = m.G12
	ce = base.B2i32(F == ix)
b9:
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	aV = 0
	if ce < aV {
		t = aV
		u = aV
		v = aV
		ao = aV
		bQ = dP
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	if ce == cf {
		d = cf
		goto au
	}
	dU = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	cg = 0
	dV = 148
	iA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[37])))
	au = Fn957(m, iA, b+56, 1)
	a = m.M
	if au == cg {
		cL = cg
		cM = dV
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	bp = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[36])))
	s = Fn958(m, au, iC)
	a = m.M
	if s == bp {
		t = bp
		u = bp
		v = bp
		ao = cg
		bQ = dV
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
	if aW == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto aC
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	dZ = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[24])))
	ch = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[25])))
	iE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, iD, ch, iE)
	a = m.M
	if aX == dY {
		goto ca
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d0 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	V = aX
	goto av
b8:
	iy = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ce = iy
	goto b9
ca:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aD
	}
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, d1, iG)
	a = m.M
	if iH != 0 {
		goto cc
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d2
	aC = d2
	aD = s
	aE = 150
	goto g
aD:
	ci = Fn972(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	if ci != 0 {
		V = ci
		goto av
	}
	goto aq
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bX:
	iP = m.Env.PyObject_GetAttr(m, V, d8)
	a = m.M
	G = iP
	goto bY
bZ:
	cj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ec {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ec + 1
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ed {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ed + 1
ce:
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto aE
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ef
	if ef != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	W = ck
	aw = cj
	eg = 2
	eh = b + 56
	goto b0
cf:
	es = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < es {
		goto aF
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = et
	if et != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d = s
	goto au
b1:
	ej = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ej {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej + 1
cg:
	iT = m.Env.PyObject_Vectorcall(m, aw, eh, eg, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iT
	if W == 0 {
		goto I
	}
	ek = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ek {
		goto I
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = el
	if el != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	em = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aG:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto aH
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bq != 0 {
		goto cf
	}
	cm = 0
	cn = eo
	goto b2
bR:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto aI
	}
	iW = m.G15
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, ew, iX)
	a = m.M
	if iY != 0 {
		goto ch
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	aC = ex
	aD = d
	aE = 155
	goto g
aI:
	cp = Fn972(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp
	if cp != 0 {
		I = cp
		goto bT
	}
	aC = 0
	aD = d
	aE = 155
	goto g
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
bU:
	i2 = m.Env.PyObject_GetAttr(m, q, ey)
	a = m.M
	ay = i2
	goto bV
bW:
	i3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i4 = m.G21
	if i3 == i4 {
		goto ci
	}
	br = -2147483647
	J = 0
	X = I
	bs = bl
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	eF = 0
	c = Fn965(m, X, bs, br, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if J == eF {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eI {
		goto aJ
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	if eJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aK
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	if c == cs {
		aC = cs
		aD = d
		aE = eA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = m.G9
	i6 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[38])))
	if eM == i5 {
		goto cj
	}
	i7 = m.G32
	if eM != i7 {
		goto ck
	}
cj:
	i8 = Fn1082(m, c, eN)
	a = m.M
	bt = i8
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	eO = 0
	eP = 157
	if bt == eO {
		goto ar
	}
	h = m.Env.PyList_New(m, int32(1))
	a = m.M
	if h == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	ja = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ja))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jb = m.G9
	jc = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[39])))
	if eQ == jb {
		goto cm
	}
	jd = m.G32
	if eQ != jd {
		goto cn
	}
cm:
	je = Fn1082(m, c, eR)
	a = m.M
	Y = je
co:
	if Y != 0 {
		goto cp
	}
	eS = 0
	j = c
	k = eS
	l = eS
	n = d
	o = 158
	goto a
ci:
	az = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eB {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eB + 1
cq:
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eC + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	cq = 2
	cr = b + 56
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		br = cq
		J = a0
		X = az
		bs = cr
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		br = cq
		J = a0
		X = az
		bs = cr
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	br = cq
	J = a0
	X = az
	bs = cr
	goto J
ck:
	i9 = m.Env.PyObject_GetItem(m, c, eN)
	a = m.M
	bt = i9
	goto cl
cn:
	jf = m.Env.PyObject_GetItem(m, c, eR)
	a = m.M
	Y = jf
	goto co
cp:
	a1 = 0
	jg = m.Env.PyList_Extend(m, h, Y)
	a = m.M
	if !(a1 <= jg) {
		ag = Y
		ah = c
		ai = a1
		aj = 0
		ak = d
		al = 158
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto aL
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	eV = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[24])))
	ct = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[40])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jh, ct, ji)
	a = m.M
	if a2 == 0 {
		goto cs
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eW {
		i = a2
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW + 1
	i = a2
aM:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jm = m.G9
	jn = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[41])))
	if eZ == jm {
		goto ct
	}
	jo = m.G32
	if eZ != jo {
		goto cu
	}
ct:
	jp = Fn1082(m, c, e0)
	a = m.M
	g = jp
cv:
	a3 = 161
	if g == 0 {
		goto L
	}
	jr = m.G1
	e1 = m.G5
	js = m.G10
	if g != e1 {
		goto cw
	}
	fh = jr + 55662
	fi = e1
	fj = js
cx:
	jH = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, jH, fh)
	a = m.M
	ag = i
	ah = c
	ai = a1
	aj = fi
	ak = d
	al = a3
	goto e
cs:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cy
	}
	jj = m.G15
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, eX, jk)
	a = m.M
	if jl == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eY = Fn972(m, ct)
	a = m.M
	if eY == 0 {
		goto as
	}
	i = eY
	goto aM
cu:
	jq = m.Env.PyObject_GetItem(m, c, e0)
	a = m.M
	g = jq
	goto cv
L:
	ag = i
	ah = c
	ai = a1
	aj = 0
	ak = d
	al = a3
	goto e
aN:
	e = m.Env.PyList_AsTuple(m, h)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fk {
		goto aO
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	if fl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e != 0 {
		goto cz
	}
	fm = 0
	j = c
	k = fm
	l = fm
	n = d
	o = eP
	goto a
cw:
	jt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ju = m.G9
	if jt != ju {
		goto cA
	}
	jv = *(*int32)(unsafe.Add(a, uint32(g)))
	if jv != 1 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	H = g
k:
	jx = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[42])))
	jy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jy)+64))
	if e7 == 0 {
		goto cC
	}
	jz = m.G1
	jA = m.Env.Py_EnterRecursiveCall(m, jz+12646)
	a = m.M
	if jA != 0 {
		goto L
	}
	e8 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, i, e6, H)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e8 != 0 {
		Z = e8
		goto aP
	}
	jB = m.G1
	cw = 0
	jC = m.G14
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == cw {
		goto cD
	}
	ag = i
	ah = c
	ai = 0
	aj = cw
	ak = d
	al = a3
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	jw = m.G9
	cv = Fn965(m, jw, b+60, -2147483647, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if cv != 0 {
		goto cE
	}
	aA = i
	bz = c
	bA = 0
	bB = g
	bC = d
	bD = a3
	bE = cu
	goto u
cB:
	a4 = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	if a4 == 0 {
		ag = i
		ah = c
		ai = a1
		aj = g
		ak = d
		al = a3
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(e2 <= 1073741823) {
		H = a4
		goto k
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		H = a4
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = a4
	goto k
cE:
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e4 {
		goto aQ
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e5
	if e5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	H = cv
	goto k
cD:
	fh = jB + 45831
	fi = cw
	fj = jC
	goto cx
aP:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto aR
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto aS
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jE <= cx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx + 1
	jF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(jF+cx<<2))) = Z
	goto aN
cC:
	e9 = m.Env.PyObject_Call(m, i, e6, H)
	a = m.M
	if e9 == 0 {
		goto L
	}
	Z = e9
	goto aP
cF:
	jG = m.Env.PyList_Append(m, h, Z)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fe {
		goto aT
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ff
	if ff != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aT:
	fg = 0
	if fg <= jG {
		goto aN
	}
	j = c
	k = fg
	l = Z
	n = d
	o = 161
	goto a
cz:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[24])))
	cy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[43])))
	jJ = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, jI, cy, jJ)
	a = m.M
	if bu == fn {
		goto cG
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
cI:
	ft = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[24])))
	cz = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[44])))
	jO = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cz, jO)
	a = m.M
	if a5 == 0 {
		goto cJ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fu {
		p = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fu + 1
	p = a5
aU:
	fx = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[24])))
	cA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[45])))
	jT = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jS, cA, jT)
	a = m.M
	if a6 == 0 {
		goto cK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fy {
		K = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fy + 1
	K = a6
aV:
	fB = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[24])))
	cB = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[46])))
	jY = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cB, jY)
	a = m.M
	if a7 == 0 {
		goto cL
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fC {
		D = a7
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC + 1
	D = a7
aW:
	fF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+52))
	fH = *(*int32)(unsafe.Add(a, uint32(fF)+56))
	if fH == 0 {
		goto aX
	}
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	if fI == 0 {
		goto aX
	}
	j2 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, D, e)
	a = m.M
	a8 = j2
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	if a8 != 0 {
		goto cM
	}
	am = D
	bL = c
	bM = e
	aB = p
	bN = 0
	bO = d
	bP = 164
	an = K
	goto j
cG:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aZ
	}
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, fq, jL)
	a = m.M
	if jM != 0 {
		goto cN
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fr
	j = c
	k = e
	l = fr
	n = d
	o = 163
	goto a
aZ:
	fs = Fn972(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fs
	if fs != 0 {
		goto cI
	}
	j = c
	k = e
	l = 0
	n = d
	o = 163
	goto a
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
a0:
	j = c
	k = e
	l = 0
	n = d
	o = 164
	goto a
cJ:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cO
	}
	jP = m.G15
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fv, jQ)
	a = m.M
	if jR == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	fw = Fn972(m, cz)
	a = m.M
	if fw == 0 {
		goto a0
	}
	p = fw
	goto aU
a1:
	cK = 0
	am = cK
	bL = c
	bM = e
	aB = p
	bN = cK
	bO = d
	bP = 164
	an = cK
	goto j
cK:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cP
	}
	jU = m.G15
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, fz, jV)
	a = m.M
	if jW == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	fA = Fn972(m, cA)
	a = m.M
	if fA == 0 {
		goto a1
	}
	K = fA
	goto aV
a2:
	gx = 0
	am = gx
	bL = c
	bM = e
	aB = p
	bN = gx
	bO = d
	bP = 164
	an = K
	goto j
cL:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cQ
	}
	jZ = m.G15
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, fD, j0)
	a = m.M
	if j1 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	fE = Fn972(m, cB)
	a = m.M
	if fE == 0 {
		goto a2
	}
	D = fE
	goto aW
aX:
	if fG == 0 {
		goto cR
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	if j3 != 0 {
		j4 = Fn977(m, D, e)
		a = m.M
		a8 = j4
		goto aY
	}
cR:
	j5 = Fn978(m, D, e)
	a = m.M
	a8 = j5
	goto aY
cM:
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	j6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j7 = m.G21
	if j6 == j7 {
		goto cS
	}
	bv = -2147483646
	L = 0
	aa = p
	bw = bl
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	fP = 0
	ab = Fn965(m, aa, bw, bv, fP)
	a = m.M
	if L == fP {
		goto N
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fQ {
		goto N
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fR
	if fR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto a4
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fU {
		goto a5
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = fV
	if fV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a5:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	if ab != 0 {
		goto cT
	}
	j = c
	k = e
	l = fW
	n = d
	o = 164
	goto a
cS:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fL + 1
cU:
	fM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fM {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM + 1
cV:
	cC = 3
	cD = b + 56
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		bv = cC
		L = ba
		aa = a9
		bw = cD
		goto M
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		bv = cC
		L = ba
		aa = a9
		bw = cD
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bv = cC
	L = ba
	aa = a9
	bw = cD
	goto M
cT:
	j8 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[47])))
	j9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if f0 == 0 {
		goto cW
	}
	ka = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, q, fZ)
	a = m.M
	ac = ka
cX:
	if ac != 0 {
		goto cY
	}
	ag = ab
	ah = c
	ai = e
	aj = 0
	ak = d
	al = 165
	goto e
cW:
	kb = m.Env.PyObject_GetAttr(m, q, fZ)
	a = m.M
	ac = kb
	goto cX
cY:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kd = m.G21
	if kc == kd {
		goto cZ
	}
	by = 0
	f5 = bl
	f6 = -2147483647
	bb = ad
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	ke = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	if N == 0 {
		cH = ab
		cI = by
		cJ = ac
		goto c1
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f7 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f7 + 1
c2:
	ae = m.Env.PyObject_Vectorcall(m, bb, f5, f6, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn946(m, by)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f8 {
		goto a7
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f9
	if f9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	ga = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ga {
		goto a8
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gb
	if gb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a8:
	gc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gc {
		goto a9
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gd
	if gd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a9:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gf {
		goto ba
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gg
	if gg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ba:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	if ae != 0 {
		goto c3
	}
	cH = cG
	cI = cG
	cJ = ge
c1:
	gh = 163
	if cH != 0 {
		aA = cH
		bz = c
		bA = e
		bB = cI
		bC = d
		bD = gh
		bE = cJ
		goto u
	}
	bF = c
	bG = cJ
	bH = e
	bI = cI
	bJ = d
	bK = gh
	goto ae
cZ:
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f1 + 1
c4:
	f2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f2 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = f2 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f3 {
		goto bb
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f4
	if f4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bb:
	by = cF
	f5 = b + 56
	f6 = 2
	bb = bx
	goto c0
c3:
	kf = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[49])))
	kg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kg)+76))
	if gj == 0 {
		goto c6
	}
	kh = m.T0[gj].(func(*base.Module, int32, int32, int32) int32)(m, q, gi, ae)
	a = m.M
	gk = kh
c7:
	gl = 0
	if gl <= gk {
		goto c8
	}
	j = c
	k = e
	l = gl
	n = d
	o = 163
	goto a
c6:
	ki = m.Env.PyObject_SetAttr(m, q, gi, ae)
	a = m.M
	gk = ki
	goto c7
c8:
	gm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gm {
		goto bc
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gn
	if gn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bc:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gp
	Fn946(m, C)
	a = m.M
	Fn946(m, bn)
	a = m.M
	Fn946(m, B)
	a = m.M
	kj = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[50])))
	kk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(kk)+64))
	if gr != 0 {
		goto c9
	}
	kl = m.Env.PyObject_Call(m, f, gq, int32(0))
	a = m.M
	af = kl
O:
	gt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gt {
		goto bd
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gu
	if gu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	if af != 0 {
		goto da
	}
	x = c
	y = e
	z = d
	goto b
c9:
	km = m.G1
	kn = m.Env.Py_EnterRecursiveCall(m, km+12646)
	a = m.M
	if kn != 0 {
		af = gp
		goto O
	}
	gs = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, f, gq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gs != 0 {
		af = gs
		goto O
	}
	ko = m.Env.PyErr_Occurred(m)
	a = m.M
	if ko != 0 {
		goto db
	}
	kp = m.G1
	kq = m.G14
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	m.Env.PyErr_SetString(m, kr, kp+45831)
	a = m.M
db:
	af = 0
	goto O
da:
	gv = *(*int32)(unsafe.Add(a, uint32(af)))
	if !(gv <= 1073741823) {
		ap = c
		aq = e
		ar = d
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gw
	if gw != 0 {
		ap = c
		aq = e
		ar = d
		goto f
	}
	ho = af
	hp = c
	hq = e
	hr = d
	goto ao
bI:
	gA = 0
	am = gA
	bL = bF
	bM = bH
	aB = bG
	bN = bI
	bO = bJ
	bP = bK
	an = gA
	goto j
bM:
	if aF == 0 {
		goto P
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g8 {
		goto P
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g9
	if g9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ha
	if aG == ha {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hb {
		goto Q
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hc
	if hc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Q:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hd
	if aH == hd {
		goto R
	}
	he = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < he {
		goto R
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hf
	if hf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	hg = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bn
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hh
	if bV == hh {
		goto S
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hi {
		goto S
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hj
	if hj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	if C == 0 {
		goto T
	}
	hk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hk {
		goto T
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hl
	if hl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if B == 0 {
		ap = t
		aq = u
		ar = v
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hm {
		ap = t
		aq = u
		ar = v
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hn
	if hn != 0 {
		ap = t
		aq = u
		ar = v
		goto f
	}
	ho = B
	hp = t
	hq = u
	hr = v
	goto ao
bJ:
	ku = m.G1
	kv = m.Env.Py_EnterRecursiveCall(m, ku+12646)
	a = m.M
	if kv != 0 {
		goto be
	}
	gU = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, f, aI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gU != 0 {
		w = gU
		goto af
	}
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw != 0 {
		goto be
	}
	kx = m.G1
	ky = m.G14
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+45831)
	a = m.M
be:
	w = 0
	goto af
bK:
	kE = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cO = kE
	goto bL
}
func Fn1302(m *base.Module, l0 int32) int32 {
	a := m.M
	var gV, b, gW, cc, gX, gY, gZ, cd, ce, a3, bt, cf, cg, ch, ci, cj int32
	var ck, bu, g0, g1, g2, g3, bv, cl, bw, cm, g4, cn, bx, g5, co, g6 int32
	var cp, cq, cr, cs, ct, cu, cv, by, r, aC, cw, cx, bz, g7, g8, af int32
	var a4, L, g9, ha, cy, cz, hb, cA, cB, bA, aD, hc, hd, bB, a5, bC int32
	var bD, a6, a7, bE, a8, bF, bG, he, hf, cC, cD, a9, hg, ba, cE, cF int32
	var hh, cG, cH, hi, aE, cI, hj, cJ, hk, cK, hl, cL, hm, cM, cN, cO int32
	var bH, cP, hn, ho, hp, cQ, cR, hq, cS, hr, cT, aF, cU, cV, cW, cX int32
	var hs, ht, bI, hu, hv, hw, cY, cZ, c0, c1, c2, c3, c4, hx, hy, hz int32
	var bJ, hA, c5, c6, c7, bK, c8, c9, bL, da, db, dc, dd, hB, hC, hD int32
	var bM, hE, hF, hG, hH, bN, hI, hJ, de, hK, hL, E, bO, hM, hN, hO int32
	var hP, hQ, hR, df, hS, dg, hT, N, dh, hU, di, ag, dj, hV, hW, hX int32
	var dk, dl, dm, dn, do, dp, hY, A, dq, dr, bb, ds, ah, dt, hZ, h0 int32
	var h1, du, dv, ai, dw, h2, h3, h4, dx, dy, dz, dA, dB, h5, dC, h6 int32
	var O, dD, h7, dE, aj, dF, h8, h9, ia, dG, dH, dI, dJ, dK, ib, dL int32
	var ic, P, dM, id, dN, ak, dO, ie, ig, ih, dP, dQ, dR, dS, dT, ii int32
	var aG, ij, Q, dU, ik, dV, al, dW, il, im, in, dX, dY, dZ, d0, bc int32
	var io, ip, am, d1, iq, ir, is, d2, d3, bP, it, iu, s, bQ, d4, d5 int32
	var an, d6, ao, d7, iv, iw, ix, d8, d9, ap, ea, iy, iz, iA, eb, ec int32
	var aq, ed, iB, iC, iD, ee, ef, eg, eh, bR, iE, iF, iG, B, ei, ej int32
	var bd, ek, ar, el, iH, iI, iJ, em, en, as, eo, iK, iL, iM, ep, eq int32
	var er, es, et, iN, eu, iO, R, ev, iP, ew, at, ex, iQ, iR, iS, ey int32
	var ez, eA, eB, eC, iT, eD, iU, S, eE, iV, eF, au, eG, iW, iX, iY int32
	var eH, eI, eJ, eK, eL, iZ, j, i0, T, eM, i1, eN, av, eO, i2, i3 int32
	var i4, eP, eQ, eR, eS, eT, i5, i6, aH, i7, i8, aw, eU, eV, bS, eW int32
	var i9, ja, jb, eX, eY, bT, jc, jd, je, U, eZ, e0, jf, jg, V, jh int32
	var e1, e2, ji, jj, jk, e3, e4, e5, e6, e7, e8, jl, jm, aI, jn, jo int32
	var ax, e9, fa, fb, fc, jp, jq, jr, fd, fe, js, jt, F, be, v, ff int32
	var fg, fh, ju, jv, jw, bU, fi, jx, jy, jz, aJ, jA, jB, jC, jD, W int32
	var jE, aK, ay, fj, fk, fl, fm, fn, fo, jF, jG, jH, fp, fq, jI, jJ int32
	var C, t, fr, bf, fs, jK, jL, jM, ft, fu, jN, jO, jP, bV, fv, jQ int32
	var jR, jS, aL, jT, jU, jV, jW, X, jX, aM, az, fw, fx, fy, fz, fA int32
	var fB, jY, jZ, j0, fC, fD, fE, fF, j1, j2, e, K, fG, fH, j3, j4 int32
	var j5, j6, j7, j8, fI, j9, ka, fJ, fK, fL, fM, kb, kc, kd, fN, ke int32
	var kf, kg, kh, fO, bW, bX, G, fP, fQ, ki, kj, kk, fR, fS, kl, km int32
	var kn, bY, aN, ko, kp, kq, kr, H, ks, aO, kt, ku, kv, fT, kw, kx int32
	var fU, fV, fW, fX, bg, I, fY, fZ, ky, kz, kA, bZ, aP, kB, kC, kD int32
	var kE, J, kF, aQ, kG, kH, kI, f0, kJ, kK, f1, f2, f3, f4, f5, kL int32
	var kM, Y, kN, f6, f7, kO, kP, kQ, f8, f9, ga, gb, kR, kS, D, u int32
	var gc, bh, gd, kT, kU, kV, ge, gf, kW, kX, kY, b0, gg, kZ, k0, k1 int32
	var aR, k2, k3, k4, k5, Z, k6, aS, aA, gh, gi, gj, gk, gl, gm, k7 int32
	var k8, k9, gn, gp, aB, gq, gr, la, lb, lc, gs, gt, b1, gu, gv, b2 int32
	var b3, b4, k, l, n, o, gw, p, q, gx, f, g, h, i, gy, bi int32
	var aT, bj, bk, bl, bm, gz, gA, aa, ab, ac, ad, ae, gB, gC, aU, aV int32
	var aW, aX, w, x, y, z, gD, gE, aY, aZ, a0, bn, bo, bp, gF, gG int32
	var a1, a2, bq, br, b5, gH, gI, gJ, b6, b7, gK, gL, ld, le, lf, b8 int32
	var b9, gM, gN, gO, gP, c, d, lg, gQ, lh, li, ca, gR, bs, lj, gS int32
	var gT, lk, ll, lm, ln, lo, lp, gU, cb int32
	var lq, lr int64
	_, _, _, _, _, _, _, _ = g4, jh, jE, jX, ks, kF, kN, k6
	gV = m.G0
	b = gV - 256
	m.G0 = b
	gW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[51])))
	if cc == 0 {
		goto aA
	}
	if cc != l0 {
		goto aB
	}
	cb = 0
v:
	m.G0 = b + 256
	return cb
aA:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
aC:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[51]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[52]))) = a3
	bt = 0
	if a3 != 0 {
		goto aD
	}
	c = 1
	d = bt
a:
	lg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[51])))
	if gQ == 0 {
		goto aE
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[52])))
	if d^1|base.B2i32(li == 0) != 0 {
		bs = gQ
		goto aF
	}
	ca = m.G1
	Fn1317(m, ca+5184, c, ca+873)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[51])))
	if gR == 0 {
		goto g
	}
	bs = gR
aF:
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[51]))) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gS {
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gT
	if gT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
g:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[51])))
	if lp != 0 {
		goto aG
	}
	gU = -1
aH:
	cb = gU
	goto v
aB:
	gX = m.G1
	gY = m.G6
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+87090)
	a = m.M
	cb = -1
	goto v
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cf + 1
aI:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[53]))) = ch
	if ch == 0 {
		c = 1
		d = bt
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[54]))) = cj
	if cj == 0 {
		c = 1
		d = bt
		goto a
	}
	ck = 0
	bu = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[51])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[53])))
	g2 = m.Env.PyObject_SetAttrString(m, g0, bu+76223, g1)
	a = m.M
	if !(ck <= g2) {
		c = 1
		d = ck
		goto a
	}
	g3 = m.G7
	bv = *(*int32)(unsafe.Add(a, uint32(g3)))
	if bv&-65536 == 51314688 {
		goto aJ
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bv) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bv)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw + 5189
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bw + 49329
	cm = b + 48
	g4 = m.Env.PyOS_snprintf(m, cm, int32(200), bw+66380, b+cl)
	a = m.M
	cn = 1
	bx = 0
	g5 = m.Env.PyErr_WarnEx(m, bx, cm, cn)
	a = m.M
	if g5 < bx {
		c = cn
		d = bx
		goto a
	}
aJ:
	co = 0
	g6 = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[55]))) = cp
	if cp == 0 {
		c = 1
		d = co
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+95378, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[56]))) = cs
	if cs == 0 {
		c = 1
		d = cq
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+95378, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[57]))) = cv
	if cv == 0 {
		c = 1
		d = ct
		goto a
	}
	by = 0
	r = m.Env.PyBytes_FromStringAndSize(m, by, int32(1389))
	a = m.M
	if r == by {
		c = 1
		d = by
		goto a
	}
	aC = r + 16
	cw = 0
	cx = cw
	bz = cw
aK:
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+128464+bz))))
	af = cx
	a4 = g8 | 65280
	L = bz + 1
aL:
	if a4&1 == 0 {
		goto aM
	}
	g9 = m.G1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9+128464+L))))
	*(*uint8)(unsafe.Add(a, uint32(aC+af))) = uint8(ha)
	cy = 1
	a6 = af + cy
	a7 = L + cy
aN:
	if 1389 <= uint32(a6) {
		goto aO
	}
	if a4&512 == 0 {
		cx = a6
		bz = a7
		goto aK
	}
	af = a6
	a4 = int32(uint32(a4) >> 1)
	L = a7
	goto aL
aO:
	if a7 != 940 {
		goto aP
	}
	bE = 0
	a8 = bE
	bF = bE
	bG = bE
aQ:
	he = m.G1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+128064+a8))))
	cC = hf & 63
	cD = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aC+bF, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	if a9 == cD {
		ba = a9
		goto w
	}
	if uint32(bG) < 11 {
		ba = a9
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = hg
w:
	if ba != 0 {
		goto aR
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	c = 1
	d = 0
	goto a
aM:
	cz = L + 2
	hb = m.G1
	cA = hb + 128464 + L
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bA = cB & 255
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aS
	}
	bB = cz
	a5 = aD
	bC = bA
y:
	bD = a5 + 3
	if bD == 0 {
		goto aT
	}
	base.MemoryCopy(m, aC+af, aC+(af-(bC+a5))+-3, bD)
aT:
	a6 = bD + af
	a7 = bB
	goto aN
aS:
	if !(base.I32_extend8_s(aD) < 0) {
		bB = cz
		a5 = aD & 31
		bC = aD<<2&384 + bA
		goto y
	}
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+128464+L+2))))
	bB = L + 3
	a5 = hd
	bC = aD<<7&16256 + bA
	goto y
z:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = gO
	d = gP
	goto a
aP:
	ld = m.G1
	le = m.G6
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	m.Env.PyErr_SetString(m, lf, ld+64509)
	a = m.M
	b8 = 1
	b9 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gM {
		c = b8
		d = b9
		goto a
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gN
	if gN != 0 {
		c = b8
		d = b9
		goto a
	}
	gO = b8
	gP = b9
	goto z
aU:
	hi = m.G1
	aE = aC + cG
	cI = m.Env.PyBytes_FromStringAndSize(m, aE, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[58]))) = cI
	if cI == 0 {
		goto h
	}
	hj = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, aE+8, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[59]))) = cJ
	if cJ == 0 {
		goto h
	}
	hk = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, aE+18, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[60]))) = cK
	if cK == 0 {
		goto h
	}
	hl = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, aE+28, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[61]))) = cL
	if cL == 0 {
		goto h
	}
	hm = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, aE+117, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[62]))) = cM
	if cM == 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cN {
		goto A
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	if cO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = 140
aV:
	cP = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn+822756+bH)))
	hp = m.Env.PyObject_Hash(m, ho)
	a = m.M
	if hp == -1 {
		goto aW
	}
	cQ = bH + 4
	if cQ == 556 {
		goto aX
	}
	bH = cQ
	goto aV
aR:
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(hh+822756+a8+140))) = ba
	cG = bF + cC
	cH = bG + 1
	if cH != 99 {
		a8 = a8 + 4
		bF = cG
		bG = cH
		goto aQ
	}
	goto aU
h:
	b6 = 1
	b7 = 0
	gK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gK {
		c = b6
		d = b7
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gL
	if gL == 0 {
		gO = b6
		gP = b7
		goto z
	}
	c = b6
	d = b7
	goto a
aX:
	cR = 1
	hq = m.G1
	cS = m.Env.PyLong_FromLong(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[63]))) = cS
	if cS == 0 {
		c = cR
		d = cP
		goto a
	}
	hr = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hr
	cT = 1
	aF = m.Env.PyTuple_Pack(m, cT, b)
	a = m.M
	if aF == 0 {
		goto aY
	}
	cU = m.G1
	cV = Fn1303(m, 0, cU+649152, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[64]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		bI = cV
		goto aZ
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cX
	if cX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a0:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[64])))
	bI = ht
aZ:
	if bI != 0 {
		cY = bI
		goto B
	}
aY:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto a1
	}
	c = 1
	d = cT
	goto a
aW:
	c = 1
	d = cP
	goto a
B:
	cZ = m.G1
	c0 = 0
	c1 = Fn1303(m, cY, cZ+649240, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[65]))) = c1
	if c1 == c0 {
		goto a2
	}
	c2 = m.G1
	c3 = 0
	c4 = Fn1303(m, c3, c2+649260, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[66]))) = c4
	if c4 != 0 {
		goto a3
	}
a2:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx != 0 {
		goto c
	}
a3:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto c
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto c
	}
	bJ = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[64])))
	c5 = 0
	c6 = Fn1303(m, hA, bJ+649824, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[67]))) = c6
	if c6 == c5 {
		goto m
	}
	c7 = m.G1
	bK = 0
	c8 = Fn1303(m, bK, c7+649844, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[68]))) = c8
	if c8 == bK {
		goto m
	}
	c9 = m.G1
	bL = 0
	da = Fn1303(m, bL, c9+649864, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[69]))) = da
	if da == bL {
		goto m
	}
	db = m.G1
	dc = 0
	dd = Fn1303(m, dc, db+649884, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[70]))) = dd
	if dd != 0 {
		goto a4
	}
m:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		goto c
	}
a4:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[71])))
	if hD == 0 {
		goto a5
	}
	bM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[51])))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[72])))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[73])))
	hH = m.Env.PyObject_SetAttr(m, hE, hF, hG)
	a = m.M
	if hH < 0 {
		goto c
	}
a5:
	bN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bN == 0 {
		goto c
	}
	hI = m.G1
	hJ = m.Env.PyDict_GetItemString(m, bN, hI+5189)
	a = m.M
	if hJ != 0 {
		goto a6
	}
	de = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[51])))
	hL = m.Env.PyDict_SetItemString(m, bN, de+5189, hK)
	a = m.M
	if hL < 0 {
		goto c
	}
a6:
	E = m.G1
	bO = m.G9
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[75]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77]))) = E + 823280
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))) = E + 823212
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79]))) = E + 823180
	hM = Fn1304(m)
	a = m.M
	if hM < 0 {
		goto c
	}
	hN = Fn1305(m)
	a = m.M
	if hN < 0 {
		goto c
	}
	hO = Fn1306(m)
	a = m.M
	if hO < 0 {
		goto c
	}
	hP = Fn1307(m)
	a = m.M
	if hP < 0 {
		goto c
	}
	hQ = Fn1308(m)
	a = m.M
	if hQ < 0 {
		goto c
	}
	hR = Fn1309(m)
	a = m.M
	if hR < 0 {
		goto c
	}
	df = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	dg = 1
	hT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[81])))
	N = Fn1310(m, hT, b+48, dg)
	a = m.M
	if N != 0 {
		goto a7
	}
	c = 1
	d = dg
	goto a
a1:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[64])))
	cY = hw
	goto B
c:
	gJ = 1
	c = gJ
	d = gJ
	goto a
a7:
	dh = 1
	hU = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[80])))
	ag = Fn1311(m, N, di)
	a = m.M
	if ag == 0 {
		p = dh
		q = N
		goto d
	}
	dj = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[52])))
	hX = m.Env.PyDict_SetItem(m, hW, di, ag)
	a = m.M
	if hX < dj {
		k = dh
		l = N
		n = dj
		o = ag
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	do = m.G1
	lq = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lq
	dp = 2
	hY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[83])))
	A = Fn1310(m, hY, b+48, dp)
	a = m.M
	if A != 0 {
		goto a8
	}
	c = dp
	d = 1
	goto a
E:
	b5 = 1
	gH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gH {
		c = bq
		d = b5
		goto a
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gI
	if gI != 0 {
		c = bq
		d = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	c = bq
	d = b5
	goto a
j:
	if a2 != 0 {
		bq = a1
		br = a2
		goto E
	}
	c = a1
	d = 1
	goto a
F:
	gF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gF {
		a1 = bn
		a2 = bo
		goto j
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gG
	if gG != 0 {
		a1 = bn
		a2 = bo
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	a1 = bn
	a2 = bo
	goto j
k:
	if a0 == 0 {
		a1 = aY
		a2 = aZ
		goto j
	}
	bn = aY
	bo = aZ
	bp = a0
	goto F
f:
	gD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gD {
		aY = w
		aZ = x
		a0 = z
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gE
	if gE != 0 {
		aY = w
		aZ = x
		a0 = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aY = w
	aZ = x
	a0 = z
	goto k
l:
	if aW == 0 {
		aY = aU
		aZ = aV
		a0 = aX
		goto k
	}
	w = aU
	x = aV
	y = aW
	z = aX
	goto f
i:
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gB {
		aU = aa
		aV = ab
		aW = ad
		aX = ae
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gC
	if gC != 0 {
		aU = aa
		aV = ab
		aW = ad
		aX = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aU = aa
	aV = ab
	aW = ad
	aX = ae
	goto l
n:
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gz {
		goto G
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA
	if gA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	if bk == 0 {
		aU = bi
		aV = bj
		aW = bl
		aX = bm
		goto l
	}
	aa = bi
	ab = bj
	ac = bk
	ad = bl
	ae = bm
	goto i
b:
	gy = 0
	bi = f
	aT = g
	bj = h
	bk = gy
	bl = gy
	bm = i
	goto n
d:
	gx = 0
	f = p
	g = q
	h = gx
	i = gx
	goto b
e:
	gw = 0
	bi = k
	aT = l
	bj = n
	bk = o
	bl = gw
	bm = gw
	goto n
a8:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[84])))
	bb = 2
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[82])))
	ah = Fn1311(m, A, ds)
	a = m.M
	if ah == 0 {
		p = bb
		q = A
		goto d
	}
	dt = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[52])))
	h1 = m.Env.PyDict_SetItem(m, h0, ds, ah)
	a = m.M
	if h1 < dt {
		k = bb
		l = A
		n = dt
		o = ah
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	ai = Fn1311(m, A, dr)
	a = m.M
	if ai == 0 {
		p = bb
		q = A
		goto d
	}
	dw = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[52])))
	h4 = m.Env.PyDict_SetItem(m, h3, dr, ai)
	a = m.M
	if h4 < dw {
		k = bb
		l = A
		n = dw
		o = ai
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dy
	if dy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto J
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	dB = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	dC = 1
	h6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[83])))
	O = Fn1310(m, h6, b+48, dC)
	a = m.M
	if O == 0 {
		c = 3
		d = dC
		goto a
	}
	dD = 3
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[85])))
	aj = Fn1311(m, O, dE)
	a = m.M
	if aj == 0 {
		p = dD
		q = O
		goto d
	}
	dF = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[52])))
	ia = m.Env.PyDict_SetItem(m, h9, dE, aj)
	a = m.M
	if ia < dF {
		k = dD
		l = O
		n = dF
		o = aj
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dG {
		goto K
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dH
	if dH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	dI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	dK = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	dL = 1
	ic = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[87])))
	P = Fn1310(m, ic, b+48, dL)
	a = m.M
	if P == 0 {
		c = 4
		d = dL
		goto a
	}
	dM = 4
	id = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[86])))
	ak = Fn1311(m, P, dN)
	a = m.M
	if ak == 0 {
		p = dM
		q = P
		goto d
	}
	dO = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[52])))
	ih = m.Env.PyDict_SetItem(m, ig, dN, ak)
	a = m.M
	if ih < dO {
		k = dM
		l = P
		n = dO
		o = ak
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto M
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto N
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dS
	if dS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	dT = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ii
	aG = 1
	ij = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[89])))
	Q = Fn1310(m, ij, b+48, aG)
	a = m.M
	if Q == 0 {
		c = 5
		d = aG
		goto a
	}
	dU = 5
	ik = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[88])))
	al = Fn1311(m, Q, dV)
	a = m.M
	if al == 0 {
		p = dU
		q = Q
		goto d
	}
	dW = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[52])))
	in = m.Env.PyDict_SetItem(m, im, dV, al)
	a = m.M
	if in < dW {
		k = dU
		l = Q
		n = dW
		o = al
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	bc = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[90])))
	am = Fn1310(m, ip, bc, bc)
	a = m.M
	if am == 0 {
		c = 7
		d = aG
		goto a
	}
	d1 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[52])))
	ir = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[91])))
	is = m.Env.PyDict_SetItem(m, iq, ir, am)
	a = m.M
	if !(0 <= is) {
		f = 7
		g = am
		h = bc
		i = 0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	bP = m.G1
	lr = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lr
	it = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[91])))
	s = Fn1310(m, iu, b+48, 3)
	a = m.M
	if s == 0 {
		c = 8
		d = aG
		goto a
	}
	bQ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[94])))
	an = 8
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[92])))
	ao = Fn1311(m, s, d6)
	a = m.M
	if ao == 0 {
		b2 = an
		b3 = s
		b4 = bc
		goto o
	}
	d7 = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[52])))
	ix = m.Env.PyDict_SetItem(m, iw, d6, ao)
	a = m.M
	if ix < d7 {
		k = an
		l = s
		n = d7
		o = ao
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d8 {
		goto R
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d9
	if d9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	ap = Fn1311(m, s, d5)
	a = m.M
	if ap == 0 {
		p = an
		q = s
		goto d
	}
	ea = 0
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[52])))
	iA = m.Env.PyDict_SetItem(m, iz, d5, ap)
	a = m.M
	if iA < ea {
		k = an
		l = s
		n = ea
		o = ap
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	aq = Fn1311(m, s, d4)
	a = m.M
	if aq == 0 {
		p = an
		q = s
		goto d
	}
	ed = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[52])))
	iD = m.Env.PyDict_SetItem(m, iC, d4, aq)
	a = m.M
	if iD < ed {
		k = an
		l = s
		n = ed
		o = aq
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	bR = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[97])))
	B = Fn1310(m, iG, b+48, 2)
	a = m.M
	if B != 0 {
		goto a9
	}
	c = 9
	d = aG
	goto a
o:
	f = b2
	g = b3
	h = b4
	i = 0
	goto b
a9:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[96])))
	bd = 9
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[95])))
	ar = Fn1311(m, B, ek)
	a = m.M
	if ar == 0 {
		p = bd
		q = B
		goto d
	}
	el = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[52])))
	iJ = m.Env.PyDict_SetItem(m, iI, ek, ar)
	a = m.M
	if iJ < el {
		k = bd
		l = B
		n = el
		o = ar
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < em {
		goto V
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	if en != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	as = Fn1311(m, B, ej)
	a = m.M
	if as == 0 {
		p = bd
		q = B
		goto d
	}
	eo = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[52])))
	iM = m.Env.PyDict_SetItem(m, iL, ej, as)
	a = m.M
	if iM < eo {
		k = bd
		l = B
		n = eo
		o = as
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ep {
		goto W
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	et = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iN
	eu = 1
	iO = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[99])))
	R = Fn1310(m, iO, b+48, eu)
	a = m.M
	if R == 0 {
		c = 10
		d = eu
		goto a
	}
	ev = 10
	iP = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[98])))
	at = Fn1311(m, R, ew)
	a = m.M
	if at == 0 {
		p = ev
		q = R
		goto d
	}
	ex = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[52])))
	iS = m.Env.PyDict_SetItem(m, iR, ew, at)
	a = m.M
	if iS < ex {
		k = ev
		l = R
		n = ex
		o = at
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	eA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eA {
		goto Z
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eB
	if eB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	eC = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	eD = 1
	iU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[99])))
	S = Fn1310(m, iU, b+48, eD)
	a = m.M
	if S == 0 {
		c = 11
		d = eD
		goto a
	}
	eE = 11
	iV = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[100])))
	au = Fn1311(m, S, eF)
	a = m.M
	if au == 0 {
		p = eE
		q = S
		goto d
	}
	eG = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[52])))
	iY = m.Env.PyDict_SetItem(m, iX, eF, au)
	a = m.M
	if iY < eG {
		k = eE
		l = S
		n = eG
		o = au
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	eL = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	j = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[99])))
	T = Fn1310(m, i0, b+48, j)
	a = m.M
	if T == 0 {
		c = 12
		d = j
		goto a
	}
	eM = 12
	i1 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[101])))
	av = Fn1311(m, T, eN)
	a = m.M
	if av == 0 {
		p = eM
		q = T
		goto d
	}
	eO = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[52])))
	i4 = m.Env.PyDict_SetItem(m, i3, eN, av)
	a = m.M
	if i4 < eO {
		k = eM
		l = T
		n = eO
		o = av
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eP {
		goto ac
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eQ
	if eQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto ad
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	eT = 16
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[86])))
	aH = Fn1312(m, i6)
	a = m.M
	if aH == 0 {
		c = eT
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	aw = Fn1313(m, aH, b+52, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto ae
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	if aw == 0 {
		c = eT
		d = j
		goto a
	}
	bS = 0
	eW = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[52])))
	ja = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[102])))
	jb = m.Env.PyDict_SetItem(m, i9, ja, aw)
	a = m.M
	if !(bS <= jb) {
		f = 16
		g = aw
		h = bS
		i = 0
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		goto af
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eY
	if eY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	bT = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[103])))
	jd = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[104])))
	je = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[105])))
	U = Fn1314(m, jc, jd, je)
	a = m.M
	if U == 0 {
		c = 22
		d = j
		goto a
	}
	eZ = 22
	e0 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[103])))
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[55])))
	V = Fn1315(m, jf, jg, U)
	a = m.M
	if V == 0 {
		b2 = eZ
		b3 = U
		b4 = bS
		goto o
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e1 = 0
	e2 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[52])))
	jj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[103])))
	jk = m.Env.PyDict_SetItem(m, ji, jj, V)
	a = m.M
	if !(e1 <= jk) {
		e3 = 0
		bi = eZ
		aT = U
		bj = e1
		bk = e3
		bl = V
		bm = e3
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	e8 = 27
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[95])))
	aI = Fn1312(m, jm)
	a = m.M
	if aI == 0 {
		c = e8
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jo
	ax = Fn1313(m, aI, b+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e9 {
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fa
	if fa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ai:
	if ax == 0 {
		c = e8
		d = j
		goto a
	}
	fb = 0
	fc = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[52])))
	jq = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[107])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, ax)
	a = m.M
	if !(fb <= jr) {
		f = 27
		g = ax
		h = fb
		i = 0
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[85])))
	F = Fn1312(m, jt)
	a = m.M
	if F == 0 {
		c = 32
		d = j
		goto a
	}
	be = 32
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		ff = 0
		w = be
		x = ff
		y = F
		z = ff
		goto f
	}
	fg = 0
	fh = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[108])))
	jv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[109])))
	jw = m.Env.PyDict_SetItem(m, v, ju, jv)
	a = m.M
	if jw < fg {
		w = be
		x = fg
		y = F
		z = v
		goto f
	}
	bU = 0
	fi = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[110])))
	jy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[111])))
	jz = m.Env.PyDict_SetItem(m, v, jx, jy)
	a = m.M
	if jz < bU {
		w = be
		x = bU
		y = F
		z = v
		goto f
	}
	aJ = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[112])))
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[104])))
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[52])))
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[113])))
	W = Fn1316(m, aJ+649072, 8, jA, jB, jC, jD)
	a = m.M
	if W == 0 {
		w = be
		x = bU
		y = F
		z = v
		goto f
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	if aK == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	ay = Fn1313(m, F, b+52, -2147483647)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fj {
		goto ak
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fk
	if fk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fl {
		goto al
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fm
	if fm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	if ay == 0 {
		c = 32
		d = j
		goto a
	}
	fn = 0
	fo = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[52])))
	jG = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[112])))
	jH = m.Env.PyDict_SetItem(m, jF, jG, ay)
	a = m.M
	if !(fn <= jH) {
		f = 32
		g = ay
		h = fn
		i = 0
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto am
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[85])))
	C = Fn1312(m, jJ)
	a = m.M
	if C == 0 {
		c = 64
		d = j
		goto a
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bq = 64
		br = C
		goto E
	}
	fr = 0
	bf = 64
	fs = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[108])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[114])))
	jM = m.Env.PyDict_SetItem(m, t, jK, jL)
	a = m.M
	if !(fr <= jM) {
		aa = bf
		ab = C
		ac = t
		ad = fr
		ae = 0
		goto i
	}
	ft = 0
	fu = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[115])))
	jO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[92])))
	jP = m.Env.PyDict_SetItem(m, t, jN, jO)
	a = m.M
	if !(ft <= jP) {
		aa = bf
		ab = C
		ac = t
		ad = ft
		ae = 0
		goto i
	}
	bV = 0
	fv = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[110])))
	jR = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[111])))
	jS = m.Env.PyDict_SetItem(m, t, jQ, jR)
	a = m.M
	if !(bV <= jS) {
		aa = bf
		ab = C
		ac = t
		ad = bV
		ae = 0
		goto i
	}
	aL = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[104])))
	jV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[52])))
	jW = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[117])))
	X = Fn1316(m, aL+649088, 8, jT, jU, jV, jW)
	a = m.M
	if X == 0 {
		aa = bf
		ab = C
		ac = t
		ad = bV
		ae = 0
		goto i
	}
	jX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = t
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM + 1
	if aM == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	az = Fn1313(m, C, b+52, -2147483647)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto an
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if az == 0 {
		c = 64
		d = j
		goto a
	}
	fA = 0
	fB = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[52])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[116])))
	j0 = m.Env.PyDict_SetItem(m, jY, jZ, az)
	a = m.M
	if !(fA <= j0) {
		f = 64
		g = az
		h = fA
		i = 0
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	fE = 0
	fF = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[118])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[104])))
	e = Fn1314(m, j1, j2, fE)
	a = m.M
	if e == 0 {
		c = 83
		d = j
		goto a
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		gv = fE
		goto aq
	}
	fG = 0
	fH = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[119])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[120])))
	j5 = m.Env.PyDict_SetItem(m, K, j3, j4)
	a = m.M
	if j5 < fG {
		gu = fG
		goto ar
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = m.G9
	j8 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[121])))
	if j6 != j7 {
		goto ba
	}
	j9 = m.Env.PyDict_SetItem(m, e, fI, K)
	a = m.M
	fJ = j9
bb:
	fK = 0
	if fJ < fK {
		gu = fK
		goto ar
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto as
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kc = m.G9
	kd = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[119])))
	if kb != kc {
		goto bc
	}
	ke = m.G5
	kf = m.Env.PyDict_SetItem(m, e, fN, ke)
	a = m.M
	fO = kf
bd:
	bW = 0
	if bW <= fO {
		goto be
	}
	f = 84
	g = e
	h = bW
	i = 0
	goto b
aq:
	f = 83
	g = e
	h = gv
	i = 0
	goto b
ar:
	f = 83
	g = e
	h = K
	i = gu
	goto b
ba:
	ka = m.Env.PyObject_SetItem(m, e, fI, K)
	a = m.M
	fJ = ka
	goto bb
bc:
	kg = m.G5
	kh = m.Env.PyObject_SetItem(m, e, fN, kg)
	a = m.M
	fO = kh
	goto bd
be:
	bX = 86
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b2 = bX
		b3 = e
		b4 = bW
		goto o
	}
	fP = 0
	fQ = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[122])))
	kj = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[123])))
	kk = m.Env.PyDict_SetItem(m, G, ki, kj)
	a = m.M
	if kk < fP {
		b1 = fP
		goto r
	}
	fR = 0
	fS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[110])))
	km = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[124])))
	kn = m.Env.PyDict_SetItem(m, G, kl, km)
	a = m.M
	if kn < fR {
		b1 = fR
		goto r
	}
	bY = 0
	aN = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[125])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
	kr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[126])))
	H = Fn1316(m, aN+649104, bY, ko, kp, kq, kr)
	a = m.M
	if H == bY {
		b1 = bY
		goto r
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
	if aO == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ku = m.G9
	kv = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[127])))
	if kt != ku {
		goto bf
	}
	kw = m.Env.PyDict_SetItem(m, e, fT, H)
	a = m.M
	fU = kw
bg:
	fV = 0
	if fV <= fU {
		goto bh
	}
	f = bX
	g = e
	h = fV
	i = H
	goto b
r:
	f = bX
	g = e
	h = G
	i = b1
	goto b
bf:
	kx = m.Env.PyObject_SetItem(m, e, fT, H)
	a = m.M
	fU = kx
	goto bg
bh:
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fW {
		goto at
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	bg = 90
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		p = bg
		q = e
		goto d
	}
	fY = 0
	fZ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[110])))
	kz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[93])))
	kA = m.Env.PyDict_SetItem(m, I, ky, kz)
	a = m.M
	if kA < fY {
		f = bg
		g = e
		h = fY
		i = I
		goto b
	}
	bZ = 0
	aP = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128])))
	kC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[104])))
	kD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[52])))
	kE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[129])))
	J = Fn1316(m, aP+649120, bZ, kB, kC, kD, kE)
	a = m.M
	if J == bZ {
		f = bg
		g = e
		h = bZ
		i = I
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = I
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
	if aQ == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kH = m.G9
	kI = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[130])))
	if kG != kH {
		goto bi
	}
	kJ = m.Env.PyDict_SetItem(m, e, f0, J)
	a = m.M
	f1 = kJ
bj:
	f2 = 0
	if f2 <= f1 {
		goto bk
	}
	f = bg
	g = e
	h = J
	i = f2
	goto b
bi:
	kK = m.Env.PyObject_SetItem(m, e, f0, J)
	a = m.M
	f1 = kK
	goto bj
bk:
	f3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	f5 = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[118])))
	kM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[55])))
	Y = Fn1315(m, kL, kM, e)
	a = m.M
	if Y == 0 {
		gv = 0
		goto aq
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	f6 = 0
	f7 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[52])))
	kP = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[118])))
	kQ = m.Env.PyDict_SetItem(m, kO, kP, Y)
	a = m.M
	if !(f6 <= kQ) {
		f = 83
		g = e
		h = Y
		i = f6
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[85])))
	D = Fn1312(m, kS)
	a = m.M
	if D == 0 {
		c = 102
		d = j
		goto a
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		bn = 102
		bo = 0
		bp = D
		goto F
	}
	gc = 0
	bh = 102
	gd = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[108])))
	kU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[114])))
	kV = m.Env.PyDict_SetItem(m, u, kT, kU)
	a = m.M
	if kV < gc {
		w = bh
		x = gc
		y = u
		z = D
		goto f
	}
	ge = 0
	gf = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[131])))
	kX = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[118])))
	kY = m.Env.PyDict_SetItem(m, u, kW, kX)
	a = m.M
	if kY < ge {
		w = bh
		x = ge
		y = u
		z = D
		goto f
	}
	b0 = 0
	gg = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[110])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[111])))
	k1 = m.Env.PyDict_SetItem(m, u, kZ, k0)
	a = m.M
	if k1 < b0 {
		w = bh
		x = b0
		y = u
		z = D
		goto f
	}
	aR = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[132])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[104])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[52])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[133])))
	Z = Fn1316(m, aR+649136, 8, k2, k3, k4, k5)
	a = m.M
	if Z == 0 {
		w = bh
		x = b0
		y = u
		z = D
		goto f
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
	if aS == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aA = Fn1313(m, D, b+52, -2147483647)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	gj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gj {
		goto ay
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gk
	if gk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	if aA == 0 {
		c = 102
		d = j
		goto a
	}
	gl = 0
	gm = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[52])))
	k8 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[132])))
	k9 = m.Env.PyDict_SetItem(m, k7, k8, aA)
	a = m.M
	if !(gl <= k9) {
		f = 102
		g = aA
		h = gl
		i = 0
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		goto c
	}
	gq = 0
	gr = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[52])))
	lb = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[134])))
	lc = m.Env.PyDict_SetItem(m, la, lb, aB)
	a = m.M
	if !(gq <= lc) {
		f = 1
		g = aB
		h = gq
		i = 0
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gs {
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gt
	if gt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto g
aE:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk != 0 {
		goto g
	}
	ll = m.G1
	lm = m.G3
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+5184)
	a = m.M
	goto g
aG:
	gU = 0
	goto aH
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ku, b, eS, cy, eT, kv, eU, eV, bA, kw, dC, kx, eW, eX, eY, eZ int32
	var e0, c, dD, e1, e2, e3, aq, e4, ky, kz, e5, kA, kB, kC, Q, e6 int32
	var e7, e8, kD, kE, kF, kG, e9, fa, dE, fb, fc, fd, bB, kH, bC, kI int32
	var kJ, kK, kL, fe, ff, fg, kM, Z, kN, fh, dF, cz, kO, kP, kQ, fi int32
	var aa, fj, kR, kS, kT, fk, bD, ar, fl, fm, fn, kU, kV, bE, fo, fp int32
	var cA, aT, fq, fr, fs, kW, kX, kY, kZ, ft, k0, k1, fu, k2, cB, g int32
	var fv, fw, k3, cC, k4, cD, k5, fx, dG, k6, k7, k8, k9, fy, ab, fz int32
	var la, lb, fA, lc, fB, bF, fC, fD, fE, ld, le, bG, fF, fG, cE, lf int32
	var aU, fH, lg, fI, lh, fJ, fK, li, f, lj, fL, lk, fM, ll, fN, lm int32
	var ln, aV, lo, lp, d, aW, bH, fO, fP, fQ, lq, ac, fR, lr, fS, fT int32
	var ls, e, cF, bI, h, dH, bJ, fU, fV, fW, lt, fX, lu, fY, lv, lw int32
	var T, fZ, cG, lx, ly, cH, bK, f0, f1, f2, f3, lz, f4, dI, lA, f5 int32
	var as, bL, f6, f7, bM, f8, ad, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, dJ, lB, lC, aX, gj, gk, aY, gl, gm, v, gn, gp, gq, gr, gs int32
	var gt, gu, dK, gv, gw, gx, lD, lE, gy, gz, cI, gA, lF, gB, dL, gC int32
	var gD, bN, lG, lH, lI, lJ, dM, gE, gF, gG, lK, lL, lM, cJ, gH, dN int32
	var gI, gJ, dO, gK, bO, bP, gL, gM, D, gN, gO, lN, dP, ae, bQ, gP int32
	var lO, lP, gQ, gR, gS, gT, gU, bR, i, dQ, gV, gW, at, gX, lQ, lR int32
	var gY, lS, lT, lU, R, gZ, g0, lV, lW, lX, lY, g1, g2, dR, g3, g4 int32
	var g5, af, g6, dS, g7, lZ, l3, aZ, g8, g9, ha, hb, hc, l4, hd, dT int32
	var cK, l5, l6, l7, he, U, l8, dU, l9, cL, ma, mb, mc, hf, ag, dV int32
	var md, me, mf, hg, mg, mh, hh, hi, hj, hk, hl, bS, hm, hn, ho, hp int32
	var hq, mi, mj, bT, hr, hs, cM, a0, ht, hu, au, hv, hw, hx, hy, mk int32
	var ah, hz, hA, dW, ml, mm, hB, V, mn, dX, mo, cN, mp, mq, mr, hC int32
	var ai, dY, ms, mt, mu, hD, mv, mw, hE, hF, hG, hH, hI, bU, hJ, hK int32
	var hL, hM, hN, mx, my, bV, hO, hP, cO, a1, hQ, hR, hS, dZ, mz, mA int32
	var hT, S, mB, hU, hV, mC, cP, mD, mE, mF, hW, aj, d0, mG, mH, mI int32
	var hX, mJ, mK, hY, hZ, h0, h1, h2, bW, h3, h4, h5, h6, h7, h8, mL int32
	var mM, bX, h9, ia, cQ, a2, ib, ic, u, w, x, y, z, A, ak, id int32
	var ie, mN, d1, mO, bY, ig, ih, mP, mQ, mR, ii, av, ij, ik, il, im int32
	var in, mS, io, d2, mT, ip, mU, mV, C, iq, mW, mX, ir, is, it, iu int32
	var iv, cR, iw, ix, iy, iz, iA, iB, iC, iD, iE, mY, iF, iG, iH, iI int32
	var iJ, mZ, cS, d3, cT, cU, iK, B, cV, bZ, W, aw, m0, m1, iL, m2 int32
	var d4, iM, d5, iN, d6, iO, d7, iP, iQ, m3, m4, m5, iR, iS, b0, iT int32
	var iU, iV, m6, d8, iW, m7, m8, m9, na, nb, nc, nd, iX, ne, nf, d9 int32
	var iY, ng, nh, ni, nj, nk, nl, nm, ea, nn, no, E, np, iZ, i0, nq int32
	var nr, ns, nt, ax, i1, nu, nv, i2, i3, i4, i5, nw, eb, nx, b1, i6 int32
	var i7, ny, nz, nA, i8, X, nB, nC, ec, ed, i9, ja, jb, jc, b2, jd int32
	var a3, je, jf, jg, jh, ji, jj, jk, jl, cW, jm, jn, nD, ay, jo, nE int32
	var nF, nG, jp, jq, nH, nI, cX, jr, js, jt, ju, jv, ee, ef, eg, eh int32
	var ei, ej, ek, el, jw, jx, jy, jz, jA, nJ, jB, jC, nK, nL, nM, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, jD, jE, b3, b4, b5, b6, b7, b8, b9, ca, cb, c6, aJ, aK, Y int32
	var aL, aM, aN, aO, aP, aQ, aR, jF, jG, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, jH, F, G, H, I, J, K, L, N int32
	var O, P, jI, jJ, jK, a4, cc, cd, jL, jM, jN, jO, jP, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, jQ, jR, jS, dh, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, eK, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, j4, j5, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, aS, j6, j7, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, j8 int32
	var j9, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bq, br, bs, al, am int32
	var an, ao, ap, ka, eL, eM, eN, eO, eP, eQ, eR, kb, j, k, l, n int32
	var o, p, q, r, s, t, kc, bt, ds, dt, du, dv, bu, bv, bw, bx int32
	var by, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, dw, dx, dy int32
	var dz, kp, kq, dA, dB, bz, kr, ks int32
	var kt, nN int64
	_, _, _, _, _, _, _, _, _, _ = kw, kC, lJ, lM, lU, m9, ni, ns, nG, nM
	ku = m.G0
	b = ku - 176
	m.G0 = b
	eS = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[135])))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[136])))
	if eT < 1 {
		goto L
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	if kv != 16 {
		goto L
	}
	eU = m.G1
	eV = eT + -1
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[136]))) = eV
	bA = *(*int32)(unsafe.Add(a, uint32(eU+855796+eV<<2)+2940))
	kt = 0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = kt
	*(*int64)(unsafe.Add(a, uint32(bA))) = kt
	kw = m.Env.PyObject_Init(m, bA, cy)
	a = m.M
	m.Env.PyObject_GC_Track(m, bA)
	a = m.M
	c = bA
a3:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dD
	e1 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < e1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = e1 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e2 + 1
a5:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e3 + 1
a6:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = e4 + 1
a7:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+8))
	if kz != 0 {
		goto a8
	}
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e5 + 55203
	kA = m.G16
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, e5+55760, b)
	a = m.M
a9:
	e6 = 0
	jL = aq
	jM = l2
	jN = 950
	jO = e6
	jP = e6
ba:
	c7 = 0
	c8 = jL
	c9 = jM
	da = jN
	db = jO
	dc = jP
	dd = c7
	de = c7
	df = c7
	dg = c7
bb:
	jQ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if jQ <= 1073741823 {
		goto bc
	}
	jR = 0
	a5 = jR
	a6 = c9
	a7 = da
	a8 = db
	a9 = dc
	ba = dd
	bb = de
	bc = jR
	bd = df
	be = dg
i:
	eK = 0
	if bd == eK {
		ce = a5
		cf = a6
		cg = a7
		ch = eK
		ci = a8
		cj = a9
		ck = ba
		cl = bb
		cm = bc
		aS = be
		goto o
	}
	bf = a5
	bg = a6
	bh = a7
	bi = eK
	bj = a8
	bk = a9
	bl = ba
	bm = bb
	bn = bc
	bo = bd
	bp = be
p:
	j4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < j4 {
		ce = bf
		cf = bg
		cg = bh
		ch = bi
		ci = bj
		cj = bk
		ck = bl
		cl = bm
		cm = bn
		aS = bp
		goto o
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = j5
	if j5 != 0 {
		ce = bf
		cf = bg
		cg = bh
		ch = bi
		ci = bj
		cj = bk
		ck = bl
		cl = bm
		cm = bn
		aS = bp
		goto o
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ce = bf
	cf = bg
	cg = bh
	ch = bi
	ci = bj
	cj = bk
	ck = bl
	cl = bm
	cm = bn
	aS = bp
o:
	if aS == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if ch == 0 {
		di = ce
		dj = cf
		dk = b
		dl = cg
		dm = c
		dn = ci
		do = cj
		dp = ck
		dq = cl
		dr = cm
		goto r
	}
	cn = ce
	co = cf
	cp = b
	cq = cg
	cr = ch
	cs = c
	ct = ci
	cu = cj
	cv = ck
	cw = cl
	cx = cm
M:
	j8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j8 {
		di = cn
		dj = co
		dk = cp
		dl = cq
		dm = cs
		dn = ct
		do = cu
		dp = cv
		dq = cw
		dr = cx
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j9
	if j9 != 0 {
		di = cn
		dj = co
		dk = cp
		dl = cq
		dm = cs
		dn = ct
		do = cu
		dp = cv
		dq = cw
		dr = cx
		goto r
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	di = cn
	dj = co
	dk = cp
	dl = cq
	dm = cs
	dn = ct
	do = cu
	dp = cv
	dq = cw
	dr = cx
r:
	j = di
	k = dj
	l = dk
	n = dl
	o = dm
	p = dn
	q = do
	r = dr
	s = dp
	t = dq
a:
	kc = m.G1
	Fn5134(m, kc+34440, n, kc+2003)
	a = m.M
	bt = j
	ds = 0
	dt = k
	du = l
	dv = o
	bu = p
	bv = q
	bw = r
	bx = s
	by = t
N:
	if bu == 0 {
		goto s
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kd {
		goto s
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ke
	if ke != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	if bv == 0 {
		goto t
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kf {
		goto t
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kg
	if kg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
t:
	if by == 0 {
		goto u
	}
	kh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kh {
		goto u
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ki
	if ki != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
u:
	if bx == 0 {
		goto v
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kj {
		goto v
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kk
	if kk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	if bw == 0 {
		goto w
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kl {
		goto w
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = km
	if km != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
w:
	if bt == 0 {
		goto x
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kn {
		goto x
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ko
	if ko != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
x:
	if dt == 0 {
		dA = ds
		dB = du
		bz = dv
		goto y
	}
	dw = ds
	dx = dt
	dy = du
	dz = dv
bd:
	kp = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kp {
		dA = dw
		dB = dy
		bz = dz
		goto y
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kq
	if kq != 0 {
		dA = dw
		dB = dy
		bz = dz
		goto y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	dA = dw
	dB = dy
	bz = dz
y:
	kr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kr {
		goto O
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ks
	if ks != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
O:
	m.G0 = dB + 176
	return dA
z:
	kb = 0
	j = kb
	k = eL
	l = b
	n = eM
	o = eN
	p = eO
	q = eP
	r = kb
	s = eQ
	t = eR
	goto a
c:
	ka = 0
	eL = al
	eM = am
	eN = an
	eO = ao
	eP = ap
	eQ = ka
	eR = ka
	goto z
e:
	al = l2
	am = bq
	an = br
	ao = bs
	ap = 0
	goto c
L:
	dC = 0
	kx = *(*int32)(unsafe.Add(a, uint32(cy)+152))
	eW = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, cy, dC)
	a = m.M
	if eW != 0 {
		c = eW
		goto a3
	}
	eX = 943
	eY = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < eZ {
		bq = eX
		br = eY
		bs = dC
		goto e
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = eZ + 1
	al = l2
	am = eX
	an = e0
	ao = dC
	ap = 0
	goto c
A:
	a5 = eA
	a6 = eB
	a7 = eC
	a8 = eD
	a9 = eE
	ba = eG
	bb = eH
	bc = eF
	bd = eI
	be = eJ
	goto i
P:
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
	eA = jT
	eB = jV
	eC = jW
	eD = jX
	eE = jY
	eF = jZ
	eG = j0
	eH = j1
	eI = j2
	eJ = j3
	goto A
be:
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	kD = m.G12
	if Q == kD {
		goto R
	}
	kE = m.G11
	if Q == kE {
		goto R
	}
	kF = m.G5
	if Q != kF {
		goto bf
	}
R:
	kG = m.G12
	fb = base.B2i32(Q == kG)
bg:
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fc {
		goto S
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fd
	if fd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if fb == 0 {
		goto bh
	}
	bB = 0
	kH = m.G5
	if l2 != kH {
		u = l2
		w = bB
		x = bB
		y = bB
		z = bB
		A = bB
		goto T
	}
	bC = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[137])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[138])))
	kK = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[139])))
	kL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[140])))
	fe = 0
	ff = m.G5
	fg = Fn5118(m, bC+716732, fe, kL, c, kK, kJ, kI)
	a = m.M
	if fg != 0 {
		dw = fg
		dx = ff
		dy = b
		dz = c
		goto bd
	}
	al = ff
	am = 952
	an = c
	ao = fe
	ap = 0
	goto c
a8:
	Q = Fn5420(m, aq)
	a = m.M
	if Q != 0 {
		goto be
	}
	goto a9
g:
	al = a4
	am = cc
	an = c
	ao = a4
	ap = cd
	goto c
b:
	jI = *(*int32)(unsafe.Add(a, uint32(G)))
	if jI <= 1073741823 {
		goto bi
	}
	eA = F
	eB = H
	eC = I
	eD = J
	eE = K
	eF = L
	eG = N
	eH = O
	eI = P
	eJ = 0
	goto A
B:
	jH = 0
	F = jH
	G = ex
	H = f
	I = ey
	J = g
	K = d
	L = jH
	N = h
	O = e
	P = ez
	goto b
C:
	ex = ew
	ey = 971
	ez = 0
	goto B
U:
	if em == 0 {
		goto bj
	}
	F = eo
	G = em
	H = en
	I = ep
	J = eq
	K = er
	L = es
	N = et
	O = eu
	P = ev
	goto b
d:
	jF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jF {
		goto V
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jG
	if jG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	em = aR
	en = aJ
	eo = 0
	ep = aK
	eq = aL
	er = aM
	es = aP
	et = aN
	eu = aO
	ev = aQ
	goto U
j:
	c6 = 0
	if b5 == c6 {
		a5 = c6
		a6 = b3
		a7 = b4
		a8 = b6
		a9 = b7
		ba = b8
		bb = b9
		bc = ca
		bd = cb
		be = c6
		goto i
	}
	aJ = b3
	aK = b4
	Y = b5
	aL = b6
	aM = b7
	aN = b8
	aO = b9
	aP = ca
	aQ = cb
	aR = c6
	goto d
h:
	jD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jD {
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		b8 = aF
		b9 = aG
		ca = aH
		cb = aI
		goto j
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jE
	if jE != 0 {
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		b8 = aF
		b9 = aG
		ca = aH
		cb = aI
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	b3 = az
	b4 = aA
	b5 = aB
	b6 = aC
	b7 = aD
	b8 = aF
	b9 = aG
	ca = aH
	cb = aI
	goto j
D:
	c5 = 0
	if c2 == c5 {
		eL = cY
		eM = cZ
		eN = c
		eO = c0
		eP = c1
		eQ = c3
		eR = c4
		goto z
	}
	az = cY
	aA = cZ
	aB = c5
	aC = c0
	aD = c1
	aE = c2
	aF = c3
	aG = c4
	aH = c5
	aI = c5
	goto h
bf:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto bg
	}
	dE = 0
	cY = l2
	cZ = 950
	c0 = dE
	c1 = dE
	c2 = Q
	c3 = e9
	c4 = dE
	goto D
W:
	jy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jy {
		goto X
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jz
	if jz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	jA = 971
	nJ = Fn5329(m)
	a = m.M
	if nJ != 0 {
		cY = f
		cZ = jA
		c0 = g
		c1 = d
		c2 = ae
		c3 = h
		c4 = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jx
	jB = m.G1
	if ae != 0 {
		goto bk
	}
	jC = 24961
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jB + jC
	nK = m.G24
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, jB+48057, b+128)
	a = m.M
	cY = f
	cZ = jA
	c0 = g
	c1 = d
	c2 = ae
	c3 = h
	c4 = e
	goto D
E:
	jw = 0
	F = jw
	G = ee
	H = ef
	I = eg
	J = eh
	K = ei
	L = ej
	N = ek
	O = el
	P = jw
	goto b
Y:
	az = f
	aA = 976
	aB = dU
	aC = g
	aD = d
	aE = U
	aF = h
	aG = e
	aH = i
	aI = 0
	goto h
Z:
	aJ = f
	aK = 981
	Y = V
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = 0
	aR = dX
	goto d
aa:
	ee = ak
	ef = u
	eg = 989
	eh = w
	ei = x
	ej = y
	ek = z
	el = A
	goto E
k:
	np = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(np)+12))
	if iZ != 0 {
		goto bm
	}
	i0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i0 + 43819
	nq = m.G16
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, i0+55760, b+48)
	a = m.M
	j = E
	k = u
	l = b
	n = 994
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
bn:
	nf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(nf)+32))
	if d9 != 0 {
		goto bo
	}
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iY + 224
	ng = m.G16
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_Format(m, nh, iY+55760, b+32)
	a = m.M
bp:
	j = 0
	k = u
	l = b
	n = 993
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
l:
	W = 0
	aw = cV
bq:
	if bZ != 0 {
		goto br
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m1 = m.G30
	iL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if m0 != m1 {
		goto bs
	}
	if iL <= aw {
		goto m
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(m2+aw<<2)))
	iM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if iM < 1073741824 {
		d6 = d4
		iO = iM
		goto ab
	}
	d7 = d4
ac:
	b0 = d7
	iT = aw + 1
bt:
	if W == 0 {
		goto F
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iU {
		goto F
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iV
	if iV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(m6)+32))
	if d8 != 0 {
		goto bu
	}
	iW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iW + 224
	m7 = m.G16
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, iW+55760, b+80)
	a = m.M
bv:
	F = b0
	G = B
	H = u
	I = 991
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
ad:
	if 1073741823 < d3 {
		B = cS
		cV = cT
		bZ = cU
		goto l
	}
	iK = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iK
	if iK != 0 {
		B = cS
		cV = cT
		bZ = cU
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	B = cS
	cV = cT
	bZ = cU
	goto l
bw:
	mZ = *(*int32)(unsafe.Add(a, uint32(C)))
	cS = cR
	d3 = mZ
	cT = -1
	cU = iF
	goto ad
ae:
	aJ = u
	aK = iH
	Y = iI
	aL = w
	aM = x
	aN = z
	aO = A
	aP = y
	aQ = iJ
	aR = iG
	goto d
bx:
	mY = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(mY)+112))
	if iF != 0 {
		goto bw
	}
	iG = cR
	iH = iv
	iI = C
	iJ = iu
	goto ae
af:
	aJ = iw
	aK = ix
	Y = iy
	aL = iz
	aM = iA
	aN = iC
	aO = iD
	aP = iB
	aQ = iE
	aR = 0
	goto d
T:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	id = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < id {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = id + 1
by:
	ie = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[138])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[141])))
	mO = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, mN, d1, mO)
	a = m.M
	if bY == 0 {
		goto bz
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ig {
		av = bY
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ig + 1
	av = bY
ag:
	ij = m.Env.PyObject_IsInstance(m, ak, av)
	a = m.M
	if ij != -1 {
		goto bA
	}
	iG = ak
	iH = 989
	iI = av
	iJ = 0
	goto ae
bh:
	kM = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 == kM {
		goto bB
	}
	kN = m.G1
	fh = 957
	dF = 0
	cz = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if cz == dF {
		bq = fh
		br = c
		bs = dF
		goto e
	}
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[142])))
	kP = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	kQ = m.G20
	if kP == kQ {
		aa = cz
		goto bC
	}
	fi = Fn5356(m, cz, kO)
	a = m.M
	if fi == 0 {
		bq = fh
		br = c
		bs = dF
		goto e
	}
	aa = fi
bC:
	fj = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	kT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bD = Fn5348(m, b+144, 3, kT+70, fk<<25>>31+int32(uint32(fk)>>2)&7)
	a = m.M
	if bD != 0 {
		goto bD
	}
	ar = 0
	aJ = l2
	aK = 956
	Y = aa
	aL = ar
	aM = ar
	aN = ar
	aO = ar
	aP = ar
	aQ = ar
	aR = ar
	goto d
bB:
	fs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fs {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fs + 1
bE:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[145])))
	kY = m.Env.PyObject_GetOptionalAttr(m, Z, kX, b+144)
	a = m.M
	if kY != 0 {
		goto bF
	}
	kZ = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < ft {
		goto bG
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = ft + 1
bG:
	k1 = m.G5
	g = k1
bH:
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fv {
		goto ah
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	if fw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	k3 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != k3 {
		goto bI
	}
	k4 = m.G1
	cD = m.Env.PyObject_Repr(m, cC)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[142])))
	fx = 962
	dG = 0
	k6 = m.G5
	if cD == dG {
		a4 = k6
		cc = fx
		cd = dG
		goto g
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	k8 = m.G20
	if k7 == k8 {
		ab = cD
		goto bJ
	}
	k9 = m.G5
	fy = Fn5356(m, cD, k5)
	a = m.M
	if fy == 0 {
		a4 = k9
		cc = fx
		cd = dG
		goto g
	}
	ab = fy
bJ:
	fz = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fB = m.G5
	bF = Fn5348(m, b+144, 3, lc+123, fA<<25>>31+int32(uint32(fA)>>2)&7)
	a = m.M
	if bF != 0 {
		goto bK
	}
	jL = ab
	jM = fB
	jN = 962
	jO = fB
	jP = 0
	goto ba
bD:
	fl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	kU = m.G10
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	bE = Fn5122(m, kV, b+140, -2147483647)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aj:
	cA = 955
	if bE == 0 {
		bq = cA
		br = c
		bs = fn
		goto e
	}
	aT = 0
	Fn5167(m, bE, aT, aT, aT)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fq {
		bq = cA
		br = c
		bs = aT
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fr
	if fr != 0 {
		bq = cA
		br = c
		bs = aT
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	al = l2
	am = cA
	an = c
	ao = aT
	ap = 0
	goto c
ak:
	g4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g4 {
		goto al
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g5
	if g5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	if g3 != 0 {
		u = f
		w = g
		x = d
		y = i
		z = h
		A = e
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g6 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = g6 + 1
bL:
	dS = 0
	g7 = 973
	lZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[141])))
	aZ = Fn5119(m, l3)
	a = m.M
	if aZ == dS {
		iw = f
		ix = g7
		iy = af
		iz = g
		iA = d
		iB = i
		iC = h
		iD = e
		iE = dS
		goto af
	}
	g8 = m.Env.PyObject_IsInstance(m, af, aZ)
	a = m.M
	if g8 != -1 {
		goto bM
	}
	aJ = f
	aK = g7
	Y = af
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = dS
	aR = aZ
	goto d
bN:
	dR = 0
	bf = dR
	bg = f
	bh = fZ
	bi = dR
	bj = g
	bk = d
	bl = h
	bm = e
	bn = dR
	bo = d
	bp = T
	goto p
bO:
	c8 = bK
	c9 = f
	da = 971
	db = g
	dc = d
	dd = h
	de = e
	df = cH
	dg = T
	goto bb
bP:
	gv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gv {
		goto am
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gw
	if gw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	gx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lD = m.G31
	if gx == lD {
		goto bQ
	}
	lE = m.G30
	if gx != lE {
		goto bR
	}
	gy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gy != 2 {
		bN = gy
		goto an
	}
	gz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gA {
		gB = gz
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gA + 1
	lF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gB = lF
bS:
	dL = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gC <= 1073741823 {
		gJ = gC
		dO = dL
		gK = cI
		goto ao
	}
	bO = dL
	bP = cI
ap:
	gL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gL {
		bR = bO
		i = bP
		goto n
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gM
	if gM == 0 {
		gS = v
		gT = bO
		gU = bP
		goto aq
	}
	bR = bO
	i = bP
n:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR
	gV = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gV {
		goto ar
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gW
	if gW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ar:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
bT:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	if lR != 0 {
		goto bU
	}
	gY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gY + 55203
	lS = m.G16
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, gY+55760, b+16)
	a = m.M
bV:
	ee = at
	ef = f
	eg = 972
	eh = g
	ei = d
	ej = i
	ek = h
	el = e
	goto E
as:
	dK = 0
	az = gn
	aA = gp
	aB = dK
	aC = gq
	aD = gr
	aE = gs
	aF = gt
	aG = gu
	aH = dK
	aI = dK
	goto h
bF:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	k2 = m.G5
	if fu != 0 {
		g = fu
		goto bH
	}
	cB = 0
	gn = k2
	gp = 959
	gq = cB
	gr = cB
	gs = Z
	gt = cB
	gu = cB
	goto as
bI:
	fK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fK {
		f = cC
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fK + 1
	li = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = li
bW:
	lj = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < fL {
		goto at
	}
	lk = m.G5
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = fM
	if fM != 0 {
		goto at
	}
	ll = m.G5
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
at:
	fN = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[149])))
	aV = Fn5116(m, ln, b+144, 1)
	a = m.M
	if aV != 0 {
		goto bX
	}
	al = f
	am = 969
	an = c
	ao = g
	ap = 0
	goto c
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fC {
		goto au
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fD
	if fD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	ld = m.G10
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	bG = Fn5122(m, le, b+140, -2147483647)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fF {
		goto av
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fG
	if fG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
av:
	cE = 961
	lf = m.G5
	if bG == 0 {
		a4 = lf
		cc = cE
		cd = fE
		goto g
	}
	aU = 0
	Fn5167(m, bG, aU, aU, aU)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(bG)))
	lg = m.G5
	if 1073741823 < fH {
		a4 = lg
		cc = cE
		cd = aU
		goto g
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fI
	lh = m.G5
	if fI != 0 {
		a4 = lh
		cc = cE
		cd = aU
		goto g
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	fJ = m.G5
	al = fJ
	am = cE
	an = c
	ao = fJ
	ap = aU
	goto c
bX:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[148])))
	d = Fn5117(m, aV, lp)
	a = m.M
	if d == 0 {
		aW = 0
		F = aW
		G = aV
		H = f
		I = 969
		J = g
		K = aW
		L = aW
		N = aW
		O = aW
		P = aW
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
	if bH == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	fO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fO {
		goto aw
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fP
	if fP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aw:
	fQ = m.G1
	nN = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nN
	lq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[151])))
	ac = Fn5116(m, lq, b+144, 2)
	a = m.M
	if ac == 0 {
		al = f
		am = 970
		an = c
		ao = g
		ap = d
		goto c
	}
	fR = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[152])))
	fS = 970
	fT = 0
	ls = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[150])))
	e = Fn5117(m, ac, ls)
	a = m.M
	if e == 0 {
		cF = 0
		F = cF
		G = ac
		H = f
		I = fS
		J = g
		K = d
		L = cF
		N = cF
		O = cF
		P = fT
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
	if bI == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	h = Fn5117(m, ac, lr)
	a = m.M
	if h == 0 {
		dH = 0
		F = dH
		G = ac
		H = f
		I = fS
		J = g
		K = d
		L = dH
		N = dH
		O = e
		P = fT
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ + 1
	if bJ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	fU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fU {
		goto ax
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fV
	if fV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fW {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW + 1
bY:
	lt = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[153])))
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if fY == 0 {
		goto bZ
	}
	lv = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, e, fX)
	a = m.M
	T = lv
b0:
	fZ = 971
	if T != 0 {
		goto b1
	}
	cG = 0
	bf = cG
	bg = f
	bh = fZ
	bi = cG
	bj = g
	bk = d
	bl = h
	bm = e
	bn = cG
	bo = d
	bp = cG
	goto p
bZ:
	lw = m.Env.PyObject_GetAttr(m, e, fX)
	a = m.M
	T = lw
	goto b0
b1:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ly = m.G21
	if lx != ly {
		goto b2
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f0 + 1
b3:
	f1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = f1 + 1
b4:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f2 {
		goto ay
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f3
	if f3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	lz = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[154])))
	if f4 == 0 {
		goto bO
	}
	as = f4
	bL = bK
	f6 = 2
	f7 = b + 144
	bM = cH
b5:
	f8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f8 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = f8 + 1
b6:
	ad = m.Env.PyObject_Vectorcall(m, bM, f7, f6, as)
	a = m.M
	if bL == 0 {
		goto J
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f9 {
		goto J
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ga
	if ga != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto az
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	gd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gd {
		goto aA
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ge
	if ge != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	gf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gf {
		goto aB
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gg
	if gg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aB:
	gh = 971
	if ad == 0 {
		eL = f
		eM = gh
		eN = c
		eO = g
		eP = d
		eQ = h
		eR = e
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gi + 1
b7:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[155])))
	aX = m.Env.PyObject_VectorcallMethod(m, lC, b+144, int32(-2147483647), dJ)
	a = m.M
	Fn5093(m, ad)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gj {
		goto aC
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gk
	if gk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	if aX != 0 {
		goto b8
	}
	j = 0
	k = f
	l = b
	n = gh
	o = c
	p = g
	q = d
	r = dJ
	s = h
	t = e
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dI
	lA = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[154])))
	if f5 == dI {
		goto bN
	}
	as = f5
	bL = dI
	f6 = -2147483647
	f7 = b + 148
	bM = d
	goto b5
b8:
	aY = m.Env.PyObject_GetIter(m, aX)
	a = m.M
	if aY == 0 {
		ew = aX
		goto C
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gl {
		goto aD
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gm
	if gm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	v = Fn5346(m, aY)
	a = m.M
	if v != 0 {
		goto bP
	}
	gn = f
	gp = 971
	gq = g
	gr = d
	gs = aY
	gt = h
	gu = e
	goto as
aq:
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	bR = gT
	i = gU
	goto n
bR:
	D = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if D == 0 {
		ew = v
		goto C
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gN {
		goto aE
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gO
	if gO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aE:
	lN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(lN)+112))
	ae = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ae != 0 {
		goto b9
	}
	jx = 0
	goto W
ao:
	*(*int32)(unsafe.Add(a, uint32(dO))) = gJ + 1
	bO = dO
	bP = gK
	goto ap
ca:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gH {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gH + 1
cb:
	dN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741824 <= gI {
		bO = dN
		bP = cJ
		goto ap
	}
	gJ = gI
	dO = dN
	gK = cJ
	goto ao
an:
	if bN < 3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	lG = m.G1
	lH = m.G24
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_Format(m, lI, lG+94881, b+96)
	a = m.M
	ew = v
	goto C
bQ:
	gD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gD == 2 {
		goto ca
	}
	bN = gD
	goto an
cc:
	dM = 0
	gE = 971
	if bN < dM {
		ex = v
		ey = gE
		ez = dM
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	gF = m.G1
	if bN == 1 {
		goto cd
	}
	gG = 24961
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gF + gG
	lK = m.G24
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_Format(m, lL, gF+48057, b+112)
	a = m.M
	ex = v
	ey = gE
	ez = dM
	goto B
cd:
	gG = 95378
	goto ce
b9:
	bQ = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bQ == 0 {
		jx = 1
		goto W
	}
	gP = 0
	lO = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	lP = Fn5327(m, lO, 2)
	a = m.M
	if !(gP <= lP) {
		az = f
		aA = 971
		aB = bQ
		aC = g
		aD = d
		aE = ae
		aF = h
		aG = e
		aH = gP
		aI = D
		goto h
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gQ {
		bR = bQ
		i = ae
		goto n
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gR
	if gR != 0 {
		bR = bQ
		i = ae
		goto n
	}
	gS = D
	gT = bQ
	gU = ae
	goto aq
cf:
	gZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gZ {
		goto aF
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g0
	if g0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	lV = m.G12
	if R == lV {
		goto aG
	}
	lW = m.G11
	if R == lW {
		goto aG
	}
	lX = m.G5
	if R != lX {
		goto cg
	}
aG:
	lY = m.G12
	g3 = base.B2i32(R == lY)
	goto ak
bU:
	R = Fn5420(m, at)
	a = m.M
	if R != 0 {
		goto cf
	}
	goto bV
cg:
	g1 = 0
	g2 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if g1 <= g2 {
		g3 = g2
		goto ak
	}
	b3 = f
	b4 = 972
	b5 = R
	b6 = g
	b7 = d
	b8 = h
	b9 = e
	ca = i
	cb = g1
	goto j
bM:
	g9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g9 {
		goto aH
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ha
	if ha != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aH:
	hb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hb {
		goto aI
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hc
	if hc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aI:
	if g8 == 0 {
		goto ch
	}
	l4 = m.G1
	hd = 975
	dT = 0
	cK = m.Env.PyObject_Repr(m, i)
	a = m.M
	if cK == dT {
		j = dT
		k = f
		l = b
		n = hd
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[142])))
	l6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	l7 = m.G20
	if l6 == l7 {
		U = cK
		goto ci
	}
	he = Fn5356(m, cK, l5)
	a = m.M
	if he == 0 {
		j = dT
		k = f
		l = b
		n = hd
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	U = he
ci:
	l8 = m.G1
	dU = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = m.Env.PyObject_Repr(m, l9)
	a = m.M
	if cL == dU {
		goto Y
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[142])))
	mb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	mc = m.G20
	if mb == mc {
		ag = cL
		goto cj
	}
	hf = Fn5356(m, cL, ma)
	a = m.M
	if hf == 0 {
		goto Y
	}
	ag = hf
cj:
	dV = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = md
	me = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	hg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	mg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	hi = 25
	hj = 31
	hk = 2
	hl = 7
	bS = Fn5348(m, b+144, 5, mg+mh+56, hh<<(uint(hi)%32)>>(uint(hj)%32)+int32(uint32(hh)>>(uint(hk)%32))&hl|(hg<<(uint(hi)%32)>>(uint(hj)%32)+int32(uint32(hg)>>(uint(hk)%32))&hl))
	a = m.M
	if bS != 0 {
		goto ck
	}
	az = f
	aA = 975
	aB = dU
	aC = g
	aD = d
	aE = U
	aF = h
	aG = e
	aH = i
	aI = ag
	goto h
ch:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hv {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hv + 1
cl:
	hw = m.Env.PyObject_IsInstance(m, au, h)
	a = m.M
	if hw != -1 {
		goto cm
	}
	ee = au
	ef = f
	eg = 978
	eh = g
	ei = d
	ej = i
	ek = h
	el = e
	goto E
ck:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto aJ
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	ho = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ho {
		goto aK
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hp
	if hp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aK:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	mi = m.G10
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	bT = Fn5122(m, mj, b+140, -2147483647)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hr {
		goto aL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hs
	if hs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aL:
	cM = 974
	if bT == 0 {
		j = hq
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a0 = 0
	Fn5167(m, bT, a0, a0, a0)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ht {
		j = a0
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hu
	if hu != 0 {
		j = a0
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	j = a0
	k = f
	l = b
	n = cM
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
cm:
	hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hx {
		goto aM
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hy
	if hy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	mk = m.G1
	ah = m.Env.PyObject_Repr(m, i)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[142])))
	if hw == 0 {
		goto cn
	}
	hA = 980
	dW = 0
	if ah == dW {
		j = dW
		k = f
		l = b
		n = hA
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mm = m.G20
	if ml == mm {
		V = ah
		goto co
	}
	hB = Fn5356(m, ah, hz)
	a = m.M
	if hB == 0 {
		j = dW
		k = f
		l = b
		n = hA
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	V = hB
co:
	mn = m.G1
	dX = 0
	mo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = m.Env.PyObject_Repr(m, mo)
	a = m.M
	if cN == dX {
		goto Z
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[142])))
	mq = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mr = m.G20
	if mq == mr {
		ai = cN
		goto cp
	}
	hC = Fn5356(m, cN, mp)
	a = m.M
	if hC == 0 {
		goto Z
	}
	ai = hC
cp:
	dY = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	hD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	mv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	hF = 25
	hG = 31
	hH = 2
	hI = 7
	bU = Fn5348(m, b+144, 5, mv+mw+61, hE<<(uint(hF)%32)>>(uint(hG)%32)+int32(uint32(hE)>>(uint(hH)%32))&hI|(hD<<(uint(hF)%32)>>(uint(hG)%32)+int32(uint32(hD)>>(uint(hH)%32))&hI))
	a = m.M
	if bU != 0 {
		goto cq
	}
	aJ = f
	aK = 980
	Y = V
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = ai
	aR = dX
	goto d
cn:
	hS = 985
	dZ = 0
	if ah == dZ {
		j = dZ
		k = f
		l = b
		n = hS
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mA = m.G20
	if mz == mA {
		S = ah
		goto cr
	}
	hT = Fn5356(m, ah, hz)
	a = m.M
	if hT == 0 {
		j = dZ
		k = f
		l = b
		n = hS
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	S = hT
cr:
	mB = m.G1
	hU = 986
	hV = 0
	mC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cP = m.Env.PyObject_Repr(m, mC)
	a = m.M
	if cP != 0 {
		goto cs
	}
	cn = hV
	co = f
	cp = b
	cq = hU
	cr = S
	cs = c
	ct = g
	cu = d
	cv = h
	cw = e
	cx = i
	goto M
cq:
	hJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	hL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hL {
		goto aO
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hM
	if hM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	mx = m.G10
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	bV = Fn5122(m, my, b+140, -2147483647)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hO {
		goto aP
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hP
	if hP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aP:
	cO = 979
	if bV == 0 {
		j = hN
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a1 = 0
	Fn5167(m, bV, a1, a1, a1)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hQ {
		j = a1
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hR
	if hR != 0 {
		j = a1
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	j = a1
	k = f
	l = b
	n = cO
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
cs:
	mD = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[142])))
	mE = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mF = m.G20
	if mE == mF {
		aj = cP
		goto aQ
	}
	hW = Fn5356(m, cP, mD)
	a = m.M
	if hW != 0 {
		aj = hW
		goto aQ
	}
	cn = hV
	co = f
	cp = b
	cq = hU
	cr = S
	cs = c
	ct = g
	cu = d
	cv = h
	cw = e
	cx = i
	goto M
aQ:
	d0 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	hX = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	mJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hZ = 25
	h0 = 31
	h1 = 2
	h2 = 7
	bW = Fn5348(m, b+144, 5, mJ+mK+41, hY<<(uint(hZ)%32)>>(uint(h0)%32)+int32(uint32(hY)>>(uint(h1)%32))&h2|(hX<<(uint(hZ)%32)>>(uint(h0)%32)+int32(uint32(hX)>>(uint(h1)%32))&h2))
	a = m.M
	if bW == 0 {
		h3 = 0
		bf = h3
		bg = f
		bh = 985
		bi = S
		bj = g
		bk = d
		bl = h
		bm = e
		bn = i
		bo = aj
		bp = h3
		goto p
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h4 {
		goto aR
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h5
	if h5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aR:
	h6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h6 {
		goto aS
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h7
	if h7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aS:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bW
	mL = m.G10
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	bX = Fn5122(m, mM, b+140, -2147483647)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h9 {
		goto aT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ia
	if ia != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aT:
	cQ = 984
	if bX == 0 {
		j = h8
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a2 = 0
	Fn5167(m, bX, a2, a2, a2)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ib {
		j = a2
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ic
	if ic != 0 {
		j = a2
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	j = a2
	k = f
	l = b
	n = cQ
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
bz:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto ct
	}
	mP = m.G15
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_GivenExceptionMatches(m, ih, mQ)
	a = m.M
	if mR == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	ii = Fn5132(m, d1)
	a = m.M
	if ii == 0 {
		goto aa
	}
	av = ii
	goto ag
bA:
	ik = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ik {
		goto aU
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = il
	if il != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	im = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aV:
	if ij == 0 {
		goto bn
	}
	mS = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[161])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if ip == 0 {
		goto cu
	}
	mU = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, d2, io)
	a = m.M
	C = mU
cv:
	if C != 0 {
		goto cw
	}
	j = 0
	k = u
	l = b
	n = 990
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cu:
	mV = m.Env.PyObject_GetAttr(m, d2, io)
	a = m.M
	C = mV
	goto cv
cw:
	iq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mW = m.G30
	if iq == mW {
		goto cx
	}
	mX = m.G31
	if iq != mX {
		goto cy
	}
cx:
	ir = *(*int32)(unsafe.Add(a, uint32(C)))
	if ir <= 1073741823 {
		goto cz
	}
	B = C
	cV = 0
	bZ = 0
	goto l
cy:
	iu = 0
	iv = 990
	cR = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if cR != 0 {
		goto bx
	}
	iw = u
	ix = iv
	iy = C
	iz = w
	iA = x
	iB = y
	iC = z
	iD = A
	iE = iu
	goto af
cz:
	is = ir + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = is
	it = 0
	cS = C
	d3 = is
	cT = it
	cU = it
	goto ad
cA:
	em = B
	en = u
	eo = b0
	ep = 991
	eq = w
	er = x
	es = y
	et = z
	eu = A
	ev = iX
	goto U
m:
	iR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iR {
		E = W
		goto k
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iS
	if iS != 0 {
		E = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = W
	goto k
br:
	iP = m.T0[bZ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if iP != 0 {
		b0 = iP
		iT = aw
		goto bt
	}
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto m
	}
	m3 = m.G25
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = Fn5158(m, iQ, m4)
	a = m.M
	if m5 != 0 {
		goto cB
	}
	F = W
	G = B
	H = u
	I = 990
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(d6))) = iO + 1
	d7 = d6
	goto ac
bs:
	if iL <= aw {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(B+16+aw<<2)))
	iN = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iN {
		d7 = d5
		goto ac
	}
	d6 = d5
	iO = iN
	goto ab
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cC:
	iX = 0
	ne = m.Env.PyDict_SetItem(m, d8, b0, u)
	a = m.M
	if iX <= ne {
		W = b0
		aw = iT
		goto bq
	}
	goto cA
bu:
	na = m.G5
	if d8 != na {
		goto cC
	}
	nb = m.G1
	nc = m.G10
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.Env.PyErr_SetString(m, nd, nb+58113)
	a = m.M
	goto bv
cD:
	ea = 0
	nn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	no = m.Env.PyDict_SetItem(m, d9, nn, u)
	a = m.M
	if ea <= no {
		E = ea
		goto k
	}
	j = ea
	k = u
	l = b
	n = 993
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
bo:
	nj = m.G5
	if d9 != nj {
		goto cD
	}
	nk = m.G1
	nl = m.G10
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	m.Env.PyErr_SetString(m, nm, nk+58113)
	a = m.M
	goto bp
bm:
	nt = m.G5
	if iZ != nt {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i1 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = i1 + 1
cE:
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[162])))
	i2 = m.Env.PyObject_HasAttrWithError(m, ax, nv)
	a = m.M
	if i2 != -1 {
		goto cF
	}
	F = E
	G = ax
	H = u
	I = 994
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
f:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(nD)+20))
	if ay != 0 {
		goto cG
	}
	jo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jo + 58832
	nE = m.G16
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_Format(m, nF, jo+55760, b+64)
	a = m.M
	j = E
	k = u
	l = b
	n = 996
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cF:
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i3 {
		goto aW
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i4
	if i4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aW:
	if i2 == 0 {
		goto f
	}
	i5 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[138])))
	eb = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[163])))
	nx = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, nw, eb, nx)
	a = m.M
	if b1 == 0 {
		goto cH
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		X = b1
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = i6 + 1
	X = b1
aX:
	nB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nC = m.G21
	if nB == nC {
		goto cI
	}
	b2 = X
	jd = b + 148
	a3 = 0
	je = -2147483648
cJ:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	jg = Fn5122(m, b2, jd, je)
	a = m.M
	if a3 == jf {
		goto K
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jh {
		goto K
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ji
	if ji != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
K:
	jj = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jj {
		goto aY
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jk
	if jk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aY:
	if jg != 0 {
		goto cK
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cH:
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 == 0 {
		goto aZ
	}
	ny = m.G15
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_GivenExceptionMatches(m, i7, nz)
	a = m.M
	if nA != 0 {
		goto cL
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
aZ:
	i8 = Fn5132(m, eb)
	a = m.M
	if i8 != 0 {
		X = i8
		goto aX
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cI:
	ec = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < i9 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = i9 + 1
cM:
	ja = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ja {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ja + 1
cN:
	jb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jb {
		goto a0
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jc
	if jc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	b2 = ec
	jd = b + 144
	a3 = ed
	je = 1
	goto cJ
cK:
	jl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	*(*int32)(unsafe.Add(a, uint32(jl)+12)) = jg
	if cW == 0 {
		goto f
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jm {
		goto f
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jn
	if jn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto f
cG:
	jp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jp {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = jp + 1
cO:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jq
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	cX = m.Env.PyObject_VectorcallMethod(m, nI, b+144, int32(-2147483647), jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jr {
		goto a1
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = js
	if js != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a1:
	if cX == 0 {
		j = E
		k = u
		l = b
		n = 996
		o = c
		p = w
		q = x
		r = y
		s = z
		t = A
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jt {
		goto a2
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ju
	if ju != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
a2:
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(jv <= 1073741823) {
		bt = E
		ds = u
		dt = u
		du = b
		dv = c
		bu = w
		bv = x
		bw = y
		bx = z
		by = A
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jv + 1
	bt = E
	ds = u
	dt = u
	du = b
	dv = c
	bu = w
	bv = x
	bw = y
	bx = z
	by = A
	goto N
bk:
	jC = 95378
	goto bl
bj:
	eA = eo
	eB = en
	eC = ep
	eD = eq
	eE = er
	eF = es
	eG = et
	eH = eu
	eI = ev
	eJ = 0
	goto A
bi:
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jJ
	jK = 0
	if jJ != 0 {
		a5 = F
		a6 = H
		a7 = I
		a8 = J
		a9 = K
		ba = N
		bb = O
		bc = L
		bd = P
		be = jK
		goto i
	}
	jT = F
	jU = G
	jV = H
	jW = I
	jX = J
	jY = K
	jZ = L
	j0 = N
	j1 = O
	j2 = P
	j3 = jK
	goto P
bc:
	jS = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jS
	dh = 0
	if jS != 0 {
		a5 = dh
		a6 = c9
		a7 = da
		a8 = db
		a9 = dc
		ba = dd
		bb = de
		bc = dh
		bd = df
		be = dg
		goto i
	}
	jT = dh
	jU = c8
	jV = c9
	jW = da
	jX = db
	jY = dc
	jZ = dh
	j0 = dd
	j1 = de
	j2 = df
	j3 = dg
	goto P
}
func Fn5958(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, gl, b, gm, ch, gn, gp, gq, ci, cj, aS, w, ck, cl, cm, cn int32
	var co, cp, bn, gr, gs, gt, gu, bo, cq, bp, cr, gv, bq, gw, br, gx int32
	var cs, bs, ct, cu, bt, cv, cw, bu, h, ar, cx, cy, bv, gy, gz, ad int32
	var aT, R, gA, gB, cz, cA, gC, cB, cC, bw, as, gD, gE, bx, aU, by int32
	var bz, aV, aW, bA, bB, aX, bC, gF, gG, cD, cE, aY, gH, aZ, cF, cG int32
	var gI, cH, cI, bD, a0, cJ, cK, cL, bE, cM, cN, cO, cP, cQ, bF, a1 int32
	var gJ, gK, gL, cR, gM, cS, gN, cT, gO, cU, gP, cV, at, cW, cX, cY int32
	var cZ, gQ, gR, c0, gS, gT, bG, c1, gU, c2, gV, gW, gX, c3, bH, gY int32
	var gZ, g0, g1, bI, g2, g3, c4, c5, g4, g5, c6, g6, c7, g7, c8, g8 int32
	var c9, g9, da, ha, db, hb, dc, a2, hc, au, a3, hd, he, ae, dd, hf int32
	var hg, hh, de, df, hi, hj, x, bJ, bK, hk, dg, hl, dh, hm, hn, S int32
	var di, dj, av, dk, ho, hp, hq, dl, dm, hr, hs, y, bL, ht, dn, hu int32
	var do, hv, hw, T, dp, dq, a4, dr, hx, hy, hz, hA, ds, dt, a5, hB int32
	var hC, hD, hE, hF, hG, a6, du, hH, hI, hJ, hK, a7, dv, hL, hM, hN int32
	var hO, dw, hP, bM, hQ, U, hR, hS, af, dx, hT, hU, hV, dy, dz, dA int32
	var dB, hW, hX, hY, hZ, h0, h1, aw, h2, h3, bN, ag, dC, h4, h5, h6 int32
	var dD, dE, h7, bO, h8, h9, V, ia, ib, ic, a8, id, ie, ig, ih, dF int32
	var ii, ij, ik, il, im, in, io, ip, iq, dG, ah, a9, ir, ai, dH, dI int32
	var dJ, dK, is, it, iu, dL, dM, ax, ba, iv, aj, dN, dO, dP, dQ, iw int32
	var ix, iy, dR, dS, bP, dT, dU, iz, iA, iB, iC, dV, ay, iD, iE, iF int32
	var iG, z, iH, dW, dX, iI, iJ, iK, dY, dZ, d0, az, iL, iM, iN, iO int32
	var A, iP, d1, d2, iQ, iR, iS, d3, d4, d5, aA, iT, iU, iV, iW, r int32
	var iX, iY, bQ, d6, d7, d8, iZ, i0, i1, d9, ea, bR, i2, i3, i4, c int32
	var i5, i6, eb, ec, ed, i7, i8, ee, ef, g, i9, ja, eg, eh, ei, jb int32
	var jc, ej, ek, bS, aB, jd, je, jf, jg, s, el, jh, ji, bT, em, jj int32
	var jk, jl, en, jm, jn, eo, ep, eq, er, bU, aC, jo, jp, jq, jr, B int32
	var es, js, jt, ju, jv, et, jw, jx, eu, ev, ew, ex, bV, aD, jy, jz int32
	var jA, jB, C, ey, jC, jD, jE, jF, ez, jG, jH, eA, bW, eB, eC, jI int32
	var jJ, bX, jK, jL, bY, ak, jM, jN, jO, eD, jP, jQ, eE, eF, eG, eH int32
	var bZ, aE, jR, jS, jT, jU, D, eI, jV, jW, jX, jY, eJ, jZ, j0, eK int32
	var eL, eM, eN, b0, aF, j1, j2, j3, j4, E, eO, j5, j6, j7, j8, eP int32
	var j9, ka, eQ, eR, eS, eT, aG, b1, aH, kb, kc, kd, ke, al, kf, bb int32
	var kg, kh, W, eU, eV, ki, kj, kk, eW, kl, km, eX, eY, eZ, e0, b2 int32
	var aI, kn, ko, kp, kq, F, e1, kr, ks, kt, ku, e2, kv, kw, e3, e4 int32
	var e5, e6, b3, aJ, kx, ky, kz, kA, G, e7, kB, kC, kD, kE, e8, kF int32
	var kG, e9, fa, fb, fc, b4, aK, kH, kI, kJ, kK, H, fd, kL, kM, kN int32
	var kO, fe, kP, kQ, ff, fg, fh, fi, b5, aL, kR, kS, kT, kU, I, fj int32
	var kV, kW, kX, kY, fk, kZ, k0, fl, fm, fn, fo, b6, aM, k1, k2, k3 int32
	var k4, J, fp, k5, k6, k7, k8, fq, k9, la, fr, b7, fs, ft, fu, lb int32
	var lc, X, fv, ld, b8, fw, le, lf, lg, fx, fy, fz, fA, fB, aN, lh int32
	var li, lj, lk, K, ll, lm, b9, fC, fD, fE, ln, lo, lp, fF, fG, fH int32
	var aO, lq, lr, ls, lt, Y, lu, fI, fJ, lv, lw, lx, fK, fL, fM, aP int32
	var ly, lz, lA, lB, Z, lC, fN, fO, lD, lE, lF, fP, fQ, am, fR, fS int32
	var fT, fU, lG, lH, lI, fV, fW, fX, ca, cb, cc, aa, ab, d, e, f int32
	var t, u, bc, bd, be, lJ, lK, lL, p, fY, fZ, f0, lM, lN, lO, cd int32
	var f1, f2, f3, ac, i, j, f4, an, ao, ap, aq, f5, bf, bg, bh, bi int32
	var bj, f6, f7, k, l, n, o, bk, f8, f9, L, N, O, P, bl, ga int32
	var gb, gc, gd, ge, gf, q, aQ, aR, lP, gg, lQ, lR, ce, gh, bm, lS int32
	var gi, gj, lT, lU, lV, lW, v, lX, lY, gk, cf, cg int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gv, iH, iP, iX, jh, js, jC, jV, j5, kf, kr, kB, kL, kV, k5, ld
	_, _, _ = ll, lu, lC
	Q = 0
	gl = m.G0
	b = gl - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	gm = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[165])))
	if ch == Q {
		goto aj
	}
	if ch == l0 {
		cf = b
		cg = Q
		goto o
	}
	gn = m.G1
	gp = m.G6
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetString(m, gq, gn+94080)
	a = m.M
	cf = b
	cg = -1
o:
	m.G0 = cf + 272
	return cg
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ci {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci + 1
ak:
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[165]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[166]))) = aS
	w = 1
	if aS == 0 {
		ac = w
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ck {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ck + 1
al:
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[167]))) = cm
	if cm == 0 {
		ac = w
		goto f
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[168]))) = co
	if co == 0 {
		ac = w
		goto f
	}
	cp = 0
	bn = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[165])))
	gs = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[167])))
	gt = m.Env.PyObject_SetAttrString(m, gr, bn+76223, gs)
	a = m.M
	if gt < cp {
		i = cp
		j = w
		goto b
	}
	gu = m.G7
	bo = *(*int32)(unsafe.Add(a, uint32(gu)))
	if bo&-65536 == 51314688 {
		goto p
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bo) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bo)>>(uint(cq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp + 66855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp + 49329
	cr = b + 64
	gv = m.Env.PyOS_snprintf(m, cr, int32(200), bp+66380, b+cq)
	a = m.M
	bq = 0
	gw = m.Env.PyErr_WarnEx(m, bq, cr, int32(1))
	a = m.M
	if bq <= gw {
		goto p
	}
	i = bq
	j = 1
b:
	f4 = 0
	an = i
	ao = j
	ap = f4
	aq = f4
i:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f5 == 0 {
		k = an
		l = ao
		n = ap
		o = aq
		goto g
	}
	bf = an
	bg = ao
	bh = ap
	bi = f5
	bj = aq
am:
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f6 {
		k = bf
		l = bg
		n = bh
		o = bj
		goto g
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f7
	if f7 != 0 {
		k = bf
		l = bg
		n = bh
		o = bj
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	k = bf
	l = bg
	n = bh
	o = bj
g:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bk == 0 {
		L = k
		N = l
		O = n
		P = o
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f8 {
		L = k
		N = l
		O = n
		P = o
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f9
	if f9 != 0 {
		L = k
		N = l
		O = n
		P = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	L = k
	N = l
	O = n
	P = o
j:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl == 0 {
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		goto m
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gb
	if gb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gc {
		goto n
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gd
	if gd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if L == 0 {
		q = b
		aQ = N
		aR = P
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		q = b
		aQ = N
		aR = P
		goto k
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	if gf != 0 {
		q = b
		aQ = N
		aR = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	q = b
	aQ = N
	aR = P
k:
	lP = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[165])))
	if gg == 0 {
		goto an
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[166])))
	if aR^1|base.B2i32(lR == 0) != 0 {
		bm = gg
		goto ao
	}
	ce = m.G1
	Fn5971(m, ce+66850, aQ, ce+3376)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[165])))
	if gh == 0 {
		v = q
		goto e
	}
	bm = gh
ao:
	lS = m.G1
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[165]))) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gi {
		v = q
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gj
	if gj != 0 {
		v = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	v = q
e:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[165])))
	if lY != 0 {
		goto ap
	}
	gk = -1
aq:
	cf = v
	cg = gk
	goto o
f:
	i = 0
	j = ac
	goto b
p:
	br = 0
	gx = m.G1
	cs = m.Env.PyTuple_New(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[169]))) = cs
	if cs == br {
		i = br
		j = w
		goto b
	}
	bs = 0
	ct = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, ct+95378, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[170]))) = cu
	if cu == bs {
		i = bs
		j = w
		goto b
	}
	bt = 0
	cv = m.G1
	cw = m.Env.PyUnicode_FromStringAndSize(m, cv+95378, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[171]))) = cw
	if cw == bt {
		i = bt
		j = w
		goto b
	}
	bu = 0
	h = m.Env.PyBytes_FromStringAndSize(m, bu, int32(2748))
	a = m.M
	if h == bu {
		i = bu
		j = w
		goto b
	}
	ar = h + 16
	cx = 0
	cy = cx
	bv = cx
ar:
	gy = m.G1
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy+292784+bv))))
	ad = cy
	aT = gz | 65280
	R = bv + 1
as:
	if aT&1 == 0 {
		goto at
	}
	gA = m.G1
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA+292784+R))))
	*(*uint8)(unsafe.Add(a, uint32(ar+ad))) = uint8(gB)
	cz = 1
	aV = ad + cz
	aW = R + cz
au:
	if 2748 <= uint32(aV) {
		goto av
	}
	if aT&512 == 0 {
		cy = aV
		bv = aW
		goto ar
	}
	ad = aV
	aT = int32(uint32(aT) >> 1)
	R = aW
	goto as
av:
	if aW != 2113 {
		goto aw
	}
	bA = 0
	bB = bA
	aX = bA
	bC = bA
ax:
	gF = m.G1
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF+292192+aX))))
	cD = gG & 127
	cE = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, ar+bB, cD, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	if aY == cE {
		aZ = aY
		goto q
	}
	if uint32(bC) < 16 {
		aZ = aY
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = gH
q:
	if aZ != 0 {
		goto ay
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	i = 0
	j = 1
	goto b
at:
	cA = R + 2
	gC = m.G1
	cB = gC + 292784 + R
	cC = int32(*(*int8)(unsafe.Add(a, uint32(cB))))
	bw = cC & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cB+1))))
	if cC <= -1 {
		goto az
	}
	bx = cA
	aU = as
	by = bw
s:
	bz = aU + 3
	if bz == 0 {
		goto aA
	}
	base.MemoryCopy(m, ar+ad, ar+(ad-(by+aU))+-3, bz)
aA:
	aV = bz + ad
	aW = bx
	goto au
az:
	if !(base.I32_extend8_s(as) < 0) {
		bx = cA
		aU = as & 31
		by = as<<2&384 + bw
		goto s
	}
	gD = m.G1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD+292784+R+2))))
	bx = R + 3
	aU = gE
	by = as<<7&16256 + bw
	goto s
t:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = 0
	j = f3
	goto b
aw:
	lM = m.G1
	lN = m.G6
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+64509)
	a = m.M
	cd = 1
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		i = 0
		j = cd
		goto b
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f2
	if f2 != 0 {
		i = 0
		j = cd
		goto b
	}
	f3 = cd
	goto t
aB:
	bD = cH
	a0 = -88
aC:
	cJ = m.G1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+292688+a0+88))))
	cL = m.Env.PyBytes_FromStringAndSize(m, ar+bD, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ+862436+a0+792))) = cL
	if cL != 0 {
		goto aD
	}
	bE = 1
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		i = 0
		j = bE
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		i = 0
		j = bE
		goto b
	}
	f3 = bE
	goto t
ay:
	gI = m.G1
	*(*int32)(unsafe.Add(a, uint32(gI+862436+aX+220))) = aZ
	cH = bB + cD
	cI = bC + 1
	if cI != 121 {
		bB = cH
		aX = aX + 4
		bC = cI
		goto ax
	}
	goto aB
aE:
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bF = 220
aF:
	a1 = 1
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ+862436+bF)))
	gL = m.Env.PyObject_Hash(m, gK)
	a = m.M
	if gL == -1 {
		ac = a1
		goto f
	}
	cR = bF + 4
	if cR != 792 {
		bF = cR
		goto aF
	}
	gM = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[172]))) = cS
	if cS == 0 {
		ac = a1
		goto f
	}
	gN = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[173]))) = cT
	if cT == 0 {
		ac = a1
		goto f
	}
	gO = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[174]))) = cU
	if cU == 0 {
		ac = a1
		goto f
	}
	gP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gP
	cV = 1
	at = m.Env.PyTuple_Pack(m, cV, b)
	a = m.M
	if at == 0 {
		goto aG
	}
	cW = m.G1
	cX = Fn5959(m, 0, cW+725200, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[175]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		c0 = cX
		goto aH
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	if cZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aI:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[175])))
	c0 = gR
aH:
	if c0 != 0 {
		goto aJ
	}
aG:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS != 0 {
		fY = cV
		goto v
	}
aJ:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT != 0 {
		goto w
	}
	bG = m.G1
	c1 = 0
	gU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[175])))
	c2 = Fn5959(m, gU, bG+725288, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[176]))) = c2
	if c2 != 0 {
		goto aK
	}
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV != 0 {
		p = c1
		goto c
	}
aK:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[177])))
	if gX == 0 {
		goto aL
	}
	c3 = 0
	bH = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[165])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[178])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[179])))
	g1 = m.Env.PyObject_SetAttr(m, gY, gZ, g0)
	a = m.M
	if g1 < c3 {
		p = c3
		goto c
	}
aL:
	bI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bI == 0 {
		goto w
	}
	g2 = m.G1
	g3 = m.Env.PyDict_GetItemString(m, bI, g2+66855)
	a = m.M
	if g3 != 0 {
		goto aM
	}
	c4 = 0
	c5 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[165])))
	g5 = m.Env.PyDict_SetItemString(m, bI, c5+66855, g4)
	a = m.M
	if g5 < c4 {
		p = c4
		goto c
	}
aM:
	c6 = 0
	g6 = Fn5960(m)
	a = m.M
	if g6 < c6 {
		p = c6
		goto c
	}
	c7 = 0
	g7 = Fn5961(m)
	a = m.M
	if g7 < c7 {
		p = c7
		goto c
	}
	c8 = 0
	g8 = Fn5962(m)
	a = m.M
	if g8 < c8 {
		p = c8
		goto c
	}
	c9 = 0
	g9 = Fn5963(m)
	a = m.M
	if g9 < c9 {
		p = c9
		goto c
	}
	da = 0
	ha = Fn5964(m)
	a = m.M
	if ha < da {
		p = da
		goto c
	}
	db = 0
	hb = Fn5965(m)
	a = m.M
	if hb < db {
		p = db
		goto c
	}
	dc = 0
	a2 = 1
	hc = Fn5966(m)
	a = m.M
	if dc <= hc {
		goto aN
	}
	d = dc
	e = 1
	f = a2
a:
	an = d
	ao = e
	ap = 0
	aq = f
	goto i
aD:
	cO = a0 + 4
	if cO != 0 {
		bD = bD + cK
		a0 = cO
		goto aC
	}
	goto aE
x:
	an = fZ
	ao = f0
	ap = 0
	aq = 1
	goto i
v:
	fZ = 0
	f0 = fY
	goto x
w:
	fY = 1
	goto v
c:
	fZ = p
	f0 = 1
	goto x
l:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5974(m, au, lJ, lK, lL)
	a = m.M
	an = bc
	ao = bd
	ap = be
	aq = a2
	goto i
d:
	bc = t
	bd = u
	be = 0
	goto l
aN:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5967(m, au, b+60, b+56, b+52)
	a = m.M
	a3 = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[180])))
	ae = Fn5968(m, he, a3, a3)
	a = m.M
	if ae == a3 {
		goto y
	}
	dd = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[166])))
	hg = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[181])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, ae)
	a = m.M
	if hh < 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto z
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[181])))
	x = Fn5969(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	bJ = 13
	bK = 0
	if x == bK {
		t = bK
		u = bJ
		goto d
	}
	hk = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[182])))
	hl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dh == 0 {
		goto aO
	}
	hm = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, x, dg)
	a = m.M
	S = hm
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	if S == 0 {
		t = bK
		u = bJ
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto A
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	dk = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[166])))
	hp = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[182])))
	hq = m.Env.PyDict_SetItem(m, ho, hp, S)
	a = m.M
	if hq < av {
		t = av
		u = bJ
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[181])))
	y = Fn5969(m, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	bL = 14
	if y == 0 {
		t = av
		u = bL
		goto d
	}
	ht = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[183])))
	hu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if do == 0 {
		goto aQ
	}
	hv = m.T0[do].(func(*base.Module, int32, int32) int32)(m, y, dn)
	a = m.M
	T = hv
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	if T == 0 {
		t = av
		u = bL
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto C
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	dr = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[166])))
	hy = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[184])))
	hz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hA = m.Env.PyDict_SetItem(m, hx, hy, hz)
	a = m.M
	if hA < a4 {
		bc = a4
		bd = bL
		be = a4
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	hB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5957(m, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5957(m, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	hD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5957(m, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
aS:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5967(m, aw, b+52, b+56, b+60)
	a = m.M
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[185])))
	bN = 0
	ag = Fn5968(m, h3, bN, bN)
	a = m.M
	if ag == bN {
		goto E
	}
	dC = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[166])))
	h5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[185])))
	h6 = m.Env.PyDict_SetItem(m, h4, h5, ag)
	a = m.M
	if h6 < 0 {
		goto E
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5957(m, h7)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5957(m, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5957(m, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
aT:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dG
	ah = Fn5975(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	if ah != 0 {
		goto aU
	}
	d = dG
	e = 21
	f = a2
	goto a
y:
	Fn5957(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hE = m.G3
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = Fn5970(m, au, hF)
	a = m.M
	if hG != 0 {
		goto aV
	}
	t = a3
	u = 7
	goto d
aO:
	hn = m.Env.PyObject_GetAttr(m, x, dg)
	a = m.M
	S = hn
	goto aP
aQ:
	hw = m.Env.PyObject_GetAttr(m, y, dn)
	a = m.M
	T = hw
	goto aR
aV:
	a6 = m.G1
	Fn5971(m, a6+66855, 7, a6+3376)
	a = m.M
	Fn5972(m, au, b+48, b+44, b+40)
	a = m.M
	du = 0
	hH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[166])))
	hI = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[181])))
	hJ = m.G5
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if !(du <= hK) {
		t = du
		u = 9
		goto d
	}
	a7 = 0
	dv = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[166])))
	hM = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[184])))
	hN = m.G5
	hO = m.Env.PyDict_SetItem(m, hL, hM, hN)
	a = m.M
	if !(a7 <= hO) {
		t = a7
		u = 10
		goto d
	}
	dw = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hP
	bM = 11
	hQ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[187])))
	U = Fn5968(m, hQ, b+64, 1)
	a = m.M
	if U == 0 {
		t = a7
		u = bM
		goto d
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[186])))
	af = Fn5973(m, U, hS)
	a = m.M
	if af == 0 {
		bc = a7
		bd = bM
		be = U
		goto l
	}
	dx = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[166])))
	hU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[182])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, af)
	a = m.M
	if !(0 <= hV) {
		bc = af
		bd = bM
		be = U
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dz
	if dz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	dA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5957(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5957(m, hX)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5957(m, hY)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5974(m, au, hZ, h0, h1)
	a = m.M
	goto aS
E:
	V = 0
	Fn5957(m, V)
	a = m.M
	Fn5957(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	Fn5957(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	Fn5957(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	Fn5957(m, V)
	a = m.M
	ia = m.G3
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = Fn5970(m, aw, ib)
	a = m.M
	if ic != 0 {
		goto aW
	}
	dF = 17
aX:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5974(m, aw, ii, ij, ik)
	a = m.M
	d = 0
	e = dF
	f = a2
	goto a
aY:
	il = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5957(m, il)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5957(m, im)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5957(m, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5974(m, aw, io, ip, iq)
	a = m.M
	goto aT
aW:
	a8 = m.G1
	Fn5971(m, a8+66855, 17, a8+3376)
	a = m.M
	Fn5972(m, aw, b+40, b+44, b+48)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[166])))
	ie = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[185])))
	ig = m.G5
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if 0 <= ih {
		goto aY
	}
	dF = 19
	goto aX
aU:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ir = m.G35
	ai = Fn5976(m, ir, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn5957(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	dH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dH {
		goto I
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI
	if dI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ai != 0 {
		goto aZ
	}
	aa = 21
	ab = a9
h:
	k = 0
	l = aa
	n = ab
	o = 1
	goto g
aZ:
	dJ = 0
	dK = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[166])))
	it = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[188])))
	iu = m.Env.PyDict_SetItem(m, is, it, ai)
	a = m.M
	if !(dJ <= iu) {
		d = dJ
		e = 21
		f = 1
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	ax = Fn5977(m)
	a = m.M
	if ax == 0 {
		q = b
		aQ = 22
		aR = 1
		goto k
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	iv = m.G35
	aj = Fn5976(m, iv, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn5957(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto K
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if aj == 0 {
		L = ba
		N = 22
		O = 0
		P = 1
		goto j
	}
	dP = 0
	dQ = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[166])))
	ix = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[189])))
	iy = m.Env.PyDict_SetItem(m, iw, ix, aj)
	a = m.M
	if !(dP <= iy) {
		d = dP
		e = 22
		f = 1
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dR {
		goto L
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dS
	if dS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	dT = 1
	dU = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[166])))
	iA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[190])))
	iB = m.G5
	iC = m.Env.PyDict_SetItem(m, iz, iA, iB)
	a = m.M
	if !(bP <= iC) {
		k = 0
		l = 26
		n = bP
		o = dT
		goto g
	}
	dV = 0
	ay = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[191])))
	iE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[192])))
	iF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[166])))
	iG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[193])))
	z = Fn5978(m, ay+724928, iD, dV, iE, iF, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	if z == 0 {
		k = 0
		l = 29
		n = dV
		o = dT
		goto g
	}
	iH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	dW = 0
	dX = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[166])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[191])))
	iK = m.Env.PyDict_SetItem(m, iI, iJ, z)
	a = m.M
	if dW <= iK {
		goto a0
	}
	ca = 29
	cb = dW
	cc = z
M:
	bf = 0
	bg = ca
	bh = cb
	bi = cc
	bj = 1
	goto am
a0:
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	d0 = 0
	az = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[194])))
	iM = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[192])))
	iN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[166])))
	iO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[195])))
	A = Fn5978(m, az+724944, iL, d0, iM, iN, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	if A == 0 {
		aa = 39
		ab = d0
		goto h
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	d1 = 0
	d2 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[166])))
	iR = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[194])))
	iS = m.Env.PyDict_SetItem(m, iQ, iR, A)
	a = m.M
	if !(d1 <= iS) {
		ca = 39
		cb = d1
		cc = A
		goto M
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto O
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	d5 = 0
	aA = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[196])))
	iU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[192])))
	iV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[166])))
	iW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[197])))
	r = Fn5978(m, aA+724960, iT, d5, iU, iV, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	if r == 0 {
		aa = 52
		ab = d5
		goto h
	}
	iX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	iY = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bQ
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d6 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d6 + 1
a1:
	d7 = 0
	d8 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[166])))
	i0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[196])))
	i1 = m.Env.PyDict_SetItem(m, iZ, i0, r)
	a = m.M
	if !(d7 <= i1) {
		ca = 52
		cb = d7
		cc = r
		goto M
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bR = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[199])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[192])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[200])))
	c = Fn5979(m, i2, i3, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	if c == 0 {
		aa = 73
		ab = 0
		goto h
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i6 = m.G9
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[174])))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[201])))
	if i5 != i6 {
		goto a2
	}
	i7 = m.Env.PyDict_SetItem(m, c, ed, ec)
	a = m.M
	ee = i7
a3:
	ef = 0
	g = 1
	if ef <= ee {
		goto a4
	}
	d = ef
	e = 81
	f = g
	goto a
a2:
	i8 = m.Env.PyObject_SetItem(m, c, ed, ec)
	a = m.M
	ee = i8
	goto a3
a4:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ja = m.G9
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[202])))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[203])))
	if i9 != ja {
		goto a5
	}
	jb = m.Env.PyDict_SetItem(m, c, ei, eh)
	a = m.M
	ej = jb
a6:
	ek = 0
	if ek <= ej {
		goto a7
	}
	d = ek
	e = 83
	f = g
	goto a
a5:
	jc = m.Env.PyObject_SetItem(m, c, ei, eh)
	a = m.M
	ej = jc
	goto a6
a7:
	bS = 0
	aB = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[204])))
	je = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[192])))
	jf = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[166])))
	jg = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[205])))
	s = Fn5978(m, aB+724976, jd, bS, je, jf, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	el = 87
	if s == bS {
		d = bS
		e = el
		f = g
		goto a
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	ji = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = bT
	em = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < em {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = em + 1
a8:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jk = m.G9
	jl = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[207])))
	if jj != jk {
		goto a9
	}
	jm = m.Env.PyDict_SetItem(m, c, en, s)
	a = m.M
	eo = jm
ba:
	ep = 0
	if eo < ep {
		d = ep
		e = el
		f = g
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto Q
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bU = 0
	aC = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[208])))
	jp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[192])))
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[166])))
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[209])))
	B = Fn5978(m, aC+724992, jo, bU, jp, jq, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	es = 110
	if B == bU {
		d = bU
		e = es
		f = g
		goto a
	}
	js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = m.G9
	jv = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[210])))
	if jt != ju {
		goto bb
	}
	jw = m.Env.PyDict_SetItem(m, c, et, B)
	a = m.M
	eu = jw
bc:
	ev = 0
	if eu < ev {
		d = ev
		e = es
		f = g
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto R
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	bV = 0
	aD = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[211])))
	jz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[192])))
	jA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[166])))
	jB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[212])))
	C = Fn5978(m, aD+725008, jy, bV, jz, jA, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	ey = 125
	if C == bV {
		d = bV
		e = ey
		f = g
		goto a
	}
	jC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = m.G9
	jF = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[213])))
	if jD != jE {
		goto bd
	}
	jG = m.Env.PyDict_SetItem(m, c, ez, C)
	a = m.M
	eA = jG
be:
	bW = 0
	if eA < bW {
		d = bW
		e = ey
		f = g
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[213])))
	bX = m.Env.PyObject_GetItem(m, c, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	if bX != 0 {
		ak = bX
		goto bf
	}
	jK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[213])))
	bY = Fn5969(m, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if bY == 0 {
		fX = bW
		goto T
	}
	ak = bY
bf:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jN = m.G9
	jO = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[214])))
	if jM != jN {
		goto bg
	}
	jP = m.Env.PyDict_SetItem(m, c, eD, ak)
	a = m.M
	eE = jP
bh:
	eF = 0
	if eE < eF {
		fX = eF
		goto T
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	bZ = 0
	aE = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[215])))
	jS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[192])))
	jT = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[166])))
	jU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[216])))
	D = Fn5978(m, aE+725024, jR, bZ, jS, jT, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	eI = 133
	if D == bZ {
		d = bZ
		e = eI
		f = g
		goto a
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jX = m.G9
	jY = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[217])))
	if jW != jX {
		goto bi
	}
	jZ = m.Env.PyDict_SetItem(m, c, eJ, D)
	a = m.M
	eK = jZ
bj:
	eL = 0
	if eK < eL {
		d = eL
		e = eI
		f = g
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	b0 = 0
	aF = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[218])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[192])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[166])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[219])))
	E = Fn5978(m, aF+725040, j1, b0, j2, j3, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	eO = 139
	if E == b0 {
		d = b0
		e = eO
		f = g
		goto a
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j7 = m.G9
	j8 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[220])))
	if j6 != j7 {
		goto bk
	}
	j9 = m.Env.PyDict_SetItem(m, c, eP, E)
	a = m.M
	eQ = j9
bl:
	eR = 0
	if eQ < eR {
		d = eR
		e = eO
		f = g
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	b1 = 161
	aH = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[221])))
	kc = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[192])))
	kd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[166])))
	ke = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[222])))
	al = Fn5978(m, aH+725056, kb, aG, kc, kd, ke)
	a = m.M
	if al == aG {
		d = aG
		e = b1
		f = g
		goto a
	}
	kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[223])))
	W = Fn5976(m, kh, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	Fn5957(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	eU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	if W == 0 {
		d = bb
		e = b1
		f = g
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = m.G9
	kk = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[224])))
	if ki != kj {
		goto bm
	}
	kl = m.Env.PyDict_SetItem(m, c, eW, W)
	a = m.M
	eX = kl
bn:
	eY = 0
	if eX < eY {
		d = eY
		e = b1
		f = g
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto Y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	b2 = 0
	aI = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[225])))
	ko = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[192])))
	kp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[166])))
	kq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[226])))
	F = Fn5978(m, aI+725072, kn, b2, ko, kp, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	e1 = 168
	if F == b2 {
		d = b2
		e = e1
		f = g
		goto a
	}
	kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = m.G9
	ku = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[227])))
	if ks != kt {
		goto bo
	}
	kv = m.Env.PyDict_SetItem(m, c, e2, F)
	a = m.M
	e3 = kv
bp:
	e4 = 0
	if e3 < e4 {
		d = e4
		e = e1
		f = g
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e6
	if e6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	b3 = 0
	aJ = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[228])))
	ky = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[192])))
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[166])))
	kA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[229])))
	G = Fn5978(m, aJ+725088, kx, b3, ky, kz, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	e7 = 173
	if G == b3 {
		d = b3
		e = e7
		f = g
		goto a
	}
	kB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = m.G9
	kE = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[230])))
	if kC != kD {
		goto bq
	}
	kF = m.Env.PyDict_SetItem(m, c, e8, G)
	a = m.M
	e9 = kF
br:
	fa = 0
	if e9 < fa {
		d = fa
		e = e7
		f = g
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto aa
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	b4 = 0
	aK = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[231])))
	kI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[192])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[166])))
	kK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[232])))
	H = Fn5978(m, aK+725104, kH, b4, kI, kJ, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	fd = 191
	if H == b4 {
		d = b4
		e = fd
		f = g
		goto a
	}
	kL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kN = m.G9
	kO = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[233])))
	if kM != kN {
		goto bs
	}
	kP = m.Env.PyDict_SetItem(m, c, fe, H)
	a = m.M
	ff = kP
bt:
	fg = 0
	if ff < fg {
		d = fg
		e = fd
		f = g
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	b5 = 0
	aL = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[234])))
	kS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[192])))
	kT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[166])))
	kU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[235])))
	I = Fn5978(m, aL+725120, kR, b5, kS, kT, kU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	fj = 203
	if I == b5 {
		d = b5
		e = fj
		f = g
		goto a
	}
	kV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kX = m.G9
	kY = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[236])))
	if kW != kX {
		goto bu
	}
	kZ = m.Env.PyDict_SetItem(m, c, fk, I)
	a = m.M
	fl = kZ
bv:
	fm = 0
	if fl < fm {
		d = fm
		e = fj
		f = g
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto ac
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	b6 = 0
	aM = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[237])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[192])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[166])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[238])))
	J = Fn5978(m, aM+725136, k1, b6, k2, k3, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	fp = 213
	if J == b6 {
		d = b6
		e = fp
		f = g
		goto a
	}
	k5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k7 = m.G9
	k8 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[239])))
	if k6 != k7 {
		goto bw
	}
	k9 = m.Env.PyDict_SetItem(m, c, fq, J)
	a = m.M
	fr = k9
bx:
	b7 = 0
	if fr < b7 {
		d = b7
		e = fp
		f = g
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fs {
		goto ad
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ft
	if ft != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	fu = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[199])))
	lc = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[169])))
	X = Fn5980(m, lb, lc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	fv = 73
	if X == 0 {
		d = b7
		e = fv
		f = g
		goto a
	}
	ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	b8 = 0
	fw = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[166])))
	lf = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[199])))
	lg = m.Env.PyDict_SetItem(m, le, lf, X)
	a = m.M
	if lg < b8 {
		an = b8
		ao = fv
		ap = b8
		aq = g
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fx {
		goto ae
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fy
	if fy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	aN = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[240])))
	li = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[192])))
	lj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[166])))
	lk = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[241])))
	K = Fn5978(m, aN+725152, lh, 0, li, lj, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	if K != 0 {
		goto by
	}
	aa = 220
	ab = fz
	goto h
a9:
	jn = m.Env.PyObject_SetItem(m, c, en, s)
	a = m.M
	eo = jn
	goto ba
bb:
	jx = m.Env.PyObject_SetItem(m, c, et, B)
	a = m.M
	eu = jx
	goto bc
bd:
	jH = m.Env.PyObject_SetItem(m, c, ez, C)
	a = m.M
	eA = jH
	goto be
T:
	d = fX
	e = 131
	f = g
	goto a
bg:
	jQ = m.Env.PyObject_SetItem(m, c, eD, ak)
	a = m.M
	eE = jQ
	goto bh
bi:
	j0 = m.Env.PyObject_SetItem(m, c, eJ, D)
	a = m.M
	eK = j0
	goto bj
bk:
	ka = m.Env.PyObject_SetItem(m, c, eP, E)
	a = m.M
	eQ = ka
	goto bl
bm:
	km = m.Env.PyObject_SetItem(m, c, eW, W)
	a = m.M
	eX = km
	goto bn
bo:
	kw = m.Env.PyObject_SetItem(m, c, e2, F)
	a = m.M
	e3 = kw
	goto bp
bq:
	kG = m.Env.PyObject_SetItem(m, c, e8, G)
	a = m.M
	e9 = kG
	goto br
bs:
	kQ = m.Env.PyObject_SetItem(m, c, fe, H)
	a = m.M
	ff = kQ
	goto bt
bu:
	k0 = m.Env.PyObject_SetItem(m, c, fk, I)
	a = m.M
	fl = k0
	goto bv
bw:
	la = m.Env.PyObject_SetItem(m, c, fq, J)
	a = m.M
	fr = la
	goto bx
by:
	ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	lm = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = b9
	fC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fC + 1
bz:
	fD = 0
	fE = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[166])))
	lo = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[240])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, K)
	a = m.M
	if !(fD <= lp) {
		d = fD
		e = 220
		f = 1
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto ag
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	fH = 0
	aO = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[236])))
	lr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[192])))
	ls = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[166])))
	lt = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[242])))
	Y = Fn5978(m, aO+725168, lq, fH, lr, ls, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	if Y == 0 {
		aa = 240
		ab = fH
		goto h
	}
	lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	fI = 0
	fJ = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[166])))
	lw = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[236])))
	lx = m.Env.PyDict_SetItem(m, lv, lw, Y)
	a = m.M
	if !(fI <= lx) {
		d = fI
		e = 240
		f = 1
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fK {
		goto ah
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fL
	if fL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	fM = 0
	aP = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[243])))
	lz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[192])))
	lA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[166])))
	lB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[244])))
	Z = Fn5978(m, aP+725184, ly, fM, lz, lA, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	if Z == 0 {
		aa = 276
		ab = fM
		goto h
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	fN = 0
	fO = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[166])))
	lE = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[243])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, Z)
	a = m.M
	if !(fN <= lF) {
		d = fN
		e = 276
		f = 1
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fP {
		goto ai
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fQ
	if fQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	am = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	if am == 0 {
		fR = 1
		fS = 0
		k = fS
		l = fR
		n = fS
		o = fR
		goto g
	}
	fT = 0
	fU = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[166])))
	lH = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[245])))
	lI = m.Env.PyDict_SetItem(m, lG, lH, am)
	a = m.M
	if lI < fT {
		p = fT
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fV {
		v = b
		goto e
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fW
	if fW != 0 {
		v = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	v = b
	goto e
an:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT != 0 {
		v = q
		goto e
	}
	lU = m.G1
	lV = m.G3
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	m.Env.PyErr_SetString(m, lW, lU+66850)
	a = m.M
	v = q
	goto e
ap:
	gk = 0
	goto aq
}
func Fn7319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ij, b, dn, ik, bD, do, ch, dp, ci, dq, cj, il, im, ck, dr, cl int32
	var ds, bE, in, io, ip, cm, iq, ir, dt, cn, co, du, is, dv, dw, cp int32
	var az, aA, it, iu, iv, iw, dx, dy, j, l, ix, cq, iy, aY, dz, dA int32
	var iz, iA, iB, dB, Z, iC, dC, iD, dD, iE, iF, n, ag, dE, dF, dG int32
	var iG, dH, iH, dI, iI, iJ, aB, iK, iL, H, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, cr, iM, iN, h, dR, cs, dS, dT, dU, am, dV, dW, iO, iP int32
	var bF, k, dX, dY, aZ, dZ, iQ, ct, iR, a0, d0, d1, iS, iT, iU, d2 int32
	var aa, iV, iW, cu, cv, d3, d4, d5, d6, a1, d7, d8, aC, iX, d9, an int32
	var ea, eb, ec, ed, iY, ee, iZ, ef, i0, i1, eg, eh, ei, ej, ek, i2 int32
	var cw, i3, a2, el, em, i4, i5, i6, en, ab, i7, i8, cx, cy, eo, ep int32
	var eq, er, a3, es, et, aD, i9, eu, ao, ev, ew, ex, ey, ja, ez, jb int32
	var eA, jc, jd, eB, eC, eD, eE, eF, cz, je, jf, z, eG, eH, eI, jg int32
	var jh, eJ, eK, eL, eM, eN, bG, cA, cB, cC, aE, ji, eO, a4, jj, cD int32
	var bH, bI, bJ, eP, bK, e, a5, eQ, jk, jl, jm, eR, a6, g, aF, aG int32
	var aH, f, i, p, A, ah, jn, jo, eS, jp, cE, eT, cF, eU, eV, cG int32
	var cH, eW, eX, jq, jr, js, eY, eZ, jt, e0, ju, e1, jv, jw, C, e2 int32
	var e3, e4, jx, jy, bL, e5, cI, e6, e7, e8, e9, fa, jz, fb, jA, fc int32
	var jB, jC, D, fd, fe, ff, jD, jE, bM, fg, cJ, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, d, ai, fq, fr, fs, ft, jF, jG, c, fu, fv, a7 int32
	var fw, fx, fy, fz, jH, jI, I, fA, fB, jJ, jK, jL, jM, fC, fD, fE int32
	var fF, fG, fH, fI, jN, jO, aI, fJ, fK, cK, bN, J, fL, fM, fN, fO int32
	var jP, jQ, aJ, fP, cL, fQ, fR, fS, cM, B, fT, fU, fV, fW, fX, jR int32
	var cN, jS, a8, fY, fZ, jT, jU, jV, f0, ac, jW, f1, jX, f2, jY, jZ int32
	var ad, f3, f4, j0, j1, cO, cP, f5, f6, f7, f8, aK, f9, a9, ga, gb int32
	var E, gc, gd, ge, gf, cQ, gg, gh, j2, gi, j3, gj, j4, j5, K, bO int32
	var gk, gl, gm, gn, j6, j7, j8, j9, o, gp, gq, gr, ka, kb, L, gs int32
	var gt, kc, kd, gu, bP, gv, ke, kf, kg, kh, bQ, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, ki, ba, kj, kk, cR, kl, km, kn, ko, gF, ae, kp int32
	var kq, kr, ks, kt, cS, gG, gH, gI, gJ, gK, gL, gM, gN, ku, kv, aL int32
	var gO, gP, cT, N, gQ, gR, gS, gT, kw, kx, aM, gU, cU, gV, gW, gX int32
	var gY, bR, F, gZ, g0, cV, cW, ky, kz, aj, kA, g1, kB, g2, kC, kD int32
	var af, g3, g4, kE, kF, cX, cY, g5, g6, g7, g8, g9, ha, cZ, bb, ak int32
	var hb, hc, kG, hd, kH, he, kI, kJ, ap, aN, hf, hg, hh, kK, kL, aO int32
	var hi, hj, kM, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, aP, c0 int32
	var c1, c2, al, aq, ar, as, at, au, av, aw, ax, hv, hw, bc, bd, be int32
	var bf, bg, bh, bi, bj, hx, hy, aQ, aR, aS, aT, aU, aV, aW, c3, c4 int32
	var c5, c6, c7, c8, c9, bk, bl, bm, bn, bo, bp, bq, br, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, hz, hA, hB, O, P, Q, R, S, T, U, V int32
	var W, X, Y, G, hC, hD, b0, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, da, db, dc, dd, de, df, dg, dh, di, dj, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, hQ, hR, dk, dl, dm, cb, hS, hT, aX int32
	var q, r, s, t, u, v, w, x, y, hU, bs, bt, ay, bu, bv, bw int32
	var bx, by, bz, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int32
	var h8, cc, h9, ia, cd, ib, ic, bA, ce, kN, kO, kP, cf, id, ie, cg int32
	var ig, ih, ii, bB, bC int32
	var kQ int64
	_, _ = ip, kP
	ij = m.G0
	b = ij - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	dn = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ik
	kQ = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kQ
	if l3 == 0 {
		goto S
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD < 0 {
		goto h
	}
	if bD == 0 {
		goto S
	}
	do = l1 + l2<<2
	switch l2 {
	case 0:
		goto a6
	case 1:
		goto T
	case 2:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bE + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE + 24961
	in = m.G10
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, bE+94797, b)
	a = m.M
i:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cg == 0 {
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ig {
		goto q
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ih
	if ih != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
q:
	ii = m.G1
	Fn7008(m, ii+72137, 881, ii+4278)
	a = m.M
	bB = 0
	bC = b
j:
	m.G0 = bC + 80
	return bB
h:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cf == 0 {
		goto i
	}
	id = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < id {
		goto i
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ie
	if ie != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce + 24961
	kN = m.G10
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, ce+94797, b+32)
	a = m.M
	goto h
a9:
	bA = az + 2
	goto d
ba:
	bA = az + 3
	goto d
k:
	dy = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ix = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[248])))
	cq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[249])))
	iy = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ix, cq, iy)
	a = m.M
	if aY == 0 {
		goto bb
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dz {
		Z = aY
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dz + 1
	Z = aY
U:
	iC = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[250])))
	iD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if dD == 0 {
		goto bc
	}
	iE = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, Z, dC)
	a = m.M
	n = iE
bd:
	if n != 0 {
		goto be
	}
	ag = 0
	b0 = Z
	hE = ag
	hF = ag
	hG = b
	hH = ag
	hI = ag
	hJ = ag
	hK = 890
	hL = ag
	hM = ag
	hN = ag
bf:
	hO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hO {
		goto V
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hP
	if hP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
V:
	da = hE
	db = hF
	dc = hG
	dd = hH
	de = hI
	df = hJ
	dg = hL
	dh = hK
	di = hM
	dj = hN
bg:
	if db == 0 {
		q = da
		r = dc
		s = dd
		t = de
		u = df
		v = dg
		w = dh
		x = di
		y = dj
		goto a
	}
	b1 = da
	b2 = db
	b3 = dc
	b4 = dd
	b5 = de
	b6 = df
	b7 = dg
	b8 = dh
	b9 = di
	ca = dj
bh:
	hQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hQ {
		q = b1
		r = b3
		s = b4
		t = b5
		u = b6
		v = b7
		w = b8
		x = b9
		y = ca
		goto a
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hR
	if hR != 0 {
		q = b1
		r = b3
		s = b4
		t = b5
		u = b6
		v = b7
		w = b8
		x = b9
		y = ca
		goto a
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	q = b1
	r = b3
	s = b4
	t = b5
	u = b6
	v = b7
	w = b8
	x = b9
	y = ca
a:
	hU = m.G1
	Fn7008(m, hU+72137, w, hU+4278)
	a = m.M
	bs = q
	bt = 0
	ay = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = x
	bz = y
bi:
	if bx == 0 {
		goto r
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hV {
		goto r
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hW
	if hW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
r:
	if bv == 0 {
		goto s
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hX {
		goto s
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hY
	if hY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	if bu == 0 {
		goto t
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hZ {
		goto t
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h0
	if h0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
t:
	if bs == 0 {
		goto u
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h1 {
		goto u
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = h2
	if h2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h3 {
		goto v
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h4
	if h4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	if bz == 0 {
		goto w
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h5 {
		goto w
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h6
	if h6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	if bw == 0 {
		goto x
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h7 {
		goto x
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h8
	if h8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if cc == 0 {
		goto y
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h9 {
		goto y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ia
	if ia != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
y:
	cd = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if cd == 0 {
		bB = bt
		bC = ay
		goto j
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ib {
		bB = bt
		bC = ay
		goto j
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ic
	if ic != 0 {
		bB = bt
		bC = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	bB = bt
	bC = ay
	goto j
W:
	dt = (2 - l2) & 3
	if dt == 0 {
		cp = l2
		goto bj
	}
	cn = l2
	co = b + 72 + l2<<2
	du = dt
bk:
	is = *(*int32)(unsafe.Add(a, uint32(co)))
	if is == 0 {
		bA = cn
		goto d
	}
	dv = cn + 1
	dw = du + -1
	if dw != 0 {
		cn = dv
		co = co + 4
		du = dw
		goto bk
	}
	cp = dv
bj:
	if uint32(l2+1) < 3 {
		goto k
	}
	az = cp
	aA = b + 72 + cp<<2
bl:
	it = *(*int32)(unsafe.Add(a, uint32(aA)))
	if it == 0 {
		bA = az
		goto d
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if iu != 0 {
		goto bm
	}
	bA = az + 1
	goto d
a6:
	cm = 0
	iq = m.G1
	ir = Fn7196(m, l3, do, b+56, cm, b+72, l2, bD, iq+74495, cm)
	a = m.M
	if ir < cm {
		goto h
	}
	goto W
S:
	if l2 != 2 {
		goto a8
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dr {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dr + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ds {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ds + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	goto k
T:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dq {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dq + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = 0
	il = m.G1
	im = Fn7196(m, l3, do, b+56, cj, b+72, l2, bD, il+74495, cj)
	a = m.M
	if im < cj {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto W
a7:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	goto T
bm:
	iv = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	if iv == 0 {
		goto a9
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if iw == 0 {
		goto ba
	}
	dx = az + 4
	if dx != 2 {
		az = dx
		aA = aA + 16
		goto bl
	}
	goto k
X:
	aX = 0
	q = aX
	r = b
	s = aX
	t = aX
	u = hS
	v = aX
	w = hT
	x = aX
	y = aX
	goto a
Y:
	hS = 0
	hT = 890
	goto X
bb:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto br
	}
	iz = m.G15
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, dA, iA)
	a = m.M
	if iB == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	dB = Fn7015(m, cq)
	a = m.M
	if dB == 0 {
		goto Y
	}
	Z = dB
	goto U
bc:
	iF = m.Env.PyObject_GetAttr(m, Z, dC)
	a = m.M
	n = iF
	goto bd
z:
	cb = 0
	q = cb
	r = b
	s = cb
	t = k
	u = dl
	v = h
	w = dm
	x = cb
	y = cb
	goto a
A:
	dl = dk
	dm = 892
	goto z
B:
	dl = 0
	dm = 893
	goto z
be:
	dE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dE {
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dF
	if dF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
bs:
	iG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[251])))
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dI == 0 {
		goto bt
	}
	iI = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, j, dH)
	a = m.M
	aB = iI
bu:
	if aB == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	H = m.Env.PyObject_VectorcallMethod(m, iL, b+56, int32(-2147483646), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dL {
		goto ab
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dM
	if dM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ab:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	dP = 890
	if H != 0 {
		goto bw
	}
	hS = 0
	hT = dP
	goto X
bt:
	iJ = m.Env.PyObject_GetAttr(m, j, dH)
	a = m.M
	aB = iJ
	goto bu
b:
	hC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hC {
		goto ad
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hD
	if hD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if O == 0 {
		da = P
		db = Q
		dc = R
		dd = S
		de = T
		df = U
		dg = W
		dh = V
		di = X
		dj = Y
		goto bg
	}
	b0 = O
	hE = P
	hF = Q
	hG = R
	hH = S
	hI = T
	hJ = U
	hK = V
	hL = W
	hM = X
	hN = Y
	goto bf
ae:
	O = hz
	P = c
	Q = hA
	R = b
	S = d
	T = k
	U = g
	V = hB
	W = h
	X = i
	Y = f
	G = e
	goto b
l:
	O = bS
	P = bT
	Q = 0
	R = b
	S = bU
	T = k
	U = bV
	V = bW
	W = h
	X = bX
	Y = bY
	G = bZ
	goto b
e:
	bS = bk
	bT = bm
	bU = bq
	bV = bl
	bW = bn
	bX = bo
	bY = bp
	bZ = br
	goto l
C:
	bk = 0
	bl = c3
	bm = c4
	bn = c5
	bo = c6
	bp = c7
	bq = c8
	br = c9
	goto e
f:
	if aW != 0 {
		c3 = aQ
		c4 = aR
		c5 = aS
		c6 = aT
		c7 = aU
		c8 = aV
		c9 = aW
		goto C
	}
	q = aR
	r = b
	s = aV
	t = k
	u = aQ
	v = h
	w = aS
	x = aT
	y = aU
	goto a
D:
	hx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hx {
		aQ = bc
		aR = bd
		aS = be
		aT = bf
		aU = bg
		aV = bh
		aW = bi
		goto f
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hy
	if hy != 0 {
		aQ = bc
		aR = bd
		aS = be
		aT = bf
		aU = bg
		aV = bh
		aW = bi
		goto f
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aQ = bc
	aR = bd
	aS = be
	aT = bf
	aU = bg
	aV = bh
	aW = bi
	goto f
c:
	hv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hv {
		goto af
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hw
	if hw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	if ax == 0 {
		aQ = aq
		aR = ar
		aS = as
		aT = at
		aU = au
		aV = av
		aW = aw
		goto f
	}
	bc = aq
	bd = ar
	be = as
	bf = at
	bg = au
	bh = av
	bi = aw
	bj = ax
	goto D
E:
	bS = c0
	bT = c
	bU = d
	bV = g
	bW = c1
	bX = c2
	bY = f
	bZ = e
	goto l
ag:
	c0 = 0
	c1 = 900
	c2 = B
	goto E
bv:
	ht = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ht {
		goto ah
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hu
	if hu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	aP = 0
	b1 = aP
	b2 = n
	b3 = b
	b4 = aP
	b5 = aP
	b6 = 0
	b7 = aP
	b8 = 890
	b9 = aP
	ca = aP
	goto bh
bw:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ + 1
bx:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	h = m.Env.PyObject_VectorcallMethod(m, iN, b+56, int32(-2147483647), cr)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dR {
		goto F
	}
	cs = dR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cs
	if cs != 0 {
		dT = cs
		goto by
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS
by:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	am = 0
	if h == am {
		q = am
		r = b
		s = am
		t = am
		u = cr
		v = am
		w = dP
		x = am
		y = am
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dV + 1
bz:
	dW = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bF = 0
	k = m.Env.PyObject_VectorcallMethod(m, iP, b+56, int32(-2147483646), bF)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto ai
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	if k == 0 {
		aZ = 0
		q = aZ
		r = b
		s = aZ
		t = aZ
		u = bF
		v = h
		w = 891
		x = aZ
		y = aZ
		goto a
	}
	dZ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[248])))
	ct = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[256])))
	iR = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, ct, iR)
	a = m.M
	if a0 == 0 {
		goto bA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d0 {
		aa = a0
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = d0 + 1
	aa = a0
aj:
	iV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iW = m.G21
	if iV == iW {
		goto bB
	}
	a1 = aa
	d7 = -2147483647
	d8 = b + 60
	aC = 0
bC:
	iX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	d9 = 0
	an = Fn7000(m, a1, d8, d7, d9)
	a = m.M
	if aC == d9 {
		goto G
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ec {
		goto ak
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ed
	if ed != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ak:
	if an != 0 {
		goto bD
	}
	dk = 0
	goto A
bA:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bE
	}
	iS = m.G15
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, d1, iT)
	a = m.M
	if iU == 0 {
		dk = bF
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	d2 = Fn7015(m, ct)
	a = m.M
	if d2 == 0 {
		dk = bF
		goto A
	}
	aa = d2
	goto aj
bB:
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d3 + 1
bF:
	d4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d4 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d4 + 1
bG:
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d5 {
		goto al
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d6
	if d6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	a1 = cu
	d7 = 2
	d8 = b + 56
	aC = cv
	goto bC
bD:
	iY = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[257])))
	iZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iZ)+76))
	if ef == 0 {
		goto bH
	}
	i0 = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, l, ee, an)
	a = m.M
	eg = i0
bI:
	eh = 0
	if eh <= eg {
		goto bJ
	}
	cA = an
	cB = 892
	cC = eh
am:
	aE = 0
	al = cA
	aq = aE
	ar = aE
	as = cB
	at = aE
	au = aE
	av = cC
	aw = aE
	ax = aE
	goto c
bH:
	i1 = m.Env.PyObject_SetAttr(m, l, ee, an)
	a = m.M
	eg = i1
	goto bI
m:
	eQ = b + 60
	jk = m.G5
	jl = m.G11
	jm = m.G12
	eR = base.B2i32(k == jm)
	a6 = 0
	g = a6
	aF = a6
	aG = a6
	aH = bK
	f = a6
	i = a6
g:
	p = aF
	A = aG
	ah = aH
an:
	if a5 != 0 {
		goto bK
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jo = m.G30
	eS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jn != jo {
		goto bL
	}
	if eS <= ah {
		goto n
	}
	jp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(jp+ah<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eT < 1073741824 {
		eV = eT
		cG = cE
		goto ao
	}
	cH = cE
ap:
	d = cH
	ai = ah + 1
bM:
	if A == 0 {
		goto H
	}
	fq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fq {
		goto H
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fr
	if fr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fs {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fs + 1
bN:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ft
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, jG, b+56, int32(-2147483647), ft)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	a7 = 0
	if c != 0 {
		goto bO
	}
	bS = a7
	bT = p
	bU = d
	bV = g
	bW = 896
	bX = i
	bY = f
	bZ = e
	goto l
ar:
	if 1073741823 < cD {
		bK = bH
		e = bI
		a5 = bJ
		goto m
	}
	eP = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		bK = bH
		e = bI
		a5 = bJ
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bK = bH
	e = bI
	a5 = bJ
	goto m
bP:
	ji = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	if eO != 0 {
		goto bQ
	}
	a4 = 0
	al = z
	aq = a4
	ar = a4
	as = eM
	at = a4
	au = a4
	av = eN
	aw = bG
	ax = a4
	goto c
bJ:
	ei = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ei {
		goto as
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ej
	if ej != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
as:
	ek = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[248])))
	cw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[256])))
	i3 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, i2, cw, i3)
	a = m.M
	if a2 == 0 {
		goto bR
	}
	el = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < el {
		ab = a2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = el + 1
	ab = a2
at:
	i7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i8 = m.G21
	if i7 == i8 {
		goto bS
	}
	a3 = ab
	es = -2147483647
	et = b + 60
	aD = 0
bT:
	i9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	eu = 0
	ao = Fn7000(m, a3, et, es, eu)
	a = m.M
	if aD == eu {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	ex = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ex {
		goto au
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ey
	if ey != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
au:
	if ao == 0 {
		goto B
	}
	ja = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[258])))
	jb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jb)+76))
	if eA == 0 {
		goto bU
	}
	jc = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, l, ez, ao)
	a = m.M
	eB = jc
bV:
	eC = 0
	if eC <= eB {
		goto bW
	}
	cA = ao
	cB = 893
	cC = eC
	goto am
bR:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto bX
	}
	i4 = m.G15
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, em, i5)
	a = m.M
	if i6 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	en = Fn7015(m, cw)
	a = m.M
	if en == 0 {
		goto B
	}
	ab = en
	goto at
bS:
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eo {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eo + 1
bY:
	ep = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ep {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ep + 1
bZ:
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	a3 = cx
	es = 2
	et = b + 56
	aD = cy
	goto bT
bU:
	jd = m.Env.PyObject_SetAttr(m, l, ez, ao)
	a = m.M
	eB = jd
	goto bV
bW:
	eD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eD {
		goto aw
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eE
	if eE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eF + 1
b0:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	z = m.Env.PyObject_VectorcallMethod(m, jf, b+56, int32(-2147483647), cz)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	if z == 0 {
		dl = cz
		dm = 895
		goto z
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jg = m.G30
	if eI == jg {
		goto b1
	}
	jh = m.G31
	if eI != jh {
		goto b2
	}
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if eJ <= 1073741823 {
		goto b3
	}
	bK = 0
	e = z
	a5 = 0
	goto m
b2:
	eM = 895
	eN = 0
	bG = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if bG != 0 {
		goto bP
	}
	cA = z
	cB = eM
	cC = eN
	goto am
b3:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	eL = 0
	cD = eK
	bH = eL
	bI = z
	bJ = eL
	goto ar
bQ:
	jj = *(*int32)(unsafe.Add(a, uint32(z)))
	cD = jj
	bH = -1
	bI = bG
	bJ = eO
	goto ar
ay:
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	g = hp
	aF = c
	aG = d
	aH = ai
	f = hq
	i = hs
	goto g
b4:
	gM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gM {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gM + 1
b5:
	gN = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aL = m.Env.PyObject_VectorcallMethod(m, kv, b+56, int32(-2147483646), int32(0))
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gO {
		goto az
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gP
	if gP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	if aL != 0 {
		goto b6
	}
	bk = a7
	bl = g
	bm = c
	bn = 903
	bo = i
	bp = f
	bq = d
	br = e
	goto e
n:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	jt = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[257])))
	ju = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if e1 == 0 {
		goto b7
	}
	jv = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, l, e0)
	a = m.M
	C = jv
b8:
	e2 = 907
	if C != 0 {
		goto b9
	}
	q = p
	r = b
	s = A
	t = k
	u = g
	v = h
	w = e2
	x = i
	y = f
	goto a
bK:
	eW = m.T0[a5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if eW != 0 {
		d = eW
		ai = ah
		goto bM
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto n
	}
	jq = m.G25
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = Fn7031(m, eX, jr)
	a = m.M
	if js != 0 {
		goto ca
	}
	bS = 0
	bT = p
	bU = A
	bV = g
	bW = 895
	bX = i
	bY = f
	bZ = e
	goto l
ao:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eV + 1
	cH = cG
	goto ap
bL:
	if eS <= ah {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e+16+ah<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eU {
		cH = cF
		goto ap
	}
	eV = eU
	cG = cF
	goto ao
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
b7:
	jw = m.Env.PyObject_GetAttr(m, l, e0)
	a = m.M
	C = jw
	goto b8
b9:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e3 + 1
cb:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	bL = m.Env.PyObject_VectorcallMethod(m, jy, b+56, int32(-2147483647), e4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto J
	}
	cI = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		e7 = cI
		goto cc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto J
	}
	e7 = e6
cc:
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e8
	if e8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if bL == 0 {
		q = p
		r = b
		s = A
		t = k
		u = g
		v = h
		w = e2
		x = i
		y = f
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aB:
	jz = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[258])))
	jA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if fc == 0 {
		goto cd
	}
	jB = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, l, fb)
	a = m.M
	D = jB
ce:
	fd = 908
	if D != 0 {
		goto cf
	}
	q = p
	r = b
	s = A
	t = k
	u = g
	v = h
	w = fd
	x = i
	y = f
	goto a
cd:
	jC = m.Env.PyObject_GetAttr(m, l, fb)
	a = m.M
	D = jC
	goto ce
cf:
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fe + 1
cg:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	bM = m.Env.PyObject_VectorcallMethod(m, jE, b+56, int32(-2147483647), ff)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fg {
		goto K
	}
	cJ = fg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		fi = cJ
		goto ch
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto K
	}
	fi = fh
ch:
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if bM == 0 {
		q = p
		r = b
		s = A
		t = k
		u = g
		v = h
		w = fd
		x = i
		y = f
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fk {
		goto aC
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fl
	if fl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aC:
	fm = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < fn {
		fp = fm
		goto ci
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = fn + 1
	fp = fo
ci:
	bs = p
	bt = fp
	ay = b
	bu = A
	bv = k
	bw = g
	bx = h
	by = i
	bz = f
	goto bi
bO:
	if p == 0 {
		goto L
	}
	fw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fw {
		goto L
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fx
	if fx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fy + 1
cj:
	fz = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	I = m.Env.PyObject_VectorcallMethod(m, jI, b+56, int32(-2147483646), int32(0))
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto aD
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I == 0 {
		bk = a7
		bl = g
		bm = c
		bn = 897
		bo = i
		bp = f
		bq = d
		br = e
		goto e
	}
	jJ = m.G12
	if I == jJ {
		goto aE
	}
	jK = m.G11
	if I == jK {
		goto aE
	}
	jL = m.G5
	if I != jL {
		goto ck
	}
aE:
	jM = m.G12
	fE = base.B2i32(I == jM)
cl:
	fF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fF {
		goto aF
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fG
	if fG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	if fE == 0 {
		goto cm
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fH + 1
cn:
	fI = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, jO, b+56, int32(-2147483646), int32(0))
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto aG
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fK
	if fK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	cK = 899
	if aI == 0 {
		bk = a7
		bl = g
		bm = c
		bn = cK
		bo = i
		bp = f
		bq = d
		br = e
		goto e
	}
	bN = 0
	J = Fn7266(m, aI, bN, bN)
	a = m.M
	if J == bN {
		hz = bN
		hA = aI
		hB = cK
		goto ae
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fL {
		goto aH
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fM
	if fM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aH:
	fN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fN {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fN + 1
co:
	fO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	aJ = m.Env.PyObject_VectorcallMethod(m, jQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto M
	}
	cL = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cL
	if cL != 0 {
		fR = cL
		goto cp
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fQ {
		goto M
	}
	fR = fQ
cp:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fS
	if fS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if aJ == 0 {
		c3 = g
		c4 = c
		c5 = cK
		c6 = i
		c7 = f
		c8 = d
		c9 = e
		goto C
	}
	cM = 0
	B = Fn7266(m, aJ, cM, cM)
	a = m.M
	if B != 0 {
		goto cq
	}
	al = aJ
	aq = g
	ar = c
	as = 899
	at = i
	au = f
	av = d
	aw = e
	ax = cM
	goto c
ck:
	fC = 0
	fD = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fC <= fD {
		fE = fD
		goto cl
	}
	al = I
	aq = g
	ar = c
	as = 897
	at = i
	au = f
	av = d
	aw = e
	ax = fC
	goto c
cm:
	if eR|(base.B2i32(k == jl)|base.B2i32(k == jk)) != 0 {
		gE = eR
		goto aI
	}
	gC = 0
	gD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gC <= gD {
		gE = gD
		goto aI
	}
	gJ = gC
	gK = 902
cr:
	O = 0
	P = c
	Q = gJ
	R = b
	S = d
	T = k
	U = g
	V = gK
	W = h
	X = i
	Y = f
	G = e
	goto b
cq:
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fT {
		goto aJ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fU
	if fU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aJ:
	if i == 0 {
		goto N
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fV {
		goto N
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fW
	if fW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	fX = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[248])))
	cN = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[266])))
	jS = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cN, jS)
	a = m.M
	if a8 == 0 {
		goto cs
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fY {
		ac = a8
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fY + 1
	ac = a8
aK:
	jW = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[267])))
	jX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if f2 == 0 {
		goto ct
	}
	jY = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, ac, f1)
	a = m.M
	ad = jY
cu:
	if ad != 0 {
		goto cv
	}
	bc = g
	bd = c
	be = 900
	bf = B
	bg = f
	bh = d
	bi = e
	bj = ac
	goto D
cs:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto cw
	}
	jT = m.G15
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, fZ, jU)
	a = m.M
	if jV == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	f0 = Fn7015(m, cN)
	a = m.M
	if f0 == 0 {
		goto ag
	}
	ac = f0
	goto aK
ct:
	jZ = m.Env.PyObject_GetAttr(m, ac, f1)
	a = m.M
	ad = jZ
	goto cu
cv:
	f3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f3 {
		goto aL
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f4
	if f4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	j0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j1 = m.G21
	if j0 == j1 {
		goto cx
	}
	aK = 0
	f9 = eQ
	a9 = ad
	ga = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	gb = 0
	E = Fn7000(m, a9, f9, ga, gb)
	a = m.M
	if aK == gb {
		goto O
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gc {
		goto O
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gd
	if gd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	ge = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aM:
	cQ = 0
	if E != 0 {
		goto cz
	}
	O = 0
	P = c
	Q = cQ
	R = b
	S = d
	T = k
	U = g
	V = 900
	W = h
	X = B
	Y = f
	G = e
	goto b
cx:
	cO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < f5 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = f5 + 1
cA:
	f6 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < f6 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = f6 + 1
cB:
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto aN
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	aK = cP
	f9 = b + 56
	a9 = cO
	ga = 2
	goto cy
cz:
	if f == 0 {
		goto P
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gg {
		goto P
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gh
	if gh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	j2 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[257])))
	j3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if gj == 0 {
		goto cC
	}
	j4 = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, l, gi)
	a = m.M
	K = j4
cD:
	bO = 901
	if K != 0 {
		goto cE
	}
	O = 0
	P = c
	Q = cQ
	R = b
	S = d
	T = k
	U = g
	V = bO
	W = h
	X = B
	Y = E
	G = e
	goto b
cC:
	j5 = m.Env.PyObject_GetAttr(m, l, gi)
	a = m.M
	K = j5
	goto cD
cE:
	gk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+52))
	gm = *(*int32)(unsafe.Add(a, uint32(gk)+56))
	if gm == 0 {
		goto aO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if gn == 0 {
		goto aO
	}
	j6 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, K, E)
	a = m.M
	o = j6
aP:
	if o != 0 {
		goto cF
	}
	O = K
	P = c
	Q = cQ
	R = b
	S = d
	T = k
	U = g
	V = bO
	W = h
	X = B
	Y = E
	G = e
	goto b
aO:
	if gl == 0 {
		goto cG
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	if j7 != 0 {
		j8 = Fn7320(m, K, E)
		a = m.M
		o = j8
		goto aP
	}
cG:
	j9 = Fn7321(m, K, E)
	a = m.M
	o = j9
	goto aP
cF:
	gp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gp {
		goto aQ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gq
	if gq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	gr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gr {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gr + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	L = m.Env.PyObject_VectorcallMethod(m, kb, b+56, int32(-2147483646), int32(0))
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gs {
		goto aR
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gt
	if gt != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	if L == 0 {
		O = 0
		P = c
		Q = o
		R = b
		S = d
		T = k
		U = g
		V = bO
		W = h
		X = B
		Y = E
		G = e
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kd = m.G30
	if kc != kd {
		goto cI
	}
	gu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gu <= bP {
		goto aS
	}
	if bP <= gu>>1 {
		goto aS
	}
	gv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gv {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gv + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bP + 1
	ke = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(ke+bP<<2))) = L
o:
	gy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gy {
		goto aT
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gz
	if gz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	gA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gA {
		aF = c
		aG = d
		aH = ai
		f = E
		i = B
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gB
	if gB != 0 {
		aF = c
		aG = d
		aH = ai
		f = E
		i = B
		goto g
	}
	hp = g
	hq = E
	hr = L
	hs = B
	goto ay
cK:
	gw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gw {
		goto o
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gx
	if gx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto o
aU:
	O = L
	P = c
	Q = o
	R = b
	S = d
	T = k
	U = g
	V = bO
	W = h
	X = B
	Y = E
	G = e
	goto b
cI:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bQ = m.Env.PyObject_VectorcallMethod(m, kh, b+56, int32(-2147483646), int32(0))
	a = m.M
	if bQ != 0 {
		goto cK
	}
	goto aU
aS:
	kf = m.Env.PyList_Append(m, o, L)
	a = m.M
	if kf < 0 {
		goto aU
	}
	goto o
p:
	goto b4
aV:
	if gL == 0 {
		p = c
		A = d
		ah = ai
		goto an
	}
	goto p
aI:
	if gE == 0 {
		p = c
		A = d
		ah = ai
		goto an
	}
	ki = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[270])))
	kj = m.G5
	if ba != kj {
		goto cL
	}
	kk = m.G5
	if c == kk {
		goto p
	}
Q:
	gF = 902
	ae = m.Env.PyObject_RichCompare(m, c, ba, int32(2))
	a = m.M
	if ae == 0 {
		bk = a7
		bl = g
		bm = c
		bn = gF
		bo = i
		bp = f
		bq = d
		br = e
		goto e
	}
	kp = m.G12
	if ae == kp {
		goto aW
	}
	kq = m.G11
	if ae == kq {
		goto aW
	}
	kr = m.G5
	if ae != kr {
		goto cM
	}
aW:
	ks = m.G12
	cS = base.B2i32(ae == ks)
cN:
	gG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	gI = 0
	if gI <= cS {
		gL = cS
		goto aV
	}
	gJ = gI
	gK = gF
	goto cr
cL:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kl = m.G33
	if cR == kl {
		goto Q
	}
	km = m.G34
	if cR != km {
		goto cO
	}
	if c == ba {
		goto p
	}
	goto Q
cO:
	kn = m.G20
	if cR != kn {
		goto Q
	}
	if c == ba {
		goto p
	}
	ko = m.Env.PyUnicode_Equal(m, c, ba)
	a = m.M
	gL = base.B2i32(ko != 0)
	goto aV
cM:
	kt = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	cS = kt
	goto cN
b6:
	cT = 0
	N = Fn7266(m, aL, cT, cT)
	a = m.M
	if N == 0 {
		al = aL
		aq = g
		ar = c
		as = 903
		at = i
		au = f
		av = d
		aw = e
		ax = cT
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gQ {
		goto aY
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gR
	if gR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	gS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gS {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gS + 1
cP:
	gT = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	aM = m.Env.PyObject_VectorcallMethod(m, kx, b+56, int32(-2147483646), int32(0))
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gU {
		goto R
	}
	cU = gU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cU
	if cU != 0 {
		gW = cU
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gV {
		goto R
	}
	gW = gV
cQ:
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gX
	if gX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	gY = 903
	if aM == 0 {
		c3 = g
		c4 = c
		c5 = gY
		c6 = i
		c7 = f
		c8 = d
		c9 = e
		goto C
	}
	bR = 0
	F = Fn7266(m, aM, bR, bR)
	a = m.M
	if F == bR {
		hz = aM
		hA = bR
		hB = gY
		goto ae
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gZ {
		goto aZ
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g0
	if g0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aZ:
	Fn6965(m, i)
	a = m.M
	cV = 904
	cW = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[266])))
	aj = Fn7002(m, kz)
	a = m.M
	if aj == cW {
		c0 = cW
		c1 = cV
		c2 = F
		goto E
	}
	kA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[271])))
	kB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if g2 == 0 {
		goto cR
	}
	kC = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, aj, g1)
	a = m.M
	af = kC
cS:
	if af != 0 {
		goto cT
	}
	O = cW
	P = c
	Q = aj
	R = b
	S = d
	T = k
	U = g
	V = cV
	W = h
	X = F
	Y = f
	G = e
	goto b
cR:
	kD = m.Env.PyObject_GetAttr(m, aj, g1)
	a = m.M
	af = kD
	goto cS
cT:
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g3 {
		goto a0
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g4
	if g4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a0:
	kE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kF = m.G21
	if kE == kF {
		goto cU
	}
	g9 = -2147483647
	ha = eQ
	cZ = 0
	bb = af
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	ak = Fn7000(m, bb, ha, g9, 0)
	a = m.M
	Fn6965(m, cZ)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hb {
		goto a1
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hc
	if hc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a1:
	if ak != 0 {
		goto cW
	}
	c0 = 0
	c1 = cV
	c2 = F
	goto E
cU:
	cX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < g5 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = g5 + 1
cX:
	g6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < g6 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = g6 + 1
cY:
	g7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g7 {
		goto a2
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g8
	if g8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a2:
	g9 = 2
	ha = b + 56
	cZ = cY
	bb = cX
	goto cV
cW:
	Fn6965(m, g)
	a = m.M
	kG = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[258])))
	kH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	he = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if he == 0 {
		goto cZ
	}
	kI = m.T0[he].(func(*base.Module, int32, int32) int32)(m, l, hd)
	a = m.M
	ap = kI
c0:
	if ap != 0 {
		goto c1
	}
	aQ = ak
	aR = c
	aS = 905
	aT = F
	aU = f
	aV = d
	aW = e
	goto f
cZ:
	kJ = m.Env.PyObject_GetAttr(m, l, hd)
	a = m.M
	ap = kJ
	goto c0
c1:
	aN = Fn7322(m, ap, ak)
	a = m.M
	if aN == 0 {
		bc = ak
		bd = c
		be = 905
		bf = F
		bg = f
		bh = d
		bi = e
		bj = ap
		goto D
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hf {
		goto a3
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hg
	if hg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hh + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aO = m.Env.PyObject_VectorcallMethod(m, kL, b+56, int32(-2147483646), int32(0))
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hi {
		goto a4
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hj
	if hj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	if aO != 0 {
		goto c3
	}
	hk = 0
c4:
	al = aN
	aq = ak
	ar = c
	as = 905
	at = F
	au = f
	av = d
	aw = e
	ax = hk
	goto c
c5:
	hl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hl {
		goto a5
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hm
	if hm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a5:
	hn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hn {
		g = ak
		aF = c
		aG = d
		aH = ai
		i = F
		goto g
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ho
	if ho != 0 {
		g = ak
		aF = c
		aG = d
		aH = ai
		i = F
		goto g
	}
	hp = ak
	hq = f
	hr = aO
	hs = F
	goto ay
c3:
	kM = Fn7323(m, aN, aO)
	a = m.M
	if kM != -1 {
		goto c5
	}
	hk = aO
	goto c4
}
func Fn8963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, cL, gr, bP, bQ, cM, bR, cN, gs, gt, cO, gu, cP, gv, cQ int32
	var bS, gw, bk, gx, gy, gz, bl, cR, cS, bm, cT, bT, bU, cU, gA, cV int32
	var gB, cW, W, l, cX, cY, gC, bV, gD, aP, cZ, aJ, gE, c0, c1, c2 int32
	var gF, gG, gH, bn, c3, c4, c5, c6, gI, gJ, gK, c7, af, gL, gM, bW int32
	var bX, c8, c9, da, db, aK, aQ, dc, dd, de, i, df, dg, dh, di, aR int32
	var gN, gO, gP, dj, gQ, dk, dl, dm, gR, aS, gS, gT, gU, gV, dn, do int32
	var dp, dq, bY, dr, ds, bZ, dt, du, dv, dw, gW, ag, dx, dy, dz, dA int32
	var gX, gY, gZ, g0, j, dB, dC, g1, dD, dE, dF, g2, aT, g3, g4, g5 int32
	var g6, dG, dH, dI, dJ, b0, dK, dL, b1, dM, dN, dO, dP, g7, ah, dQ int32
	var dR, dS, dT, g8, g9, ha, hb, c, aL, dU, dV, hc, hd, he, hf, dW int32
	var dX, dY, bo, dZ, d0, hg, b2, d1, hh, hi, d2, aU, d3, p, d4, hj int32
	var d5, hk, hl, hm, hn, aV, b3, d6, d7, ho, d8, hp, hq, hr, hs, ht int32
	var d9, hu, ea, hv, aW, hw, eb, aX, ec, ed, ee, an, hx, hy, q, ef int32
	var eg, aY, eh, ei, b4, hz, aZ, ej, a0, ek, el, hA, bp, em, en, eo int32
	var ep, eq, hB, b5, er, hC, hD, es, ai, g, f, hE, b6, et, hF, hG int32
	var k, b7, d, eu, hH, b8, hI, a1, ev, ew, hJ, hK, hL, ex, aj, hM int32
	var hN, b9, ca, ey, ez, eA, eB, eC, a2, eD, aM, J, eE, eF, eG, eH int32
	var eI, hO, hP, eJ, eK, eL, eM, eN, bq, hQ, eO, hR, cb, br, bs, bt int32
	var eP, bu, h, a3, K, e, ak, hS, hT, eQ, hU, cc, eR, cd, eS, ce int32
	var eT, cf, eU, eV, hV, hW, hX, eW, eX, o, bv, eY, eZ, hY, hZ, h0 int32
	var h1, e0, e1, e2, az, h2, e3, e4, e5, e6, e7, e8, e9, fa, h3, cg int32
	var fb, h4, h5, bw, fc, fd, fe, ff, ao, fg, ch, h6, fh, fi, a4, h7 int32
	var al, fj, fk, fl, fm, fn, bx, fo, h8, h9, fp, fq, fr, y, r, n int32
	var ia, ib, ic, id, fs, ie, ig, ih, ii, ij, ft, fu, by, fv, ik, il int32
	var im, fw, in, io, aN, fx, fy, fz, aO, fA, fB, fC, fD, bz, fE, fF int32
	var fG, fH, ci, bA, fI, fJ, cj, ap, fK, ck, ip, fL, a5, iq, bB, fM int32
	var fN, fO, fP, fQ, fR, ir, is, it, iu, iv, iw, ix, iy, iz, iA, fS int32
	var fT, cl, cm, cn, a6, fU, L, N, O, P, Q, R, S, T, U, V int32
	var co, fV, fW, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, z, A, B int32
	var C, D, E, F, G, H, I, fX, fY, aq, ar, as, at, au, av, aw int32
	var ax, ay, fZ, f0, X, Y, Z, aa, ab, ac, ad, ae, f1, cp, bh, s int32
	var t, u, v, w, x, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var f2, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, f3, f4, aA, aB, aC, am, aD, aE, aF, aG int32
	var aH, aI, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, bN, gl, gm, bO, gn, gp, bi, bj int32
	var iB int64
	_, _, _, _, _, _ = gz, gE, gH, ij, iv, iA
	gq = m.G0
	b = gq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	cL = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gr
	iB = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iB
	if l3 == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bP < 0 {
		goto p
	}
	if bP == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 39608
	gE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aQ
	}
	c0 = aJ + 7248
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	if l2 < 1 {
		goto aS
	}
	c1 = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	if l2 < 1 {
		goto aU
	}
	c2 = aJ + 24961
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c2
	gF = m.G10
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, aJ+94797, b)
	a = m.M
g:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bn == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
q:
	c5 = m.G1
	Fn8838(m, c5+39601, 137, c5+3178)
	a = m.M
	bi = b
	bj = 0
h:
	m.G0 = bi + 128
	return bj
i:
	if aH == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if aE == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	if aC == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	if aI == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if aF == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if aB == 0 {
		goto y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gj {
		goto y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gk
	if gk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(am)+120))
	if bN == 0 {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gl {
		goto z
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gm
	if gm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(am)+124))
	if bO == 0 {
		bi = am
		bj = aD
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gn {
		bi = am
		bj = aD
		goto h
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gp
	if gp != 0 {
		bi = am
		bj = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bi = am
	bj = aD
	goto h
L:
	f3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f3 {
		aA = bC
		aB = bD
		aC = bE
		am = bF
		aD = bG
		aE = bH
		aF = bJ
		aG = bK
		aH = bL
		aI = bM
		goto i
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f4
	if f4 != 0 {
		aA = bC
		aB = bD
		aC = bE
		am = bF
		aD = bG
		aE = bH
		aF = bJ
		aG = bK
		aH = bL
		aI = bM
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	aA = bC
	aB = bD
	aC = bE
	am = bF
	aD = bG
	aE = bH
	aF = bJ
	aG = bK
	aH = bL
	aI = bM
	goto i
M:
	if cG == 0 {
		aA = cB
		aB = cC
		aC = cD
		am = b
		aD = cE
		aE = cF
		aF = cH
		aG = cI
		aH = cJ
		aI = cK
		goto i
	}
	bC = cB
	bD = cC
	bE = cD
	bF = b
	bG = cE
	bH = cF
	bI = cG
	bJ = cH
	bK = cI
	bL = cJ
	bM = cK
	goto L
A:
	f2 = m.G1
	Fn8838(m, f2+39601, cy, f2+3178)
	a = m.M
	cB = cr
	cC = cs
	cD = ct
	cE = 0
	cF = cu
	cG = cv
	cH = cw
	cI = cx
	cJ = cz
	cK = cA
	goto M
a:
	cq = 0
	cr = cq
	cs = l
	ct = s
	cu = t
	cv = u
	cw = cq
	cx = v
	cy = w
	cz = x
	cA = cq
	goto A
N:
	bh = 0
	s = bh
	t = bh
	u = bh
	v = bh
	w = 138
	x = bh
	goto a
B:
	gL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gM = m.G21
	if gL == gM {
		goto aW
	}
	aK = 0
	aQ = af
	dc = b + 108
	dd = -2147483648
aX:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	i = Fn8842(m, aQ, dc, dd)
	a = m.M
	if aK == de {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dh {
		goto O
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = di
	if di != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	if i != 0 {
		goto aY
	}
	aR = 0
	s = aR
	t = aR
	u = aR
	v = aR
	w = 138
	x = aR
	goto a
aZ:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto a0
	}
	gI = m.G15
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, c6, gJ)
	a = m.M
	if gK == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	c7 = Fn8858(m, bV)
	a = m.M
	if c7 == 0 {
		goto N
	}
	af = c7
	goto B
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cX + 1
a1:
	cY = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[274])))
	bV = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[275])))
	gD = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bV, gD)
	a = m.M
	if aP == 0 {
		goto aZ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		af = aP
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ + 1
	af = aP
	goto B
I:
	switch l2 + -1 {
	case 0:
		bT = 0
		goto P
	case 1:
		goto a2
	default:
		goto aP
	}
p:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl == 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = cS
	if cS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto g
J:
	gs = m.G1
	gt = Fn8934(m, l3, l1+l2<<2, b+104, b+120, l2, bP, gs+39608)
	a = m.M
	if gt < 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cO != 0 {
		bS = cO
		goto a3
	}
	gu = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < cP {
		goto a4
	}
	gv = m.G11
	*(*int32)(unsafe.Add(a, uint32(gv))) = cP + 1
a4:
	cQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	bS = cQ
a3:
	if l2 != 0 {
		W = bS
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gw != 0 {
		W = bS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk + 39608
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk + 95378
	gx = m.G10
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, bk+94797, b+80)
	a = m.M
	goto p
K:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	goto J
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cM + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	goto K
P:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cU {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cU + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	if bT != 0 {
		W = bT
		goto j
	}
	gA = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < cV {
		goto a8
	}
	gB = m.G11
	*(*int32)(unsafe.Add(a, uint32(gB))) = cV + 1
a8:
	cW = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	W = cW
	goto j
a2:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cT + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	bT = bm
	goto P
aQ:
	c0 = aJ + 7675
	goto aR
aS:
	c1 = 1
	goto aT
aU:
	c2 = aJ + 95378
	goto aV
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c8 + 1
ba:
	c9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c9 + 1
bb:
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	aK = bX
	aQ = bW
	dc = b + 104
	dd = 1
	goto aX
aY:
	gN = m.G5
	gO = m.G11
	gP = m.G12
	dj = base.B2i32(W == gP) | (base.B2i32(W == gO) | base.B2i32(W == gN))
	if dj != 1 {
		goto bc
	}
	gQ = m.G12
	dm = base.B2i32(W == gQ)
bd:
	if dm == 0 {
		goto R
	}
	gR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[276])))
	gS = m.G12
	if aS == gS {
		goto S
	}
	gT = m.G11
	if aS == gT {
		goto S
	}
	gU = m.G5
	if aS != gU {
		goto be
	}
S:
	gV = m.G12
	dp = base.B2i32(aS == gV)
bf:
	if dp == 0 {
		goto R
	}
	dq = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[276])))
	dr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dr {
		ag = bY
		goto T
	}
	du = bY
	dv = dr
	dw = dq + 909632
bg:
	*(*int32)(unsafe.Add(a, uint32(du))) = dv + 1
	gW = *(*int32)(unsafe.Add(a, uint32(dw)))
	ag = gW
T:
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+52))
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+56))
	if dz == 0 {
		goto U
	}
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if dA == 0 {
		goto U
	}
	gX = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, i, ag)
	a = m.M
	j = gX
V:
	if j != 0 {
		goto bh
	}
	cl = ag
	cm = 0
	cn = 139
bi:
	a6 = 0
	if cl != 0 {
		L = a6
		N = l
		O = cl
		P = a6
		Q = cm
		R = cn
		S = 0
		T = a6
		U = a6
		V = a6
		goto d
	}
	fU = 0
	s = fU
	t = fU
	u = i
	v = cm
	w = cn
	x = j
	goto a
W:
	cp = 0
	s = cp
	t = cp
	u = i
	v = cp
	w = 139
	x = f1
	goto a
bc:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if dl < dk {
		f1 = dk
		goto W
	}
	dm = dl
	goto bd
R:
	ds = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[277])))
	dt = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dt {
		ag = bZ
		goto T
	}
	du = bZ
	dv = dt
	dw = ds + 910748
	goto bg
be:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if do < dn {
		f1 = dn
		goto W
	}
	dp = do
	goto bf
U:
	if dy == 0 {
		goto bj
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	if gY != 0 {
		gZ = Fn8964(m, i, ag)
		a = m.M
		j = gZ
		goto V
	}
bj:
	g0 = Fn8965(m, i, ag)
	a = m.M
	j = g0
	goto V
c:
	cr = X
	cs = Y
	ct = ae
	cu = ac
	cv = i
	cw = Z
	cx = aa
	cy = ab
	cz = j
	cA = ad
	goto A
e:
	if as == 0 {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fZ {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f0
	if f0 != 0 {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = aq
	Y = ar
	Z = at
	aa = au
	ab = av
	ac = aw
	ad = ax
	ae = ay
	goto c
b:
	fX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fX {
		aq = z
		ar = A
		as = B
		at = C
		au = D
		av = E
		aw = F
		ax = G
		ay = H
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fY
	if fY != 0 {
		aq = z
		ar = A
		as = B
		at = C
		au = D
		av = E
		aw = F
		ax = G
		ay = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aq = z
	ar = A
	as = B
	at = C
	au = D
	av = E
	aw = F
	ax = G
	ay = H
	goto e
k:
	if bg == 0 {
		aq = a7
		ar = a8
		as = a9
		at = ba
		au = bb
		av = bc
		aw = bd
		ax = be
		ay = bf
		goto e
	}
	z = a7
	A = a8
	B = a9
	C = ba
	D = bb
	E = bc
	F = bd
	G = be
	H = bf
	I = bg
	goto b
d:
	co = 0
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		a7 = L
		a8 = N
		a9 = co
		ba = P
		bb = Q
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		goto k
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		a7 = L
		a8 = N
		a9 = co
		ba = P
		bb = Q
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	a7 = L
	a8 = N
	a9 = co
	ba = P
	bb = Q
	bc = R
	bd = S
	be = T
	bf = U
	bg = V
	goto k
bh:
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if dj == 0 {
		goto bk
	}
	g1 = m.G12
	dF = base.B2i32(W == g1)
bl:
	if dF == 0 {
		goto Y
	}
	g2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[278])))
	g3 = m.G12
	if aT == g3 {
		goto Z
	}
	g4 = m.G11
	if aT == g4 {
		goto Z
	}
	g5 = m.G5
	if aT != g5 {
		goto bm
	}
Z:
	g6 = m.G12
	dI = base.B2i32(aT == g6)
bn:
	if dI == 0 {
		goto Y
	}
	dJ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[278])))
	dK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= dK {
		ah = b0
		goto aa
	}
	dN = dJ + 909628
	dO = dK
	dP = b0
bo:
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	ah = g7
aa:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+52))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+56))
	if dS == 0 {
		goto ab
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto ab
	}
	g8 = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	c = g8
ac:
	if c != 0 {
		goto bp
	}
	aL = 0
	aq = aL
	ar = l
	as = ah
	at = aL
	au = aL
	av = 140
	aw = aL
	ax = aL
	ay = aL
	goto e
ad:
	fT = 0
	s = fT
	t = fT
	u = i
	v = fS
	w = 140
	x = j
	goto a
bk:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if dE < dD {
		fS = dD
		goto ad
	}
	dF = dE
	goto bl
Y:
	dL = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[279])))
	dM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dM {
		ah = b1
		goto aa
	}
	dN = dL + 908764
	dO = dM
	dP = b1
	goto bo
bm:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if dH < dG {
		fS = dG
		goto ad
	}
	dI = dH
	goto bn
ab:
	if dR == 0 {
		goto bq
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if g9 != 0 {
		ha = Fn8964(m, i, ah)
		a = m.M
		c = ha
		goto ac
	}
bq:
	hb = Fn8965(m, i, ah)
	a = m.M
	c = hb
	goto ac
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto ae
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	hc = m.G12
	if c == hc {
		goto af
	}
	hd = m.G11
	if c == hd {
		goto af
	}
	he = m.G5
	if c != he {
		goto br
	}
af:
	hf = m.G12
	dY = base.B2i32(c == hf)
bs:
	if dY != 0 {
		goto bt
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bo != 0 {
		goto bu
	}
	dZ = 0
	s = dZ
	t = dZ
	u = i
	v = c
	w = 142
	x = j
	goto a
br:
	dW = 0
	dX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dW <= dX {
		dY = dX
		goto bs
	}
	s = 0
	t = dW
	u = i
	v = c
	w = 141
	x = j
	goto a
bt:
	d3 = 1
	p = Fn8966(m, l, -1, d3)
	a = m.M
	if p != 0 {
		goto bv
	}
	d4 = 0
	s = d4
	t = d4
	u = i
	v = c
	w = 143
	x = j
	goto a
bu:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d0 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = l
	hg = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[280])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d1 {
		d2 = b2
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = d1 + 1
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[280])))
	d2 = hi
bx:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = d2
	aU = 0
	bC = aU
	bD = l
	bE = aU
	bF = b
	bG = bo
	bH = aU
	bI = i
	bJ = aU
	bK = c
	bL = j
	bM = aU
	goto L
bv:
	hj = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[281])))
	if p == d5 {
		aX = d3
		goto l
	}
	hk = m.G5
	if p == hk {
		aX = 0
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hm = m.G20
	if hl != hm {
		goto by
	}
	hn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hn != 1 {
		goto bz
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b3 = aV & 32
	d6 = int32(uint32(aV)>>2) & 7
	if d6 == 1 {
		goto bA
	}
	if d6 != 2 {
		goto bB
	}
	if b3 == 0 {
		goto bC
	}
	if aV&64 != 0 {
		goto bD
	}
	d7 = 28
bE:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(p+d7))))
	aW = ho
m:
	if aW == 32 {
		aX = 1
		goto l
	}
bz:
	aX = 0
l:
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ec {
		goto ag
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ed
	if ed != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if aX == 0 {
		goto bF
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ee + 1
bG:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	q = m.Env.PyObject_VectorcallMethod(m, hy, b+104, int32(-2147483647), an)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	if q != 0 {
		goto bH
	}
	s = an
	t = 0
	u = i
	v = c
	w = 144
	x = j
	goto a
by:
	hw = m.Env.PyObject_RichCompare(m, p, d5, int32(2))
	a = m.M
	eb = Fn8951(m, hw)
	a = m.M
	if 0 <= eb {
		aX = eb
		goto l
	}
	cl = p
	cm = c
	cn = 143
	goto bi
bB:
	if b3 == 0 {
		goto bI
	}
	if aV&64 != 0 {
		goto bJ
	}
	d9 = 28
bK:
	ea = p + d9
bL:
	hv = *(*int32)(unsafe.Add(a, uint32(ea)))
	aW = hv
	goto m
bC:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs))))
	aW = ht
	goto m
bA:
	if b3 == 0 {
		goto bM
	}
	if aV&64 != 0 {
		goto bN
	}
	d8 = 28
bO:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(p+d8))))
	aW = hp
	goto m
bD:
	d7 = 20
	goto bE
bM:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	aW = hr
	goto m
bN:
	d8 = 20
	goto bO
bI:
	hu = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ea = hu
	goto bL
bJ:
	d9 = 20
	goto bK
ai:
	X = b7
	Y = ai
	Z = d
	aa = c
	ab = 151
	ac = g
	ad = k
	ae = f
	goto c
aj:
	iw = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iw
	ix = m.G1
	iy = m.G10
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, ix+58379, b+64)
	a = m.M
	s = an
	t = q
	u = i
	v = c
	w = aY
	x = j
	goto a
n:
	hE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[283])))
	et = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < et {
		k = b6
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = et + 1
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[283])))
	k = hG
bP:
	b7 = 0
	d = m.Env.PyList_New(m, b7)
	a = m.M
	if d != 0 {
		goto bQ
	}
	cr = b7
	cs = ai
	ct = f
	cu = g
	cv = i
	cw = 0
	cx = c
	cy = 150
	cz = j
	cA = k
	goto A
bF:
	hB = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[283])))
	er = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < er {
		es = b5
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = er + 1
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[283])))
	es = hD
bR:
	ai = l
	g = 0
	f = es
	goto n
bH:
	aY = 145
	eh = m.Env.PyObject_Size(m, q)
	a = m.M
	if eh == -1 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ei)+56))
	if b4 == 0 {
		goto aj
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if hz == 0 {
		goto aj
	}
	aZ = m.Env.PyLong_FromSsize_t(m, eh)
	a = m.M
	if aZ == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	ej = m.G5
	a0 = m.Env.PySlice_New(m, aZ, ej, ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ek {
		goto ak
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = el
	if el != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	if a0 == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	bp = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l, a0)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < em {
		goto al
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = en
	if en != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	if bp == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eo + 1
bS:
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(ep <= 1073741823) {
		ai = q
		g = q
		f = bp
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eq
	if eq != 0 {
		ai = q
		g = q
		f = bp
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ai = q
	g = q
	f = bp
	goto n
bQ:
	eu = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[274])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[284])))
	hI = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, hH, b8, hI)
	a = m.M
	if a1 == 0 {
		goto bT
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ev {
		aj = a1
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ev + 1
	aj = a1
am:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hN = m.G21
	if hM == hN {
		goto bU
	}
	eC = -2147483647
	a2 = aj
	eD = b + 108
	aM = 0
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	J = Fn8842(m, a2, eD, eC)
	a = m.M
	if aM == 0 {
		goto D
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto D
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	eG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	if J != 0 {
		goto bW
	}
	X = 0
	Y = ai
	Z = d
	aa = c
	ab = 151
	ac = g
	ad = k
	ae = f
	goto c
bT:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto bX
	}
	hJ = m.G15
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, ew, hK)
	a = m.M
	if hL == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	ex = Fn8858(m, b8)
	a = m.M
	if ex == 0 {
		goto ai
	}
	aj = ex
	goto am
bU:
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ey {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ey + 1
bY:
	ez = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ez {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ez + 1
bZ:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	eC = 2
	a2 = b9
	eD = b + 104
	aM = ca
	goto bV
bW:
	eI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hO = m.G30
	if eI == hO {
		goto b0
	}
	hP = m.G31
	if eI != hP {
		goto b1
	}
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if eJ <= 1073741823 {
		goto b2
	}
	bu = 0
	h = J
	a3 = 0
E:
	K = 0
	e = ai
	ak = bu
F:
	if a3 != 0 {
		goto b3
	}
	hS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hT = m.G30
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hS != hT {
		goto b4
	}
	if eQ <= ak {
		goto o
	}
	hU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(hU+ak<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if eR < 1073741824 {
		ce = cc
		eT = eR
		goto ap
	}
	cf = cc
aq:
	o = cf
	bv = ak + 1
b5:
	if K == 0 {
		goto G
	}
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	hY = m.G12
	if e == hY {
		goto ar
	}
	hZ = m.G11
	if e == hZ {
		goto ar
	}
	h0 = m.G5
	if e != h0 {
		goto b6
	}
ar:
	h1 = m.G12
	e2 = base.B2i32(e == h1)
b7:
	if e2 == 0 {
		goto as
	}
	az = Fn8966(m, e, -1, 1)
	a = m.M
	if az != 0 {
		goto b8
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = 152
	F = g
	G = k
	H = f
	I = h
	goto b
at:
	if 1073741823 < cb {
		bu = br
		h = bs
		a3 = bt
		goto E
	}
	eP = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eP
	if eP != 0 {
		bu = br
		h = bs
		a3 = bt
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bu = br
	h = bs
	a3 = bt
	goto E
b1:
	eM = 151
	eN = 0
	bq = m.Env.PyObject_GetIter(m, J)
	a = m.M
	if bq != 0 {
		goto b9
	}
	L = eN
	N = ai
	O = J
	P = d
	Q = c
	R = eM
	S = g
	T = k
	U = f
	V = 0
	goto d
b2:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = eK
	eL = 0
	cb = eK
	br = eL
	bs = J
	bt = eL
	goto at
b9:
	hQ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	if eO == 0 {
		L = eN
		N = ai
		O = J
		P = d
		Q = c
		R = eM
		S = g
		T = k
		U = f
		V = bq
		goto d
	}
	hR = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = hR
	br = -1
	bs = bq
	bt = eO
	goto at
ca:
	ir = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	is = m.G1
	it = m.G10
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, is+58379, b+48)
	a = m.M
	z = o
	A = e
	B = ap
	C = d
	D = c
	E = cj
	F = g
	G = k
	H = f
	I = h
	goto b
au:
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fI {
		goto av
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fJ
	if fJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	cj = 158
	ap = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if ap != 0 {
		goto cb
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = cj
	F = g
	G = k
	H = f
	I = h
	goto b
aw:
	if ft == 0 {
		goto ax
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fu <= by {
		goto ay
	}
	if by <= fu>>1 {
		goto ay
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fv + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by + 1
	ik = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ik+by<<2))) = n
ax:
	im = m.Env.PyList_Reverse(m, d)
	a = m.M
	if im != -1 {
		goto cd
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 161
	ac = g
	ad = r
	ae = f
	goto c
az:
	ie = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ie
	ig = m.G1
	ih = m.G10
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+58379, b+32)
	a = m.M
	L = o
	N = e
	O = ao
	P = d
	Q = c
	R = 157
	S = g
	T = k
	U = f
	V = h
	goto d
ce:
	L = o
	N = e
	O = az
	P = d
	Q = c
	R = 152
	S = g
	T = k
	U = f
	V = h
	goto d
f:
	ia = m.G12
	if n == ia {
		goto aA
	}
	ib = m.G11
	if n == ib {
		goto aA
	}
	ic = m.G5
	if n != ic {
		goto cf
	}
aA:
	id = m.G12
	ft = base.B2i32(n == id)
	goto aw
aB:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = fp
	r = fq
	n = fr
	goto f
o:
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if eW <= 1073741823 {
		goto cg
	}
	y = K
	r = k
	n = e
	goto f
b3:
	eU = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if eU != 0 {
		o = eU
		bv = ak
		goto b5
	}
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto o
	}
	hV = m.G25
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = Fn8859(m, eV, hW)
	a = m.M
	if hX != 0 {
		goto ch
	}
	z = K
	A = e
	B = 0
	C = d
	D = c
	E = 151
	F = g
	G = k
	H = f
	I = h
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eT + 1
	cf = ce
	goto aq
b4:
	if eQ <= ak {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h+16+ak<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eS {
		cf = cd
		goto aq
	}
	ce = cd
	eT = eS
	goto ap
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cg:
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		y = K
		r = k
		n = e
		goto f
	}
	fp = K
	fq = k
	fr = e
	goto aB
b6:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if e0 <= e1 {
		e2 = e1
		goto b7
	}
	z = o
	A = e
	B = e0
	C = d
	D = c
	E = 152
	F = g
	G = k
	H = f
	I = h
	goto b
ci:
	ao = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if ao != 0 {
		goto cj
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = 157
	F = g
	G = k
	H = f
	I = h
	goto b
as:
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e8 + 1
ck:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	h3 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[283])))
	fb = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fb {
		bw = cg
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fb + 1
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[283])))
	bw = h5
cl:
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if fe <= 1073741823 {
		goto cm
	}
	y = o
	r = e
	n = bw
	goto f
b8:
	h2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[285])))
	if az != e3 {
		goto cn
	}
	e5 = 1
co:
	e6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e6 {
		goto aE
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e7
	if e7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	if e5 != 0 {
		goto ci
	}
	goto as
cn:
	e4 = m.Env.PyUnicode_Contains(m, e3, az)
	a = m.M
	if e4 < 0 {
		goto ce
	}
	e5 = base.B2i32(e4 != 0)
	goto co
cm:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff == 0 {
		fp = o
		fq = e
		fr = bw
		goto aB
	}
	y = o
	r = e
	n = bw
	goto f
cj:
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fg)+56))
	if ch == 0 {
		goto az
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if h6 == 0 {
		goto az
	}
	fh = 157
	fi = m.G5
	a4 = m.Env.PySlice_New(m, ao, fi, fi)
	a = m.M
	if a4 == 0 {
		L = o
		N = e
		O = ao
		P = d
		Q = c
		R = fh
		S = g
		T = k
		U = f
		V = h
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	al = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, e, a4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto aF
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fk
	if fk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	if al == 0 {
		L = o
		N = e
		O = ao
		P = d
		Q = c
		R = fh
		S = g
		T = k
		U = f
		V = h
		goto d
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fl {
		goto aG
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fm
	if fm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fn <= bx {
		goto aH
	}
	if bx <= fn>>1 {
		goto aH
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fo + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h8+bx<<2))) = al
	goto au
aH:
	h9 = m.Env.PyList_Append(m, d, al)
	a = m.M
	if h9 != -1 {
		goto au
	}
	z = o
	A = e
	B = al
	C = d
	D = c
	E = 157
	F = g
	G = k
	H = f
	I = h
	goto b
cf:
	fs = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto aw
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 159
	ac = g
	ad = r
	ae = f
	goto c
ay:
	il = m.Env.PyList_Append(m, d, n)
	a = m.M
	if il != -1 {
		goto ax
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 160
	ac = g
	ad = r
	ae = f
	goto c
cd:
	fw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fw {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fw + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aN = m.Env.PyObject_VectorcallMethod(m, io, b+104, int32(-2147483646), int32(0))
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	if aN == 0 {
		X = y
		Y = n
		Z = d
		aa = c
		ab = 163
		ac = g
		ad = r
		ae = f
		goto c
	}
	fz = 0
	aO = Fn8967(m, r, aN, fz)
	a = m.M
	if aO == 0 {
		z = y
		A = n
		B = fz
		C = d
		D = c
		E = 163
		F = g
		G = r
		H = f
		I = aN
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fA {
		goto aJ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fB
	if fB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aJ:
	fC = 163
	fD = 0
	bz = Fn8967(m, aO, f, fD)
	a = m.M
	if bz == 0 {
		L = y
		N = n
		O = aO
		P = d
		Q = c
		R = fC
		S = g
		T = r
		U = f
		V = fD
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fE {
		goto aK
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fF
	if fF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	fG = m.Env.PyObject_Size(m, j)
	a = m.M
	if fG == -1 {
		goto H
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fH == -1 {
		goto H
	}
	ci = m.Env.PyLong_FromSsize_t(m, (fH+-1)*fG)
	a = m.M
	if ci == 0 {
		goto H
	}
	bA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bA != 0 {
		goto cr
	}
	L = y
	N = n
	O = ci
	P = d
	Q = c
	R = fC
	S = g
	T = r
	U = f
	V = bz
	goto d
H:
	z = y
	A = n
	B = 0
	C = d
	D = c
	E = 164
	F = g
	G = r
	H = f
	I = bz
	goto b
cr:
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = ci
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = bz
	cB = y
	cC = n
	cD = f
	cE = bA
	cF = g
	cG = i
	cH = d
	cI = c
	cJ = j
	cK = r
	goto M
cb:
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if ck == 0 {
		goto aL
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if ip == 0 {
		goto aL
	}
	fL = m.G5
	a5 = m.Env.PySlice_New(m, fL, ap, fL)
	a = m.M
	if a5 == 0 {
		z = o
		A = e
		B = ap
		C = d
		D = c
		E = cj
		F = g
		G = k
		H = f
		I = h
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	bB = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, e, a5)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aM:
	if bB != 0 {
		goto cs
	}
	a7 = o
	a8 = e
	a9 = ap
	ba = d
	bb = c
	bc = 158
	bd = g
	be = k
	bf = f
	bg = h
	goto k
aL:
	goto ca
cs:
	fO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aN:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fQ {
		K = o
		e = bB
		ak = bv
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fR
	if fR != 0 {
		K = o
		e = bB
		ak = bv
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = o
	e = bB
	ak = bv
	goto F
}
