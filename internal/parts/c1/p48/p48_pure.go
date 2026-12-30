//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p47"
	"unsafe"
)

func Fn676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, io, c, ip, cf, cg, dc, ch, iq, ir, aM, bi, is, it, iu, bj int32
	var dd, d, de, b, df, bk, iv, iw, ix, dg, dh, iy, di, iz, dj, iA int32
	var iB, ak, f, iC, ci, iD, dk, iE, iF, iG, iH, W, dl, dm, dn, bl int32
	var do, iI, iJ, dp, dq, iK, dr, iL, ds, iM, iN, al, iO, cj, iP, dt int32
	var iQ, iR, iS, iT, X, du, dv, dw, bm, dx, iU, iV, dy, dz, iW, dA int32
	var iX, dB, iY, iZ, am, dC, i0, ck, i1, dD, i2, i3, i4, i5, Y, dE int32
	var dF, dG, bn, dH, i6, i7, dI, dJ, i8, dK, i9, dL, ja, jb, an, jc int32
	var cl, jd, dM, je, jf, jg, jh, Z, dN, dO, dP, bo, dQ, ji, jj, dR int32
	var dS, jk, dT, jl, dU, jm, jn, ao, dV, jo, cm, jp, dW, jq, jr, js int32
	var jt, aa, dX, dY, dZ, bp, d0, ju, jv, d1, d2, jw, d3, jx, d4, jy int32
	var jz, ap, jA, cn, jB, d5, jC, jD, jE, jF, ab, d6, d7, d8, bq, d9 int32
	var jG, jH, ea, eb, jI, ec, jJ, ed, jK, jL, aq, co, jM, cp, jN, ee int32
	var jO, jP, jQ, jR, ac, ef, eg, eh, br, ei, jS, jT, ej, ek, el, jU int32
	var cq, jV, a3, em, en, jW, jX, jY, eo, ad, jZ, ep, j0, eq, j1, j2 int32
	var aR, j3, j4, cr, cs, er, es, et, eu, a4, ev, aS, ew, ex, aI, ey int32
	var ez, eA, eB, eC, eD, j5, ct, j6, eE, j7, j8, j9, ka, ae, eF, eG int32
	var eH, bs, eI, kb, kc, eJ, eK, kd, eL, ke, eM, kf, kg, A, eN, kh int32
	var ki, kj, kk, eO, eP, eQ, eR, eS, eT, eU, bt, kl, bu, eV, km, kn int32
	var eW, ko, eX, kp, eY, kq, kr, aT, eZ, cu, ks, kt, s, e0, e1, e2 int32
	var e3, ku, kv, e4, e5, e6, e7, cv, bv, kw, e8, kx, bw, cw, bx, by int32
	var e9, n, bz, a5, ar, B, ky, kz, fa, kA, cx, fb, cy, fc, fd, cz int32
	var cA, fe, ff, kB, kC, kD, fg, fh, as, bA, fi, fj, kE, cB, kF, fk int32
	var kG, kH, kI, kJ, af, fl, bB, fm, kK, kL, fn, fo, e, kM, fp, kN int32
	var fq, kO, kP, C, kQ, kR, kS, kT, fr, fs, ft, fu, fv, fw, bC, kU int32
	var bD, fx, kV, kW, kX, fy, kY, fz, kZ, k0, aU, fA, cC, fB, k1, k2 int32
	var t, fC, fD, fE, k3, k4, fF, fG, fH, bE, k5, fI, k6, cD, bF, bG int32
	var bH, fJ, o, bI, a6, D, at, k7, k8, fK, k9, cE, fL, cF, fM, fN int32
	var cG, cH, fO, fP, la, lb, lc, fQ, fR, au, bJ, fS, fT, ld, cI, le int32
	var fU, lf, lg, lh, li, ag, fV, fW, fX, bK, fY, lj, lk, fZ, f0, u int32
	var ll, f1, lm, f2, ln, lo, E, lp, lq, lr, ls, f3, f4, f5, f6, f7 int32
	var f8, bL, lt, bM, f9, lu, lv, lw, ga, lx, gb, ly, lz, aV, gc, gd int32
	var lA, lB, v, ge, gf, gg, lC, lD, gh, gi, gj, gk, cJ, bN, lE, gl int32
	var lF, bO, bP, cK, bQ, gm, p, bR, a7, av, F, lG, lH, gn, lI, cL int32
	var gp, cM, gq, gr, cN, cO, gs, gt, lJ, lK, lL, gu, gv, bS, aw, gw int32
	var gx, lM, cP, lN, gy, lO, lP, lQ, lR, ah, gz, bT, gA, lS, lT, gB int32
	var gC, w, lU, gD, lV, gE, lW, lX, G, lY, lZ, l4, l5, gF, gG, gH int32
	var gI, gJ, gK, bU, l6, bV, gL, l7, l8, l9, gM, ma, gN, mb, mc, aW int32
	var gO, gP, md, me, x, gQ, gR, gS, mf, mg, gT, gU, gV, gW, bW, mh int32
	var gX, mi, bX, cQ, bY, bZ, gY, q, b0, a8, H, ax, mj, mk, gZ, ml int32
	var cR, g0, cS, g1, g2, cT, cU, g3, g4, mm, mn, mo, g5, g6, ay, b1 int32
	var g7, g8, mp, cV, mq, g9, mr, ms, mt, mu, ai, ha, b2, hb, mv, mw int32
	var hc, hd, y, mx, he, my, hf, mz, mA, I, mB, mC, mD, mE, hg, hh int32
	var hi, hj, hk, b3, mF, b4, hl, mG, mH, mI, hm, mJ, hn, mK, mL, aX int32
	var ho, hp, mM, mN, z, hq, hr, hs, mO, mP, ht, hu, hv, b5, mQ, hw int32
	var mR, cW, b6, b7, b8, hx, r, b9, a9, J, az, mS, mT, hy, mU, cX int32
	var hz, cY, hA, hB, cZ, c0, hC, hD, mV, mW, mX, hE, hF, ca, aA, hG int32
	var hH, mY, c1, mZ, hI, m0, m1, m2, m3, aj, hJ, hK, hL, cb, hM, m4 int32
	var m5, hN, hO, ba, m6, m7, hP, c2, c3, c4, c5, hQ, hR, hS, hT, hU int32
	var c6, aJ, aK, hV, c7, c8, c9, da, hW, K, L, N, O, P, Q, hX int32
	var hY, aY, aZ, a0, a1, a2, R, S, T, U, V, hZ, h0, aN, aO, aP int32
	var aQ, aB, aC, aD, aE, h1, h2, aF, aG, h3, h4, bb, cc, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, g, h, i, j, k, l, id, cd, bc, bd, be int32
	var bf, ie, ig, ih, ii, ij, ik, aH, aL, ce, il, im, in, bg, bh int32
	var m8 int64
	_, _ = iu, ix
	db = 0
	io = m.G0
	c = io - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = db
	ip = m.G1
	m8 = *(*int64)(unsafe.Add(a, uint32(ip)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = m8
	if l3 == db {
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf < 0 {
		goto f
	}
	if cf == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 42118
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bk + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bk + 99017
	iv = m.G26
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, bk+98397, c)
	a = m.M
f:
	in = m.G1
	Fn508(m, in+42114, 246, in+2099)
	a = m.M
	bg = c
	bh = 0
k:
	m.G0 = bg + 64
	return bh
i:
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	if ce == 0 {
		bg = aH
		bh = aL
		goto k
	}
	il = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < il {
		bg = aH
		bh = aL
		goto k
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = im
	if im != 0 {
		bg = aH
		bh = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	bg = aH
	bh = aL
	goto k
bs:
	iy = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if dj == 0 {
		goto bt
	}
	iA = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	ak = iA
bu:
	f = 0
	if ak != 0 {
		goto bv
	}
	cc = 248
t:
	h5 = 0
	g = b
	h = c
	i = h5
	j = h5
	k = f
	l = cc
a:
	id = m.G1
	Fn508(m, id+42114, l, id+2099)
	a = m.M
	cd = g
	bc = h
	bd = i
	be = j
	bf = k
bw:
	ie = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
S:
	if be == 0 {
		goto u
	}
	ih = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ih {
		goto u
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ii
	if ii != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bd == 0 {
		aH = bc
		aL = bf
		goto i
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ij {
		aH = bc
		aL = bf
		goto i
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ik
	if ik != 0 {
		aH = bc
		aL = bf
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aH = bc
	aL = bf
	goto i
bx:
	if aM == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dg {
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dh
	if dh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto f
v:
	de = 0
	b = m.Env.PyList_New(m, de)
	a = m.M
	if b != 0 {
		goto bs
	}
	df = m.G1
	Fn508(m, df+42114, 247, df+2099)
	a = m.M
	aH = c
	aL = de
	goto i
Q:
	if l2 != 1 {
		goto br
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bj
	d = bj
	goto v
R:
	ch = 0
	iq = m.G1
	ir = Fn641(m, l3, l1+l2<<2, c+56, ch, c+52, l2, cf, iq+42118, ch)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ir < ch {
		goto bx
	}
	if l2 != 0 {
		d = aM
		goto v
	}
	if aM != 0 {
		d = aM
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bi + 42118
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bi + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bi + 99017
	is = m.G26
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, bi+98397, c+32)
	a = m.M
	goto f
bq:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cg
	goto R
bt:
	iB = m.Env.PyObject_GetAttr(m, d, di)
	a = m.M
	ak = iB
	goto bu
T:
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
	g = h6
	h = h8
	i = h9
	j = ia
	k = ib
	l = ic
	goto a
bv:
	iC = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[2])))
	iD = m.G5
	if ci == iD {
		goto bA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(dk)+84))
	iF = m.G15
	if dk == iF {
		goto U
	}
	if iE&268435456 == 0 {
		goto U
	}
bA:
	iG = m.Env.PyNumber_Remainder(m, ci, ak)
	a = m.M
	W = iG
bB:
	if W != 0 {
		goto bC
	}
	aF = ak
	aG = 248
g:
	h3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h3 {
		cc = aG
		goto t
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h4
	bb = 0
	if h4 == bb {
		h6 = b
		h7 = aF
		h8 = c
		h9 = bb
		ia = bb
		ib = f
		ic = aG
		goto T
	}
	g = b
	h = c
	i = bb
	j = bb
	k = f
	l = aG
	goto a
U:
	iH = m.Env.PyUnicode_Format(m, ci, ak)
	a = m.M
	W = iH
	goto bB
bC:
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto V
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm
	if dm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dn <= bl {
		goto W
	}
	if bl <= dn>>1 {
		goto W
	}
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < do {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = do + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+bl<<2))) = W
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	iK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[3])))
	iL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if ds == 0 {
		goto bF
	}
	iM = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	al = iM
bG:
	if al != 0 {
		goto bH
	}
	cc = 249
	goto t
e:
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h1 {
		g = b
		h = c
		i = aC
		j = aD
		k = f
		l = aE
		goto a
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h2
	if h2 != 0 {
		g = b
		h = c
		i = aC
		j = aD
		k = f
		l = aE
		goto a
	}
	h6 = b
	h7 = aB
	h8 = c
	h9 = aC
	ia = aD
	ib = f
	ic = aE
	goto T
h:
	if aN == 0 {
		g = b
		h = c
		i = aO
		j = aP
		k = f
		l = aQ
		goto a
	}
	aB = aN
	aC = aO
	aD = aP
	aE = aQ
	goto e
b:
	hZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hZ {
		aN = S
		aO = T
		aP = U
		aQ = V
		goto h
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h0
	if h0 != 0 {
		aN = S
		aO = T
		aP = U
		aQ = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aN = S
	aO = T
	aP = U
	aQ = V
	goto h
j:
	if aY == 0 {
		aN = aZ
		aO = a0
		aP = a1
		aQ = a2
		goto h
	}
	R = aY
	S = aZ
	T = a0
	U = a1
	V = a2
	goto b
c:
	hX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hX {
		aY = K
		aZ = L
		a0 = O
		a1 = P
		a2 = Q
		goto j
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hY
	if hY != 0 {
		aY = K
		aZ = L
		a0 = O
		a1 = P
		a2 = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aY = K
	aZ = L
	a0 = O
	a1 = P
	a2 = Q
	goto j
w:
	hW = 0
	K = hW
	L = hW
	N = c7
	O = c8
	P = c9
	Q = da
	goto c
d:
	hV = 0
	c7 = aJ
	c8 = hV
	c9 = hV
	da = aK
	goto w
W:
	iJ = m.Env.PyList_Append(m, b, W)
	a = m.M
	if iJ != -1 {
		goto bE
	}
	aJ = W
	aK = 248
	goto d
bF:
	iN = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	al = iN
	goto bG
bH:
	iO = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[4])))
	iP = m.G5
	if cj == iP {
		goto bI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	iR = m.G15
	if dt == iR {
		goto Y
	}
	if iQ&268435456 == 0 {
		goto Y
	}
bI:
	iS = m.Env.PyNumber_Remainder(m, cj, al)
	a = m.M
	X = iS
bJ:
	if X != 0 {
		goto bK
	}
	aJ = al
	aK = 249
	goto d
Y:
	iT = m.Env.PyUnicode_Format(m, cj, al)
	a = m.M
	X = iT
	goto bJ
bK:
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dw <= bm {
		goto aa
	}
	if bm <= dw>>1 {
		goto aa
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dx {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dx + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm + 1
	iU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(iU+bm<<2))) = X
bM:
	dy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	iW = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[5])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if dB == 0 {
		goto bN
	}
	iY = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, d, dA)
	a = m.M
	am = iY
bO:
	dC = 0
	if am != 0 {
		goto bP
	}
	g = b
	h = c
	i = 0
	j = dC
	k = f
	l = 250
	goto a
aa:
	iV = m.Env.PyList_Append(m, b, X)
	a = m.M
	if iV != -1 {
		goto bM
	}
	aF = X
	aG = 249
	goto g
bN:
	iZ = m.Env.PyObject_GetAttr(m, d, dA)
	a = m.M
	am = iZ
	goto bO
bP:
	i0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[6])))
	i1 = m.G5
	if ck == i1 {
		goto bQ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(dD)+84))
	i3 = m.G15
	if dD == i3 {
		goto ac
	}
	if i2&268435456 == 0 {
		goto ac
	}
bQ:
	i4 = m.Env.PyNumber_Remainder(m, ck, am)
	a = m.M
	Y = i4
bR:
	if Y != 0 {
		goto bS
	}
	aF = am
	aG = 250
	goto g
ac:
	i5 = m.Env.PyUnicode_Format(m, ck, am)
	a = m.M
	Y = i5
	goto bR
bS:
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dE {
		goto ad
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dF
	if dF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dG <= bn {
		goto ae
	}
	if bn <= dG>>1 {
		goto ae
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dH + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(i6+bn<<2))) = Y
bU:
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto af
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ
	if dJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	i8 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[7])))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if dL == 0 {
		goto bV
	}
	ja = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, d, dK)
	a = m.M
	an = ja
bW:
	if an != 0 {
		goto bX
	}
	g = b
	h = c
	i = 0
	j = dC
	k = f
	l = 251
	goto a
ae:
	i7 = m.Env.PyList_Append(m, b, Y)
	a = m.M
	if i7 != -1 {
		goto bU
	}
	aJ = Y
	aK = 250
	goto d
bV:
	jb = m.Env.PyObject_GetAttr(m, d, dK)
	a = m.M
	an = jb
	goto bW
bX:
	jc = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[8])))
	jd = m.G5
	if cl == jd {
		goto bY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	je = *(*int32)(unsafe.Add(a, uint32(dM)+84))
	jf = m.G15
	if dM == jf {
		goto ag
	}
	if je&268435456 == 0 {
		goto ag
	}
bY:
	jg = m.Env.PyNumber_Remainder(m, cl, an)
	a = m.M
	Z = jg
bZ:
	if Z != 0 {
		goto b0
	}
	aJ = an
	aK = 251
	goto d
ag:
	jh = m.Env.PyUnicode_Format(m, cl, an)
	a = m.M
	Z = jh
	goto bZ
b0:
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dP <= bo {
		goto ai
	}
	if bo <= dP>>1 {
		goto ai
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dQ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo + 1
	ji = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ji+bo<<2))) = Z
b2:
	dR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dR {
		goto aj
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS
	if dS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	jk = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[9])))
	jl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if dU == 0 {
		goto b3
	}
	jm = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	ao = jm
b4:
	dV = 0
	if ao != 0 {
		goto b5
	}
	g = b
	h = c
	i = 0
	j = dV
	k = f
	l = 252
	goto a
ai:
	jj = m.Env.PyList_Append(m, b, Z)
	a = m.M
	if jj != -1 {
		goto b2
	}
	aF = Z
	aG = 251
	goto g
b3:
	jn = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	ao = jn
	goto b4
b5:
	jo = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[10])))
	jp = m.G5
	if cm == jp {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(dW)+84))
	jr = m.G15
	if dW == jr {
		goto ak
	}
	if jq&268435456 == 0 {
		goto ak
	}
b6:
	js = m.Env.PyNumber_Remainder(m, cm, ao)
	a = m.M
	aa = js
b7:
	if aa != 0 {
		goto b8
	}
	aF = ao
	aG = 252
	goto g
ak:
	jt = m.Env.PyUnicode_Format(m, cm, ao)
	a = m.M
	aa = jt
	goto b7
b8:
	dX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dZ <= bp {
		goto am
	}
	if bp <= dZ>>1 {
		goto am
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d0 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp + 1
	ju = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ju+bp<<2))) = aa
ca:
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
an:
	jw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[11])))
	jx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if d4 == 0 {
		goto cb
	}
	jy = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, d, d3)
	a = m.M
	ap = jy
cc:
	if ap != 0 {
		goto cd
	}
	g = b
	h = c
	i = 0
	j = dV
	k = f
	l = 253
	goto a
am:
	jv = m.Env.PyList_Append(m, b, aa)
	a = m.M
	if jv != -1 {
		goto ca
	}
	aJ = aa
	aK = 252
	goto d
cb:
	jz = m.Env.PyObject_GetAttr(m, d, d3)
	a = m.M
	ap = jz
	goto cc
cd:
	jA = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[12])))
	jB = m.G5
	if cn == jB {
		goto ce
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	jD = m.G15
	if d5 == jD {
		goto ao
	}
	if jC&268435456 == 0 {
		goto ao
	}
ce:
	jE = m.Env.PyNumber_Remainder(m, cn, ap)
	a = m.M
	ab = jE
cf:
	if ab != 0 {
		goto cg
	}
	aJ = ap
	aK = 253
	goto d
ao:
	jF = m.Env.PyUnicode_Format(m, cn, ap)
	a = m.M
	ab = jF
	goto cf
cg:
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d7
	if d7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d8 <= bq {
		goto aq
	}
	if bq <= d8>>1 {
		goto aq
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq + 1
	jG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(jG+bq<<2))) = ab
ci:
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ar
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eb
	if eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	jI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[13])))
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if ed == 0 {
		goto cj
	}
	jK = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, d, ec)
	a = m.M
	aq = jK
ck:
	co = 0
	if aq != 0 {
		goto cl
	}
	g = b
	h = c
	i = 0
	j = co
	k = f
	l = 254
	goto a
aq:
	jH = m.Env.PyList_Append(m, b, ab)
	a = m.M
	if jH != -1 {
		goto ci
	}
	aF = ab
	aG = 253
	goto g
cj:
	jL = m.Env.PyObject_GetAttr(m, d, ec)
	a = m.M
	aq = jL
	goto ck
cl:
	jM = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[14])))
	jN = m.G5
	if cp == jN {
		goto cm
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(ee)+84))
	jP = m.G15
	if ee == jP {
		goto as
	}
	if jO&268435456 == 0 {
		goto as
	}
cm:
	jQ = m.Env.PyNumber_Remainder(m, cp, aq)
	a = m.M
	ac = jQ
cn:
	if ac != 0 {
		goto co
	}
	aF = aq
	aG = 254
	goto g
as:
	jR = m.Env.PyUnicode_Format(m, cp, aq)
	a = m.M
	ac = jR
	goto cn
co:
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eh <= br {
		goto au
	}
	if br <= eh>>1 {
		goto au
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ei {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ei + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br + 1
	jS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(jS+br<<2))) = ac
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	el = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[15])))
	cq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[16])))
	jV = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jU, cq, jV)
	a = m.M
	if a3 == 0 {
		goto cr
	}
	em = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < em {
		ad = a3
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = em + 1
	ad = a3
aw:
	jZ = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[17])))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if eq == 0 {
		goto cs
	}
	j1 = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, d, ep)
	a = m.M
	aR = j1
ct:
	if aR == 0 {
		hQ = ad
		goto ax
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j4 = m.G32
	if j3 == j4 {
		goto cu
	}
	a4 = ad
	ev = c + 60
	aS = 0
	ew = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aS
	ex = 0
	aI = Fn492(m, a4, ev, ew, ex)
	a = m.M
	if aS == ex {
		goto x
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	eA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ay:
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
az:
	if aI != 0 {
		goto cw
	}
	c6 = 0
aA:
	g = b
	h = c
	i = 0
	j = c6
	k = f
	l = 255
	goto a
au:
	jT = m.Env.PyList_Append(m, b, ac)
	a = m.M
	if jT != -1 {
		goto cq
	}
	aJ = ac
	aK = 254
	goto d
cr:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cx
	}
	jW = m.G8
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, en, jX)
	a = m.M
	if jY == 0 {
		c6 = co
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eo = Fn509(m, cq)
	a = m.M
	if eo == 0 {
		c6 = co
		goto aA
	}
	ad = eo
	goto aw
cs:
	j2 = m.Env.PyObject_GetAttr(m, d, ep)
	a = m.M
	aR = j2
	goto ct
aB:
	hU = 0
	R = hR
	S = hU
	T = hU
	U = hS
	V = hT
	goto b
ax:
	hR = hQ
	hS = 0
	hT = 255
	goto aB
cu:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	er = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < er {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = er + 1
cy:
	es = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < es {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = es + 1
cz:
	et = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < et {
		goto aC
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eu
	if eu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	a4 = cr
	ev = c + 56
	aS = cs
	ew = 2
	goto cv
cw:
	j5 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[18])))
	j6 = m.G5
	if ct == j6 {
		goto cA
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	j8 = m.G15
	if eE == j8 {
		goto aD
	}
	if j7&268435456 == 0 {
		goto aD
	}
cA:
	j9 = m.Env.PyNumber_Remainder(m, ct, aI)
	a = m.M
	ae = j9
cB:
	if ae != 0 {
		goto cC
	}
	aJ = aI
	aK = 255
	goto d
aD:
	ka = m.Env.PyUnicode_Format(m, ct, aI)
	a = m.M
	ae = ka
	goto cB
cC:
	eF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eH <= bs {
		goto aF
	}
	if bs <= eH>>1 {
		goto aF
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eI {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eI + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs + 1
	kb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+bs<<2))) = ae
cE:
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	kd = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[19])))
	ke = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eM == 0 {
		goto cF
	}
	kf = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, d, eL)
	a = m.M
	A = kf
cG:
	if A != 0 {
		goto cH
	}
	eN = 0
	g = b
	h = c
	i = eN
	j = eN
	k = f
	l = 256
	goto a
aF:
	kc = m.Env.PyList_Append(m, b, ae)
	a = m.M
	if kc == -1 {
		hQ = ae
		goto ax
	}
	goto cE
cF:
	kg = m.Env.PyObject_GetAttr(m, d, eL)
	a = m.M
	A = kg
	goto cG
cH:
	kh = m.G33
	if A == kh {
		goto aH
	}
	ki = m.G34
	if A == ki {
		goto aH
	}
	kj = m.G5
	if A != kj {
		goto cI
	}
aH:
	kk = m.G33
	eR = base.B2i32(A == kk)
cJ:
	eS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eS {
		goto aI
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eT
	if eT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	if eR != 0 {
		goto cK
	}
	e = 0
y:
	kM = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[20])))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if fq == 0 {
		goto cL
	}
	kO = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, d, fp)
	a = m.M
	C = kO
cM:
	if C != 0 {
		goto cN
	}
	g = b
	h = c
	i = 0
	j = e
	k = f
	l = 260
	goto a
cI:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eO <= eP {
		eR = eP
		goto cJ
	}
	eQ = 0
	aY = A
	aZ = eO
	a0 = eQ
	a1 = eQ
	a2 = 256
	goto j
cK:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[21])))
	if eU <= bt {
		goto aJ
	}
	if bt <= eU>>1 {
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eV {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eV + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt + 1
	km = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(km+bt<<2))) = bu
cP:
	ko = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[19])))
	kp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if eY == 0 {
		goto cQ
	}
	kq = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, eX)
	a = m.M
	aT = kq
cR:
	eZ = 258
	if aT == 0 {
		cc = eZ
		goto t
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aT
	s = Fn492(m, kt, c+60, -2147483647, cu)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e0 {
		goto aK
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e1
	if e1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	e2 = 0
	if s == e2 {
		g = b
		h = c
		i = e2
		j = cu
		k = f
		l = eZ
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ku = m.G22
	if e3 == ku {
		goto cS
	}
	kv = m.G16
	if e3 != kv {
		goto cT
	}
cS:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if e4 <= 1073741823 {
		goto cU
	}
	n = s
	bz = 0
	a5 = 0
z:
	ar = bz
	B = 0
A:
	if a5 != 0 {
		goto cV
	}
	ky = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kz = m.G22
	fa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ky != kz {
		goto cW
	}
	if fa <= ar {
		goto l
	}
	kA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(kA+ar<<2)))
	fb = *(*int32)(unsafe.Add(a, uint32(cx)))
	if fb < 1073741824 {
		fd = fb
		cz = cx
		goto aL
	}
	cA = cx
aM:
	as = cA
	bA = ar + 1
cX:
	if B == 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fi {
		goto B
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fj
	if fj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	kE = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[23])))
	kF = m.G5
	if cB == kF {
		goto cY
	}
	fk = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(fk)+84))
	kH = m.G15
	if fk == kH {
		goto aN
	}
	if kG&268435456 == 0 {
		goto aN
	}
cY:
	kI = m.Env.PyNumber_Remainder(m, cB, as)
	a = m.M
	af = kI
cZ:
	if af != 0 {
		goto c0
	}
	aB = n
	aC = 0
	aD = as
	aE = 259
	goto e
aJ:
	kn = m.Env.PyList_Append(m, b, bu)
	a = m.M
	if kn != -1 {
		goto cP
	}
	eW = 0
	g = b
	h = c
	i = eW
	j = eW
	k = f
	l = 257
	goto a
cQ:
	kr = m.Env.PyObject_GetAttr(m, d, eX)
	a = m.M
	aT = kr
	goto cR
aO:
	if 1073741823 < cw {
		n = bw
		bz = bx
		a5 = by
		goto z
	}
	e9 = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e9
	if e9 != 0 {
		n = bw
		bz = bx
		a5 = by
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = bw
	bz = bx
	a5 = by
	goto z
cT:
	e7 = 258
	cv = 0
	bv = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bv == cv {
		hR = s
		hS = cv
		hT = e7
		goto aB
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kw)+112))
	if e8 != 0 {
		goto c1
	}
	R = s
	S = bv
	T = 0
	U = cv
	V = e7
	goto b
cU:
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = e5
	e6 = 0
	bw = s
	cw = e5
	bx = e6
	by = e6
	goto aO
c1:
	kx = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = bv
	cw = kx
	bx = -1
	by = e8
	goto aO
l:
	fg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fg {
		e = B
		goto y
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fh
	if fh != 0 {
		e = B
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = B
	goto y
cV:
	fe = m.T0[a5].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if fe != 0 {
		as = fe
		bA = ar
		goto cX
	}
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto l
	}
	kB = m.G37
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = Fn507(m, ff, kC)
	a = m.M
	if kD != 0 {
		goto c2
	}
	aB = n
	aC = 0
	aD = B
	aE = 258
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(cz))) = fd + 1
	cA = cz
	goto aM
cW:
	if fa <= ar {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n+16+ar<<2)))
	fc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fc {
		cA = cy
		goto aM
	}
	fd = fc
	cz = cy
	goto aL
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aN:
	kJ = m.Env.PyUnicode_Format(m, cB, as)
	a = m.M
	af = kJ
	goto cZ
c0:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fl <= bB {
		goto aP
	}
	if bB <= fl>>1 {
		goto aP
	}
	fm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fm {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fm + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB + 1
	kK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(kK+bB<<2))) = af
c4:
	fn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fn {
		ar = bA
		B = as
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fo
	if fo != 0 {
		ar = bA
		B = as
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ar = bA
	B = as
	goto A
aP:
	kL = m.Env.PyList_Append(m, b, af)
	a = m.M
	if kL != -1 {
		goto c4
	}
	R = af
	S = n
	T = 0
	U = as
	V = 259
	goto b
cL:
	kP = m.Env.PyObject_GetAttr(m, d, fp)
	a = m.M
	C = kP
	goto cM
cN:
	kQ = m.G33
	if C == kQ {
		goto aQ
	}
	kR = m.G34
	if C == kR {
		goto aQ
	}
	kS = m.G5
	if C != kS {
		goto c5
	}
aQ:
	kT = m.G33
	ft = base.B2i32(C == kT)
c6:
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	if ft != 0 {
		goto c7
	}
	u = 0
C:
	ll = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[24])))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if f2 == 0 {
		goto c8
	}
	ln = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, d, f1)
	a = m.M
	E = ln
c9:
	if E != 0 {
		goto da
	}
	g = b
	h = c
	i = u
	j = e
	k = f
	l = 264
	goto a
c5:
	fr = 0
	fs = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if fr <= fs {
		ft = fs
		goto c6
	}
	aN = C
	aO = fr
	aP = e
	aQ = 260
	goto h
D:
	K = 0
	L = c2
	N = c3
	O = c4
	P = e
	Q = c5
	goto c
c7:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kU = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[25])))
	if fw <= bC {
		goto aS
	}
	if bC <= fw>>1 {
		goto aS
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fx {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fx + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC + 1
	kV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(kV+bC<<2))) = bD
