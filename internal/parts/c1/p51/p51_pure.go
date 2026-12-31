//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p50"
	"unsafe"
)

func Fn446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 47243
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bk + 107423
	iv = m.G16
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, bk+106803, c)
	a = m.M
f:
	in = m.G1
	Fn277(m, in+47239, 246, in+2009)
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
	Fn277(m, id+47239, l, id+2009)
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
	Fn277(m, df+47239, 247, df+2009)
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
	ir = Fn411(m, l3, l1+l2<<2, c+56, ch, c+52, l2, cf, iq+47243, ch)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bi + 47243
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bi + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bi + 107423
	is = m.G16
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, bi+106803, c+32)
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
	iF = m.G33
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
	iR = m.G33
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
	i3 = m.G33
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
	jf = m.G33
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
	jr = m.G33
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
	jD = m.G33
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
	jP = m.G33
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
	aI = Fn261(m, a4, ev, ew, ex)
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
	jW = m.G20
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
	eo = Fn278(m, cq)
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
	j8 = m.G33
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
	kh = m.G26
	if A == kh {
		goto aH
	}
	ki = m.G14
	if A == ki {
		goto aH
	}
	kj = m.G5
	if A != kj {
		goto cI
	}
aH:
	kk = m.G26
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
	s = Fn261(m, kt, c+60, -2147483647, cu)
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
	ku = m.G11
	if e3 == ku {
		goto cS
	}
	kv = m.G13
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
	kz = m.G11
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
	kH = m.G33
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
	kB = m.G15
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = Fn276(m, ff, kC)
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
	kQ = m.G26
	if C == kQ {
		goto aQ
	}
	kR = m.G14
	if C == kR {
		goto aQ
	}
	kS = m.G5
	if C != kS {
		goto c5
	}
aQ:
	kT = m.G26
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
	t = Fn261(m, k2, c+60, -2147483647, fB)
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
	k3 = m.G11
	if fE == k3 {
		goto df
	}
	k4 = m.G13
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
	k8 = m.G11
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
	lg = m.G33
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
	la = m.G15
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = Fn276(m, fP, lb)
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
	lp = m.G26
	if E == lp {
		goto aZ
	}
	lq = m.G14
	if E == lq {
		goto aZ
	}
	lr = m.G5
	if E != lr {
		goto ds
	}
aZ:
	ls = m.G26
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
	v = Fn261(m, lB, c+60, -2147483647, gd)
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
	lC = m.G11
	if gg == lC {
		goto dy
	}
	lD = m.G13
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
	lH = m.G11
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
	lP = m.G33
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
	lJ = m.G15
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = Fn276(m, gt, lK)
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
	lY = m.G26
	if G == lY {
		goto a8
	}
	lZ = m.G14
	if G == lZ {
		goto a8
	}
	l4 = m.G5
	if G != l4 {
		goto dN
	}
a8:
	l5 = m.G26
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
	x = Fn261(m, me, c+60, -2147483647, gP)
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
	mf = m.G11
	if gS == mf {
		goto dT
	}
	mg = m.G13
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
	mk = m.G11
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
	ms = m.G33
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
	mm = m.G15
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = Fn276(m, g4, mn)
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
	mB = m.G26
	if I == mB {
		goto bh
	}
	mC = m.G14
	if I == mC {
		goto bh
	}
	mD = m.G5
	if I != mD {
		goto d9
	}
bh:
	mE = m.G26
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
	z = Fn261(m, mN, c+60, -2147483647, hp)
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
	mO = m.G11
	if hs == mO {
		goto ef
	}
	mP = m.G13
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
	mT = m.G11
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
	m1 = m.G33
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
	mV = m.G15
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = Fn276(m, hD, mW)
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
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, jc, b, jd, b7, b8, dq, b9, je, jf, aa, bn, jg, jh, ji, bo int32
	var dr, d, ds, dt, du, jj, ca, jk, aO, dv, bp, jl, jm, jn, dw, dx int32
	var dy, jo, jp, jq, dz, cb, dA, G, jr, js, bq, cc, dB, dC, dD, dE int32
	var av, aP, dF, dG, dH, c, dI, dJ, dK, dL, dM, cd, aQ, jt, ju, jv int32
	var jw, dN, dO, dP, jx, dQ, jy, dR, jz, jA, l, aR, ab, dS, jB, ce int32
	var jC, aS, dT, dU, jD, jE, jF, dV, B, jG, dW, jH, dX, jI, jJ, y int32
	var dY, dZ, jK, jL, br, cf, d0, d1, d2, d3, aT, aw, d4, d5, jM, jN int32
	var z, d6, d7, d8, d9, cg, jO, jP, ea, bs, eb, jQ, ec, jR, jS, jT int32
	var ch, bt, ed, ee, ef, eg, eh, ei, ej, ek, ax, H, jU, ci, ac, jV int32
	var el, cj, em, ck, en, jW, ad, n, o, eo, ep, jX, cl, jY, aU, eq int32
	var er, jZ, j0, j1, cm, cn, co, I, j2, j3, bu, bv, es, et, eu, ev int32
	var ay, aV, ew, ex, k, ey, ez, bw, eA, eB, eC, j4, j5, eD, eE, bx int32
	var eF, j6, eG, by, eH, eI, aW, j7, j8, j9, ka, cp, eJ, eK, kb, kc int32
	var kd, cq, aX, eL, aY, eM, cr, cs, eN, eO, eP, r, eQ, eR, ct, ke int32
	var cu, J, aZ, eS, eT, eU, eV, kf, eW, eX, kg, kh, ki, kj, kk, eY int32
	var eZ, f, e, e0, e1, e2, e3, e4, e5, e6, e7, e8, kl, km, e9, bz int32
	var fa, kn, fb, ko, kp, kq, cv, bA, fc, fd, kr, fe, ks, ff, kt, ku int32
	var s, bB, fg, cw, kv, kw, t, fh, cx, fi, fj, fk, fl, fm, kx, ky int32
	var ae, fn, cy, fo, fp, fq, cz, kz, fr, kA, fs, kB, kC, ft, fu, fv int32
	var fw, kD, kE, kF, kG, fx, fy, fz, fA, bC, h, fB, kH, fC, kI, kJ int32
	var kK, kL, a0, cA, fD, fE, kM, fF, kN, kO, kP, kQ, kR, fG, kS, fH int32
	var kT, a1, fI, fJ, kU, fK, bD, fL, fM, cB, kV, fN, kW, fO, kX, kY int32
	var cC, a2, cD, kZ, k0, K, k1, fP, k2, fQ, k3, k4, u, fR, fS, k5 int32
	var az, fT, k6, k7, cE, L, fU, fV, fW, k8, k9, fX, la, lb, lc, ld int32
	var le, lf, aA, a3, fY, fZ, cF, cG, f0, f1, bE, af, bF, bG, lg, lh int32
	var f2, f3, f4, f5, cH, a4, bH, li, f6, f7, f8, f9, bI, ga, lj, lk int32
	var N, ll, lm, a5, a6, gb, gc, cI, cJ, gd, ge, ag, a7, bJ, bK, a8 int32
	var gf, gg, gh, gi, gj, ln, lo, aB, cK, cL, lp, lq, aC, gk, gl, gm int32
	var lr, gn, gp, a9, ls, lt, O, ba, gq, gr, gs, lu, lv, lw, lx, ly int32
	var lz, lA, bb, lB, lC, lD, lE, aD, bc, gt, gu, cM, cN, gv, gw, ah int32
	var bd, bL, bM, aE, gx, gy, gz, gA, bN, lF, gB, gC, gD, gE, gF, gG int32
	var cO, cP, cQ, cR, p, q, cS, gH, gI, ai, aj, ak, gJ, v, w, bO int32
	var gK, gL, gM, gN, bP, gO, gP, gQ, gR, P, cT, gS, aF, gT, aG, gU int32
	var C, g, gV, lG, cU, lH, be, gW, gX, lI, lJ, lK, gY, D, lL, gZ int32
	var lM, g0, lN, lO, i, cV, g1, g2, lP, lQ, lR, lS, g3, lT, g4, cW int32
	var g5, cX, cY, g6, g7, cZ, g8, lU, bf, g9, c0, c1, ha, lV, hb, c2 int32
	var aH, lW, lX, lY, bQ, c3, hc, c4, hd, lZ, he, c5, hf, l4, hg, bg int32
	var c6, l5, bR, hh, hi, l6, l7, bS, hj, hk, hl, hm, hn, ho, Q, c7 int32
	var hp, l8, hq, l9, ma, j, hr, mb, c8, mc, bh, hs, ht, md, me, mf int32
	var hu, E, mg, hv, mh, hw, mi, mj, x, hx, hy, mk, aI, hz, ml, mm int32
	var c9, R, hA, hB, hC, hD, mn, mo, hE, mp, mq, mr, ms, mt, mu, da int32
	var db, hF, hG, hH, hI, bi, aJ, hJ, hK, A, hL, hM, hN, hO, hP, hQ int32
	var mv, mw, hR, bT, hS, mx, hT, my, mz, mA, hU, bU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, mB, dc, mC, bj, h3, h4, mD, mE, mF, h5, F, mG int32
	var mH, dd, de, h6, h7, h8, h9, bk, aK, ia, ib, bV, ic, id, ie, ig int32
	var ih, ii, ij, df, ik, il, dg, im, in, dh, io, ip, iq, bW, ir, is int32
	var it, iu, iv, di, iw, ix, S, T, dj, iy, bX, bY, dk, al, am, an int32
	var ao, ap, iz, bZ, iA, iB, iC, iD, iE, iF, iG, aq, ar, iH, iI, iJ int32
	var iK, iL, iM, aL, aM, U, V, W, bl, X, aN, b0, iN, iO, iP, iQ int32
	var b1, iR, iS, iT, iU, b2, iV, iW, iX, iY, iZ, i0, i1, dl, i2, i3 int32
	var dm, i4, mI, b3, b4, dn, do, b5, i5, as, at, au, i6, i7, Y, Z int32
	var i8, i9, b6, ja, jb, bm int32
	var mJ int64
	_, _, _, _, _, _, _, _, _ = ji, jn, ka, kd, ki, ld, ly, l7, ms
	dp = 0
	jc = m.G0
	b = jc - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dp
	jd = m.G1
	mJ = *(*int64)(unsafe.Add(a, uint32(jd)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mJ
	if l3 == dp {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b7 < 0 {
		goto g
	}
	if b7 == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp + 43974
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 107423
	jl = m.G16
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, bp+106803, b+96)
	a = m.M
g:
	dA = m.G1
	Fn780(m, dA+43947, 2759, dA+2244)
	a = m.M
	bm = 0
m:
	m.G0 = b + 176
	return bm
h:
	if Z == 0 {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i8 {
		goto t
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i9
	if i9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b6 == 0 {
		bm = Y
		goto m
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ja {
		bm = Y
		goto m
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jb
	if jb != 0 {
		bm = Y
		goto m
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	bm = Y
	goto m
n:
	if at == 0 {
		Y = as
		Z = au
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i6 {
		Y = as
		Z = au
		goto h
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i7
	if i7 != 0 {
		Y = as
		Z = au
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Y = as
	Z = au
	goto h
ap:
	if 1073741823 < do {
		as = b3
		at = b4
		au = b5
		goto n
	}
	i5 = do + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = i5
	if i5 != 0 {
		as = b3
		at = b4
		au = b5
		goto n
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	as = b3
	at = b4
	au = b5
	goto n
aq:
	mI = *(*int32)(unsafe.Add(a, uint32(dm)))
	b3 = i2
	b4 = i3
	dn = dm
	do = mI
	b5 = i4
	goto ap
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b0 == 0 {
		goto u
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iN {
		goto u
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iO
	if iO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	iP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iP {
		goto v
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iQ
	if iQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b1 == 0 {
		goto w
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iR {
		goto w
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iS
	if iS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	iT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iT {
		goto x
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iU
	if iU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b2 == 0 {
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iV {
		goto y
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iW
	if iW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	iX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iX {
		goto z
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iY
	if iY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if U == 0 {
		goto A
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iZ {
		goto A
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i0
	if i0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	i1 = m.G1
	Fn780(m, i1+43947, bl, i1+2244)
	a = m.M
	dl = 0
	if aM == dl {
		as = dl
		at = aL
		au = aN
		goto n
	}
	i2 = dl
	i3 = aL
	dm = aM
	i4 = aN
	goto aq
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jt = m.G26
	if d == jt {
		goto ar
	}
	ju = m.G14
	if d == ju {
		goto ar
	}
	jv = m.G5
	if d != jv {
		goto bw
	}
ar:
	jw = m.G26
	dP = base.B2i32(d == jw)
bx:
	if dP != 0 {
		goto by
	}
	jx = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[34])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dR == 0 {
		goto bz
	}
	jz = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	l = jz
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l
	aR = 0
	ab = 2765
	if l == aR {
		aq = aR
		ar = ab
		goto c
	}
	dS = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[35])))
	ce = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[36])))
	jC = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jB, ce, jC)
	a = m.M
	if aS == 0 {
		goto bB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dT {
		B = aS
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dT + 1
	B = aS
as:
	jG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[37])))
	jH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if dX == 0 {
		goto bC
	}
	jI = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, B, dW)
	a = m.M
	y = jI
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	if y != 0 {
		goto bE
	}
	iI = aR
	iJ = B
	iK = ab
	iL = 0
bF:
	iM = 0
	aL = iM
	aM = c
	U = iI
	V = iJ
	W = iM
	bl = iK
	X = iL
	aN = d
	goto i
B:
	aQ = 0
	aL = aQ
	aM = aQ
	U = cd
	V = aQ
	W = aQ
	bl = 2763
	X = aQ
	aN = d
	goto i
at:
	jr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	js = m.G32
	if jr == js {
		goto bG
	}
	av = 0
	aP = G
	dF = b + 156
	dG = -2147483648
bH:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	c = Fn772(m, aP, dF, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if av == dH {
		goto C
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	dK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
au:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dM
	if c != 0 {
		goto bv
	}
	cd = dM
	goto B
bI:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto av
	}
	jo = m.G20
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dy, jp)
	a = m.M
	if jq != 0 {
		goto bJ
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dz
	cd = dz
	goto B
bK:
	if aa == 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dw {
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx
	if dx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
D:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bL:
	du = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[35])))
	ca = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38])))
	jk = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jj, ca, jk)
	a = m.M
	if aO == 0 {
		goto bI
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dv {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dv + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aO
	G = aO
	goto at
an:
	if l2 != 1 {
		goto bu
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dr + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	d = bo
	goto D
ao:
	b9 = 0
	je = m.G1
	jf = Fn927(m, l3, l1+l2<<2, b+152, b9, b+148, l2, b7, je+43974, b9)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if jf < b9 {
		goto bK
	}
	if l2 != 0 {
		d = aa
		goto D
	}
	if aa != 0 {
		d = aa
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn + 43974
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn + 107423
	jg = m.G16
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, bn+106803, b+128)
	a = m.M
	goto g
bt:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	goto ao
av:
	cb = Fn783(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cb
	if cb != 0 {
		G = cb
		goto at
	}
	cd = 0
	goto B
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bG:
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dB {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dB + 1
bP:
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dC {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dC + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto aw
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	av = cc
	aP = bq
	dF = b + 152
	dG = 1
	goto bH
c:
	iH = 0
	iI = aq
	iJ = iH
	iK = ar
	iL = iH
	goto bF
bw:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dN <= dO {
		dP = dO
		goto bx
	}
	aq = dN
	ar = 2764
	goto c
by:
	ax = b + 156
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ci = jU
bR:
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	if ac == 0 {
		goto bS
	}
	jV = m.G5
	if ac != jV {
		goto bT
	}
bS:
	el = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if el != 0 {
		ci = el
		goto bR
	}
	cj = 0
	ad = cj
	n = cj
	o = cj
bU:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[35])))
	cl = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[39])))
	jY = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cl, jY)
	a = m.M
	if aU == eo {
		goto bV
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	I = aU
bX:
	j2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j3 = m.G32
	if j2 == j3 {
		goto bY
	}
	ay = 0
	aV = I
	ew = ax
	ex = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	k = Fn772(m, aV, ew, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if ay == 0 {
		goto E
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ey {
		goto E
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ez
	if ez != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ax:
	if k == 0 {
		cq = bw
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j4 = m.G13
	if eC == j4 {
		goto b0
	}
	j5 = m.G11
	if eC != j5 {
		goto b1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eD != 2 {
		aW = eD
		goto ay
	}
	eE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eF {
		eG = eE
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eF + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eG = j6
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eH {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eH + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	cr = bx
	cs = by
az:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aA
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f = cr
	e = cs
G:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aB
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aB:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	if n == e2 {
		goto H
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto H
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if ad == 0 {
		goto I
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto I
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	if o == 0 {
		goto J
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		goto J
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	km = m.G11
	if kl != km {
		goto b4
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e9 <= bz {
		goto aC
	}
	if bz <= e9>>1 {
		goto aC
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fa + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz + 1
	kn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kn+bz<<2))) = f
o:
	kr = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[40])))
	ks = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if ff == 0 {
		goto b6
	}
	kt = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, f, fe)
	a = m.M
	s = kt
b7:
	bB = 2776
	if s == 0 {
		cS = bB
		goto K
	}
	fg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fg + 1
b8:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	t = m.Env.PyObject_VectorcallMethod(m, kw, b+152, int32(-2147483647), cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		goto L
	}
	cx = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		fj = cx
		goto b9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fi {
		goto L
	}
	fj = fi
b9:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if t == 0 {
		p = cw
		q = bB
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fl {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fl + 1
ca:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	ae = m.Env.PyObject_VectorcallMethod(m, ky, b+152, int32(-2147483647), fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if fn < 1073741824 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
M:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	if ae == cz {
		p = cz
		q = bB
		goto a
	}
	kz = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[43])))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kA)+76))
	if fs == 0 {
		goto cc
	}
	kB = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, c, fr, ae)
	a = m.M
	ft = kB
cd:
	fu = 0
	if ft < fu {
		p = fu
		q = bB
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	kD = m.G26
	if e == kD {
		goto aE
	}
	kE = m.G14
	if e == kE {
		goto aE
	}
	kF = m.G5
	if e != kF {
		goto ce
	}
aE:
	kG = m.G26
	fz = base.B2i32(e == kG)
cf:
	if fz != 0 {
		goto cg
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fA + 1
	S = f
	T = e
d:
	i2 = c
	i3 = S
	dm = c
	i4 = T
	goto aq
bz:
	jA = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	l = jA
	goto bA
bB:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto ch
	}
	jD = m.G20
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, dU, jE)
	a = m.M
	if jF == 0 {
		aq = aR
		ar = ab
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dV = Fn783(m, ce)
	a = m.M
	if dV == 0 {
		aq = aR
		ar = ab
		goto c
	}
	B = dV
	goto as
bC:
	jJ = m.Env.PyObject_GetAttr(m, B, dW)
	a = m.M
	y = jJ
	goto bD
bE:
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto aF
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jL = m.G32
	if jK == jL {
		goto ci
	}
	aT = y
	aw = 0
	d4 = b + 156
	d5 = -2147483647
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jN
	z = Fn772(m, aT, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	if aw == 0 {
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		goto aG
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aG:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	if z == cg {
		aq = cg
		ar = ab
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jP = m.G11
	if jO != jP {
		goto ck
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ea <= bs {
		goto aH
	}
	if bs <= ea>>1 {
		goto aH
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eb + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bs + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(jQ+bs<<2))) = z
p:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto aJ
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if ej <= 1073741823 {
		goto cm
	}
	Y = c
	Z = d
	goto h
ci:
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d0 + 1
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d2 {
		goto aK
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d3
	if d3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	aT = br
	aw = cf
	d4 = b + 152
	d5 = 2
	goto cj
ck:
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	ch = 0
	bt = m.Env.PyObject_VectorcallMethod(m, jT, b+152, int32(-2147483646), ch)
	a = m.M
	if bt == ch {
		aq = ch
		ar = ab
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto p
aH:
	ec = 0
	jR = m.Env.PyList_Append(m, l, z)
	a = m.M
	if jR < ec {
		aq = ec
		ar = ab
		goto c
	}
	goto p
cm:
	ek = ej + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	b3 = c
	b4 = 0
	dn = c
	do = ek
	b5 = d
	goto ap
bT:
	em = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < em {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = em + 1
cp:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < en {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = en + 1
cq:
	jW = m.Env.PyException_GetTraceback(m, ac)
	a = m.M
	ad = ac
	n = ck
	o = jW
	goto bU
e:
	iz = *(*int32)(unsafe.Add(a, uint32(H)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = ad
	if bZ == 0 {
		goto O
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iA {
		goto O
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iB
	if iB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	iC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iC {
		goto P
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iD
	if iD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	iE = 0
	if o == iE {
		goto Q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iF {
		goto Q
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iG
	if iG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	aL = iE
	aM = c
	U = al
	V = am
	W = an
	bl = ao
	X = ap
	aN = d
	goto i
q:
	dk = 0
	al = bX
	am = dk
	an = dk
	ao = bY
	ap = dk
	goto e
aL:
	bX = 0
	bY = 2770
	goto q
R:
	iy = 0
	al = dj
	am = j
	an = iy
	ao = 2771
	ap = iy
	goto e
S:
	bX = 0
	bY = 2773
	goto q
b:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bO == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
T:
	if w == 0 {
		goto U
	}
	gM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gM {
		goto U
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gN
	if gN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == 0 {
		goto V
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gO {
		goto V
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gP
	if gP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
V:
	if v == 0 {
		goto W
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gQ {
		goto W
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gR
	if gR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	P = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	if P != 0 {
		goto cr
	}
	gS = 0
	C = gS
	g = gS
X:
	gV = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[35])))
	cU = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[36])))
	lH = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cU, lH)
	a = m.M
	if be == 0 {
		goto cs
	}
	gW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gW {
		D = be
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gW + 1
	D = be
aM:
	lL = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[46])))
	lM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if g0 == 0 {
		goto ct
	}
	lN = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, D, gZ)
	a = m.M
	i = lN
cu:
	if i != 0 {
		goto cv
	}
	cV = 0
	al = cV
	am = cV
	an = D
	ao = 2770
	ap = cV
	goto e
bV:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aN
	}
	jZ = m.G20
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, er, j0)
	a = m.M
	if j1 != 0 {
		goto cw
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cm
	v = cm
	w = cm
	goto b
aN:
	cn = Fn783(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cn
	co = 0
	if cn == co {
		v = co
		w = co
		goto b
	}
	I = cn
	goto bX
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < es {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = es + 1
cx:
	et = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < et {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = et + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eu {
		goto aO
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ev
	if ev != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	ay = bu
	aV = bv
	ew = b + 152
	ex = 2
	goto bZ
b1:
	eP = 0
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == eP {
		v = bw
		w = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto aP
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	ke = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ke)+112))
	J = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if J == ct {
		eS = ct
		goto cz
	}
	aZ = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	if aZ != 0 {
		goto cA
	}
	eS = 1
cz:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aQ:
	eV = 0
	kf = Fn1035(m)
	a = m.M
	if kf != 0 {
		v = J
		w = eV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS
	eW = m.G1
	if J != 0 {
		goto cB
	}
	eX = 29060
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW + eX
	kg = m.G34
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, eW+55889, b+80)
	a = m.M
	v = J
	w = eV
	goto b
cD:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	eL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eL + 1
cE:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		cr = aX
		cs = aY
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eM + 1
	cr = aX
	cs = aY
	goto az
F:
	v = cq
	w = 0
	goto b
ay:
	if aW < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	j7 = m.G1
	j8 = m.G34
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+106887, b+48)
	a = m.M
	v = bw
	w = 0
	goto b
b0:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eI == 2 {
		goto cD
	}
	aW = eI
	goto ay
cF:
	cp = 0
	if aW < cp {
		cq = cp
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	eJ = m.G1
	if aW == 1 {
		goto cG
	}
	eK = 29060
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ + eK
	kb = m.G34
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eJ+55889, b+64)
	a = m.M
	cq = cp
	goto F
cG:
	eK = 107423
	goto cH
cA:
	kj = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	kk = Fn1038(m, kj, 2)
	a = m.M
	if 0 <= kk {
		goto cI
	}
	v = J
	w = r
	goto b
cB:
	eX = 107423
	goto cC
cI:
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eY {
		f = J
		e = aZ
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eZ
	if eZ != 0 {
		f = J
		e = aZ
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = J
	e = aZ
	goto G
f:
	gJ = 0
	aL = f
	aM = c
	U = ai
	V = gJ
	W = gJ
	bl = aj
	X = ak
	aN = e
	goto i
aR:
	ai = gI
	aj = 2775
	ak = 0
	goto f
b4:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cv = 0
	bA = m.Env.PyObject_VectorcallMethod(m, kq, b+152, int32(-2147483646), cv)
	a = m.M
	if bA == cv {
		gI = cv
		goto aR
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fc {
		goto o
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fd
	if fd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto o
aC:
	fb = 0
	ko = m.Env.PyList_Append(m, c, f)
	a = m.M
	if fb <= ko {
		goto o
	}
	gI = fb
	goto aR
b6:
	ku = m.Env.PyObject_GetAttr(m, f, fe)
	a = m.M
	s = ku
	goto b7
K:
	gH = 0
	ai = gH
	aj = cS
	ak = gH
	goto f
a:
	ai = p
	aj = q
	ak = 0
	goto f
cb:
	cy = fn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy == 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fp = cy
cK:
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto M
cJ:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fo {
		goto M
	}
	fp = fo
	goto cK
cc:
	kC = m.Env.PyObject_SetAttr(m, c, fr, ae)
	a = m.M
	ft = kC
	goto cd
ce:
	fx = 0
	fy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fx <= fy {
		fz = fy
		goto cf
	}
	ai = fx
	aj = 2777
	ak = 0
	goto f
cg:
	bC = 0
	h = Fn948(m, e, bC, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	fB = 2779
	if h == bC {
		p = bC
		q = fB
		goto a
	}
	kH = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[47])))
	if h != fC {
		goto cL
	}
	bD = 0
Y:
	fL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aS:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	if bD == cB {
		goto cM
	}
	kV = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[34])))
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fO == 0 {
		goto cN
	}
	kX = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, c, fN)
	a = m.M
	cC = kX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	a2 = 2780
	if cC == 0 {
		cS = a2
		goto K
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[36])))
	K = Fn769(m, k0)
	a = m.M
	if K != 0 {
		goto cP
	}
	ai = 0
	aj = a2
	ak = cD
	goto f
cL:
	kI = m.G5
	if h == kI {
		bD = 1
		goto Y
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kK = m.G33
	if kJ != kK {
		goto cQ
	}
	kL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if kL != 1 {
		goto cR
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cA = a0 & 32
	fD = int32(uint32(a0)>>2) & 7
	if fD == 1 {
		goto cS
	}
	if fD != 2 {
		goto cT
	}
	if cA == 0 {
		goto cU
	}
	if a0&64 != 0 {
		goto cV
	}
	fE = 28
cW:
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(h+fE))))
	a1 = kM
r:
	if a1 == 59 {
		fI = 2
		goto cX
	}
cR:
	fI = 3
cX:
	bD = base.B2i32(3 == fI)
	goto Y
cQ:
	fJ = 0
	kU = m.Env.PyObject_RichCompare(m, h, fC, int32(3))
	a = m.M
	fK = Fn963(m, kU)
	a = m.M
	if fK < fJ {
		p = fJ
		q = fB
		goto a
	}
	bD = fK
	goto Y
cT:
	if cA == 0 {
		goto cY
	}
	if a0&64 != 0 {
		goto cZ
	}
	fG = 28
c0:
	fH = h + fG
c1:
	kT = *(*int32)(unsafe.Add(a, uint32(fH)))
	a1 = kT
	goto r
cU:
	kQ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(kQ))))
	a1 = kR
	goto r
cS:
	if cA == 0 {
		goto c2
	}
	if a0&64 != 0 {
		goto c3
	}
	fF = 28
c4:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(h+fF))))
	a1 = kN
	goto r
cV:
	fE = 20
	goto cW
c2:
	kO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	a1 = kP
	goto r
c3:
	fF = 20
	goto c4
cY:
	kS = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fH = kS
	goto c1
cZ:
	fG = 20
	goto c0
Z:
	aL = f
	aM = c
	U = cO
	V = 0
	W = cP
	bl = cQ
	X = cR
	aN = e
	goto i
cM:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[48])))
	aB = Fn769(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	cK = 2785
	if aB == 0 {
		p = cB
		q = cK
		goto a
	}
	cL = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[49])))
	aC = Fn779(m, aB, lq, cL)
	a = m.M
	if aC == cL {
		p = cL
		q = cK
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gk {
		goto aT
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl
	if gl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aT:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gm
	lr = Fn1026(m, c, aC)
	a = m.M
	if lr == -1 {
		gE = gm
		gF = aC
		gG = cK
		goto aU
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gn {
		goto aV
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gp
	if gp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aV:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[50])))
	O = Fn769(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	ba = 2786
	if O == a9 {
		p = a9
		q = ba
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+56))
	if gr == 0 {
		goto c5
	}
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if gs != 0 {
		goto c6
	}
c5:
	lu = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lu
	lv = m.G1
	lw = m.G16
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_Format(m, lx, lv+71830, b+16)
	a = m.M
	ai = a9
	aj = ba
	ak = 0
	goto f
cN:
	kY = m.Env.PyObject_GetAttr(m, c, fN)
	a = m.M
	cC = kY
	goto cO
cP:
	k1 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[51])))
	k2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if fQ == 0 {
		goto c7
	}
	k3 = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, K, fP)
	a = m.M
	u = k3