dc:
	kX = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[20])))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fz == 0 {
		goto dd
	}
	kZ = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, d, fy)
	a = m.M
	aU = kZ
de:
	fA = 262
	cC = 0
	if aU == cC {
		g = b
		h = c
		i = cC
		j = e
		k = f
		l = fA
		goto a
	}
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fB
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aU
	t = Fn492(m, k2, c+60, -2147483647, fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fC {
		goto aT
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fD
	if fD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	if t == 0 {
		g = b
		h = c
		i = cC
		j = e
		k = f
		l = fA
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k3 = m.G22
	if fE == k3 {
		goto df
	}
	k4 = m.G16
	if fE != k4 {
		goto dg
	}
df:
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if fF <= 1073741823 {
		goto dh
	}
	o = t
	bI = 0
	a6 = 0
E:
	D = 0
	at = bI
F:
	if a6 != 0 {
		goto di
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k8 = m.G22
	fK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if k7 != k8 {
		goto dj
	}
	if fK <= at {
		goto m
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(k9+at<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if fL < 1073741824 {
		fN = fL
		cG = cE
		goto aU
	}
	cH = cE
aV:
	au = cH
	bJ = at + 1
dk:
	if D == 0 {
		goto G
	}
	fS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fS {
		goto G
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fT
	if fT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	ld = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[26])))
	le = m.G5
	if cI == le {
		goto dl
	}
	fU = *(*int32)(unsafe.Add(a, uint32(au)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(fU)+84))
	lg = m.G15
	if fU == lg {
		goto aW
	}
	if lf&268435456 == 0 {
		goto aW
	}
dl:
	lh = m.Env.PyNumber_Remainder(m, cI, au)
	a = m.M
	ag = lh
dm:
	fV = 263
	fW = 0
	if ag != 0 {
		goto dn
	}
	K = fW
	L = 0
	N = o
	O = au
	P = e
	Q = fV
	goto c
aS:
	kW = m.Env.PyList_Append(m, b, bD)
	a = m.M
	if kW != -1 {
		goto dc
	}
	g = b
	h = c
	i = 0
	j = e
	k = f
	l = 261
	goto a
dd:
	k0 = m.Env.PyObject_GetAttr(m, d, fy)
	a = m.M
	aU = k0
	goto de
aX:
	if 1073741823 < cD {
		o = bF
		bI = bG
		a6 = bH
		goto E
	}
	fJ = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fJ
	if fJ != 0 {
		o = bF
		bI = bG
		a6 = bH
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = bF
	bI = bG
	a6 = bH
	goto E
dg:
	bE = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if bE != 0 {
		goto do
	}
	aB = t
	aC = 0
	aD = e
	aE = 262
	goto e
dh:
	fG = fF + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	fH = 0
	cD = fG
	bF = t
	bG = fH
	bH = fH
	goto aX
do:
	k5 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(k5)+112))
	if fI == 0 {
		c2 = t
		c3 = bE
		c4 = 0
		c5 = 262
		goto D
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(t)))
	cD = k6
	bF = bE
	bG = -1
	bH = fI
	goto aX
m:
	fQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fQ {
		u = D
		goto C
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fR
	if fR != 0 {
		u = D
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = D
	goto C
di:
	fO = m.T0[a6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if fO != 0 {
		au = fO
		bJ = at
		goto dk
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto m
	}
	la = m.G37
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = Fn507(m, fP, lb)
	a = m.M
	if lc != 0 {
		goto dp
	}
	c7 = o
	c8 = D
	c9 = e
	da = 262
	goto w
aU:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fN + 1
	cH = cG
	goto aV
dj:
	if fK <= at {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o+16+at<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fM {
		cH = cF
		goto aV
	}
	fN = fM
	cG = cF
	goto aU
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aW:
	li = m.Env.PyUnicode_Format(m, cI, au)
	a = m.M
	ag = li
	goto dm
dn:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fX <= bK {
		goto aY
	}
	if bK <= fX>>1 {
		goto aY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fY {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK + 1
	lj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(lj+bK<<2))) = ag
dr:
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fZ {
		D = au
		at = bJ
		goto F
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f0
	if f0 != 0 {
		D = au
		at = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	D = au
	at = bJ
	goto F
aY:
	lk = m.Env.PyList_Append(m, b, ag)
	a = m.M
	if lk != -1 {
		goto dr
	}
	K = fW
	L = ag
	N = o
	O = au
	P = e
	Q = fV
	goto c
c8:
	lo = m.Env.PyObject_GetAttr(m, d, f1)
	a = m.M
	E = lo
	goto c9
da:
	lp = m.G33
	if E == lp {
		goto aZ
	}
	lq = m.G34
	if E == lq {
		goto aZ
	}
	lr = m.G5
	if E != lr {
		goto ds
	}
aZ:
	ls = m.G33
	f5 = base.B2i32(E == ls)
dt:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f6 {
		goto a0
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f7
	if f7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a0:
	if f5 == 0 {
		w = u
		goto n
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lt = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[27])))
	if f8 <= bL {
		goto a1
	}
	if bL <= f8>>1 {
		goto a1
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f9 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = f9 + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL + 1
	lu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(lu+bL<<2))) = bM
dv:
	lw = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[24])))
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if gb == 0 {
		goto dw
	}
	ly = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, d, ga)
	a = m.M
	aV = ly
dx:
	gc = 266
	if aV == 0 {
		g = b
		h = c
		i = u
		j = e
		k = f
		l = gc
		goto a
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gd
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aV
	v = Fn492(m, lB, c+60, -2147483647, gd)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ge {
		goto a2
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf
	if gf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a2:
	if v == 0 {
		g = b
		h = c
		i = u
		j = e
		k = f
		l = gc
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lC = m.G22
	if gg == lC {
		goto dy
	}
	lD = m.G16
	if gg != lD {
		goto dz
	}
dy:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if gh <= 1073741823 {
		goto dA
	}
	p = v
	bR = 0
	a7 = 0
H:
	av = bR
	F = u
I:
	if a7 != 0 {
		goto dB
	}
	lG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lH = m.G22
	gn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if lG != lH {
		goto dC
	}
	if gn <= av {
		goto o
	}
	lI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(lI+av<<2)))
	gp = *(*int32)(unsafe.Add(a, uint32(cL)))
	if gp < 1073741824 {
		gr = gp
		cN = cL
		goto a3
	}
	cO = cL
a4:
	bS = av + 1
	aw = cO
dD:
	if F == 0 {
		goto J
	}
	gw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gw {
		goto J
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gx
	if gx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	lM = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[26])))
	lN = m.G5
	if cP == lN {
		goto dE
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(gy)+84))
	lP = m.G15
	if gy == lP {
		goto a5
	}
	if lO&268435456 == 0 {
		goto a5
	}
dE:
	lQ = m.Env.PyNumber_Remainder(m, cP, aw)
	a = m.M
	ah = lQ
dF:
	if ah != 0 {
		goto dG
	}
	R = p
	S = 0
	T = aw
	U = e
	V = 267
	goto b
ds:
	f3 = 0
	f4 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f3 <= f4 {
		f5 = f4
		goto dt
	}
	K = f3
	L = 0
	N = E
	O = u
	P = e
	Q = 264
	goto c
n:
	lU = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[28])))
	lV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if gE == 0 {
		goto dH
	}
	lW = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, d, gD)
	a = m.M
	G = lW
dI:
	if G != 0 {
		goto dJ
	}
	g = b
	h = c
	i = w
	j = e
	k = f
	l = 268
	goto a
a1:
	lv = m.Env.PyList_Append(m, b, bM)
	a = m.M
	if lv != -1 {
		goto dv
	}
	g = b
	h = c
	i = u
	j = e
	k = f
	l = 265
	goto a
dw:
	lz = m.Env.PyObject_GetAttr(m, d, ga)
	a = m.M
	aV = lz
	goto dx
a6:
	if 1073741823 < cK {
		p = bO
		bR = bP
		a7 = bQ
		goto H
	}
	gm = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gm
	if gm != 0 {
		p = bO
		bR = bP
		a7 = bQ
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = bO
	bR = bP
	a7 = bQ
	goto H
dz:
	gk = 266
	cJ = 0
	bN = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bN == cJ {
		c2 = cJ
		c3 = v
		c4 = u
		c5 = gk
		goto D
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lE)+112))
	if gl == 0 {
		K = bN
		L = cJ
		N = v
		O = u
		P = e
		Q = gk
		goto c
	}
	lF = *(*int32)(unsafe.Add(a, uint32(v)))
	bO = bN
	bP = -1
	cK = lF
	bQ = gl
	goto a6
dA:
	gi = gh + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	gj = 0
	bO = v
	bP = gj
	cK = gi
	bQ = gj
	goto a6
o:
	gu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gu {
		w = F
		goto n
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gv
	if gv != 0 {
		w = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = F
	goto n
dB:
	gs = m.T0[a7].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if gs != 0 {
		bS = av
		aw = gs
		goto dD
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto o
	}
	lJ = m.G37
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = Fn507(m, gt, lK)
	a = m.M
	if lL != 0 {
		goto dK
	}
	R = p
	S = 0
	T = F
	U = e
	V = 266
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(cN))) = gr + 1
	cO = cN
	goto a4
dC:
	if gn <= av {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p+16+av<<2)))
	gq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gq {
		cO = cM
		goto a4
	}
	gr = gq
	cN = cM
	goto a3
dK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
a5:
	lR = m.Env.PyUnicode_Format(m, cP, aw)
	a = m.M
	ah = lR
	goto dF
dG:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gz <= bT {
		goto a7
	}
	if bT <= gz>>1 {
		goto a7
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gA {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT + 1
	lS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(lS+bT<<2))) = ah
dM:
	gB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gB {
		av = bS
		F = aw
		goto I
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gC
	if gC != 0 {
		av = bS
		F = aw
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	av = bS
	F = aw
	goto I
a7:
	lT = m.Env.PyList_Append(m, b, ah)
	a = m.M
	if lT != -1 {
		goto dM
	}
	K = p
	L = 0
	N = ah
	O = aw
	P = e
	Q = 267
	goto c
dH:
	lX = m.Env.PyObject_GetAttr(m, d, gD)
	a = m.M
	G = lX
	goto dI
dJ:
	lY = m.G33
	if G == lY {
		goto a8
	}
	lZ = m.G34
	if G == lZ {
		goto a8
	}
	l4 = m.G5
	if G != l4 {
		goto dN
	}
a8:
	l5 = m.G33
	gH = base.B2i32(G == l5)
dO:
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	if gH == 0 {
		y = w
		goto p
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l6 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[29])))
	if gK <= bU {
		goto ba
	}
	if bU <= gK>>1 {
		goto ba
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gL {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l7+bU<<2))) = bV
dQ:
	l9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[28])))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if gN == 0 {
		goto dR
	}
	mb = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, d, gM)
	a = m.M
	aW = mb
dS:
	gO = 270
	if aW == 0 {
		g = b
		h = c
		i = w
		j = e
		k = f
		l = gO
		goto a
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gP
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aW
	x = Fn492(m, me, c+60, -2147483647, gP)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gQ {
		goto bb
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gR
	if gR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bb:
	if x == 0 {
		g = b
		h = c
		i = w
		j = e
		k = f
		l = gO
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mf = m.G22
	if gS == mf {
		goto dT
	}
	mg = m.G16
	if gS != mg {
		goto dU
	}
dT:
	gT = *(*int32)(unsafe.Add(a, uint32(x)))
	if gT <= 1073741823 {
		goto dV
	}
	q = x
	b0 = 0
	a8 = 0
K:
	H = w
	ax = b0
L:
	if a8 != 0 {
		goto dW
	}
	mj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mk = m.G22
	gZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mj != mk {
		goto dX
	}
	if gZ <= ax {
		goto q
	}
	ml = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ml+ax<<2)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if g0 < 1073741824 {
		g2 = g0
		cT = cR
		goto bc
	}
	cU = cR
bd:
	ay = cU
	b1 = ax + 1
dY:
	if H == 0 {
		goto M
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g7 {
		goto M
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g8
	if g8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	mp = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[26])))
	mq = m.G5
	if cV == mq {
		goto dZ
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	ms = m.G15
	if g9 == ms {
		goto be
	}
	if mr&268435456 == 0 {
		goto be
	}
dZ:
	mt = m.Env.PyNumber_Remainder(m, cV, ay)
	a = m.M
	ai = mt
d0:
	if ai != 0 {
		goto d1
	}
	aB = q
	aC = ay
	aD = e
	aE = 271
	goto e
dN:
	gF = 0
	gG = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if gF <= gG {
		gH = gG
		goto dO
	}
	aY = G
	aZ = gF
	a0 = w
	a1 = e
	a2 = 268
	goto j
p:
	mx = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[30])))
	my = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if hf == 0 {
		goto d2
	}
	mz = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, d, he)
	a = m.M
	I = mz
d3:
	if I != 0 {
		goto d4
	}
	g = b
	h = c
	i = y
	j = e
	k = f
	l = 272
	goto a
ba:
	l8 = m.Env.PyList_Append(m, b, bV)
	a = m.M
	if l8 != -1 {
		goto dQ
	}
	g = b
	h = c
	i = w
	j = e
	k = f
	l = 269
	goto a
dR:
	mc = m.Env.PyObject_GetAttr(m, d, gM)
	a = m.M
	aW = mc
	goto dS
bf:
	if 1073741823 < cQ {
		q = bX
		b0 = bY
		a8 = bZ
		goto K
	}
	gY = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gY
	if gY != 0 {
		q = bX
		b0 = bY
		a8 = bZ
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = bX
	b0 = bY
	a8 = bZ
	goto K
dU:
	gW = 270
	bW = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bW != 0 {
		goto d5
	}
	R = x
	S = 0
	T = w
	U = e
	V = gW
	goto b
dV:
	gU = gT + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = gU
	gV = 0
	bX = x
	cQ = gU
	bY = gV
	bZ = gV
	goto bf
d5:
	mh = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(mh)+112))
	if gX == 0 {
		R = x
		S = bW
		T = w
		U = e
		V = gW
		goto b
	}
	mi = *(*int32)(unsafe.Add(a, uint32(x)))
	bX = bW
	cQ = mi
	bY = -1
	bZ = gX
	goto bf
q:
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g5 {
		y = H
		goto p
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g6
	if g6 != 0 {
		y = H
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = H
	goto p
dW:
	g3 = m.T0[a8].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if g3 != 0 {
		ay = g3
		b1 = ax
		goto dY
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto q
	}
	mm = m.G37
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = Fn507(m, g4, mn)
	a = m.M
	if mo != 0 {
		goto d6
	}
	aB = q
	aC = H
	aD = e
	aE = 270
	goto e
bc:
	*(*int32)(unsafe.Add(a, uint32(cT))) = g2 + 1
	cU = cT
	goto bd
dX:
	if gZ <= ax {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(q+16+ax<<2)))
	g1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < g1 {
		cU = cS
		goto bd
	}
	g2 = g1
	cT = cS
	goto bc
d6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
be:
	mu = m.Env.PyUnicode_Format(m, cV, ay)
	a = m.M
	ai = mu
	goto d0
d1:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ha <= b2 {
		goto bg
	}
	if b2 <= ha>>1 {
		goto bg
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = hb + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2 + 1
	mv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(mv+b2<<2))) = ai
d8:
	hc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hc {
		H = ay
		ax = b1
		goto L
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hd
	if hd != 0 {
		H = ay
		ax = b1
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	H = ay
	ax = b1
	goto L
bg:
	mw = m.Env.PyList_Append(m, b, ai)
	a = m.M
	if mw != -1 {
		goto d8
	}
	R = ai
	S = q
	T = ay
	U = e
	V = 271
	goto b
d2:
	mA = m.Env.PyObject_GetAttr(m, d, he)
	a = m.M
	I = mA
	goto d3
d4:
	mB = m.G33
	if I == mB {
		goto bh
	}
	mC = m.G34
	if I == mC {
		goto bh
	}
	mD = m.G5
	if I != mD {
		goto d9
	}
bh:
	mE = m.G33
	hh = base.B2i32(I == mE)
ea:
	hi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hi {
		goto bi
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hj
	if hj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bi:
	if hh == 0 {
		ba = y
		goto r
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mF = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[31])))
	if hk <= b3 {
		goto bj
	}
	if b3 <= hk>>1 {
		goto bj
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hl {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hl + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3 + 1
	mG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(mG+b3<<2))) = b4
ec:
	mI = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[30])))
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if hn == 0 {
		goto ed
	}
	mK = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, d, hm)
	a = m.M
	aX = mK
ee:
	ho = 274
	if aX == 0 {
		g = b
		h = c
		i = y
		j = e
		k = f
		l = ho
		goto a
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hp
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aX
	z = Fn492(m, mN, c+60, -2147483647, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hq {
		goto bk
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hr
	if hr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bk:
	if z == 0 {
		g = b
		h = c
		i = y
		j = e
		k = f
		l = ho
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mO = m.G22
	if hs == mO {
		goto ef
	}
	mP = m.G16
	if hs != mP {
		goto eg
	}
ef:
	ht = *(*int32)(unsafe.Add(a, uint32(z)))
	if ht <= 1073741823 {
		goto eh
	}
	r = z
	b9 = 0
	a9 = 0
N:
	J = y
	az = b9
O:
	if a9 != 0 {
		goto ei
	}
	mS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mT = m.G22
	hy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if mS != mT {
		goto ej
	}
	if hy <= az {
		goto s
	}
	mU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(mU+az<<2)))
	hz = *(*int32)(unsafe.Add(a, uint32(cX)))
	if hz < 1073741824 {
		hB = hz
		cZ = cX
		goto bl
	}
	c0 = cX
bm:
	ca = az + 1
	aA = c0
ek:
	if J == 0 {
		goto P
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hG {
		goto P
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hH
	if hH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	mY = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[26])))
	mZ = m.G5
	if c1 == mZ {
		goto el
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(hI)+84))
	m1 = m.G15
	if hI == m1 {
		goto bn
	}
	if m0&268435456 == 0 {
		goto bn
	}
el:
	m2 = m.Env.PyNumber_Remainder(m, c1, aA)
	a = m.M
	aj = m2
em:
	hJ = 275
	hK = 0
	if aj != 0 {
		goto en
	}
	K = hK
	L = 0
	N = r
	O = aA
	P = e
	Q = hJ
	goto c
d9:
	hg = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= hg {
		hh = hg
		goto ea
	}
	aN = I
	aO = y
	aP = e
	aQ = 272
	goto h
r:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[32])))
	hP = m.Env.PyUnicode_Join(m, m7, b)
	a = m.M
	if hP == 0 {
		goto eo
	}
	cd = b
	bc = c
	bd = ba
	be = e
	bf = hP
	goto bw
bj:
	mH = m.Env.PyList_Append(m, b, b4)
	a = m.M
	if mH != -1 {
		goto ec
	}
	g = b
	h = c
	i = y
	j = e
	k = f
	l = 273
	goto a
ed:
	mL = m.Env.PyObject_GetAttr(m, d, hm)
	a = m.M
	aX = mL
	goto ee
bo:
	if 1073741823 < cW {
		r = b6
		b9 = b7
		a9 = b8
		goto N
	}
	hx = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hx
	if hx != 0 {
		r = b6
		b9 = b7
		a9 = b8
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = b6
	b9 = b7
	a9 = b8
	goto N
eg:
	b5 = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if b5 != 0 {
		goto ep
	}
	aB = z
	aC = y
	aD = e
	aE = 274
	goto e
eh:
	hu = ht + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hu
	hv = 0
	cW = hu
	b6 = z
	b7 = hv
	b8 = hv
	goto bo
ep:
	mQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(mQ)+112))
	if hw == 0 {
		c2 = z
		c3 = b5
		c4 = y
		c5 = 274
		goto D
	}
	mR = *(*int32)(unsafe.Add(a, uint32(z)))
	cW = mR
	b6 = b5
	b7 = -1
	b8 = hw
	goto bo
s:
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		ba = J
		goto r
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hF
	if hF != 0 {
		ba = J
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ba = J
	goto r
ei:
	hC = m.T0[a9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if hC != 0 {
		ca = az
		aA = hC
		goto ek
	}
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto s
	}
	mV = m.G37
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = Fn507(m, hD, mW)
	a = m.M
	if mX != 0 {
		goto eq
	}
	c7 = r
	c8 = J
	c9 = e
	da = 274
	goto w
bl:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hB + 1
	c0 = cZ
	goto bm
ej:
	if hy <= az {
		goto s
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r+16+az<<2)))
	hA = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hA {
		c0 = cY
		goto bm
	}
	hB = hA
	cZ = cY
	goto bl
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bn:
	m3 = m.Env.PyUnicode_Format(m, c1, aA)
	a = m.M
	aj = m3
	goto em
en:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hL <= cb {
		goto bp
	}
	if cb <= hL>>1 {
		goto bp
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hM {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hM + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb + 1
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(m4+cb<<2))) = aj
es:
	hN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hN {
		J = aA
		az = ca
		goto O
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hO
	if hO != 0 {
		J = aA
		az = ca
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	J = aA
	az = ca
	goto O
bp:
	m5 = m.Env.PyList_Append(m, b, aj)
	a = m.M
	if m5 != -1 {
		goto es
	}
	K = hK
	L = aj
	N = r
	O = aA
	P = e
	Q = hJ
	goto c
eo:
	g = b
	h = c
	i = ba
	j = e
	k = f
	l = 276
	goto a
}
func Fn1356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, iN, b, iO, bT, bU, c0, bV, iP, iQ, ae, bf, iR, iS, iT, bg int32
	var c1, an, aF, c2, c3, iU, bW, iV, aG, c4, bh, iW, iX, iY, c5, c6 int32
	var c7, iZ, i0, i1, c8, bX, c9, R, i2, i3, bi, bY, da, db, dc, dd int32
	var ao, aH, de, df, dg, c, dh, di, dj, dk, dl, bZ, b0, aI, dm, d int32
	var e, i4, i5, i6, i7, dn, do, dp, bj, i, dq, i8, dr, i9, ja, jb int32
	var jc, aJ, b1, ds, dt, jd, du, je, jf, jg, jh, ji, dv, jj, dw, jk int32
	var aK, dx, jl, dy, bk, dz, dA, dB, jm, dC, jn, dD, jo, jp, t, dE int32
	var jq, b2, jr, aL, dF, dG, js, jt, ju, dH, G, jv, dI, jw, dJ, jx int32
	var jy, B, dK, dL, dM, jz, jA, bl, b3, dN, dO, dP, dQ, ap, aM, dR int32
	var dS, jB, jC, C, dT, dU, dV, dW, b4, jD, jE, dX, bm, dY, jF, dZ int32
	var jG, jH, jI, b5, bn, d0, d1, d2, d3, d4, d5, d6, jJ, b6, jK, aN int32
	var d7, d8, jL, jM, jN, b7, b8, S, jO, b9, af, jP, d9, ca, ea, cb int32
	var eb, jQ, ag, u, v, ec, ed, jR, cc, jS, aO, ee, ef, jT, jU, jV int32
	var eg, cd, eh, T, jW, jX, bo, bp, ei, ej, ek, el, em, aP, aq, en int32
	var n, eo, ep, eq, er, aQ, U, es, jY, jZ, et, eu, bq, ev, j0, ew int32
	var ce, ex, ey, aR, j1, j2, j3, j4, cf, ez, eA, j5, j6, j7, aS, eB int32
	var cg, eC, ch, eD, eE, y, eF, eG, ci, j8, cj, ar, eH, eI, eJ, eK int32
	var eL, j9, eM, eN, ka, kb, kc, kd, ke, eO, eP, w, eQ, eR, aT, eS int32
	var eT, kf, kg, eU, br, eV, kh, eW, ki, kj, kk, ck, bs, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, f, x, z, j, bt, e6, e7, e8, e9, bu int32
	var fa, fb, bv, fc, fd, V, cl, fe, as, ff, at, fg, H, g, fh, kl int32
	var cm, km, aU, fi, fj, kn, ko, kp, fk, I, kq, fl, kr, fm, ks, kt int32
	var k, fn, fo, ku, kv, kw, kx, fp, ky, fq, cn, fr, co, cp, fs, ft int32
	var cq, fu, kz, aV, fv, cr, cs, fw, kA, fx, ct, au, kB, kC, kD, bw int32
	var cu, fy, cv, fz, kE, fA, cw, fB, kF, fC, aW, cx, kG, bx, fD, fE int32
	var kH, kI, by, fF, fG, fH, fI, fJ, fK, aX, fL, J, fM, fN, kJ, cy int32
	var kK, aY, fO, fP, kL, kM, kN, fQ, K, kO, kP, cz, cA, fR, fS, fT int32
	var fU, aZ, fV, av, fW, ah, fX, fY, fZ, f0, cB, f1, f2, f3, kQ, cC int32
	var kR, a0, f4, f5, kS, kT, kU, f6, L, kV, kW, cD, cE, f7, f8, f9 int32
	var ga, a1, gb, aw, gc, D, gd, ge, gf, gg, a2, gh, kX, kY, gi, bz int32
	var gj, kZ, gk, k0, k1, k2, gl, bA, gm, gn, gp, gq, gr, gs, k3, gt int32
	var k4, gu, k5, k6, h, gv, k7, cF, k8, a3, gw, gx, k9, la, lb, gy int32
	var N, lc, gz, ld, gA, le, lf, A, bB, gB, gC, lg, ax, gD, lh, li int32
	var cG, W, gE, gF, gG, lj, lk, gH, ll, lm, ln, lo, lp, lq, cH, cI int32
	var gI, gJ, gK, gL, gM, a4, ay, gN, E, gO, gP, gQ, gR, gS, gT, cJ int32
	var lr, ls, gU, bC, gV, lt, gW, lu, lv, lw, gX, bD, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, cK, g7, g8, cL, g9, ha, hb, bE, hc, hd, he int32
	var bF, hf, hg, hh, hi, hj, hk, hl, az, aA, hm, hn, ho, cM, cN, cO int32
	var X, Y, Z, aa, ab, hp, cP, a5, a6, a7, hq, hr, a8, a9, bG, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, O, cQ, lx, hB, hC, cR, hD, ba int32
	var hE, cS, hF, bb, bc, hG, hH, hI, hJ, bH, hK, hL, hM, hN, hO, hP int32
	var aB, bI, bJ, ly, lz, bK, hQ, hR, hS, hT, hU, hV, bL, ai, aj, ak int32
	var hW, bM, hX, hY, hZ, h0, bd, h1, h2, al, lA, h3, lB, h4, lC, lD int32
	var h5, cT, lE, lF, lG, lH, h6, h7, cU, P, h8, h9, lI, lJ, ia, bN int32
	var ib, lK, ic, lL, lM, lN, cV, bO, id, ie, ig, ih, ii, ij, ik, il int32
	var lO, lP, lQ, lR, lS, im, lT, lU, cW, in, io, ip, iq, ir, o, p int32
	var q, l, r, s, bP, is, it, iu, iv, ac, Q, F, am, ad, bQ, iw int32
	var ix, iy, iz, bR, iA, iB, iC, lV, cX, iD, iE, cY, iF, iG, aC, aD int32
	var aE, iH, iI, iJ, iK, bS, iL, iM, be int32
	var lW int64
	_, _, _, _, _, _, _, _, _ = iT, iY, j4, j7, kc, kI, lo, lz, lS
	cZ = 0
	iN = m.G0
	b = iN - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	iO = m.G1
	lW = *(*int64)(unsafe.Add(a, uint32(iO)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lW
	if l3 == cZ {
		goto aq
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto e
	}
	if bT == 0 {
		goto aq
	}
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto bD
	default:
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 25455
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 99017
	iW = m.G26
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bh+98397, b+80)
	a = m.M
e:
	c9 = m.G1
	Fn1009(m, c9+25428, 2198, c9+2354)
	a = m.M
	be = 0
j:
	m.G0 = b + 176
	return be
s:
	if aE == 0 {
		goto t
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iH {
		goto t
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iI
	if iI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	if aD == 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iJ {
		goto u
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iK
	if iK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bS == 0 {
		be = aC
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iL {
		be = aC
		goto j
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iM
	if iM != 0 {
		be = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	be = aC
	goto j
as:
	if 1073741823 < cX {
		goto at
	}
	iG = cX + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iG
	if iG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
at:
	aC = iD
	aD = iE
	aE = iF
	goto s
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bQ == 0 {
		goto v
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iw {
		goto v
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ix
	if ix != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	if F == 0 {
		goto w
	}
	iy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iy {
		goto w
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iz
	if iz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		goto x
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iA {
		goto x
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iB
	if iB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
x:
	iC = m.G1
	Fn1009(m, iC+25428, am, iC+2354)
	a = m.M
	if Q != 0 {
		goto bF
	}
	aC = 0
	aD = ac
	aE = ad
	goto s
a:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bP == 0 {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < is {
		goto y
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = it
	if it != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iu {
		goto z
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iv
	if iv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	ac = p
	Q = q
	F = o
	am = r
	ad = s
	goto d
bG:
	aI = b + 172
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	d = an
	e = dm
f:
	i4 = m.G33
	if d == i4 {
		goto au
	}
	i5 = m.G34
	if d == i5 {
		goto au
	}
	i6 = m.G5
	if d != i6 {
		goto bH
	}
au:
	i7 = m.G33
	dp = base.B2i32(d == i7)
bI:
	if dp != 0 {
		goto bJ
	}
	az = d
	aA = e
k:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if hm <= 1073741823 {
		goto bK
	}
	aC = c
	aD = az
	aE = aA
	goto s
A:
	b0 = 0
	o = bZ
	p = an
	q = b0
	l = b0
	r = 2202
	s = b0
	goto a
av:
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i3 = m.G32
	if i2 == i3 {
		goto bL
	}
	ao = 0
	aH = R
	de = b + 172
	df = -2147483648
bM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	c = Fn1001(m, aH, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if ao == dg {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto aw
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	if c != 0 {
		goto bG
	}
	bZ = dl
	goto A
bN:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto ax
	}
	iZ = m.G8
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, c7, i0)
	a = m.M
	if i1 != 0 {
		goto bO
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c8
	bZ = c8
	goto A
bP:
	if ae == 0 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6
	if c6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
C:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c2 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c2 + 1
bQ:
	c3 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[34])))
	bW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[35])))
	iV = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bW, iV)
	a = m.M
	if aG == 0 {
		goto bN
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c4 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = c4 + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	R = aG
	goto av
aq:
	if l2 != 1 {
		goto bE
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c1 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	an = bg
	goto C
ar:
	bV = 0
	iP = m.G1
	iQ = Fn1155(m, l3, l1+l2<<2, b+168, bV, b+140, l2, bT, iP+25455, bV)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iQ < bV {
		goto bP
	}
	if l2 != 0 {
		an = ae
		goto C
	}
	if ae != 0 {
		an = ae
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf + 25455
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf + 99017
	iR = m.G26
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, bf+98397, b+112)
	a = m.M
	goto e
bD:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c0 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	goto ar
ax:
	bX = Fn1012(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	if bX != 0 {
		R = bX
		goto av
	}
	bZ = 0
	goto A
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bL:
	bi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < da {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = da + 1
bU:
	db = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < db {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = db + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dc {
		goto ay
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dd
	if dd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	ao = bY
	aH = bi
	de = b + 168
	df = 1
	goto bM
az:
	ir = 0
	o = ir
	p = d
	q = c
	l = ir
	r = 2208
	s = e
	goto a
aA:
	o = iq
	p = d
	q = c
	l = 0
	r = 2207
	s = e
	goto a
bW:
	o = ip
	p = d
	q = c
	l = 0
	r = 2209
	s = e
	goto a
bH:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dn <= do {
		dp = do
		goto bI
	}
	o = dn
	p = d
	q = c
	l = 0
	r = 2203
	s = e
	goto a
aB:
	lA = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[36])))
	lB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(lB)+64))
	if h4 == 0 {
		goto bX
	}
	lC = m.G1
	lD = m.Env.Py_EnterRecursiveCall(m, lC+12836)
	a = m.M
	if lD != 0 {
		goto D
	}
	h5 = 0
	cT = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, al, h3, h5)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cT == h5 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	P = cT
bZ:
	h8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h8 {
		goto aC
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h9
	if h9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lJ = m.G22
	if lI != lJ {
		goto b0
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ia <= bN {
		goto aD
	}
	if bN <= ia>>1 {
		goto aD
	}
	ib = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ib {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ib + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	lK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lK+bN<<2))) = P
l:
	ig = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ig {
		goto aE
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ih
	if ih != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+56))
	if ik == ii {
		goto b2
	}
	il = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if il != 0 {
		goto b3
	}
b2:
	lO = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lO
	lP = m.G1
	lQ = m.G26
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, lP+62991, b+64)
	a = m.M
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = im
	ac = d
	Q = c
	F = im
	am = 2211
	ad = e
	goto d
m:
	hW = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = ag
	if bM == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hX {
		goto E
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hY
	if hY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hZ {
		goto F
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h0
	if h0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bd = 0
	if v == bd {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h1 {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h2
	if h2 != 0 {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = bd
	p = f
	q = c
	l = ai
	r = aj
	s = ak
	goto a
aF:
	ai = 0
	aj = 2216
	ak = j
	goto m
aG:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	if a5 == bG {
		goto G
	}
	hs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hs {
		goto G
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ht
	if ht != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	if a8 == 0 {
		goto H
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hu {
		goto H
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hv
	if hv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
H:
	if a7 == 0 {
		goto I
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hw {
		goto I
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hx
	if hx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
I:
	if a6 == 0 {
		goto J
	}
	hy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hy {
		goto J
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hz
	if hz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	hA = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	O = *(*int32)(unsafe.Add(a, uint32(hA)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(hA))) = cQ
	if O == cQ {
		goto b4
	}
	lx = m.G5
	if O != lx {
		goto b5
	}
b4:
	if O == 0 {
		goto K
	}
	hB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hB {
		goto K
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hC
	if hC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	hF = 0
	bb = hF
	bc = hF
	hG = cQ
b6:
	Fn1169(m, a9, b+152, b+148, b+144)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hH {
		goto aH
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hI
	if hI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hG
	if bH == 0 {
		goto L
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hK {
		goto L
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hL
	if hL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
L:
	if bc == 0 {
		goto M
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hM {
		goto M
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hN
	if hN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if bb == 0 {
		goto N
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hO {
		goto N
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hP
	if hP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
N:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ == 0 {
		goto aI
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if ly == aB {
		goto aI
	}
	lz = m.Env.PyException_SetTraceback(m, bJ, aB)
	a = m.M
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = bJ
	if bK == 0 {
		goto O
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hQ {
		goto O
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hR
	if hR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
O:
	if bI == 0 {
		goto P
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hS {
		goto P
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hT
	if hT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hU {
		goto Q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV
	if hV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	ai = bL
	aj = hq
	ak = hr
	goto m
aJ:
	cP = 0
	a5 = cP
	a6 = cP
	a7 = cP
	hq = 2217
	hr = j
	a8 = hp
	goto aG
aK:
	hp = 0
	goto aJ
c:
	a5 = X
	a6 = Y
	a7 = Z
	hq = aa
	hr = ah
	a8 = ab
	goto aG
R:
	cO = 0
	X = cO
	Y = cO
	Z = cO
	aa = cM
	ab = cN
	goto c
aL:
	cM = 2218
	cN = cB
	goto R
aM:
	ho = 0
	X = ho
	Y = h
	Z = ho
	aa = 2220
	ab = a2
	goto c
bJ:
	bj = 0
	i = Fn1176(m, d, bj, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	if i == 0 {
		ac = d
		Q = c
		F = bj
		am = 2204
		ad = e
		goto d
	}
	dq = 1
	i8 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[37])))
	if i == dr {
		bk = dq
		goto S
	}
	i9 = m.G5
	if i == i9 {
		goto aN
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jb = m.G15
	if ja != jb {
		goto b7
	}
	jc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jc != 1 {
		goto aN
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b1 = aJ & 32
	ds = int32(uint32(aJ)>>2) & 7
	if ds == 1 {
		goto b8
	}
	if ds != 2 {
		goto b9
	}
	if b1 == 0 {
		goto ca
	}
	if aJ&64 != 0 {
		goto cb
	}
	dt = 28
cc:
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(i+dt))))
	aK = jd
n:
	if aK == 44 {
		bk = dq
		goto S
	}
aN:
	bk = 0
S:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto aO
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aO:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	if bk == dB {
		goto cd
	}
	jm = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[38])))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if dD == 0 {
		goto ce
	}
	jo = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	t = jo
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	if t != 0 {
		goto cg
	}
	ac = d
	Q = c
	F = bj
	am = 2207
	ad = e
	goto d
b7:
	dx = 0
	jl = m.Env.PyObject_RichCompare(m, i, dr, int32(2))
	a = m.M
	dy = Fn1191(m, jl)
	a = m.M
	if dx <= dy {
		bk = dy
		goto S
	}
	o = dx
	p = d
	q = c
	l = 0
	r = 2204
	s = e
	goto a
b9:
	if b1 == 0 {
		goto ch
	}
	if aJ&64 != 0 {
		goto ci
	}
	dv = 28
cj:
	dw = i + dv
ck:
	jk = *(*int32)(unsafe.Add(a, uint32(dw)))
	aK = jk
	goto n
ca:
	jh = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(jh))))
	aK = ji
	goto n
b8:
	if b1 == 0 {
		goto cl
	}
	if aJ&64 != 0 {
		goto cm
	}
	du = 28
cn:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(i+du))))
	aK = je
	goto n
cb:
	dt = 20
	goto cc
cl:
	jf = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	aK = jg
	goto n
cm:
	du = 20
	goto cn
ch:
	jj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dw = jj
	goto ck
ci:
	dv = 20
	goto cj
cd:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(S)+92))
	b9 = jO
co:
	af = *(*int32)(unsafe.Add(a, uint32(b9)))
	if af == 0 {
		goto cp
	}
	jP = m.G5
	if af != jP {
		goto cq
	}
cp:
	d9 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if d9 != 0 {
		b9 = d9
		goto co
	}
	ca = 0
	ag = ca
	u = ca
	v = ca
cr:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ec
	ed = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[34])))
	cc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[39])))
	jS = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cc, jS)
	a = m.M
	if aO == ec {
		goto cs
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	T = aO
cu:
	jW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jX = m.G32
	if jW == jX {
		goto cv
	}
	em = -2147483647
	aP = T
	aq = 0
	en = aI
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	n = Fn1001(m, aP, en, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	if aq == 0 {
		goto T
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eo {
		goto T
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ep
	if ep != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto aP
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	U = 2214
	if n == aQ {
		f = d
		x = aQ
		z = U
		j = e
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jY = m.G16
	if es == jY {
		goto cx
	}
	jZ = m.G22
	if es != jZ {
		goto cy
	}
	et = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if et != 2 {
		aR = et
		goto aQ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ev {
		ew = eu
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ev + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ew = j0
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bq
	ce = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ex {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ex + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	ch = bq
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto aS
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	if eE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w = ch
U:
	if e == 0 {
		goto V
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto aT
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kg = m.G22
	if kf != kg {
		goto cB
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eU <= br {
		goto aU
	}
	if br <= eU>>1 {
		goto aU
	}
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eV + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br + 1
	kh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kh+br<<2))) = w
o:
	if u == 0 {
		goto W
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if ag == 0 {
		goto X
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e1 {
		goto X
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e2
	if e2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if v == 0 {
		d = aT
		e = w
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e3 {
		d = aT
		e = w
		goto f
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e4
	if e4 != 0 {
		d = aT
		e = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = aT
	e = w
	goto f
ce:
	jp = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	t = jp
	goto cf
cg:
	dE = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[34])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[40])))
	jr = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jq, b2, jr)
	a = m.M
	if aL == 0 {
		goto cD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		G = aL
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF + 1
	G = aL
aV:
	jv = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[41])))
	jw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if dJ == 0 {
		goto cE
	}
	jx = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, G, dI)
	a = m.M
	B = jx
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	dK = 2208
	if B != 0 {
		goto cG
	}
	o = G
	p = d
	q = c
	l = 0
	r = dK
	s = e
	goto a
cD:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto cH
	}
	js = m.G8
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_GivenExceptionMatches(m, dG, jt)
	a = m.M
	if ju == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	dH = Fn1012(m, b2)
	a = m.M
	if dH == 0 {
		goto az
	}
	G = dH
	goto aV
cE:
	jy = m.Env.PyObject_GetAttr(m, G, dI)
	a = m.M
	B = jy
	goto cF
cG:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto aW
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aW:
	jz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jA = m.G32
	if jz == jA {
		goto cI
	}
	ap = 0
	aM = B
	dR = -2147483647
	dS = aI
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jC
	C = Fn1001(m, aM, dS, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	if ap == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto Y
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	dV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dV {
		goto aX
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW
	if dW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	if C != 0 {
		goto cK
	}
	o = 0
	p = d
	q = c
	l = b4
	r = dK
	s = e
	goto a
cI:
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dN {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dN + 1
cL:
	dO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dO + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto aY
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aY:
	ap = b3
	aM = bl
	dR = 2
	dS = b + 168
	goto cJ
cK:
	jD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jE = m.G22
	if jD != jE {
		goto cN
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dX <= bm {
		goto aZ
	}
	if bm <= dX>>1 {
		goto aZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dY + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bm + 1
	jF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(jF+bm<<2))) = C
p:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto a0
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d3
	if d3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d4 {
		goto a1
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d5
	if d5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a1:
	d6 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[34])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[43])))
	jK = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, b6, jK)
	a = m.M
	if aN == 0 {
		goto cP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	al = aN
	goto aB
cN:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	b5 = 0
	bn = m.Env.PyObject_VectorcallMethod(m, jI, b+168, int32(-2147483646), b5)
	a = m.M
	if bn == b5 {
		iq = b5
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto p
aZ:
	dZ = 0
	jG = m.Env.PyList_Append(m, t, C)
	a = m.M
	if dZ <= jG {
		goto p
	}
	iq = dZ
	goto aA
cP:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto a2
	}
	jL = m.G8
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, d8, jM)
	a = m.M
	if jN != 0 {
		goto cR
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	o = b7
	p = d
	q = c
	l = b7
	r = 2210
	s = e
	goto a
a2:
	b8 = Fn1012(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	if b8 != 0 {
		al = b8
		goto aB
	}
	o = 0
	p = d
	q = c
	l = b4
	r = 2210
	s = e
	goto a
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cq:
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ea {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ea + 1
cS:
	cb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eb {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eb + 1
cT:
	jQ = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ag = af
	u = cb
	v = jQ
	goto cr
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto Z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e6 {
		goto Z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Z:
	if x == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto aa
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bu == 0 {
		goto ab
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fa {
		goto ab
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fb
	if fb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv == 0 {
		goto ac
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fc {
		goto ac
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd
	if fd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	V = *(*int32)(unsafe.Add(a, uint32(S)+88))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	if V != 0 {
		goto cU
	}
	fe = 0
	H = fe
	g = fe
ad:
	fh = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[34])))
	cm = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[40])))
	km = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cm, km)
	a = m.M
	if aU == 0 {
		goto cV
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fi {
		I = aU
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fi + 1
	I = aU
a3:
	kq = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[45])))
	kr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fm == 0 {
		goto cW
	}
	ks = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, I, fl)
	a = m.M
	k = ks
cX:
	if k != 0 {
		goto cY
	}
	ai = I
	aj = 2216
	ak = j
	goto m
cs:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto a4
	}
	jT = m.G8
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, ef, jU)
	a = m.M
	if jV != 0 {
		goto cZ
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eg
	eh = eg
c0:
	f = d
	x = eh
	z = 2214
	j = e
	goto b
a4:
	cd = Fn1012(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	if cd != 0 {
		T = cd
		goto cu
	}
	eh = 0
	goto c0
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cv:
	bo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ei {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ei + 1
c1:
	ej = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ej {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	ek = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ek {
		goto a5
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = el
	if el != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a5:
	em = 2
	aP = bp
	aq = bo
	en = b + 168
	goto cw
cy:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y == 0 {
		f = d
		x = aQ
		z = U
		j = e
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eF {
		goto a6
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	if eG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a6:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ci
	j8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	ar = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	if ar == ci {
		eI = ci
		goto c3
	}
	eH = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	if eH != 0 {
		goto c4
	}
	eI = 1
c3:
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto a7
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	eL = 0
	j9 = Fn1263(m)
	a = m.M
	if j9 != 0 {
		f = d
		x = eL
		z = U
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI
	eM = m.G1
	if ar != 0 {
		goto c5
	}
	eN = 26280
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM + eN
	ka = m.G39
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, eM+49410, b+48)
	a = m.M
	f = d
	x = eL
	z = U
	j = e
	goto b
c7:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	eB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eB {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eB + 1
c8:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	eC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eC {
		ch = aS
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eC + 1
	ch = aS
	goto aR
aQ:
	if aR < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j1 = m.G1
	j2 = m.G39
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+98481, b+16)
	a = m.M
	f = d
	x = aQ
	z = U
	j = e
	goto b
cx:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ey == 2 {
		goto c7
	}
	aR = ey
	goto aQ
c9:
	cf = 0
	if aR < cf {
		f = d
		x = cf
		z = U
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	ez = m.G1
	if aR == 1 {
		goto da
	}
	eA = 26280
db:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez + eA
	j5 = m.G39
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, ez+49410, b+32)
	a = m.M
	f = d
	x = cf
	z = U
	j = e
	goto b
da:
	eA = 99017
	goto db
c4:
	kd = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ke = Fn1266(m, kd, 2)
	a = m.M
	if 0 <= ke {
		goto dc
	}
	f = d
	x = y
	z = U
	j = e
	goto b
c5:
	eN = 99017
	goto c6
dc:
	eO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eO {
		w = ar
		goto U
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eP
	if eP != 0 {
		w = ar
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	w = ar
	goto U
a8:
	f = aT
	x = e5
	z = 2215
	j = w
	goto b
cB:
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	ck = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kk, b+168, int32(-2147483646), ck)
	a = m.M
	if bs == ck {
		e5 = ck
		goto a8
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto o
aU:
	eW = 0
	ki = m.Env.PyList_Append(m, c, w)
	a = m.M
	if eW <= ki {
		goto o
	}
	e5 = eW
	goto a8
cU:
	as = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	ff = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ff {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ff + 1
dd:
	at = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	if at == 0 {
		H = 0
		g = as
		goto ad
	}
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fg {
		H = at
		g = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fg + 1
	H = at
	g = as
	goto ad
cV:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto de
	}
	kn = m.G8
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, fj, ko)
	a = m.M
	if kp == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fk = Fn1012(m, cm)
	a = m.M
	if fk == 0 {
		goto aF
	}
	I = fk
	goto a3
cW:
	kt = m.Env.PyObject_GetAttr(m, I, fl)
	a = m.M
	k = kt
	goto cX
cY:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto a9
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	if g == k {
		bx = 1
		goto ae
	}
	ku = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+84))
	if -1 < kv {
		goto af
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kw&64 == 0 {
		goto af
	}
	kx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < fp {
		goto ba
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ky&64 == 0 {
		goto ba
	}
	fq = 1
	if g == k {
		aV = fq
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cn == 0 {
		goto df
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if 1 <= fr {
		goto dg
	}
	fv = 0
dh:
	bx = fv
ae:
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fD {
		goto bb
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fE
	if fE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bb:
	if V == 0 {
		goto bc
	}
	kH = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if kH == H {
		goto bc
	}
	kI = m.Env.PyException_SetTraceback(m, V, H)
	a = m.M
bc:
	by = *(*int32)(unsafe.Add(a, uint32(S)+88))
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = V
	if by == 0 {
		goto ag
	}
	fF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fF {
		goto ag
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fG
	if fG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ag:
	if g == 0 {
		goto ah
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto ah
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if H == 0 {
		goto ai
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fJ {
		goto ai
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fK
	if fK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	if bx == aX {
		ai = aX
		aj = z
		ak = j
		goto m
	}
	fL = m.G1
	Fn1009(m, fL+25428, z, fL+2354)
	a = m.M
	Fn1169(m, S, b+156, b+160, b+164)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fM {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fM + 1
di:
	fN = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[34])))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[46])))
	kK = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, cy, kK)
	a = m.M
	if aY == 0 {
		goto dj
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		K = aY
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO + 1
	K = aY
bd:
	kO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kP = m.G32
	if kO == kP {
		goto dk
	}
	aZ = K
	fV = -2147483647
	av = 0
	fW = aI
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	ah = Fn1001(m, aZ, fW, fV)
	a = m.M
	if av == 0 {
		goto aj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fX {
		goto aj
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fY
	if fY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	fZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fZ {
		goto be
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f0
	if f0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
be:
	cB = 0
	if ah == cB {
		hp = cB
		goto aJ
	}
	if j == 0 {
		goto ak
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f2
	if f2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	f3 = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[34])))
	cC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[47])))
	kR = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cC, kR)
	a = m.M
	if a0 == 0 {
		goto dm
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f4 {
		L = a0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = f4 + 1
	L = a0
bf:
	kV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kW = m.G32
	if kV == kW {
		goto dn
	}
	a1 = L
	gb = -2147483647
	aw = 0
	gc = aI
do:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	D = Fn1001(m, a1, gc, gb)
	a = m.M
	if aw == 0 {
		goto al
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gd {
		goto al
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ge
	if ge != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	gf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gf {
		goto bg
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gg
	if gg != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bg:
	a2 = 0
	gh = 2218
	if D == a2 {
		cM = gh
		cN = a2
		goto R
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = m.G22
	if kX != kY {
		goto dp
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gi <= bz {
		goto bh
	}
	if bz <= gi>>1 {
		goto bh
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gj {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gj + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz + 1
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kZ+bz<<2))) = D
q:
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto bi
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	k3 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[38])))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if gu == 0 {
		goto dr
	}
	k5 = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, c, gt)
	a = m.M
	h = k5
ds:
	if h != 0 {
		goto dt
	}
	cM = 2219
	cN = a2
	goto R
af:
	kG = m.Env.PyErr_GivenExceptionMatches(m, g, k)
	a = m.M
	bx = kG
	goto ae
ba:
	if fp&67108864 == 0 {
		goto af
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= cr {
		goto du
	}
	cx = 0
bj:
	bx = cx
	goto ae
g:
	fv = aV
	goto dh
df:
	cq = g
dv:
	if cq == 0 {
		goto dw
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fu != k {
		cq = fu
		goto dv
	}
	aV = fq
	goto g
dg:
	co = cn + 16
	cp = fr + -1
dx:
	fs = *(*int32)(unsafe.Add(a, uint32(co)))
	ft = base.B2i32(fs == k)
	if fs == k {
		aV = ft
		goto g
	}
	if cp != 0 {
		co = co + 4
		cp = cp + -1
		goto dx
	}
	aV = ft
	goto g
dw:
	kz = m.G30
	aV = base.B2i32(k == kz)
	goto g
du:
	cs = k + 16
	fw = cr
dy:
	kA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if g == kA {
		goto dz
	}
	fx = fw + -1
	if fx != 0 {
		cs = cs + 4
		fw = fx
		goto dy
	}
	ct = 0
dA:
	au = *(*int32)(unsafe.Add(a, uint32(k+16+ct<<2)))
	kB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+84))
	if -1 < kC {
		goto h
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if kD&64 == 0 {
		goto h
	}
	bw = 1
	if g == au {
		aW = bw
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cu == 0 {
		goto dB
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if fy < 1 {
		goto h
	}
	cv = cu + 16
	fz = fy
dC:
	kE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if kE == au {
		aW = bw
		goto i
	}
	fA = fz + -1
	if fA == 0 {
		goto h
	}
	cv = cv + 4
	fz = fA
	goto dC
dz:
	cx = 1
	goto bj
i:
	cx = aW
	goto bj
dD:
	aW = 0
	goto i
h:
	fC = ct + 1
	if fC != cr {
		ct = fC
		goto dA
	}
	goto dD
dB:
	cw = g
dE:
	if cw == 0 {
		goto dF
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if fB != au {
		cw = fB
		goto dE
	}
	aW = bw
	goto i
dF:
	kF = m.G30
	if au == kF {
		aW = bw
		goto i
	}
	goto h
dj:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto dG
	}
	kL = m.G8
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, fP, kM)
	a = m.M
	if kN == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	fQ = Fn1012(m, cy)
	a = m.M
	if fQ == 0 {
		goto aK
	}
	K = fQ
	goto bd
dk:
	cz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fR {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fR + 1
dH:
	fS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fS {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fS + 1
dI:
	fT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fT {
		goto bk
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fU
	if fU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bk:
	aZ = cz
	fV = 2
	av = cA
	fW = b + 168
	goto dl
dm:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto dJ
	}
	kS = m.G8
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_GivenExceptionMatches(m, f5, kT)
	a = m.M
	if kU == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	f6 = Fn1012(m, cC)
	a = m.M
	if f6 == 0 {
		goto aL
	}
	L = f6
	goto bf
dn:
	cD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f7 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f7 + 1
dK:
	f8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < f8 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = f8 + 1
dL:
	f9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f9 {
		goto bl
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ga
	if ga != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bl:
	a1 = cD
	gb = 2
	aw = cE
	gc = b + 168
	goto do
dM:
	gp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gp {
		goto q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gq
	if gq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto q
bm:
	gn = 0
	X = gm
	Y = D
	Z = gn
	aa = gh
	ab = gn
	goto c
dp:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gl = 0
	bA = m.Env.PyObject_VectorcallMethod(m, k2, b+168, int32(-2147483646), gl)
	a = m.M
	if bA != 0 {
		goto dM
	}
	gm = gl
	goto bm
bh:
	gk = 0
	k0 = m.Env.PyList_Append(m, c, D)
	a = m.M
	if k0 < gk {
		gm = gk
		goto bm
	}
	goto q
dr:
	k6 = m.Env.PyObject_GetAttr(m, c, gt)
	a = m.M
	h = k6
	goto ds
dt:
	gv = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[34])))
	cF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[40])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cF, k8)
	a = m.M
	if a3 == 0 {
		goto dN
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gw {
		N = a3
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw + 1
	N = a3
bn:
	lc = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[41])))
	ld = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gA == 0 {
		goto dO
	}
	le = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, N, gz)
	a = m.M
	A = le
dP:
	bB = 2220
	if A != 0 {
		goto dQ
	}
	X = N
	Y = h
	Z = 0
	aa = bB
	ab = a2
	goto c
dN:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto dR
	}
	k9 = m.G8
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gx, la)
	a = m.M
	if lb == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	gy = Fn1012(m, cF)
	a = m.M
	if gy == 0 {
		goto aM
	}
	N = gy
	goto bn
dO:
	lf = m.Env.PyObject_GetAttr(m, N, gz)
	a = m.M
	A = lf
	goto dP
dQ:
	gB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gB {
		goto bo
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gC
	if gC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bo:
	lg = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[48])))
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gD {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gD + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	cG = 0
	W = m.Env.PyObject_VectorcallMethod(m, li, b+168, int32(-2147483646), cG)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gE {
		goto bp
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gF
	if gF != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bp:
	if W == 0 {
		X = 0
		Y = h
		Z = cG
		aa = bB
		ab = A
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	lj = m.G15
	if gG == lj {
		goto dT
	}
	lk = m.G5
	if W != lk {
		gH = m.G1
		ll = *(*int32)(unsafe.Add(a, uint32(gG)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gH + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ll
		lm = m.G26
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		lo = m.Env.PyErr_Format(m, ln, gH+26051, b)
		a = m.M
		X = W
		Y = h
		Z = cG
		aa = bB
		ab = A
		goto c
	}
dT:
	lp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lq = m.G32
	if lp == lq {
		goto dU
	}
	gM = -2147483647
	a4 = A
	ay = 0
	gN = aI
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	E = Fn1001(m, a4, gN, gM)
	a = m.M
	if ay == 0 {
		goto am
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gO {
		goto am
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP
	if gP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gQ {
		goto bq
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gR
	if gR != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	gS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gS {
		goto br
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gT
	if gT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	if E != 0 {
		goto dW
	}
	cJ = 0
	X = cJ
	Y = h
	Z = cJ
	aa = bB
	ab = cJ
	goto c
dU:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gI + 1
dX:
	gJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gJ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gJ + 1
dY:
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gK {
		goto bs
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gL
	if gL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	gM = 2
	a4 = cH
	ay = cI
	gN = b + 168
	goto dV
dW:
	lr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ls = m.G22
	if lr != ls {
		goto dZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gU <= bC {
		goto bt
	}
	if bC <= gU>>1 {
		goto bt
	}
	gV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gV {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gV + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bC + 1
	lt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lt+bC<<2))) = E
r:
	g1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g1 {
		goto bu
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g2
	if g2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto bv
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g4
	if g4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bv:
	g5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g5 {
		goto bw
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g6
	if g6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < g7 {
		goto bx
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = g8
	if g8 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	g9 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < g9 {
		goto by
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ha
	if ha != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
by:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hb
	bE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bE == hb {
		goto an
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
an:
	he = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = ag
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	if bF == hf {
		goto ao
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hg {
		goto ao
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hh
	if hh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ao:
	if u == 0 {
		goto ap
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto ap
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	if v == 0 {
		az = f
		aA = ah
		goto k
	}
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hk {
		az = f
		aA = ah
		goto k
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hl
	if hl != 0 {
		az = f
		aA = ah
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	az = f
	aA = ah
	goto k
d1:
	gZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gZ {
		goto r
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	if g0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto r
bz:
	X = 0
	Y = h
	Z = E
	aa = 2219
	ab = gY
	goto c
dZ:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	gX = 0
	bD = m.Env.PyObject_VectorcallMethod(m, lw, b+168, int32(-2147483646), gX)
	a = m.M
	if bD != 0 {
		goto d1
	}
	gY = gX
	goto bz
bt:
	gW = 0
	lu = m.Env.PyList_Append(m, h, E)
	a = m.M
	if lu < gW {
		gY = gW
		goto bz
	}
	goto r
bK:
	hn = hm + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	cX = hn
	iD = c
	iE = az
	cY = c
	iF = aA
	goto as
b5:
	cR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hD {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hD + 1
d2:
	ba = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ba != 0 {
		goto d3
	}
	cS = 0
bA:
	bb = cS
	bc = cR
	hG = O
	goto b6
d3:
	hE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hE {
		cS = ba
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hE + 1
	cS = ba
	goto bA
bX:
	h7 = 0
	cU = m.Env.PyObject_Call(m, al, h3, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	if cU != 0 {
		P = cU
		goto bZ
	}
	ac = d
	Q = c
	F = h7
	am = 2210
	ad = e
	goto d
D:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h6
	ac = d
	Q = c
	F = h6
	am = 2210
	ad = e
	goto d
bY:
	lE = m.Env.PyErr_Occurred(m)
	a = m.M
	if lE != 0 {
		goto D
	}
	lF = m.G1
	lG = m.G28
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	m.Env.PyErr_SetString(m, lH, lF+47128)
	a = m.M
	goto D
bB:
	goto bW
b0:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cV = 0
	bO = m.Env.PyObject_VectorcallMethod(m, lN, b+168, int32(-2147483646), cV)
	a = m.M
	if bO == cV {
		ip = cV
		goto bB
	}
	id = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < id {
		goto l
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ie
	if ie != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto l
aD:
	ic = 0
	lL = m.Env.PyList_Append(m, c, P)
	a = m.M
	if ic <= lL {
		goto l
	}
	ip = ic
	goto bB
b3:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[50])))
	cW = m.T0[il].(func(*base.Module, int32, int32) int32)(m, d, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	if cW == 0 {
		ac = d
		Q = c
		F = 0
		am = 2211
		ad = e
		goto d
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < in {
		goto bC
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = io
	if io != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = cW
	goto f
bF:
	lV = *(*int32)(unsafe.Add(a, uint32(Q)))
	cX = lV
	iD = 0
	iE = ac
	cY = Q
	iF = ad
	goto as
}
func Fn3128(m *base.Module, l0 int32) int32 {
	a := m.M
	var hQ, c, hR, cb, hS, hT, hU, cc, cd, bf, bC, ce, cf, cg, ch, ci int32
	var cj, bD, hV, hW, hX, hY, bE, ck, bF, cl, hZ, cm, bG, h0, cn, h1 int32
	var co, cp, cq, cr, cs, ct, cu, bH, s, aZ, cv, cw, bI, h2, h3, aw int32
	var bg, Z, h4, h5, cx, cy, h6, cz, cA, bJ, a0, h7, h8, bK, bh, bL int32
	var bM, bi, bj, bN, bk, bO, bP, h9, ia, cB, cC, bl, ib, bm, cD, cE int32
	var ic, cF, cG, id, y, cH, ie, cI, ig, cJ, ih, cK, ii, cL, ij, cM int32
	var ik, cN, il, cO, im, cP, cQ, cR, bQ, cS, in, io, ip, cT, cU, iq int32
	var cV, ir, is, cW, a1, cX, cY, cZ, c0, it, iu, c1, iv, iw, bR, ix int32
	var c2, iy, iz, iA, bS, iB, iC, iD, iE, bT, iF, iG, c3, iH, iI, iJ int32
	var iK, iL, iM, iN, E, iO, bU, iP, iQ, ax, c4, iR, iS, iT, c5, c6 int32
	var bn, iU, iV, ay, c7, iW, iX, iY, c8, c9, az, iZ, i0, i1, i2, i3 int32
	var i4, q, a2, da, db, dc, dd, w, de, aA, df, i5, i6, i7, dg, dh int32
	var aB, di, i8, i9, ja, dj, dk, aC, dl, jb, jc, jd, dm, dn, aD, do int32
	var je, jf, jg, dp, dq, aE, dr, jh, ji, jj, ds, dt, du, dv, dw, jk int32
	var jl, aa, dx, jm, dy, aF, dz, jn, jo, jp, dA, dB, dC, dD, dE, jq int32
	var jr, ab, dF, js, dG, aG, dH, jt, ju, jv, dI, dJ, dK, dL, dM, jw int32
	var jx, ac, dN, jy, dO, aH, dP, jz, jA, jB, dQ, dR, dS, dT, dU, jC int32
	var jD, ad, dV, jE, dW, aI, dX, jF, jG, jH, dY, dZ, d0, d1, F, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, aJ, d2, d3, jQ, jR, jS, d4, d5, jT int32
	var jU, G, jV, d6, jW, d7, jX, jY, aK, bV, d8, d9, jZ, j0, aL, ea int32
	var eb, bo, ec, j1, j2, j3, ed, ee, j4, j5, aM, ef, r, eg, eh, ei int32
	var f, bW, ej, ek, g, a3, bX, el, j6, j7, b, em, en, eo, ep, eq int32
	var er, j8, j9, es, et, bY, p, eu, ka, kb, ae, kc, kd, ke, ev, kf int32
	var kg, ew, ex, ey, ez, kh, ki, kj, eA, kk, kl, km, kn, eB, eC, ko int32
	var kp, eD, eE, eF, kq, kr, eG, bZ, ks, kt, a4, af, eH, eI, ku, kv int32
	var kw, eJ, kx, ky, eK, eL, eM, eN, kz, kA, ag, eO, kB, kC, kD, eP int32
	var kE, kF, eQ, eR, eS, eT, a5, kG, kH, kI, kJ, z, eU, kK, kL, kM int32
	var kN, kO, eV, kP, kQ, eW, eX, eY, eZ, a6, kR, kS, kT, kU, H, e0 int32
	var kV, kW, kX, kY, e1, kZ, k0, e2, e3, e4, e5, a7, k1, k2, k3, k4 int32
	var I, e6, k5, k6, k7, k8, e7, k9, la, e8, e9, fa, fb, a8, lb, lc int32
	var ld, le, J, fc, lf, lg, lh, li, fd, lj, lk, fe, ff, fg, fh, a9 int32
	var ll, lm, ln, lo, K, fi, lp, lq, lr, ls, fj, lt, lu, fk, fl, fm int32
	var fn, ba, lv, lw, lx, ly, L, fo, lz, lA, lB, lC, fp, lD, lE, fq int32
	var fr, fs, ft, bb, lF, lG, lH, lI, N, fu, lJ, lK, lL, lM, fv, lN int32
	var lO, fw, fx, fy, fz, bc, lP, lQ, lR, lS, A, fA, lT, lU, b0, fB int32
	var lV, lW, lX, fC, lY, lZ, fD, fE, fF, fG, fH, l1, l2, x, l3, l4 int32
	var l5, bd, aN, fI, fJ, fK, fL, fM, fN, l6, l7, l8, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, l9, ma, be, aO, fZ, f0, f1, f2, mb int32
	var mc, md, f3, f4, me, mf, O, mg, f5, mh, f6, mi, mj, f7, f8, f9 int32
	var ga, mk, ml, P, mm, gb, mn, gc, mo, mp, ah, gd, ge, mq, b1, mr int32
	var ai, gf, aP, gg, gh, gi, gj, gk, gl, gm, ms, mt, mu, gn, gp, mv int32
	var mw, Q, mx, gq, my, gr, mz, mA, aj, gs, gt, b2, gu, mB, ak, gv int32
	var aQ, gw, gx, gy, gz, gA, gB, gC, mC, mD, mE, gD, gE, mF, mG, R int32
	var mH, gF, mI, gG, mJ, mK, al, gH, gI, b3, mL, gJ, mM, am, gK, aR int32
	var gL, gM, gN, gO, gP, gQ, gR, mN, mO, mP, gS, gT, mQ, mR, S, mS int32
	var gU, mT, gV, mU, mV, an, gW, gX, mW, b4, mX, ao, gY, aS, gZ, g0 int32
	var g1, g2, g3, g4, g5, mY, mZ, m0, g6, g7, aT, g8, g9, m1, m2, m3 int32
	var ha, hb, hc, hd, he, hf, ap, aq, ar, hg, hh, hi, hj, hk, T, U int32
	var V, W, X, Y, hl, hm, hn, ho, hp, hq, hr, t, u, v, bp, i int32
	var h, j, k, l, n, o, hs, ht, bq, br, bs, bt, bu, bv, hu, hv int32
	var aU, aV, aW, aX, aY, bw, bx, by, bz, bA, hw, hx, as, at, au, av int32
	var hy, hz, B, C, D, hA, hB, hC, hD, hE, b5, b6, hF, hG, m4, m5 int32
	var m6, b7, b8, hH, hI, hJ, hK, d, e, m7, hL, m8, m9, b9, hM, bB int32
	var na, hN, hO, nb, nc, nd, ne, nf, ng, hP, ca int32
	_, _, _, _, _, _, _, _, _, _, _ = hZ, kK, kL, kV, k5, lf, lp, lz, lJ, lT, l3
	hQ = m.G0
	c = hQ - 256
	m.G0 = c
	hR = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[51])))
	if cb == 0 {
		goto aK
	}
	if cb != l0 {
		goto aL
	}
	ca = 0
n:
	m.G0 = c + 256
	return ca
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cc {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc + 1
aM:
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51]))) = l0
	bf = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[52]))) = bf
	bC = 0
	if bf != 0 {
		goto aN
	}
	d = 1
	e = bC
a:
	m7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[51])))
	if hL == 0 {
		goto aO
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[52])))
	if e^1|base.B2i32(m9 == 0) != 0 {
		bB = hL
		goto aP
	}
	b9 = m.G1
	Fn3147(m, b9+4830, d, b9+954)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[51])))
	if hM == 0 {
		goto f
	}
	bB = hM
aP:
	na = m.G1
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[51]))) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
f:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[51])))
	if ng != 0 {
		goto aQ
	}
	hP = -1
aR:
	ca = hP
	goto n
aL:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+91099)
	a = m.M
	ca = -1
	goto n
aN:
	ce = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ce {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ce + 1
aS:
	cf = m.G1
	cg = m.Env.PyImport_AddModuleRef(m, cf+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[53]))) = cg
	if cg == 0 {
		d = 1
		e = bC
		goto a
	}
	ch = m.G1
	ci = m.Env.PyImport_AddModuleRef(m, ch+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[54]))) = ci
	if ci == 0 {
		d = 1
		e = bC
		goto a
	}
	cj = 0
	bD = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	hW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[53])))
	hX = m.Env.PyObject_SetAttrString(m, hV, bD+79331, hW)
	a = m.M
	if !(cj <= hX) {
		d = 1
		e = cj
		goto a
	}
	hY = m.G7
	bE = *(*int32)(unsafe.Add(a, uint32(hY)))
	if bE&-65536 == 51314688 {
		goto aT
	}
	ck = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bE)>>(uint(ck)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF + 4835
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF + 50919
	cl = c + 48
	hZ = m.Env.PyOS_snprintf(m, cl, int32(200), bF+70480, c+ck)
	a = m.M
	cm = 1
	bG = 0
	h0 = m.Env.PyErr_WarnEx(m, bG, cl, cm)
	a = m.M
	if h0 < bG {
		d = cm
		e = bG
		goto a
	}
aT:
	cn = 0
	h1 = m.G1
	co = m.Env.PyTuple_New(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[55]))) = co
	if co == 0 {
		d = 1
		e = cn
		goto a
	}
	cp = 0
	cq = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, cq+99017, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[56]))) = cr
	if cr == 0 {
		d = 1
		e = cp
		goto a
	}
	cs = 0
	ct = m.G1
	cu = m.Env.PyUnicode_FromStringAndSize(m, ct+99017, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[57]))) = cu
	if cu == 0 {
		d = 1
		e = cs
		goto a
	}
	bH = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bH, int32(5009))
	a = m.M
	if s == bH {
		d = 1
		e = bH
		goto a
	}
	aZ = s + 16
	cv = 0
	cw = cv
	bI = cv
aU:
	h2 = m.G1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+259312+bI))))
	aw = cw
	bg = h3 | 65280
	Z = bI + 1