c8:
	if u == 0 {
		ai = K
		aj = a2
		ak = cD
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fR {
		goto aW
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fS
	if fS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aW:
	k5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[52])))
	fT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fT {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fT + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	cE = 0
	L = m.Env.PyObject_VectorcallMethod(m, k7, b+152, int32(-2147483646), cE)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fU {
		goto aX
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fV
	if fV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	if L != 0 {
		goto da
	}
	cO = 0
	cP = u
	cQ = 2782
	cR = cE
	goto Z
c7:
	k4 = m.Env.PyObject_GetAttr(m, K, fP)
	a = m.M
	u = k4
	goto c8
da:
	fW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k8 = m.G33
	if fW == k8 {
		goto db
	}
	k9 = m.G5
	if L != k9 {
		fX = m.G1
		la = *(*int32)(unsafe.Add(a, uint32(fW)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fX + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = la
		lb = m.G16
		lc = *(*int32)(unsafe.Add(a, uint32(lb)))
		ld = m.Env.PyErr_Format(m, lc, fX+28825, b+32)
		a = m.M
		cO = L
		cP = u
		cQ = 2782
		cR = cE
		goto Z
	}
db:
	le = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lf = m.G32
	if le == lf {
		goto dc
	}
	bE = 0
	af = u
	bF = -2147483647
	bG = ax
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	lg = Fn772(m, af, bG, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn746(m, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f2 {
		goto aY
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f3
	if f3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	f4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f4 {
		goto aZ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f5
	if f5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	cH = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a4 == cH {
		p = cH
		q = a2
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	li = Fn1026(m, bH, a4)
	a = m.M
	if li == -1 {
		p = cH
		q = a2
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f6 {
		goto a0
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f7
	if f7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a0:
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f8 {
		goto a1
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f9
	if f9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	ga = 2783
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[54])))
	N = Fn769(m, lk)
	a = m.M
	if N == bI {
		p = bI
		q = ga
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lm = m.G32
	if ll == lm {
		goto dd
	}
	ag = N
	a7 = 0
	bJ = -2147483646
	bK = ax
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = Fn772(m, ag, bK, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	Fn746(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto a2
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	if a8 == 0 {
		cS = ga
		goto K
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
	S = f
	T = e
	goto d
dc:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fY {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY + 1
de:
	fZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fZ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fZ + 1
df:
	cF = 2
	cG = b + 152
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		bE = aA
		af = a3
		bF = cF
		bG = cG
		goto aa
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		bE = aA
		af = a3
		bF = cF
		bG = cG
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bE = aA
	af = a3
	bF = cF
	bG = cG
	goto aa
dd:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gb {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gb + 1
dg:
	gc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gc {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc + 1
dh:
	cI = 3
	cJ = b + 152
	gd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gd {
		ag = a5
		a7 = a6
		bJ = cI
		bK = cJ
		goto ab
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ge
	if ge != 0 {
		ag = a5
		a7 = a6
		bJ = cI
		bK = cJ
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = a5
	a7 = a6
	bJ = cI
	bK = cJ
	goto ab
aU:
	cO = gE
	cP = gF
	cQ = gG
	cR = 0
	goto Z
c6:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[55])))
	bb = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, e, lA)
	a = m.M
	if bb == 0 {
		p = a9
		q = ba
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lC = m.G32
	if lB == lC {
		goto di
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ah = lD
	bd = lE
	bL = -2147483647
	bM = ax
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bb
	aE = Fn772(m, ah, bM, bL)
	a = m.M
	Fn746(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gx {
		goto a4
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gy
	if gy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a4:
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a5:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	if aE == bN {
		p = bN
		q = ba
		goto a
	}
	lF = Fn1026(m, c, aE)
	a = m.M
	if lF == -1 {
		gE = bN
		gF = aE
		gG = ba
		goto aU
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto a6
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a6:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gD + 1
	S = f
	T = e
	goto d
di:
	aD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gt {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gt + 1
dj:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gu + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	cM = 2
	cN = b + 152
	gv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gv {
		ah = aD
		bd = bc
		bL = cM
		bM = cN
		goto ac
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gw
	if gw != 0 {
		ah = aD
		bd = bc
		bL = cM
		bM = cN
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ah = aD
	bd = bc
	bL = cM
	bM = cN
	goto ac
cr:
	aF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	gT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gT {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = gT + 1
dl:
	aG = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	if aG == 0 {
		C = 0
		g = aF
		goto X
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gU {
		C = aG
		g = aF
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gU + 1
	C = aG
	g = aF
	goto X
cs:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto dm
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gX, lJ)
	a = m.M
	if lK == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gY = Fn783(m, cU)
	a = m.M
	if gY == 0 {
		goto aL
	}
	D = gY
	goto aM
ct:
	lO = m.Env.PyObject_GetAttr(m, D, gZ)
	a = m.M
	i = lO
	goto cu
cv:
	g1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g1 {
		goto a7
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g2
	if g2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	if g == i {
		bR = 1
		goto ad
	}
	lP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if -1 < lQ {
		goto ae
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lR&64 == 0 {
		goto ae
	}
	lS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < g3 {
		goto a8
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lT&64 == 0 {
		goto a8
	}
	g4 = 1
	if g == i {
		bf = g4
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cW == 0 {
		goto dn
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if 1 <= g5 {
		goto do
	}
	g9 = 0
dp:
	bR = g9
ad:
	hh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hh {
		goto a9
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hi
	if hi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a9:
	if P == 0 {
		goto ba
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if l6 == C {
		goto ba
	}
	l7 = m.Env.PyException_SetTraceback(m, P, C)
	a = m.M
ba:
	bS = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = P
	if bS == 0 {
		goto af
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hj {
		goto af
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hk
	if hk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
af:
	if g == 0 {
		goto ag
	}
	hl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hl {
		goto ag
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hm
	if hm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if C == 0 {
		goto ah
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto ah
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	if bR != 0 {
		goto dq
	}
	bX = Q
	bY = 2769
	goto q
ae:
	l5 = m.Env.PyErr_GivenExceptionMatches(m, g, i)
	a = m.M
	bR = l5
	goto ad
a8:
	if g3&67108864 == 0 {
		goto ae
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= c0 {
		goto dr
	}
	c6 = 0
bb:
	bR = c6
	goto ad
j:
	g9 = bf
	goto dp
dn:
	cZ = g
ds:
	if cZ == 0 {
		goto dt
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if g8 != i {
		cZ = g8
		goto ds
	}
	bf = g4
	goto j
do:
	cX = cW + 16
	cY = g5 + -1
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	g7 = base.B2i32(g6 == i)
	if g6 == i {
		bf = g7
		goto j
	}
	if cY != 0 {
		cX = cX + 4
		cY = cY + -1
		goto du
	}
	bf = g7
	goto j
dt:
	lU = m.G23
	bf = base.B2i32(i == lU)
	goto j
dr:
	c1 = i + 16
	ha = c0
dv:
	lV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if g == lV {
		goto dw
	}
	hb = ha + -1
	if hb != 0 {
		c1 = c1 + 4
		ha = hb
		goto dv
	}
	c2 = 0
dx:
	aH = *(*int32)(unsafe.Add(a, uint32(i+16+c2<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+84))
	if -1 < lX {
		goto k
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if lY&64 == 0 {
		goto k
	}
	bQ = 1
	if g == aH {
		bg = bQ
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if c3 == 0 {
		goto dy
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if hc < 1 {
		goto k
	}
	c4 = c3 + 16
	hd = hc
dz:
	lZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if lZ == aH {
		bg = bQ
		goto l
	}
	he = hd + -1
	if he == 0 {
		goto k
	}
	c4 = c4 + 4
	hd = he
	goto dz
dw:
	c6 = 1
	goto bb
l:
	c6 = bg
	goto bb
dA:
	bg = 0
	goto l
k:
	hg = c2 + 1
	if hg != c0 {
		c2 = hg
		goto dx
	}
	goto dA
dy:
	c5 = g
dB:
	if c5 == 0 {
		goto dC
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c5)+128))
	if hf != aH {
		c5 = hf
		goto dB
	}
	bg = bQ
	goto l
dC:
	l4 = m.G23
	if aH == l4 {
		bg = bQ
		goto l
	}
	goto k
dq:
	c7 = m.G1
	Fn780(m, c7+43947, 2769, c7+2244)
	a = m.M
	Fn941(m, H, b+164, b+172, b+168)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[34])))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if hq == 0 {
		goto dD
	}
	l9 = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	j = l9
dE:
	if j != 0 {
		goto dF
	}
	bX = Q
	bY = 2771
	goto q
dD:
	ma = m.Env.PyObject_GetAttr(m, c, hp)
	a = m.M
	j = ma
	goto dE
dF:
	hr = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[35])))
	c8 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[36])))
	mc = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mb, c8, mc)
	a = m.M
	if bh == 0 {
		goto dG
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hs {
		E = bh
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hs + 1
	E = bh
bc:
	mg = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[51])))
	mh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if hw == 0 {
		goto dH
	}
	mi = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, E, hv)
	a = m.M
	x = mi
dI:
	if x != 0 {
		goto dJ
	}
	al = Q
	am = j
	an = 0
	ao = 2771
	ap = E
	goto e
dG:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto dK
	}
	md = m.G20
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, ht, me)
	a = m.M
	if mf == 0 {
		dj = Q
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	hu = Fn783(m, c8)
	a = m.M
	if hu == 0 {
		dj = Q
		goto R
	}
	E = hu
	goto bc
dH:
	mj = m.Env.PyObject_GetAttr(m, E, hv)
	a = m.M
	x = mj
	goto dI
dJ:
	hx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bd:
	mk = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[56])))
	hz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hz {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hz + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	c9 = 0
	R = m.Env.PyObject_VectorcallMethod(m, mm, b+152, int32(-2147483646), c9)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hA {
		goto be
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hB
	if hB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	hC = 2772
	if R == 0 {
		al = x
		am = j
		an = c9
		ao = hC
		ap = 0
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mn = m.G33
	if hD == mn {
		goto dM
	}
	mo = m.G5
	if R != mo {
		hE = m.G1
		mp = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hE + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = mp
		mq = m.G16
		mr = *(*int32)(unsafe.Add(a, uint32(mq)))
		ms = m.Env.PyErr_Format(m, mr, hE+28825, b)
		a = m.M
		al = x
		am = j
		an = c9
		ao = hC
		ap = R
		goto e
	}
dM:
	mt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mu = m.G32
	if mt == mu {
		goto dN
	}
	bi = x
	aJ = 0
	hJ = -2147483647
	hK = ax
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	A = Fn772(m, bi, hK, hJ)
	a = m.M
	if aJ == 0 {
		goto ai
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hL {
		goto ai
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hM
	if hM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	hN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hN {
		goto bf
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hO
	if hO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bf:
	hP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hP {
		goto bg
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hQ
	if hQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bg:
	if A != 0 {
		goto dP
	}
	dj = 0
	goto R
dN:
	da = *(*int32)(unsafe.Add(a, uint32(x)+8))
	db = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
dQ:
	hG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hG {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hG + 1
dR:
	hH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hH {
		goto bh
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hI
	if hI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bh:
	bi = da
	aJ = db
	hJ = 2
	hK = b + 152
	goto dO
dP:
	mv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mw = m.G11
	if mv != mw {
		goto dS
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hR <= bT {
		goto bi
	}
	if bT <= hR>>1 {
		goto bi
	}
	hS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hS {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = hS + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bT + 1
	mx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mx+bT<<2))) = A
s:
	hY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hY {
		goto bj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hZ
	if hZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bj:
	h0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h0 {
		goto bk
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h1
	if h1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bk:
	h2 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[35])))
	dc = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[54])))
	mC = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dc, mC)
	a = m.M
	if bj == 0 {
		goto dU
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h3 {
		F = bj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = h3 + 1
	F = bj
bl:
	mG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mH = m.G32
	if mG == mH {
		goto dV
	}
	bk = F
	aK = 0
	ia = -2147483646
	ib = ax
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	bV = Fn772(m, bk, ib, ia)
	a = m.M
	if aK == 0 {
		goto aj
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ic {
		goto aj
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = id
	if id != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aj:
	ie = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ie {
		goto bm
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ig
	if ig != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bm:
	if bV == 0 {
		goto S
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ih {
		goto bn
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ii
	if ii != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bn:
	ij = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ij {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ij + 1
dX:
	df = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ik = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ik {
		goto bo
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = il
	if il != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	im = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < im {
		goto bp
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = in
	if in != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	io = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < io {
		goto bq
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ip
	if ip != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bq:
	iq = *(*int32)(unsafe.Add(a, uint32(H)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ad
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ir
	if bW == ir {
		goto ak
	}
	is = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < is {
		goto ak
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = it
	if it != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ak:
	if n == 0 {
		goto al
	}
	iu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iu {
		goto al
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iv
	if iv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	di = 0
	if o == di {
		goto am
	}
	iw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iw {
		goto am
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ix
	if ix != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	S = di
	T = d
	goto d
dY:
	hW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hW {
		goto s
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hX
	if hX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto s
br:
	al = hV
	am = j
	an = A
	ao = 2771
	ap = 0
	goto e
dS:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	hU = 0
	bU = m.Env.PyObject_VectorcallMethod(m, mA, b+152, int32(-2147483646), hU)
	a = m.M
	if bU != 0 {
		goto dY
	}
	hV = hU
	goto br
bi:
	hT = 0
	my = m.Env.PyList_Append(m, j, A)
	a = m.M
	if my < hT {
		hV = hT
		goto br
	}
	goto s
dU:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto dZ
	}
	mD = m.G20
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, h4, mE)
	a = m.M
	if mF == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	h5 = Fn783(m, dc)
	a = m.M
	if h5 == 0 {
		goto S
	}
	F = h5
	goto bl
dV:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < h6 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = h6 + 1
d0:
	h7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < h7 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = h7 + 1
d1:
	h8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h8 {
		goto bs
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h9
	if h9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	bk = dd
	aK = de
	ia = 3
	ib = b + 152
	goto dW
am:
	S = di
	T = d
	goto d
}
func Fn2782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jF, b, a1, jG, cy, cz, dR, cA, dS, cB, dT, cC, dU, cD, dV, cE int32
	var dW, cF, dX, cG, dY, cH, jH, jI, jJ, jK, cI, dZ, jL, jM, d0, jN int32
	var jO, jP, jQ, d1, jR, jS, d2, jT, bG, d3, a2, d4, jU, d5, jV, d6 int32
	var a3, jW, cJ, jX, cK, jY, cL, d7, cM, d8, cN, d9, cO, ea, cP, eb int32
	var cQ, ec, cR, ed, cS, ee, jZ, j0, cT, ef, j1, j2, eg, j3, j4, j5 int32
	var j6, eh, j7, j8, ei, j9, bH, ej, cU, ek, ka, el, kb, em, a4, kc int32
	var en, eo, kd, ke, kf, P, B, Q, a5, q, C, c, s, ep, kg, kh int32
	var ki, kj, kk, kl, eq, er, es, R, et, eu, ev, ew, ex, e, ey, ez int32
	var eA, cV, km, kn, w, eB, eC, ko, a6, kp, kq, cW, kr, ks, kt, eD int32
	var G, eE, ku, kv, kw, kx, ky, cX, eF, eG, eH, kz, a7, eI, eJ, kA int32
	var cY, eK, kB, kC, eL, kD, kE, eM, eN, eO, eP, f, eQ, kF, S, eR int32
	var kG, kH, D, eS, eT, eU, eV, eW, bI, kI, kJ, kK, kL, eX, eY, eZ int32
	var e0, e1, kM, kN, kO, kP, e2, e3, kQ, cZ, e4, kR, kS, a8, e5, e6 int32
	var e7, kT, T, e8, kU, kV, x, e9, fa, fb, fc, fd, bJ, fe, kW, kX int32
	var ff, fg, fh, fi, fj, bK, bL, bM, bN, bO, bP, kY, fk, fl, kZ, c0 int32
	var bQ, bR, bS, fm, g, bT, a9, fn, c1, j, k, l, d, z, k0, k1 int32
	var fo, k2, c2, fp, c3, fq, c4, fr, c5, fs, ft, k3, k4, k5, fu, fv int32
	var n, av, fw, k6, k7, fx, fy, bU, fz, k8, fA, c6, fB, fC, ba, k9 int32
	var la, lb, lc, fD, fE, fF, ld, le, lf, bV, fG, c7, fH, fI, fJ, c8 int32
	var bb, bc, fK, fL, y, fM, fN, lg, c9, U, bd, lh, li, fO, fP, fQ int32
	var fR, fS, h, o, fT, fU, fV, fW, lj, da, fX, lk, ll, H, fY, fZ int32
	var f0, f1, lm, ln, V, f2, f3, f4, f5, lo, lp, aw, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, lq, bW, lr, E, gf, gg, ls, lt, lu, gh, I int32
	var lv, lw, db, dc, gi, gj, gk, gl, be, gm, ax, gn, bX, gp, gq, gr int32
	var gs, gt, gu, gv, gw, lx, ly, lz, gx, J, lA, lB, dd, de, gy, gz int32
	var gA, gB, bf, gC, ay, gD, bY, gE, gF, gG, gH, gI, gJ, gK, i, lC int32
	var lD, lE, lF, gL, gM, gN, gO, gP, gQ, lG, df, lH, bg, gR, gS, lI int32
	var lJ, lK, gT, K, lL, gU, lM, gV, lN, lO, F, gW, gX, W, gY, gZ int32
	var g0, lP, g1, lQ, lR, dg, dh, g2, g3, g4, g5, az, g6, g7, bh, bZ int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, di, hi, hj, hk, hl, hm int32
	var lS, hn, ho, lT, lU, lV, hp, hq, hr, hs, ht, hu, hv, X, bi, bj int32
	var bk, bl, bm, bn, bo, hw, hx, hy, lW, hz, lX, dj, lY, bp, hA, hB int32
	var lZ, l4, l5, hC, L, l6, l7, dk, dl, hD, hE, hF, hG, bq, aA, hH int32
	var hI, b0, hJ, hK, hL, hM, hN, hO, Y, l8, dm, l9, br, hP, hQ, ma int32
	var mb, mc, hR, N, md, hS, me, hT, mf, mg, A, bs, hU, hV, hW, mh int32
	var dn, mi, bt, hX, hY, mj, mk, ml, hZ, O, mm, mn, do, dp, h0, h1 int32
	var h2, h3, aB, h4, bu, h5, dq, h6, h7, h8, h9, aC, b1, ia, ib, mo int32
	var mp, dr, ds, ic, id, ie, ig, bv, aD, ih, ii, b2, ij, ik, il, im int32
	var in, io, ip, iq, aE, dt, du, dv, dw, dx, b3, ir, dy, t, p, u int32
	var v, is, mq, mr, aF, it, iu, iv, iw, ix, ms, mt, mu, mv, iy, iz int32
	var iA, mw, mx, b4, iB, iC, iD, iE, my, mz, iF, iG, iH, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, iI, dI, dJ, dK, dL, dM, dN, dO, dP, b5 int32
	var iJ, iK, aG, aH, aI, aJ, aK, aL, aM, aN, iL, iM, Z, aa, ab, ac int32
	var ad, ae, af, bw, bx, by, bz, bA, bB, bC, iN, iO, ag, ah, ai, aj int32
	var ak, al, am, an, aO, aP, aQ, aR, aS, aT, aU, aV, iP, iQ, b6, b7 int32
	var b8, b9, ca, cb, cc, iR, cd, ce, cf, iS, iT, iU, iV, iW, ao, ap int32
	var aq, ar, as, at, au, iX, bD, aW, aX, r, aY, aZ, a0, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, cg, i8, i9, ch, ja, jb, ci, jc, jd int32
	var cj, je, jf, ck, jg, jh, cl, ji, jj, cm, jk, jl, cn, jm, jn, dQ int32
	var co, mA, mB, mC, cp, jo, jp, cq, jq, jr, cr, js, jt, cs, ju, jv int32
	var ct, jw, jx, cu, jy, jz, cv, jA, jB, cw, jC, jD, jE, bE, bF int32
	var cx, mD, mE, mF, mG int64
	_, _, _, _, _, _ = kc, kf, lc, lf, lV, mC
	jF = m.G0
	b = jF - 192
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	a1 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jG
	mD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mG
	if l3 == 0 {
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cy < 0 {
		goto u
	}
	if cy == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	case 6:
		goto ao
	case 7:
		goto ap
	case 8:
		goto bF
	default:
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 52108
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 29060
	kc = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bH
	}
	en = a4 + 7696
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	if l2 < 3 {
		goto bJ
	}
	eo = 8
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, a4+106803, b)
	a = m.M
i:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cr == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cs == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cu == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cv == 0 {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto A
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cw == 0 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jC {
		goto B
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jD
	if jD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
B:
	jE = m.G1
	Fn2591(m, jE+52086, 745, jE+2886)
	a = m.M
	bE = 0
	bF = b
j:
	m.G0 = bF + 192
	return bE
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cp == 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co + 52108
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co + 29060
	mA = m.G16
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, co+106803, b+80)
	a = m.M
	goto u
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ep + 1
bL:
	kg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+87)))
	if kh&4 == 0 {
		goto bM
	}
	e = s
k:
	ey = 0
	ez = m.Env.PySequence_Contains(m, c, q)
	a = m.M
	if ez < ey {
		iR = ey
		goto aq
	}
	if ez != 0 {
		goto ar
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eA + 1
bN:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	w = m.Env.PyObject_VectorcallMethod(m, kn, b+112, int32(-2147483647), cV)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if w == 0 {
		iR = cV
		goto aq
	}
	ko = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[63])))
	kp = m.G5
	if a6 != kp {
		goto bO
	}
	kq = m.G5
	if w != kq {
		goto l
	}
	a7 = 1
m:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto at
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	if a7 == 0 {
		goto ar
	}
	kA = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[64])))
	eK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eK {
		f = cY
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eK + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[64])))
	f = kC
au:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[65])))
	if S == 0 {
		eW = c
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eR + 1
bR:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[66])))
	D = m.Env.PyObject_VectorcallMethod(m, kH, b+112, int32(-2147483646), S)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if D != 0 {
		goto bS
	}
	eW = 0
bQ:
	bI = 0
	dB = bI
	dC = bI
	dD = bI
	dE = eW
	dF = 770
	dG = f
	dH = bI
bT:
	if dE != 0 {
		goto bU
	}
	ag = dB
	ah = b
	ai = dC
	aj = dD
	ak = e
	al = dF
	am = dH
	an = dG
e:
	if ai == 0 {
		b6 = ag
		b7 = ah
		b8 = aj
		b9 = ak
		ca = al
		cb = am
		cc = an
		goto D
	}
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = ak
	aT = al
	aU = am
	aV = an
E:
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iP {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iQ
	if iQ != 0 {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	b6 = aO
	b7 = aP
	b8 = aR
	b9 = aS
	ca = aT
	cb = aU
	cc = aV
D:
	ao = b9
	ap = b6
	aq = b7
	ar = cc
	as = b8
	at = ca
	au = cb
b:
	iX = m.G1
	Fn2591(m, iX+52086, at, iX+2886)
	a = m.M
	bD = ao
	aW = 0
	aX = ap
	r = aq
	aY = ar
	aZ = as
	a0 = au
ax:
	if aY == 0 {
		goto F
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		goto F
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	if a0 == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
H:
	if aX == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	i6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i6 {
		goto ay
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i7
	if i7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if cg == 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i8 {
		goto J
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i9
	if i9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if ch == 0 {
		goto K
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ja {
		goto K
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jb
	if jb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
K:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if ci == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if cj == 0 {
		goto M
	}
	je = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < je {
		goto M
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jf
	if jf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if ck == 0 {
		goto N
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jg {
		goto N
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jh
	if jh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if cl == 0 {
		goto O
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ji {
		goto O
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jj
	if jj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cm == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jk {
		goto P
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jl
	if jl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if cn == 0 {
		bE = aW
		bF = r
		goto j
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jm {
		bE = aW
		bF = r
		goto j
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jn
	if jn != 0 {
		bE = aW
		bF = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bE = aW
	bF = r
	goto j
ah:
	switch l2 + -3 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto bV
	default:
		goto bG
	}
ai:
	cH = 0
	jH = m.G1
	jI = Fn2694(m, l3, l1+l2<<2, b+112, cH, b+160, l2, cy, jH+52108, cH)
	a = m.M
	if jI < cH {
		goto u
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jJ != 0 {
		goto bW
	}
	jK = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[67])))
	dZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
bW:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jL != 0 {
		goto bY
	}
	jM = m.G26
	d0 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < d0 {
		goto bZ
	}
	jN = m.G26
	*(*int32)(unsafe.Add(a, uint32(jN))) = d0 + 1
bZ:
	jO = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO
bY:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if jP != 0 {
		goto b0
	}
	jQ = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < d1 {
		goto b1
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = d1 + 1
b1:
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jS
b0:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if d2 != 0 {
		a2 = d2
		goto b2
	}
	jT = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[68])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	a2 = bG
b2:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d4 != 0 {
		a3 = d4
		goto b4
	}
	jU = m.G14
	d5 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < d5 {
		goto b5
	}
	jV = m.G14
	*(*int32)(unsafe.Add(a, uint32(jV))) = d5 + 1
b5:
	d6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	a3 = d6
b4:
	if 2 < uint32(l2) {
		P = a2
		B = a3
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if jW != 0 {
		goto b6
	}
	dQ = l2
	goto C
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	goto ai
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dX {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dX + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	goto aj
al:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dW + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	goto ak
am:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dV + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	goto al
an:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	goto am
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dT + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	goto an
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	goto ao
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cz
	goto ap
b6:
	cJ = l2 + 1
	if cJ == 3 {
		P = a2
		B = a3
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b+160+cJ<<2)))
	if jX == 0 {
		dQ = cJ
		goto C
	}
	cK = l2 + 2
	if cK == 3 {
		P = a2
		B = a3
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b+160+cK<<2)))
	if jY == 0 {
		dQ = cK
		goto C
	}
	P = a2
	B = a3
	goto a
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ed + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ee + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jZ != 0 {
		goto ci
	}
	j0 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[67])))
	ef = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ef {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ef + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
ci:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j1 != 0 {
		goto ck
	}
	j2 = m.G26
	eg = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < eg {
		goto cl
	}
	j3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(j3))) = eg + 1
cl:
	j4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j4
ck:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j5 != 0 {
		goto cm
	}
	j6 = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < eh {
		goto cn
	}
	j7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j7))) = eh + 1
cn:
	j8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j8
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ei != 0 {
		cU = ei
		goto co
	}
	j9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[68])))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	cU = bH
co:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ek != 0 {
		P = cU
		B = ek
		goto a
	}
	ka = m.G14
	el = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < el {
		goto cq
	}
	kb = m.G14
	*(*int32)(unsafe.Add(a, uint32(kb))) = el + 1
cq:
	em = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	P = cU
	B = em
	goto a
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	goto az
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ea {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ea + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	goto aA
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d9 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d9 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	goto aB
aD:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d8 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d8 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cM
	goto aC
bV:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d7 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d7 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	goto aD
bH:
	en = a4 + 8377
	goto bI
bJ:
	eo = 3
	goto bK
aE:
	iW = 0
	ao = iS
	ap = iW
	aq = b
	ar = iT
	as = iU
	at = iV
	au = iW
	goto b
n:
	iS = cd
	iT = ce
	iU = 0
	iV = cf
	goto aE
bM:
	ki = m.G26
	if Q == ki {
		goto aF
	}
	kj = m.G14
	if Q == kj {
		goto aF
	}
	kk = m.G5
	if Q != kk {
		goto cw
	}
aF:
	kl = m.G26
	es = base.B2i32(Q == kl)
cx:
	if es != 0 {
		goto cy
	}
	e = s
	goto k
cw:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if eq <= er {
		es = er
		goto cx
	}
	cd = s
	ce = eq
	cf = 763
	goto n
cy:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R == 0 {
		cd = s
		ce = 0
		cf = 764
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = et + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eu + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = P
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ev + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = s
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ew {
		e = R
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ex
	if ex != 0 {
		e = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = R
	goto k
aq:
	cd = e
	ce = iR
	cf = 766
	goto n
Q:
	iN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iN {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iO
	if iO != 0 {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ag = bx
	ah = b
	ai = by
	aj = bz
	ak = e
	al = bA
	am = bB
	an = bC
	goto e
c:
	if Z == 0 {
		ag = aa
		ah = b
		ai = ab
		aj = ac
		ak = e
		al = ad
		am = ae
		an = af
		goto e
	}
	bw = Z
	bx = aa
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	goto Q
o:
	iL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iL {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iM
	if iM != 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	goto c
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aH:
	if dP == 0 {
		Z = dI
		aa = dJ
		ab = dK
		ac = dL
		ad = dM
		ae = dN
		af = dO
		goto c
	}
	aG = dI
	aH = dJ
	aI = dK
	aJ = dL
	aK = dM
	aL = dN
	aM = dO
	aN = dP
	goto o
R:
	iS = e
	iT = f
	iU = dz
	iV = dA
	goto aE
S:
	dz = 0
	dA = 772
	goto R
d:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = is + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, mr, b+112, int32(-2147483646), int32(0))
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < it {
		goto aI
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iu
	if iu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if aF != 0 {
		goto cD
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 789
	au = v
	goto b
aJ:
	dy = 0
	t = dy
	p = ir
	u = dy
	v = dy
	goto d
T:
	dz = 0
	dA = 774
	goto R
U:
	b3 = 0
	bw = A
	bx = b3
	by = b3
	bz = b3
	bA = 775
	bB = b3
	bC = f
	goto Q
V:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	t = dt
	p = du
	u = dv
	v = dx
	goto d
aK:
	lW = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[70])))
	if hy != 0 {
		goto cE
	}
	lX = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[71])))
	lY = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dj, lY)
	a = m.M
	if bp == 0 {
		goto cF
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hA {
		L = bp
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hA + 1
	L = bp
aL:
	l6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l7 = m.G32
	if l6 == l7 {
		goto cG
	}
	bq = L
	aA = 0
	hH = -2147483645
	hI = b + 112 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	b0 = Fn2583(m, bq, hI, hH)
	a = m.M
	if aA == 0 {
		goto W
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hJ {
		goto W
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hK
	if hK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	hL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hL {
		goto aM
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hM
	if hM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	if b0 == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		ir = b0
		goto aJ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	Y = 0
	if hO == Y {
		dt = Y
		du = b0
		dv = Y
		dw = f
		dx = Y
		goto V
	}
	t = Y
	p = b0
	u = Y
	v = Y
	goto d
f:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto aN
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	dB = bi
	dC = bk
	dD = bl
	dE = bm
	dF = bn
	dG = bj
	dH = bo
	goto bT
aO:
	X = hp
	bi = hq
	bj = hr
	bk = hu
	bl = hs
	bm = 0
	bn = ht
	bo = hv
	goto f
p:
	fn = b + 112 | 4
	c1 = 0
	j = c1
	k = c1
	l = c1
	d = a8
	z = bT
g:
	if a9 != 0 {
		goto cI
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k1 = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k0 != k1 {
		goto cJ
	}
	if fo <= z {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(k2+z<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fp < 1073741824 {
		c4 = c2
		fr = fp
		goto aP
	}
	c5 = c2
aQ:
	n = c5
	av = z + 1
cK:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k6 = m.G13
	if fw == k6 {
		goto cL
	}
	k7 = m.G11
	if fw != k7 {
		goto cM
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fx != 2 {
		ba = fx
		goto aR
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fz {
		fA = fy
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fz + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = k8
cN:
	c6 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if fB <= 1073741823 {
		fI = bU
		fJ = fB
		c8 = c6
		goto aS
	}
	bb = bU
	bc = c6
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		h = bb
		o = bc
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL == 0 {
		fQ = n
		fR = bb
		fS = bc
		goto aU
	}
	h = bb
	o = bc
r:
	if k == 0 {
		goto X
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto X
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if l == 0 {
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	lj = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[68])))
	fX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fX {
		H = da
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX + 1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[68])))
	H = ll
cO:
	if j == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f0 + 1
cP:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	V = m.Env.PyObject_VectorcallMethod(m, ln, b+112, int32(-2147483647), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	if V != 0 {
		goto cQ
	}
	di = 781
aW:
	hi = H
	hj = di
cR:
	ag = hi
	ah = b
	ai = g
	aj = h
	ak = e
	al = hj
	am = o
	an = d
	goto e
aX:
	if 1073741823 < c0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = bQ
	bT = bR
	a9 = bS
	goto p
cS:
	kY = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+112))
	if fk != 0 {
		goto cT
	}
	fl = 0
	hp = x
	hq = fl
	hr = a8
	hs = fj
	ht = fi
	hu = bK
	hv = fl
	goto aO
s:
	bP = 0
	X = bL
	bi = bP
	bj = bM
	bk = bP
	bl = bN
	bm = bP
	bn = bO
	bo = bP
	goto f
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eL + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eM = 0
	eN = m.Env.PyObject_VectorcallMethod(m, kE, b+112, int32(-2147483646), eM)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aY
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if eN != 0 {
		f = eN
		goto au
	}
	cd = e
	ce = eM
	cf = 769
	goto n
cV:
	kz = m.Env.PyUnicode_Equal(m, w, a6)
	a = m.M
	a7 = base.B2i32(kz != 0)
	goto m
l:
	eD = 766
	G = m.Env.PyObject_RichCompare(m, w, a6, int32(2))
	a = m.M
	if G != 0 {
		goto cW
	}
	eE = 0
	bL = w
	bM = eE
	bN = eE
	bO = eD
	goto s
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kr = m.G25
	if cW == kr {
		goto l
	}
	ks = m.G27
	if cW != ks {
		goto cX
	}
	if w != a6 {
		goto l
	}
	a7 = 1
	goto m
cX:
	kt = m.G33
	if cW != kt {
		goto l
	}
	if w != a6 {
		goto cV
	}
	a7 = 1
	goto m
cW:
	ku = m.G26
	if G == ku {
		goto aZ
	}
	kv = m.G14
	if G == kv {
		goto aZ
	}
	kw = m.G5
	if G != kw {
		goto cY
	}
aZ:
	kx = m.G26
	cX = base.B2i32(G == kx)
cZ:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eF {
		goto a0
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eG
	if eG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	eH = 0
	if eH <= cX {
		a7 = cX
		goto m
	}
	bL = w
	bM = eH
	bN = 0
	bO = eD
	goto s
cY:
	ky = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cX = ky
	goto cZ
bS:
	kI = m.G26
	if D == kI {
		goto a1
	}
	kJ = m.G14
	if D == kJ {
		goto a1
	}
	kK = m.G5
	if D != kK {
		goto c0
	}
a1:
	kL = m.G26
	eZ = base.B2i32(D == kL)
c1:
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e0 {
		goto a2
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e1
	if e1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	if eZ != 0 {
		goto c2
	}
	kM = m.G26
	if f == kM {
		goto a3
	}
	kN = m.G14
	if f == kN {
		goto a3
	}
	kO = m.G5
	if f != kO {
		goto c3
	}
a3:
	kP = m.G26
	hy = base.B2i32(f == kP)
	goto aK
c0:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eX <= eY {
		eZ = eY
		goto c1
	}
	bL = D
	bM = f
	bN = eX
	bO = 770
	goto s
c2:
	kQ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[68])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e4 {
		a8 = cZ
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e4 + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[68])))
	a8 = kS
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e5 {
		goto a4
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e6
	if e6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[72])))
	if T != 0 {
		goto c6
	}
	fd = c
c7:
	bJ = 0
	Z = fd
	aa = bJ
	ab = bJ
	ac = bJ
	ad = 778
	ae = bJ
	af = a8
	goto c
c3:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if e2 <= e3 {
		hy = e3
		goto aK
	}
	dz = e2
	dA = 771
	goto R
c8:
	fe = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kW = m.G11
	if fe == kW {
		goto c9
	}
	kX = m.G13
	if fe != kX {
		goto da
	}
c9:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if ff <= 1073741823 {
		goto db
	}
	g = x
	bT = 0
	a9 = 0
	goto p
c6:
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = e8 + 1
dc:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[73])))
	x = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483647), T)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto a5
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto a6
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	if x != 0 {
		goto c8
	}
	fd = 0
	goto c7
da:
	fi = 778
	fj = 0
	bK = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bK != 0 {
		goto cS
	}
	bL = x
	bM = a8
	bN = fj
	bO = fi
	goto s
db:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	fh = 0
	c0 = fg
	bQ = x
	bR = fh
	bS = fh
	goto aX
cT:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	c0 = kZ
	bQ = bK
	bR = -1
	bS = fk
	goto aX
a7:
	hl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hl {
		goto a8
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hm
	if hm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	lS = Fn2729(m)
	a = m.M
	if lS != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hk
	hn = m.G1
	if U != 0 {
		goto de
	}
	ho = 29060
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn + ho
	lT = m.G34
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, hn+55889, b+64)
	a = m.M
dd:
	Z = U
	aa = j
	ab = g
	ac = k
	ad = 778
	ae = l
	af = d
	goto c
aa:
	di = 782
	goto aW
ab:
	di = 784
	goto aW
a9:
	hi = i
	hj = hh
	goto cR
dg:
	hh = 788
	goto a9
q:
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	dt = j
	du = d
	dv = k
	dw = g
	dx = l
	goto V
cI:
	fs = m.T0[a9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if fs != 0 {
		n = fs
		av = z
		goto cK
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto q
	}
	k3 = m.G15
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn2615(m, ft, k4)
	a = m.M
	if k5 != 0 {
		goto dh
	}
	aO = j
	aP = b
	aQ = g
	aR = k
	aS = e
	aT = 778
	aU = l
	aV = d
	goto E
aP:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fr + 1
	c5 = c4
	goto aQ
cJ:
	if fo <= z {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	fq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fq {
		c5 = c3
		goto aQ
	}
	c4 = c3
	fr = fq
	goto aP
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aU:
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	h = fR
	o = fS
	goto r
di:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto ba
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(lg)+112))
	U = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if U != 0 {
		goto dj
	}
	hk = 0
	goto a7
bb:
	hp = n
	hq = j
	hr = d
	hs = k
	ht = 778
	hu = g
	hv = l
	goto aO
cM:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto di
	}
	goto bb
aS:
	*(*int32)(unsafe.Add(a, uint32(c8))) = fJ + 1
	bb = fI
	bc = c8
	goto aT
dk:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fG {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fG + 1
dl:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= fH {
		bb = bV
		bc = c7
		goto aT
	}
	fI = bV
	fJ = fH
	c8 = c7
	goto aS
aR:
	if ba < 3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	k9 = m.G1
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+106887, b+32)
	a = m.M
	goto bb
cL:
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fC == 2 {
		goto dk
	}
	ba = fC
	goto aR
dm:
	fD = 0
	if ba < fD {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	fE = m.G1
	if ba == 1 {
		goto do
	}
	fF = 29060
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE + fF
	ld = m.G34
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, fE+55889, b+48)
	a = m.M
dn:
	X = n
	bi = j
	bj = d
	bk = g
	bl = k
	bm = fD
	bn = 778
	bo = l
	goto f
do:
	fF = 107423
	goto dp
dj:
	bd = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bd == 0 {
		hk = 1
		goto a7
	}
	lh = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	li = Fn2728(m, lh, 2)
	a = m.M
	if !(0 <= li) {
		dI = U
		dJ = j
		dK = g
		dL = k
		dM = 778
		dN = l
		dO = d
		dP = y
		b5 = bd
		goto aG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		h = U
		o = bd
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		h = U
		o = bd
		goto r
	}
	fQ = y
	fR = U
	fS = bd
	goto aU
cQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f4 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = f4 + 1
dq:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	aw = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto bc
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	f8 = 781
	if aw == 0 {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = 0
		bn = f8
		bo = o
		goto f
	}
	f9 = Fn2716(m, V, aw)
	a = m.M
	if !(0 <= f9) {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = aw
		bn = f8
		bo = o
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ga {
		goto bd
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gb
	if gb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bd:
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto be
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
be:
	ge = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[70])))
	bW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[71])))
	lr = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, lq, bW, lr)
	a = m.M
	if f9 == 0 {
		goto dr
	}
	if E == 0 {
		goto ds
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		I = E
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
	I = E
bf:
	lv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lw = m.G32
	if lv == lw {
		goto dt
	}
	be = I
	gm = -2147483645
	ax = 0
	gn = fn
du:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	bX = Fn2583(m, be, gn, gm)
	a = m.M
	if ax == 0 {
		goto ac
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gp {
		goto ac
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gq
	if gq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	gr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gr {
		goto bg
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gs
	if gs != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	if bX == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gt {
		i = bX
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gu
	if gu == 0 {
		gK = bX
		goto bh
	}
	i = bX
t:
	lC = m.G26
	if d == lC {
		goto bi
	}
	lD = m.G14
	if d == lD {
		goto bi
	}
	lE = m.G5
	if d != lE {
		goto dv
	}
bi:
	lF = m.G26
	gM = base.B2i32(d == lF)
dw:
	if gM != 0 {
		goto dx
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gN + 1
dy:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	hg = i
dz:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
	l = o
	d = hg
	z = av
	goto g
bh:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = gK
	goto t
dr:
	if E == 0 {
		goto dA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		J = E
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gv + 1
	J = E
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lB = m.G32
	if lA == lB {
		goto dB
	}
	bf = J
	gC = -2147483645
	ay = 0
	gD = fn
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	bY = Fn2583(m, bf, gD, gC)
	a = m.M
	if ay == 0 {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gG {
		goto bk
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gH
	if gH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bk:
	if bY == 0 {
		goto ab
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gI {
		i = bY
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gJ
	if gJ != 0 {
		i = bY
		goto t
	}
	gK = bY
	goto bh
ds:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto dD
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, gg, lt)
	a = m.M
	if lu == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	gh = Fn2594(m, bW)
	a = m.M
	if gh == 0 {
		goto aa
	}
	I = gh
	goto bf
dt:
	db = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gi + 1
dE:
	gj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gj {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gj + 1
dF:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto bl
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	be = db
	gm = 4
	ax = dc
	gn = b + 112
	goto du
dA:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dG
	}
	lx = m.G20
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, gw, ly)
	a = m.M
	if lz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	gx = Fn2594(m, bW)
	a = m.M
	if gx == 0 {
		goto ab
	}
	J = gx
	goto bj
dB:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	de = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gy + 1
dH:
	gz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gz {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gz + 1
dI:
	gA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gA {
		goto bm
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gB
	if gB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	bf = dd
	gC = 4
	ay = de
	gD = b + 112
	goto dC
dv:
	gL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gL {
		gM = gL
		goto dw
	}
	hh = 785
	goto a9
bn:
	goto dg
dx:
	gQ = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[70])))
	df = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[74])))
	lH = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lG, df, lH)
	a = m.M
	if bg == 0 {
		goto dJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gR {
		K = bg
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gR + 1
	K = bg
bo:
	lL = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[75])))
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gV == 0 {
		goto dK
	}
	lN = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, K, gU)
	a = m.M
	F = lN
dL:
	if F != 0 {
		goto dM
	}
	bw = K
	bx = i
	by = g
	bz = h
	bA = 788
	bB = o
	bC = d
	goto Q
dJ:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dN
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gS, lJ)
	a = m.M
	if lK == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gT = Fn2594(m, df)
	a = m.M
	if gT == 0 {
		goto bn
	}
	K = gT
	goto bo
dK:
	lO = m.Env.PyObject_GetAttr(m, K, gU)
	a = m.M
	F = lO
	goto dL
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gW {
		goto bp
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gX
	if gX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bp:
	W = m.Env.PyList_New(m, int32(2))
	a = m.M
	if W == 0 {
		aG = 0
		aH = i
		aI = g
		aJ = h
		aK = 788
		aL = o
		aM = d
		aN = F
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gY + 1
dO:
	gZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = d
	g0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g0 {
		g1 = gZ
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g0 + 1
	lP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g1 = lP
dP:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = i
	lQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lR = m.G32
	if lQ == lR {
		goto dQ
	}
	az = 0
	g6 = -2147483647
	g7 = b + 116
	bh = F
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	bZ = Fn2583(m, bh, g7, g6)
	a = m.M
	if az == 0 {
		goto ae
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	ha = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ha {
		goto bq
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hb
	if hb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		goto br
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hd
	if hd != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
br:
	if bZ != 0 {
		goto dS
	}
	aO = i
	aP = b
	aQ = g
	aR = h
	aS = e
	aT = 788
	aU = o
	aV = d
	goto E
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
dT:
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
dU:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto bs
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	az = dh
	g6 = 2
	g7 = b + 112
	bh = dg
	goto dR
dS:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < he {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hf
	if hf != 0 {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hg = bZ
	goto dz
de:
	ho = 107423
	goto df
cE:
	l8 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[74])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dm, l9)
	a = m.M
	if br == 0 {
		goto dV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hP {
		N = br
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hP + 1
	N = br
bt:
	md = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[75])))
	me = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if hT == 0 {
		goto dW
	}
	mf = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	A = mf
dX:
	if A != 0 {
		goto dY
	}
	bs = 0
	aG = bs
	aH = bs
	aI = bs
	aJ = bs
	aK = 774
	aL = bs
	aM = f
	aN = N
	goto o
cF:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dZ
	}
	lZ = m.G20
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, hB, l4)
	a = m.M
	if l5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hC = Fn2594(m, dj)
	a = m.M
	if hC == 0 {
		goto S
	}
	L = hC
	goto aL
cG:
	dk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hD + 1
d0:
	hE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hE {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hE + 1
d1:
	hF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hF {
		goto bu
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hG
	if hG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bq = dk
	aA = dl
	hH = 4
	hI = b + 112
	goto cH
dV:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto d2
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hQ, mb)
	a = m.M
	if mc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	hR = Fn2594(m, dm)
	a = m.M
	if hR == 0 {
		goto T
	}
	N = hR
	goto bt
dW:
	mg = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	A = mg
	goto dX
dY:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bv:
	hW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[70])))
	dn = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[71])))
	mi = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mh, dn, mi)
	a = m.M
	if bt == 0 {
		goto d3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hX {
		O = bt
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX + 1
	O = bt
bw:
	mm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mn = m.G32
	if mm == mn {
		goto d4
	}
	aB = 0
	h4 = b + 112 | 4
	bu = O
	h5 = -2147483645
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	dq = Fn2583(m, bu, h4, h5)
	a = m.M
	if aB == 0 {
		goto af
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h6 {
		goto af
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h7
	if h7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
af:
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h8 {
		goto bx
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h9
	if h9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	if dq == 0 {
		goto U
	}
	aC = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aC != 0 {
		goto d6
	}
	b1 = 0
	aG = A
	aH = b1
	aI = b1
	aJ = b1
	aK = 775
	aL = b1
	aM = f
	aN = dq
	goto o
d3:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto d7
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, hY, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	hZ = Fn2594(m, dn)
	a = m.M
	if hZ == 0 {
		goto U
	}
	O = hZ
	goto bw
d4:
	do = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < h0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = h0 + 1
d8:
	h1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h1 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h1 + 1
d9:
	h2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h2 {
		goto by
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h3
	if h3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
by:
	aB = dp
	h4 = b + 112
	bu = do
	h5 = 4
	goto d5
d6:
	ia = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ia {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ia + 1
ea:
	ib = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(ib))) = f
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mp = m.G32
	if mo == mp {
		goto eb
	}
	bv = A
	aD = 0
	ih = b + 116
	ii = -2147483647
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	b2 = Fn2583(m, bv, ih, ii)
	a = m.M
	if aD == 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ij {
		goto ag
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ik
	if ik != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	il = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < il {
		goto bz
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = im
	if im != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bA:
	if b2 == 0 {
		goto T
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ip {
		ir = b2
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iq
	aE = 0
	if iq != 0 {
		t = aE
		p = b2
		u = aE
		v = aE
		goto d
	}
	dt = aE
	du = b2
	dv = aE
	dw = f
	dx = aE
	goto V
eb:
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ic {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ic + 1
ed:
	id = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < id {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = id + 1
ee:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto bB
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bB:
	bv = dr
	aD = ds
	ih = b + 112
	ii = 2
	goto ec
cD:
	iv = Fn2746(m, p, aF)
	a = m.M
	if !(0 <= iv) {
		aO = t
		aP = b
		aQ = aF
		aR = u
		aS = e
		aT = 789
		aU = v
		aV = p
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iw {
		goto bC
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ix
	if ix != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	if iv == 0 {
		goto h
	}
	ms = m.G26
	if B == ms {
		goto bD
	}
	mt = m.G14
	if B == mt {
		goto bD
	}
	mu = m.G5
	if B != mu {
		goto ef
	}
bD:
	mv = m.G26
	iz = base.B2i32(B == mv)
eg:
	if iz == 0 {
		goto eh
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iA {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iA + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b4 = m.Env.PyObject_VectorcallMethod(m, mx, b+112, int32(-2147483645), int32(0))
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bE
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	if b4 != 0 {
		goto ej
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 791
	au = v
	goto b
h:
	iF = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG <= 1073741823 {
		goto ek
	}
	bD = e
	aW = iF
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
ef:
	iy = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= iy {
		iz = iy
		goto eg
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 790
	au = v
	goto b
eh:
	my = m.Env.PyObject_DelItem(m, c, q)
	a = m.M
	if 0 <= my {
		goto el
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 793
	au = v
	goto b
ej:
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iD {
		goto h
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iE
	if iE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto h
el:
	mz = m.Env.PyObject_SetItem(m, c, q, p)
	a = m.M
	if 0 <= mz {
		goto h
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 794
	au = v
	goto b
ek:
	iH = m.G5
	*(*int32)(unsafe.Add(a, uint32(iH))) = iG + 1
	bD = e
	aW = iH
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
bU:
	iI = 0
	dI = iI
	dJ = dB
	dK = dC
	dL = dD
	dM = dF
	dN = dH
	dO = dG
	dP = iI
	b5 = dE
	goto aG
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lu, b, eU, lv, cw, eV, dC, eW, dD, eX, dE, lw, lx, dF, eY, dG int32
	var eZ, cx, ly, lz, lA, dH, lB, lC, e0, dI, dJ, e1, lD, e2, e3, dK int32
	var bm, bn, lE, lF, lG, lH, e4, bo, y, P, lI, lJ, e5, A, e6, e7 int32
	var lK, lL, dL, o, e8, e9, fa, fb, af, lM, lN, aB, lO, fc, lP, fd int32
	var lQ, lR, ag, dM, fe, ff, lS, lT, dN, dO, fg, fh, fi, fj, dP, fk int32
	var bJ, fl, lU, lV, bK, fm, fn, fo, dQ, fp, fq, fr, Q, fs, dR, e int32
	var ft, lW, lX, fu, fv, fw, cy, aX, lY, fx, fy, v, dS, cz, dT, H int32
	var c, d, bL, lZ, l4, fz, l5, dU, fA, dV, fB, fC, dW, dX, fD, fE int32
	var l6, l7, l8, fF, fG, l9, dY, ma, fH, mb, mc, md, me, cA, I, mf int32
	var dZ, fI, mg, mh, fJ, fK, cB, fL, mi, mj, fM, fN, d0, f, fO, fP int32
	var bM, mk, fQ, ml, fR, mm, mn, B, cC, fS, mo, mp, fT, fU, fV, cD int32
	var mq, fW, bp, mr, d1, cE, cF, cG, fX, h, cH, bN, bO, r, i, l int32
	var s, J, t, ms, mt, fY, mu, d2, fZ, d3, f0, d4, f1, d5, f2, f3 int32
	var mv, mw, mx, f4, f5, my, f6, mz, f7, mA, mB, f8, f9, ga, gb, gc int32
	var p, bq, gd, mC, mD, ge, gf, cI, gg, mE, gh, d6, gi, gj, bP, mF int32
	var mG, mH, mI, d7, gk, gl, gm, mJ, mK, mL, cJ, gn, d8, gp, d9, gq int32
	var gr, bQ, bR, gs, gt, ea, C, gu, gv, gw, mM, eb, aY, bS, gx, mN int32
	var mO, gy, gz, gA, gB, gC, z, g, gD, gE, gF, gG, gH, gI, mP, mQ int32
	var D, gJ, gK, ec, cK, mR, bT, mS, mT, ed, mU, mV, mW, ah, mX, mY int32
	var mZ, m0, m1, ee, gL, gM, gN, gO, m2, bU, gP, gQ, cL, j, gR, gS int32
	var ef, gT, gU, m3, gV, aZ, gW, eg, aC, m4, u, gX, gY, m5, m6, gZ int32
	var g0, cM, g1, m7, g2, eh, g3, g4, bV, m8, m9, na, nb, ei, g5, g6 int32
	var g7, nc, nd, ne, cN, g8, ej, g9, ek, ha, hb, bW, bX, hc, hd, el int32
	var E, he, hf, nf, em, a0, bY, ng, nh, hg, hh, hi, hj, hk, q, w int32
	var hl, hm, hn, ho, ni, bZ, nj, nk, en, nl, nm, nn, no, hp, ai, np int32
	var nq, nr, ns, nt, eo, hq, hr, hs, ht, nu, ep, cO, cP, nv, nw, nx int32
	var hu, aj, ny, cQ, nz, nA, nB, hv, aD, nC, nD, hw, nE, nF, hx, hy int32
	var hz, hA, hB, ak, hC, hD, hE, hF, hG, cR, hH, nG, nH, hI, hJ, hK int32
	var hL, hM, hN, cS, hO, nI, nJ, hP, nK, nL, eq, aE, aF, hQ, hR, nM int32
	var er, nN, b0, hS, hT, nO, nP, nQ, hU, al, nR, hV, nS, hW, nT, nU int32
	var am, hX, hY, hZ, h0, nV, nW, es, et, h1, h2, h3, h4, b1, h5, br int32
	var h6, a1, h7, h8, h9, ia, cT, ib, ic, nX, id, nY, ie, nZ, n0, K int32
	var ig, ih, n1, n2, an, ii, eu, ij, ik, il, im, cU, in, n3, n4, io int32
	var L, ip, iq, ir, cV, is, n5, n6, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, n7, iI, iJ, n8, n9, oa, cW, cX, iK int32
	var iL, iM, iN, iO, iP, iQ, ev, ew, iR, iS, iT, ob, iU, iV, oc, od int32
	var oe, ex, ey, ez, eA, eB, eC, n, bs, iW, of, og, iX, iY, cY, iZ int32
	var oh, i0, eD, i1, i2, b2, oi, oj, ok, ol, eE, i3, i4, i5, om, on int32
	var oo, cZ, i6, eF, i7, eG, i8, i9, b3, b4, ja, jb, eH, F, jc, jd int32
	var op, eI, a2, b5, je, oq, or, bt, jf, jg, jh, ji, jj, x, k, jk int32
	var jl, jm, jn, jo, jp, os, ot, G, jq, jr, eJ, c0, ou, b6, ov, ow int32
	var eK, ox, oy, oz, ao, oA, oB, oC, oD, oE, eL, js, jt, ju, oF, b7 int32
	var jv, jw, oG, eM, oH, jx, oI, oJ, oK, oL, c1, eN, N, oM, eO, jy int32
	var oN, oO, jz, jA, c2, jB, oP, oQ, jC, O, jD, jE, jF, c3, jG, oR int32
	var oS, jH, jI, jJ, jK, bu, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, aG, j1, j2, eP, j3, j4, j5, oT, j6, j7 int32
	var oU, oV, oW, b8, b9, ca, cb, cc, cd, j8, j9, ka, kb, kc, kd, ce int32
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, eQ, eR, eS int32
	var eT, kr, ks, kt, ku, kv, bv, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, kw, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bw, bx, aV int32
	var a3, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, kx, ky, kz, kA int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, kB, kC, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, cf, cg, aW, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, kY, bl, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, dx int32
	var ll, lm, dy, ln, lo, ct, dz, oX, oY, oZ, dA, lp, lq, dB, lr, ls int32
	var lt, cu, cv int32
	var o0 int64
	_, _, _, _, _, _, _, _, _, _, _ = lA, mI, mL, nb, ne, oa, oe, ol, oo, oW, oZ
	lu = m.G0
	b = lu - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 0
	eU = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lv
	o0 = *(*int64)(unsafe.Add(a, uint32(eU)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o0
	if l3 == 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cw < 0 {
		goto i
	}
	if cw == 0 {
		goto af
	}
	eV = l1 + l2<<2
	switch l2 {
	case 0:
		goto bF
	case 1:
		goto ag
	case 2:
		goto bG
	default:
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cx + 689
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx + 29060
	ly = m.G16
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, cx+106803, b+144)
	a = m.M
j:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dB == 0 {
		goto C
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lr {
		goto C
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ls
	if ls != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
C:
	lt = m.G1
	Fn2591(m, lt+667, 879, lt+2886)
	a = m.M
	cu = b
	cv = 0
k:
	m.G0 = cu + 240
	return cv
i:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dA == 0 {
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lp {
		goto j
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lq
	if lq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dz + 689
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dz + 29060
	oX = m.G16
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_Format(m, oY, dz+106803, b+176)
	a = m.M
	goto i
bI:
	ct = bm + 2
	goto d
bJ:
	ct = bm + 3
	goto d
l:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	y = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	P = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[79])))
	e5 = b + 228
	A = Fn2583(m, lJ, e5, -2147483648)
	a = m.M
	if A != 0 {
		goto bK
	}
	fa = 889
	fb = 0
bL:
	af = 0
	R = b
	S = af
	T = af
	U = af
	V = P
	W = A
	X = fa
	Y = fb
	Z = af
	aa = af
	ab = af
	ac = af
	ad = af
	ae = af
a:
	kY = m.G1
	Fn2591(m, kY+667, X, kY+2886)
	a = m.M
	bl = R
	ch = S
	ci = T
	cj = U
	ck = V
	cl = W
	cm = Y
	cn = Z
	co = aa
	cp = ab
	cq = ac
	cr = ad
	cs = ae
bM:
	if cl == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
D:
	if cn == 0 {
		goto E
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k1 {
		goto E
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k2
	if k2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
E:
	if ch == 0 {
		goto F
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < k3 {
		goto F
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = k4
	if k4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
F:
	if cs == 0 {
		goto G
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto G
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = k6
	if k6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
G:
	if cr == 0 {
		goto H
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k7 {
		goto H
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k8
	if k8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
H:
	if cq == 0 {
		goto I
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k9 {
		goto I
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = la
	if la != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
I:
	if cp == 0 {
		goto J
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lb {
		goto J
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lc
	if lc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	if ci == 0 {
		goto K
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ld {
		goto K
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = le
	if le != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
K:
	if co == 0 {
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lf {
		goto L
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lg
	if lg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
L:
	if cj == 0 {
		goto M
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lh {
		goto M
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = li
	if li != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	if cm == 0 {
		goto N
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lj {
		goto N
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lk
	if lk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+200))
	if dx == 0 {
		goto O
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ll {
		goto O
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lm
	if lm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
O:
	dy = *(*int32)(unsafe.Add(a, uint32(bl)+204))
	if dy == 0 {
		cu = bl
		cv = ck
		goto k
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ln {
		cu = bl
		cv = ck
		goto k
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = lo
	if lo != 0 {
		cu = bl
		cv = ck
		goto k
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	cu = bl
	cv = ck
	goto k
ah:
	e0 = (2 - l2) & 3
	if e0 == 0 {
		dK = l2
		goto bN
	}
	dI = l2
	dJ = b + 200 + l2<<2
	e1 = e0
bO:
	lD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if lD == 0 {
		ct = dI
		goto d
	}
	e2 = dI + 1
	e3 = e1 + -1
	if e3 != 0 {
		dI = e2
		dJ = dJ + 4
		e1 = e3
		goto bO
	}
	dK = e2
bN:
	if uint32(l2+1) < 3 {
		goto l
	}
	bm = dK
	bn = b + 200 + dK<<2
bP:
	lE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if lE == 0 {
		ct = bm
		goto d
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if lF != 0 {
		goto bQ
	}
	ct = bm + 1
	goto d
bF:
	dH = 0
	lB = m.G1
	lC = Fn2694(m, l3, eV, b+224, dH, b+200, l2, cw, lB+689, dH)
	a = m.M
	if lC < dH {
		goto i
	}
	goto ah
af:
	if l2 != 2 {
		goto bH
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	eY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < eY {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = eY + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < eZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = eZ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dG
	goto l
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	eX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < eX {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = eX + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = 0
	lw = m.G1
	lx = Fn2694(m, l3, eV, b+224, dE, b+200, l2, cw, lw+689, dE)
	a = m.M
	if lx < dE {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ah
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < eW {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = eW + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dC
	goto ag
bQ:
	lG = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	if lG == 0 {
		goto bI
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	if lH == 0 {
		goto bJ
	}
	e4 = bm + 4
	if e4 != 2 {
		bm = e4
		bn = bn + 16
		goto bP
	}
	goto l
bV:
	if o != A {
		goto bW
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[80])))
	aB = Fn2582(m, lN)
	a = m.M
	if aB != 0 {
		goto bX
	}
	cf = 894
	cg = dL
m:
	aW = 0
	R = b
	S = aW
	T = aW
	U = aW
	V = P
	W = A
	X = cf
	Y = cg
	Z = o
	aa = aW
	ab = aW
	ac = aW
	ad = aW
	ae = aW
	goto a
bK:
	e6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e6 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e6 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
	e7 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	dL = 0
	o = m.Env.PyObject_VectorcallMethod(m, lL, b+224, int32(-2147483645), dL)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	if o != 0 {
		goto bV
	}
	fa = 890
	fb = dL
	goto bL
aj:
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
	R = kJ
	S = kK
	T = kL
	U = kM
	V = kN
	W = kO
	X = kP
	Y = kQ
	Z = kR
	aa = kS
	ab = kT
	ac = kU
	ad = kV
	ae = kW
	goto a
n:
	if a4 == 0 {
		goto P
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kD {
		goto P
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kE
	if kE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	if bk == 0 {
		goto Q
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kF {
		goto Q
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kG
	if kG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Q:
	if bj == 0 {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kH {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kI
	if kI != 0 {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kJ = a5
	kK = a6
	kL = a7
	kM = a8
	kN = a9
	kO = ba
	kP = bb
	kQ = bc
	kR = bd
	kS = be
	kT = bf
	kU = bg
	kV = bh
	kW = bi
	kX = bj
	goto aj
ak:
	kB = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kB {
		a4 = dg
		a5 = dh
		a6 = di
		a7 = dj
		a8 = dk
		a9 = dl
		ba = dm
		bb = dn
		bc = do
		bd = dp
		be = dq
		bf = dr
		bg = ds
		bh = dt
		bi = du
		bj = dv
		bk = dw
		goto n
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kC
	if kC != 0 {
		a4 = dg
		a5 = dh
		a6 = di
		a7 = dj
		a8 = dk
		a9 = dl
		ba = dm
		bb = dn
		bc = do
		bd = dp
		be = dq
		bf = dr
		bg = ds
		bh = dt
		bi = du
		bj = dv
		bk = dw
		goto n
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	a4 = dg
	a5 = dh
	a6 = di
	a7 = dj
	a8 = dk
	a9 = dl
	ba = dm
	bb = dn
	bc = do
	bd = dp
	be = dq
	bf = dr
	bg = ds
	bh = dt
	bi = du
	bj = dv
	bk = dw
	goto n
e:
	kx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kx {
		goto al
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ky
	if ky != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
al:
	if aV == 0 {
		goto R
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kz {
		goto R
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kA
	if kA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	if bw == 0 {
		a4 = bx
		a5 = b
		a6 = e
		a7 = by
		a8 = bz
		a9 = P
		ba = A
		bb = bA
		bc = bB
		bd = o
		be = bC
		bf = bD
		bg = bE
		bh = bF
		bi = bG
		bj = bH
		bk = bI
		goto n
	}
	df = bw
	dg = bx
	dh = b
	di = e
	dj = by
	dk = bz
	dl = P
	dm = A
	dn = bA
	do = bB
	dp = o
	dq = bC
	dr = bD
	ds = bE
	dt = bF
	du = bG
	dv = bH
	dw = bI
	goto ak
c:
	bw = aH
	bx = aI
	aV = aJ
	a3 = aK
	by = aL
	bz = aM
	bA = aN
	bB = aO
	bC = aP
	bD = aQ
	bE = aR
	bF = aS
	bG = aT
	bH = 0
	bI = aU
	goto e
b:
	kw = 0
	aH = ap
	aI = kw
	aJ = aq
	aK = ar
	aL = as
	aM = at
	aN = au
	aO = av
	aP = aw
	aQ = ax
	aR = ay
	aS = az
	aT = aA
	aU = kw
	goto c
o:
	ap = 0
	aq = c4
	ar = c5
	as = c6
	at = c7
	au = c8
	av = c9
	aw = da
	ax = db
	ay = dc
	az = dd
	aA = de
	goto b
am:
	bv = 0
	c4 = bv
	c5 = kr
	c6 = bv
	c7 = bv
	c8 = ks
	c9 = bv
	da = bv
	db = bv
	dc = kt
	dd = ku
	de = kv
	goto o
S:
	kr = eQ
	ks = eR
	kt = 0
	ku = eS
	kv = eT
	goto am
an:
	kq = 0
	aH = kq
	aI = ke
	aJ = kf
	aK = kg
	aL = kh
	aM = ki
	aN = kj
	aO = kk
	aP = kl
	aQ = km
	aR = kn
	aS = ko
	aT = kp
	aU = kq
	goto c
ao:
	ce = 0
	ke = j8
	kf = ce
	kg = v
	kh = ce
	ki = ce
	kj = j9
	kk = ce
	kl = ce
	km = ka
	kn = kb
	ko = kc
	kp = kd
	goto an
f:
	j8 = b9
	j9 = ca
	ka = 0
	kb = cb
	kc = cc
	kd = cd
	goto ao
ap:
	j4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j4 {
		goto aq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j5
	if j5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	oT = Fn2729(m)
	a = m.M
	if oT != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j3
	j6 = m.G1
	if a2 != 0 {
		goto b0
	}
	j7 = 29060
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j6 + j7
	oU = m.G34
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, j6+55889, b+32)
	a = m.M
bZ:
	b8 = 0
	c4 = a2
	c5 = v
	c6 = b8
	c7 = b8
	c8 = eH
	c9 = b8
	da = b8
	db = b8
	dc = 0
	dd = c
	de = d
	goto o
T:
	kr = v
	ks = eP
	kt = c0
	ku = x
	kv = k
	goto am
ar:
	b9 = j1
	ca = j2
	cb = c0
	cc = x
	cd = k
	goto f
as:
	aG = 0
	df = jV
	dg = aG
	dh = b
	di = jW
	dj = aG
	dk = aG
	dl = P
	dm = A
	dn = jX
	do = aG
	dp = o
	dq = aG
	dr = aG
	ds = jY
	dt = jZ
	du = j0
	dv = aG
	dw = aG
	goto ak
at:
	jV = jQ
	jW = jR
	jX = jS
	jY = 0
	jZ = jT
	j0 = jU
	goto as
bW:
	dR = 0
	e = m.Env.PyList_New(m, dR)
	a = m.M
	if e != 0 {
		goto b2
	}
	cf = 895
	cg = dR
	goto m
bX:
	lO = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[82])))
	lP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fd == 0 {
		goto b3
	}
	lQ = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, aB, fc)
	a = m.M
	ag = lQ
b4:
	if ag != 0 {
		goto b5
	}
	dM = 0
	jQ = aB
	jR = dM
	jS = 894
	jT = dM
	jU = dM
	goto at
b3:
	lR = m.Env.PyObject_GetAttr(m, aB, fc)
	a = m.M
	ag = lR
	goto b4
b5:
	fe = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fe {
		goto au
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ff
	if ff != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
au:
	lS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lT = m.G32
	if lS == lT {
		goto b6
	}
	dP = 0
	fk = -2147483647
	bJ = ag
	fl = e5
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dP
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lV
	bK = Fn2583(m, bJ, fl, fk)
	a = m.M
	Fn2567(m, dP)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fm {
		goto av
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fn
	if fn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
av:
	fo = 894
	dQ = 0
	if bK == dQ {
		cf = fo
		cg = dQ
		goto m
	}
	fp = 0
	Fn2626(m, bK, fp, fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fq {
		cf = fo
		cg = dQ
		goto m
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fr
	Q = 0
	fs = 894
	if fr != 0 {
		cf = fs
		cg = Q
		goto m
	}
	kJ = b
	kK = Q
	kL = Q
	kM = Q
	kN = P
	kO = A
	kP = fs
	kQ = Q
	kR = o
	kS = Q
	kT = Q
	kU = Q
	kV = Q
	kW = Q
	kX = bK
	goto aj
b6:
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = fg + 1
b8:
	fh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < fh {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = fh + 1
b9:
	fi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	dP = dO
	fk = 2
	bJ = dN
	fl = b + 224
	goto b7
b2:
	ft = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lW = m.G11
	if ft == lW {
		goto ca
	}
	lX = m.G13
	if ft != lX {
		goto cb
	}
ca:
	fu = 0
	fv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fv {
		v = o
		dS = fu
		cz = fu
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fv + 1
	fw = 0
	v = o
	dS = fw
	cz = fw
ax:
	dT = 0
	H = dS
	c = dT
	d = dT
	bL = dT
g:
	if cz != 0 {
		goto cc
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l4 = m.G11
	fz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lZ != l4 {
		goto cd
	}
	if fz <= H {
		goto p
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(l5+H<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(dU)))
	if fA < 1073741824 {
		fC = fA
		dW = dU
		goto ay
	}
	dX = dU
az:
	n = dX
	bs = H + 1
ce:
	iW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	of = m.G13
	if iW == of {
		goto cf
	}
	og = m.G11
	if iW != og {
		goto cg
	}
	iX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iX != 2 {
		b2 = iX
		goto aA
	}
	iY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iZ {
		i0 = iY
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = iZ + 1
	oh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i0 = oh
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if i1 <= 1073741823 {
		eG = eD
		i8 = i1
		i9 = cY
		goto aB
	}
	b3 = eD
	b4 = cY
aC:
	ja = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ja {
		x = b3
		k = b4
		goto q
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jb
	if jb == 0 {
		jh = b3
		ji = n
		jj = b4
		goto aD
	}
	x = b3
	k = b4
q:
	if d == 0 {
		goto U
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jk {
		goto U
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jl
	if jl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if c == 0 {
		goto V
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jm {
		goto V
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jn
	if jn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	jo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jo {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jo + 1
ci:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jp
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	G = m.Env.PyObject_VectorcallMethod(m, ot, b+224, int32(-2147483647), jp)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jq {
		goto aE
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jr
	if jr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	eJ = 898
	c0 = 0
	if G == c0 {
		eP = eJ
		goto T
	}
	ou = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[84])))
	ov = m.G5
	if b6 != ov {
		goto cj
	}
	ow = m.G5
	if G != ow {
		goto r
	}
	b7 = 1
s:
	jv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jv {
		goto aF
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jw
	if jw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aF:
	if b7 == 0 {
		goto ck
	}
	oG = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[85])))
	oH = m.G5
	if eM == oH {
		goto cl
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(jx)+84))
	oJ = m.G33
	if jx == oJ {
		goto aG
	}
	if oI&268435456 == 0 {
		goto aG
	}
cl:
	oK = m.Env.PyNumber_Remainder(m, eM, bo)
	a = m.M
	c1 = oK
cm:
	eN = 899
	if c1 == 0 {
		eP = eN
		goto T
	}
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		j1 = c1
		j2 = eN
		goto ar
	}
	oM = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[84])))
	jy = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jy {
		jz = eO
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = jy + 1
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[84])))
	jz = oO
cn:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jA <= c2 {
		goto aH
	}
	if c2 <= jA>>1 {
		goto aH
	}
	jB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jB {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jB + 1
co:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c2 + 1
	oP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oP+c2<<2))) = N
cp:
	jL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jL {
		H = bs
		c = x
		d = k
		bL = 1
		goto g
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jM
	jN = 1
	if jM != 0 {
		H = bs
		c = x
		d = k
		bL = jN
		goto g
	}
	jO = N
	jP = jN
cq:
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	H = bs
	c = x
	d = k
	bL = jP
	goto g
cb:
	cy = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if cy == 0 {
		aX = 0
		R = b
		S = e
		T = aX
		U = aX
		V = P
		W = A
		X = 897
		Y = dR
		Z = o
		aa = aX
		ab = aX
		ac = aX
		ad = aX
		ae = aX
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lY)+112))
	if fx != 0 {
		v = cy
		dS = -1
		cz = fx
		goto ax
	}
	fy = 0
	eQ = cy
	eR = 897
	eS = fy
	eT = fy
	goto S
p:
	fF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fF {
		goto aI
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fG
	if fG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	if bL != 0 {
		goto t
	}
	l9 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[85])))
	ma = m.G5
	if dY == ma {
		goto cr
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	mc = m.G33
	if fH == mc {
		goto aJ
	}
	if mb&268435456 == 0 {
		goto aJ
	}
cr:
	md = m.Env.PyNumber_Remainder(m, dY, bo)
	a = m.M
	cA = md
cs:
	if cA != 0 {
		goto ct
	}
	fO = 907
	fP = 0
cu:
	bM = 0
	R = b
	S = e
	T = bM
	U = bM
	V = P
	W = A
	X = fO
	Y = fP
	Z = o
	aa = bM
	ab = bM
	ac = bM
	ad = c
	ae = d
	goto a
cc:
	fD = m.T0[cz].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if fD != 0 {
		n = fD
		bs = H
		goto ce
	}
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto p
	}
	l6 = m.G15
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = Fn2615(m, fE, l7)
	a = m.M
	if l8 != 0 {
		goto cv
	}
	eQ = v
	eR = 897
	eS = c
	eT = d
	goto S
ay:
	*(*int32)(unsafe.Add(a, uint32(dW))) = fC + 1
	dX = dW
	goto az
cd:
	if fz <= H {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(v+16+H<<2)))
	fB = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fB {
		dX = dV
		goto az
	}
	fC = fB
	dW = dV
	goto ay
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cw:
	mk = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[86])))
	ml = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if fR == 0 {
		goto cx
	}
	mm = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, y, fQ)
	a = m.M
	B = mm
cy:
	if B != 0 {
		goto cz
	}
	cC = 0
	R = b
	S = e
	T = cC
	U = cC
	V = P
	W = A
	X = 910
	Y = d0
	Z = o
	aa = cC
	ab = cC
	ac = f
	ad = c
	ae = d
	goto a
t:
	d0 = 0
	f = m.Env.PyList_New(m, d0)
	a = m.M
	if f != 0 {
		goto cw
	}
	fO = 909
	fP = d0
	goto cu
aJ:
	me = m.Env.PyUnicode_Format(m, dY, bo)
	a = m.M
	cA = me
	goto cs
ct:
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I == 0 {
		eQ = cA
		eR = 907
		eS = c
		eT = d
		goto S
	}
	mf = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[84])))
	fI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fI {
		fJ = dZ
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fI + 1
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[84])))
	fJ = mh
cA:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fK <= cB {
		goto aK
	}
	if cB <= fK>>1 {
		goto aK
	}
	fL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fL {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fL + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cB + 1
	mi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(mi+cB<<2))) = I
cC:
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto t
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto t
aK:
	mj = m.Env.PyList_Append(m, e, I)
	a = m.M
	if mj != -1 {
		goto cC
	}
	jQ = I
	jR = e
	jS = 907
	jT = c
	jU = d
	goto at
cx:
	mn = m.Env.PyObject_GetAttr(m, y, fQ)
	a = m.M
	B = mn
	goto cy
cz:
	fS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mo = m.G11
	if fS == mo {
		goto cD
	}
	mp = m.G13
	if fS != mp {
		goto cE
	}
cD:
	fT = *(*int32)(unsafe.Add(a, uint32(B)))
	if fT <= 1073741823 {
		goto cF
	}
	h = B
	cH = 0
	bN = 0
W:
	bO = 0
	r = bO
	i = bO
	l = bO
	s = bO
	J = cH
	t = bO
h:
	if bN != 0 {
		goto cG
	}
	ms = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mt = m.G11
	fY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ms != mt {
		goto cH
	}
	if fY <= J {
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(mu+J<<2)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if fZ < 1073741824 {
		d4 = d2
		f1 = fZ
		goto aL
	}
	d5 = d2
aM:
	p = d5
	bq = J + 1
cI:
	gd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mC = m.G13
	if gd == mC {
		goto cJ
	}
	mD = m.G11
	if gd != mD {
		goto cK
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ge != 2 {
		bP = ge
		goto aN
	}
	gf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gg {
		gh = gf
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gg + 1
	mE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gh = mE
cL:
	d6 = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(d6)))
	if gi <= 1073741823 {
		d9 = d6
		gq = cI
		gr = gi
		goto aO
	}
	bQ = d6
	bR = cI
aP:
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		z = bQ
		g = bR
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt == 0 {
		gA = p
		gB = bQ
		gC = bR
		goto aQ
	}
	z = bQ
	g = bR
v:
	if s == 0 {
		goto X
	}
	gD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gD {
		goto X
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gE
	if gE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	if r == 0 {
		goto Y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	gH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gH {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gH + 1
cM:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gI
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	D = m.Env.PyObject_VectorcallMethod(m, mQ, b+212, int32(-2147483647), gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gJ {
		goto aR
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gK
	if gK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	ec = 911
	cK = 0
	if D == cK {
		ev = cK
		ew = ec
		goto aS
	}
	mR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[63])))
	mS = m.G5
	if bT != mS {
		goto cN
	}
	mT = m.G5
	if D != mT {
		goto w
	}
	bU = 1
x:
	gP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gP {
		goto aT
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gQ
	if gQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	if bU == 0 {
		goto cO
	}
	cL = 0
	j = m.Env.PyList_New(m, cL)
	a = m.M
	if j != 0 {
		goto cP
	}
	ev = cL
	ew = 912
aS:
	ex = ev
	ey = z
	ez = ew
	eA = l
	eB = g
	eC = t
aU:
	c4 = ex
	c5 = h
	c6 = ey
	c7 = eC
	c8 = ez
	c9 = i
	da = eA
	db = eB
	dc = f
	dd = c
	de = d
	goto o
aV:
	if 1073741823 < d1 {
		h = cE
		cH = cF
		bN = cG
		goto W
	}
	fX = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fX
	if fX != 0 {
		h = cE
		cH = cF
		bN = cG
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = cE
	cH = cF
	bN = cG
	goto W
cE:
	cD = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if cD != 0 {
		goto cQ
	}
	jV = B
	jW = e
	jX = 910
	jY = f
	jZ = c
	j0 = d
	goto as
cF:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = fU
	fV = 0
	d1 = fU
	cE = B
	cF = fV
	cG = fV
	goto aV
cQ:
	mq = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mq)+112))
	if fW == 0 {
		bp = 0
		ap = B
		aq = bp
		ar = cD
		as = bp
		at = bp
		au = 910
		av = bp
		aw = bp
		ax = bp
		ay = f
		az = c
		aA = d
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(B)))
	d1 = mr
	cE = cD
	cF = -1
	cG = fW
	goto aV
aW:
	iS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iS {
		goto aX
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iT
	if iT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	ob = Fn2729(m)
	a = m.M
	if ob != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iR
	iU = m.G1
	if aY != 0 {
		goto cS
	}
	iV = 29060
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iU + iV
	oc = m.G34
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_Format(m, od, iU+55889, b+128)
	a = m.M
cR:
	ke = aY
	kf = 0
	kg = h
	kh = r
	ki = t
	kj = ea
	kk = i
	kl = l
	km = s
	kn = f
	ko = c
	kp = d
	goto an
aY:
	ap = iP
	aq = cK
	ar = h
	as = z
	at = t
	au = iQ
	av = i
	aw = l
	ax = g
	ay = f
	az = c
	aA = d
	goto b
aZ:
	aH = e
	aI = 0
	aJ = iK
	aK = h
	aL = iL
	aM = iM
	aN = iN
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = iO
	goto c
y:
	iK = u
	iL = aZ
	iM = aC
	iN = cW
	iO = cX
	goto aZ
a0:
	iG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iG {
		goto a1
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iH
	if iH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	n7 = Fn2729(m)
	a = m.M
	if n7 != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iF
	iI = m.G1
	if a0 != 0 {
		goto cV
	}
	iJ = 29060
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iI + iJ
	n8 = m.G34
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_Format(m, n9, iI+55889, b+80)
	a = m.M
cU:
	aH = e
	aI = a0
	aJ = 0
	aK = h
	aL = aZ
	aM = aC
	aN = el
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = 0
	goto c
a2:
	ap = e
	aq = 0
	ar = h
	as = q
	at = w
	au = iE
	av = i
	aw = j
	ax = g
	ay = f
	az = c
	aA = d
	goto b
a3:
	ex = iC
	ey = aE
	ez = iD
	eA = j
	eB = g
	eC = aF
	goto aU
a4:
	iC = cL
	iD = 918
	goto a3
cX:
	c4 = cT
	c5 = h
	c6 = aE
	c7 = aF
	c8 = ig
	c9 = a1
	da = j
	db = g
	dc = f
	dd = c
	de = d
	goto o
u:
	f4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f4 {
		goto a5
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	if f5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a5:
	my = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[86])))
	mz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mz)+76))
	if f7 == 0 {
		goto cY
	}
	mA = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, y, f6, f)
	a = m.M
	f8 = mA
cZ:
	if 0 <= f8 {
		goto c0
	}
	R = b
	S = e
	T = r
	U = t
	V = P
	W = A
	X = 923
	Y = i
	Z = o
	aa = l
	ab = s
	ac = f
	ad = c
	ae = d
	goto a
cG:
	f2 = m.T0[bN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if f2 != 0 {
		p = f2
		bq = J
		goto cI
	}
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto u
	}
	mv = m.G15
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = Fn2615(m, f3, mw)
	a = m.M
	if mx != 0 {
		goto c1
	}
	ex = 0
	ey = r
	ez = 910
	eA = l
	eB = s
	eC = t
	goto aU
aL:
	*(*int32)(unsafe.Add(a, uint32(d4))) = f1 + 1
	d5 = d4
	goto aM
cH:
	if fY <= J {
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h+16+J<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < f0 {
		d5 = d3
		goto aM
	}
	d4 = d3
	f1 = f0
	goto aL
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cY:
	mB = m.Env.PyObject_SetAttr(m, y, f6, f)
	a = m.M
	f8 = mB
	goto cZ
c0:
	f9 = m.G5
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < ga {
		gc = f9
		goto c2
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = ga + 1
	gc = gb
c2:
	bl = b
	ch = e
	ci = r
	cj = t
	ck = gc
	cl = A
	cm = i
	cn = o
	co = l
	cp = s
	cq = f
	cr = c
	cs = d
	goto bM
aQ:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	z = gB
	g = gC
	goto v
c3:
	gv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gv {
		goto a6
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gw
	if gw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	mM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(mM)+112))
	aY = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aY != 0 {
		goto c4
	}
	iR = 0
	goto aW
a7:
	ap = p
	aq = 0
	ar = h
	as = r
	at = t
	au = gu
	av = i
	aw = l
	ax = s
	ay = f
	az = c
	aA = d
	goto b
cK:
	ea = 910
	C = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if C != 0 {
		goto c3
	}
	gu = ea
	goto a7
aO:
	*(*int32)(unsafe.Add(a, uint32(d9))) = gr + 1
	bQ = d9
	bR = gq
	goto aP
c5:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
c6:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741824 <= gp {
		bQ = d8
		bR = cJ
		goto aP
	}
	d9 = d8
	gq = cJ
	gr = gp
	goto aO
aN:
	if bP < 3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mF = m.G1
	mG = m.G34
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, mF+106887, b+96)
	a = m.M
	gu = 910
	goto a7
cJ:
	gj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gj == 2 {
		goto c5
	}
	bP = gj
	goto aN
c7:
	d7 = 0
	gk = 910
	if !(d7 <= bP) {
		ap = p
		aq = d7
		ar = h
		as = r
		at = t
		au = gk
		av = i
		aw = l
		ax = s
		ay = f
		az = c
		aA = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	gl = m.G1
	if bP == 1 {
		goto c8
	}
	gm = 29060
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gl + gm
	mJ = m.G34
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = m.Env.PyErr_Format(m, mK, gl+55889, b+112)
	a = m.M
	ap = p
	aq = d7
	ar = h
	as = r
	at = t
	au = gk
	av = i
	aw = l
	ax = s
	ay = f
	az = c
	aA = d
	goto b
c8:
	gm = 107423
	goto c9
c4:
	bS = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if bS == 0 {
		iR = 1
		goto aW
	}
	gx = 0
	mN = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	mO = Fn2728(m, mN, 2)
	a = m.M
	if !(gx <= mO) {
		aH = gx
		aI = aY
		aJ = bS
		aK = h
		aL = r
		aM = t
		aN = ea
		aO = i
		aP = l
		aQ = s
		aR = f
		aS = c
		aT = d
		aU = C
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gy {
		z = bS
		g = aY
		goto v
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gz
	if gz != 0 {
		z = bS
		g = aY
		goto v
	}
	gA = C
	gB = bS
	gC = aY
	goto aQ
da:
	m2 = m.Env.PyUnicode_Equal(m, D, bT)
	a = m.M
	bU = base.B2i32(m2 != 0)
	goto x
w:
	ah = m.Env.PyObject_RichCompare(m, D, bT, int32(2))
	a = m.M
	if ah == 0 {
		iP = D
		iQ = ec
		goto aY
	}
	mX = m.G26
	if ah == mX {
		goto a8
	}
	mY = m.G14
	if ah == mY {
		goto a8
	}
	mZ = m.G5
	if ah != mZ {
		goto db
	}
a8:
	m0 = m.G26
	ee = base.B2i32(ah == m0)
dc:
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	gN = 0
	if gN <= ee {
		bU = ee
		goto x
	}
	gO = 0
	aH = D
	aI = gO
	aJ = gO
	aK = h
	aL = z
	aM = t
	aN = ec
	aO = i
	aP = l
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = gN
	goto c
cN:
	ed = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mU = m.G25
	if ed == mU {
		goto w
	}
	mV = m.G27
	if ed != mV {
		goto dd
	}
	if D != bT {
		goto w
	}
	bU = 1
	goto x
dd:
	mW = m.G33
	if ed != mW {
		goto w
	}
	if D != bT {
		goto da
	}
	bU = 1
	goto x
db:
	m1 = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	ee = m1
	goto dc
ba:
	goto cX
bb:
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
	r = iy
	i = iB
	l = iz
	s = g
	J = bq
	t = iA
	goto h
bc:
	iv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iv {
		r = aE
		i = a1
		l = j
		s = g
		J = bq
		t = aF
		goto h
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iw
	if iw != 0 {
		r = aE
		i = a1
		l = j
		s = g
		J = bq
		t = aF
		goto h
	}
	ix = an
	iy = aE
	iz = j
	iA = aF
	iB = a1
	goto bb
cO:
	io = 922
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if L == 0 {
		ev = cK
		ew = io
		goto aS
	}
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ip {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ip + 1
de:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = g
	iq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iq {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iq + 1
df:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	ir = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ir <= cV {
		goto bd
	}
	if cV <= ir>>1 {
		goto bd
	}
	is = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < is {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = is + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cV + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(n5+cV<<2))) = L
dh:
	it = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < it {
		r = z
		s = g
		J = bq
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iu
	if iu != 0 {
		r = z
		s = g
		J = bq
		goto h
	}
	ix = L
	iy = z
	iz = l
	iA = t
	iB = i
	goto bb
cP:
	if l == 0 {
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gR {
		goto Z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gS
	if gS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ef {
		gU = ef
		goto di
	}
	gT = ef + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	gU = gT
di:
	m3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if m3 < 1 {
		eq = gU
		aE = z
		aF = t
		goto dj
	}
	gV = 0
	aZ = z
	gW = gV
	eg = gV
	aC = t
dk:
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(m4+eg)))
	gX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gX {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gX + 1
dl:
	gY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m5 = m.G13
	if gY == m5 {
		goto dm
	}
	m6 = m.G11
	if gY != m6 {
		goto dn
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gZ != 2 {
		bV = gZ
		goto be
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < g1 {
		g2 = g0
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = g1 + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g2 = m7
do:
	eh = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if g3 <= 1073741823 {
		ek = eh
		ha = g3
		hb = cM
		goto bf
	}
	bW = eh
	bX = cM
bg:
	hc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hc {
		q = bW
		w = bX
		goto z
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hd
	if hd == 0 {
		hi = u
		hj = bW
		hk = bX
		goto bh
	}
	q = bW
	w = bX
z:
	if aC == 0 {
		goto aa
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hl {
		goto aa
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hm
	if hm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	hn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hn {
		goto bi
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ho
	if ho != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	ni = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[68])))
	nj = m.G5
	if bZ != nj {
		goto dp
	}
	nk = m.G5
	if q != nk {
		goto A
	}
ab:
	hN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hN <= cS {
		goto bj
	}
	if cS <= hN>>1 {
		goto bj
	}
	hO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hO {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hO + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cS + 1
	nI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(nI+cS<<2))) = w
B:
	hP = gW + 1
	nK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hP < nK {
		aZ = q
		gW = hP
		eg = eg + 4
		aC = w
		goto dk
	}
	nL = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = nL
	aE = q
	aF = w
dj:
	if 1073741823 < eq {
		goto bk
	}
	hQ = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hQ
	if hQ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bk:
	hR = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[70])))
	er = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[74])))
	nN = *(*int32)(unsafe.Add(a, uint32(er)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, nM, er, nN)
	a = m.M
	if b0 == 0 {
		goto dr
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hS {
		al = b0
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hS + 1
	al = b0
bl:
	nR = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[75])))
	nS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if hW == 0 {
		goto ds
	}
	nT = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, al, hV)
	a = m.M
	am = nT
dt:
	hX = 918
	if am != 0 {
		goto du
	}
	hY = 0
	aH = hY
	aI = hY
	aJ = cL
	aK = h
	aL = aE
	aM = aF
	aN = hX
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = al
	goto c
bh:
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
	q = hj
	w = hk
	goto z
dn:
	el = 913
	E = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if E != 0 {
		goto dv
	}
	cW = el
	cX = 0
	goto y
bf:
	*(*int32)(unsafe.Add(a, uint32(ek))) = ha + 1
	bW = ek
	bX = hb
	goto bg
dw:
	cN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < g8 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = g8 + 1
dx:
	ej = *(*int32)(unsafe.Add(a, uint32(u)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741824 <= g9 {
		bW = ej
		bX = cN
		goto bg
	}
	ek = ej
	ha = g9
	hb = cN
	goto bf
be:
	if bV < 3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	m8 = m.G1
	m9 = m.G34
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, m8+106887, b+48)
	a = m.M
	cW = 913
	cX = 0
	goto y
dm:
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if g4 == 2 {
		goto dw
	}
	bV = g4
	goto be
dy:
	ei = 0
	g5 = 913
	if bV < ei {
		cW = g5
		cX = ei
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	g6 = m.G1
	if bV == 1 {
		goto dz
	}
	g7 = 29060
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6 + g7
	nc = m.G34
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, g6+55889, b+64)
	a = m.M
	cW = g5
	cX = ei
	goto y
dz:
	g7 = 107423
	goto dA
dv:
	he = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < he {
		goto bm
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hf
	if hf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bm:
	nf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	em = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	a0 = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if a0 == 0 {
		iF = 0
		goto a0
	}
	bY = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bY == 0 {
		iF = 1
		goto a0
	}
	ng = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	nh = Fn2728(m, ng, 2)
	a = m.M
	if !(0 <= nh) {
		bw = e
		bx = a0
		aV = 0
		a3 = h
		by = aZ
		bz = aC
		bA = el
		bB = i
		bC = j
		bD = g
		bE = f
		bF = c
		bG = d
		bH = E
		bI = bY
		goto e
	}
	hg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hg {
		q = bY
		w = a0
		goto z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hh
	if hh != 0 {
		q = bY
		w = a0
		goto z
	}
	hi = E
	hj = bY
	hk = a0
	goto bh
bn:
	if ht != 0 {
		goto ab
	}
	nu = m.G1
	ep = 917
	cO = 0
	cP = m.Env.PyObject_Str(m, w)
	a = m.M
	if cP == cO {
		goto bo
	}
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[87])))
	nw = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	nx = m.G33
	if nw == nx {
		aj = cP
		goto dB
	}
	hu = Fn2706(m, cP, nv)
	a = m.M
	if hu == 0 {
		goto bo
	}
	aj = hu
dB:
	ny = m.G1
	cQ = m.Env.PyObject_Str(m, q)
	a = m.M
	if cQ == 0 {
		goto bp
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[87])))
	nA = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	nB = m.G33
	if nA == nB {
		aD = cQ
		goto dC
	}
	hv = Fn2706(m, cQ, nz)
	a = m.M
	if hv == 0 {
		goto bp
	}
	aD = hv
dC:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
	hw = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aD
	nE = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	hy = 25
	hz = 31
	hA = 2
	hB = 7
	ak = Fn2707(m, b+224, 3, nE+nF+1, hx<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hx)>>(uint(hA)%32))&hB|(hw<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hw)>>(uint(hA)%32))&hB))
	a = m.M
	if ak != 0 {
		goto dD
	}
	bw = e
	bx = 0
	aV = aj
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = aD
	goto e
A:
	hp = 914
	ai = m.Env.PyObject_RichCompare(m, q, bZ, int32(2))
	a = m.M
	if ai == 0 {
		iE = hp
		goto a2
	}
	np = m.G26
	if ai == np {
		goto bq
	}
	nq = m.G14
	if ai == nq {
		goto bq
	}
	nr = m.G5
	if ai != nr {
		goto dE
	}
bq:
	ns = m.G26
	eo = base.B2i32(ai == ns)
dF:
	hq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hq {
		goto br
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hr
	if hr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
br:
	hs = 0
	if hs <= eo {
		ht = eo
		goto bn
	}
	iK = 0
	iL = q
	iM = w
	iN = hp
	iO = hs
	goto aZ
dp:
	en = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nl = m.G25
	if en == nl {
		goto A
	}
	nm = m.G27
	if en != nm {
		goto dG
	}
	if q == bZ {
		goto ab
	}
	goto A
dG:
	nn = m.G33
	if en != nn {
		goto A
	}
	if q == bZ {
		goto ab
	}
	no = m.Env.PyUnicode_Equal(m, q, bZ)
	a = m.M
	ht = base.B2i32(no != 0)
	goto bn
dE:
	nt = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	eo = nt
	goto dF
bs:
	hM = 0
	bw = e
	bx = hM
	aV = hL
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = hM
	goto e
bo:
	hL = 0
	goto bs
bp:
	hL = aj
	goto bs
dD:
	hC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hC {
		goto bt
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hD
	if hD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bt:
	hE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hE {
		goto bu
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hF
	if hF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bu:
	hG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hG <= cR {
		goto bv
	}
	if cR <= hG>>1 {
		goto bv
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hH {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hH + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cR + 1
	nG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(nG+cR<<2))) = ak
dI:
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hJ {
		goto B
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hK
	if hK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto B
bv:
	nH = m.Env.PyList_Append(m, j, ak)
	a = m.M
	if nH != -1 {
		goto dI
	}
	hI = 0
	bw = e
	bx = ak
	aV = hI
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = hI
	goto e
bj:
	nJ = m.Env.PyList_Append(m, j, w)
	a = m.M
	if nJ != -1 {
		goto B
	}
	iE = 915
	goto a2
dr:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto dJ
	}
	nO = m.G20
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.Env.PyErr_GivenExceptionMatches(m, hT, nP)
	a = m.M
	if nQ == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	hU = Fn2594(m, er)
	a = m.M
	if hU == 0 {
		goto a4
	}
	al = hU
	goto bl
ds:
	nU = m.Env.PyObject_GetAttr(m, al, hV)
	a = m.M
	am = nU
	goto dt
du:
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hZ {
		goto bw
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h0
	if h0 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bw:
	nV = *(*int32)(unsafe.Add(a, uint32(am)+4))
	nW = m.G32
	if nV == nW {
		goto dK
	}
	b1 = am
	h5 = -2147483647
	br = 0
	h6 = b + 216
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	a1 = Fn2583(m, b1, h6, h5)
	a = m.M
	if br == 0 {
		goto ac
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h7 {
		goto ac
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h8
	if h8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ac:
	h9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h9 {
		goto bx
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ia
	if ia != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bx:
	cT = 0
	if a1 == cT {
		iC = cT
		iD = hX
		goto a3
	}
	if i == 0 {
		goto ad
	}
	ib = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ib {
		goto ad
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ic
	if ic != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	nX = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[89])))
	nY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if ie == 0 {
		goto dM
	}
	nZ = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, y, id)
	a = m.M
	K = nZ
dN:
	ig = 919
	if K == 0 {
		goto ba
	}
	ih = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ih {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ih + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	an = m.Env.PyObject_VectorcallMethod(m, n2, b+212, int32(-2147483645), int32(0))
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ii {
		goto ae
	}
	eu = ii + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		ik = eu
		goto dP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ij {
		goto ae
	}
	ik = ij
dP:
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = il
	if il != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if an == 0 {
		goto ba
	}
	im = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if im <= cU {
		goto by
	}
	if cU <= im>>1 {
		goto by
	}
	in = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < in {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = in + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cU + 1
	n3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(n3+cU<<2))) = an
	goto bc
dK:
	es = *(*int32)(unsafe.Add(a, uint32(am)+8))
	et = *(*int32)(unsafe.Add(a, uint32(am)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < h1 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = h1 + 1
dR:
	h2 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < h2 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = h2 + 1
dS:
	h3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h3 {
		goto bz
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h4
	if h4 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bz:
	b1 = es
	h5 = 2
	br = et
	h6 = b + 212
	goto dL
dM:
	n0 = m.Env.PyObject_GetAttr(m, y, id)
	a = m.M
	K = n0
	goto dN
by:
	n4 = m.Env.PyList_Append(m, f, an)
	a = m.M
	if n4 != -1 {
		goto bc
	}
	ap = an
	aq = cT
	ar = h
	as = aE
	at = aF
	au = ig
	av = a1
	aw = j
	ax = g
	ay = f
	az = c
	aA = d
	goto b
bd:
	n6 = m.Env.PyList_Append(m, f, L)
	a = m.M
	if n6 == -1 {
		iP = L
		iQ = io
		goto aY
	}
	goto dh
cV:
	iJ = 107423
	goto cW
cS:
	iV = 107423
	goto cT
aD:
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
	x = jh
	k = jj
	goto q
cg:
	eH = 897
	F = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if F != 0 {
		goto dT
	}
	b9 = n
	ca = eH
	cb = 0
	cc = c
	cd = d
	goto f
aB:
	*(*int32)(unsafe.Add(a, uint32(eG))) = i8 + 1
	b3 = eG
	b4 = i9
	goto aC
dU:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i6 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i6 + 1
dV:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741824 <= i7 {
		b3 = eF
		b4 = cZ
		goto aC
	}
	eG = eF
	i8 = i7
	i9 = cZ
	goto aB
aA:
	if b2 < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oi = m.G1
	oj = m.G34
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, oi+106887, b)
	a = m.M
	b9 = n
	ca = 897
	cb = 0
	cc = c
	cd = d
	goto f
cf:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i2 == 2 {
		goto dU
	}
	b2 = i2
	goto aA
dW:
	eE = 0
	i3 = 897
	if b2 < eE {
		b9 = n
		ca = i3
		cb = eE
		cc = c
		cd = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	i4 = m.G1
	if b2 == 1 {
		goto dX
	}
	i5 = 29060
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i4 + i5
	om = m.G34
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, i4+55889, b+16)
	a = m.M
	b9 = n
	ca = i3
	cb = eE
	cc = c
	cd = d
	goto f
dX:
	i5 = 107423
	goto dY
dT:
	jc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jc {
		goto bA
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jd
	if jd != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bA:
	op = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(op)+112))
	a2 = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if a2 == 0 {
		j3 = 0
		goto ap
	}
	b5 = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if b5 == 0 {
		j3 = 1
		goto ap
	}
	je = 0
	oq = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	or = Fn2728(m, oq, 2)
	a = m.M
	if !(je <= or) {
		bt = 0
		aH = b5
		aI = bt
		aJ = a2
		aK = v
		aL = bt
		aM = bt
		aN = eH
		aO = bt
		aP = bt
		aQ = bt
		aR = je
		aS = c
		aT = d
		aU = F
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jf {
		x = b5
		k = a2
		goto q
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jg
	if jg != 0 {
		x = b5
		k = a2
		goto q
	}
	jh = b5
	ji = F
	jj = a2
	goto aD
dZ:
	oF = m.Env.PyUnicode_Equal(m, G, b6)
	a = m.M
	b7 = base.B2i32(oF != 0)
	goto s
r:
	ao = m.Env.PyObject_RichCompare(m, G, b6, int32(2))
	a = m.M
	if ao == 0 {
		j1 = G
		j2 = eJ
		goto ar
	}
	oA = m.G26
	if ao == oA {
		goto bB
	}
	oB = m.G14
	if ao == oB {
		goto bB
	}
	oC = m.G5
	if ao != oC {
		goto d0
	}
bB:
	oD = m.G26
	eL = base.B2i32(ao == oD)
d1:
	js = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < js {
		goto bC
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jt
	if jt != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bC:
	ju = 0
	if ju <= eL {
		b7 = eL
		goto s
	}
	j8 = G
	j9 = eJ
	ka = ju
	kb = 0
	kc = x
	kd = k
	goto ao
cj:
	eK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ox = m.G25
	if eK == ox {
		goto r
	}
	oy = m.G27
	if eK != oy {
		goto d2
	}
	if G != b6 {
		goto r
	}
	b7 = 1
	goto s
d2:
	oz = m.G33
	if eK != oz {
		goto r
	}
	if G != b6 {
		goto dZ
	}
	b7 = 1
	goto s
d0:
	oE = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	eL = oE
	goto d1
bD:
	bu = 0
	ap = jJ
	aq = bu
	ar = v
	as = bu
	at = bu
	au = jK
	av = bu
	aw = bu
	ax = bu
	ay = c0
	az = x
	aA = k
	goto b
ck:
	jC = 902
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O == 0 {
		eP = jC
		goto T
	}
	jD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jD {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jD + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = k
	jE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jE {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jE + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = x
	jF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jF <= c3 {
		goto bE
	}
	if c3 <= jF>>1 {
		goto bE
	}
	jG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jG {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jG + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c3 + 1
	oR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oR+c3<<2))) = O
d6:
	jH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jH {
		H = bs
		c = x
		d = k
		goto g
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jI
	if jI != 0 {
		H = bs
		c = x
		d = k
		goto g
	}
	jO = O
	jP = bL
	goto cq
aG:
	oL = m.Env.PyUnicode_Format(m, eM, bo)
	a = m.M
	c1 = oL
	goto cm
aH:
	oQ = m.Env.PyList_Append(m, e, N)
	a = m.M
	if oQ != -1 {
		goto cp
	}
	jJ = N
	jK = eN
	goto bD
bE:
	oS = m.Env.PyList_Append(m, e, O)
	a = m.M
	if oS == -1 {
		jJ = O
		jK = jC
		goto bD
	}
	goto d6
b0:
	j7 = 107423
	goto b1
}
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gS, nX, b, nY, fJ, fK, gT, fL, nZ, n0, af, ed, n1, n2, n3, ee int32
	var gU, o, n4, gV, n5, gW, n6, ef, n7, n8, n9, gX, gY, oa, h, q int32
	var K, ob, gZ, oc, od, n, Y, g0, oe, g1, of, g2, og, oh, s, oi int32
	var ag, oj, g3, ok, ol, om, y, g4, g5, on, oo, g6, op, g7, g8, g9 int32
	var ha, ah, oq, hb, or, os, fM, fN, hc, hd, ot, eg, eh, ei, fO, fP int32
	var ou, j, he, hf, hg, hh, hi, fQ, ov, hj, f, ej, ek, c, d, ow int32
	var ox, fR, hk, oy, fS, fT, hl, oz, hm, oA, fU, oB, fV, hn, oC, fW int32
	var oD, oE, fX, ho, hp, fY, hq, fZ, hr, hs, oF, oG, oH, el, ht, hu int32
	var hv, hw, hx, hy, oI, f0, oJ, bN, hz, hA, oK, oL, oM, hB, F, hC int32
	var oN, f1, oO, bO, hD, hE, oP, oQ, oR, hF, ai, oS, oT, f2, f3, hG int32
	var hH, hI, hJ, aj, hK, hL, aN, oU, ak, hM, G, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, f4, hV, hW, hX, L, hY, oV, f5, oW, bP, hZ, h0, oX int32
	var oY, oZ, h1, H, h2, o0, f6, o1, bQ, h3, h4, o2, o3, o4, h5, aO int32
	var o5, o6, f7, f8, h6, h7, h8, h9, aP, ia, ib, bR, al, ic, id, ie int32
	var ig, ih, ii, em, ij, o7, f9, o8, bS, ik, il, o9, pa, pb, im, E int32
	var in, pc, ga, pd, bT, io, ip, pe, pf, pg, iq, Z, ph, ir, pi, is int32
	var pj, pk, am, it, bU, pl, pm, gb, gc, iu, iv, iw, ix, aQ, an, iy int32
	var iz, pn, ao, iA, gd, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, en int32
	var iL, iM, iN, iO, ap, aa, ge, po, iP, pp, iQ, pq, pr, aq, ab, A int32
	var ac, iR, iS, iT, iU, iV, ps, gf, pt, bV, iW, iX, pu, pv, pw, iY int32
	var I, iZ, px, gg, py, bW, i0, i1, pz, pA, pB, i2, ar, pC, pD, gh int32
	var gi, i3, i4, i5, i6, as, i7, aR, i8, pE, at, i9, bX, ja, jb, jc int32
	var jd, je, jf, jg, jh, gj, ji, pF, gk, pG, bY, jj, jk, pH, pI, pJ int32
	var jl, J, jm, pK, gl, pL, bZ, jn, jo, pM, pN, pO, jp, aS, pP, pQ int32
	var gm, gn, jq, jr, js, jt, aT, ju, b0, jv, gp, jw, jx, jy, jz, jA int32
	var jB, au, jC, B, aU, jD, jE, jF, jG, pR, jH, pS, jI, pT, pU, aV int32
	var eo, jJ, pV, pW, C, jK, jL, pX, pY, jM, jN, jO, jP, jQ, ep, pZ int32
	var jR, gq, p0, gr, eq, er, es, jS, i, et, b1, gs, u, v, w, g int32
	var N, p1, p2, jT, p3, gt, jU, gu, jV, jW, gv, gw, jX, jY, p4, p5 int32
	var p6, jZ, j0, j1, k, eu, j2, p7, p8, j3, j4, ev, j5, p9, gx, ew int32
	var j6, qa, j7, gy, j8, j9, b2, qb, qc, qd, qe, gz, ka, kb, kc, qf int32
	var qg, qh, ex, kd, ey, ke, gA, kf, kg, kh, gB, ki, b3, b4, b5, kj int32
	var kk, z, kl, km, qi, qj, ez, aW, kn, qk, aX, ql, b6, ko, qm, qn int32
	var kp, kq, kr, ks, kt, ku, p, t, x, kv, kw, kx, ky, kz, kA, ad int32
	var kB, qo, qp, kC, kD, av, aw, kE, kF, kG, kH, qq, qr, qs, qt, qu int32
	var kI, gC, kJ, qv, kK, kL, O, qw, kM, qx, qy, kN, qz, qA, qB, kO int32
	var eA, kP, kQ, kR, kS, kT, kU, qC, qD, qE, ae, kV, kW, kX, qF, kY int32
	var kZ, eB, eC, eD, eE, gD, gE, gF, k0, k1, qG, qH, qI, qJ, qK, k2 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, gG, eF, lc, ld, le, lf, lg, lh, li, lj, gH, lk, ll, eG, lm int32
	var ln, lo, lp, cf, cg, lq, lr, ls, lt, ch, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, ci, lZ, l4, l5, l6, l7, cj int32
	var l8, l9, ma, mb, mc, md, me, mf, eH, ck, r, qL, qM, cl, cm, mg int32
	var cn, mh, mi, mj, co, eI, qN, qO, qP, qQ, qR, mk, ml, mm, qS, qT int32
	var qU, P, mn, mo, mp, qV, gI, ax, cp, mq, qW, mr, ms, qX, qY, qZ int32
	var q0, q1, gJ, gK, gL, mt, mu, l, e, mv, mw, mx, my, gM, mz, mA int32
	var q2, mB, mC, q3, q4, q5, q6, mD, Q, q7, q8, q9, ra, rb, gN, mE int32
	var mF, mG, gO, rc, gP, mH, mI, rd, re, R, rf, rg, rh, ri, rj, gQ int32
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, rk, mS, mT, mU, mV, mW, mX int32
	var S, T, U, V, W, X, mY, mZ, m0, m1, m2, m3, m4, m5, gR, m6 int32
	var m7, m8, m9, na, nb, nc, nd, ne, nf, cq, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ng, nh, ni, nj, nk, D, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, nl int32
	var nm, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, nn, no, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, np, nq, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, nr, ns, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, ay, az, nt int32
	var nu, nv, nw, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, nx, ny, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, nz, d0, bM int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, fI, nU int32
	var nV, nW, eb, ec int32
	var rl int64
	var rm float64
	_, _, _, _, _, _, _, _, _ = n3, n9, om, qe, qh, qK, qS, qU, qZ
	gS = 0
	nX = m.G0
	b = nX - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gS
	nY = m.G1
	rl = *(*int64)(unsafe.Add(a, uint32(nY)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rl
	if l3 == gS {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fJ < 0 {
		goto d
	}
	if fJ == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto bK
	default:
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ef + 55866
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef + 107423
	n7 = m.G16
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, ef+106803, b+112)
	a = m.M
d:
	nW = m.G1
	Fn3811(m, nW+55837, 1063, nW+1634)
	a = m.M
	eb = b
	ec = 0
g:
	m.G0 = eb + 208
	return ec
Z:
	q = 0
	if h != 0 {
		goto bM
	}
	K = 0
	aA = K
	aB = b
	aC = K
	aD = h
	aE = q
	aF = 1066
	aG = K
	aH = K
	aI = K
	aJ = K
	aK = K
	aL = K
	aM = K
e:
	nz = m.G1
	Fn3811(m, nz+55837, aF, nz+1634)
	a = m.M
	d0 = aA
	bM = aB
	d1 = aC
	d2 = aD
	d3 = aE
	d4 = aG
	d5 = aH
	d6 = aI
	d7 = aJ
	d8 = aK
	d9 = aL
	ea = aM
bN:
	if d2 == 0 {
		goto q
	}
	nA = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nA {
		goto q
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = nB
	if nB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
q:
	if ea == 0 {
		goto r
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < nC {
		goto r
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nD
	if nD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
r:
	if d9 == 0 {
		goto s
	}
	nE = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < nE {
		goto s
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = nF
	if nF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
s:
	if d0 == 0 {
		goto t
	}
	nG = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nG {
		goto t
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nH
	if nH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
t:
	if d1 == 0 {
		goto u
	}
	nI = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < nI {
		goto u
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = nJ
	if nJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
u:
	if d8 == 0 {
		goto v
	}
	nK = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < nK {
		goto v
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = nL
	if nL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
v:
	if d7 == 0 {
		goto w
	}
	nM = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < nM {
		goto w
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = nN
	if nN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
w:
	if d6 == 0 {
		goto x
	}
	nO = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < nO {
		goto x
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = nP
	if nP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
x:
	if d5 == 0 {
		goto y
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < nQ {
		goto y
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = nR
	if nR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
y:
	if d4 == 0 {
		goto z
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < nS {
		goto z
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = nT
	if nT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
z:
	fI = *(*int32)(unsafe.Add(a, uint32(bM)+172))
	if fI == 0 {
		eb = bM
		ec = d3
		goto g
	}
	nU = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < nU {
		eb = bM
		ec = d3
		goto g
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = nV
	if nV != 0 {
		eb = bM
		ec = d3
		goto g
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	eb = bM
	ec = d3
	goto g
bO:
	oa = m.Env.PyObject_GetAttr(m, o, gV)
	a = m.M
	h = oa
	goto Z
bP:
	if af == 0 {
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gX {
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gY
	if gY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
A:
	n4 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[92])))
	n5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if gW == 0 {
		goto bO
	}
	n6 = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, o, gV)
	a = m.M
	h = n6
	goto Z
X:
	if l2 != 1 {
		goto bL
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	gU = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < gU {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = gU + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ee
	o = ee
	goto A
Y:
	fL = 0
	nZ = m.G1
	n0 = Fn3972(m, l3, l1+l2<<2, b+176, fL, b+172, l2, fJ, nZ+55866, fL)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if n0 < fL {
		goto bP
	}
	if l2 != 0 {
		o = af
		goto A
	}
	if af != 0 {
		o = af
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ed + 55866
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ed + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ed + 107423
	n1 = m.G16
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, ed+106803, b+144)
	a = m.M
	goto d
bK:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	gT = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < gT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = gT + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fK
	goto Y
bM:
	ob = m.G5
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < gZ {
		goto bS
	}
	oc = m.G5
	*(*int32)(unsafe.Add(a, uint32(oc))) = gZ + 1
bS:
	od = m.G5
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		Y = 0
		aA = Y
		aB = b
		aC = Y
		aD = h
		aE = q
		aF = 1068
		aG = Y
		aH = Y
		aI = Y
		aJ = Y
		aK = Y
		aL = Y
		aM = od
		goto e
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g0
	oe = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[93])))
	of = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if g2 == g0 {
		goto bT
	}
	og = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, o, g1)
	a = m.M
	s = og
bU:
	oi = m.G5
	if s != 0 {
		goto bV
	}
	ag = 0
	aA = ag
	aB = b
	aC = ag
	aD = h
	aE = q
	aF = 1070
	aG = ag
	aH = ag
	aI = ag
	aJ = ag
	aK = ag
	aL = n
	aM = oi
	goto e
bT:
	oh = m.Env.PyObject_GetAttr(m, o, g1)
	a = m.M
	s = oh
	goto bU
bV:
	oj = m.G5
	if s != oj {
		goto bW
	}
	g3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g3 + 21168
	ok = m.G4
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_Format(m, ol, g3+107063, b)
	a = m.M
	y = 0
	g4 = m.G5
	eY = y
	eZ = y
	e0 = g4
	e1 = y
	e2 = y
	e3 = 1070
	e4 = y
	e5 = y
	e6 = y
	e7 = y
	e8 = g4
	e9 = y
	fa = y
	fb = y
	fc = y
	fd = y
bX:
	nl = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < nl {
		be = eY
		bf = eZ
		bg = e1
		bh = e2
		bi = e3
		bj = e4
		bk = e5
		bl = e6
		bm = e7
		bn = e8
		bo = e9
		bp = fa
		bq = fb
		br = fc
		bs = fd
		goto h
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = nm
	if nm != 0 {
		be = eY
		bf = eZ
		bg = e1
		bh = e2
		bi = e3
		bj = e4
		bk = e5
		bl = e6
		bm = e7
		bn = e8
		bo = e9
		bp = fa
		bq = fb
		br = fc
		bs = fd
		goto h
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	be = eY
	bf = eZ
	bg = e1
	bh = e2
	bi = e3
	bj = e4
	bk = e5
	bl = e6
	bm = e7
	bn = e8
	bo = e9
	bp = fa
	bq = fb
	br = fc
	bs = fd
h:
	if bo == 0 {
		cH = be
		cI = bf
		cJ = b
		cK = bg
		cL = bh
		cM = h
		cN = q
		cO = bi
		cP = bj
		cQ = bk
		cR = bl
		cS = bm
		cT = n
		cU = bn
		cV = bp
		cW = bq
		cX = br
		cY = bs
		goto B
	}
	bt = be
	bu = bf
	bv = b
	bw = bg
	bx = bh
	by = h
	bz = q
	bA = bi
	bB = bj
	bC = bk
	bD = bl
	bE = bm
	bF = n
	bG = bn
	bH = bo
	bI = bp
	bJ = bq
	bK = br
	bL = bs
C:
	nn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nn {
		cH = bt
		cI = bu
		cJ = bv
		cK = bw
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		cV = bI
		cW = bJ
		cX = bK
		cY = bL
		goto B
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = no
	if no != 0 {
		cH = bt
		cI = bu
		cJ = bv
		cK = bw
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		cV = bI
		cW = bJ
		cX = bK
		cY = bL
		goto B
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	cH = bt
	cI = bu
	cJ = bv
	cK = bw
	cL = bx
	cM = by
	cN = bz
	cO = bA
	cP = bB
	cQ = bC
	cR = bD
	cS = bE
	cT = bF
	cU = bG
	cV = bI
	cW = bJ
	cX = bK
	cY = bL
B:
	if cY == 0 {
		dh = cH
		di = cI
		dj = cJ
		dk = cK
		dl = cL
		dm = cM
		dn = cN
		do = cO
		dp = cP
		dq = cQ
		dr = cR
		ds = cS
		dt = cT
		du = cU
		dv = cV
		dw = cW
		dx = cX
		goto D
	}
	cZ = cH
	c0 = cI
	c1 = cJ
	c2 = cK
	c3 = cL
	c4 = cM
	c5 = cN
	c6 = cO
	c7 = cP
	c8 = cQ
	c9 = cR
	da = cS
	db = cT
	dc = cU
	dd = cV
	de = cW
	df = cX
	dg = cY
aa:
	np = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < np {
		dh = cZ
		di = c0
		dj = c1
		dk = c2
		dl = c3
		dm = c4
		dn = c5
		do = c6
		dp = c7
		dq = c8
		dr = c9
		ds = da
		dt = db
		du = dc
		dv = dd
		dw = de
		dx = df
		goto D
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nq
	if nq != 0 {
		dh = cZ
		di = c0
		dj = c1
		dk = c2
		dl = c3
		dm = c4
		dn = c5
		do = c6
		dp = c7
		dq = c8
		dr = c9
		ds = da
		dt = db
		du = dc
		dv = dd
		dw = de
		dx = df
		goto D
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	dh = cZ
	di = c0
	dj = c1
	dk = c2
	dl = c3
	dm = c4
	dn = c5
	do = c6
	dp = c7
	dq = c8
	dr = c9
	ds = da
	dt = db
	du = dc
	dv = dd
	dw = de
	dx = df
D:
	if dh == 0 {
		dy = di
		dz = dj
		dA = dk
		dB = dl
		dC = dm
		dD = dn
		dE = do
		dF = dp
		dG = dq
		dH = dr
		dI = ds
		dJ = dt
		dK = du
		dL = dv
		ay = dw
		az = dx
		goto E
	}
	fe = dh
	ff = di
	fg = dj
	fh = dk
	fi = dl
	fj = dm
	fk = dn
	fl = do
	fm = dp
	fn = dq
	fo = dr
	fp = ds
	fq = dt
	fr = du
	fs = dv
	ft = dw
	fu = dx
bY:
	nr = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < nr {
		dy = ff
		dz = fg
		dA = fh
		dB = fi
		dC = fj
		dD = fk
		dE = fl
		dF = fm
		dG = fn
		dH = fo
		dI = fp
		dJ = fq
		dK = fr
		dL = fs
		ay = ft
		az = fu
		goto E
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ns
	if ns != 0 {
		dy = ff
		dz = fg
		dA = fh
		dB = fi
		dC = fj
		dD = fk
		dE = fl
		dF = fm
		dG = fn
		dH = fo
		dI = fp
		dJ = fq
		dK = fr
		dL = fs
		ay = ft
		az = fu
		goto E
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	dy = ff
	dz = fg
	dA = fh
	dB = fi
	dC = fj
	dD = fk
	dE = fl
	dF = fm
	dG = fn
	dH = fo
	dI = fp
	dJ = fq
	dK = fr
	dL = fs
	ay = ft
	az = fu
E:
	if az == 0 {
		goto F
	}
	nt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nt {
		goto F
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nu
	if nu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	if ay == 0 {
		goto G
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nv {
		goto G
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nw
	if nw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	if dL == 0 {
		fv = dy
		fw = dz
		fx = dA
		fy = dB
		fz = dC
		fA = dD
		fB = dE
		fC = dF
		fD = dG
		fE = dH
		fF = dI
		fG = dJ
		fH = dK
		goto H
	}
	dM = dy
	dN = dz
	dO = dA
	dP = dB
	dQ = dC
	dR = dD
	dS = dE
	dT = dF
	dU = dG
	dV = dH
	dW = dI
	dX = dJ
	dY = dK
	dZ = dL
ab:
	nx = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < nx {
		fv = dM
		fw = dN
		fx = dO
		fy = dP
		fz = dQ
		fA = dR
		fB = dS
		fC = dT
		fD = dU
		fE = dV
		fF = dW
		fG = dX
		fH = dY
		goto H
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ny
	if ny != 0 {
		fv = dM
		fw = dN
		fx = dO
		fy = dP
		fz = dQ
		fA = dR
		fB = dS
		fC = dT
		fD = dU
		fE = dV
		fF = dW
		fG = dX
		fH = dY
		goto H
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	fv = dM
	fw = dN
	fx = dO
	fy = dP
	fz = dQ
	fA = dR
	fB = dS
	fC = dT
	fD = dU
	fE = dV
	fF = dW
	fG = dX
	fH = dY
H:
	aA = fv
	aB = fw
	aC = fx
	aD = fz
	aE = fA
	aF = fB
	aG = fC
	aH = fD
	aI = fE
	aJ = fy
	aK = fF
	aL = fG
	aM = fH
	goto e
bW:
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	on = m.G9
	oo = m.G1
	if g5 == on {
		goto bZ
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[94])))
	op = m.G10
	if g5 != op {
		goto b0
	}
bZ:
	g7 = m.Env.PyDict_Size(m, s)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if g8 <= 1073741823 {
		goto b1
	}
	ei = s
	fO = 1
	fP = g7
ac:
	ou = m.G5
	if ei != 0 {
		j = ei
		he = fO
		hf = fP
		goto ad
	}
	ni = 0
	nj = 1070
	nk = ou
b2:
	D = 0
	aY = D
	aZ = ni
	a0 = s
	a1 = D
	a2 = D
	a3 = nj
	a4 = D
	a5 = D
	a6 = D
	a7 = D
	a8 = nk
	a9 = D
	ba = D
	bb = D
	bc = D
	bd = D
i:
	if a0 == 0 {
		be = aY
		bf = aZ
		bg = a1
		bh = a2
		bi = a3
		bj = a4
		bk = a5
		bl = a6
		bm = a7
		bn = a8
		bo = a9
		bp = ba
		bq = bb
		br = bc
		bs = bd
		goto h
	}
	eY = aY
	eZ = aZ
	e0 = a0
	e1 = a1
	e2 = a2
	e3 = a3
	e4 = a4
	e5 = a5
	e6 = a6
	e7 = a7
	e8 = a8
	e9 = a9
	fa = ba
	fb = bb
	fc = bc
	fd = bd
	goto bX
ad:
	hg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hg {
		goto ae
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hh
	if hh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	hi = b + 176 | 4
	fQ = b + 180
	ov = m.G5
	hj = 0
	f = ov
	ej = hj
	ek = hj
I:
	c = ej
	d = ek
b3:
	if he == 0 {
		goto b4
	}
	ow = m.Env.PyDict_Size(m, j)
	a = m.M
	if hf != ow {
		goto b5
	}
	ox = m.Env.PyDict_Next(m, j, b+200, b+176, b+204)
	a = m.M
	if ox == 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hk = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < hk {
		fS = fR
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = hk + 1
	oy = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fS = oy
b6:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hl = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < hl {
		l = fT
		e = fS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = hl + 1
	oz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	l = oz
	e = fS
c:
	if c == 0 {
		goto J
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mv {
		goto J
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mw
	if mw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if d == 0 {
		goto K
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mx {
		goto K
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = my
	if my != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	gM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gM {
		mA = gM
		goto b7
	}
	mz = gM + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = mz
	mA = mz
b7:
	q2 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[95])))
	if e == mB {
		gP = mA
		goto b8
	}
	mC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q3 = m.G27
	if mC != q3 {
		goto b9
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q4&-6 != 8 {
		goto af
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gO = base.B2i32(q5 == 500)
ag:
	if gO == 0 {
		goto af
	}
	rc = *(*int32)(unsafe.Add(a, uint32(e)))
	gP = rc
b8:
	if 1073741823 < gP {
		goto j
	}
	mH = gP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mH
	if mH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	mO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mO + 1
ca:
	mP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mP {
		f = l
		ej = e
		ek = l
		goto I
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mQ
	if mQ != 0 {
		f = l
		ej = e
		ek = l
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	f = l
	ej = e
	ek = l
	goto I
ah:
	j = ah
	he = 0
	hf = 0
	goto ad
b0:
	if g6 == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = s
	ha = 0
	ah = m.Env.PyObject_VectorcallMethod(m, g6, b+176, int32(-2147483647), ha)
	a = m.M
	oq = m.G5
	if ah != 0 {
		goto cc
	}
	ni = ha
	nj = 1070
	nk = oq
	goto b2
b1:
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = g8 + g9
	ei = s
	fO = g9
	fP = g7
	goto ac
k:
	ei = eg
	fO = 0
	fP = eh
	goto ac
cb:
	ot = m.Env.PyObject_GetIter(m, s)
	a = m.M
	eg = ot
	eh = 0
	goto k
cc:
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	or = m.G13
	if hb == or {
		goto ah
	}
	os = m.G11
	if hb == os {
		goto ah
	}
	fM = m.Env.PyObject_GetIter(m, ah)
	a = m.M
	fN = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hc {
		eg = fM
		eh = fN
		goto k
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hd
	if hd != 0 {
		eg = fM
		eh = fN
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	eg = fM
	eh = fN
	goto k
L:
	ng = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ng {
		aY = cr
		aZ = cs
		a0 = ct
		a1 = cu
		a2 = cv
		a3 = cx
		a4 = cy
		a5 = cz
		a6 = cA
		a7 = cB
		a8 = f
		a9 = cC
		ba = cD
		bb = cE
		bc = cF
		bd = cG
		goto i
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nh
	if nh != 0 {
		aY = cr
		aZ = cs
		a0 = ct
		a1 = cu
		a2 = cv
		a3 = cx
		a4 = cy
		a5 = cz
		a6 = cA
		a7 = cB
		a8 = f
		a9 = cC
		ba = cD
		bb = cE
		bc = cF
		bd = cG
		goto i
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	aY = cr
	aZ = cs
	a0 = ct
	a1 = cu
	a2 = cv
	a3 = cx
	a4 = cy
	a5 = cz
	a6 = cA
	a7 = cB
	a8 = f
	a9 = cC
	ba = cD
	bb = cE
	bc = cF
	bd = cG
	goto i
l:
	cr = eJ
	cs = eK
	ct = 0
	cu = eL
	cv = eM
	cw = eN
	cx = eO
	cy = eP
	cz = eQ
	cA = eR
	cB = eS
	cC = eT
	cD = eU
	cE = eV
	cF = eW
	cG = eX
	goto L
ai:
	cq = 0
	eJ = cq
	eK = m6
	eL = m7
	eM = m8
	eN = m9
	eO = na
	eP = nb
	eQ = nc
	eR = nd
	eS = ne
	eT = cq
	eU = cq
	eV = cq
	eW = cq
	eX = nf
	goto l
aj:
	gR = 0
	m6 = mZ
	m7 = m0
	m8 = m1
	m9 = m2
	na = m3
	nb = gR
	nc = gR
	nd = m4
	ne = m5
	nf = gR
	goto ai
b:
	mY = 0
	mZ = T
	m0 = U
	m1 = mY
	m2 = V
	m3 = W
	m4 = mY
	m5 = X
	goto aj
ak:
	S = 0
	cr = S
	cs = e
	ct = e
	cu = l
	cv = mV
	cw = j
	cx = mW
	cy = S
	cz = S
	cA = S
	cB = mX
	cC = S
	cD = S
	cE = S
	cF = S
	cG = S
	goto L
al:
	mV = 0
	mW = mT
	mX = mU
	goto ak
am:
	mT = mS
	mU = 0
	goto al
cd:
	T = e
	U = l
	V = j
	W = 1074
	X = mR
	goto b
m:
	qL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(qL)+87)))
	if qM&4 == 0 {
		goto ce
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cl != 2 {
		goto cf
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	mg = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = mg + 1
cg:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	mh = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mh {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = mh + 1
ch:
	mi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mi {
		l = cn
		e = cm
		goto c
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mj
	if mj != 0 {
		l = cn
		e = cm
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = cn
	e = cm
	goto c
an:
	T = c
	U = d
	V = j
	W = 1070
	X = 0
	goto b
ao:
	ck = 0
	aA = c
	aB = b
	aC = d
	aD = h
	aE = q
	aF = 1078
	aG = ck
	aH = ck
	aI = ck
	aJ = ck
	aK = ck
	aL = n
	aM = f
	goto e
ap:
	eH = 0
	bt = eH
	bu = c
	bv = b
	bw = d
	bx = l8
	by = h
	bz = q
	bA = l9
	bB = ma
	bC = mb
	bD = mc
	bE = md
	bF = n
	bG = f
	bH = me
	bI = eH
	bJ = eH
	bK = eH
	bL = mf
	goto C
aq:
	cj = 0
	l8 = cj
	l9 = l5
	ma = cj
	mb = cj
	mc = cj
	md = l6
	me = l7
	mf = cj
	goto ap
ar:
	l5 = lZ
	l6 = 0
	l7 = l4
	goto aq
as:
	lZ = 1078
	l4 = F
	goto ar
at:
	T = c
	U = d
	V = G
	W = 1079
	X = 0
	goto b
au:
	ci = 0
	m6 = c
	m7 = d
	m8 = ci
	m9 = G
	na = 1079
	nb = ci
	nc = ci
	nd = ci
	ne = ci
	nf = H
	goto ai
av:
	lY = 0
	eJ = lN
	eK = c
	eL = d
	eM = lO
	eN = lP
	eO = lQ
	eP = lR
	eQ = lS
	eR = lT
	eS = lU
	eT = lV
	eU = lY
	eV = lY
	eW = lW
	eX = lX
	goto l
aw:
	lN = lD
	lO = lE
	lP = lF
	lQ = lG
	lR = lH
	lS = lI
	lT = lJ
	lU = lK
	lV = lL
	lW = 0
	lX = lM
	goto av
ax:
	lD = 0
	lE = lu
	lF = lv
	lG = lw
	lH = lx
	lI = ly
	lJ = lz
	lK = lA
	lL = lB
	lM = lC
	goto aw
ay:
	ch = 0
	lu = ch
	lv = lq
	lw = lr
	lx = ch
	ly = ch
	lz = ch
	lA = ls
	lB = lt
	lC = ch
	goto ax
az:
	lq = G
	lr = 1080
	ls = em
	lt = al
	goto ay
aA:
	cg = 0
	lD = E
	lE = cg
	lF = G
	lG = 1080
	lH = cg
	lI = cg
	lJ = cg
	lK = em
	lL = al
	lM = cg
	goto aw
aB:
	cf = 0
	lu = cf
	lv = lm
	lw = ln
	lx = cf
	ly = cf
	lz = cf
	lA = cf
	lB = lo
	lC = lp
	goto ax
aC:
	lZ = 1084
	l4 = A
	goto ar
aD:
	lq = I
	lr = 1085
	ls = 0
	lt = A
	goto ay
aE:
	eG = 0
	l8 = eG
	l9 = lk
	ma = eG
	mb = eG
	mc = eG
	md = ll
	me = A
	mf = bX
	goto ap
aF:
	lk = 1108
	ll = gj
	goto aE
aG:
	gH = 0
	bt = gH
	bu = c
	bv = b
	bw = d
	bx = lc
	by = h
	bz = q
	bA = ld
	bB = le
	bC = lf
	bD = lg
	bE = lh
	bF = n
	bG = f
	bH = A
	bI = li
	bJ = gH
	bK = gH
	bL = lj
	goto C
aH:
	eF = 0
	lc = eF
	ld = 1108
	le = eF
	lf = eF
	lg = eF
	lh = gj
	li = J
	lj = bX
	goto aG
aI:
	gG = 0
	eJ = k3
	eK = c
	eL = d
	eM = k4
	eN = k5
	eO = k6
	eP = k7
	eQ = k8
	eR = k9
	eS = B
	eT = gG
	eU = la
	eV = gG
	eW = gG
	eX = lb
	goto l
f:
	k3 = 0
	k4 = b7
	k5 = b8
	k6 = b9
	k7 = ca
	k8 = cb
	k9 = cc
	la = cd
	lb = ce
	goto aI
M:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k0 {
		goto aJ
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k1
	if k1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	qG = Fn3981(m)
	a = m.M
	if qG != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gE
	qH = m.G1
	qI = m.G34
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, qH+55889, b+96)
	a = m.M
ci:
	k2 = 0
	be = k2
	bf = c
	bg = d
	bh = g
	bi = 1113
	bj = u
	bk = v
	bl = w
	bm = B
	bn = f
	bo = aW
	bp = i
	bq = 0
	br = k2
	bs = gD
	goto h
n:
	cZ = eB
	c0 = c
	c1 = b
	c2 = d
	c3 = g
	c4 = h
	c5 = q
	c6 = eC
	c7 = t
	c8 = p
	c9 = x
	da = B
	db = n
	dc = f
	dd = i
	de = eD
	df = eE
	dg = aw
	goto aa
aK:
	eB = kY
	eC = 1114
	eD = kZ
	eE = 0
	goto n
aL:
	qF = *(*int32)(unsafe.Add(a, uint32(kW)))
	m.Env.PyErr_SetString(m, qF, kX)
	a = m.M
	kY = kV
	kZ = 0
	goto aK
aM:
	eB = O
	eC = 1114
	eD = 0
	eE = 0
	goto n
cj:
	ae = 0
	eJ = as
	eK = c
	eL = d
	eM = ae
	eN = aR
	eO = 1084
	eP = ae
	eQ = ae
	eR = ae
	eS = ae
	eT = A
	eU = ar
	eV = ae
	eW = ae
	eX = ae
	goto l
b5:
	qC = m.G1
	qD = m.G6
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	m.Env.PyErr_SetString(m, qE, qC+49297)
	a = m.M
	goto an
a:
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hw {
		goto aN
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hx
	if hx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	hy = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[96])))
	f0 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[97])))
	oJ = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, oI, f0, oJ)
	a = m.M
	if bN == 0 {
		goto ck
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hz {
		F = bN
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hz + 1
	F = bN
aO:
	hC = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[96])))
	f1 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[98])))
	oO = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, oN, f1, oO)
	a = m.M
	if bO == 0 {
		goto cl
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hD {
		ai = bO
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hD + 1
	ai = bO
aP:
	oS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oT = m.G32
	if oS == oT {
		goto cm
	}
	aj = 0
	hK = -2147483647
	hL = hi
	aN = F
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	oU = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[99])))
	if ak == 0 {
		hV = aj
		hW = aN
		hX = ai
		goto co
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hM + 1
cp:
	G = m.Env.PyObject_Vectorcall(m, aN, hL, hK, ak)
	a = m.M
	if aj == 0 {
		goto N
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hN {
		goto N
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hO
	if hO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	hP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hP {
		goto aQ
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hQ
	if hQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	hR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hR {
		goto aR
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hS
	if hS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	hT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hT {
		goto aS
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hU
	if hU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aS:
	if G != 0 {
		goto cq
	}
	f4 = 0
	hV = f4
	hW = f4
	hX = f4
co:
	L = 0
	aY = L
	aZ = c
	a0 = hV
	a1 = d
	a2 = L
	a3 = 1078
	a4 = L
	a5 = L
	a6 = L
	a7 = L
	a8 = f
	a9 = hW
	ba = L
	bb = L
	bc = L
	bd = hX
	goto i
b4:
	hm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oA = m.G13
	if hm != oA {
		goto cr
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oB <= fU {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fU + 1
	fV = *(*int32)(unsafe.Add(a, uint32(j+16+fU<<2)))
	hn = *(*int32)(unsafe.Add(a, uint32(fV)))
	if hn < 1073741824 {
		hp = hn
		fY = fV
		goto aT
	}
	r = fV
	goto m
cs:
	hq = m.Env.PyIter_Next(m, j)
	a = m.M
	if hq != 0 {
		r = hq
		goto m
	}
	fZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(fZ)+88))
	if hr == 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	if hs == 0 {
		goto a
	}
	oF = m.G15
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = Fn3845(m, hs, oG)
	a = m.M
	if oH == 0 {
		goto an
	}
	el = *(*int32)(unsafe.Add(a, uint32(fZ)+88))
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(fZ)+88)) = ht
	if el == ht {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hu {
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = hv
	if hv != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(fY))) = hp + 1
	r = fY
	goto m
cr:
	oC = m.G11
	if hm != oC {
		goto cs
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oD <= fW {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fW + 1
	oE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(oE+fW<<2)))
	ho = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741824 <= ho {
		r = fX
		goto m
	}
	hp = ho
	fY = fX
	goto aT
ck:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto ct
	}
	oK = m.G20
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, hA, oL)
	a = m.M
	if oM == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	hB = Fn3814(m, f0)
	a = m.M
	if hB == 0 {
		goto ao
	}
	F = hB
	goto aO
cl:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto cu
	}
	oP = m.G20
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_GivenExceptionMatches(m, hE, oQ)
	a = m.M
	if oR == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	hF = Fn3814(m, f1)
	a = m.M
	if hF == 0 {
		goto as
	}
	ai = hF
	goto aP
cm:
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < hG {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = hG + 1
cv:
	hH = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < hH {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = hH + 1
cw:
	hI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hI {
		goto aU
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hJ
	if hJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aU:
	aj = f3
	hK = 2
	hL = b + 176
	aN = f2
	goto cn
cq:
	hY = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[96])))
	f5 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[97])))
	oW = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, oV, f5, oW)
	a = m.M
	if bP == 0 {
		goto cx
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hZ {
		H = bP
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hZ + 1
	H = bP
aV:
	h2 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[96])))
	f6 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[100])))
	o1 = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, o0, f6, o1)
	a = m.M
	if bQ == 0 {
		goto cy
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h3 {
		aO = bQ
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h3 + 1
	aO = bQ
aW:
	o5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o6 = m.G32
	if o5 == o6 {
		goto cz
	}
	aP = 0
	ia = -2147483647
	ib = fQ
	bR = H
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aP
	al = Fn3796(m, bR, ib, ia)
	a = m.M
	if aP == 0 {
		goto O
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ic {
		goto O
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = id
	if id != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	ie = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ie {
		goto aX
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ig
	if ig != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aX:
	ih = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ih {
		goto aY
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ii
	if ii != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aY:
	em = 0
	if al != 0 {
		goto cB
	}
	T = c
	U = d
	V = G
	W = 1079
	X = em
	goto b
cx:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto cC
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, h0, oY)
	a = m.M
	if oZ == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	h1 = Fn3814(m, f5)
	a = m.M
	if h1 == 0 {
		goto at
	}
	H = h1
	goto aV
cy:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto cD
	}
	o2 = m.G20
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, h4, o3)
	a = m.M
	if o4 == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	h5 = Fn3814(m, f6)
	a = m.M
	if h5 == 0 {
		goto au
	}
	aO = h5
	goto aW
cz:
	f7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < h6 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = h6 + 1
cE:
	h7 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < h7 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = h7 + 1
cF:
	h8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < h8 {
		goto aZ
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = h9
	if h9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	aP = f8
	ia = 2
	ib = b + 176
	bR = f7
	goto cA
cB:
	ij = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[96])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[97])))
	o8 = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, o7, f9, o8)
	a = m.M
	if bS == 0 {
		goto cG
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ik {
		E = bS
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ik + 1
	E = bS
a0:
	in = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[96])))
	ga = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[101])))
	pd = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, pc, ga, pd)
	a = m.M
	if bT == 0 {
		goto cH
	}
	io = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < io {
		Z = bT
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = io + 1
	Z = bT
a1:
	ph = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[102])))
	pi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	is = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if is == 0 {
		goto cI
	}
	pj = m.T0[is].(func(*base.Module, int32, int32) int32)(m, o, ir)
	a = m.M
	am = pj
cJ:
	it = 1080
	if am != 0 {
		goto cK
	}
	bU = 0
	lN = E
	lO = bU
	lP = G
	lQ = it
	lR = bU
	lS = bU
	lT = bU
	lU = em
	lV = al
	lW = Z
	lX = bU
	goto av
cG:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto cL
	}
	o9 = m.G20
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, il, pa)
	a = m.M
	if pb == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	im = Fn3814(m, f9)
	a = m.M
	if im == 0 {
		goto az
	}
	E = im
	goto a0
cH:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto cM
	}
	pe = m.G20
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_GivenExceptionMatches(m, ip, pf)
	a = m.M
	if pg == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	iq = Fn3814(m, ga)
	a = m.M
	if iq == 0 {
		goto aA
	}
	Z = iq
	goto a1
cI:
	pk = m.Env.PyObject_GetAttr(m, o, ir)
	a = m.M
	am = pk
	goto cJ
cK:
	pl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pm = m.G32
	if pl == pm {
		goto cN
	}
	aQ = E
	an = 0
	iy = fQ
	iz = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	pn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[103])))
	if ao == 0 {
		iL = aQ
		iM = an
		iN = am
		iO = Z
		goto cP
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iA {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = iA + 1
cQ:
	gd = m.Env.PyObject_Vectorcall(m, aQ, iy, iz, ao)
	a = m.M
	if an == 0 {
		goto P
	}
	iB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iB {
		goto P
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iC
	if iC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	iD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iD {
		goto a2
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iE
	if iE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a2:
	iF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iF {
		goto a3
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iG
	if iG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	iH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iH {
		goto a4
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iI
	if iI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	iJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iJ {
		goto a5
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iK
	if iK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a5:
	if gd != 0 {
		goto cR
	}
	en = 0
	iL = en
	iM = en
	iN = en
	iO = en
cP:
	ap = 0
	cr = iL
	cs = c
	ct = iM
	cu = d
	cv = ap
	cw = G
	cx = it
	cy = ap
	cz = ap
	cA = ap
	cB = ap
	cC = al
	cD = ap
	cE = iN
	cF = iO
	cG = ap
	goto L
cN:
	gb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < iu {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = iu + 1
cS:
	iv = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < iv {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = iv + 1
cT:
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		goto a6
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	aQ = gb
	an = gc
	iy = b + 176
	iz = 2
	goto cO
cR:
	aa = m.Env.PyList_New(m, int32(3))
	a = m.M
	if aa == 0 {
		lm = G
		ln = 1077
		lo = al
		lp = gd
		goto aB
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(ge)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ge))) = G
	po = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[104])))
	pp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if iQ == 0 {
		goto cU
	}
	pq = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, o, iP)
	a = m.M
	aq = pq
cV:
	if aq != 0 {
		goto cW
	}
	ab = 0
	fe = aa
	ff = c
	fg = b
	fh = d
	fi = ab
	fj = h
	fk = q
	fl = 1082
	fm = ab
	fn = ab
	fo = ab
	fp = ab
	fq = n
	fr = f
	fs = ab
	ft = ab
	fu = ab
	goto bY
cU:
	pr = m.Env.PyObject_GetAttr(m, o, iP)
	a = m.M
	aq = pr
	goto cV
cW:
	A = m.Env.PyNumber_Add(m, aa, aq)
	a = m.M
	if A == 0 {
		ac = 0
		cZ = aa
		c0 = c
		c1 = b
		c2 = d
		c3 = ac
		c4 = h
		c5 = q
		c6 = 1082
		c7 = ac
		c8 = ac
		c9 = ac
		da = ac
		db = n
		dc = f
		dd = ac
		de = ac
		df = ac
		dg = aq
		goto aa
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iR {
		goto a7
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iS
	if iS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a7:
	iT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iT {
		goto a8
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iU
	if iU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a8:
	iV = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[96])))
	gf = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[97])))
	pt = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, ps, gf, pt)
	a = m.M
	if bV == 0 {
		goto cX
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iW {
		I = bV
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iW + 1
	I = bV
a9:
	iZ = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[96])))
	gg = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[105])))
	py = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, px, gg, py)
	a = m.M
	if bW == 0 {
		goto cY
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i0 {
		ar = bW
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = i0 + 1
	ar = bW
ba:
	pC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	pD = m.G32
	if pC == pD {
		goto cZ
	}
	as = 0
	i7 = -2147483647
	aR = I
	i8 = hi
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = as
	pE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[106])))
	if at == 0 {
		goto cj
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i9 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = i9 + 1
c1:
	bX = m.Env.PyObject_Vectorcall(m, aR, i8, i7, at)
	a = m.M
	if as == 0 {
		goto Q
	}
	ja = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ja {
		goto Q
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jb
	if jb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Q:
	jc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jc {
		goto bb
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jd
	if jd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bb:
	je = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < je {
		goto bc
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jf
	if jf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bc:
	jg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jg {
		goto bd
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jh
	if jh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bd:
	gj = 0
	if bX != 0 {
		goto c2
	}
	l5 = 1084
	l6 = gj
	l7 = A
	goto aq
cX:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto c3
	}
	pu = m.G20
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, iX, pv)
	a = m.M
	if pw == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	iY = Fn3814(m, gf)
	a = m.M
	if iY == 0 {
		goto aC
	}
	I = iY
	goto a9
cY:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 == 0 {
		goto c4
	}
	pz = m.G20
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, i1, pA)
	a = m.M
	if pB == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	i2 = Fn3814(m, gg)
	a = m.M
	if i2 == 0 {
		goto aD
	}
	ar = i2
	goto ba
cZ:
	gh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < i3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = i3 + 1
c5:
	i4 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < i4 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = i4 + 1
c6:
	i5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i5 {
		goto be
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i6
	if i6 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	as = gi
	i7 = 2
	aR = gh
	i8 = b + 176
	goto c0
c2:
	ji = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[96])))
	gk = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[97])))
	pG = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, pF, gk, pG)
	a = m.M
	if bY == 0 {
		goto c7
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jj {
		J = bY
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = jj + 1
	J = bY
bf:
	jm = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[96])))
	gl = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[107])))
	pL = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, pK, gl, pL)
	a = m.M
	if bZ == 0 {
		goto c8
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jn {
		aS = bZ
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jn + 1
	aS = bZ
bg:
	pP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pQ = m.G32
	if pP == pQ {
		goto c9
	}
	aT = 0
	ju = -2147483647
	b0 = J
	jv = fQ
da:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	gp = Fn3796(m, b0, jv, ju)
	a = m.M
	if aT == 0 {
		goto R
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jw {
		goto R
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jx
	if jx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	jy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jy {
		goto bh
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jz
	if jz != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bh:
	jA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jA {
		goto bi
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jB
	if jB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bi:
	if gp != 0 {
		goto db
	}
	lk = 1108
	ll = 0
	goto aE
c7:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto dc
	}
	pH = m.G20
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = m.Env.PyErr_GivenExceptionMatches(m, jk, pI)
	a = m.M
	if pJ == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	jl = Fn3814(m, gk)
	a = m.M
	if jl == 0 {
		goto aF
	}
	J = jl
	goto bf
c8:
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo == 0 {
		goto dd
	}
	pM = m.G20
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = m.Env.PyErr_GivenExceptionMatches(m, jo, pN)
	a = m.M
	if pO == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	jp = Fn3814(m, gl)
	a = m.M
	if jp == 0 {
		goto aH
	}
	aS = jp
	goto bg
c9:
	gm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < jq {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = jq + 1
de:
	jr = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < jr {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = jr + 1
df:
	js = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < js {
		goto bj
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jt
	if jt != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	aT = gn
	ju = 2
	b0 = gm
	jv = b + 176
	goto da
db:
	au = m.Env.PyList_New(m, int32(2))
	a = m.M
	if au == 0 {
		lm = gp
		ln = 1083
		lo = A
		lp = bX
		goto aB
	}
	jC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(jC))) = bX
	B = m.Env.PyNumber_Add(m, A, au)
	a = m.M
	if B == 0 {
		aU = 0
		lc = aU
		ld = 1083
		le = aU
		lf = aU
		lg = aU
		lh = aU
		li = au
		lj = aU
		goto aG
	}
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto bk
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bk:
	jF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jF {
		goto bl
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jG
	if jG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bl:
	pR = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[108])))
	pS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if jI == 0 {
		goto dg
	}
	pT = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, o, jH)
	a = m.M
	aV = pT
dh:
	if aV != 0 {
		goto di
	}
	eo = 0
	aA = c
	aB = b
	aC = d
	aD = h
	aE = q
	aF = 1112
	aG = eo
	aH = eo
	aI = eo
	aJ = eo
	aK = B
	aL = n
	aM = f
	goto e
dg:
	pU = m.Env.PyObject_GetAttr(m, o, jH)
	a = m.M
	aV = pU
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jJ
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[109])))
	C = Fn3796(m, pW, b+180, -2147483647)
	a = m.M
	if C == 0 {
		jK = 0
		aA = c
		aB = b
		aC = d
		aD = h
		aE = q
		aF = 1113
		aG = jJ
		aH = jK
		aI = jK
		aJ = aV
		aK = B
		aL = n
		aM = f
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pX = m.G11
	if jL == pX {
		goto dj
	}
	pY = m.G13
	if jL != pY {
		goto dk
	}
dj:
	jM = *(*int32)(unsafe.Add(a, uint32(C)))
	if jM <= 1073741823 {
		goto dl
	}
	i = C
	et = 0
	b1 = 0
S:
	gs = 0
	u = gs
	v = gs
	w = gs
	g = aV
	N = et
T:
	if b1 != 0 {
		goto dm
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p2 = m.G11
	jT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p1 != p2 {
		goto dn
	}
	if jT <= N {
		goto o
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(p3+N<<2)))
	jU = *(*int32)(unsafe.Add(a, uint32(gt)))
	if jU < 1073741824 {
		jW = jU
		gv = gt
		goto bm
	}
	gw = gt
bn:
	k = gw
	eu = N + 1
do:
	j2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p7 = m.G13
	if j2 == p7 {
		goto dp
	}
	p8 = m.G11
	if j2 != p8 {
		goto dq
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if j3 != 3 {
		b2 = j3
		goto bo
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j5 {
		gx = j4
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = j5 + 1
	p9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gx = p9
dr:
	ew = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < j6 {
		j7 = gx
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = j6 + 1
	qa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	j7 = qa
ds:
	gy = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if j8 <= 1073741823 {
		kg = j8
		kh = ew
		gB = gy
		ki = ev
		goto bp
	}
	b3 = ew
	b4 = gy
	b5 = ev
bq:
	kj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kj {
		p = b3
		t = b4
		x = b5
		goto p
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kk
	if kk == 0 {
		kr = b3
		ks = k
		kt = b4
		ku = b5
		goto br
	}
	p = b3
	t = b4
	x = b5
p:
	if w == 0 {
		goto U
	}
	kv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kv {
		goto U
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kw
	if kw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if v == 0 {
		goto V
	}
	kx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kx {
		goto V
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ky
	if ky != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if u == 0 {
		goto W
	}
	kz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kz {
		goto W
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kA
	if kA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	ad = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ad != 0 {
		goto dt
	}
	dM = c
	dN = b
	dO = d
	dP = g
	dQ = h
	dR = q
	dS = 1114
	dT = t
	dU = p
	dV = x
	dW = B
	dX = n
	dY = f
	dZ = i
	goto ab
bs:
	if 1073741823 < gr {
		i = eq
		et = er
		b1 = es
		goto S
	}
	jS = gr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		i = eq
		et = er
		b1 = es
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = eq
	et = er
	b1 = es
	goto S
dk:
	jP = 1113
	jQ = 0
	ep = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if ep != 0 {
		goto du
	}
	mZ = c
	m0 = d
	m1 = aV
	m2 = C
	m3 = jP
	m4 = jQ
	m5 = B
	goto aj
dl:
	jN = jM + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = jN
	jO = 0
	gr = jN
	eq = C
	er = jO
	es = jO
	goto bs
du:
	pZ = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(pZ)+112))
	if jR == 0 {
		gq = 0
		b7 = aV
		b8 = C
		b9 = jP
		ca = gq
		cb = gq
		cc = jQ
		cd = ep
		ce = gq
		goto f
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(C)))
	gr = p0
	eq = ep
	er = -1
	es = jR
	goto bs
o:
	jZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jZ {
		goto bt
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j0
	if j0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bt:
	j1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j1 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j1 + 1
dv:
	d0 = c
	bM = b
	d1 = d
	d2 = h
	d3 = g
	d4 = u
	d5 = v
	d6 = w
	d7 = g
	d8 = B
	d9 = n
	ea = f
	goto bN
dm:
	jX = m.T0[b1].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if jX != 0 {
		k = jX
		eu = N
		goto do
	}
	jY = m.Env.PyErr_Occurred(m)
	a = m.M
	if jY == 0 {
		goto o
	}
	p4 = m.G15
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = Fn3845(m, jY, p5)
	a = m.M
	if p6 != 0 {
		goto dw
	}
	dM = c
	dN = b
	dO = d
	dP = g
	dQ = h
	dR = q
	dS = 1113
	dT = u
	dU = v
	dV = w
	dW = B
	dX = n
	dY = f
	dZ = i
	goto ab
bm:
	*(*int32)(unsafe.Add(a, uint32(gv))) = jW + 1
	gw = gv
	goto bn
dn:
	if jT <= N {
		goto o
	}
	gu = *(*int32)(unsafe.Add(a, uint32(i+16+N<<2)))
	jV = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < jV {
		gw = gu
		goto bn
	}
	jW = jV
	gv = gu
	goto bm
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
br:
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
	p = kr
	t = kt
	x = ku
	goto p
dx:
	kl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kl {
		goto bu
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = km
	if km != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bu:
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(qj)+112))
	aW = m.T0[ez].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aW != 0 {
		goto dy
	}
	kn = 0
	gD = kn
	gE = qi + 29060
	gF = kn
	goto M
bv:
	b7 = g
	b8 = k
	b9 = 1113
	ca = u
	cb = v
	cc = w
	cd = i
	ce = 0
	goto f
dq:
	z = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if z != 0 {
		goto dx
	}
	goto bv
bp:
	*(*int32)(unsafe.Add(a, uint32(gB))) = kg + 1
	b3 = kh
	b4 = gB
	b5 = ki
	goto bq
dz:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kd {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kd + 1
dA:
	ey = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ke = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ke {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ke + 1
dB:
	gA = *(*int32)(unsafe.Add(a, uint32(k)+24))
	kf = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741824 <= kf {
		b3 = ey
		b4 = gA
		b5 = ex
		goto bq
	}
	kg = kf
	kh = ey
	gB = gA
	ki = ex
	goto bp
bo:
	if b2 < 4 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	qb = m.G1
	qc = m.G34
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, qb+106887, b+64)
	a = m.M
	goto bv
dp:
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if j9 == 3 {
		goto dz
	}
	b2 = j9
	goto bo
dC:
	gz = 0
	ka = 1113
	if b2 < gz {
		b7 = g
		b8 = k
		b9 = ka
		ca = u
		cb = v
		cc = w
		cd = i
		ce = gz
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	kb = m.G1
	if b2 == 1 {
		goto dD
	}
	kc = 29060
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kb + kc
	qf = m.G34
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_Format(m, qg, kb+55889, b+80)
	a = m.M
	b7 = g
	b8 = k
	b9 = ka
	ca = u
	cb = v
	cc = w
	cd = i
	ce = gz
	goto f
dD:
	kc = 107423
	goto dE
dy:
	qk = m.G1
	aX = m.T0[ez].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aX == 0 {
		gD = 0
		gE = qk + 107423
		gF = 1
		goto M
	}
	ql = m.G1
	b6 = m.T0[ez].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if b6 == 0 {
		gD = aX
		gE = ql + 29060
		gF = 2
		goto M
	}
	ko = 0
	qm = m.T0[ez].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	qn = Fn3980(m, qm, 3)
	a = m.M
	if !(ko <= qn) {
		bt = b6
		bu = c
		bv = b
		bw = d
		bx = g
		by = h
		bz = q
		bA = 1113
		bB = u
		bC = v
		bD = w
		bE = B
		bF = n
		bG = f
		bH = aW
		bI = i
		bJ = z
		bK = ko
		bL = aX
		goto C
	}
	kp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kp {
		p = aX
		t = b6
		x = aW
		goto p
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kq
	if kq != 0 {
		p = aX
		t = b6
		x = aW
		goto p
	}
	kr = aX
	ks = z
	kt = b6
	ku = aW
	goto br
dt:
	kB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kB {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kB + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = g
	qo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qp = m.G13
	if qo != qp {
		goto dG
	}
	kC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kC {
		av = p
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kC + 1
	av = p
bw:
	aw = m.Env.PyNumber_Add(m, ad, av)
	a = m.M
	if aw != 0 {
		goto dH
	}
	k3 = av
	k4 = g
	k5 = ad
	k6 = 1114
	k7 = t
	k8 = p
	k9 = x
	la = i
	lb = 0
	goto aI
dG:
	kD = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if kD != 0 {
		av = kD
		goto bw
	}
	b7 = g
	b8 = ad
	b9 = 1114
	ca = t
	cb = p
	cc = x
	cd = i
	ce = 0
	goto f
dH:
	kE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kE {
		goto bx
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kF
	if kF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bx:
	kG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kG {
		goto by
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kH
	if kH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
by:
	qq = m.G1
	qr = m.G5
	qs = m.G16
	if t == qr {
		kV = 0
		kW = qs
		kX = qq + 67586
		goto aL
	}
	qt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qu = m.G9
	if qt != qu {
		goto dI
	}
	kI = m.Env.PyDict_Copy(m, t)
	a = m.M
	if kI != 0 {
		O = kI
		goto bz
	}
	gC = 0
	eB = gC
	eC = 1114
	eD = gC
	eE = gC
	goto n
bz:
	qw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(qw)+64))
	if kM == 0 {
		goto dJ
	}
	qx = m.G1
	qy = m.Env.Py_EnterRecursiveCall(m, qx+14034)
	a = m.M
	if qy != 0 {
		goto aM
	}
	kN = m.T0[kM].(func(*base.Module, int32, int32, int32) int32)(m, x, aw, O)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kN != 0 {
		eA = kN
		goto bA
	}
	qz = m.G1
	qA = m.G24
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB != 0 {
		goto aM
	}
	kV = O
	kW = qA
	kX = qz + 53319
	goto aL
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kJ
	qv = m.G9
	kK = Fn3796(m, qv, b+180, -2147483647)
	a = m.M
	if kK != 0 {
		O = kK
		goto bz
	}
	kL = 0
	eB = kL
	eC = 1114
	eD = kL
	eE = kJ
	goto n
bA:
	kP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kP {
		goto bB
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kQ
	if kQ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bB:
	kR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kR {
		goto bC
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kS
	if kS != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bC:
	kT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kT {
		u = t
		v = p
		w = x
		g = eA
		N = eu
		goto T
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kU
	if kU != 0 {
		u = t
		v = p
		w = x
		g = eA
		N = eu
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = t
	v = p
	w = x
	g = eA
	N = eu
	goto T
dJ:
	kO = m.Env.PyObject_Call(m, x, aw, O)
	a = m.M
	if kO != 0 {
		eA = kO
		goto bA
	}
	kY = O
	kZ = 0
	goto aK
ce:
	P = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if P != 0 {
		goto dK
	}
	mn = 0
	gJ = mn
	gK = mn
	gL = r
bD:
	Fn3769(m, P)
	a = m.M
	Fn3769(m, gK)
	a = m.M
	Fn3769(m, gJ)
	a = m.M
	Fn3769(m, gL)
	a = m.M
	T = c
	U = d
	V = j
	W = 1070
	X = 0
	goto b
cf:
	co = 0
	eI = 1070
	if cl < co {
		T = c
		U = d
		V = j
		W = eI
		X = co
		goto b
	}
	qN = m.G5
	if r == qN {
		qO = m.G1
		qP = m.G16
		qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
		m.Env.PyErr_SetString(m, qQ, qO+71605)
		a = m.M
		T = c
		U = d
		V = j
		W = eI
		X = co
		goto b
	}
	qR = m.G34
	mk = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1 < uint32(cl) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cl
	ml = m.G1
	if cl == 1 {
		goto dM
	}
	mm = 29060
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ml + mm
	qS = m.Env.PyErr_Format(m, mk, ml+55889, b+32)
	a = m.M
	T = c
	U = d
	V = j
	W = eI
	X = co
	goto b
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	qT = m.G1
	qU = m.Env.PyErr_Format(m, mk, qT+106887, b+48)
	a = m.M
	T = c
	U = d
	V = j
	W = eI
	X = co
	goto b
dM:
	mm = 107423
	goto dN
dO:
	mt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mt {
		l = cp
		e = ax
		goto c
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mu
	if mu != 0 {
		l = cp
		e = ax
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	l = cp
	e = ax
	goto c
dK:
	mo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mo {
		goto bE
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mp
	if mp != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bE:
	qV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	ax = m.T0[gI].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if ax != 0 {
		goto dP
	}
	mq = 0
dQ:
	qW = Fn3981(m)
	a = m.M
	if qW != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mq
	mr = m.G1
	if ax != 0 {
		goto dS
	}
	ms = 29060
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mr + ms
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, mr+55889, b+16)
	a = m.M
dR:
	gJ = 0
	gK = ax
	gL = 0
	goto bD
dU:
	q0 = m.T0[gI].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	q1 = Fn3980(m, q0, 2)
	a = m.M
	if q1 == 0 {
		goto dO
	}
	gJ = cp
	gK = ax
	gL = 0
	goto bD
dP:
	cp = m.T0[gI].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if cp != 0 {
		goto dU
	}
	mq = 1
	goto dQ
dS:
	ms = 107423
	goto dT
dV:
	mR = 0
	rk = m.Env.PyDict_SetItem(m, n, e, l)
	a = m.M
	if mR <= rk {
		c = e
		d = l
		goto b3
	}
	goto cd
af:
	mI = 1071
	rd = m.G20
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	R = m.Env.PyObject_RichCompare(m, e, re, int32(2))
	a = m.M
	if R == 0 {
		mS = mI
		goto am
	}
	rf = m.G26
	if R == rf {
		goto bF
	}
	rg = m.G14
	if R == rg {
		goto bF
	}
	rh = m.G5
	if R != rh {
		goto dW
	}
bF:
	ri = m.G26
	gQ = base.B2i32(R == ri)
dX:
	mJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mJ {
		goto bG
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = mK
	if mK != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bG:
	mL = 0
	if mL <= gQ {
		goto dY
	}
	mV = mL
	mW = mI
	mX = 0
	goto ak
b9:
	q6 = m.G25
	if mC == q6 {
		rm = *(*float64)(unsafe.Add(a, uint32(e)+8))
		gO = base.F64_eq(rm, float64(500))
		goto ag
	}
	mD = 1071
	Q = m.Env.PyObject_RichCompare(m, e, mB, int32(2))
	a = m.M
	if Q == 0 {
		mS = mD
		goto am
	}
	q7 = m.G26
	if Q == q7 {
		goto bH
	}
	q8 = m.G14
	if Q == q8 {
		goto bH
	}
	q9 = m.G5
	if Q != q9 {
		goto dZ
	}
bH:
	ra = m.G26
	gN = base.B2i32(Q == ra)
d0:
	mE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mE {
		goto bI
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mF
	if mF != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bI:
	mG = 0
	if gN < mG {
		mT = mD
		mU = mG
		goto al
	}
	gO = gN
	goto ag
dZ:
	rb = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	gN = rb
	goto d0
dW:
	rj = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	gQ = rj
	goto dX
dY:
	mM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mM {
		goto bJ
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mN
	if mN != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bJ:
	if gQ == 0 {
		goto dV
	}
	goto j
	goto j
}
func Fn11068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, e0, b, e1, aT, aU, bs, aV, e2, e3, w, an, e4, e5, e6, ao int32
	var bt, j, ap, bu, e7, aW, e8, ab, bv, aq, e9, fa, fb, bw, bx, by int32
	var fc, fd, fe, aX, bz, r, ff, fg, ar, as, bA, bB, bC, bD, O, bE int32
	var ac, bF, fh, fi, bG, o, bH, bI, bJ, bK, bL, k, fj, bM, bN, x int32
	var fk, bO, bP, fl, fm, bQ, e, bR, fn, bS, bT, y, bU, bV, bW, at int32
	var fo, z, bX, fp, au, av, bY, bZ, b0, b1, ad, P, b2, b3, aY, ae int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, aZ, af, fq, a0, A, fr, cd int32
	var a1, ce, a2, cf, fs, aw, f, g, cg, ch, ft, a3, fu, ag, ci, cj int32
	var fv, fw, fx, a4, B, fy, ck, fz, cl, fA, fB, h, cm, cn, co, fC int32
	var cp, fD, cq, fE, fF, d, fG, fH, fI, fJ, cr, cs, C, ct, fK, a5 int32
	var cu, fL, fM, a6, s, fN, fO, Q, R, cv, cw, a7, a8, cx, cy, t int32
	var D, ax, ay, cz, ah, cA, cB, cC, cD, cE, cF, cG, cH, az, cI, cJ int32
	var cK, cL, cM, cN, cO, fP, cP, fQ, cQ, fR, aA, cR, cS, cT, cU, fS int32
	var fT, cV, fU, fV, fW, fX, S, cW, cX, cY, cZ, fY, fZ, c0, c1, c2 int32
	var c3, T, c4, c5, aB, c6, c7, aC, c8, c9, da, U, V, W, E, f0 int32
	var db, f1, f2, f3, dc, f4, f5, f6, f7, l, dd, de, df, dg, dh, f8 int32
	var f9, ga, gb, gc, a9, di, dj, gd, ba, dk, aD, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, aE, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, ge, bb, gf, ai, dJ, dK, gg, gh, gi, bc, u, gj int32
	var gk, X, Y, dL, dM, bd, be, dN, dO, v, aF, F, aG, gl, gm, dP int32
	var p, dQ, dR, dS, dT, gn, dU, dV, G, gp, dW, dX, gq, gr, dY, i int32
	var dZ, gs, d0, d1, H, d2, d3, d4, aH, gt, I, d5, gu, aI, aJ, d6 int32
	var d7, d8, d9, aj, Z, ea, eb, bf, ak, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, al, gv, bg, J, gw, el, bh, em, bi, en, gx, aK, K, L int32
	var eo, ep, gy, gz, aL, eq, er, es, et, aM, eu, ev, ew, ex, ey, ez int32
	var eA, gA, gB, aN, eB, eC, eD, bj, bk, bl, aa, q, eE, eF, eG, eH int32
	var eI, gC, gD, gE, gF, gG, bm, eJ, eK, gH, bn, eL, eM, gI, gJ, bo int32
	var eN, eO, bp, bq, c, aO, eP, eQ, N, aP, eR, eS, aQ, eT, eU, aR int32
	var eV, eW, eX, n, aS, eY, eZ, am int32
	var gK int64
	_, _ = e6, fb
	br = 0
	e0 = m.G0
	b = e0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	e1 = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gK
	if l3 == br {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto d
	}
	if aT == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 50750
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 107423
	e9 = m.G16
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, aq+106803, b)
	a = m.M
d:
	bz = m.G1
	Fn10762(m, bz+50722, 845, bz+3421)
	a = m.M
	am = 0
f:
	m.G0 = b + 96
	return am
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS == 0 {
		am = n
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eY {
		am = n
		goto f
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eZ
	if eZ != 0 {
		am = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	am = n
	goto f
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP == 0 {
		goto i
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eR {
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eS
	if eS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aQ == 0 {
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eT {
		goto j
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eU
	if eU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eV {
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eW
	if eW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	eX = m.G1
	Fn10762(m, eX+50722, N, eX+3421)
	a = m.M
	n = 0
	goto b
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO == 0 {
		N = c
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eP {
		N = c
		goto c
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eQ
	if eQ != 0 {
		N = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	N = c
	goto c
R:
	ff = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fg = m.G32
	if ff == fg {
		goto aE
	}
	O = 0
	bE = b + 68
	ac = r
	bF = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	fh = m.G20
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi
	bG = 0
	o = Fn10754(m, ac, bE, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if O == bG {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	k = 846
	if o == bL {
		c = k
		goto a
	}
	fj = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[111])))
	x = m.Env.X_PyType_Lookup(m, bM, bN)
	a = m.M
	if x == 0 {
		goto aG
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fk)+136))
	if bO != 0 {
		goto aH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		e = x
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bP + 1
	e = x
T:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	fn = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[112])))
	y = m.Env.X_PyType_Lookup(m, bS, bT)
	a = m.M
	if y == bR {
		goto aI
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+136))
	if bV != 0 {
		goto aJ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = y
	bX = bU
aL:
	fp = m.G32
	if bX == fp {
		goto aM
	}
	ad = z
	P = 0
	b2 = b + 68
	b3 = -2147483648
aN:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ae = Fn10754(m, ad, b2, b3, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	if P == aY {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	if ae == b8 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	aZ = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(af)+92))
	a0 = fq
aO:
	A = *(*int32)(unsafe.Add(a, uint32(a0)))
	if A == 0 {
		goto aP
	}
	fr = m.G5
	if A != fr {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cd != 0 {
		a0 = cd
		goto aO
	}
	a1 = 0
	aw = a1
	f = a1
	g = a1
aR:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	ch = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[113])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[114])))
	fu = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a3, fu)
	a = m.M
	if ag == cg {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	B = ag
aU:
	fy = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[115])))
	fz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cl == 0 {
		goto aV
	}
	fA = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, B, ck)
	a = m.M
	h = fA
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if h != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aC == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	da = m.G1
	Fn10762(m, da+50722, 847, da+3421)
	a = m.M
	Fn10964(m, af, b+92, b+88, b+80)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	E = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	if E == 0 {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if db != 0 {
		goto aY
	}
	f1 = m.Env.PyObject_Call(m, e, E, int32(0))
	a = m.M
	l = f1
X:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto Z
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	if l == dh {
		goto q
	}
	f8 = m.G26
	if l == f8 {
		goto aa
	}
	f9 = m.G14
	if l == f9 {
		goto aa
	}
	ga = m.G5
	if l != ga {
		goto aZ
	}
aa:
	gb = m.G26
	a9 = base.B2i32(l == gb)
a0:
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	if a9 < 0 {
		goto q
	}
	if a9 != 0 {
		goto a1
	}
	gd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10786(m, gd, U, V, W)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
q:
	dk = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aw
	if aD == 0 {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dl {
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dm
	if dm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto s
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		c = k
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		c = k
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = k
	goto a
a2:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ac
	}
	fc = m.G20
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, by, fd)
	a = m.M
	if fe != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c = 846
	goto a
a4:
	if w == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
t:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	bu = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[113])))
	aW = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[116])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aW, e8)
	a = m.M
	if ab == ap {
		goto a2
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	r = ab
	goto R
P:
	if l2 != 1 {
		goto aD
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bt {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	j = ao
	goto t
Q:
	aV = 0
	e2 = m.G1
	e3 = Fn10951(m, l3, l1+l2<<2, b+64, aV, b+60, l2, aT, e2+50750, aV)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e3 < aV {
		goto a4
	}
	if l2 != 0 {
		j = w
		goto t
	}
	if w != 0 {
		j = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 50750
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 107423
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, an+106803, b+32)
	a = m.M
	goto d
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto Q
ac:
	aX = Fn10769(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	if aX != 0 {
		r = aX
		goto R
	}
	c = 846
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aE:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA + 1
a8:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto ad
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	O = ar
	bE = b + 64
	ac = as
	bF = 2
	goto aF
aH:
	bQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, x, o, bM)
	a = m.M
	if bQ == 0 {
		c = k
		goto a
	}
	e = bQ
	goto T
aG:
	fl = m.G4
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	m.Env.PyErr_SetObject(m, fm, bN)
	a = m.M
	c = k
	goto a
g:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
u:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c3 == c2 {
		goto e
	}
	T = c3
	goto g
n:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		c = k
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = k
	goto a
aI:
	fY = m.G4
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	m.Env.PyErr_SetObject(m, fZ, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto n
aJ:
	at = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, y, o, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if at == 0 {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	z = at
	bX = fo
	goto aL
aM:
	au = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bY + 1
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bZ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto ae
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	ad = av
	P = au
	b2 = b + 64
	b3 = 1
	goto aN
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ce + 1
bc:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cf + 1
bd:
	fs = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aw = A
	f = a2
	g = fs
	goto aR
aS:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto af
	}
	fv = m.G20
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cj, fw)
	a = m.M
	if fx != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto u
af:
	a4 = Fn10769(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	if a4 == 0 {
		goto u
	}
	B = a4
	goto aU
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aV:
	fB = m.Env.PyObject_GetAttr(m, B, ck)
	a = m.M
	h = fB
	goto aW
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	fC = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[117])))
	fD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cq == co {
		goto bf
	}
	fE = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, j, cp)
	a = m.M
	d = fE
bg:
	if d == 0 {
		goto u
	}
	fG = m.G26
	if d == fG {
		goto ah
	}
	fH = m.G14
	if d == fH {
		goto ah
	}
	fI = m.G5
	if d != fI {
		goto bh
	}
ah:
	fJ = m.G26
	cs = base.B2i32(d == fJ)
bi:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if cs != 0 {
		goto bj
	}
	if 1073741823 < C {
		goto ai
	}
	ct = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	fK = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[118])))
	cu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cu {
		a6 = a5
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cu + 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[118])))
	a6 = fM
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	s = a6
h:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fO = m.G32
	if fN == fO {
		goto bl
	}
	t = 0
	D = h
	ax = aZ
	ay = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	cz = 0
	ah = Fn10754(m, D, ax, ay, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if t == cz {
		goto w
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cA {
		goto w
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	if cB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	if ah == cG {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aw
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	if az == cI {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cK
	if cK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	fP = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[119])))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if cQ != 0 {
		goto bn
	}
	fR = m.Env.PyObject_Call(m, e, cP, int32(0))
	a = m.M
	S = fR
al:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	if S == 0 {
		c = k
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		n = ah
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		n = ah
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	n = ah
	goto b
bf:
	fF = m.Env.PyObject_GetAttr(m, j, cp)
	a = m.M
	d = fF
	goto bg
bn:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+14034)
	a = m.M
	if fT != 0 {
		goto an
	}
	cV = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, cP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cV != 0 {
		S = cV
		goto al
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto an
	}
	fV = m.G1
	fW = m.G24
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+53319)
	a = m.M
an:
	S = 0
	goto al
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		T = h
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		T = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	T = h
	goto g
bh:
	cr = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cr < 0 {
		goto bo
	}
	cs = cr
	goto bi
bj:
	if !(C < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if C == 1073741823 {
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		s = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = d
	goto h
bl:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv + 1
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cw + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	a7 = 2
	a8 = b + 64
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		t = Q
		D = R
		ax = a8
		ay = a7
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		t = Q
		D = R
		ax = a8
		ay = a7
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = Q
	D = R
	ax = a8
	ay = a7
	goto v
bm:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto A
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto e
a1:
	if U == 0 {
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dt
	if V == dt {
		goto C
	}
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	if W == dw {
		goto D
	}
	dx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dx {
		goto D
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dy
	if dy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	dz = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aw
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	if aE == dA {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dH
	dI = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[113])))
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[116])))
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bb, gf)
	a = m.M
	if ai == dH {
		goto br
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dJ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	u = ai
bt:
	gj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gk = m.G32
	if gj == gk {
		goto bu
	}
	v = 0
	aF = -2147483647
	F = u
	aG = aZ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	gl = m.G20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	dP = 0
	p = Fn10754(m, F, aG, aF, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	if v == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if p != 0 {
		goto bv
	}
	N = 848
	goto c
aY:
	f2 = m.G1
	f3 = m.Env.Py_EnterRecursiveCall(m, f2+14034)
	a = m.M
	if f3 != 0 {
		goto ap
	}
	dc = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, e, E, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dc != 0 {
		l = dc
		goto X
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto ap
	}
	f5 = m.G1
	f6 = m.G24
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+53319)
	a = m.M
ap:
	l = 0
	goto X
aZ:
	gc = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	a9 = gc
	goto a0
br:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto aq
	}
	gg = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, dK, gh)
	a = m.M
	if gi != 0 {
		goto bw
	}
	N = 848
	goto c
aq:
	bc = Fn10769(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	if bc != 0 {
		u = bc
		goto bt
	}
	N = 848
	goto c
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bu:
	X = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dL + 1
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dM {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dM + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	bd = 2
	be = b + 64
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		v = X
		aF = bd
		F = Y
		aG = be
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dO
	if dO != 0 {
		v = X
		aF = bd
		F = Y
		aG = be
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = X
	aF = bd
	F = Y
	aG = be
	goto H
bv:
	gn = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[111])))
	G = m.Env.X_PyType_Lookup(m, dU, dV)
	a = m.M
	if G == 0 {
		goto bz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gp)+136))
	if dW != 0 {
		goto bA
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		i = G
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dX + 1
	i = G
ar:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dZ
	gs = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[112])))
	H = m.Env.X_PyType_Lookup(m, d0, d1)
	a = m.M
	if H == dZ {
		goto bB
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+136))
	if d3 != 0 {
		goto bC
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d4 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = d4 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = H
	d5 = d2
bE:
	gu = m.G32
	if d5 == gu {
		goto bF
	}
	aj = I
	Z = 0
	ea = -2147483648
	eb = aZ
bG:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	ak = Fn10754(m, aj, eb, ea, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if Z == bf {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eg
	if ak == eg {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	ej = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bg = gv
bH:
	J = *(*int32)(unsafe.Add(a, uint32(bg)))
	if J == 0 {
		goto bI
	}
	gw = m.G5
	if J != gw {
		goto bJ
	}
bI:
	el = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if el != 0 {
		bg = el
		goto bH
	}
	bh = 0
	aK = bh
	K = bh
	L = bh
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eo + 1
bL:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aL = m.Env.PyObject_VectorcallMethod(m, gz, b+64, int32(-2147483647), ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = es
	if aL == es {
		goto bM
	}
	et = *(*int32)(unsafe.Add(a, uint32(al)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aK
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eu
	if aM == eu {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
L:
	if K == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[119])))
	aN = Fn10797(m, i, gB, 0)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	if aN != 0 {
		goto bN
	}
	c = 848
	goto a
bA:
	dY = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, G, p, dU)
	a = m.M
	if dY != 0 {
		i = dY
		goto ar
	}
	c = 848
	goto a
bz:
	gq = m.G4
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetObject(m, gr, dV)
	a = m.M
	c = 848
	goto a
bO:
	Fn10719(m, bj)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn10719(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	Fn10719(m, bl)
	a = m.M
	Fn11000(m, al, K, aK, L)
	a = m.M
	bq = m.Env.PyList_New(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	if bq != 0 {
		n = bq
		goto b
	}
	c = 850
	goto a
K:
	bo = 848
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		c = bo
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		c = bo
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = bo
	goto a
bB:
	gI = m.G4
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.Env.PyErr_SetObject(m, gJ, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto K
bC:
	aH = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, H, p, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	if aH == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	I = aH
	d5 = gt
	goto bE
bF:
	aI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d6 + 1
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d7 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	aj = aJ
	Z = aI
	ea = 1
	eb = b + 64
	goto bG
bJ:
	em = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < em {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = em + 1
bR:
	bi = *(*int32)(unsafe.Add(a, uint32(J)+4))
	en = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < en {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = en + 1
bS:
	gx = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aK = J
	K = bi
	L = gx
	goto bK
bN:
	eL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eL {
		n = aL
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eM
	if eM != 0 {
		n = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	n = aL
	goto b
bM:
	eD = m.G1
	Fn10762(m, eD+50722, 849, eD+3421)
	a = m.M
	Fn10964(m, al, b+80, b+92, b+84)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	aa = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if aa == 0 {
		goto O
	}
	q = Fn10797(m, i, aa, 0)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eE {
		goto ay
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto az
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	if q == eI {
		goto O
	}
	gC = m.G26
	if q == gC {
		goto aA
	}
	gD = m.G14
	if q == gD {
		goto aA
	}
	gE = m.G5
	if q != gE {
		goto bT
	}
aA:
	gF = m.G26
	bm = base.B2i32(q == gF)
bU:
	eJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	if bm < 0 {
		goto O
	}
	if bm != 0 {
		goto bO
	}
	gH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10786(m, gH, bj, bk, bl)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
O:
	Fn11000(m, al, K, aK, L)
	a = m.M
	c = 848
	goto a
bT:
	gG = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bm = gG
	goto bU
}