aV:
	if bg&1 == 0 {
		goto aW
	}
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+259312+Z))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aw))) = uint8(h5)
	cx = 1
	bi = aw + cx
	bj = Z + cx
aX:
	if 5009 <= uint32(bi) {
		goto aY
	}
	if bg&512 == 0 {
		cw = bi
		bI = bj
		goto aU
	}
	aw = bi
	bg = int32(uint32(bg) >> 1)
	Z = bj
	goto aV
aY:
	if bj != 2952 {
		goto aZ
	}
	bN = 0
	bk = bN
	bO = bN
	bP = bN
a0:
	h9 = m.G1
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(h9+258816+bk))))
	cB = ia & 4095
	cC = 0
	bl = m.Env.PyUnicode_DecodeUTF8(m, aZ+bO, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	if bl == cC {
		bm = bl
		goto o
	}
	if uint32(bP) < 16 {
		bm = bl
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bm = ib
o:
	if bm != 0 {
		goto a1
	}
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	d = 1
	e = 0
	goto a
aW:
	cy = Z + 2
	h6 = m.G1
	cz = h6 + 259312 + Z
	cA = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	bJ = cA & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cz+1))))
	if cA <= -1 {
		goto a2
	}
	bK = cy
	bh = a0
	bL = bJ
q:
	bM = bh + 3
	if bM == 0 {
		goto a3
	}
	base.MemoryCopy(m, aZ+aw, aZ+(aw-(bL+bh))+-3, bM)
a3:
	bi = bM + aw
	bj = bK
	goto aX
a2:
	if !(base.I32_extend8_s(a0) < 0) {
		bK = cy
		bh = a0 & 31
		bL = a0<<2&384 + bJ
		goto q
	}
	h7 = m.G1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7+259312+Z+2))))
	bK = Z + 3
	bh = h8
	bL = a0<<7&16256 + bJ
	goto q
r:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = hJ
	e = hK
	goto a
aZ:
	m4 = m.G1
	m5 = m.G6
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m.Env.PyErr_SetString(m, m6, m4+69012)
	a = m.M
	b7 = 0
	b8 = 1
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hH {
		d = b8
		e = b7
		goto a
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hI
	if hI != 0 {
		d = b8
		e = b7
		goto a
	}
	hJ = b8
	hK = b7
	goto r
a4:
	id = m.G1
	y = aZ + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, y, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[58]))) = cH
	if cH == 0 {
		goto e
	}
	ie = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, y+41, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[59]))) = cI
	if cI == 0 {
		goto e
	}
	ig = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, y+58, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[60]))) = cJ
	if cJ == 0 {
		goto e
	}
	ih = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, y+109, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[61]))) = cK
	if cK == 0 {
		goto e
	}
	ii = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, y+168, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[62]))) = cL
	if cL == 0 {
		goto e
	}
	ij = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, y+268, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[63]))) = cM
	if cM == 0 {
		goto e
	}
	ik = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, y+319, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[64]))) = cN
	if cN == 0 {
		goto e
	}
	il = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, y+340, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[65]))) = cO
	if cO == 0 {
		goto e
	}
	im = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, y+342, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[66]))) = cP
	if cP == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto s
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bQ = 172
a5:
	cS = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in+903620+bQ)))
	ip = m.Env.PyObject_Hash(m, io)
	a = m.M
	if ip == -1 {
		goto a6
	}
	cT = bQ + 4
	if cT == 704 {
		goto a7
	}
	bQ = cT
	goto a5
a1:
	ic = m.G1
	*(*int32)(unsafe.Add(a, uint32(ic+903620+bk+172))) = bm
	cF = bO + cB
	cG = bP + 1
	if cG != 124 {
		bk = bk + 4
		bO = cF
		bP = cG
		goto a0
	}
	goto a4
e:
	b5 = 0
	b6 = 1
	hF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hF {
		d = b6
		e = b5
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hG
	if hG == 0 {
		hJ = b6
		hK = b5
		goto r
	}
	d = b6
	e = b5
	goto a
a7:
	cU = 1
	iq = m.G1
	cV = m.Env.PyLong_FromLong(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[67]))) = cV
	if cV == 0 {
		d = cU
		e = cS
		goto a
	}
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir != 0 {
		goto c
	}
	is = m.G10
	*(*int32)(unsafe.Add(a, uint32(c))) = is
	cW = 1
	a1 = m.Env.PyTuple_Pack(m, cW, c)
	a = m.M
	if a1 == 0 {
		goto a8
	}
	cX = m.G1
	cY = Fn3129(m, 0, cX+733008, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[68]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cZ {
		c1 = cY
		goto a9
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = c0
	if c0 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ba:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[68])))
	c1 = iu
a9:
	if c1 != 0 {
		goto t
	}
a8:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto t
	}
	d = cW
	e = 1
	goto a
a6:
	d = 1
	e = cS
	goto a
c:
	hE = 1
	d = hE
	e = hE
	goto a
t:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw != 0 {
		goto c
	}
	bR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[68])))
	c2 = Fn3129(m, ix, bR+733096, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[69]))) = c2
	if c2 != 0 {
		goto bb
	}
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto c
	}
bb:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[70])))
	if iA == 0 {
		goto bc
	}
	bS = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[51])))
	iC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[71])))
	iD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[72])))
	iE = m.Env.PyObject_SetAttr(m, iB, iC, iD)
	a = m.M
	if iE < 0 {
		goto c
	}
bc:
	bT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bT == 0 {
		goto c
	}
	iF = m.G1
	iG = m.Env.PyDict_GetItemString(m, bT, iF+4835)
	a = m.M
	if iG != 0 {
		goto bd
	}
	c3 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[51])))
	iI = m.Env.PyDict_SetItemString(m, bT, c3+4835, iH)
	a = m.M
	if iI < 0 {
		goto c
	}
bd:
	iJ = Fn3130(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn3131(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn3132(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn3133(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	iN = Fn3134(m)
	a = m.M
	if iN < 0 {
		goto c
	}
	E = 1
	iO = Fn3135(m)
	a = m.M
	if !(0 <= iO) {
		d = 1
		e = E
		goto a
	}
	bU = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[73])))
	ax = Fn3136(m, iQ, bU, bU)
	a = m.M
	if ax == 0 {
		d = 5
		e = E
		goto a
	}
	c4 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[52])))
	iS = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[73])))
	iT = m.Env.PyDict_SetItem(m, iR, iS, ax)
	a = m.M
	if 0 <= iT {
		goto be
	}
	t = 5
	u = ax
	v = bU
d:
	bp = 0
	i = t
	h = u
	j = v
	k = bp
	l = bp
	n = bp
	o = bp
b:
	hs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hs {
		goto u
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ht
	if ht != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if l == 0 {
		aU = i
		aV = j
		aW = k
		aX = n
		aY = o
		goto k
	}
	bq = i
	br = j
	bs = k
	bt = l
	bu = n
	bv = o
bf:
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hu {
		aU = bq
		aV = br
		aW = bs
		aX = bu
		aY = bv
		goto k
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hv
	if hv != 0 {
		aU = bq
		aV = br
		aW = bs
		aX = bu
		aY = bv
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aU = bq
	aV = br
	aW = bs
	aX = bu
	aY = bv
k:
	if aX == 0 {
		as = aU
		at = aV
		au = aW
		av = aY
		goto l
	}
	bw = aU
	bx = aV
	by = aW
	bz = aX
	bA = aY
bg:
	hw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hw {
		as = bw
		at = bx
		au = by
		av = bA
		goto l
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hx
	if hx != 0 {
		as = bw
		at = bx
		au = by
		av = bA
		goto l
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	as = bw
	at = bx
	au = by
	av = bA
l:
	if av == 0 {
		B = as
		C = at
		D = au
		goto j
	}
	hy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hy {
		B = as
		C = at
		D = au
		goto j
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hz
	if hz != 0 {
		B = as
		C = at
		D = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	B = as
	C = at
	D = au
j:
	if D == 0 {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto m
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if C == 0 {
		d = B
		e = E
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hC {
		d = B
		e = E
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hD
	if hD != 0 {
		d = B
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = B
	e = E
	goto a
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c5 {
		goto v
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6
	if c6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	bn = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[74])))
	ay = Fn3136(m, iV, bn, bn)
	a = m.M
	if ay == 0 {
		d = 6
		e = E
		goto a
	}
	c7 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[52])))
	iX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[74])))
	iY = m.Env.PyDict_SetItem(m, iW, iX, ay)
	a = m.M
	if !(0 <= iY) {
		t = 6
		u = ay
		v = bn
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	az = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[80])))
	q = Fn3136(m, i4, c+48, 5)
	a = m.M
	if q == 0 {
		d = 7
		e = E
		goto a
	}
	a2 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[79])))
	db = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[78])))
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[77])))
	dd = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[76])))
	w = 7
	de = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[75])))
	aA = Fn3137(m, q, de)
	a = m.M
	if aA == 0 {
		t = w
		u = q
		v = bn
		goto d
	}
	df = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[52])))
	i7 = m.Env.PyDict_SetItem(m, i6, de, aA)
	a = m.M
	if i7 < df {
		V = w
		W = q
		X = df
		Y = aA
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	aB = Fn3137(m, q, dd)
	a = m.M
	if aB == 0 {
		T = w
		U = q
		goto h
	}
	di = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[52])))
	ja = m.Env.PyDict_SetItem(m, i9, dd, aB)
	a = m.M
	if ja < di {
		V = w
		W = q
		X = di
		Y = aB
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	aC = Fn3137(m, q, dc)
	a = m.M
	if aC == 0 {
		T = w
		U = q
		goto h
	}
	dl = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[52])))
	jd = m.Env.PyDict_SetItem(m, jc, dc, aC)
	a = m.M
	if jd < dl {
		V = w
		W = q
		X = dl
		Y = aC
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dm {
		goto z
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	aD = Fn3137(m, q, db)
	a = m.M
	if aD == 0 {
		T = w
		U = q
		goto h
	}
	do = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[52])))
	jg = m.Env.PyDict_SetItem(m, jf, db, aD)
	a = m.M
	if jg < do {
		V = w
		W = q
		X = do
		Y = aD
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dp {
		goto A
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dq
	if dq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	aE = Fn3137(m, q, da)
	a = m.M
	if aE == 0 {
		T = w
		U = q
		goto h
	}
	dr = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[52])))
	jj = m.Env.PyDict_SetItem(m, ji, da, aE)
	a = m.M
	if jj < dr {
		V = w
		W = q
		X = dr
		Y = aE
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	dw = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[82])))
	aa = Fn3136(m, jl, c+48, 1)
	a = m.M
	if aa != 0 {
		goto bh
	}
	d = 14
	e = 1
	goto a
D:
	i = hm
	h = hn
	j = ho
	k = hp
	l = hq
	n = 0
	o = hr
	goto b
g:
	hl = 0
	hm = V
	hn = W
	ho = X
	hp = hl
	hq = Y
	hr = hl
	goto D
h:
	t = T
	u = U
	v = 0
	goto d
bh:
	dx = 14
	jm = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[81])))
	aF = Fn3137(m, aa, dy)
	a = m.M
	if aF == 0 {
		T = dx
		U = aa
		goto h
	}
	dz = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[52])))
	jp = m.Env.PyDict_SetItem(m, jo, dy, aF)
	a = m.M
	if jp < dz {
		V = dx
		W = aa
		X = dz
		Y = aF
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	dE = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[84])))
	ab = Fn3136(m, jr, c+48, 1)
	a = m.M
	if ab == 0 {
		d = 15
		e = 1
		goto a
	}
	dF = 15
	js = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[83])))
	aG = Fn3137(m, ab, dG)
	a = m.M
	if aG == 0 {
		T = dF
		U = ab
		goto h
	}
	dH = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[52])))
	jv = m.Env.PyDict_SetItem(m, ju, dG, aG)
	a = m.M
	if jv < dH {
		V = dF
		W = ab
		X = dH
		Y = aG
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	dM = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[86])))
	ac = Fn3136(m, jx, c+48, 1)
	a = m.M
	if ac == 0 {
		d = 16
		e = 1
		goto a
	}
	dN = 16
	jy = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[85])))
	aH = Fn3137(m, ac, dO)
	a = m.M
	if aH == 0 {
		T = dN
		U = ac
		goto h
	}
	dP = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[52])))
	jB = m.Env.PyDict_SetItem(m, jA, dO, aH)
	a = m.M
	if jB < dP {
		V = dN
		W = ac
		X = dP
		Y = aH
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	dU = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[88])))
	ad = Fn3136(m, jD, c+48, 1)
	a = m.M
	if ad == 0 {
		d = 17
		e = 1
		goto a
	}
	dV = 17
	jE = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[87])))
	aI = Fn3137(m, ad, dW)
	a = m.M
	if aI == 0 {
		T = dV
		U = ad
		goto h
	}
	dX = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[52])))
	jH = m.Env.PyDict_SetItem(m, jG, dW, aI)
	a = m.M
	if jH < dX {
		em = dV
		en = ad
		eo = aI
		ep = dX
		goto K
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	F = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jP
	aJ = Fn3138(m, c+48, 8)
	a = m.M
	if aJ != 0 {
		goto bi
	}
	d = 19
	e = 1
	goto a
N:
	d = 30
	e = 1
	goto a
O:
	i = 96
	h = g
	j = bZ
	k = 0
	l = f
	n = b
	o = p
	goto b
P:
	hk = 0
	bq = hg
	br = hk
	bs = hk
	bt = hh
	bu = hi
	bv = hj
	goto bf
bj:
	if f == r {
		goto Q
	}
	er = 0
	j8 = m.G1
	j9 = m.Env.PyDict_SetItemString(m, b, j8+79663, r)
	a = m.M
	if er <= j9 {
		goto Q
	}
	i = a3
	h = g
	j = er
	k = 0
	l = f
	n = b
	o = r
	goto b
K:
	eq = 0
	hm = em
	hn = en
	ho = eq
	hp = eq
	hq = eo
	hr = ep
	goto D
bi:
	d2 = 0
	d3 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[52])))
	jR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[94])))
	jS = m.Env.PyDict_SetItem(m, jQ, jR, aJ)
	a = m.M
	if !(d2 <= jS) {
		t = 19
		u = aJ
		v = d2
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d4 {
		goto R
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	if d5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[73])))
	G = Fn3139(m, jU)
	a = m.M
	if G == 0 {
		goto N
	}
	jV = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[95])))
	jW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if d7 == 0 {
		goto bk
	}
	jX = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, G, d6)
	a = m.M
	aK = jX
bl:
	if aK != 0 {
		goto bm
	}
	bV = 0
	bw = 30
	bx = bV
	by = bV
	bz = G
	bA = bV
	goto bg
bk:
	jY = m.Env.PyObject_GetAttr(m, G, d6)
	a = m.M
	aK = jY
	goto bl
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto S
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j0
	aL = Fn3140(m, aK, c+52, -2147483647)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if aL == 0 {
		goto N
	}
	bo = 0
	ec = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[52])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[97])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, aL)
	a = m.M
	if !(bo <= j3) {
		t = 30
		u = aL
		v = bo
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto U
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[76])))
	aM = Fn3139(m, j5)
	a = m.M
	if aM == 0 {
		d = 33
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	ef = 33
	r = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if r == 0 {
		t = ef
		u = aM
		v = bo
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto V
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eh
	if eh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
V:
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ei {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ei + 1
bn:
	f = Fn3141(m, r)
	a = m.M
	if f == 0 {
		bW = 0
		i = ef
		h = r
		j = bo
		k = bW
		l = bW
		n = bW
		o = r
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	g = Fn3142(m, f)
	a = m.M
	if g == 0 {
		hg = 33
		hh = f
		hi = 0
		hj = r
		goto P
	}
	a3 = 33
	bX = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[89])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[98])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[99])))
	b = Fn3143(m, g, f, el, el, j6, j7)
	a = m.M
	if b != 0 {
		goto bj
	}
	em = a3
	en = g
	eo = f
	ep = r
	goto K
Q:
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto X
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bY = 0
	p = m.Env.PyList_New(m, bY)
	a = m.M
	if p == 0 {
		eu = 0
		i = a3
		h = g
		j = bY
		k = eu
		l = f
		n = b
		o = eu
		goto b
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[87])))
	ae = Fn3139(m, kb)
	a = m.M
	if ae == 0 {
		i = 93
		h = g
		j = bY
		k = 0
		l = f
		n = b
		o = p
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kd = m.G23
	ke = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[100])))
	if kc != kd {
		goto bo
	}
	kf = m.Env.PyDict_SetItem(m, b, ev, ae)
	a = m.M
	ew = kf
bp:
	ex = 0
	if ex <= ew {
		goto bq
	}
	i = 93
	h = g
	j = ex
	k = ae
	l = f
	n = b
	o = p
	goto b
bo:
	kg = m.Env.PyObject_SetItem(m, b, ev, ae)
	a = m.M
	ew = kg
	goto bp
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ki = m.G23
	kj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[101])))
	if kh != ki {
		goto br
	}
	kk = m.G34
	kl = m.Env.PyDict_SetItem(m, b, eA, kk)
	a = m.M
	eB = kl
bs:
	eC = 0
	if eC <= eB {
		goto bt
	}
	i = 94
	h = g
	j = eC
	k = 0
	l = f
	n = b
	o = p
	goto b
br:
	km = m.G34
	kn = m.Env.PyObject_SetItem(m, b, eA, km)
	a = m.M
	eB = kn
	goto bs
bt:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kp = m.G23
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[102])))
	eF = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[103])))
	if ko != kp {
		goto bu
	}
	kq = m.Env.PyDict_SetItem(m, b, eF, eE)
	a = m.M
	eG = kq
bv:
	bZ = 0
	if bZ <= eG {
		goto bw
	}
	i = 95
	h = g
	j = bZ
	k = 0
	l = f
	n = b
	o = p
	goto b
bu:
	kr = m.Env.PyObject_SetItem(m, b, eF, eE)
	a = m.M
	eG = kr
	goto bv
bw:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[83])))
	a4 = Fn3139(m, kt)
	a = m.M
	if a4 == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	af = Fn3140(m, a4, c+52, -2147483648)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eH {
		goto Z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eI
	if eI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	if af == 0 {
		goto O
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kv = m.G23
	kw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[104])))
	if ku != kv {
		goto bx
	}
	kx = m.Env.PyDict_SetItem(m, b, eJ, af)
	a = m.M
	eK = kx
by:
	eL = 0
	if eL <= eK {
		goto bz
	}
	i = 96
	h = g
	j = eL
	k = af
	l = f
	n = b
	o = p
	goto b
bx:
	ky = m.Env.PyObject_SetItem(m, b, eJ, af)
	a = m.M
	eK = ky
	goto by
bz:
	eM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[85])))
	ag = Fn3139(m, kA)
	a = m.M
	if ag == 0 {
		eO = 0
		i = 97
		h = g
		j = eO
		k = eO
		l = f
		n = b
		o = p
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kC = m.G23
	kD = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[105])))
	if kB != kC {
		goto bA
	}
	kE = m.Env.PyDict_SetItem(m, b, eP, ag)
	a = m.M
	eQ = kE
bB:
	eR = 0
	if eR <= eQ {
		goto bC
	}
	i = 97
	h = g
	j = eR
	k = ag
	l = f
	n = b
	o = p
	goto b
bA:
	kF = m.Env.PyObject_SetItem(m, b, eP, ag)
	a = m.M
	eQ = kF
	goto bB
bC:
	eS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eS {
		goto ab
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eT
	if eT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	a5 = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[106])))
	kH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[98])))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[52])))
	kJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107])))
	z = Fn3144(m, a5+732880, kG, kH, kI, kJ)
	a = m.M
	if z == 0 {
		eU = 0
		i = 99
		h = g
		j = eU
		k = eU
		l = f
		n = b
		o = p
		goto b
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	kL = m.Env.PyList_Append(m, p, z)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kN = m.G23
	kO = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[108])))
	if kM != kN {
		goto bD
	}
	kP = m.Env.PyDict_SetItem(m, b, eV, z)
	a = m.M
	eW = kP
bE:
	eX = 0
	if eX <= eW {
		goto bF
	}
	i = 99
	h = g
	j = eX
	k = z
	l = f
	n = b
	o = p
	goto b
bD:
	kQ = m.Env.PyObject_SetItem(m, b, eV, z)
	a = m.M
	eW = kQ
	goto bE
bF:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	a6 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[109])))
	kS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[98])))
	kT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[52])))
	kU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[110])))
	H = Fn3144(m, a6+732896, kR, kS, kT, kU)
	a = m.M
	if H == 0 {
		e0 = 0
		i = 106
		h = g
		j = e0
		k = e0
		l = f
		n = b
		o = p
		goto b
	}
	kV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kX = m.G23
	kY = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[111])))
	if kW != kX {
		goto bG
	}
	kZ = m.Env.PyDict_SetItem(m, b, e1, H)
	a = m.M
	e2 = kZ
bH:
	e3 = 0
	if e3 <= e2 {
		goto bI
	}
	i = 106
	h = g
	j = e3
	k = H
	l = f
	n = b
	o = p
	goto b
bG:
	k0 = m.Env.PyObject_SetItem(m, b, e1, H)
	a = m.M
	e2 = k0
	goto bH
bI:
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto ad
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	a7 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[112])))
	k2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[98])))
	k3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[52])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[113])))
	I = Fn3144(m, a7+732912, k1, k2, k3, k4)
	a = m.M
	if I == 0 {
		e6 = 0
		i = 124
		h = g
		j = e6
		k = e6
		l = f
		n = b
		o = p
		goto b
	}
	k5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k7 = m.G23
	k8 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[114])))
	if k6 != k7 {
		goto bJ
	}
	k9 = m.Env.PyDict_SetItem(m, b, e7, I)
	a = m.M
	e8 = k9
bK:
	e9 = 0
	if e9 <= e8 {
		goto bL
	}
	i = 124
	h = g
	j = e9
	k = I
	l = f
	n = b
	o = p
	goto b
bJ:
	la = m.Env.PyObject_SetItem(m, b, e7, I)
	a = m.M
	e8 = la
	goto bK
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto ae
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	a8 = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[115])))
	lc = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[98])))
	ld = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[52])))
	le = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[116])))
	J = Fn3144(m, a8+732928, lb, lc, ld, le)
	a = m.M
	if J == 0 {
		fc = 0
		i = 137
		h = g
		j = fc
		k = fc
		l = f
		n = b
		o = p
		goto b
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lh = m.G23
	li = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[117])))
	if lg != lh {
		goto bM
	}
	lj = m.Env.PyDict_SetItem(m, b, fd, J)
	a = m.M
	fe = lj
bN:
	ff = 0
	if ff <= fe {
		goto bO
	}
	i = 137
	h = g
	j = ff
	k = J
	l = f
	n = b
	o = p
	goto b
bM:
	lk = m.Env.PyObject_SetItem(m, b, fd, J)
	a = m.M
	fe = lk
	goto bN
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	a9 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[118])))
	lm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[98])))
	ln = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[52])))
	lo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[119])))
	K = Fn3144(m, a9+732944, ll, lm, ln, lo)
	a = m.M
	if K == 0 {
		fi = 0
		i = 157
		h = g
		j = fi
		k = fi
		l = f
		n = b
		o = p
		goto b
	}
	lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lr = m.G23
	ls = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[120])))
	if lq != lr {
		goto bP
	}
	lt = m.Env.PyDict_SetItem(m, b, fj, K)
	a = m.M
	fk = lt
bQ:
	fl = 0
	if fl <= fk {
		goto bR
	}
	i = 157
	h = g
	j = fl
	k = K
	l = f
	n = b
	o = p
	goto b
bP:
	lu = m.Env.PyObject_SetItem(m, b, fj, K)
	a = m.M
	fk = lu
	goto bQ
bR:
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fm {
		goto ag
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fn
	if fn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	ba = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[121])))
	lw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[98])))
	lx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[52])))
	ly = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[122])))
	L = Fn3144(m, ba+732960, lv, lw, lx, ly)
	a = m.M
	if L == 0 {
		fo = 0
		i = 172
		h = g
		j = fo
		k = fo
		l = f
		n = b
		o = p
		goto b
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = m.G23
	lC = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[123])))
	if lA != lB {
		goto bS
	}
	lD = m.Env.PyDict_SetItem(m, b, fp, L)
	a = m.M
	fq = lD
bT:
	fr = 0
	if fr <= fq {
		goto bU
	}
	i = 172
	h = g
	j = fr
	k = L
	l = f
	n = b
	o = p
	goto b
bS:
	lE = m.Env.PyObject_SetItem(m, b, fp, L)
	a = m.M
	fq = lE
	goto bT
bU:
	fs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	bb = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[124])))
	lG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[98])))
	lH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[52])))
	lI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[125])))
	N = Fn3144(m, bb+732976, lF, lG, lH, lI)
	a = m.M
	if N == 0 {
		fu = 0
		i = 193
		h = g
		j = fu
		k = fu
		l = f
		n = b
		o = p
		goto b
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lL = m.G23
	lM = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[126])))
	if lK != lL {
		goto bV
	}
	lN = m.Env.PyDict_SetItem(m, b, fv, N)
	a = m.M
	fw = lN
bW:
	fx = 0
	if fx <= fw {
		goto bX
	}
	i = 193
	h = g
	j = fx
	k = N
	l = f
	n = b
	o = p
	goto b
bV:
	lO = m.Env.PyObject_SetItem(m, b, fv, N)
	a = m.M
	fw = lO
	goto bW
bX:
	fy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fy {
		goto ai
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fz
	if fz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	bc = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[127])))
	lQ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[98])))
	lR = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[52])))
	lS = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[128])))
	A = Fn3144(m, bc+732992, lP, lQ, lR, lS)
	a = m.M
	if A == 0 {
		fA = 0
		i = 211
		h = g
		j = fA
		k = fA
		l = f
		n = b
		o = p
		goto b
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	lU = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = b0
	fB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fB + 1
bY:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lW = m.G23
	lX = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[130])))
	if lV != lW {
		goto bZ
	}
	lY = m.Env.PyDict_SetItem(m, b, fC, A)
	a = m.M
	fD = lY
b0:
	fE = 0
	if fE <= fD {
		goto b1
	}
	i = 211
	h = g
	j = fE
	k = A
	l = f
	n = b
	o = p
	goto b
bZ:
	lZ = m.Env.PyObject_SetItem(m, b, fC, A)
	a = m.M
	fD = lZ
	goto b0
b1:
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	fH = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89])))
	x = Fn3145(m, g, l2, f, b)
	a = m.M
	if x == 0 {
		i = a3
		h = g
		j = fH
		k = 0
		l = f
		n = b
		o = p
		goto b
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[77])))
	bd = Fn3139(m, l5)
	a = m.M
	if bd == 0 {
		i = 32
		h = g
		j = fH
		k = x
		l = f
		n = b
		o = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aN = Fn3140(m, bd, c+52, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ak:
	if aN == 0 {
		i = 32
		h = g
		j = 0
		k = x
		l = f
		n = b
		o = p
		goto b
	}
	Fn3146(m, p, x)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	fM = 0
	fN = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[52])))
	l7 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[89])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, aN)
	a = m.M
	if l8 < fM {
		i = a3
		h = g
		j = aN
		k = x
		l = f
		n = b
		o = fM
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fO {
		goto am
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fP
	if fP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
am:
	fQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fQ {
		goto an
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fR
	if fR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	fS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fS {
		goto ao
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	if fT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	fU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto aq
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fX
	if fX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	fY = 233
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[89])))
	be = Fn3139(m, ma)
	a = m.M
	if be == 0 {
		d = fY
		e = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	aO = Fn3140(m, be, c+52, -2147483648)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ar:
	if aO == 0 {
		d = fY
		e = 1
		goto a
	}
	f1 = 0
	f2 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[52])))
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[90])))
	md = m.Env.PyDict_SetItem(m, mb, mc, aO)
	a = m.M
	if f1 <= md {
		goto b2
	}
	ap = 233
	aq = aO
	ar = f1
i:
	hg = ap
	hh = aq
	hi = ar
	hj = 0
	goto P
b2:
	f3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f3 {
		goto as
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f4
	if f4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[90])))
	O = Fn3139(m, mf)
	a = m.M
	if O == 0 {
		d = 235
		e = 1
		goto a
	}
	mg = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[104])))
	mh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if f6 == 0 {
		goto b3
	}
	mi = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, O, f5, 0)
	a = m.M
	f7 = mi
b4:
	f8 = 0
	if f8 <= f7 {
		goto b5
	}
	ap = 235
	aq = O
	ar = f8
	goto i
b3:
	mj = m.Env.PyObject_SetAttr(m, O, f5, int32(0))
	a = m.M
	f7 = mj
	goto b4
b5:
	f9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f9 {
		goto at
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ga
	if ga != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[90])))
	P = Fn3139(m, ml)
	a = m.M
	if P == 0 {
		d = 236
		e = 1
		goto a
	}
	mm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[131])))
	mn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gc == 0 {
		goto b6
	}
	mo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, P, gb)
	a = m.M
	ah = mo
b7:
	if ah != 0 {
		goto b8
	}
	t = 236
	u = P
	v = 0
	goto d
b6:
	mp = m.Env.PyObject_GetAttr(m, P, gb)
	a = m.M
	ah = mp
	goto b7
b8:
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	mq = m.G33
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mq
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b1
	mr = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[132])))
	if ai == b1 {
		gk = ah
		goto b9
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gf {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gf + 1
ca:
	aP = m.Env.PyObject_Vectorcall(m, ah, c+52, int32(-2147483648), ai)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gg {
		goto av
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gh
	if gh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	gi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aw:
	if aP != 0 {
		goto cb
	}
	gk = 0
b9:
	B = 236
	C = b1
	D = gk
	goto j
cb:
	gl = 0
	gm = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[52])))
	mt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[91])))
	mu = m.Env.PyDict_SetItem(m, ms, mt, aP)
	a = m.M
	if !(gl <= mu) {
		ap = 236
		aq = aP
		ar = gl
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gn {
		goto ax
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gp
	if gp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ax:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[90])))
	Q = Fn3139(m, mw)
	a = m.M
	if Q == 0 {
		d = 237
		e = 1
		goto a
	}
	mx = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[131])))
	my = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gr == 0 {
		goto cc
	}
	mz = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, Q, gq)
	a = m.M
	aj = mz
cd:
	if aj != 0 {
		goto ce
	}
	t = 237
	u = Q
	v = 0
	goto d
cc:
	mA = m.Env.PyObject_GetAttr(m, Q, gq)
	a = m.M
	aj = mA
	goto cd
ce:
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	gu = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mB
	ak = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[134])))
	if ak == b2 {
		gA = aj
		goto cf
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv + 1
cg:
	aQ = m.Env.PyObject_Vectorcall(m, aj, c+52, int32(-2147483648), ak)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gw {
		goto az
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gx
	if gx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	gy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gy {
		goto aA
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gz
	if gz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	if aQ != 0 {
		goto ch
	}
	gA = 0
cf:
	hc = 237
	hd = gA
	he = b2
ci:
	hf = 0
	aU = hc
	aV = hf
	aW = hf
	aX = hd
	aY = he
	goto k
ch:
	gB = 0
	gC = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[52])))
	mD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[92])))
	mE = m.Env.PyDict_SetItem(m, mC, mD, aQ)
	a = m.M
	if !(gB <= mE) {
		ap = 237
		aq = aQ
		ar = gB
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gD {
		goto aB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE
	if gE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aB:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[90])))
	R = Fn3139(m, mG)
	a = m.M
	if R == 0 {
		d = 238
		e = 1
		goto a
	}
	mH = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[131])))
	mI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gG == 0 {
		goto cj
	}
	mJ = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, R, gF)
	a = m.M
	al = mJ
ck:
	if al != 0 {
		goto cl
	}
	t = 238
	u = R
	v = 0
	goto d
cj:
	mK = m.Env.PyObject_GetAttr(m, R, gF)
	a = m.M
	al = mK
	goto ck
cl:
	gH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gH {
		goto aC
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gI
	if gI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mL
	gJ = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mM
	am = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[135])))
	if am == b3 {
		gP = al
		goto cm
	}
	gK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gK + 1
cn:
	aR = m.Env.PyObject_Vectorcall(m, al, c+52, int32(-2147483648), am)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aD
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	gN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gN {
		goto aE
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gO
	if gO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	if aR != 0 {
		goto co
	}
	gP = 0
cm:
	B = 238
	C = b3
	D = gP
	goto j
co:
	gQ = 0
	gR = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[52])))
	mO = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[93])))
	mP = m.Env.PyDict_SetItem(m, mN, mO, aR)
	a = m.M
	if !(gQ <= mP) {
		ap = 238
		aq = aR
		ar = gQ
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gS {
		goto aF
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gT
	if gT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aF:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[92])))
	S = Fn3139(m, mR)
	a = m.M
	if S == 0 {
		d = 239
		e = 1
		goto a
	}
	mS = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[131])))
	mT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if gV == 0 {
		goto cp
	}
	mU = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, S, gU)
	a = m.M
	an = mU
cq:
	if an != 0 {
		goto cr
	}
	t = 239
	u = S
	v = 0
	goto d
cp:
	mV = m.Env.PyObject_GetAttr(m, S, gU)
	a = m.M
	an = mV
	goto cq
cr:
	gW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gW {
		goto aG
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gX
	if gX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	mW = m.G33
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mW
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b4
	mX = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[136])))
	if ao == b4 {
		g3 = an
		goto cs
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY + 1
ct:
	aS = m.Env.PyObject_Vectorcall(m, an, c+52, int32(-2147483648), ao)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gZ {
		goto aH
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g0
	if g0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	g1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g1 {
		goto aI
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g2
	if g2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	if aS != 0 {
		goto cu
	}
	g3 = 0
cs:
	hc = 239
	hd = g3
	he = b4
	goto ci
cu:
	g4 = 0
	g5 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[52])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[137])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, aS)
	a = m.M
	if !(g4 <= m0) {
		ap = 239
		aq = aS
		ar = g4
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g6 {
		goto aJ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g7
	if g7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	g8 = 0
	g9 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[52])))
	m2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[138])))
	m3 = m.Env.PyDict_SetItem(m, m1, m2, aT)
	a = m.M
	if !(g8 <= m3) {
		ap = 1
		aq = aT
		ar = g8
		goto i
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ha {
		goto f
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hb
	if hb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
aO:
	nb = m.Env.PyErr_Occurred(m)
	a = m.M
	if nb != 0 {
		goto f
	}
	nc = m.G1
	nd = m.G3
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetString(m, ne, nc+4830)
	a = m.M
	goto f
aQ:
	hP = 0
	goto aR
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j0, b, dq, j1, bT, dr, cu, ds, cv, dt, j2, j3, cw, du, cx, dv int32
	var bU, j4, j5, j6, j7, j8, dw, cy, cz, dx, j9, dy, dz, cA, a8, a9 int32
	var ka, kb, kc, kd, dA, dB, bV, cB, at, dC, ke, dD, dE, bg, kf, kg int32
	var dF, dG, dH, dI, dJ, D, dK, E, cC, cD, dL, dM, F, kh, ki, kj int32
	var kk, dN, dO, bW, dP, dQ, au, dR, kl, km, dS, dT, bX, kn, dU, R int32
	var g, cE, dV, dW, cF, av, A, S, d, e, n, j, k, i, h, f int32
	var aw, ko, kp, dX, kq, cG, dY, cH, dZ, cI, d0, cJ, d1, d2, kr, ks int32
	var kt, d3, d4, bY, d5, d6, c, bh, d7, d8, d9, ku, cK, kv, bi, ea int32
	var eb, kw, kx, ky, ec, ay, kz, kA, cL, cM, ed, ee, ef, eg, ba, bj int32
	var eh, ei, ej, p, ek, el, em, en, cN, eo, ep, eq, er, es, kB, kC int32
	var et, kD, cO, kE, bk, eu, ev, kF, kG, kH, ew, az, kI, kJ, cP, cQ int32
	var ex, ey, ez, eA, bb, bl, eB, eC, kK, eD, s, eE, eF, eG, eH, bZ int32
	var b0, eI, kL, kM, eJ, eK, b1, eL, kN, eM, cR, eN, eO, bm, kO, kP int32
	var kQ, kR, cS, eP, eQ, kS, kT, kU, b2, eR, cT, eS, cU, eT, eU, bn int32
	var bo, eV, eW, G, b3, eX, eY, kV, cV, aL, bp, kW, kX, eZ, e0, e1 int32
	var e2, e3, aE, aF, e4, e5, e6, e7, kY, cW, kZ, bq, e8, e9, k0, k1 int32
	var k2, k3, k4, fa, aA, k5, k6, cX, cY, fb, fc, fd, fe, bc, br, ff int32
	var fg, fh, l, fi, fj, fk, fl, cZ, k7, fm, fn, fo, b4, fp, k8, fq int32
	var fr, aM, k9, la, fs, ft, fu, fv, aG, fw, fx, lb, bs, lc, ld, le int32
	var lf, lg, aH, fy, fz, b5, lh, bd, fA, bt, c0, fB, fC, li, fD, lj int32
	var lk, fE, fF, fG, ll, fH, t, fI, fJ, fK, fL, fM, lm, ln, fN, fO int32
	var b6, fP, lo, fQ, c1, fR, fS, bu, lp, lq, lr, ls, lt, c2, fT, lu int32
	var fU, fV, lv, lw, lx, ly, b7, fW, c3, fX, fY, c4, fZ, bv, bw, f0 int32
	var f1, b8, lz, H, f2, f3, lA, c5, aI, bx, f4, lB, lC, lD, f5, f6 int32
	var f7, f8, f9, o, v, ga, gb, gc, gd, ge, lE, c6, lF, by, gf, gg int32
	var lG, lH, lI, lJ, lK, gh, aB, lL, lM, c7, c8, gi, gj, gk, gl, be int32
	var aN, gm, gn, lN, lO, aO, gp, T, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, lP, gA, gB, lQ, gC, lR, gD, lS, lT, r, c9, lU, gE, gF int32
	var lV, lW, lX, lY, b9, lZ, aJ, l4, gG, l5, gH, l6, l7, aP, l8, gI int32
	var gJ, gK, l9, gL, gM, ma, mb, da, mc, md, me, mf, gN, mg, gO, mh int32
	var mi, aC, db, mj, mk, gP, ml, gQ, mm, mn, ca, mo, gR, gS, mp, I int32
	var gT, gU, gV, gW, mq, dc, mr, bz, gX, gY, ms, mt, mu, mv, mw, gZ int32
	var aD, mx, my, dd, de, g0, g1, g2, g3, aQ, g4, bf, g5, mz, aR, g6 int32
	var u, g7, g8, g9, ha, hb, hc, hd, he, hf, mA, hg, mB, mC, hh, hi int32
	var cb, hj, mD, hk, df, hl, hm, bA, mE, mF, mG, mH, mI, dg, hn, mJ int32
	var ho, hp, mK, mL, mM, mN, cc, hq, dh, hr, di, hs, ht, bB, bC, hu int32
	var hv, dj, mO, J, hw, hx, mP, dk, aS, bD, hy, mQ, mR, mS, hz, hA int32
	var hB, hC, hD, aT, aU, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, mT, mU, mV, mW, mX, mY, q, K, L, N, O, P, Q, B, mZ int32
	var m0, m1, m2, hQ, hR, hS, m3, m4, hT, m5, hU, m6, m7, aV, hV, hW int32
	var hX, m8, hY, hZ, h0, h1, h2, m9, na, h3, h4, nb, nc, nd, ne, h5 int32
	var cd, ce, cf, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, im, dl, dm, dn, do, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, dp, nf, ng, iy, iz, nh, ni, nj, nk, cg, ch, ci, iA, iB int32
	var iC, iD, iE, iF, iG, iH, nl, iI, iJ, nm, nn, no, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cj int32
	var ck, cl, cm, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, i3, w int32
	var ai, x, aj, C, ak, al, am, an, ao, ap, aq, ar, as, y, z, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, cn, jq, ax, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, aK, a7, jP, jQ, co int32
	var jR, jS, cp, jT, jU, bR, cq, np, nq, nr, cr, jV, jW, cs, jX, jY int32
	var jZ, bS int32
	var ns, ct int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = j6, kf, kR, kU, k9, ls, lx, mH, mM, mX, nd, nj, no, nr
	j0 = m.G0
	b = j0 - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 0
	dq = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j1
	ns = *(*int64)(unsafe.Add(a, uint32(dq)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ns
	if l3 == 0 {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto e
	}
	if bT == 0 {
		goto ac
	}
	dr = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ad
	case 2:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU + 21166
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU + 26280
	j4 = m.G26
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, bU+98397, b+160)
	a = m.M
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cs == 0 {
		goto s
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jX {
		goto s
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jY
	if jY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	jZ = m.G1
	Fn4607(m, jZ+21139, 1075, jZ+1913)
	a = m.M
	bS = 0
g:
	m.G0 = b + 256
	return bS
e:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cr == 0 {
		goto f
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jV {
		goto f
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jW
	if jW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+208))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 2
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq + 21166
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cq + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cq + 26280
	np = m.G26
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, cq+98397, b+192)
	a = m.M
	goto e
bt:
	bR = a8 + 2
	goto c
bu:
	bR = a8 + 3
	goto c
h:
	dB = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[141])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	at = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[142])))
	if dC < 1 {
		goto ae
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if ke != 12 {
		goto ae
	}
	dD = m.G1
	dE = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[142]))) = dE
	bg = *(*int32)(unsafe.Add(a, uint32(dD+914436+dE<<2)+3860))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = 0
	kf = m.Env.PyObject_Init(m, bg, bV)
	a = m.M
	m.Env.PyObject_GC_Track(m, bg)
	a = m.M
	D = bg
bv:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cB
	dK = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dK + 1
bw:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bx
	}
	cC = 1079
	cD = D
af:
	dL = m.G1
	Fn4607(m, dL+21139, cC, dL+1913)
	a = m.M
	aK = 0
	a7 = cD
i:
	jP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jP {
		goto ag
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jQ
	if jQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if co == 0 {
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jR {
		goto t
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jS
	if jS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cp == 0 {
		bS = aK
		goto g
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jT {
		bS = aK
		goto g
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jU
	if jU != 0 {
		bS = aK
		goto g
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bS = aK
	goto g
ah:
	dw = (2 - l2) & 3
	if dw == 0 {
		cA = l2
		goto by
	}
	cy = l2
	cz = b + 216 + l2<<2
	dx = dw
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if j9 == 0 {
		bR = cy
		goto c
	}
	dy = cy + 1
	dz = dx + -1
	if dz != 0 {
		cy = dy
		cz = cz + 4
		dx = dz
		goto bz
	}
	cA = dy
by:
	if uint32(l2+1) < 3 {
		goto h
	}
	a8 = cA
	a9 = b + 216 + cA<<2
bA:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ka == 0 {
		bR = a8
		goto c
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if kb != 0 {
		goto bB
	}
	bR = a8 + 1
	goto c
bq:
	j7 = m.G1
	j8 = Fn4873(m, l3, dr, b+224, b+216, l2, bT, j7+21166)
	a = m.M
	if j8 < 0 {
		goto e
	}
	goto ah
ac:
	if l2 != 2 {
		goto bs
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < du {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = du + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dv + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	goto h
ad:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dt {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dt + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cv
	j2 = m.G1
	j3 = Fn4873(m, l3, dr, b+224, b+216, l2, bT, j2+21166)
	a = m.M
	if j3 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto ah
br:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ds + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cu
	goto ad
bB:
	kc = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if kc == 0 {
		goto bt
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if kd == 0 {
		goto bu
	}
	dA = a8 + 4
	if dA != 2 {
		a8 = dA
		a9 = a9 + 16
		goto bA
	}
	goto h
bx:
	dM = 0
	F = m.Env.PyList_New(m, dM)
	a = m.M
	if F != 0 {
		goto bG
	}
	cn = 1080
u:
	jq = m.G1
	Fn4607(m, jq+21139, cn, jq+1913)
	a = m.M
	ax = 0
	aW = ax
	aX = ax
	aY = dM
	aZ = ax
	a0 = ax
	a1 = ax
	a2 = ax
	a3 = ax
	a4 = ax
	a5 = ax
	a6 = ax
v:
	jr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jr {
		goto ai
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = js
	if js != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	if F == 0 {
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if aY == 0 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if aZ == 0 {
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jx {
		goto y
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jy
	if jy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jz {
		goto z
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jA
	if jA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if a1 == 0 {
		goto A
	}
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jB {
		goto A
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jC
	if jC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jD {
		goto B
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jE
	if jE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	jF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jF {
		goto C
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jG
	if jG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a4 == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a5 == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if aX == 0 {
		aK = aW
		a7 = D
		goto i
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jN {
		aK = aW
		a7 = D
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jO
	if jO != 0 {
		aK = aW
		a7 = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aK = aW
	a7 = D
	goto i
ae:
	kg = *(*int32)(unsafe.Add(a, uint32(bV)+152))
	dF = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, bV, 0)
	a = m.M
	if dF != 0 {
		D = dF
		goto bv
	}
	dG = 1075
	dH = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		cC = dG
		cD = dH
		goto af
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI + 1
	cC = dG
	cD = dJ
	goto af
bG:
	kh = m.G33
	if at == kh {
		goto aj
	}
	ki = m.G34
	if at == ki {
		goto aj
	}
	kj = m.G5
	if at != kj {
		goto bH
	}
aj:
	kk = m.G33
	dO = base.B2i32(at == kk)
bI:
	if dO != 0 {
		goto bJ
	}
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bW != 0 {
		goto bK
	}
	cn = 1082
	goto u
bH:
	dN = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if 0 <= dN {
		dO = dN
		goto bI
	}
	cn = 1081
	goto u
bJ:
	dR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kl = m.G22
	if dR == kl {
		goto bL
	}
	km = m.G16
	if dR != km {
		goto bM
	}
bL:
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		dT = 0
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dS + 1
	dT = 0
bN:
	g = at
	cE = dT
	dV = 0
bO:
	dW = b + 228
	cF = b + 224 | 4
	av = 0
	A = av
	S = av
	d = av
	e = av
	n = av
	j = av
	k = av
	i = av
	h = av
	f = av
	aw = dV
j:
	if cE != 0 {
		goto bP
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kp = m.G22
	dX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ko != kp {
		goto bQ
	}
	if dX <= aw {
		goto k
	}
	kq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(kq+aw<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if dY < 1073741824 {
		cI = cG
		d0 = dY
		goto ak
	}
	cJ = cG
al:
	c = cJ
	bh = aw + 1
bR:
	if S == 0 {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	if d8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	d9 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[143])))
	cK = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[144])))
	kv = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cK, kv)
	a = m.M
	if bi == 0 {
		goto bS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ea {
		ay = bi
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ea + 1
	ay = bi
am:
	kz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kA = m.G32
	if kz == kA {
		goto bT
	}
	ba = 0
	bj = ay
	eh = -2147483647
	ei = dW
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ba
	ej = 0
	p = Fn4603(m, bj, ei, eh, ej)
	a = m.M
	if ba == ej {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
H:
	em = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
an:
	cN = 0
	if p != 0 {
		goto bV
	}
	cj = c
	ck = A
	cl = 1084
	cm = cN
I:
	bE = cj
	bF = ck
	bG = g
	bH = d
	bI = e
	bJ = j
	bK = k
	bL = i
	bM = h
	bN = f
	bO = cl
	bP = n
	bQ = cm
l:
	U = bE
	V = 0
	W = bF
	X = bG
	Y = bH
	Z = bI
	aa = bJ
	ab = bK
	ac = bL
	ad = bM
	ae = bN
	af = bO
	ag = bP
	ah = bQ
a:
	i3 = 0
	w = i3
	ai = U
	x = V
	aj = W
	C = X
	ak = Y
	al = Z
	am = aa
	an = ab
	ao = ac
	ap = ad
	aq = ae
	ar = af
	as = ag
	y = ah
	z = i3
b:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto ao
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if y == 0 {
		goto J
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i6 {
		goto J
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i7
	if i7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if x == 0 {
		goto K
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i8 {
		goto K
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i9
	if i9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if w == 0 {
		goto L
	}
	ja = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ja {
		goto L
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jb
	if jb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if z == 0 {
		goto M
	}
	jc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jc {
		goto M
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jd
	if jd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	je = aj
	jf = ai
	jg = ak
	jh = al
	ji = as
	jj = am
	jk = an
	jl = ao
	jm = ap
	jn = aq
	jo = ar
bW:
	jp = m.G1
	Fn4607(m, jp+21139, jo, jp+1913)
	a = m.M
	aW = 0
	aX = je
	aY = jf
	aZ = jg
	a0 = jh
	a1 = ji
	a2 = jj
	a3 = jk
	a4 = jl
	a5 = jm
	a6 = jn
	goto v
bK:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dP + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = E
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = F
	au = 0
	aW = bW
	aX = au
	aY = au
	aZ = au
	a0 = au
	a1 = au
	a2 = au
	a3 = au
	a4 = au
	a5 = au
	a6 = au
	goto v
bM:
	bX = m.Env.PyObject_GetIter(m, at)
	a = m.M
	if bX == 0 {
		cn = 1083
		goto u
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	if dU != 0 {
		g = bX
		cE = dU
		dV = -1
		goto bO
	}
	R = 0
	bE = R
	bF = R
	bG = bX
	bH = R
	bI = R
	bJ = R
	bK = R
	bL = R
	bM = R
	bN = R
	bO = 1083
	bP = R
	bQ = R
	goto l
ap:
	cj = c
	ck = A
	cl = 1084
	cm = 0
	goto I
aq:
	bE = c
	bF = p
	bG = g
	bH = iU
	bI = iV
	bJ = iX
	bK = iY
	bL = iZ
	bM = i0
	bN = i1
	bO = i2
	bP = iW
	bQ = cN
	goto l
ar:
	iU = d
	iV = e
	iW = n
	iX = j
	iY = k
	iZ = i
	i0 = h
	i1 = f
	i2 = 1085
	goto aq
as:
	U = c
	V = iK
	W = p
	X = g
	Y = iL
	Z = iM
	aa = iO
	ab = iP
	ac = iQ
	ad = iR
	ae = iS
	af = iT
	ag = iN
	ah = 0
	goto a
at:
	iG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iG {
		goto au
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iH
	if iH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
au:
	nl = Fn4878(m)
	a = m.M
	if nl != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iF
	iI = m.G1
	if aL != 0 {
		goto b0
	}
	iJ = 26280
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iI + iJ
	nm = m.G39
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, iI+49410, b+144)
	a = m.M
bZ:
	U = c
	V = aL
	W = p
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = bZ
	ag = n
	ah = 0
	goto a
av:
	cj = c
	ck = iE
	cl = 1087
	cm = cN
	goto I
aw:
	U = c
	V = cZ
	W = iD
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = c0
	ag = l
	ah = 0
	goto a
ax:
	w = b5
	ai = c
	x = bd
	aj = iB
	C = g
	ak = d
	al = e
	am = j
	an = k
	ao = i
	ap = h
	aq = f
	ar = iC
	as = l
	y = aH
	z = 0
	goto b
m:
	iA = 0
	w = t
	ai = c
	x = iA
	aj = cg
	C = g
	ak = d
	al = e
	am = j
	an = k
	ao = i
	ap = h
	aq = f
	ar = ch
	as = l
	y = ci
	z = iA
	goto b
ay:
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iw {
		goto az
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ix
	if ix != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	dp = 0
	nf = m.G5
	ng = Fn4878(m)
	a = m.M
	if ng == dp {
		goto b2
	}
	U = c
	V = aI
	W = nf
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = b8
	ag = l
	ah = dp
	goto a
aA:
	bE = c
	bF = iu
	bG = g
	bH = d
	bI = e
	bJ = v
	bK = o
	bL = i
	bM = h
	bN = f
	bO = 1091
	bP = l
	bQ = 0
	goto l
aB:
	it = 0
	w = it
	ai = c
	x = it
	aj = in
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = io
	aq = ip
	ar = iq
	as = l
	y = ir
	z = is
	goto b
N:
	in = dl
	io = dm
	ip = dn
	iq = do
	ir = 0
	is = c9
	goto aB
aC:
	dl = il
	dm = r
	dn = f
	do = im
	goto N
aD:
	w = ie
	ai = c
	x = 0
	aj = ig
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = r
	aq = ih
	ar = ii
	as = l
	y = ij
	z = ik
	goto b
aE:
	ie = ib
	ig = ic
	ih = f
	ii = id
	ij = 0
	ik = c9
	goto aD
aF:
	ia = 0
	w = ia
	ai = c
	x = h7
	aj = h8
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = r
	aq = f
	ar = h9
	as = l
	y = ia
	z = c9
	goto b
aG:
	dl = h6
	dm = r
	dn = I
	do = 1097
	goto N
n:
	U = c
	V = u
	W = cd
	X = g
	Y = d
	Z = e
	aa = v
	ab = o
	ac = T
	ad = r
	ae = I
	af = ce
	ag = l
	ah = cf
	goto a
b3:
	h1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h1 {
		goto aH
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h2
	if h2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	m9 = m.G5
	na = Fn4878(m)
	a = m.M
	if na != 0 {
		h5 = m9
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h0
	h3 = m.G1
	if aS != 0 {
		goto b5
	}
	h4 = 26280
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3 + h4
	nb = m.G39
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, h3+49410, b+48)
	a = m.M
	ne = m.G5
	h5 = ne
b4:
	in = h5
	io = r
	ip = I
	iq = dj
	ir = 0
	is = aS
	goto aB
k:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aI
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	bY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bY != 0 {
		goto b7
	}
	je = A
	jf = S
	jg = d
	jh = e
	ji = n
	jj = j
	jk = k
	jl = i
	jm = h
	jn = f
	jo = 1104
	goto bW
bP:
	d1 = m.T0[cE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if d1 != 0 {
		c = d1
		bh = aw
		goto bR
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto k
	}
	kr = m.G37
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = Fn4642(m, d2, ks)
	a = m.M
	if kt != 0 {
		goto b8
	}
	cj = S
	ck = A
	cl = 1083
	cm = 0
	goto I
ak:
	*(*int32)(unsafe.Add(a, uint32(cI))) = d0 + 1
	cJ = cI
	goto al
bQ:
	if dX <= aw {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g+16+aw<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dZ {
		cJ = cH
		goto al
	}
	cI = cH
	d0 = dZ
	goto ak
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
b7:
	d5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d5 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d5 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = E
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d6 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = F
	aW = bY
	aX = A
	aY = S
	aZ = d
	a0 = e
	a1 = n
	a2 = j
	a3 = k
	a4 = i
	a5 = h
	a6 = f
	goto v
bS:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto cb
	}
	kw = m.G8
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eb, kx)
	a = m.M
	if ky == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	ec = Fn4614(m, cK)
	a = m.M
	if ec == 0 {
		goto ap
	}
	ay = ec
	goto am
bT:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ed {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ed + 1
cc:
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
cd:
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto aJ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	ba = cM
	bj = cL
	eh = 2
	ei = b + 224
	goto bU
bV:
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eo {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eo + 1
ce:
	if A == 0 {
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	kB = m.G5
	kC = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[143])))
	if p == kB {
		goto cf
	}
	kD = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[145])))
	kE = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, et, cO, kE)
	a = m.M
	if bk == 0 {
		goto cg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eu {
		az = bk
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eu + 1
	az = bk
aL:
	kI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kJ = m.G32
	if kI == kJ {
		goto ch
	}
	bb = 0
	bl = az
	eB = -2147483645
	eC = cF
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bb
	kK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kK
	eD = 0
	s = Fn4603(m, bl, eC, eB, eD)
	a = m.M
	if bb == eD {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aM:
	bZ = 1085
	b0 = 0
	if s == b0 {
		iK = b0
		iL = d
		iM = e
		iN = n
		iO = j
		iP = k
		iQ = i
		iR = h
		iS = f
		iT = bZ
		goto as
	}
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kL = m.G16
	if eI == kL {
		goto cj
	}
	kM = m.G22
	if eI != kM {
		goto ck
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eJ != 2 {
		bm = eJ
		goto aN
	}
	eK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eL {
		eM = eK
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL + 1
	kN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eM = kN
cl:
	cR = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if eN <= 1073741823 {
		cU = cR
		eT = eN
		eU = b1
		goto aO
	}
	bn = cR
	bo = b1
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eV {
		aE = bn
		aF = bo
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eW
	if eW == 0 {
		e1 = bn
		e2 = s
		e3 = bo
		goto aQ
	}
	aE = bn
	aF = bo
o:
	if d == 0 {
		goto Q
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto Q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if e == 0 {
		q = aE
		K = n
		L = j
		N = k
		O = i
		P = h
		Q = f
		B = aF
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		q = aE
		K = n
		L = j
		N = k
		O = i
		P = h
		Q = f
		B = aF
		goto d
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 == 0 {
		hI = aE
		hJ = n
		hK = j
		hL = k
		hM = i
		hN = h
		hO = f
		hP = aF
		goto aR
	}
	q = aE
	K = n
	L = j
	N = k
	O = i
	P = h
	Q = f
	B = aF
d:
	mZ = m.G33
	if q == mZ {
		goto aS
	}
	m0 = m.G34
	if q == m0 {
		goto aS
	}
	m1 = m.G5
	if q != m1 {
		goto cm
	}
aS:
	m2 = m.G33
	hS = base.B2i32(q == m2)
cn:
	if hS == 0 {
		goto co
	}
	m3 = m.Env.PyList_Extend(m, F, q)
	a = m.M
	if m3 != -1 {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	hW = 1101
cp:
	iU = B
	iV = q
	iW = K
	iX = L
	iY = N
	iZ = O
	i0 = P
	i1 = Q
	i2 = hW
	goto aq
aT:
	goto b3
aU:
	q = aT
	K = l
	L = v
	N = o
	O = T
	P = r
	Q = I
	B = aU
	goto d
cq:
	mT = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = mT
	mU = m.G1
	mV = m.G26
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+35421, b)
	a = m.M
	mY = m.G5
	iB = mY
	iC = 1088
	goto ax
aR:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = hI
	K = hJ
	L = hK
	N = hL
	O = hM
	P = hN
	Q = hO
	B = hP
	goto d
cf:
	kY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[146])))
	kZ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, et, cW, kZ)
	a = m.M
	if bq == 0 {
		goto cr
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e8 {
		aA = bq
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = e8 + 1
	aA = bq
aV:
	k5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	k6 = m.G32
	if k5 == k6 {
		goto cs
	}
	bc = 0
	br = aA
	ff = -2147483647
	fg = dW
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bc
	fh = 0
	l = Fn4603(m, br, fg, ff, fh)
	a = m.M
	if bc == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	fk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	cZ = 0
	k7 = m.G5
	if l != 0 {
		goto cu
	}
	U = c
	V = cZ
	W = k7
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = 1087
	ag = n
	ah = 0
	goto a
cg:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cv
	}
	kF = m.G8
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, ev, kG)
	a = m.M
	if kH == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	ew = Fn4614(m, cO)
	a = m.M
	if ew == 0 {
		goto ar
	}
	az = ew
	goto aL
ch:
	cP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ex {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ex + 1
cw:
	ey = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ey {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = ey + 1
cx:
	ez = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ez {
		goto aX
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eA
	if eA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	bb = cQ
	bl = cP
	eB = 4
	eC = b + 224
	goto ci
aQ:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	aE = e1
	aF = e3
	goto o
cy:
	eX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eX {
		goto aY
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eY
	if eY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	kV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(kV)+112))
	aL = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aL != 0 {
		goto cz
	}
	iF = 0
	goto at
p:
	U = c
	V = b3
	W = p
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = bZ
	ag = n
	ah = s
	goto a
ck:
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if G != 0 {
		goto cy
	}
	b3 = b0
	goto p
aO:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eT + 1
	bn = cU
	bo = eU
	goto aP
cA:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eR + 1
cB:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741824 <= eS {
		bn = cT
		bo = b2
		goto aP
	}
	cU = cT
	eT = eS
	eU = b2
	goto aO
aN:
	if bm < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	kO = m.G1
	kP = m.G39
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+98481, b+112)
	a = m.M
	b3 = b0
	goto p
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eO == 2 {
		goto cA
	}
	bm = eO
	goto aN
cC:
	cS = 0
	if bm < cS {
		b3 = cS
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	eP = m.G1
	if bm == 1 {
		goto cD
	}
	eQ = 26280
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eP + eQ
	kS = m.G39
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, eP+49410, b+128)
	a = m.M
	b3 = cS
	goto p
cD:
	eQ = 99017
	goto cE
cz:
	bp = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bp == 0 {
		iF = 1
		goto at
	}
	kW = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	kX = Fn4881(m, kW, 2)
	a = m.M
	if !(0 <= kX) {
		w = bp
		ai = c
		x = aL
		aj = p
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = bZ
		as = n
		y = 0
		z = G
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		aE = bp
		aF = aL
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		aE = bp
		aF = aL
		goto o
	}
	e1 = bp
	e2 = G
	e3 = aL
	goto aQ
cr:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cF
	}
	k0 = m.G8
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.G5
	k3 = m.Env.PyErr_GivenExceptionMatches(m, e9, k1)
	a = m.M
	if k3 == 0 {
		iE = k2
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	k4 = m.G5
	fa = Fn4614(m, cW)
	a = m.M
	if fa == 0 {
		iE = k4
		goto av
	}
	aA = fa
	goto aV
cs:
	cX = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fb {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fb + 1
cG:
	fc = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fd {
		goto aZ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fe
	if fe != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aZ:
	bc = cY
	br = cX
	ff = 2
	fg = b + 224
	goto ct
cu:
	if n == 0 {
		goto S
	}
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	fo = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[147])))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[148])))
	if fp < 1 {
		goto a0
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if k8 != 32 {
		goto a0
	}
	fq = m.G1
	fr = fp + -1
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[148]))) = fr
	aM = *(*int32)(unsafe.Add(a, uint32(fq+914436+fr<<2)+3896))
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM))) = ct
	k9 = m.Env.PyObject_Init(m, aM, b4)
	a = m.M
	m.Env.PyObject_GC_Track(m, aM)
	a = m.M
	aG = aM
cI:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = D
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fw + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = l
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fx + 1
cK:
	lb = m.G2
	bs = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[149])))
	ld = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[150])))
	le = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[151])))
	lf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[152])))
	lg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[153])))
	aH = Fn4890(m, lc, lb+2461, ld, aG, le, lf, lg)
	a = m.M
	if aH == 0 {
		bt = aG
		goto T
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a1:
	b5 = 0
	lh = m.G5
	bd = Fn4912(m, l, b5, b5)
	a = m.M
	if bd == 0 {
		fA = 0
		w = b5
		ai = c
		x = fA
		aj = lh
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = 1089
		as = l
		y = aH
		z = fA
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	if fF == 0 {
		goto cq
	}
	fG = m.T0[fF].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	if fG != 0 {
		t = fG
		goto a2
	}
	ll = m.G5
	fH = Fn4891(m, bd)
	a = m.M
	if fH != 0 {
		t = fH
		goto a2
	}
	iB = ll
	iC = 1088
	goto ax
T:
	c0 = 1089
	fB = m.G1
	Fn4607(m, fB+31716, c0, fB+1913)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bt)))
	li = m.G5
	if 1073741823 < fC {
		iD = li
		goto aw
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fD
	lj = m.G5
	if fD != 0 {
		iD = lj
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	lk = m.G5
	U = c
	V = cZ
	W = lk
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = c0
	ag = l
	ah = 0
	goto a
a0:
	la = *(*int32)(unsafe.Add(a, uint32(b4)+152))
	fs = m.T0[la].(func(*base.Module, int32, int32) int32)(m, b4, 0)
	a = m.M
	if fs != 0 {
		aG = fs
		goto cI
	}
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		bt = ft
		goto T
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	bt = fv
	goto T
a2:
	fI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fI {
		goto a3
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fJ
	if fJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	fK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fK {
		goto a4
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fL
	if fL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lm = m.G16
	if fM == lm {
		goto cL
	}
	ln = m.G22
	if fM != ln {
		goto cM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fN != 2 {
		bu = fN
		goto a5
	}
	fO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fP {
		fQ = fO
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fP + 1
	lo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fQ = lo
cN:
	c1 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fR <= 1073741823 {
		fY = fR
		c4 = c1
		fZ = b6
		goto a6
	}
	bv = c1
	bw = b6
a7:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		o = bv
		v = bw
		goto q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 == 0 {
		f7 = t
		f8 = bv
		f9 = bw
		goto a8
	}
	o = bv
	v = bw
q:
	if j == 0 {
		goto U
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto U
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		goto V
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	ge = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[143])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[154])))
	lF = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c6, lF)
	a = m.M
	if by == 0 {
		goto cO
	}
	gf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gf {
		aB = by
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gf + 1
	aB = by
a9:
	lL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lM = m.G32
	if lL == lM {
		goto cP
	}
	be = aB
	aN = 0
	gm = -2147483646
	gn = cF
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aN
	lN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	lO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[155])))
	if aO != 0 {
		goto cR
	}
	gx = be
	gy = aN
cS:
	gz = 0
	lP = m.G5
	w = gz
	ai = c
	x = gx
	aj = lP
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = i
	ap = h
	aq = f
	ar = 1091
	as = l
	y = gy
	z = gz
	goto b
a8:
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
	o = f8
	v = f9
	goto q
cM:
	b8 = 1088
	lz = m.G5
	H = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if H != 0 {
		goto cT
	}
	cg = lz
	ch = b8
	ci = 0
	goto m
a6:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fY + 1
	bv = c4
	bw = fZ
	goto a7
cU:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fW {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fW + 1
cV:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741824 <= fX {
		bv = c3
		bw = b7
		goto a7
	}
	fY = fX
	c4 = c3
	fZ = b7
	goto a6
a5:
	if bu < 3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	lp = m.G1
	lq = m.G39
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, lp+98481, b+64)
	a = m.M
	lt = m.G5
	cg = lt
	ch = 1088
	ci = 0
	goto m
cL:
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fS == 2 {
		goto cU
	}
	bu = fS
	goto a5
cW:
	c2 = 0
	fT = 1088
	lu = m.G5
	if bu < c2 {
		cg = lu
		ch = fT
		ci = c2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	fU = m.G1
	if bu == 1 {
		goto cX
	}
	fV = 26280
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fU + fV
	lv = m.G39
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, fU+49410, b+80)
	a = m.M
	ly = m.G5
	cg = ly
	ch = fT
	ci = c2
	goto m
cX:
	fV = 99017
	goto cY
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f2 {
		goto ba
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f3
	if f3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	lA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(lA)+112))
	aI = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aI == 0 {
		iv = 0
		goto ay
	}
	bx = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bx == 0 {
		iv = 1
		goto ay
	}
	f4 = 0
	lB = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	lC = Fn4881(m, lB, 2)
	a = m.M
	lD = m.G5
	if !(f4 <= lC) {
		w = f4
		ai = c
		x = aI
		aj = lD
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = b8
		as = l
		y = bx
		z = H
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		o = bx
		v = aI
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		o = bx
		v = aI
		goto q
	}
	f7 = H
	f8 = bx
	f9 = aI
	goto a8
cO:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cZ
	}
	lG = m.G8
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.G5
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gg, lH)
	a = m.M
	if lJ == 0 {
		iu = lI
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	lK = m.G5
	gh = Fn4614(m, c6)
	a = m.M
	if gh == 0 {
		iu = lK
		goto aA
	}
	aB = gh
	goto a9
cP:
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gi + 1
c0:
	gj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gj {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gj + 1
c1:
	gk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gk {
		goto bb
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl
	if gl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bb:
	be = c7
	aN = c8
	gm = 3
	gn = b + 224
	goto cQ
c2:
	if i == 0 {
		goto W
	}
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto W
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	lQ = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[156])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if gD == 0 {
		goto c3
	}
	lS = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, c, gC)
	a = m.M
	r = lS
c4:
	c9 = 0
	lU = m.G5
	if r != 0 {
		goto c5
	}
	dl = lU
	dm = h
	dn = f
	do = 1092
	goto N
cR:
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp + 1
c6:
	T = m.Env.PyObject_Vectorcall(m, be, gn, gm, aO)
	a = m.M
	if aN == 0 {
		goto X
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gq {
		goto X
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gr
	if gr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	gs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gs {
		goto bc
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gt
	if gt != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bc:
	gu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gu {
		goto bd
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gv
	if gv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bd:
	if T != 0 {
		goto c2
	}
	gw = 0
	gx = gw
	gy = gw
	goto cS
c3:
	lT = m.Env.PyObject_GetAttr(m, c, gC)
	a = m.M
	r = lT
	goto c4
c5:
	if h == 0 {
		goto Y
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[157])))
	if lW == 0 {
		goto c7
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[158])))
	b9 = 1093
	lZ = m.G5
	aJ = Fn4602(m, lY)
	a = m.M
	if aJ == 0 {
		il = lZ
		im = b9
		goto aC
	}
	l4 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[159])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gH == 0 {
		goto c8
	}
	l6 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, aJ, gG)
	a = m.M
	aP = l6
c9:
	l8 = m.G5
	if aP == 0 {
		ib = aJ
		ic = l8
		id = b9
		goto aE
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gI {
		goto be
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gJ
	if gJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	gK = m.Env.PyObject_IsInstance(m, r, aP)
	a = m.M
	l9 = m.G5
	if gK == -1 {
		h7 = aP
		h8 = l9
		h9 = b9
		goto aF
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bf:
	if gK == 0 {
		ma = m.G1
		mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[160])))
		da = 0
		mc = m.G42
		md = *(*int32)(unsafe.Add(a, uint32(mc)))
		Fn4641(m, md, mb, da, da)
		a = m.M
		me = m.G5
		bE = c
		bF = me
		bG = g
		bH = d
		bI = e
		bJ = v
		bK = o
		bL = T
		bM = r
		bN = f
		bO = b9
		bP = l
		bQ = da
		goto l
	}
c7:
	mf = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[161])))
	mg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gO == 0 {
		goto da
	}
	mh = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, r, gN)
	a = m.M
	aC = mh
db:
	db = 1096
	mj = m.G5
	if aC == 0 {
		il = mj
		im = db
		goto aC
	}
	mk = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[162])))
	ml = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if gQ == 0 {
		goto dc
	}
	mm = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, aC, gP)
	a = m.M
	ca = mm
dd:
	mo = m.G5
	if ca == 0 {
		h7 = aC
		h8 = mo
		h9 = db
		goto aF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gR {
		goto bg
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gS
	if gS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bg:
	mp = m.G5
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I == 0 {
		ib = ca
		ic = mp
		id = db
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ca
	gT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gT {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gT + 1
de:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	if f == 0 {
		goto Z
	}
	gU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gU {
		goto Z
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gV
	if gV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	gW = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[143])))
	dc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[163])))
	mr = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mq, dc, mr)
	a = m.M
	if bz == 0 {
		goto df
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gX {
		aD = bz
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX + 1
	aD = bz
bh:
	mx = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	my = m.G32
	if mx == my {
		goto dg
	}
	aQ = 0
	g4 = -2147483648
	bf = aD
	g5 = cF
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aQ
	mz = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[164])))
	if aR != 0 {
		goto di
	}
	he = aQ
	hf = bf
dj:
	mA = m.G5
	ie = he
	ig = mA
	ih = I
	ii = 1097
	ij = 0
	ik = hf
	goto aD
c8:
	l7 = m.Env.PyObject_GetAttr(m, aJ, gG)
	a = m.M
	aP = l7
	goto c9
da:
	mi = m.Env.PyObject_GetAttr(m, r, gN)
	a = m.M
	aC = mi
	goto db
dc:
	mn = m.Env.PyObject_GetAttr(m, aC, gP)
	a = m.M
	ca = mn
	goto dd
df:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dk
	}
	ms = m.G8
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.G5
	mv = m.Env.PyErr_GivenExceptionMatches(m, gY, mt)
	a = m.M
	if mv == 0 {
		h6 = mu
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	mw = m.G5
	gZ = Fn4614(m, dc)
	a = m.M
	if gZ == 0 {
		h6 = mw
		goto aG
	}
	aD = gZ
	goto bh
dg:
	dd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g0 + 1
dl:
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g1 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g1 + 1
dm:
	g2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g2 {
		goto bi
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g3
	if g3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	aQ = de
	g4 = 1
	bf = dd
	g5 = b + 224
	goto dh
dn:
	hg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mB = m.G16
	if hg == mB {
		goto do
	}
	mC = m.G22
	if hg != mC {
		goto dp
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hh != 2 {
		bA = hh
		goto bj
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hj {
		hk = hi
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hj + 1
	mD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hk = mD
dq:
	df = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(df)))
	if hl <= 1073741823 {
		di = df
		hs = hl
		ht = cb
		goto bk
	}
	bB = df
	bC = cb
bl:
	hu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hu {
		aT = bB
		aU = bC
		goto r
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hv
	if hv == 0 {
		hB = bB
		hC = u
		hD = bC
		goto bm
	}
	aT = bB
	aU = bC
r:
	if d == 0 {
		goto aa
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto aa
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if e == 0 {
		goto aU
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hG {
		goto aU
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hH
	if hH != 0 {
		q = aT
		K = l
		L = v
		N = o
		O = T
		P = r
		Q = I
		B = aU
		goto d
	}
	hI = aT
	hJ = l
	hK = v
	hL = o
	hM = T
	hN = r
	hO = I
	hP = aU
	goto aR
di:
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = g6 + 1
dr:
	u = m.Env.PyObject_Vectorcall(m, bf, g5, g4, aR)
	a = m.M
	if aQ == 0 {
		goto ab
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto ab
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g9 {
		goto bn
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ha
	if ha != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bn:
	hb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hb {
		goto bo
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hc
	if hc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bo:
	if u != 0 {
		goto dn
	}
	hd = 0
	he = hd
	hf = hd
	goto dj
bm:
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	aT = hB
	aU = hD
	goto r
dp:
	dj = 1097
	mO = m.G5
	J = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if J != 0 {
		goto ds
	}
	cd = mO
	ce = dj
	cf = 0
	goto n
bk:
	*(*int32)(unsafe.Add(a, uint32(di))) = hs + 1
	bB = di
	bC = ht
	goto bl
dt:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hq {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hq + 1
du:
	dh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741824 <= hr {
		bB = dh
		bC = cc
		goto bl
	}
	di = dh
	hs = hr
	ht = cc
	goto bk
bj:
	if bA < 3 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mE = m.G1
	mF = m.G39
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+98481, b+16)
	a = m.M
	mI = m.G5
	cd = mI
	ce = 1097
	cf = 0
	goto n
do:
	hm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hm == 2 {
		goto dt
	}
	bA = hm
	goto bj
dv:
	dg = 0
	hn = 1097
	mJ = m.G5
	if bA < dg {
		cd = mJ
		ce = hn
		cf = dg
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	ho = m.G1
	if bA == 1 {
		goto dw
	}
	hp = 26280
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ho + hp
	mK = m.G39
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_Format(m, mL, ho+49410, b+32)
	a = m.M
	mN = m.G5
	cd = mN
	ce = hn
	cf = dg
	goto n
dw:
	hp = 99017
	goto dx
ds:
	hw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bp:
	mP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(mP)+112))
	aS = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aS == 0 {
		h0 = 0
		goto aT
	}
	bD = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bD == 0 {
		h0 = 1
		goto aT
	}
	hy = 0
	mQ = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	mR = Fn4881(m, mQ, 2)
	a = m.M
	mS = m.G5
	if !(hy <= mR) {
		w = J
		ai = c
		x = hy
		aj = mS
		C = g
		ak = d
		al = e
		am = v
		an = o
		ao = T
		ap = r
		aq = I
		ar = dj
		as = l
		y = bD
		z = aS
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hz {
		aT = bD
		aU = aS
		goto r
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hA
	if hA != 0 {
		aT = bD
		aU = aS
		goto r
	}
	hB = bD
	hC = J
	hD = aS
	goto bm
cm:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if hQ <= hR {
		hS = hR
		goto cn
	}
	iK = hQ
	iL = B
	iM = q
	iN = K
	iO = L
	iP = N
	iQ = O
	iR = P
	iS = Q
	iT = 1100
	goto as
dy:
	hX = 0
	m8 = m.Env.PyDict_SetItem(m, E, aV, B)
	a = m.M
	if hX <= m8 {
		goto dz
	}
	U = c
	V = aV
	W = p
	X = g
	Y = B
	Z = q
	aa = L
	ab = N
	ac = O
	ad = P
	ae = Q
	af = hV
	ag = K
	ah = hX
	goto a
co:
	m4 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[165])))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(m5)+72))
	if hU == 0 {
		goto dA
	}
	m6 = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, c, hT)
	a = m.M
	aV = m6
dB:
	hV = 1103
	if aV != 0 {
		goto dy
	}
	hW = hV
	goto cp
dA:
	m7 = m.Env.PyObject_GetAttr(m, c, hT)
	a = m.M
	aV = m7
	goto dB
dz:
	hY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hY {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hZ
	if hZ != 0 {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	A = p
	S = c
	d = B
	e = q
	n = K
	j = L
	k = N
	i = O
	h = P
	f = Q
	aw = bh
	goto j
b5:
	h4 = 99017
	goto b6
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iv
	iy = m.G1
	if aI != 0 {
		goto dC
	}
	iz = 26280
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	nh = m.G39
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, iy+49410, b+96)
	a = m.M
	nk = m.G5
	U = c
	V = aI
	W = nk
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = b8
	ag = l
	ah = dp
	goto a
dC:
	iz = 99017
	goto dD
b0:
	iJ = 99017
	goto b1
}
func Fn8899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, he, b, cJ, aN, cK, bz, cL, bA, cM, bB, cN, hf, hg, bC, cO int32
	var bD, cP, bE, cQ, aO, hh, hi, hj, hk, hl, cR, cS, bF, bG, hm, bH int32
	var bI, V, W, hn, ho, hp, hq, cT, J, aP, aQ, bJ, cU, hr, bK, hs int32
	var am, cV, cW, ht, hu, hv, bL, u, hw, hx, hy, hz, cX, cY, cZ, c0 int32
	var c1, c2, hA, bM, hB, an, c3, c4, hC, hD, hE, bN, v, hF, hG, hH int32
	var c5, c6, c7, c8, c9, k, hI, bO, K, hJ, da, bP, db, bQ, dc, hK int32
	var ao, f, g, dd, de, hL, bR, hM, ap, df, dg, hN, hO, hP, dh, w int32
	var hQ, di, hR, dj, hS, hT, s, dk, dl, hU, hV, aR, aS, dm, dn, do int32
	var dp, dq, aq, X, dr, Y, ds, dt, du, dv, dw, aT, dx, dy, dz, dA int32
	var dB, dC, Z, aU, dD, dE, dF, D, dG, aV, dH, dI, dJ, dK, dL, ar int32
	var hW, aW, L, E, hX, dM, hY, hZ, h0, h1, h2, bS, dN, bT, dO, h3 int32
	var dP, bU, dQ, h4, h5, bV, h6, aX, aY, dR, dS, aa, ab, dT, ac, bW int32
	var dU, x, e, ad, aZ, dV, h7, bX, h8, as, dW, dX, h9, ia, ib, dY int32
	var y, ic, dZ, id, d0, ie, ig, h, d1, d2, ih, ii, ij, ik, d3, il int32
	var d4, bY, d5, bZ, b0, d6, d7, b1, d8, im, at, d9, b2, b3, ea, in int32
	var eb, b4, ae, io, ip, iq, a0, b5, ec, b6, ed, ir, ee, b7, ef, is int32
	var eg, au, b8, it, a1, eh, ei, iu, iv, a2, ej, ek, el, em, en, eo int32
	var a3, a4, ep, eq, er, es, a5, et, eu, ev, ew, ex, ey, ez, iw, b9 int32
	var ix, av, eA, eB, iy, iz, iA, eC, ca, z, iB, iC, iD, iE, eD, eE int32
	var eF, eG, eH, eI, iF, iG, t, iH, cb, N, iI, eJ, cc, eK, cd, eL int32
	var iJ, a6, l, n, eM, eN, iK, ce, iL, aw, eO, eP, iM, iN, iO, cf int32
	var O, iP, eQ, iQ, eR, iR, iS, A, eS, eT, eU, iT, iU, af, ax, eV int32
	var eW, cg, ch, eX, eY, P, a7, a8, a9, iV, ba, eZ, e0, e1, e2, ay int32
	var e3, bb, e4, e5, e6, e7, e8, e9, bc, fa, fb, bd, fc, fd, F, ci int32
	var fe, ag, ff, ah, fg, B, c, fh, iW, cj, iX, az, fi, fj, iY, iZ int32
	var i0, ck, Q, i1, fk, i2, fl, i3, i4, j, fm, fn, be, i5, R, i6 int32
	var i7, i8, aA, cl, cm, fo, fp, cn, co, fq, cp, i9, cq, fr, ja, fs int32
	var cr, ft, cs, ct, fu, fv, cu, fw, jb, o, bf, jc, jd, aB, fx, fy int32
	var je, jf, bg, fz, fA, fB, fC, fD, fE, bh, bi, fF, fG, fH, fI, bj int32
	var fJ, fK, fL, fM, fN, fO, fP, jg, cv, jh, aC, fQ, fR, ji, jj, jk int32
	var fS, cw, G, jl, jm, bk, cx, fT, fU, fV, fW, fX, aD, ai, fY, cy int32
	var fZ, f0, f1, f2, f3, f4, aE, aF, f5, bl, f6, f7, f8, f9, cz, ga int32
	var gb, cA, bm, jn, cB, jo, aG, gc, gd, jp, jq, jr, ge, C, js, jt int32
	var cC, cD, gf, gg, gh, gi, gj, aH, aj, gk, aI, gl, gm, gn, gp, cE int32
	var gq, gr, cF, gs, gt, cG, gu, gv, gw, bn, gx, gy, gz, gA, gB, gC int32
	var S, T, gD, bo, gE, gF, gG, gH, cH, gI, gJ, gK, gL, gM, gN, gO int32
	var p, q, r, bp, gP, gQ, gR, ak, al, aJ, U, H, I, bq, gS, gT int32
	var gU, gV, br, gW, gX, gY, gZ, g0, i, d, bs, g1, g2, bt, g3, g4 int32
	var bu, g5, g6, aK, bv, ju, jv, jw, bw, g7, g8, bx, g9, ha, by, hb int32
	var hc, hd, aL, aM int32
	var jx, jy int64
	_, _, _, _ = hj, iv, jf, jw
	cI = 0
	he = m.G0
	b = he - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cJ = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jy
	if l3 == cI {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto o
	}
	if aN == 0 {
		goto ao
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ba
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 7672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 26280
	hh = m.G26
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aO+98397, b)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto w
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g9 {
		goto w
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ha
	if ha != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		goto x
	}
	hb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hb {
		goto x
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hc
	if hc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	hd = m.G1
	Fn8772(m, hd+7650, 240, hd+3194)
	a = m.M
	aL = 0
	aM = b
q:
	m.G0 = aM + 112
	return aL
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto p
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g7 {
		goto p
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g8
	if g8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 7672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 26280
	ju = m.G26
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, bv+98397, b+32)
	a = m.M
	goto o
bd:
	aK = W + 2
	goto g
be:
	aK = W + 3
	goto g
bf:
	aK = l2 + bG
	goto g
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[168])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[169])))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bK, hs)
	a = m.M
	if am == bJ {
		goto bg
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cV + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	u = am
bi:
	hw = m.G33
	if u == hw {
		goto ar
	}
	hx = m.G34
	if u == hx {
		goto ar
	}
	hy = m.G5
	if u != hy {
		goto bj
	}
ar:
	hz = m.G33
	cZ = base.B2i32(u == hz)
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto as
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if cZ == 0 {
		goto h
	}
	c2 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[168])))
	bM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[170])))
	hB = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bM, hB)
	a = m.M
	if an == 0 {
		goto bl
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		v = an
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
	v = an
at:
	hF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bm
	}
	hH = m.Env.PyObject_IsInstance(m, J, v)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto au
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if hH != 0 {
		goto av
	}
h:
	ez = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[168])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[171])))
	ix = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iw, b9, ix)
	a = m.M
	if av == 0 {
		goto bn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eA + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	z = av
bp:
	iB = m.G33
	if z == iB {
		goto aw
	}
	iC = m.G34
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto bq
	}
aw:
	iE = m.G33
	eF = base.B2i32(z == iE)
br:
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eI
	if eF == eI {
		goto d
	}
	iF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+87)))
	if iG&16 == 0 {
		goto d
	}
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cb = iH
bs:
	N = *(*int32)(unsafe.Add(a, uint32(cb)))
	if N == 0 {
		goto bt
	}
	iI = m.G5
	if N != iI {
		goto bu
	}
bt:
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if eJ != 0 {
		cb = eJ
		goto bs
	}
	cc = 0
	a6 = cc
	l = cc
	n = cc
bv:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eM
	eN = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[168])))
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[171])))
	iL = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iK, ce, iL)
	a = m.M
	if aw == eM {
		goto bw
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	O = aw
by:
	iP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[172])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if eR == 0 {
		goto bz
	}
	iR = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	A = iR
bA:
	if A == 0 {
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto ay
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	iT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iU = m.G32
	if iT == iU {
		goto bB
	}
	P = A
	a7 = eU
	a8 = -2147483645
	a9 = b + 80 | 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	iV = Fn8777(m, P, a9, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto bC
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = a6
	if bb == 0 {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if l == 0 {
		i = ay
		d = b
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e8 {
		i = ay
		d = b
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e9
	if e9 != 0 {
		i = ay
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = ay
	d = b
a:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bs == 0 {
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g1 {
		goto C
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g2
	if g2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
C:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bt == 0 {
		goto D
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto D
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bu == 0 {
		aL = i
		aM = d
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g5 {
		aL = i
		aM = d
		goto q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g6
	if g6 != 0 {
		aL = i
		aM = d
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aL = i
	aM = d
	goto q
aA:
	cR = 3
	cS = l2 & cR
	if cS == cR {
		bI = l2
		goto bD
	}
	bF = b + 64 + l2<<2
	bG = 0
bE:
	hm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hm == 0 {
		goto bf
	}
	bH = bG + 1
	if cS^bH != 3 {
		bF = bF + 4
		bG = bH
		goto bE
	}
	bI = l2 + bH
bD:
	if uint32(l2) < 3 {
		goto r
	}
	V = b + 64 + bI<<2
	W = bI
bF:
	hn = *(*int32)(unsafe.Add(a, uint32(V)))
	if hn == 0 {
		aK = W
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ho != 0 {
		goto bG
	}
	aK = W + 1
	goto g
ba:
	hk = m.G1
	hl = Fn8873(m, l3, cK, b+80, b+64, l2, aN, hk+7672)
	a = m.M
	if hl < 0 {
		goto o
	}
	goto aA
ao:
	if l2 != 3 {
		goto bc
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	goto r
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cN {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cN + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	hf = m.G1
	hg = Fn8873(m, l3, cK, b+80, b+64, l2, aN, hf+7672)
	a = m.M
	if hg < 0 {
		goto o
	}
	if 2 < uint32(l2) {
		goto r
	}
	goto aA
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cM {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	goto ap
bb:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cL {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cL + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto aq
bG:
	hp = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if hp == 0 {
		goto bd
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if hq == 0 {
		goto be
	}
	cT = W + 4
	if cT != 3 {
		V = V + 16
		W = cT
		goto bF
	}
	goto r
j:
	bq = *(*int32)(unsafe.Add(a, uint32(U)+104))
	if bq == 0 {
		goto E
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if I == 0 {
		goto F
	}
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto F
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(U)+100))
	if br == 0 {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gY {
		goto H
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gZ
	if gZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	g0 = m.G1
	Fn8772(m, g0+7650, aJ, g0+3194)
	a = m.M
	i = 0
	d = U
	goto a
e:
	aJ = ak
	U = b
	H = 0
	I = al
	goto j
aB:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	ak = 249
	al = gR
	goto e
aC:
	ak = 249
	al = 0
	goto e
bg:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	ht = m.G8
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cW, hu)
	a = m.M
	if hv == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	bL = Fn8784(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if bL == 0 {
		goto aC
	}
	u = bL
	goto bi
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gP {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gQ
	if gQ != 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aJ = p
	U = b
	H = q
	I = r
	goto j
bj:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bk
	}
	p = 249
	q = cX
	r = 0
	goto c
aD:
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	p = gL
	q = gM
	r = gO
	goto c
s:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = ao
	if bo == 0 {
		goto I
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gE {
		goto I
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gF
	if gF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gG {
		goto J
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gH
	if gH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cH = 0
	if f == cH {
		p = S
		q = cH
		r = T
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gI {
		p = S
		q = cH
		r = T
		goto c
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	gK = 0
	if gJ != 0 {
		p = S
		q = gK
		r = T
		goto c
	}
	gL = S
	gM = gK
	gN = f
	gO = T
	goto aD
t:
	bm = m.G1
	Fn8772(m, bm+7650, 251, bm+3194)
	a = m.M
	Fn8773(m, k, b+108, b+100, b+104)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[168])))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[173])))
	jo = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cB, jo)
	a = m.M
	if aG == 0 {
		goto bO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gc {
		C = aG
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc + 1
	C = aG
aE:
	js = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jt = m.G32
	if js == jt {
		goto bP
	}
	gj = -2147483645
	aH = C
	aj = 0
	gk = c9
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aI = Fn8777(m, aH, gk, gj)
	a = m.M
	if aj == 0 {
		goto K
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto K
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	gn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gn {
		goto aF
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gp
	if gp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if aI == 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gq {
		goto aG
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr
	if gr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aH:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gu {
		goto aI
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gv
	if gv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	gw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = ao
	if bn == 0 {
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gx {
		goto M
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gy
	if gy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	gz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gz {
		goto N
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gA
	if gA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if f == 0 {
		i = aI
		d = b
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		i = aI
		d = b
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		i = aI
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = aI
	d = b
	goto a
aJ:
	S = 260
	T = 0
	goto s
bl:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bR
	}
	hC = m.G8
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, c4, hD)
	a = m.M
	if hE == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	bN = Fn8784(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	if bN == 0 {
		goto aC
	}
	v = bN
	goto at
av:
	c9 = b + 80 | 4
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bO = hI
bS:
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	if K == 0 {
		goto bT
	}
	hJ = m.G5
	if K != hJ {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if da != 0 {
		bO = da
		goto bS
	}
	bP = 0
	ao = bP
	f = bP
	g = bP
bV:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[168])))
	bR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[169])))
	hM = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bR, hM)
	a = m.M
	if ap == dd {
		goto bW
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		w = ap
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = df + 1
	w = ap
aK:
	hQ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[174])))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dj == 0 {
		goto bX
	}
	hS = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, w, di)
	a = m.M
	s = hS
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	if s == 0 {
		dF = w
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hV = m.G32
	if hU == hV {
		goto bZ
	}
	dq = -2147483645
	aq = s
	X = 0
	dr = c9
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = Fn8777(m, aq, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if X == 0 {
		goto O
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto aN
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	if Y == 0 {
		goto b1
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ao
	if aT == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	if g == 0 {
		goto Q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto Q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if f == 0 {
		i = Y
		d = b
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		i = Y
		d = b
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		i = Y
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = Y
	d = b
	goto a
bm:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto aO
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto av
bU:
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = db + 1
b2:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dc + 1
b3:
	hK = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	ao = K
	f = hK
	g = bQ
	goto bV
k:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == dG {
		goto R
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dH {
		goto R
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dI
	if dI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if D == dJ {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+88))
	hW = m.G35
	if ar != 0 {
		goto b4
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	dR = aW
b5:
	dS = 0
	x = dR
	e = dS
	ad = dS
	aZ = 1
T:
	dV = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[168])))
	bX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[169])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bX, h8)
	a = m.M
	if as == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		y = as
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dW + 1
	y = as
aP:
	ic = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[175])))
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d0 == 0 {
		goto b7
	}
	ie = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, y, dZ)
	a = m.M
	h = ie
b8:
	if h != 0 {
		goto b9
	}
	S = 260
	T = y
	goto s
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	D = dF
	goto k
aQ:
	dF = 0
	goto aL
bW:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ca
	}
	hN = m.G8
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dg, hO)
	a = m.M
	if hP == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dh = Fn8784(m, bR)
	a = m.M
	if dh == 0 {
		goto aQ
	}
	w = dh
	goto aK
bX:
	hT = m.Env.PyObject_GetAttr(m, w, di)
	a = m.M
	s = hT
	goto bY
bZ:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm + 1
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto aR
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	dq = 4
	aq = aS
	X = aR
	dr = b + 80
	goto b0
b1:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == Z {
		D = Z
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dD {
		D = Z
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dE
	if dE != 0 {
		D = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	D = Z
	goto k
aS:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dT + 1
cd:
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bW = 0
	if ac != 0 {
		goto ce
	}
	x = 0
	e = ab
	ad = aa
	aZ = bW
	goto T
cf:
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	aa = ar
	goto aS
b4:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	if L == E {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if dM&67108864 == 0 {
		goto cg
	}
	hY = Fn8785(m, L, E)
	a = m.M
	bV = hY
aT:
	if bV != 0 {
		goto t
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	aX = h6
ch:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if aX != 0 {
		aa = aX
		goto aS
	}
	dR = aY
	goto b5
cg:
	hZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+84))
	if -1 < h0 {
		goto u
	}
	if -1 < dM {
		goto u
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if h1&1073741824 == 0 {
		goto u
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if h2&64 == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bS == 0 {
		goto ci
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dN < 1 {
		goto cf
	}
	bT = bS + 16
	dO = dN
cj:
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if h3 == E {
		goto t
	}
	dP = dO + -1
	if dP == 0 {
		aX = ar
		goto ch
	}
	bT = bT + 4
	dO = dP
	goto cj
u:
	h5 = m.Env.PyErr_GivenExceptionMatches(m, L, E)
	a = m.M
	bV = h5
	goto aT
ci:
	bU = L
ck:
	if bU == 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if dQ == E {
		goto t
	}
	bU = dQ
	goto ck
cl:
	h4 = m.G30
	bV = base.B2i32(E == h4)
	goto aT
ce:
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		x = ac
		e = ab
		ad = aa
		aZ = bW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU + 1
	x = ac
	e = ab
	ad = aa
	aZ = bW
	goto T
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto cm
	}
	h9 = m.G8
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dX, ia)
	a = m.M
	if ib == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	dY = Fn8784(m, bX)
	a = m.M
	if dY == 0 {
		goto aJ
	}
	y = dY
	goto aP
b7:
	ig = m.Env.PyObject_GetAttr(m, y, dZ)
	a = m.M
	h = ig
	goto b8
b9:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto aU
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if e == h {
		a1 = 1
		goto U
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto V
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ij&64 == 0 {
		goto V
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if -1 < d3 {
		goto aV
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if il&64 == 0 {
		goto aV
	}
	d4 = 1
	if e == h {
		at = d4
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bY == 0 {
		goto cn
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if 1 <= d5 {
		goto co
	}
	d9 = 0
cp:
	a1 = d9
U:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto aW
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	if aZ != 0 {
		goto aX
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if iu == x {
		goto aX
	}
	iv = m.Env.PyException_SetTraceback(m, ad, x)
	a = m.M
aX:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ad
	if a2 == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if e == 0 {
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto X
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if x == 0 {
		goto Y
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if a1 != 0 {
		goto cq
	}
	S = 251
	T = a3
	goto s
V:
	it = m.Env.PyErr_GivenExceptionMatches(m, e, h)
	a = m.M
	a1 = it
	goto U
aV:
	if d3&67108864 == 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= b2 {
		goto cr
	}
	b8 = 0
aY:
	a1 = b8
	goto U
l:
	d9 = at
	goto cp
cn:
	b1 = e
cs:
	if b1 == 0 {
		goto ct
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if d8 != h {
		b1 = d8
		goto cs
	}
	at = d4
	goto l
co:
	bZ = bY + 16
	b0 = d5 + -1
cu:
	d6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d7 = base.B2i32(d6 == h)
	if d6 == h {
		at = d7
		goto l
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 + -1
		goto cu
	}
	at = d7
	goto l
ct:
	im = m.G30
	at = base.B2i32(h == im)
	goto l
cr:
	b3 = h + 16
	ea = b2
cv:
	in = *(*int32)(unsafe.Add(a, uint32(b3)))
	if e == in {
		goto cw
	}
	eb = ea + -1
	if eb != 0 {
		b3 = b3 + 4
		ea = eb
		goto cv
	}
	b4 = 0
cx:
	ae = *(*int32)(unsafe.Add(a, uint32(h+16+b4<<2)))
	io = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+84))
	if -1 < ip {
		goto m
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if iq&64 == 0 {
		goto m
	}
	a0 = 1
	if e == ae {
		au = a0
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if b5 == 0 {
		goto cy
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if ec < 1 {
		goto m
	}
	b6 = b5 + 16
	ed = ec
cz:
	ir = *(*int32)(unsafe.Add(a, uint32(b6)))
	if ir == ae {
		au = a0
		goto n
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	b6 = b6 + 4
	ed = ee
	goto cz
cw:
	b8 = 1
	goto aY
n:
	b8 = au
	goto aY
cA:
	au = 0
	goto n
m:
	eg = b4 + 1
	if eg != b2 {
		b4 = eg
		goto cx
	}
	goto cA
cy:
	b7 = e
cB:
	if b7 == 0 {
		goto cC
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if ef != ae {
		b7 = ef
		goto cB
	}
	au = a0
	goto n
cC:
	is = m.G30
	if ae == is {
		au = a0
		goto n
	}
	goto m
cq:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ep
	if a4 == ep {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	es = *(*int32)(unsafe.Add(a, uint32(k)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ao
	if a5 == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if g == 0 {
		goto ab
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if f == 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto h
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
bn:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aZ
	}
	iy = m.G8
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eB, iz)
	a = m.M
	if iA != 0 {
		goto cD
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eC
	ak = 263
	al = eC
	goto e
aZ:
	ca = Fn8784(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	if ca != 0 {
		z = ca
		goto bp
	}
	ak = 263
	al = 0
	goto e
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
bq:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eD <= eE {
		eF = eE
		goto br
	}
	p = 263
	q = eD
	r = 0
	goto c
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = a6
	if bl == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cz = 0
	if l == cz {
		p = aE
		q = aF
		r = cz
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ga {
		p = aE
		q = aF
		r = cz
		goto c
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gb
	cA = 0
	if gb == cA {
		gL = aE
		gM = aF
		gN = l
		gO = cA
		goto aD
	}
	p = aE
	q = aF
	r = cA
	goto c
ae:
	aE = 266
	aF = F
	goto a0
d:
	fP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[168])))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[173])))
	jh = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cv, jh)
	a = m.M
	if aC == 0 {
		goto cE
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fQ + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	G = aC
cG:
	jl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jm = m.G32
	if jl == jm {
		goto cH
	}
	fX = b + 80 | 4
	aD = G
	ai = 0
	fY = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	cy = Fn8777(m, aD, fX, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	if ai == 0 {
		goto af
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fZ {
		goto af
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f0
	if f0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	f1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f3
	if cy != 0 {
		i = cy
		d = b
		goto a
	}
	f4 = f3
cJ:
	ak = 273
	al = f4
	goto e
bu:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eK + 1
cK:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eL {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eL + 1
cL:
	iJ = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	a6 = N
	l = iJ
	n = cd
	goto bv
f:
	F = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	if F != 0 {
		goto cM
	}
	fe = 0
	B = fe
	c = fe
ag:
	fh = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[168])))
	cj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[171])))
	iX = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cj, iX)
	a = m.M
	if az == 0 {
		goto cN
	}
	fi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fi {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fi + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Q = az
cP:
	i1 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[176])))
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fl == 0 {
		goto cQ
	}
	i3 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, Q, fk)
	a = m.M
	j = i3
cR:
	if j == 0 {
		goto ae
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fm {
		goto a2
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fn
	if fn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	i5 = m.G35
	if c == j {
		aB = be
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(i5)))
	if c == R {
		aB = be
		goto v
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto a3
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i8&64 == 0 {
		goto a3
	}
	if R == 0 {
		goto cS
	}
	aA = 1
	if c == R {
		o = aA
		goto b
	}
	if c == j {
		o = aA
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cl != 0 {
		goto cT
	}
	cm = c
cU:
	if cm == 0 {
		goto cV
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fo != R {
		cm = fo
		goto cU
	}
	o = aA
b:
	bf = o
ah:
	aB = base.B2i32(bf == 0)
v:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto a4
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	if F == 0 {
		goto a5
	}
	je = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if je == B {
		goto a5
	}
	jf = m.Env.PyException_SetTraceback(m, F, B)
	a = m.M
a5:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = F
	if bg == 0 {
		goto ai
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ai:
	if c == 0 {
		goto aj
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto aj
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fC
	if fC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if B == 0 {
		goto ak
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto ak
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	if aB == bh {
		goto cW
	}
	aE = 265
	aF = bh
	goto a0
bw:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cX
	}
	iM = m.G8
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, eP, iN)
	a = m.M
	if iO == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	cf = Fn8784(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	if cf == 0 {
		goto f
	}
	O = cf
	goto by
bz:
	iS = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	A = iS
	goto bA
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
bB:
	af = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eV + 1
cY:
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eW {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eW + 1
cZ:
	cg = 4
	ch = b + 80
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	P = ax
	a7 = af
	a8 = cg
	a9 = ch
	goto y
bC:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fa {
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fb
	if fb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto i
cM:
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	ff = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ff {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ff + 1
c0:
	ah = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah == 0 {
		B = 0
		c = ag
		goto ag
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fg {
		B = ah
		c = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fg + 1
	B = ah
	c = ag
	goto ag
cN:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto a6
	}
	iY = m.G8
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, fj, iZ)
	a = m.M
	if i0 != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto ae
a6:
	ck = Fn8784(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	if ck == 0 {
		goto ae
	}
	Q = ck
	goto cP
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
cQ:
	i4 = m.Env.PyObject_GetAttr(m, Q, fk)
	a = m.M
	j = i4
	goto cR
a3:
	jc = m.Env.PyErr_GivenExceptionMatches(m, c, R)
	a = m.M
	if jc != 0 {
		aB = be
		goto v
	}
	jd = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	aB = base.B2i32(jd == 0)
	goto v
cS:
	fs = 1
	if c == j {
		o = fs
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cr == 0 {
		goto c2
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if 1 <= ft {
		goto c3
	}
	bf = 0
	goto ah
cV:
	i9 = m.G30
	if R == i9 {
		o = aA
		goto b
	}
	cq = c
c4:
	if cq == 0 {
		goto c5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fr != j {
		cq = fr
		goto c4
	}
	o = aA
	goto b
cT:
	fp = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if !(1 <= fp) {
		bf = 0
		goto ah
	}
	cn = cl + 16
	co = fp + -1
c6:
	fq = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = base.B2i32(fq == R) | base.B2i32(fq == j)
	if cp != 0 {
		o = cp
		goto b
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto c6
	}
	o = cp
	goto b
c5:
	ja = m.G30
	bf = base.B2i32(j == ja)
	goto ah
c2:
	cu = c
c7:
	if cu == 0 {
		goto c8
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if fw != j {
		cu = fw
		goto c7
	}
	o = fs
	goto b
c3:
	cs = cr + 16
	ct = ft + -1
c9:
	fu = *(*int32)(unsafe.Add(a, uint32(cs)))
	fv = base.B2i32(fu == j)
	if fu == j {
		o = fv
		goto b
	}
	if ct != 0 {
		cs = cs + 4
		ct = ct + -1
		goto c9
	}
	o = fv
	goto b
c8:
	jb = m.G30
	o = base.B2i32(j == jb)
	goto b
cW:
	bi = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = fF
	if bi == fF {
		goto al
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fG {
		goto al
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fH
	if fH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
al:
	fI = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = a6
	if bj == 0 {
		goto am
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		goto am
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fK
	if fK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
am:
	if n == 0 {
		goto an
	}
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto an
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if l == 0 {
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
cE:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto a7
	}
	ji = m.G8
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, fR, jj)
	a = m.M
	if jk != 0 {
		goto da
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	f4 = fS
	goto cJ
a7:
	cw = Fn8784(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	if cw != 0 {
		G = cw
		goto cG
	}
	ak = 273
	al = 0
	goto e
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cH:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fT {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fT + 1
db:
	fU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fU {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fU + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto a8
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	fX = b + 80
	aD = bk
	ai = cx
	fY = 4
	goto cI
L:
	S = 259
	T = 0
	goto s
bO:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto dd
	}
	jp = m.G8
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, gd, jq)
	a = m.M
	if jr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	ge = Fn8784(m, cB)
	a = m.M
	if ge == 0 {
		goto L
	}
	C = ge
	goto aE
bP:
	cC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gf {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gf + 1
de:
	gg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gg {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gg + 1
df:
	gh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gh {
		goto a9
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gi
	if gi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	gj = 4
	aH = cC
	aj = cD
	gk = b + 80
	goto bQ
}
func Fn9607(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, ii, b, c7, ak, ij, cf, C, ik, c8, aH, c9, bb, da, il, D int32
	var E, x, im, db, in, dc, io, ip, y, iq, dd, ir, de, is, it, cg int32
	var df, dg, ch, dh, di, dj, dk, dl, dm, dn, do, aI, iu, iv, iw, ci int32
	var bc, dp, ix, dq, iy, iz, cj, dr, iA, iB, iC, ck, ds, iD, bd, iE int32
	var iF, aJ, iG, dt, du, aK, iH, iI, iJ, al, iK, iL, iM, iN, iO, iP int32
	var c, dv, iQ, cl, iR, aL, dw, dx, iS, iT, iU, dy, cm, S, iV, dz int32
	var iW, dA, iX, iY, l, dB, dC, dD, dE, iZ, i0, am, dF, cn, dG, dH int32
	var dI, co, dJ, dK, cp, i1, dL, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, aM, dM, jd, cq, je, aN, dN, dO, jf, jg, jh, dP, cr, dQ int32
	var dR, dS, cs, dT, dU, dV, ji, be, jj, u, dW, dX, dY, jk, jl, jm int32
	var dZ, ct, d0, d1, jn, jo, jp, d2, cu, d3, d4, jq, cv, d5, d6, d7 int32
	var jr, an, d8, js, jt, d9, ao, ea, eb, ec, ap, ed, z, h, ee, ef int32
	var eg, ju, jv, jw, jx, eh, ei, bf, ej, bg, jy, cw, F, jz, ek, aO int32
	var el, bh, em, jA, aq, aP, aQ, en, jB, cx, jC, aR, eo, ep, jD, jE int32
	var jF, eq, cy, er, es, et, eu, T, jG, ev, jH, ew, jI, jJ, n, ex int32
	var ey, ez, eA, eB, eC, jK, jL, jM, jN, A, eD, eE, eF, jO, eG, jP int32
	var eH, jQ, jR, bi, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, j, i, eR int32
	var eS, eT, jS, cz, jT, aS, eU, eV, jU, jV, jW, cA, cB, eW, U, jX int32
	var eX, jY, eY, jZ, j0, v, cC, eZ, e0, e1, e2, j1, j2, ar, as, e3 int32
	var e4, cD, e5, e6, bj, V, G, bk, d, e7, e8, e9, fa, fb, fc, j3 int32
	var fd, j4, fe, j5, j6, ff, fg, fh, fi, cE, j7, fj, j8, aT, j9, ka int32
	var kb, kc, cF, kd, fk, ke, kf, H, cG, kg, fl, kh, fm, ki, kj, w int32
	var fn, fo, kk, kl, at, au, fp, fq, cH, fr, fs, bl, W, bm, aU, aV int32
	var ft, fu, aW, fv, fw, km, kn, I, cI, ko, fx, kp, fy, kq, kr, bn int32
	var fz, fA, cJ, cK, cL, fB, fC, bo, av, ks, kt, cM, ku, kv, kw, fD int32
	var fE, kx, J, ky, kz, kA, kB, kC, kD, bp, fF, fG, fH, kE, kF, kG int32
	var cN, fI, fJ, bq, kH, kI, kJ, kK, kL, kM, kN, aX, kO, kP, aw, kQ int32
	var cO, cP, fK, fL, fM, kR, K, fN, kS, kT, ax, fO, fP, fQ, fR, kU int32
	var fS, fT, fU, kV, L, N, O, br, kW, P, kX, kY, kZ, k0, k1, k2 int32
	var k3, cQ, fV, aY, k4, k5, k6, cR, X, fW, k7, k8, bs, k9, fX, ay int32
	var fY, fZ, bt, la, Q, f0, lb, lc, az, f1, f2, f3, f4, f5, cS, ld int32
	var f6, f7, f8, aZ, a0, bu, bv, bw, le, lf, lg, cT, o, p, q, r int32
	var s, t, bx, aA, by, bz, bA, cU, bB, aB, Y, bC, f9, ga, gb, bD int32
	var gc, gd, ge, bE, gf, gg, gh, gi, gj, bF, gk, gl, gm, bG, gn, gp int32
	var gq, bH, gr, gs, gt, B, lh, cV, li, gu, gv, cW, gw, a1, gx, cX int32
	var gy, gz, gA, gB, aC, lj, cY, Z, lk, gC, cZ, gD, c0, gE, ll, aa int32
	var ab, ac, gF, lm, c1, ln, a2, gG, gH, lo, lp, lq, c2, gI, lr, ls int32
	var lt, lu, c3, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, c4, gS, gT, gU int32
	var lv, ad, lw, lx, ly, lz, lA, bI, gV, gW, gX, gY, bJ, lB, bK, bL int32
	var gZ, g0, g1, g2, g3, g4, aD, bM, bN, lC, lD, bO, g5, g6, g7, g8 int32
	var g9, ha, aE, hb, bP, lE, bQ, bR, hc, hd, he, hf, hg, hh, bS, hi int32
	var hj, hk, bT, hl, hm, hn, bU, ho, hp, bV, a3, hq, hr, hs, ht, lF int32
	var lG, lH, lI, a4, c5, hu, hv, aF, hw, hx, hy, hz, hA, hB, hC, ae int32
	var hD, lJ, lK, lL, hE, hF, bW, bX, hG, hH, hI, bY, lM, R, hJ, lN int32
	var lO, aG, hK, hL, hM, hN, hO, hP, hQ, hR, e, f, g, bZ, a5, a6 int32
	var a7, a8, a9, b0, ba, b1, hS, hT, b2, hU, hV, b3, hW, hX, b4, hY int32
	var hZ, b5, h0, h1, b6, h2, h3, h4, c6, b7, b8, b9, ca, cb, cc, cd int32
	var h5, h6, af, ce, ag, ah, ai, aj, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih int32
	_ = lD
	k = 0
	ii = m.G0
	b = ii - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	c7 = 4
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	cf = ij
a5:
	C = *(*int32)(unsafe.Add(a, uint32(cf)))
	if C == 0 {
		goto a6
	}
	ik = m.G5
	if C != ik {
		goto a7
	}
a6:
	c8 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if c8 != 0 {
		cf = c8
		goto a5
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	D = aH
	E = aH
	x = aH
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	im = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[177])))
	in = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dc == 0 {
		goto a9
	}
	io = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, l0, db)
	a = m.M
	y = io
ba:
	if y == 0 {
		goto af
	}
	iq = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[178])))
	ir = *(*int32)(unsafe.Add(a, uint32(y)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if de == 0 {
		goto bb
	}
	is = m.T0[de].(func(*base.Module, int32, int32) int32)(m, y, dd)
	a = m.M
	cg = is
bc:
	if cg == 0 {
		goto af
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto ag
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ch
	if E == ch {
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dh {
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = di
	if di != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if D == dj {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dm
	if x == dm {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto i
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c = cg
bd:
	dv = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[179])))
	cl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[180])))
	iR = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cl, iR)
	a = m.M
	if aL == 0 {
		goto be
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	S = aL
bg:
	iV = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[181])))
	iW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if dA == 0 {
		goto bh
	}
	iX = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, S, dz)
	a = m.M
	l = iX
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	dB = 108
	if l != 0 {
		goto bj
	}
	e = 0
	f = c
	g = dB
a:
	bZ = 0
	a5 = bZ
	a6 = bZ
	a7 = e
	a8 = f
	a9 = bZ
	b0 = g
	ba = bZ
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == 0 {
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hS {
		goto k
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hT
	if hT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 == 0 {
		goto l
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hU {
		goto l
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hV
	if hV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b3 == 0 {
		goto m
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hW {
		goto m
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hX
	if hX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 == 0 {
		goto n
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hY {
		goto n
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hZ
	if hZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b5 == 0 {
		goto o
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h0 {
		goto o
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h1
	if h1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b6 == 0 {
		goto p
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h2 {
		goto p
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = h3
	if h3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	h4 = m.G1
	Fn9548(m, h4+70076, b0, h4+3632)
	a = m.M
	c6 = 0
	if a8 == c6 {
		af = a5
		ce = c6
		ag = a6
		ah = a7
		ai = a9
		aj = ba
		goto q
	}
	b7 = a5
	b8 = c6
	b9 = a6
	ca = a7
	cb = a8
	cc = a9
	cd = ba
bk:
	h5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h5 {
		af = b7
		ce = b8
		ag = b9
		ah = ca
		ai = cc
		aj = cd
		goto q
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h6
	if h6 != 0 {
		af = b7
		ce = b8
		ag = b9
		ah = ca
		ai = cc
		aj = cd
		goto q
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	af = b7
	ce = b8
	ag = b9
	ah = ca
	ai = cc
	aj = cd
q:
	if af == 0 {
		goto r
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h7 {
		goto r
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h8
	if h8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if ag == 0 {
		goto s
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h9 {
		goto s
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ia
	if ia != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if ai == 0 {
		goto t
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ib {
		goto t
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ic
	if ic != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if aj == 0 {
		goto u
	}
	id = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < id {
		goto u
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ie
	if ie != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ig {
		goto v
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ih
	if ih != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	m.G0 = b + 80
	return ce
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c9 + 1
bl:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	da = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < da {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = da + 1
bm:
	il = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	E = bb
	x = il
	goto a8
a9:
	ip = m.Env.PyObject_GetAttr(m, l0, db)
	a = m.M
	y = ip
	goto ba
af:
	Fn9536(m, y)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn9536(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	iu = m.G4
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn9547(m, ak, iv)
	a = m.M
	if iw != 0 {
		goto bn
	}
	Fn9552(m, ak, E, D, x)
	a = m.M
	e = 0
	f = aI
	g = 101
	goto a
bb:
	it = m.Env.PyObject_GetAttr(m, y, dd)
	a = m.M
	cg = it
	goto bc
bn:
	ci = m.G1
	Fn9548(m, ci+70076, 101, ci+3632)
	a = m.M
	Fn9549(m, ak, b+60, b+64, b+56)
	a = m.M
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9544(m, bc, b+52, b+48, b+44)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[182])))
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dq == 0 {
		goto bo
	}
	iy = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, l0, dp)
	a = m.M
	cj = iy
bp:
	if cj != 0 {
		goto bq
	}
	dr = 0
	Fn9536(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dr
	iA = m.G4
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = Fn9547(m, bc, iB)
	a = m.M
	if iC != 0 {
		goto br
	}
	aK = 104
d:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9552(m, bc, iH, iI, iJ)
	a = m.M
	Fn9552(m, ak, E, D, x)
	a = m.M
	e = 0
	f = aI
	g = aK
	goto a
bo:
	iz = m.Env.PyObject_GetAttr(m, l0, dp)
	a = m.M
	cj = iz
	goto bp
bq:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	iK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9536(m, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	iL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9536(m, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	iM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9536(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	iN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9536(m, iN)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9536(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	iP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9536(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	Fn9552(m, ak, E, D, x)
	a = m.M
	c = cj
	goto bd
br:
	ck = m.G1
	Fn9548(m, ck+70076, 104, ck+3632)
	a = m.M
	Fn9549(m, bc, b+40, b+36, b+32)
	a = m.M
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	iD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iD
	bd = 106
	iE = m.G26
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	aJ = Fn9551(m, iF, b+4, -2147483647)
	a = m.M
	if aJ == ds {
		aK = bd
		goto d
	}
	iG = m.G5
	Fn9600(m, aJ, iG)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		aK = bd
		goto d
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		aK = bd
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aK = bd
	goto d
be:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ah
	}
	iS = m.G8
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, dx, iT)
	a = m.M
	if iU != 0 {
		goto bs
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
	e = dy
	f = c
	g = 108
	goto a
ah:
	cm = Fn9555(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	if cm != 0 {
		S = cm
		goto bg
	}
	e = 0
	f = c
	g = 108
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bh:
	iY = m.Env.PyObject_GetAttr(m, S, dz)
	a = m.M
	l = iY
	goto bi
bj:
	dC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dE + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	am = m.Env.PyObject_VectorcallMethod(m, i0, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if dF < 1073741824 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
w:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co
	if am == co {
		e = co
		f = c
		g = dB
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if am == l0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = m.G15
	if cp != i1 {
		goto bw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = c
by:
	hD = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	lL = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	hF = Fn9612(m, b, lL+26, hE<<25>>31+int32(uint32(hE)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hF
	bW = 0
	bX = 109
	if hF == bW {
		e = bW
		f = c
		g = bX
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hG {
		goto ak
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hH
	if hH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ak:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	bY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	lM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if R == 0 {
		e = bW
		f = c
		g = bX
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ + 1
bz:
	lN = m.G3
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	aG = m.Env.PyObject_Vectorcall(m, lO, b+24, int32(-2147483647), R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn9536(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hK {
		goto al
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hL
	if hL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hM {
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hN
	if hN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hO
	if aG == hO {
		e = bW
		f = c
		g = bX
		goto a
	}
	Fn9600(m, aG, 0)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hP {
		goto an
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hQ
	if hQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
an:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hR
	e = hR
	f = c
	g = bX
	goto a
bu:
	cn = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dH = cn
bB:
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dI
	if dI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto w
bA:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG
	goto bB
bv:
	dM = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[179])))
	cq = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[188])))
	je = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cq, je)
	a = m.M
	if aN == 0 {
		goto bC
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dN + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	dQ = aN
bE:
	dR = 0
	dS = m.Env.PySequence_Contains(m, dQ, c)
	a = m.M
	if dS < dR {
		dX = dR
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dV = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[179])))
	be = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[188])))
	jj = *(*int32)(unsafe.Add(a, uint32(be)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ji, be, jj)
	a = m.M
	if dS != 1 {
		goto bF
	}
	if u == 0 {
		goto bG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dW {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dW + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	a3 = u
bI:
	hq = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+52))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if hs == 0 {
		goto aq
	}
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	if ht == 0 {
		goto aq
	}
	lF = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, a3, c)
	a = m.M
	a4 = lF
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	if a4 == 0 {
		goto as
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hu {
		goto at
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hv
	if hv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
at:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	hw = aF
	hx = a4
	hy = b + 64
	hz = aF
	hA = aF
	hB = aF
	hC = aF
bJ:
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	b7 = hC
	b8 = hx
	b9 = hz
	ca = hA
	cb = c
	cc = hB
	cd = hw
	goto bk
bw:
	i2 = m.G11
	if cp != i2 {
		goto bK
	}
	i3 = m.G11
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+44))
	i5 = m.T0[i4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aM = i5
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aM != 0 {
		ae = aM
		goto by
	}
	e = 0
	f = c
	g = 109
	goto a
bK:
	i6 = m.G12
	if cp == i6 {
		i7 = m.G12
		i8 = *(*int32)(unsafe.Add(a, uint32(i7)+44))
		i9 = m.T0[i8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aM = i9
		goto au
	}
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[189])))
	jc = m.Env.PyObject_Format(m, c, jb)
	a = m.M
	aM = jc
	goto au
as:
	e = 0
	f = c
	g = 111
	goto a
bF:
	if u == 0 {
		goto bL
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d0 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	d3 = u
bN:
	d4 = 0
	jq = m.Env.PyObject_SetItem(m, d3, c, l0)
	a = m.M
	if jq < d4 {
		ed = d4
		goto av
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d5 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d5 {
		goto aw
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = d6
	if d6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		an = c
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
	jr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = jr
bO:
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	d8 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[191])))
	d9 = 0
	ao = m.Env.PyObject_VectorcallMethod(m, jt, b, int32(-2147483646), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if an == d9 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ec = 114
	if ao != 0 {
		goto bP
	}
	ap = 0
	bx = ap
	aA = ap
	by = ap
	bz = ap
	bA = ap
	cU = ec
	bB = ap
ax:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bC == Y {
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f9 {
		goto y
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ga
	if ga != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gb
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bD == gb {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
z:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ge
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bE == ge {
		goto A
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		goto A
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gg
	if gg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gh
	if aA == gh {
		goto B
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gi {
		goto B
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gj
	if gj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF == 0 {
		goto C
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gk {
		goto C
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gl
	if gl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
C:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bG == gm {
		goto D
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gn {
		goto D
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gp
	if gp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
D:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gq
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bH == gq {
		goto E
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gr {
		goto E
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gs
	if gs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
E:
	gt = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	B = *(*int32)(unsafe.Add(a, uint32(gt)))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gt))) = lh
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	if B == cV {
		goto bQ
	}
	li = m.G5
	if B != li {
		goto bR
	}
bQ:
	if B == 0 {
		goto F
	}
	gu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gu {
		goto F
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gv
	if gv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	gy = 0
	gz = gy
	gA = gy
	gB = cV
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	Fn9549(m, aB, b+76, b+72, b+68)
	a = m.M
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cY = lj
bT:
	Z = *(*int32)(unsafe.Add(a, uint32(cY)))
	if Z == 0 {
		goto bU
	}
	lk = m.G5
	if Z != lk {
		goto bV
	}
bU:
	gC = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if gC != 0 {
		cY = gC
		goto bT
	}
	cZ = 0
	aa = cZ
	ab = cZ
	ac = cZ
bW:
	gF = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[179])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[188])))
	ln = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lm, c1, ln)
	a = m.M
	if a2 == 0 {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gG + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	gI = a2
bZ:
	lr = m.Env.PyObject_DelItem(m, gI, c)
	a = m.M
	if -1 < lr {
		goto b0
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gS = lt
	gT = ls
	gU = lu
b1:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9536(m, lv)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	lw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9536(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	lx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9536(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn9536(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9536(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	Fn9536(m, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ly = m.G38
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = Fn9547(m, aC, lz)
	a = m.M
	if lA == ad {
		goto b2
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = gV
	if bI == gV {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
G:
	Fn9552(m, aC, ac, ab, aa)
	a = m.M
e:
	gY = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gY)))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gY))) = lB
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == 0 {
		goto H
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gZ {
		goto H
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g0
	if g0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	if bL == 0 {
		goto I
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g1 {
		goto I
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g2
	if g2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if bK == 0 {
		goto J
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto J
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
J:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN == 0 {
		goto ay
	}
	lC = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if lC == aD {
		goto ay
	}
	lD = m.Env.PyException_SetTraceback(m, bN, aD)
	a = m.M
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = bN
	if bO == 0 {
		goto K
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g5 {
		goto K
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g6
	if g6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	if bM == 0 {
		goto L
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g7 {
		goto L
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g8
	if g8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
L:
	if aD == 0 {
		goto M
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g9 {
		goto M
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ha
	if ha != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	a5 = bx
	a6 = by
	a7 = bz
	a8 = c
	a9 = bA
	b0 = cU
	ba = bB
	goto j
bG:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto az
	}
	jk = m.G8
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, dY, jl)
	a = m.M
	if jm != 0 {
		goto b3
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	e = dZ
	f = c
	g = 111
	goto a
ao:
	e = dX
	f = c
	g = 110
	goto a
bC:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto aA
	}
	jf = m.G8
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, dO, jg)
	a = m.M
	if jh != 0 {
		goto b4
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	e = dP
	f = c
	g = 110
	goto a
aA:
	cr = Fn9555(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	if cr != 0 {
		dQ = cr
		goto bE
	}
	dX = 0
	goto ao
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
az:
	ct = Fn9555(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	if ct != 0 {
		a3 = ct
		goto bI
	}
	goto as
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bP:
	z = 0
	h = Fn9608(m, ao, z, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if h == z {
		bx = z
		aA = z
		by = z
		bz = z
		bA = z
		cU = ec
		bB = z
		goto ax
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	ju = m.G33
	if h == ju {
		goto aC
	}
	jv = m.G34
	if h == jv {
		goto aC
	}
	jw = m.G5
	if h != jw {
		goto b5
	}
aC:
	jx = m.G33
	ej = base.B2i32(h == jx)
b6:
	if ej == 0 {
		goto b7
	}
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	cw = jy
b8:
	F = *(*int32)(unsafe.Add(a, uint32(cw)))
	if F == 0 {
		goto b9
	}
	jz = m.G5
	if F != jz {
		goto ca
	}
b9:
	ek = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if ek != 0 {
		cw = ek
		goto b8
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aq = aO
	aP = aO
	aQ = aO
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	en = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[179])))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[180])))
	jC = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cx, jC)
	a = m.M
	if aR == 0 {
		goto cc
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eo {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eo + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	T = aR
ce:
	jG = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[181])))
	jH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if ew == 0 {
		goto cf
	}
	jI = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, T, ev)
	a = m.M
	n = jI
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	if n != 0 {
		goto ch
	}
	br = 0
N:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9536(m, kW)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	kX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9536(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	kY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9536(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn9536(m, P)
	a = m.M
	Fn9536(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9536(m, kZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9536(m, k0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	k1 = m.G38
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = Fn9547(m, bg, k2)
	a = m.M
	if k3 != 0 {
		goto ci
	}
	aZ = P
	a0 = 117
f:
	bu = aZ
	bv = 0
	bw = a0
O:
	le = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9552(m, bg, le, lf, lg)
	a = m.M
	cT = 0
	o = bu
	p = bv
	q = cT
	r = cT
	s = bw
	t = cT
b:
	bx = h
	aA = o
	by = p
	bz = q
	bA = r
	cU = s
	bB = t
	goto ax
av:
	e = ed
	f = c
	g = 112
	goto a
bL:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aD
	}
	jn = m.G8
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, d1, jo)
	a = m.M
	if jp != 0 {
		goto cj
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	e = d2
	f = c
	g = 112
	goto a
aD:
	cu = Fn9555(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	if cu != 0 {
		d3 = cu
		goto bN
	}
	ed = 0
	goto av
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b5:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if eh <= ei {
		ej = ei
		goto b6
	}
	bf = 0
	o = eh
	p = bf
	q = bf
	r = bf
	s = 115
	t = bf
	goto b
P:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eR + 1
ck:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[179])))
	cz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[192])))
	jT = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jS, cz, jT)
	a = m.M
	if aS == eS {
		goto cl
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eU {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eU + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	U = aS
cn:
	jX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[193])))
	jY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if eY == 0 {
		goto co
	}
	jZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, U, eX)
	a = m.M
	v = jZ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	cC = 126
	if v != 0 {
		goto cq
	}
	eZ = 0
	o = eZ
	p = j
	q = eZ
	r = i
	s = cC
	t = l0
	goto b
b7:
	er = 0
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		j = er
		i = es
		goto P
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	j = er
	i = eu
	goto P
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = el + 1
cr:
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	em = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < em {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = em + 1
cs:
	jA = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aq = jA
	aP = F
	aQ = bh
	goto cb
cc:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aE
	}
	jD = m.G8
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, ep, jE)
	a = m.M
	if jF != 0 {
		goto ct
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eq
	br = eq
	goto N
aE:
	cy = Fn9555(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	if cy != 0 {
		T = cy
		goto ce
	}
	br = 0
	goto N
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cf:
	jJ = m.Env.PyObject_GetAttr(m, T, ev)
	a = m.M
	n = jJ
	goto cg
ch:
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ex {
		goto aF
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ey
	if ey != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+52))
	eB = *(*int32)(unsafe.Add(a, uint32(ez)+56))
	if eB == 0 {
		goto aG
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto aG
	}
	jK = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, n, h)
	a = m.M
	A = jK
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if A == 0 {
		br = n
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto aI
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	if eE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	jO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[194])))
	jP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if eH == eF {
		goto cu
	}
	jQ = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, A, eG)
	a = m.M
	bi = jQ
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	if bi != 0 {
		goto cw
	}
	bu = 0
	bv = A
	bw = 122
	goto O
aG:
	if eA == 0 {
		goto cx
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if jL != 0 {
		jM = Fn9609(m, n, h)
		a = m.M
		A = jM
		goto aH
	}
cx:
	jN = Fn9610(m, n, h)
	a = m.M
	A = jN
	goto aH
cu:
	jR = m.Env.PyObject_GetAttr(m, A, eG)
	a = m.M
	bi = jR
	goto cv
cw:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	if aQ == eI {
		goto Q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL
	if aP == eL {
		goto R
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto R
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	if aq == eO {
		goto S
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto S
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eQ
	if eQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = A
	i = bi
	goto P
cl:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto aJ
	}
	jU = m.G8
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, eV, jV)
	a = m.M
	if jW != 0 {
		goto cy
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	o = cA
	p = j
	q = cA
	r = i
	s = 126
	t = l0
	goto b
aJ:
	cB = Fn9555(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB != 0 {
		U = cB
		goto cn
	}
	eW = 0
	o = eW
	p = j
	q = eW
	r = i
	s = 126
	t = l0
	goto b
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
co:
	j0 = m.Env.PyObject_GetAttr(m, U, eX)
	a = m.M
	v = j0
	goto cp
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e0 {
		goto aK
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e1
	if e1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j2 = m.G32
	if j1 == j2 {
		goto cz
	}
	bj = b | c7
	V = v
	G = e2
	bk = -2147483645
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	d = Fn9551(m, V, bj, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if G == 0 {
		goto U
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e7 {
		goto U
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e8
	if e8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto aL
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if d != 0 {
		goto cA
	}
	o = e9
	p = j
	q = 0
	r = i
	s = cC
	t = l0
	goto b
cz:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e3 + 1
cB:
	e4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e4 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e4 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	cD = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e5 {
		bj = b
		V = as
		G = ar
		bk = cD
		goto T
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e6
	if e6 != 0 {
		bj = b
		V = as
		G = ar
		bk = cD
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bj = b
	V = as
	G = ar
	bk = cD
	goto T
cA:
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fc + 1
cD:
	j3 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[177])))
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(j4)+76))
	if fe == 0 {
		goto cE
	}
	j5 = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, l0, fd, d)
	a = m.M
	ff = j5
cF:
	fg = 0
	if ff < fg {
		L = fg
		N = d
		O = cC
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fh {
		goto aM
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fi
	if fi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aM:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	j7 = m.G5
	if d != j7 {
		goto cG
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fj
	j8 = m.G1
	aT = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aT != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	j9 = m.G5
	o = fj
	p = j
	q = j9
	r = i
	s = 128
	t = l0
	goto b
cE:
	j6 = m.Env.PyObject_SetAttr(m, l0, fd, d)
	a = m.M
	ff = j6
	goto cF
c:
	o = L
	p = j
	q = N
	r = i
	s = O
	t = l0
	goto b
aN:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[195])))
	aw = m.Env.PyUnicode_Concat(m, kP, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	kQ = m.G5
	cO = 0
	cP = 128
	if aw == cO {
		L = cO
		N = kQ
		O = cP
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fK {
		goto aO
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fL
	if fL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	fM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM
	kR = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	if K == 0 {
		goto cI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fN {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fN + 1
cJ:
	kS = m.G70
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	ax = m.Env.PyObject_Vectorcall(m, kT, b+4, int32(-2147483647), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	Fn9536(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto aQ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ax != 0 {
		goto cK
	}
cI:
	kU = m.G5
	o = cO
	p = j
	q = kU
	r = i
	s = cP
	t = l0
	goto b
cG:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fk
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[192])))
	H = Fn9545(m, kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	cG = 129
	if H == fk {
		L = cE
		N = d
		O = cG
		goto c
	}
	kg = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[196])))
	kh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fm == 0 {
		goto cL
	}
	ki = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, H, fl)
	a = m.M
	w = ki
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if w == 0 {
		L = cE
		N = d
		O = cG
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kl = m.G32
	if kk == kl {
		goto cN
	}
	bl = b + c7
	W = w
	bm = -2147483646
	aU = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = Fn9551(m, W, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	Fn9536(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ft {
		goto aS
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fu
	if fu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	if aV == aW {
		L = aW
		N = d
		O = cG
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto aT
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aT:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[180])))
	I = Fn9545(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	cI = 131
	if I == 0 {
		L = aW
		N = d
		O = cI
		goto c
	}
	ko = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[181])))
	kp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fy == 0 {
		goto cO
	}
	kq = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, I, fx)
	a = m.M
	bn = kq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	if bn == 0 {
		L = aW
		N = d
		O = cI
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto aU
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	cK = Fn9611(m, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	if cK == cJ {
		L = cJ
		N = d
		O = cI
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fB {
		goto aV
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = fC
	if fC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9544(m, av, b+48, b+44, b+68)
	a = m.M
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[188])))
	cM = Fn9545(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	if cM == bo {
		fD = bo
		fE = bo
		goto cQ
	}
	ku = m.Env.PyObject_DelItem(m, cM, c)
	a = m.M
	if -1 < ku {
		goto cR
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fD = kv
	fE = kw
cQ:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9536(m, kx)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	ky = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9536(m, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	Fn9536(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	Fn9536(m, J)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9536(m, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Fn9536(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	kA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9536(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	kB = m.G38
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = Fn9547(m, av, kC)
	a = m.M
	if kD == J {
		goto cS
	}
	bp = *(*int32)(unsafe.Add(a, uint32(av)+88))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = fF
	if bp == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9552(m, av, kE, kF, kG)
	a = m.M
cT:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hw = l0
	hx = kK
	hy = b + 52
	hz = j
	hA = d
	hB = i
	hC = h
	goto bJ
cH:
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[189])))
	kb = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kc = m.G15
	if kb == kc {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
		aX = aT
		goto aN
	}
	cF = Fn9599(m, aT, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	kd = m.G5
	if cF != 0 {
		aX = cF
		goto aN
	}
	o = 0
	p = j
	q = kd
	r = i
	s = 128
	t = l0
	goto b
cL:
	kj = m.Env.PyObject_GetAttr(m, H, fl)
	a = m.M
	w = kj
	goto cM
cN:
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fp {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fp + 1
cU:
	fq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fq {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fq + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	cH = 3
	fr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fr {
		bl = b
		W = au
		bm = cH
		aU = at
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fs
	if fs != 0 {
		bl = b
		W = au
		bm = cH
		aU = at
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bl = b
	W = au
	bm = cH
	aU = at
	goto V
cO:
	kr = m.Env.PyObject_GetAttr(m, I, fx)
	a = m.M
	bn = kr
	goto cP
cS:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9552(m, av, kL, kM, kN)
	a = m.M
	a5 = h
	a6 = j
	a7 = d
	a8 = c
	a9 = i
	b0 = 134
	ba = l0
	goto j
cR:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fI {
		goto aW
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fJ
	if fJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aW:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	kH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9536(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	kI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9536(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9536(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	goto cT
cK:
	Fn9600(m, ax, 0)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fS {
		goto aX
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fT
	if fT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aX:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fU
	kV = m.G5
	o = fU
	p = j
	q = kV
	r = i
	s = cP
	t = l0
	goto b
ci:
	cQ = m.G1
	Fn9548(m, cQ+70076, 117, cQ+3632)
	a = m.M
	Fn9549(m, bg, b+56, b+64, b+60)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fV
	aY = m.Env.PyObject_Repr(m, h)
	a = m.M
	if aY == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		aZ = fV
		a0 = 119
		goto f
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[189])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	k6 = m.G15
	if k5 != k6 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	X = aY
cX:
	fW = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	bs = 119
	k9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	ay = Fn9612(m, b, k9+26, fX<<25>>31+int32(uint32(fX)>>2)&7)
	a = m.M
	if ay != 0 {
		goto cY
	}
	aZ = 0
	a0 = bs
	goto f
cW:
	cR = Fn9599(m, aY, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cR
	if cR != 0 {
		X = cR
		goto cX
	}
	aZ = 0
	a0 = 119
	goto f
cY:
	fY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fY {
		goto aY
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fZ
	if fZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	la = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if Q == bt {
		bu = ay
		bv = bt
		bw = bs
		goto O
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f0 + 1
cZ:
	lb = m.G3
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	az = m.Env.PyObject_Vectorcall(m, lc, b+24, int32(-2147483647), Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	f1 = 0
	Fn9536(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f2 {
		goto aZ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f3
	if f3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aZ:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a0:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	if az == cS {
		bu = cS
		bv = bt
		bw = bs
		goto O
	}
	ld = m.G5
	Fn9600(m, az, ld)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a1:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f8
	aZ = f8
	a0 = bs
	goto f
bR:
	cW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gw {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gw + 1
c0:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a1 != 0 {
		goto c1
	}
	cX = 0
a2:
	gz = cW
	gA = cX
	gB = B
	goto bS
c1:
	gx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gx {
		cX = a1
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx + 1
	cX = a1
	goto a2
bV:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gD {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gD + 1
c2:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gE + 1
c3:
	ll = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aa = ll
	ab = Z
	ac = c0
	goto bW
b2:
	Fn9552(m, aC, ac, ab, aa)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hb)))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hb))) = lE
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bP == 0 {
		goto X
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto X
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
X:
	if bR == 0 {
		goto Y
	}
	he = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < he {
		goto Y
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hf
	if hf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if bQ == 0 {
		goto Z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hg {
		goto Z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh
	if hh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Z:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bS == 0 {
		goto aa
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hi {
		goto aa
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hj
	if hj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aa:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hk
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT == hk {
		goto ab
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hl {
		goto ab
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hm
	if hm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ab:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hn
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU == hn {
		goto ac
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ho {
		goto ac
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hp
	if hp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ac:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	a5 = bx
	a6 = by
	a7 = bz
	a8 = c
	a9 = bA
	b0 = 134
	ba = bB
	goto j
a3:
	c4 = 0
	gS = c4
	gT = c4
	gU = c4
	goto b1
bX:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto c4
	}
	lo = m.G8
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, gH, lp)
	a = m.M
	if lq == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	c2 = Fn9555(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2
	if c2 == 0 {
		goto a3
	}
	gI = c2
	goto bZ
b0:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gJ {
		goto a4
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = gK
	if gK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
a4:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gL
	if ac == gL {
		goto ad
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gM {
		goto ad
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gN
	if gN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if ab == 0 {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	if aa == 0 {
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gQ {
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gR
	if gR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
aq:
	if hr == 0 {
		goto c5
	}
	lG = *(*int32)(unsafe.Add(a, uint32(hr)+12))
	if lG != 0 {
		lH = Fn9609(m, a3, c)
		a = m.M
		a4 = lH
		goto ar
	}
c5:
	lI = Fn9610(m, a3, c)
	a = m.M
	a4 = lI
	goto ar
}
