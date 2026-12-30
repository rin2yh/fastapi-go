//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38"
	"unsafe"
)

func Fn451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var iw, e, ao, ix, b, iy, du, dv, iz, iA, dw, iB, K, ap, dx, cl int32
	var iC, iD, iE, cm, j, dy, dz, N, iF, aN, dA, dB, aO, iG, aP, dC int32
	var dD, aQ, iH, aR, dE, dF, dG, aS, iI, dH, O, k, l, iJ, bD, cn int32
	var iK, dI, dJ, dK, co, cp, bE, aq, ar, bF, dL, iL, dM, dN, dO, iM int32
	var dP, cq, dQ, cr, cs, dR, dS, dT, ct, n, dU, bG, iN, iO, iP, iQ int32
	var o, dV, dW, P, iR, aT, dX, dY, aU, iS, aV, dZ, d0, aW, iT, aX int32
	var d1, d2, d3, aY, iU, d4, Q, p, q, iV, bH, cu, iW, d5, d6, d7 int32
	var cv, cw, bI, as, at, bJ, d8, iX, d9, ea, eb, iY, ec, cx, ed, iZ int32
	var ee, ef, i0, eg, i1, eh, au, cy, i2, i3, ei, i4, ej, i5, ek, el int32
	var i6, em, en, i7, eo, cz, ep, eq, i8, i9, ja, er, es, et, bK, jb int32
	var jc, jd, je, ag, av, eu, jf, ev, cA, ew, ex, ah, aw, ey, ez, eA int32
	var eB, jg, eC, jh, ji, jj, r, eD, eE, R, jk, aZ, eF, eG, a0, jl int32
	var a1, eH, eI, a2, jm, a3, eJ, eK, eL, a4, jn, eM, S, s, t, jo int32
	var bL, cB, jp, eN, eO, eP, cC, cD, bM, ax, ay, bN, eQ, jq, eR, eS int32
	var eT, jr, eU, cE, eV, cF, ai, bO, az, js, eW, jt, bP, ju, jv, eX int32
	var jw, eY, bQ, jx, cG, jy, L, h, aj, cH, T, eZ, e0, d, jz, jA int32
	var aA, a5, e1, e2, e3, jB, e4, jC, jD, u, e5, e6, U, jE, a6, e7 int32
	var e8, a7, jF, a8, e9, fa, a9, jG, ba, fb, fc, fd, bb, jH, fe, V int32
	var v, w, jI, bR, cI, jJ, ff, fg, fh, cJ, cK, bS, aB, aC, bT, fi int32
	var jK, fj, fk, fl, jL, fm, cL, fn, cM, fo, fp, fq, jM, fr, fs, ft int32
	var fu, fv, jN, jO, jP, fw, fx, fy, ak, bU, W, jQ, jR, bV, jS, jT int32
	var fz, jU, jV, jW, fA, fB, fC, jX, jY, jZ, cN, j0, fD, cO, fE, fF int32
	var j1, j2, j3, fG, fH, fI, bc, j4, j5, fJ, fK, j6, j7, fL, j8, bW int32
	var fM, j9, ka, kb, fN, fO, fP, kc, kd, ke, kf, fQ, fR, fS, kg, fT int32
	var kh, ki, cP, kj, cQ, fU, kk, cR, fV, fW, kl, km, kn, fX, fY, fZ int32
	var f0, ko, f1, cS, f2, f3, kp, kq, kr, f4, f5, f6, ks, i, x, f7 int32
	var f8, cT, kt, ku, kv, kw, y, f9, ga, X, kx, bd, gb, gc, be, ky int32
	var bf, gd, ge, bg, kz, bh, gf, gg, gh, bi, kA, gi, Y, z, A, kB int32
	var bX, cU, kC, gj, gk, gl, cV, cW, bY, aD, aE, bZ, gm, kD, gn, gp int32
	var gq, kE, gr, cX, gs, kF, gt, cY, gu, kG, kH, aF, b0, kI, kJ, gv int32
	var kK, gw, kL, gx, gy, kM, gz, gA, kN, gB, cZ, gC, gD, kO, kP, kQ int32
	var gE, gF, gG, gH, c0, gI, kR, b1, gJ, kS, kT, kU, gK, gL, gM, kV int32
	var kW, bj, gN, gO, gP, c1, kX, kY, kZ, k0, B, gQ, gR, Z, k1, bk int32
	var gS, gT, bl, k2, bm, gU, gV, bn, k3, bo, gW, gX, gY, bp, k4, gZ int32
	var aa, C, D, k5, b2, c2, k6, g0, g1, g2, c3, c4, b3, aG, aH, b4 int32
	var g3, k7, g4, g5, g6, k8, g7, c5, g8, k9, c6, c7, la, al, g9, lb int32
	var c8, lc, ld, ha, le, hb, lf, c9, lg, lh, hc, li, hd, lj, lk, da int32
	var he, ll, b5, hf, lm, ln, lo, hg, hh, hi, lp, lq, b6, db, hj, lr int32
	var ls, lt, lu, E, hk, hl, ab, lv, bq, hm, hn, br, lw, bs, ho, hp int32
	var bt, lx, bu, hq, hr, hs, bv, ly, ht, ac, F, G, lz, b7, dc, lA int32
	var hu, hv, hw, dd, de, b8, aI, aJ, b9, hx, lB, hy, hz, df, lC, hA int32
	var dg, hB, lD, hC, dh, hD, hE, ca, hF, lE, lF, lG, lH, H, hG, hH int32
	var ad, lI, bw, hI, hJ, bx, lJ, by, hK, hL, bz, lK, bA, hM, hN, hO int32
	var bB, lL, hP, ae, I, J, lM, cb, di, lN, hQ, hR, hS, dj, dk, cc int32
	var aK, aL, cd, hT, lO, hU, hV, dl, lP, hW, dm, hX, lQ, hY, hZ, lR int32
	var h0, h1, h2, ce, h3, lS, af, lT, cf, am, cg, lU, lV, lW, lX, lY int32
	var ch, h4, lZ, l2, l3, h5, an, l4, h6, dn, l5, l6, l7, do, dp, l8 int32
	var l9, ma, h7, h8, h9, ia, mb, dq, mc, md, ib, me, c, f, mf, mg int32
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ic, ms, ci, id, mt int32
	var mu, mv, ie, ig, ih, mw, mx, my, mz, mA, mB, dr, mC, mD, cj, ii int32
	var mE, mF, mG, ij, ik, il, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, ds, im, m3, in int32
	var aM, io, m4, m5, dt, ip, bC, iq, m6, ck, ir, m7, m8, m9, is, it int32
	var iu, na, nb, nc, nd, ne, nf, g, ng, iv int32
	_ = l3
	iw = m.G0
	e = iw - 80
	m.G0 = e
	ao = l0 + 2756
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	b = ao + ix<<6
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	if iy == 0 {
		goto H
	}
	du = l0 + 4
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = dv
	iz = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l0+468))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l0+472))) = iA
	dw = l0 + 8
	iB = *(*int32)(unsafe.Add(a, uint32(dw)))
	K = dv
	ap = iB
as:
	if K == ap {
		goto at
	}
	dx = l0 + 476
	cl = *(*int32)(unsafe.Add(a, uint32(dx)))
	if uint32(cl) < 2147483647 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	ag = K
	av = ap
l:
	eu = b + 16
	jf = *(*int32)(unsafe.Add(a, uint32(eu)))
	if jf < 1 {
		dr = ag
		goto I
	}
	ev = l0 + 32
	cA = l0 + 4
	ew = l0 + 8
	ex = l0 + 476
	ah = ag
	aw = av
	ey = 0
J:
	if ah == aw {
		goto av
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ex)))
	if uint32(ez) < 2147483647 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = 29
	ai = ah
	bO = aw
	az = -1
y:
	js = int32(*(*int8)(unsafe.Add(a, uint32(b+12))))
	if az != js {
		goto ax
	}
	eW = ey + 1
	jt = *(*int32)(unsafe.Add(a, uint32(eu)))
	if jt <= eW {
		dr = ai
		goto I
	}
	ah = ai
	aw = bO
	ey = eW
	goto J
a:
	ng = *(*int32)(unsafe.Add(a, uint32(l0+2696)))
	if ng == 0 {
		iv = g
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	iv = 67
ay:
	m.G0 = e + 80
	return iv
az:
	ne = *(*int32)(unsafe.Add(a, _consts[1]))
	nf = Fn12625(m, ne)
	a = m.M
	Fn4723(m, nf, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	nc = *(*int32)(unsafe.Add(a, _consts[1]))
	nd = Fn12625(m, nc)
	a = m.M
	Fn4723(m, nd, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iq = 60
	m6 = *(*int32)(unsafe.Add(a, uint32(b+iq)))
	if m6 == 1 {
		goto aB
	}
	ck = iq
aC:
	ir = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	m7 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = m7
	switch ck + -60 {
	case 0, 3:
		goto aD
	case 1, 2:
		goto K
	default:
	}
	if ck != 3 {
		goto K
	}
aD:
	m8 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	it = m9
aE:
	iu = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = iu
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = it
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = bC
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = ir
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = iu
	if ir == 0 {
		goto L
	}
	if bC == 0 {
		goto L
	}
	na = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = na
	nb = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = nb
L:
	g = ck
	goto a
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c < 1 {
		bC = ds
		goto v
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if im == 255 {
		bC = ds
		goto v
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	in = l0 + 476
	aM = ds + -1
	io = c
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aM
	if uint32(aM) < uint32(m3) {
		goto aA
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if m4 != im {
		goto az
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(in)))
	dt = -1
	*(*int32)(unsafe.Add(a, uint32(in))) = m5 + dt
	ip = io + dt
	if ip != 0 {
		aM = aM + dt
		io = ip
		goto aG
	}
	bC = aM + 0
	goto v
aH:
	m1 = *(*int32)(unsafe.Add(a, _consts[1]))
	m2 = Fn12625(m, m1)
	a = m.M
	Fn4723(m, m2, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	mZ = *(*int32)(unsafe.Add(a, _consts[1]))
	m0 = Fn12625(m, mZ)
	a = m.M
	Fn4723(m, m0, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	mX = *(*int32)(unsafe.Add(a, _consts[1]))
	mY = Fn12625(m, mX)
	a = m.M
	Fn4723(m, mY, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	mV = *(*int32)(unsafe.Add(a, _consts[1]))
	mW = Fn12625(m, mV)
	a = m.M
	Fn4723(m, mW, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	mT = *(*int32)(unsafe.Add(a, _consts[1]))
	mU = Fn12625(m, mT)
	a = m.M
	Fn4723(m, mU, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	mR = *(*int32)(unsafe.Add(a, _consts[1]))
	mS = Fn12625(m, mR)
	a = m.M
	Fn4723(m, mS, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	mP = *(*int32)(unsafe.Add(a, _consts[1]))
	mQ = Fn12625(m, mP)
	a = m.M
	Fn4723(m, mQ, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	mN = *(*int32)(unsafe.Add(a, _consts[1]))
	mO = Fn12625(m, mN)
	a = m.M
	Fn4723(m, mO, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(cs))) = K
	jd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(K) < uint32(jd) {
		goto aN
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if je != dT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = cl
	ag = K
	av = ap
	goto l
H:
	jc = Fn452(m, l0, b, l1)
	a = m.M
	g = jc
	goto a
au:
	cs = l0 + 4
	dR = 1
	dS = K + dR
	*(*int32)(unsafe.Add(a, uint32(cs))) = dS
	*(*int32)(unsafe.Add(a, uint32(dx))) = cl + dR
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dT != 123 {
		goto aP
	}
	ct = ap
	n = dS
aQ:
	if n == ct {
		goto aR
	}
	dU = l0 + 476
	bG = *(*int32)(unsafe.Add(a, uint32(dU)))
	if uint32(bG) < 2147483647 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	au = n
w:
	cy = au + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = cy
	*(*int32)(unsafe.Add(a, uint32(b+44))) = au
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(cy) < uint32(i2) {
		goto aJ
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if i3 != 123 {
		goto aK
	}
	ei = l0 + 476
	i4 = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = i4 + -1
	ej = b + 8
	i5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = i5 + 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if ek < 3 {
		goto aT
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0+el<<6+2816)))
	if i6 == 1 {
		goto aU
	}
	em = 102
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = em
	en = e + 64
	i7 = m.G0
	eo = 16
	cz = i7 - eo
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = en
	ep = -1
	Fn485(m, l0, 16783441, ep, ep, en)
	a = m.M
	m.G0 = cz + eo
	eq = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i8
	switch int32(7) {
	case 0, 3:
		goto aW
	case 1, 2:
	default:
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = er
	es = er
aX:
	et = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = et
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = es
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = eq
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = eq
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = et
	g = 67
	goto a
aY:
	dO = 0
	iM = m.G0
	dP = 16
	cq = iM - dP
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = dO
	dQ = -1
	Fn485(m, l0, 16841349, dQ, dQ, dO)
	a = m.M
	m.G0 = cq + dP
	cr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = cr
	ag = cr
	av = cr
	goto l
at:
	iC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if iC != 10 {
		ag = K
		av = ap
		goto l
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	iE = m.T0[iD].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if iE == 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = cm
		ag = cm
		av = cm
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = j
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(dw)))
	N = dz - j
	if j&3 == dy {
		goto M
	}
	if N == 0 {
		goto M
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if iF != 0 {
		goto aZ
	}
	aq = j
	ar = N
m:
	bF = aq
	dL = ar
a0:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if iL != 0 {
		goto a1
	}
	dN = bF
a2:
	if dN == 0 {
		K = j
		ap = dz
		goto as
	}
	goto aY
z:
	dN = 0
	goto a2
c:
	if O == 0 {
		goto z
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if iJ == 0 {
		cp = k
		bE = l
		goto N
	}
	if uint32(l) < 4 {
		cp = k
		bE = l
		goto N
	}
	bD = k
	cn = l
a3:
	iK = *(*int32)(unsafe.Add(a, uint32(bD)))
	dI = iK ^ 0
	dJ = -2139062144
	if (16843008-dI|dI)&dJ != dJ {
		aq = bD
		ar = cn
		goto m
	}
	dK = bD + 4
	co = cn + -4
	if 3 < uint32(co) {
		bD = dK
		cn = co
		goto a3
	}
	cp = dK
	bE = co
N:
	if bE == 0 {
		goto z
	}
	aq = cp
	ar = bE
	goto m
M:
	O = base.B2i32(N != dy)
	k = j
	l = N
	goto c
aZ:
	aN = N + -1
	dA = 0
	dB = base.B2i32(aN != dA)
	aO = j + 1
	if aO&3 == dA {
		O = dB
		k = aO
		l = aN
		goto c
	}
	if aN == 0 {
		O = dB
		k = aO
		l = aN
		goto c
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if iG == 0 {
		aq = aO
		ar = aN
		goto m
	}
	aP = N + -2
	dC = 0
	dD = base.B2i32(aP != dC)
	aQ = j + 2
	if aQ&3 == dC {
		O = dD
		k = aQ
		l = aP
		goto c
	}
	if aP == 0 {
		O = dD
		k = aQ
		l = aP
		goto c
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if iH == 0 {
		aq = aQ
		ar = aP
		goto m
	}
	aR = N + -3
	dE = 0
	dF = base.B2i32(aR != dE)
	dG = 3
	aS = j + dG
	if aS&dG == dE {
		O = dF
		k = aS
		l = aR
		goto c
	}
	if aR == 0 {
		O = dF
		k = aS
		l = aR
		goto c
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if iI == 0 {
		aq = aS
		ar = aR
		goto m
	}
	dH = N + -4
	O = base.B2i32(dH != 0)
	k = j + 4
	l = dH
	goto c
a1:
	dM = dL + -1
	if dM != 0 {
		bF = bF + 1
		dL = dM
		goto a0
	}
	goto z
aT:
	*(*int32)(unsafe.Add(a, uint32(ao+el<<6))) = 0
	goto H
a4:
	bK = n + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bK
	if uint32(bK) < uint32(eg) {
		goto aL
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if jb != 123 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = bG + -1
	ag = bK
	av = ct
	goto l
aS:
	ee = l0 + 4
	ef = 1
	*(*int32)(unsafe.Add(a, uint32(ee))) = n + ef
	*(*int32)(unsafe.Add(a, uint32(dU))) = bG + ef
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(ee))) = n
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(n) < uint32(eg) {
		goto aH
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	eh = i0 & 255
	if i1 != eh {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = bG
	if eh == 123 {
		goto a4
	}
	au = n
	goto w
a5:
	eb = 0
	iY = m.G0
	ec = 16
	cx = iY - ec
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = eb
	ed = -1
	Fn485(m, l0, 16841349, ed, ed, eb)
	a = m.M
	m.G0 = cx + ec
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = iZ
	goto w
aR:
	iN = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if iN != 10 {
		au = n
		goto w
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	iP = m.T0[iO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if iP == 0 {
		iQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		au = iQ
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = o
	dV = 0
	dW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = dW - o
	if o&3 == dV {
		goto O
	}
	if P == 0 {
		goto O
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if iR != 0 {
		goto a6
	}
	as = o
	at = P
n:
	bJ = as
	d8 = at
a7:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if iX != 0 {
		goto a8
	}
	ea = bJ
a9:
	if ea == 0 {
		ct = dW
		n = o
		goto aQ
	}
	goto a5
A:
	ea = 0
	goto a9
d:
	if Q == 0 {
		goto A
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if iV == 0 {
		cw = p
		bI = q
		goto P
	}
	if uint32(q) < 4 {
		cw = p
		bI = q
		goto P
	}
	bH = p
	cu = q
ba:
	iW = *(*int32)(unsafe.Add(a, uint32(bH)))
	d5 = iW ^ 0
	d6 = -2139062144
	if (16843008-d5|d5)&d6 != d6 {
		as = bH
		at = cu
		goto n
	}
	d7 = bH + 4
	cv = cu + -4
	if 3 < uint32(cv) {
		bH = d7
		cu = cv
		goto ba
	}
	cw = d7
	bI = cv
P:
	if bI == 0 {
		goto A
	}
	as = cw
	at = bI
	goto n
O:
	Q = base.B2i32(P != dV)
	p = o
	q = P
	goto d
a6:
	aT = P + -1
	dX = 0
	dY = base.B2i32(aT != dX)
	aU = o + 1
	if aU&3 == dX {
		Q = dY
		p = aU
		q = aT
		goto d
	}
	if aT == 0 {
		Q = dY
		p = aU
		q = aT
		goto d
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if iS == 0 {
		as = aU
		at = aT
		goto n
	}
	aV = P + -2
	dZ = 0
	d0 = base.B2i32(aV != dZ)
	aW = o + 2
	if aW&3 == dZ {
		Q = d0
		p = aW
		q = aV
		goto d
	}
	if aV == 0 {
		Q = d0
		p = aW
		q = aV
		goto d
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if iT == 0 {
		as = aW
		at = aV
		goto n
	}
	aX = P + -3
	d1 = 0
	d2 = base.B2i32(aX != d1)
	d3 = 3
	aY = o + d3
	if aY&d3 == d1 {
		Q = d2
		p = aY
		q = aX
		goto d
	}
	if aX == 0 {
		Q = d2
		p = aY
		q = aX
		goto d
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if iU == 0 {
		as = aY
		at = aX
		goto n
	}
	d4 = P + -4
	Q = base.B2i32(d4 != 0)
	p = o + 4
	q = d4
	goto d
a8:
	d9 = d8 + -1
	if d9 != 0 {
		bJ = bJ + 1
		d8 = d9
		goto a7
	}
	goto A
aU:
	em = 116
	goto aV
aW:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	es = ja
	goto aX
bb:
	mL = *(*int32)(unsafe.Add(a, _consts[1]))
	mM = Fn12625(m, mL)
	a = m.M
	Fn4723(m, mM, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	mJ = *(*int32)(unsafe.Add(a, _consts[1]))
	mK = Fn12625(m, mJ)
	a = m.M
	Fn4723(m, mK, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = mC + -1
	mD = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if mD == 1 {
		goto bd
	}
	cj = 61
be:
	ii = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	mE = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = mE
	switch cj + -60 {
	case 0, 3:
		goto bf
	case 1, 2:
		goto Q
	default:
	}
	if cj != 3 {
		goto Q
	}
bf:
	mF = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	ik = mG
bg:
	il = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = il
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = ik
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = dr
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = ii
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = il
	if ii == 0 {
		goto R
	}
	if dr == 0 {
		goto R
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = mI
R:
	g = cj
	goto a
ax:
	if az == -1 {
		eY = ai
		goto bh
	}
	bP = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bP
	ju = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(bP) < uint32(ju) {
		goto bb
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if jv != az&255 {
		goto bc
	}
	eX = l0 + 476
	jw = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = jw + -1
	eY = bP
bh:
	bQ = l0 + 2708
	jx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(l0+2712))) = jx
	cG = b + 16
	jy = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jy == 0 {
		bC = eY
		goto v
	}
	L = l0 + 8
	h = l0 + 4
	aj = l0 + 32
	cH = l0 + 2748
	T = l0 + 476
	eZ = 0
	e0 = eZ
	d = eZ
bi:
	jz = *(*int32)(unsafe.Add(a, uint32(L)))
	jA = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = jA
	a5 = jz
bj:
	if aA == a5 {
		goto bk
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(e1) < 2147483647 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 29
	ak = aA
	bU = a5
	W = -1
bm:
	jQ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if jQ != 0 {
		goto bn
	}
	bV = 0
bo:
	if W == -1 {
		goto bp
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jS != 1 {
		goto S
	}
	if W != 10 {
		goto S
	}
bp:
	jT = *(*int32)(unsafe.Add(a, uint32(l0+2696)))
	if jT == 0 {
		goto bq
	}
	fz = 0
	jU = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = jU
	switch int32(7) {
	case 0, 3:
		goto br
	case 1, 2:
	default:
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = fA
	fB = fA
bs:
	fC = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = fC
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = fB
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = fz
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = fz
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = fC
	g = 67
	goto a
av:
	eC = -1
	jh = *(*int32)(unsafe.Add(a, uint32(ev)))
	if jh != 10 {
		ai = ah
		bO = aw
		az = eC
		goto y
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	jj = m.T0[ji].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if jj == 0 {
		goto bt
	}
	r = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = r
	eD = 0
	eE = *(*int32)(unsafe.Add(a, uint32(ew)))
	R = eE - r
	if r&3 == eD {
		goto T
	}
	if R == 0 {
		goto T
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if jk != 0 {
		goto bu
	}
	ax = r
	ay = R
o:
	bN = ax
	eQ = ay
bv:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if jq != 0 {
		goto bw
	}
	eS = bN
bx:
	if eS == 0 {
		ah = r
		aw = eE
		goto J
	}
	eT = 0
	jr = m.G0
	eU = 16
	cE = jr - eU
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = eT
	eV = -1
	Fn485(m, l0, 16841349, eV, eV, eT)
	a = m.M
	m.G0 = cE + eU
bt:
	cF = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cF
	ai = cF
	bO = cF
	az = eC
	goto y
aw:
	eA = 1
	eB = ah + eA
	*(*int32)(unsafe.Add(a, uint32(cA))) = eB
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + eA
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = eB
	bO = aw
	az = jg
	goto y
B:
	eS = 0
	goto bx
e:
	if S == 0 {
		goto B
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if jo == 0 {
		cD = s
		bM = t
		goto U
	}
	if uint32(t) < 4 {
		cD = s
		bM = t
		goto U
	}
	bL = s
	cB = t
by:
	jp = *(*int32)(unsafe.Add(a, uint32(bL)))
	eN = jp ^ 0
	eO = -2139062144
	if (16843008-eN|eN)&eO != eO {
		ax = bL
		ay = cB
		goto o
	}
	eP = bL + 4
	cC = cB + -4
	if 3 < uint32(cC) {
		bL = eP
		cB = cC
		goto by
	}
	cD = eP
	bM = cC
U:
	if bM == 0 {
		goto B
	}
	ax = cD
	ay = bM
	goto o
T:
	S = base.B2i32(R != eD)
	s = r
	t = R
	goto e
bu:
	aZ = R + -1
	eF = 0
	eG = base.B2i32(aZ != eF)
	a0 = r + 1
	if a0&3 == eF {
		S = eG
		s = a0
		t = aZ
		goto e
	}
	if aZ == 0 {
		S = eG
		s = a0
		t = aZ
		goto e
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if jl == 0 {
		ax = a0
		ay = aZ
		goto o
	}
	a1 = R + -2
	eH = 0
	eI = base.B2i32(a1 != eH)
	a2 = r + 2
	if a2&3 == eH {
		S = eI
		s = a2
		t = a1
		goto e
	}
	if a1 == 0 {
		S = eI
		s = a2
		t = a1
		goto e
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if jm == 0 {
		ax = a2
		ay = a1
		goto o
	}
	a3 = R + -3
	eJ = 0
	eK = base.B2i32(a3 != eJ)
	eL = 3
	a4 = r + eL
	if a4&eL == eJ {
		S = eK
		s = a4
		t = a3
		goto e
	}
	if a3 == 0 {
		S = eK
		s = a4
		t = a3
		goto e
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if jn == 0 {
		ax = a4
		ay = a3
		goto o
	}
	eM = R + -4
	S = base.B2i32(eM != 0)
	s = r + 4
	t = eM
	goto e
bw:
	eR = eQ + -1
	if eR != 0 {
		bN = bN + 1
		eQ = eR
		goto bv
	}
	goto B
bz:
	mA = *(*int32)(unsafe.Add(a, _consts[1]))
	mB = Fn12625(m, mA)
	a = m.M
	Fn4723(m, mB, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	my = *(*int32)(unsafe.Add(a, _consts[1]))
	mz = Fn12625(m, my)
	a = m.M
	Fn4723(m, mz, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	ic = 60
	ms = *(*int32)(unsafe.Add(a, uint32(b+ic)))
	if ms == 1 {
		goto bC
	}
	ci = ic
bD:
	id = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	mt = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = mt
	switch ci + -60 {
	case 0, 3:
		goto bE
	case 1, 2:
		goto V
	default:
	}
	if ci != 3 {
		goto V
	}
bE:
	mu = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	ig = mv
bF:
	ih = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = ih
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = ig
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = ak
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = id
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = ih
	if id == 0 {
		goto W
	}
	if ak == 0 {
		goto W
	}
	mw = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = mx
W:
	g = ci
	goto a
bG:
	mq = *(*int32)(unsafe.Add(a, _consts[1]))
	mr = Fn12625(m, mq)
	a = m.M
	Fn4723(m, mr, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	mo = *(*int32)(unsafe.Add(a, _consts[1]))
	mp = Fn12625(m, mo)
	a = m.M
	Fn4723(m, mp, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	mm = *(*int32)(unsafe.Add(a, _consts[1]))
	mn = Fn12625(m, mm)
	a = m.M
	Fn4723(m, mn, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	mk = *(*int32)(unsafe.Add(a, _consts[1]))
	ml = Fn12625(m, mk)
	a = m.M
	Fn4723(m, ml, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	mi = *(*int32)(unsafe.Add(a, _consts[1]))
	mj = Fn12625(m, mi)
	a = m.M
	Fn4723(m, mj, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	mg = *(*int32)(unsafe.Add(a, _consts[1]))
	mh = Fn12625(m, mg)
	a = m.M
	Fn4723(m, mh, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	switch ft + -17 {
	case 0, 5:
		goto bM
	default:
		ak = fr
		bU = fs
		W = fu
		goto bm
	}
Y:
	jM = *(*int32)(unsafe.Add(a, uint32(aj)))
	fr = fo
	fs = fp
	ft = jM
	fu = fq
	goto X
Z:
	cM = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	fo = cM
	fp = cM
	fq = -1
	goto Y
bN:
	fl = 0
	jL = m.G0
	fm = 16
	cL = jL - fm
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = fl
	fn = -1
	Fn485(m, l0, 16841349, fn, fn, fl)
	a = m.M
	m.G0 = cL + fm
	goto Z
bk:
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if e4 == 10 {
		goto bO
	}
	fr = aA
	fs = a5
	ft = e4
	fu = -1
	goto X
bl:
	e2 = 1
	e3 = aA + e2
	*(*int32)(unsafe.Add(a, uint32(h))) = e3
	*(*int32)(unsafe.Add(a, uint32(T))) = e1 + e2
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	fo = e3
	fp = a5
	fq = jB
	goto Y
bO:
	jC = *(*int32)(unsafe.Add(a, uint32(cH)))
	jD = m.T0[jC].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if jD == 0 {
		goto Z
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(L)))
	U = e6 - u
	if u&3 == e5 {
		goto aa
	}
	if U == 0 {
		goto aa
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if jE != 0 {
		goto bP
	}
	aB = u
	aC = U
p:
	bT = aB
	fi = aC
bQ:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if jK != 0 {
		goto bR
	}
	fk = bT
bS:
	if fk == 0 {
		aA = u
		a5 = e6
		goto bj
	}
	goto bN
C:
	fk = 0
	goto bS
f:
	if V == 0 {
		goto C
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if jI == 0 {
		cK = v
		bS = w
		goto ab
	}
	if uint32(w) < 4 {
		cK = v
		bS = w
		goto ab
	}
	bR = v
	cI = w
bT:
	jJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	ff = jJ ^ 0
	fg = -2139062144
	if (16843008-ff|ff)&fg != fg {
		aB = bR
		aC = cI
		goto p
	}
	fh = bR + 4
	cJ = cI + -4
	if 3 < uint32(cJ) {
		bR = fh
		cI = cJ
		goto bT
	}
	cK = fh
	bS = cJ
ab:
	if bS == 0 {
		goto C
	}
	aB = cK
	aC = bS
	goto p
aa:
	V = base.B2i32(U != e5)
	v = u
	w = U
	goto f
bP:
	a6 = U + -1
	e7 = 0
	e8 = base.B2i32(a6 != e7)
	a7 = u + 1
	if a7&3 == e7 {
		V = e8
		v = a7
		w = a6
		goto f
	}
	if a6 == 0 {
		V = e8
		v = a7
		w = a6
		goto f
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if jF == 0 {
		aB = a7
		aC = a6
		goto p
	}
	a8 = U + -2
	e9 = 0
	fa = base.B2i32(a8 != e9)
	a9 = u + 2
	if a9&3 == e9 {
		V = fa
		v = a9
		w = a8
		goto f
	}
	if a8 == 0 {
		V = fa
		v = a9
		w = a8
		goto f
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if jG == 0 {
		aB = a9
		aC = a8
		goto p
	}
	ba = U + -3
	fb = 0
	fc = base.B2i32(ba != fb)
	fd = 3
	bb = u + fd
	if bb&fd == fb {
		V = fc
		v = bb
		w = ba
		goto f
	}
	if ba == 0 {
		V = fc
		v = bb
		w = ba
		goto f
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if jH == 0 {
		aB = bb
		aC = ba
		goto p
	}
	fe = U + -4
	V = base.B2i32(fe != 0)
	v = u + 4
	w = fe
	goto f
bR:
	fj = fi + -1
	if fj != 0 {
		bT = bT + 1
		fi = fj
		goto bQ
	}
	goto C
bM:
	fv = 0
	jN = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = jN
	switch int32(7) {
	case 0, 3:
		goto bU
	case 1, 2:
	default:
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = fw
	fx = fw
bV:
	fy = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = fy
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = fx
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = fv
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = fv
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = fy
	g = 67
	goto a
bU:
	jO = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	fx = jP
	goto bV
bn:
	jR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bV = base.B2i32(-1 < jR)
	goto bo
S:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(b+12))))
	if W != ks {
		goto bW
	}
	c = e0 + 1
	f = d
b:
	mf = *(*int32)(unsafe.Add(a, uint32(cG)))
	if c == mf {
		goto aF
	}
	e0 = c
	d = f
	goto bi
bq:
	if base.B2i32(W == -1)|(bV^1) != 0 {
		goto bX
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if jX != 1 {
		goto bY
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	jZ = *(*int32)(unsafe.Add(a, uint32(l0+jY<<6+2816)))
	if jZ == 1 {
		goto bZ
	}
	cN = 102
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	j0 = m.G0
	fD = 16
	cO = j0 - fD
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = e
	fE = -1
	Fn485(m, l0, 16839120, fE, fE, e)
	a = m.M
	m.G0 = cO + fD
	fF = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j1
	switch int32(7) {
	case 0, 3:
		goto b1
	case 1, 2:
	default:
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = fG
	fH = fG
b2:
	fI = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = fI
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = fH
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = fF
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = fF
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = fI
	g = 67
	goto a
br:
	jV = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	fB = jW
	goto bs
bX:
	ke = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(b+24)))
	fQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = kf + fQ
	fR = l0 + 464
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	fT = ao + kg<<6
	kh = *(*int32)(unsafe.Add(a, uint32(fT+32)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(fT+60)))
	if ki == fQ {
		goto b3
	}
	cP = 102
b4:
	kj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if kj != 3 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fS
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cP
	cQ = 16
	fU = e + cQ
	kk = m.G0
	cR = kk - cQ
	m.G0 = cR
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = fU
	fV = -1
	Fn485(m, l0, 17035940, fV, fV, fU)
	a = m.M
	m.G0 = cR + cQ
	if W != -1 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 23
b6:
	fW = 0
	kl = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = kl
	switch int32(7) {
	case 0, 3:
		goto b7
	case 1, 2:
	default:
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = fX
	fY = fX
b8:
	fZ = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = fZ
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = fY
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = fW
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = fW
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = fZ
	g = 67
	goto a
bY:
	bc = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bc
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(bc) < uint32(j4) {
		goto bL
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if j5 != 10 {
		goto bK
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b+56))) = fJ
	fK = l0 + 476
	j6 = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = j6 + -1
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(ao+j7<<6))) = fJ
	fL = 60
	j8 = *(*int32)(unsafe.Add(a, uint32(b+fL)))
	if j8 == 1 {
		goto b9
	}
	bW = fL
ca:
	fM = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j9 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j9
	switch bW + -60 {
	case 0, 3:
		goto cb
	case 1, 2:
		goto ac
	default:
	}
	if bW != 3 {
		goto ac
	}
cb:
	ka = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	fO = kb
cc:
	fP = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = fP
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = fO
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = bc
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = fM
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = fP
	if fM == 0 {
		goto ad
	}
	if bc == 0 {
		goto ad
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = kd
ad:
	g = bW
	goto a
bZ:
	cN = 116
	goto b0
b1:
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	fH = j3
	goto b2
b9:
	bW = 63
	goto ca
ac:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = fN
	fO = fN
	goto cc
b3:
	cP = 116
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = fS
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cP
	f0 = e + 32
	ko = m.G0
	f1 = 16
	cS = ko - f1
	m.G0 = cS
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = f0
	f2 = -1
	Fn485(m, l0, 17036007, f2, f2, f0)
	a = m.M
	m.G0 = cS + f1
	f3 = 0
	kp = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = kp
	switch int32(7) {
	case 0, 3:
		goto cd
	case 1, 2:
	default:
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = f4
	f5 = f4
ce:
	f6 = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = f6
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = f5
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = f3
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = f3
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = f6
	g = 67
	goto a
b7:
	km = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = km
	kn = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	fY = kn
	goto b8
cd:
	kq = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	f5 = kr
	goto ce
bW:
	i = 0
	if W == 92 {
		goto cf
	}
	switch W + -123 {
	case 0:
		goto cg
	default:
		c = i
		f = d
		goto b
	case 2:
		goto ch
	}
cf:
	b6 = ak
	db = bU
ci:
	if b6 == db {
		goto cj
	}
	hj = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(hj) < 2147483647 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 29
	c = i
	f = d
	goto b
ch:
	if d != 0 {
		goto bB
	}
	bj = ak
	gN = bU
cl:
	if bj == gN {
		goto cm
	}
	gO = l0 + 476
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	if uint32(gP) < 2147483647 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	al = -1
q:
	if al == -1 {
		goto co
	}
	g9 = l0 + 4
	lb = *(*int32)(unsafe.Add(a, uint32(g9)))
	c8 = lb + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = c8
	lc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c8) < uint32(lc) {
		goto cp
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if ld != al&255 {
		goto cq
	}
	ha = l0 + 476
	le = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = le + -1
co:
	hb = l0 + 4
	lf = *(*int32)(unsafe.Add(a, uint32(hb)))
	c9 = lf + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = c9
	lg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c9) < uint32(lg) {
		goto cr
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if lh != 125 {
		goto cs
	}
	hc = l0 + 476
	li = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = li + -1
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b+56))) = hd
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(ao+lj<<6))) = hd
	lk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	da = lk
ct:
	he = 60
	ll = *(*int32)(unsafe.Add(a, uint32(b+he)))
	if ll == 1 {
		goto cu
	}
	b5 = he
cv:
	hf = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	lm = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = lm
	switch b5 + -60 {
	case 0, 3:
		goto cw
	case 1, 2:
		goto ae
	default:
	}
	if b5 != 3 {
		goto ae
	}
cw:
	ln = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	hh = lo
cx:
	hi = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = hi
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = hh
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = da
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = hf
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = hi
	if hf == 0 {
		goto af
	}
	if da == 0 {
		goto af
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = lq
af:
	g = b5
	goto a
cg:
	x = ak
	f7 = bU
cy:
	if x == f7 {
		goto cz
	}
	f8 = l0 + 476
	cT = *(*int32)(unsafe.Add(a, uint32(f8)))
	if uint32(cT) < 2147483647 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	aF = x
x:
	b0 = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aF
	kI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b0) < uint32(kI) {
		goto bH
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if kJ != 123 {
		goto bG
	}
	gv = l0 + 476
	kK = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = kK + -1
	gw = b + 8
	kL = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = kL + 1
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if gx < 3 {
		goto cB
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0+gy<<6+2816)))
	if kM == 1 {
		goto cC
	}
	gz = 102
cD:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gz
	gA = e + 48
	kN = m.G0
	gB = 16
	cZ = kN - gB
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = gA
	gC = -1
	Fn485(m, l0, 16783441, gC, gC, gA)
	a = m.M
	m.G0 = cZ + gB
	gD = 0
	kO = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = kO
	switch int32(7) {
	case 0, 3:
		goto cE
	case 1, 2:
	default:
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = gE
	gF = gE
cF:
	gG = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = gG
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = gF
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = gD
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = gD
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = gG
	g = 67
	goto a
ag:
	gI = 60
	kR = *(*int32)(unsafe.Add(a, uint32(b+gI)))
	if kR == 1 {
		goto cG
	}
	b1 = gI
cH:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kS = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = kS
	switch b1 + -60 {
	case 0, 3:
		goto cI
	case 1, 2:
		goto ah
	default:
	}
	if b1 != 3 {
		goto ah
	}
cI:
	kT = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	gL = kU
cJ:
	gM = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = gM
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = gL
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = c0
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = gJ
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = gM
	if gJ == 0 {
		goto ai
	}
	if c0 == 0 {
		goto ai
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = kW
ai:
	g = b1
	goto a
cA:
	gt = l0 + 4
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(gt))) = x + cY
	*(*int32)(unsafe.Add(a, uint32(f8))) = cT + cY
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if (base.B2i32(gu != 123)|bV)&cY != 0 {
		goto cK
	}
	c0 = x
	goto ag
cL:
	gq = 0
	kE = m.G0
	gr = 16
	cX = kE - gr
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = gq
	gs = -1
	Fn485(m, l0, 16841349, gs, gs, gq)
	a = m.M
	m.G0 = cX + gr
	kF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = kF
	goto x
cz:
	kt = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if kt != 10 {
		aF = x
		goto x
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	kv = m.T0[ku].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if kv == 0 {
		kw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		aF = kw
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = y
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = ga - y
	if y&3 == f9 {
		goto aj
	}
	if X == 0 {
		goto aj
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if kx != 0 {
		goto cM
	}
	aD = y
	aE = X
r:
	bZ = aD
	gm = aE
cN:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if kD != 0 {
		goto cO
	}
	gp = bZ
cP:
	if gp == 0 {
		x = y
		f7 = ga
		goto cy
	}
	goto cL
D:
	gp = 0
	goto cP
g:
	if Y == 0 {
		goto D
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if kB == 0 {
		cW = z
		bY = A
		goto ak
	}
	if uint32(A) < 4 {
		cW = z
		bY = A
		goto ak
	}
	bX = z
	cU = A
cQ:
	kC = *(*int32)(unsafe.Add(a, uint32(bX)))
	gj = kC ^ 0
	gk = -2139062144
	if (16843008-gj|gj)&gk != gk {
		aD = bX
		aE = cU
		goto r
	}
	gl = bX + 4
	cV = cU + -4
	if 3 < uint32(cV) {
		bX = gl
		cU = cV
		goto cQ
	}
	cW = gl
	bY = cV
ak:
	if bY == 0 {
		goto D
	}
	aD = cW
	aE = bY
	goto r
aj:
	Y = base.B2i32(X != f9)
	z = y
	A = X
	goto g
cM:
	bd = X + -1
	gb = 0
	gc = base.B2i32(bd != gb)
	be = y + 1
	if be&3 == gb {
		Y = gc
		z = be
		A = bd
		goto g
	}
	if bd == 0 {
		Y = gc
		z = be
		A = bd
		goto g
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ky == 0 {
		aD = be
		aE = bd
		goto r
	}
	bf = X + -2
	gd = 0
	ge = base.B2i32(bf != gd)
	bg = y + 2
	if bg&3 == gd {
		Y = ge
		z = bg
		A = bf
		goto g
	}
	if bf == 0 {
		Y = ge
		z = bg
		A = bf
		goto g
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if kz == 0 {
		aD = bg
		aE = bf
		goto r
	}
	bh = X + -3
	gf = 0
	gg = base.B2i32(bh != gf)
	gh = 3
	bi = y + gh
	if bi&gh == gf {
		Y = gg
		z = bi
		A = bh
		goto g
	}
	if bh == 0 {
		Y = gg
		z = bi
		A = bh
		goto g
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if kA == 0 {
		aD = bi
		aE = bh
		goto r
	}
	gi = X + -4
	Y = base.B2i32(gi != 0)
	z = y + 4
	A = gi
	goto g
cO:
	gn = gm + -1
	if gn != 0 {
		bZ = bZ + 1
		gm = gn
		goto cN
	}
	goto D
cK:
	*(*int32)(unsafe.Add(a, uint32(gt))) = x
	kG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(x) < uint32(kG) {
		goto bJ
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if kH != gu {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = cT
	aF = x
	goto x
cB:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b+56))) = gH
	*(*int32)(unsafe.Add(a, uint32(ao+gy<<6))) = gH
	c0 = b0
	goto ag
cC:
	gz = 116
	goto cD
cE:
	kP = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	gF = kQ
	goto cF
cG:
	b1 = 63
	goto cH
ah:
	gK = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = gK
	gL = gK
	goto cJ
cn:
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bj + c6
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP + c6
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if (base.B2i32(c7 != 125)|bV)&c6 != 0 {
		al = c7
		goto q
	}
	la = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if la == 0 {
		da = bj
		goto ct
	}
	al = c7
	goto q
cR:
	g6 = 0
	k8 = m.G0
	g7 = 16
	c5 = k8 - g7
	m.G0 = c5
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = g6
	g8 = -1
	Fn485(m, l0, 16841349, g8, g8, g6)
	a = m.M
	m.G0 = c5 + g7
	k9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = k9
	al = c1
	goto q
cm:
	c1 = -1
	kX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if kX != 10 {
		al = c1
		goto q
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	kZ = m.T0[kY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if kZ == 0 {
		k0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = k0
		al = c1
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = B
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = gR - B
	if B&3 == gQ {
		goto al
	}
	if Z == 0 {
		goto al
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if k1 != 0 {
		goto cS
	}
	aG = B
	aH = Z
s:
	b4 = aG
	g3 = aH
cT:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if k7 != 0 {
		goto cU
	}
	g5 = b4
cV:
	if g5 == 0 {
		bj = B
		gN = gR
		goto cl
	}
	goto cR
E:
	g5 = 0
	goto cV
h:
	if aa == 0 {
		goto E
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if k5 == 0 {
		c4 = C
		b3 = D
		goto am
	}
	if uint32(D) < 4 {
		c4 = C
		b3 = D
		goto am
	}
	b2 = C
	c2 = D
cW:
	k6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g0 = k6 ^ 0
	g1 = -2139062144
	if (16843008-g0|g0)&g1 != g1 {
		aG = b2
		aH = c2
		goto s
	}
	g2 = b2 + 4
	c3 = c2 + -4
	if 3 < uint32(c3) {
		b2 = g2
		c2 = c3
		goto cW
	}
	c4 = g2
	b3 = c3
am:
	if b3 == 0 {
		goto E
	}
	aG = c4
	aH = b3
	goto s
al:
	aa = base.B2i32(Z != gQ)
	C = B
	D = Z
	goto h
cS:
	bk = Z + -1
	gS = 0
	gT = base.B2i32(bk != gS)
	bl = B + 1
	if bl&3 == gS {
		aa = gT
		C = bl
		D = bk
		goto h
	}
	if bk == 0 {
		aa = gT
		C = bl
		D = bk
		goto h
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if k2 == 0 {
		aG = bl
		aH = bk
		goto s
	}
	bm = Z + -2
	gU = 0
	gV = base.B2i32(bm != gU)
	bn = B + 2
	if bn&3 == gU {
		aa = gV
		C = bn
		D = bm
		goto h
	}
	if bm == 0 {
		aa = gV
		C = bn
		D = bm
		goto h
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if k3 == 0 {
		aG = bn
		aH = bm
		goto s
	}
	bo = Z + -3
	gW = 0
	gX = base.B2i32(bo != gW)
	gY = 3
	bp = B + gY
	if bp&gY == gW {
		aa = gX
		C = bp
		D = bo
		goto h
	}
	if bo == 0 {
		aa = gX
		C = bp
		D = bo
		goto h
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if k4 == 0 {
		aG = bp
		aH = bo
		goto s
	}
	gZ = Z + -4
	aa = base.B2i32(gZ != 0)
	C = B + 4
	D = gZ
	goto h
cU:
	g4 = g3 + -1
	if g4 != 0 {
		b4 = b4 + 1
		g3 = g4
		goto cT
	}
	goto E
cq:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	b5 = 63
	goto cv
ae:
	hg = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = hg
	hh = hg
	goto cx
ck:
	hC = 1
	dh = b6 + hC
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	*(*int32)(unsafe.Add(a, uint32(T))) = hj + hC
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if hD == 13 {
		goto cX
	}
	h0 = hD
	h1 = dh
cY:
	h2 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ce = h0 & 255
	h3 = ce + -123
	switch h3 {
	case 0, 2:
		goto cZ
	default:
	}
	if ce != 78 {
		c = i
		f = d
		goto b
	}
	if h2 != 0 {
		c = i
		f = d
		goto b
	}
	do = Fn454(m, l0)
	a = m.M
	if do != 123 {
		goto c0
	}
	c = i
	f = 1
	goto b
c1:
	df = 0
	lC = m.G0
	hA = 16
	dg = lC - hA
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = df
	hB = -1
	Fn485(m, l0, 16841349, hB, hB, df)
	a = m.M
	m.G0 = dg + hA
	lD = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(h))) = lD
	c = df
	f = d
	goto b
cj:
	lr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if lr != 10 {
		c = i
		f = d
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cH)))
	lt = m.T0[ls].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if lt == 0 {
		lu = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(h))) = lu
		c = i
		f = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = E
	hk = 0
	hl = *(*int32)(unsafe.Add(a, uint32(L)))
	ab = hl - E
	if E&3 == hk {
		goto an
	}
	if ab == 0 {
		goto an
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if lv != 0 {
		goto c2
	}
	aI = E
	aJ = ab
t:
	b9 = aI
	hx = aJ
c3:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if lB != 0 {
		goto c4
	}
	hz = b9
c5:
	if hz == 0 {
		b6 = E
		db = hl
		goto ci
	}
	goto c1
F:
	hz = 0
	goto c5
i:
	if ac == 0 {
		goto F
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if lz == 0 {
		de = F
		b8 = G
		goto ao
	}
	if uint32(G) < 4 {
		de = F
		b8 = G
		goto ao
	}
	b7 = F
	dc = G
c6:
	lA = *(*int32)(unsafe.Add(a, uint32(b7)))
	hu = lA ^ 0
	hv = -2139062144
	if (16843008-hu|hu)&hv != hv {
		aI = b7
		aJ = dc
		goto t
	}
	hw = b7 + 4
	dd = dc + -4
	if 3 < uint32(dd) {
		b7 = hw
		dc = dd
		goto c6
	}
	de = hw
	b8 = dd
ao:
	if b8 == 0 {
		goto F
	}
	aI = de
	aJ = b8
	goto t
an:
	ac = base.B2i32(ab != hk)
	F = E
	G = ab
	goto i
c2:
	bq = ab + -1
	hm = 0
	hn = base.B2i32(bq != hm)
	br = E + 1
	if br&3 == hm {
		ac = hn
		F = br
		G = bq
		goto i
	}
	if bq == 0 {
		ac = hn
		F = br
		G = bq
		goto i
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if lw == 0 {
		aI = br
		aJ = bq
		goto t
	}
	bs = ab + -2
	ho = 0
	hp = base.B2i32(bs != ho)
	bt = E + 2
	if bt&3 == ho {
		ac = hp
		F = bt
		G = bs
		goto i
	}
	if bs == 0 {
		ac = hp
		F = bt
		G = bs
		goto i
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if lx == 0 {
		aI = bt
		aJ = bs
		goto t
	}
	bu = ab + -3
	hq = 0
	hr = base.B2i32(bu != hq)
	hs = 3
	bv = E + hs
	if bv&hs == hq {
		ac = hr
		F = bv
		G = bu
		goto i
	}
	if bu == 0 {
		ac = hr
		F = bv
		G = bu
		goto i
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if ly == 0 {
		aI = bv
		aJ = bu
		goto t
	}
	ht = ab + -4
	ac = base.B2i32(ht != 0)
	F = E + 4
	G = ht
	goto i
c4:
	hy = hx + -1
	if hy != 0 {
		b9 = b9 + 1
		hx = hy
		goto c3
	}
	goto F
cX:
	hE = db
	ca = dh
c7:
	if ca == hE {
		goto c8
	}
	hF = *(*int32)(unsafe.Add(a, uint32(T)))
	if !(uint32(hF) < 2147483647) {
		*(*int32)(unsafe.Add(a, uint32(aj))) = 29
		c = i
		f = d
		goto b
	}
	hY = 1
	hZ = ca + hY
	*(*int32)(unsafe.Add(a, uint32(h))) = hZ
	*(*int32)(unsafe.Add(a, uint32(T))) = hF + hY
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	h0 = lR
	h1 = hZ
	goto cY
c9:
	dl = 0
	lP = m.G0
	hW = 16
	dm = lP - hW
	m.G0 = dm
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = dl
	hX = -1
	Fn485(m, l0, 16841349, hX, hX, dl)
	a = m.M
	m.G0 = dm + hW
	lQ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(h))) = lQ
	c = dl
	f = d
	goto b
c8:
	lE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if lE != 10 {
		c = i
		f = d
		goto b
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cH)))
	lG = m.T0[lF].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if lG == 0 {
		lH = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(h))) = lH
		c = i
		f = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = H
	hG = 0
	hH = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = hH - H
	if H&3 == hG {
		goto ap
	}
	if ad == 0 {
		goto ap
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if lI != 0 {
		goto da
	}
	aK = H
	aL = ad
u:
	cd = aK
	hT = aL
db:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if lO != 0 {
		goto dc
	}
	hV = cd
dd:
	if hV == 0 {
		hE = hH
		ca = H
		goto c7
	}
	goto c9
G:
	hV = 0
	goto dd
j:
	if ae == 0 {
		goto G
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if lM == 0 {
		dk = I
		cc = J
		goto aq
	}
	if uint32(J) < 4 {
		dk = I
		cc = J
		goto aq
	}
	cb = I
	di = J
de:
	lN = *(*int32)(unsafe.Add(a, uint32(cb)))
	hQ = lN ^ 0
	hR = -2139062144
	if (16843008-hQ|hQ)&hR != hR {
		aK = cb
		aL = di
		goto u
	}
	hS = cb + 4
	dj = di + -4
	if 3 < uint32(dj) {
		cb = hS
		di = dj
		goto de
	}
	dk = hS
	cc = dj
aq:
	if cc == 0 {
		goto G
	}
	aK = dk
	aL = cc
	goto u
ap:
	ae = base.B2i32(ad != hG)
	I = H
	J = ad
	goto j
da:
	bw = ad + -1
	hI = 0
	hJ = base.B2i32(bw != hI)
	bx = H + 1
	if bx&3 == hI {
		ae = hJ
		I = bx
		J = bw
		goto j
	}
	if bw == 0 {
		ae = hJ
		I = bx
		J = bw
		goto j
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if lJ == 0 {
		aK = bx
		aL = bw
		goto u
	}
	by = ad + -2
	hK = 0
	hL = base.B2i32(by != hK)
	bz = H + 2
	if bz&3 == hK {
		ae = hL
		I = bz
		J = by
		goto j
	}
	if by == 0 {
		ae = hL
		I = bz
		J = by
		goto j
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if lK == 0 {
		aK = bz
		aL = by
		goto u
	}
	bA = ad + -3
	hM = 0
	hN = base.B2i32(bA != hM)
	hO = 3
	bB = H + hO
	if bB&hO == hM {
		ae = hN
		I = bB
		J = bA
		goto j
	}
	if bA == 0 {
		ae = hN
		I = bB
		J = bA
		goto j
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if lL == 0 {
		aK = bB
		aL = bA
		goto u
	}
	hP = ad + -4
	ae = base.B2i32(hP != 0)
	I = H + 4
	J = hP
	goto j
dc:
	hU = hT + -1
	if hU != 0 {
		cd = cd + 1
		hT = hU
		goto db
	}
	goto G
c0:
	if do == -1 {
		goto df
	}
	ia = l0 + 4
	mb = *(*int32)(unsafe.Add(a, uint32(ia)))
	dq = mb + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = dq
	mc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(dq) < uint32(mc) {
		goto dg
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if md != do&255 {
		goto dh
	}
	ib = l0 + 476
	me = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = me + -1
df:
	c = i
	f = d
	goto b
di:
	dp = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l8
	switch int32(7) {
	case 0, 3:
		goto dj
	case 1, 2:
	default:
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = h7
	h8 = h7
dk:
	h9 = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = h9
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = h8
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = dp
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = dp
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = h9
	switch h3 {
	case 0, 2:
		g = 67
		goto a
	default:
		c = dp
		f = d
		goto b
	}
cZ:
	if h2 != 0 {
		h6 = h1
		goto dl
	}
	lS = m.G0
	af = lS - 32
	m.G0 = af
	lT = *(*int32)(unsafe.Add(a, uint32(l0+2752)))
	if lT != 0 {
		goto dm
	}
	an = 0
k:
	m.G0 = af + 32
	if an != 0 {
		goto di
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(h)))
	h6 = l4
dl:
	dn = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dn
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(dn) < uint32(l5) {
		goto bA
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if l6 != ce {
		goto bz
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = l7 + -1
	c = i
	f = d
	goto b
dm:
	cf = base.I32_extend8_s(ce)
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cf
	am = Fn3070(m, 17009029, af+16)
	a = m.M
	if am == 0 {
		an = -1
		goto k
	}
	cg = 0
	lU = *(*int32)(unsafe.Add(a, _consts[2]))
	lV = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	lW = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	lX = *(*int32)(unsafe.Add(a, uint32(l0+2288)))
	lY = Fn3419(m, lU, am, lV, lW, lX, cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(am)))
	if -1 < lY {
		goto dn
	}
	if 1073741823 < ch {
		goto ar
	}
	h4 = ch + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h4
	if h4 != 0 {
		goto ar
	}
	Fn2144(m, am)
	a = m.M
ar:
	lZ = *(*int32)(unsafe.Add(a, _consts[2]))
	l2 = Fn4122(m, lZ)
	a = m.M
	if l2 != 0 {
		goto do
	}
	an = -1
	goto k
dn:
	if 1073741823 < ch {
		an = cg
		goto k
	}
	h5 = ch + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h5
	if h5 != 0 {
		an = cg
		goto k
	}
	Fn2144(m, am)
	a = m.M
	an = cg
	goto k
do:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(af))) = cf
	l3 = Fn484(m, l0, 17009163, af)
	a = m.M
	an = 67
	goto k
dj:
	l9 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	h8 = ma
	goto dk
dh:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	ci = 63
	goto bD
V:
	ie = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = ie
	ig = ie
	goto bF
bd:
	cj = 64
	goto be
Q:
	ij = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = ij
	ik = ij
	goto bg
aB:
	ck = 63
	goto aC
K:
	is = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = is
	it = is
	goto aE
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, eH, d, aa, cp, n, cq, f, bg, cr, eI, eJ, bh, ab, cs, ar int32
	var as, ct, eK, cu, bi, cv, bj, cw, cx, cy, cz, cA, at, L, au, bk int32
	var ac, eL, cB, bl, cC, ad, ae, bm, eM, eN, eO, af, ag, cD, cE, bn int32
	var eP, av, bo, cF, P, cG, Q, cH, bp, eQ, eR, bq, eS, aw, eT, eU int32
	var R, S, cI, T, cJ, br, cK, cL, cM, ax, bs, cN, cO, ay, az, bt int32
	var aA, F, cP, eV, bu, cQ, cR, bv, cS, aB, cT, cU, aC, aD, eW, eX int32
	var cV, cW, cX, aE, aF, eY, eZ, cY, cZ, v, w, b, x, y, z, A int32
	var e, c, B, o, C, ah, c0, aG, H, ai, e0, e1, e2, c1, c2, c3 int32
	var e3, e4, e5, c4, aH, aI, e6, e7, c5, c6, c7, aJ, aK, e8, e9, c8 int32
	var c9, bw, N, bx, da, db, U, by, aL, bz, bA, bB, bC, bD, I, bE int32
	var dc, dd, fa, de, fb, fc, df, dg, aM, dh, di, dj, aN, bF, bG, fd int32
	var fe, dk, dl, dm, aO, bH, bI, ff, fg, dn, do, dp, fh, fi, fj, dq int32
	var V, dr, ds, dt, du, aP, dv, dw, aQ, bJ, dx, dy, aR, aS, fk, fl int32
	var dz, dA, dB, aT, aU, fm, fn, dC, dD, aj, dE, bK, aV, aW, fo, fp int32
	var dF, dG, dH, aX, aY, fq, fr, dI, dJ, bL, bM, dK, dL, fs, ft, fu int32
	var dM, dN, aZ, dO, W, fv, fw, fx, dP, fy, bN, dQ, E, ak, dR, dS int32
	var dT, dU, bO, D, a0, bP, bQ, a1, a2, bR, bS, bT, bU, dV, bV, fz int32
	var fA, bW, h, bX, a3, dW, fB, bY, bZ, X, dX, dY, b0, dZ, d0, a4 int32
	var d1, fC, b1, b2, Y, d2, d3, fD, b3, a5, d4, d5, b4, J, b5, b6 int32
	var d6, b7, b8, d7, b9, fE, fF, ca, G, cb, a6, d8, fG, cc, cd, Z int32
	var d9, ea, ce, eb, al, ec, ed, ee, ef, fH, fI, eg, a7, a8, a9, ba int32
	var eh, ei, cf, bb, ej, fJ, ek, fK, cg, ch, el, em, en, bc, ci, eo int32
	var ep, fL, fM, eq, er, fN, k, q, j, p, i, g, r, l, s, t int32
	var u, cj, es, ck, et, eu, ev, fO, fP, fQ, cl, ew, bd, be, fR, fS int32
	var ex, ey, ez, O, am, an, ao, ap, K, eA, cm, eB, cn, co, eC, bf int32
	var eD, eE, eF, eG int32
	var fT, fU, fV, fW, fX, fY int64
	_ = eJ
	aq = 0
	eH = m.G0
	d = eH - 1600
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cp = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = -4294967296
	cq = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aq
	if l1 == 20198636 {
		at = aq
		L = n
		au = aq
		goto f
	}
	bg = 0
	if l1 == bg {
		at = bg
		L = n
		au = bg
		goto f
	}
	if f < 128 {
		goto N
	}
	cr = Fn2362(m, f<<2)
	a = m.M
	if cr != 0 {
		ab = cr
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	eJ = Fn1132(m, eI)
	a = m.M
	O = l0
	am = d
	an = aa
	ao = n
	ap = f
	K = 0
c:
	*(*int32)(unsafe.Add(a, uint32(O+16))) = an
	eA = O + 12
	cm = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = ao
	eB = O + 8
	cn = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = ap
	if cm == 0 {
		goto O
	}
	if cn+-1 < 0 {
		goto P
	}
	co = cn<<2 + cm + -4
	eC = cn
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(co)))
	if bf == 0 {
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eD {
		goto g
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eE
	if eE != 0 {
		goto g
	}
	Fn2144(m, bf)
	a = m.M
g:
	eF = eC + -1
	if 0 < eF {
		co = co + -4
		eC = eF
		goto Q
	}
P:
	Fn2365(m, cm)
	a = m.M
O:
	if K == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eG {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eG + 1
q:
	m.G0 = am + 1600
	return K
h:
	if F != 0 {
		goto R
	}
	cQ = 256
	cR = 0
S:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cR
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cQ
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	bv = d + 552
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bv
	cS = -1
T:
	aB = cS + 1
	if 63 < f>>(uint(aB)%32) {
		cS = aB
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1588)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1592)) = aB
	cT = -1
	*(*int32)(unsafe.Add(a, uint32(d)+1596)) = int32(int64(cT<<(uint(aB)%32)) ^ int64(cT))
	if f < 2 {
		k = l0
		q = l2
		j = d
		p = aa
		i = n
		g = f
		r = az
		l = F
		s = 20198636
		t = 1
		u = bv
		goto a
	}
	if l2 == 0 {
		goto r
	}
	if F == 0 {
		goto s
	}
	cU = F + f<<2 + -4
	if uint32(cU) <= uint32(F) {
		goto s
	}
	aC = cU
	aD = F
U:
	eW = *(*int32)(unsafe.Add(a, uint32(aD)))
	eX = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = eX
	*(*int32)(unsafe.Add(a, uint32(aC))) = eW
	cV = aD + 4
	cW = aC + -4
	if uint32(cV) < uint32(cW) {
		aC = cW
		aD = cV
		goto U
	}
s:
	cX = n + f<<2 + -4
	if uint32(cX) <= uint32(n) {
		goto r
	}
	aE = cX
	aF = n
V:
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	cY = aF + 4
	cZ = aE + -4
	if uint32(cY) < uint32(cZ) {
		aE = cZ
		aF = cY
		goto V
	}
r:
	v = l0
	w = l2
	b = d
	x = aa
	y = n
	z = f
	A = az
	e = bt
	c = aA
	B = F
	o = f
	C = bv
	ah = d + 40
W:
	if o < 2 {
		goto X
	}
	c0 = 0
	aG = c0
	H = 1
Y:
	ai = c + aG
	e0 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	c1 = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, e0, e1, b+12)
	a = m.M
	if 0 <= c1 {
		goto Z
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = c0
	u = C
a:
	if l == 0 {
		goto i
	}
	if g < 1 {
		goto i
	}
	cj = l
	es = g
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	et = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < et {
		goto t
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = eu
	if eu != 0 {
		goto t
	}
	Fn2144(m, ck)
	a = m.M
t:
	ev = es + -1
	if ev != 0 {
		cj = cj + 4
		es = ev
		goto aa
	}
	if g < 128 {
		goto i
	}
	Fn2365(m, l)
	a = m.M
i:
	fO = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if t^1|base.B2i32(fO == -1) != 0 {
		cl = s
		goto ab
	}
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fQ, 16788991)
	a = m.M
	cl = fP
ab:
	if base.B2i32(q == 0)|(r^1) != 0 {
		goto u
	}
	ew = i + g<<2 + -4
	if uint32(ew) <= uint32(i) {
		goto u
	}
	bd = ew
	be = i
ac:
	fR = *(*int32)(unsafe.Add(a, uint32(be)))
	fS = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = fS
	*(*int32)(unsafe.Add(a, uint32(bd))) = fR
	ex = be + 4
	ey = bd + -4
	if uint32(ex) < uint32(ey) {
		bd = ey
		be = ex
		goto ac
	}
u:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ez == u {
		O = k
		am = j
		an = p
		ao = i
		ap = g
		K = cl
		goto c
	}
	Fn2365(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	O = k
	am = j
	an = p
	ao = i
	ap = g
	K = cl
	goto c
f:
	if f < 2 {
		az = aq
		bt = at
		aA = L
		F = au
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if ac != 20216096 {
		goto ad
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if 0 < eL {
		goto ae
	}
ad:
	cB = 1
	bl = L
	cC = f
	ad = cB
	ae = cB
af:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	eM = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if eM == ac {
		goto ag
	}
	ay = 706
j:
	*(*int32)(unsafe.Add(a, uint32(d)+1576)) = ay
v:
	az = 1
	bt = at
	aA = L
	F = au
	goto h
p:
	cs = 0
	ar = cs
	as = cs
ah:
	ct = ab + ar
	eK = *(*int32)(unsafe.Add(a, uint32(n+ar)))
	cu = Fn862(m, l1, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cu != 0 {
		goto ai
	}
	if as == 0 {
		goto aj
	}
	bi = ct + -4
	cv = as + 1
ak:
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cx
	if cx != 0 {
		goto w
	}
	Fn2144(m, bj)
	a = m.M
w:
	cy = cv + -1
	if 1 < cy {
		bi = bi + -4
		cv = cy
		goto ak
	}
aj:
	cz = 0
	if f < 128 {
		O = l0
		am = d
		an = aa
		ao = n
		ap = f
		K = cz
		goto c
	}
	Fn2365(m, ab)
	a = m.M
	O = l0
	am = d
	an = aa
	ao = n
	ap = f
	K = cz
	goto c
N:
	bh = d + 12 + f<<2 + 544
	if 1 <= f {
		ab = bh
		goto p
	}
	az = 0
	bt = n
	aA = bh
	F = bh
	goto h
al:
	at = n
	L = ab
	au = ab
	goto f
ai:
	cA = as + 1
	if f != cA {
		ar = ar + 4
		as = cA
		goto ah
	}
	goto al
x:
	if cJ != 0 {
		goto y
	}
	if T != 20225472 {
		goto z
	}
	if cL == 0 {
		goto z
	}
	ax = 707
A:
	*(*int32)(unsafe.Add(a, uint32(d)+1576)) = ax
	if br == 0 {
		goto v
	}
	cO = ax
am:
	*(*int32)(unsafe.Add(a, uint32(d)+1584)) = cO
	ay = 711
	goto j
ae:
	bn = 1
	eP = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	av = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	bo = L
	cF = bn
	P = bn
	cG = f
	Q = bn
an:
	cH = 706
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if eQ != 20216096 {
		ay = cH
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	if eR == 0 {
		ay = cH
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp+16)))
	eS = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if eS == av {
		goto ao
	}
	aw = 0
ap:
	if aw == 0 {
		R = P
		S = Q
		goto d
	}
	if av != 20189268 {
		goto aq
	}
	if P != 0 {
		goto ar
	}
aq:
	if av != 20225472 {
		R = P
		S = Q
		goto d
	}
	if Q == 0 {
		R = P
		S = Q
		goto d
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	R = P
	S = base.B2i32(eT&28 == 4)
d:
	cI = cG + -1
	if cI != 0 {
		bo = bo + 4
		cF = aw
		P = R
		cG = cI
		Q = S
		goto an
	}
	T = av
	cJ = base.B2i32(aw == 0)
	br = 1
	cK = R
	cL = S
	goto x
as:
	cE = 0
	T = ac
	cJ = cE
	br = cE
	cK = af
	cL = ag
	goto x
ag:
	if ac != 20189268 {
		goto B
	}
	if ad == 0 {
		goto B
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	af = base.B2i32(uint32(eN) < 16)
	ag = ae
k:
	cD = cC + -1
	if cD != 0 {
		bl = bl + 4
		cC = cD
		ad = af
		ae = ag
		goto af
	}
	goto as
B:
	if ac != 20225472 {
		af = ad
		ag = ae
		goto k
	}
	if ae == 0 {
		af = ad
		ag = ae
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	af = ad
	ag = base.B2i32(eO&28 == 4)
	goto k
ao:
	aw = cF
	goto ap
ar:
	eU = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	R = base.B2i32(uint32(eU) < 16)
	S = Q
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d)+1576)) = bs
	if br == 0 {
		goto v
	}
	if T == 20216096 {
		goto at
	}
	cN = bs
au:
	cO = cN
	goto am
av:
	ax = 710
	goto A
y:
	bs = 706
	goto C
z:
	if T != 20189268 {
		goto aw
	}
	if cK != 0 {
		ax = 708
		goto A
	}
aw:
	if T == 20182860 {
		goto av
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T+100)))
	*(*int32)(unsafe.Add(a, uint32(d)+1580)) = cM
	if cM == 0 {
		goto y
	}
	bs = 709
	goto C
at:
	cN = 706
	goto au
R:
	cP = f + 1
	eV = base.I32_div_s(cP, int32(2))
	if 257 < cP {
		goto ax
	}
	bu = eV
ay:
	cQ = bu
	cR = d + 12 + bu<<2 + 540
	goto S
ax:
	bu = 128
	goto ay
D:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ci = base.B2i32(bc < 2)
	if ci == 0 {
		goto az
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 20198636
	t = ci
	u = C
	goto a
l:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+1596))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+1588))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dP = fw + fx
	*(*int32)(unsafe.Add(a, uint32(b)+1588)) = fv & dP
	fy = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	bN = dP >> (uint(fy) % 32)
	if bN <= W {
		al = W
		goto E
	}
	dQ = 1
	if uint32(dQ) < uint32(W) {
		goto aA
	}
	E = dQ
aB:
	if o < bN {
		goto aC
	}
	ak = bN
aD:
	if ak <= E {
		goto m
	}
	if e == 0 {
		goto aE
	}
	dR = -16
	dS = E << 2
	dT = -4
	dU = E + -1
	bO = 0
	D = E
	a0 = dU
	bP = e + dS + dT
	bQ = c + dS + dT
	a1 = E
aF:
	a2 = dU + bO
	bR = D << 2
	bS = *(*int32)(unsafe.Add(a, uint32(c+bR)))
	bT = 0
	bU = D
aG:
	dV = 0
	bV = (bU + bT) >> 1
	fz = *(*int32)(unsafe.Add(a, uint32(c+bV<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	bW = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, bS, fz, b+12)
	a = m.M
	if dV <= bW {
		goto aH
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = dV
	u = C
	goto a
n:
	dO = 0
	if dO <= aZ {
		W = aZ
		goto l
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = dO
	u = C
	goto a
F:
	aZ = o
	goto n
b:
	bx = N + 1
	if o <= bx {
		aj = bx
		goto G
	}
	da = N << 2
	db = 0
	by = bx
	bz = N
	bB = c + da
	bD = e + da
	bE = db
	U = by
	aL = bz
	bA = bB
	bC = bD
	I = bE
aI:
	dc = 2
	dd = c + U<<(uint(dc)%32)
	fa = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = c + aL<<(uint(dc)%32)
	fb = *(*int32)(unsafe.Add(a, uint32(de)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	df = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, fa, fb, b+12)
	a = m.M
	if 0 <= df {
		goto aJ
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = db
	u = C
	goto a
X:
	bw = 1
	if o == bw {
		W = bw
		goto l
	}
	N = bw
	goto b
aK:
	if uint32(H) < 2 {
		N = H
		goto b
	}
	c3 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	c4 = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, e3, e4, b+12)
	a = m.M
	if c3 <= c4 {
		goto aL
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = c3
	u = C
	goto a
Z:
	if c1 != 0 {
		goto aK
	}
	c2 = H + 1
	if o != c2 {
		aG = aG + 4
		H = c2
		goto Y
	}
	goto F
aL:
	if c4 != 0 {
		W = H
		goto l
	}
	if uint32(ai) <= uint32(c) {
		goto aM
	}
	aH = ai
	aI = c
aN:
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	c5 = aI + 4
	c6 = aH + -4
	if uint32(c5) < uint32(c6) {
		aH = c6
		aI = c5
		goto aN
	}
aM:
	if e == 0 {
		N = H
		goto b
	}
	c7 = e + aG
	if uint32(c7) <= uint32(e) {
		N = H
		goto b
	}
	aJ = c7
	aK = e
aO:
	e8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = e9
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e8
	c8 = aK + 4
	c9 = aJ + -4
	if uint32(c8) < uint32(c9) {
		aJ = c9
		aK = c8
		goto aO
	}
	N = H
	goto b
G:
	dE = aj << 2
	bK = c + dE + -4
	if uint32(bK) <= uint32(c) {
		goto aP
	}
	aV = bK
	aW = c
aQ:
	fo = *(*int32)(unsafe.Add(a, uint32(aW)))
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp
	*(*int32)(unsafe.Add(a, uint32(aV))) = fo
	dF = aW + 4
	dG = aV + -4
	if uint32(dF) < uint32(dG) {
		aV = dG
		aW = dF
		goto aQ
	}
aP:
	if e == 0 {
		goto H
	}
	dH = e + dE + -4
	if uint32(dH) <= uint32(e) {
		goto H
	}
	aX = dH
	aY = e
aR:
	fq = *(*int32)(unsafe.Add(a, uint32(aY)))
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = fr
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq
	dI = aY + 4
	dJ = aX + -4
	if uint32(dI) < uint32(dJ) {
		aX = dJ
		aY = dI
		goto aR
	}
H:
	if aj < o {
		goto aS
	}
	aZ = aj
	goto n
I:
	if aP == 0 {
		goto o
	}
	dv = (dt - aP) << 2
	dw = e + dv
	if e != 0 {
		goto aT
	}
	aQ = 0
aU:
	bJ = c + dv
	dx = (aP + 1) << 2
	dy = bJ + dx + -4
	if uint32(dy) <= uint32(bJ) {
		goto aV
	}
	aR = bJ
	aS = dy
aW:
	fk = *(*int32)(unsafe.Add(a, uint32(aR)))
	fl = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = fl
	*(*int32)(unsafe.Add(a, uint32(aS))) = fk
	dz = aR + 4
	dA = aS + -4
	if uint32(dz) < uint32(dA) {
		aR = dz
		aS = dA
		goto aW
	}
aV:
	if aQ == 0 {
		goto o
	}
	dB = aQ + dx + -4
	if uint32(dB) <= uint32(aQ) {
		goto o
	}
	aT = dB
	aU = dw
aX:
	fm = *(*int32)(unsafe.Add(a, uint32(aU)))
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = fn
	*(*int32)(unsafe.Add(a, uint32(aT))) = fm
	dC = aU + 4
	dD = aT + -4
	if uint32(dC) < uint32(dD) {
		aT = dD
		aU = dC
		goto aX
	}
o:
	aj = du
	goto G
aY:
	dt = U
	du = o
	aP = V
	goto I
aJ:
	if df == 0 {
		goto aZ
	}
	if I != 0 {
		goto a0
	}
	V = 0
e:
	dr = 4
	ds = U + 1
	if ds != o {
		by = ds
		bz = U
		bB = bA + dr
		bD = bC + dr
		bE = V
		U = by
		aL = bz
		bA = bB
		bC = bD
		I = bE
		goto aI
	}
	goto aY
aZ:
	dp = 0
	fh = *(*int32)(unsafe.Add(a, uint32(de)))
	fi = *(*int32)(unsafe.Add(a, uint32(dd)))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	dq = m.T0[fj].(func(*base.Module, int32, int32, int32) int32)(m, fh, fi, b+12)
	a = m.M
	if dp <= dq {
		goto a1
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = dp
	t = 0
	u = C
	goto a
a0:
	dg = (aL - I) << 2
	if e != 0 {
		goto a2
	}
	aM = 0
a3:
	dh = c + dg
	di = (I + 1) << 2
	dj = dh + di + -4
	if uint32(dj) <= uint32(dh) {
		goto a4
	}
	aN = dj
	bF = 0 - I<<2
a5:
	bG = bA + bF
	fd = *(*int32)(unsafe.Add(a, uint32(bG)))
	fe = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = fe
	*(*int32)(unsafe.Add(a, uint32(aN))) = fd
	dk = 4
	dl = aN + -4
	if uint32(bG+dk) < uint32(dl) {
		aN = dl
		bF = bF + dk
		goto a5
	}
a4:
	if aM != 0 {
		goto a6
	}
	V = 0
	goto e
a2:
	aM = e + dg
	goto a3
a6:
	dm = aM + di + -4
	if !(uint32(aM) < uint32(dm)) {
		V = 0
		goto e
	}
	aO = dm
	bH = 0 - I<<2
a7:
	bI = bC + bH
	ff = *(*int32)(unsafe.Add(a, uint32(bI)))
	fg = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fg
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff
	dn = 4
	do = aO + -4
	if uint32(bI+dn) < uint32(do) {
		aO = do
		bH = bH + dn
		goto a7
	}
	V = 0
	goto e
a1:
	if dq != 0 {
		dt = aL
		du = U
		aP = I
		goto I
	}
	V = I + 1
	goto e
aT:
	aQ = dw
	goto aU
aS:
	bL = aj
	bM = bK
a8:
	dK = 0
	dL = bM + 4
	fs = *(*int32)(unsafe.Add(a, uint32(dL)))
	ft = *(*int32)(unsafe.Add(a, uint32(bM)))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	dM = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, fs, ft, b+12)
	a = m.M
	if !(dK <= dM) {
		k = v
		q = w
		j = b
		p = x
		i = y
		g = z
		r = A
		l = B
		s = 0
		t = dK
		u = C
		goto a
	}
	if dM != 0 {
		aZ = bL
		goto n
	}
	dN = bL + 1
	if o != dN {
		bL = dN
		bM = dL
		goto a8
	}
	goto F
E:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ec != 0 {
		goto a9
	}
	cg = 0
ba:
	ch = ah + cg<<4
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ch))) = c
	*(*int32)(unsafe.Add(a, uint32(ch+8))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg + 1
	el = al << 2
	if e != 0 {
		goto bb
	}
	em = 0
bc:
	en = o - al
	if en != 0 {
		e = em
		c = c + el
		o = en
		goto W
	}
	goto D
m:
	al = ak
	goto E
aA:
	E = W
	goto aB
aC:
	ak = o
	goto aD
aE:
	b4 = 0
	J = E
	b5 = c + E<<2 + -4
	b6 = E
bd:
	d6 = *(*int32)(unsafe.Add(a, uint32(c+J<<2)))
	b7 = 0
	b8 = J
be:
	d7 = 0
	b9 = (b8 + b7) >> 1
	fE = *(*int32)(unsafe.Add(a, uint32(c+b9<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	ca = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, d6, fE, b+12)
	a = m.M
	if d7 <= ca {
		goto bf
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = d7
	u = C
	goto a
bg:
	if D <= h {
		goto bh
	}
	if (D-h)&3 == 0 {
		bZ = D
		goto bi
	}
	a3 = bQ
	dW = 0
bj:
	fB = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = fB
	bY = dW + 1
	if (a1-h)&3 != bY {
		a3 = a3 + -4
		dW = bY
		goto bj
	}
	bZ = D - bY
bi:
	if uint32(a2-h) < 3 {
		goto bk
	}
	X = c + dR + bZ<<2
	dX = bZ
bl:
	fT = *(*int64)(unsafe.Add(a, uint32(X+8)))
	*(*int64)(unsafe.Add(a, uint32(X+12))) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X+4))) = fU
	dY = dX + -4
	if h < dY {
		X = X + -16
		dX = dY
		goto bl
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c+h<<2))) = bS
	if h < a2 {
		goto bm
	}
	b0 = a2
bn:
	dZ = *(*int32)(unsafe.Add(a, uint32(e+bR)))
	if (D-b0)&3 == 0 {
		b2 = D
		goto bo
	}
	if h < a0 {
		goto bp
	}
	d0 = a0
bq:
	a4 = bP
	d1 = 0
br:
	fC = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = fC
	b1 = d1 + 1
	if (a1-d0)&3 != b1 {
		a4 = a4 + -4
		d1 = b1
		goto br
	}
	b2 = D - b1
bo:
	if uint32(a2-b0) < 3 {
		b3 = dZ
		goto J
	}
	Y = e + dR + b2<<2
	d2 = b2
bs:
	fV = *(*int64)(unsafe.Add(a, uint32(Y+8)))
	*(*int64)(unsafe.Add(a, uint32(Y+12))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+4))) = fW
	d3 = d2 + -4
	if h < d3 {
		Y = Y + -16
		d2 = d3
		goto bs
	}
	b3 = dZ
J:
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = b3
	a5 = 1
	d4 = 4
	d5 = D + a5
	if d5 != ak {
		bO = bO + a5
		D = d5
		a0 = a0 + a5
		bP = bP + d4
		bQ = bQ + d4
		a1 = a1 + a5
		goto aF
	}
	goto m
aH:
	if bW != 0 {
		goto bt
	}
	h = bV + 1
bu:
	if bW != 0 {
		goto bv
	}
	bX = bU
bw:
	if h < bX {
		bT = h
		bU = bX
		goto aG
	}
	goto bg
bt:
	h = bT
	goto bu
bv:
	bX = bV
	goto bw
bh:
	*(*int32)(unsafe.Add(a, uint32(c+h<<2))) = bS
	fD = *(*int32)(unsafe.Add(a, uint32(e+bR)))
	b3 = fD
	goto J
bm:
	b0 = h
	goto bn
bp:
	d0 = h
	goto bq
bx:
	if J <= G {
		goto K
	}
	if (J-G)&3 == 0 {
		cd = J
		goto by
	}
	a6 = b5
	d8 = 0
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = fG
	cc = d8 + 1
	if (b6-G)&3 != cc {
		a6 = a6 + -4
		d8 = cc
		goto bz
	}
	cd = J - cc
by:
	if uint32(E+-1+b4-G) < 3 {
		goto K
	}
	Z = c + -16 + cd<<2
	d9 = cd
bA:
	fX = *(*int64)(unsafe.Add(a, uint32(Z+8)))
	*(*int64)(unsafe.Add(a, uint32(Z+12))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z+4))) = fY
	ea = d9 + -4
	if G < ea {
		Z = Z + -16
		d9 = ea
		goto bA
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c+G<<2))) = d6
	ce = 1
	eb = J + ce
	if eb != ak {
		b4 = b4 + ce
		J = eb
		b5 = b5 + 4
		b6 = b6 + ce
		goto bd
	}
	goto m
bf:
	if ca != 0 {
		goto bB
	}
	G = b9 + 1
bC:
	if ca != 0 {
		goto bD
	}
	cb = b8
bE:
	if G < cb {
		b7 = G
		b8 = cb
		goto be
	}
	goto bx
bB:
	G = b7
	goto bC
bD:
	cb = b9
	goto bE
a9:
	ed = 1
	ee = ah + ec<<4
	ef = *(*int32)(unsafe.Add(a, uint32(ee+-8)))
	fH = *(*int32)(unsafe.Add(a, uint32(ee+-16)))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eg = (fH-fI)>>(uint(ed)%32) + ef
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = ed
	a9 = eg
	ba = ef + al + eg
bF:
	if a9 < a7 {
		goto bG
	}
	eh = a9 - a7
	ei = ba - a7
bH:
	cf = 1
	a8 = a8 + cf
	a9 = eh << (uint(cf) % 32)
	ba = ei << (uint(cf) % 32)
	goto bF
L:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bb < 2 {
		goto M
	}
	ej = bb + -2
	fJ = *(*int32)(unsafe.Add(a, uint32(ah+ej<<4+12)))
	if fJ <= a8 {
		goto M
	}
	ek = 0
	fK = Fn1593(m, b+12, ej)
	a = m.M
	if ek <= fK {
		goto L
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = ek
	u = C
	goto a
bG:
	if a7 <= ba {
		goto L
	}
	eh = a9
	ei = ba
	goto bH
M:
	*(*int32)(unsafe.Add(a, uint32(ah+bb<<4+-4))) = a8
	cg = bb
	goto ba
bb:
	em = e + el
	goto bc
bI:
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = eo
	t = ci
	u = C
	goto a
az:
	eo = 0
	if bc == 2 {
		er = eo
		goto bJ
	}
	ep = ah + bc<<4
	fL = *(*int32)(unsafe.Add(a, uint32(ep+-40)))
	fM = *(*int32)(unsafe.Add(a, uint32(ep+-8)))
	if fL < fM {
		goto bK
	}
	eq = -2
bL:
	er = eq + bc
bJ:
	fN = Fn1593(m, b+12, er)
	a = m.M
	if -1 < fN {
		goto D
	}
	goto bI
bK:
	eq = -3
	goto bL
}
func Fn1593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, dA, bR, J, T, bS, Y, az, bT, dB, gM, dC, dD, bU, dE, bV int32
	var gN, gO, dF, dG, Z, bW, dH, bX, gP, gQ, dI, dJ, bY, dK, dL, bZ int32
	var dM, dN, dO, dP, K, aA, dQ, b0, gR, gS, b1, dR, dS, dT, gT, i int32
	var dU, dV, aa, ab, dW, s, gU, dX, dY, dZ, d0, gV, gW, d1, aB, d2 int32
	var gX, b2, ac, gY, b3, d3, gZ, b4, d4, g0, g1, g2, d5, a9, b5, d6 int32
	var b6, b7, d7, g3, L, d8, d9, ea, eb, ec, ed, ee, ef, aC, eg, ad int32
	var aD, o, U, N, t, ae, af, g4, g5, g6, eh, ei, g7, g8, ej, ba int32
	var b8, ek, el, em, en, bb, ag, aE, aF, bc, b9, g9, ha, hb, eo, hc int32
	var hd, ep, bd, ca, cb, eq, er, es, be, bf, cc, bg, bh, he, hf, et int32
	var bi, bj, eu, cd, ce, cf, ev, cg, ch, ci, cj, ck, cl, cm, cn, x int32
	var aG, p, O, q, y, co, aH, cp, cq, ah, cr, hg, hh, ew, ex, ey int32
	var ez, cs, ai, ct, hi, hj, eA, eB, cu, eC, eD, eE, cv, eF, eG, eH int32
	var aI, z, eI, cw, hk, hl, cx, eJ, eK, A, hm, cy, eL, eM, eN, eO int32
	var cz, bk, u, cA, P, v, hn, ho, eP, aJ, w, Q, V, aj, hp, cB int32
	var hq, eQ, eR, eS, ak, cC, eT, cD, hr, hs, eU, eV, cE, eW, eX, cF int32
	var eY, eZ, e0, e1, B, aK, cG, ht, hu, cH, e2, e3, e4, C, hv, cI int32
	var cJ, e5, e6, e7, e8, bl, bm, cK, bn, bo, hw, hx, e9, bp, bq, fa int32
	var cL, cM, cN, fb, d, b, e, f, c, g, al, cO, br, fc, fd, fe int32
	var hy, hz, ff, fg, fh, fi, hA, hB, fj, aL, fk, hC, cP, am, hD, fl int32
	var fm, cQ, fn, fo, fp, hE, cR, cS, cT, fq, fr, fs, hF, ft, fu, cU int32
	var hG, fv, cV, cW, bs, fw, fx, fy, fz, fA, hH, aM, fB, fC, fD, fE int32
	var fF, aN, fG, fH, fI, fJ, an, W, aO, R, X, ao, ap, aq, hI, hJ int32
	var hK, fK, fL, hL, hM, fM, bt, cX, fN, fO, fP, fQ, bu, ar, aP, aQ int32
	var cY, fR, hN, cZ, hO, hP, fS, hQ, hR, fT, bv, c0, c1, fU, fV, fW int32
	var bw, bx, c2, by, bz, hS, hT, fX, bA, bB, fY, c3, c4, c5, fZ, c6 int32
	var c7, c8, c9, da, db, dc, dd, D, S, aR, E, aS, bC, j, bD, aT int32
	var bE, aU, de, f0, f1, hU, hV, f2, as, df, f3, dg, hW, hX, f4, f5 int32
	var dh, bF, di, f6, f7, f8, aV, F, f9, dj, hY, hZ, dk, ga, gb, gc int32
	var G, gd, dl, h0, ge, dm, aW, gf, bG, dn, at, bH, au, h1, h2, gg int32
	var av, aX, gh, bI, do, aw, h3, ax, gi, H, dp, dq, h4, gj, gk, dr int32
	var aY, gl, bJ, ds, aZ, bK, bL, h5, h6, gm, a0, bM, bN, bO, dt, gn int32
	var h7, h8, h9, ia, l, h, r, k, gp, a1, ib, gq, gr, gs, gt, gu int32
	var gv, gw, a2, a3, du, dv, bP, ay, dw, gx, a4, ic, gy, id, gz, gA int32
	var ie, gB, gC, ig, n, gD, gE, gF, gG, gH, gI, gJ, a5, dx, dy, bQ int32
	var a6, a7, dz, a8, ih, ii, gK, ij, ik int32
	var il, im, gL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gW, gY, hm, hv, hy, hB, hD, h0, h4, h8, ia, ib, ic, ih
	I = l0 + l1<<4
	dA = I + 36
	bR = *(*int32)(unsafe.Add(a, uint32(I+52)))
	J = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bR + J
	T = *(*int32)(unsafe.Add(a, uint32(I+48)))
	bS = I + 44
	Y = *(*int32)(unsafe.Add(a, uint32(bS)))
	az = *(*int32)(unsafe.Add(a, uint32(I+28)))
	bT = l0 + 24
	dB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if l1 != dB+-3 {
		dC = dB
		goto s
	}
	il = *(*int64)(unsafe.Add(a, uint32(I+68)))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(I+60)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = im
	gM = *(*int32)(unsafe.Add(a, uint32(bT)))
	dC = gM
s:
	dD = *(*int32)(unsafe.Add(a, uint32(I+32)))
	bU = -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = dC + bU
	dE = 0
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	gN = *(*int32)(unsafe.Add(a, uint32(az)))
	gO = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	dF = m.T0[gO].(func(*base.Module, int32, int32, int32) int32)(m, bV, gN, l0)
	a = m.M
	if dF < dE {
		n = bU
		goto b
	}
	if dF != 0 {
		dO = 0
		dP = dE
		goto t
	}
	dG = 1
	if J < 2 {
		bZ = dG
		dM = dG
		goto u
	}
	bW = 1
	bX = 0
	Z = bW
	dH = bX
v:
	gP = *(*int32)(unsafe.Add(a, uint32(az+Z<<2)))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	dI = m.T0[gQ].(func(*base.Module, int32, int32, int32) int32)(m, bV, gP, l0)
	a = m.M
	if dI < 0 {
		n = bU
		goto b
	}
	if dI == 0 {
		goto w
	}
	dK = Z
	dL = dH
x:
	bZ = dK
	dM = dL + 1
u:
	if bZ < J {
		goto y
	}
	dN = J
z:
	dO = dN
	dP = dM
t:
	K = dO
	aA = dP
A:
	if K <= aA {
		goto B
	}
	dQ = 1
	b0 = (K-aA)>>(uint(dQ)%32) + aA
	gR = *(*int32)(unsafe.Add(a, uint32(az+b0<<2)))
	gS = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	b1 = m.T0[gS].(func(*base.Module, int32, int32, int32) int32)(m, bV, gR, l0)
	a = m.M
	if b1 != 0 {
		goto C
	}
	dR = b0 + dQ
D:
	if b1 < 1 {
		goto E
	}
	dS = b0
F:
	dT = -1
	if dT < b1 {
		K = dS
		aA = dR
		goto A
	}
	n = dT
b:
	return n
d:
	a8 = a7 << 2
	ih = base.B2i32(a8 == 0)
	if a8 == 0 {
		goto G
	}
	base.MemoryCopy(m, a6, dz, a8)
G:
	if a5 != 0 {
		goto H
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(a6+a7<<2))) = ii
	return 0
g:
	a5 = gD
	dx = gE
	dy = gH
	bQ = gF
	a6 = gG
	a7 = gI
	dz = gJ
	goto d
w:
	dJ = 1
	bY = Z<<(uint(dJ)%32) | dJ
	if bY < J {
		bW = bY
		bX = Z
		Z = bW
		dH = bX
		goto v
	}
	dK = bY
	dL = Z
	goto x
y:
	dN = bZ
	goto z
B:
	if K < 0 {
		n = -1
		goto b
	}
	if J != K {
		goto I
	}
	return 0
C:
	dR = aA
	goto D
E:
	dS = K
	goto F
I:
	gT = *(*int32)(unsafe.Add(a, uint32(az+J<<2+-4)))
	i = Fn1616(m, l0, gT, Y, bR, bR+-1)
	a = m.M
	if !(1 <= i) {
		return i
	}
	dU = K << 2
	dV = dD + dU
	if dD != 0 {
		goto J
	}
	aa = 0
K:
	ab = az + dU
	dW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = J - K
	if i < s {
		goto L
	}
	if dW < s {
		goto M
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b2 = gU
h:
	ac = s << 2
	gY = base.B2i32(ac == 0)
	if ac == 0 {
		goto N
	}
	base.MemoryCopy(m, b2, ab, ac)
N:
	b3 = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d3 == b3 {
		b4 = b3
		goto O
	}
	if ac == 0 {
		goto P
	}
	base.MemoryCopy(m, d3, aa, ac)
P:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b4 = gZ
O:
	d4 = l0 + 12
	g0 = *(*int32)(unsafe.Add(a, uint32(d4)))
	gL = *(*int64)(unsafe.Add(a, uint32(d4)))
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g1
	if aa == 0 {
		a9 = b3
		b5 = T
		goto Q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = g2
	d5 = 4
	a9 = aa + d5
	b5 = T + d5
Q:
	d6 = base.I32_wrap_i64(gL)
	b6 = ab + 4
	b7 = i + -1
	if b7 != 0 {
		goto R
	}
	al = ac
	cO = a9
	br = 0
	fc = d6
	fd = b6
	fe = b4
S:
	hy = base.B2i32(al == 0)
	if al == 0 {
		goto T
	}
	base.MemoryCopy(m, fd, fc, al)
T:
	if cO == 0 {
		n = br
		goto b
	}
	if al == 0 {
		n = br
		goto b
	}
	base.MemoryCopy(m, cO, fe, al)
	return br
J:
	aa = dV
	goto K
e:
	gx = 1 - ay
	a4 = ay << 2
	ic = base.B2i32(a4 == 0)
	if a4 == 0 {
		goto U
	}
	gy = gx << 2
	base.MemoryCopy(m, a3+gy, dw+gy, a4)
U:
	if a2 != 0 {
		goto V
	}
	id = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(a3-ay<<2))) = id
	return 0
i:
	a2 = gq
	a3 = gr
	du = gs
	dv = gw
	bP = gt
	ay = gu
	dw = gv
	goto e
c:
	if k == 0 {
		n = h
		goto b
	}
	gp = 1 - k
	a1 = k << 2
	ib = base.B2i32(a1 == 0)
	if a1 == 0 {
		goto W
	}
	base.MemoryCopy(m, r+gp<<2, cS, a1)
W:
	if l == 0 {
		n = h
		goto b
	}
	if a1 == 0 {
		n = h
		goto b
	}
	base.MemoryCopy(m, l+gp<<2, cR, a1)
	return h
X:
	l = bv
	h = 0
	r = cY + -8
	k = R
	goto c
Y:
	l = ar
	h = fL
	r = cY + -4
	k = R
	goto c
Z:
	n = cz
	goto b
aa:
	h9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ia = Fn1132(m, h9)
	a = m.M
	return -1
L:
	if dW < i {
		goto ab
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cP = hz
j:
	am = i << 2
	hD = base.B2i32(am == 0)
	if am == 0 {
		goto ac
	}
	base.MemoryCopy(m, cP, Y, am)
ac:
	fl = am + -4
	fm = T + fl
	if T != 0 {
		goto ad
	}
	cQ = 0
ae:
	fn = Y + fl
	fo = 0
	fp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if fp == fo {
		cR = fo
		goto af
	}
	if am == 0 {
		goto ag
	}
	base.MemoryCopy(m, fp, T, am)
ag:
	hE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cR = hE
af:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cT = s + -1
	fq = 2
	fr = cT << (uint(fq) % 32)
	fs = ab + fr
	hF = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = hF
	ft = i << (uint(fq) % 32)
	fu = aa + fr
	if aa != 0 {
		goto ah
	}
	cU = 0
ai:
	if cQ != 0 {
		goto aj
	}
	cV = 0
	cW = cU
ak:
	bs = -4
	fw = cR + ft + bs
	fx = cS + ft + bs
	fy = fn + bs
	fz = fs + bs
	if i == 1 {
		a2 = cV
		a3 = fy
		du = cW
		dv = fw
		bP = fx
		ay = cT
		dw = fz
		goto e
	}
	if T != 0 {
		goto al
	}
	fA = 0
am:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = l0 + 1564
	fB = cV
	fC = fy
	fD = cW
	fE = i
	fF = fx
	aN = hH
	fG = cT
	fH = fz
	fI = fA
an:
	fJ = 0
	an = fB
	W = fC
	aO = fD
	R = fE
	X = fF
	ao = fG
	ap = fH
	aq = fI
ao:
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	hJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	hK = *(*int32)(unsafe.Add(a, uint32(aM)))
	fK = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, hI, hJ, l0)
	a = m.M
	if fK != 0 {
		goto ap
	}
	fW = fJ
	bw = an
	bx = aO
	c2 = W
	by = ao
	bz = ap
aq:
	hS = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = hS
	if bw != 0 {
		goto ar
	}
	bA = 0
	bB = aq
as:
	fY = -4
	c3 = c2 + fY
	c4 = X + fY
	c5 = R + -1
	if c5 == 1 {
		gq = bA
		gr = c3
		gs = bx
		gt = c4
		gu = by
		gv = bz
		gw = bB
		goto i
	}
	fZ = fW + 1
	if fZ < aN {
		fJ = fZ
		an = bA
		W = c3
		aO = bx
		R = c5
		X = c4
		ao = by
		ap = bz
		aq = bB
		goto ao
	}
	c6 = bA
	c7 = c3
	c8 = bx
	c9 = c5
	da = c4
	db = by
	dc = bz
	dd = bB
k:
	D = c6
	S = c7
	aR = c8
	E = c9
	aS = da
	bC = aN + 1
	j = db
	bD = dc
	aT = dd
l:
	bE = bC - base.B2i32(1 < bC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	aU = -1
	de = *(*int32)(unsafe.Add(a, uint32(aS)))
	f0 = j + aU
	f1 = ab + f0<<2
	hU = *(*int32)(unsafe.Add(a, uint32(f1)))
	hV = *(*int32)(unsafe.Add(a, uint32(aM)))
	f2 = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, de, hU, l0)
	a = m.M
	if f2 < 0 {
		l = D
		h = aU
		r = S
		k = E
		goto c
	}
	if f2 == 0 {
		f7 = j
		f8 = j
		goto at
	}
	if 2 <= j {
		goto au
	}
	bF = 1
	di = 0
m:
	if bF < j {
		goto av
	}
	f6 = j
aw:
	f7 = j - f6
	f8 = f0 - di
at:
	aV = f7
	F = f8
ax:
	if F <= aV {
		goto ay
	}
	f9 = 1
	dj = (F-aV)>>(uint(f9)%32) + aV
	hY = *(*int32)(unsafe.Add(a, uint32(ab+dj<<2)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	dk = m.T0[hZ].(func(*base.Module, int32, int32, int32) int32)(m, de, hY, l0)
	a = m.M
	if dk != 0 {
		goto az
	}
	ga = dj + f9
aA:
	if dk < 1 {
		goto aB
	}
	gb = dj
aC:
	if -1 < dk {
		aV = ga
		F = gb
		goto ax
	}
	l = D
	h = -1
	r = S
	k = E
	goto c
M:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	dY = l0 + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ == l0+540 {
		goto aD
	}
	Fn2365(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
aD:
	if dX != 0 {
		goto aE
	}
	d0 = 536870911
aF:
	if !(uint32(s) <= uint32(d0)) {
		gV = *(*int32)(unsafe.Add(a, _consts[3]))
		gW = Fn1132(m, gV)
		a = m.M
		return -1
	}
	d1 = 0
	aB = Fn2362(m, s<<(uint(base.B2i32(dX != d1))%32)<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aB
	if aB == d1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = s
	d2 = l0 + 16
	gX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if gX == 0 {
		b2 = aB
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = aB + s<<2
	b2 = aB
	goto h
aE:
	d0 = 268435455
	goto aF
R:
	d7 = Y + 4
	if s == 1 {
		a5 = a9
		dx = b5
		dy = b4
		bQ = g0
		a6 = b6
		a7 = b7
		dz = d7
		goto d
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = l0 + 1564
	d8 = a9
	d9 = b5
	ea = d6
	eb = b6
	ec = s
	ed = base.I32_wrap_i64(int64(uint64(gL) >> 32))
	ee = b7
	ef = d7
	aC = g3
aG:
	eg = 0
	ad = d8
	aD = d9
	o = ea
	U = eb
	N = ec
	t = ed
	ae = ee
	af = ef
aH:
	g4 = *(*int32)(unsafe.Add(a, uint32(af)))
	g5 = *(*int32)(unsafe.Add(a, uint32(o)))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)))
	eh = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, g4, g5, l0)
	a = m.M
	if eh == 0 {
		es = eg
		be = ad
		bf = aD
		cc = U
		bg = ae
		bh = af
		goto n
	}
	ei = -1
	if eh < 0 {
		d = ad
		b = ei
		e = o
		f = U
		c = N
		g = t
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(U))) = g7
	if ad != 0 {
		goto aI
	}
	ba = 0
	b8 = aD
aJ:
	ek = U + 4
	el = ae + -1
	if el != 0 {
		goto aK
	}
	d = ba
	b = 0
	e = o
	f = ek
	c = N
	g = t
a:
	if c == 0 {
		n = b
		goto b
	}
	al = c << 2
	cO = d
	br = b
	fc = e
	fd = f
	fe = g
	goto S
aL:
	d = ag
	b = ei
	e = o
	f = bc + 4
	c = N
	g = t
	goto a
aM:
	d = bd
	b = 0
	e = o
	f = bc + 8
	c = N
	g = t
	goto a
f:
	x = cg
	aG = ch
	p = ci
	O = cj
	q = ck
	y = cl
	co = cm
	aH = cn
	cp = aC + 1
aN:
	cq = cp - base.B2i32(1 < cp)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cq
	ah = -1
	cr = *(*int32)(unsafe.Add(a, uint32(aH)))
	hg = *(*int32)(unsafe.Add(a, uint32(p)))
	hh = *(*int32)(unsafe.Add(a, uint32(L)))
	ew = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, cr, hg, l0)
	a = m.M
	if ew < 0 {
		d = x
		b = ah
		e = p
		f = O
		c = q
		g = y
		goto a
	}
	ex = 0
	if ew != 0 {
		eG = ex
		eH = ex
		goto aO
	}
	ey = 1
	if q < 2 {
		eE = ey
		cv = ey
		goto aP
	}
	cs = 0
	ct = 1
	ez = cs
	ai = ct
aQ:
	hi = *(*int32)(unsafe.Add(a, uint32(p+ai<<2)))
	hj = *(*int32)(unsafe.Add(a, uint32(L)))
	eA = m.T0[hj].(func(*base.Module, int32, int32, int32) int32)(m, cr, hi, l0)
	a = m.M
	if eA < 0 {
		d = x
		b = ah
		e = p
		f = O
		c = q
		g = y
		goto a
	}
	if eA == 0 {
		goto aR
	}
	eC = ez
	eD = ai
aS:
	eE = eC + 1
	cv = eD
aP:
	if cv < q {
		goto aT
	}
	eF = q
aU:
	eG = eE
	eH = eF
aO:
	aI = eG
	z = eH
aV:
	if z <= aI {
		goto aW
	}
	eI = 1
	cw = (z-aI)>>(uint(eI)%32) + aI
	hk = *(*int32)(unsafe.Add(a, uint32(p+cw<<2)))
	hl = *(*int32)(unsafe.Add(a, uint32(L)))
	cx = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, cr, hk, l0)
	a = m.M
	if cx != 0 {
		goto aX
	}
	eJ = cw + eI
aY:
	if cx < 1 {
		goto aZ
	}
	eK = cw
a0:
	if -1 < cx {
		aI = eJ
		z = eK
		goto aV
	}
	d = x
	b = -1
	e = p
	f = O
	c = q
	g = y
	goto a
a1:
	cg = bi
	ch = bf
	ci = ce
	cj = cd
	ck = cf
	cl = bj
	cm = bg
	cn = bh
	goto f
n:
	he = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = he
	if be != 0 {
		goto a2
	}
	bi = 0
	bj = t
a3:
	eu = 4
	cd = cc + eu
	ce = o + eu
	cf = N + -1
	if cf == 1 {
		gD = bi
		gE = bf
		gF = ce
		gG = cd
		gH = bj
		gI = bg
		gJ = bh
		goto g
	}
	ev = es + 1
	if ev < aC {
		eg = ev
		ad = bi
		aD = bf
		o = ce
		U = cd
		N = cf
		t = bj
		ae = bg
		af = bh
		goto aH
	}
	goto a1
aI:
	g8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = g8
	ej = 4
	ba = ad + ej
	b8 = aD + ej
	goto aJ
aK:
	em = af + 4
	if !(2 <= aC) {
		cg = ba
		ch = b8
		ci = o
		cj = ek
		ck = N
		cl = t
		cm = el
		cn = em
		goto f
	}
	en = 0
	bb = en
	ag = ba
	aE = b8
	aF = en
a4:
	bc = U + bb
	b9 = em + bb
	g9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ha = *(*int32)(unsafe.Add(a, uint32(o)))
	hb = *(*int32)(unsafe.Add(a, uint32(L)))
	eo = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, g9, ha, l0)
	a = m.M
	if eo == 0 {
		goto a5
	}
	if eo < 0 {
		goto aL
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = hc
	if ag != 0 {
		goto a6
	}
	bd = 0
	ca = aE
a7:
	if ae+-2 == aF {
		goto aM
	}
	cb = bb + 4
	eq = aF + 1
	if aF+2 < aC {
		bb = cb
		ag = bd
		aE = ca
		aF = eq
		goto a4
	}
	er = 4
	cg = bd
	ch = ca
	ci = o
	cj = U + cb + er
	ck = N
	cl = t
	cm = eq ^ -1 + ae
	cn = af + cb + er
	goto f
a5:
	es = 0
	be = ag
	bf = aE
	cc = bc + 4
	bg = aF ^ -1 + ae
	bh = b9
	goto n
a6:
	hd = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = hd
	ep = 4
	bd = ag + ep
	ca = aE + ep
	goto a7
a2:
	hf = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(be))) = hf
	et = 4
	bi = be + et
	bj = t + et
	goto a3
a8:
	fb = cq + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fb
	d8 = bp
	d9 = bl
	ea = cM
	eb = cL
	ec = cN
	ed = bq
	ee = bn
	ef = bo
	aC = fb
	goto aG
aR:
	eB = 1
	cu = ai<<(uint(eB)%32) | eB
	if cu < q {
		cs = ai
		ct = cu
		ez = cs
		ai = ct
		goto aQ
	}
	eC = ai
	eD = cu
	goto aS
aT:
	eF = cv
	goto aU
aW:
	if z == 0 {
		bk = x
		u = p
		cA = O
		P = q
		v = y
		goto a9
	}
	if z < 0 {
		d = x
		b = ah
		e = p
		f = O
		c = q
		g = y
		goto a
	}
	A = z << 2
	hm = base.B2i32(A == 0)
	if A == 0 {
		goto ba
	}
	base.MemoryCopy(m, O, p, A)
ba:
	if x != 0 {
		goto bb
	}
	cy = 0
bc:
	eL = y + A
	if y != 0 {
		goto bd
	}
	eM = 0
be:
	eN = p + A
	eO = O + A
	cz = q - z
	switch cz {
	case 0:
		goto Z
	case 1:
		a5 = cy
		dx = aG
		dy = eL
		bQ = eN
		a6 = eO
		a7 = co
		dz = aH
		goto d
	default:
		bk = cy
		u = eN
		cA = eO
		P = cz
		v = eM
	}
a9:
	hn = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = hn
	if bk != 0 {
		goto bf
	}
	aJ = aG
	w = 0
bg:
	Q = cA + 4
	V = co + -1
	if V != 0 {
		goto bh
	}
	d = w
	b = 0
	e = u
	f = Q
	c = P
	g = v
	goto a
aX:
	eJ = aI
	goto aY
aZ:
	eK = z
	goto a0
bb:
	if A == 0 {
		goto bi
	}
	base.MemoryCopy(m, x, y, A)
bi:
	cy = x + A
	goto bc
bd:
	eM = eL
	goto be
bf:
	ho = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ho
	eP = 4
	aJ = aG + eP
	w = bk + eP
	goto bg
bh:
	aj = aH + 4
	hp = *(*int32)(unsafe.Add(a, uint32(aj)))
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	hq = *(*int32)(unsafe.Add(a, uint32(L)))
	eQ = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, hp, cB, l0)
	a = m.M
	if !(0 <= eQ) {
		d = w
		b = ah
		e = u
		f = Q
		c = P
		g = v
		goto a
	}
	if eQ != 0 {
		goto bj
	}
	eR = 0
	e0 = eR
	e1 = eR
bk:
	B = e0
	aK = e1
bl:
	if B <= aK {
		goto bm
	}
	cG = (B-aK)>>1 + aK
	ht = *(*int32)(unsafe.Add(a, uint32(aj+cG<<2)))
	hu = *(*int32)(unsafe.Add(a, uint32(L)))
	cH = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, ht, cB, l0)
	a = m.M
	if cH != 0 {
		goto bn
	}
	e2 = cG
bo:
	e3 = 1
	if cH < e3 {
		goto bp
	}
	e4 = cG + e3
bq:
	if -1 < cH {
		B = e2
		aK = e4
		goto bl
	}
	d = w
	b = -1
	e = u
	f = Q
	c = P
	g = v
	goto a
bj:
	eS = 1
	if V < 2 {
		cF = eS
		eY = eS
		goto o
	}
	cC = 1
	cD = 0
	ak = cC
	eT = cD
br:
	hr = *(*int32)(unsafe.Add(a, uint32(aj+ak<<2)))
	hs = *(*int32)(unsafe.Add(a, uint32(L)))
	eU = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, hr, cB, l0)
	a = m.M
	if 0 <= eU {
		goto bs
	}
	d = w
	b = ah
	e = u
	f = Q
	c = P
	g = v
	goto a
o:
	if cF < V {
		goto bt
	}
	eZ = V
bu:
	e0 = eZ
	e1 = eY
	goto bk
bv:
	cF = eW
	eY = eX + 1
	goto o
bs:
	if eU != 0 {
		goto bw
	}
	eW = ak
	eX = eT
bx:
	goto bv
bw:
	eV = 1
	cE = ak<<(uint(eV)%32) | eV
	if cE < V {
		cC = cE
		cD = ak
		ak = cC
		eT = cD
		goto br
	}
	eW = cE
	eX = ak
	goto bx
bt:
	eZ = cF
	goto bu
bm:
	if B != 0 {
		goto by
	}
	e8 = 0
	bl = aJ
	bm = w
	cK = Q
	bn = V
	bo = aj
bz:
	hw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = hw
	if bm == 0 {
		bp = 0
		bq = v
		goto bA
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = hx
	e9 = 4
	bp = bm + e9
	bq = v + e9
bA:
	fa = 4
	cL = cK + fa
	cM = u + fa
	cN = P + -1
	if cN == 1 {
		gD = bp
		gE = bl
		gF = cM
		gG = cL
		gH = bq
		gI = bn
		gJ = bo
		goto g
	}
	if base.B2i32(6 < z)|e8 != 0 {
		x = bp
		aG = bl
		p = cM
		O = cL
		q = cN
		y = bq
		co = bn
		aH = bo
		cp = cq
		goto aN
	}
	goto a8
bn:
	e2 = B
	goto bo
bp:
	e4 = aK
	goto bq
by:
	if !(0 <= B) {
		d = w
		b = ah
		e = u
		f = Q
		c = P
		g = v
		goto a
	}
	C = B << 2
	hv = base.B2i32(C == 0)
	if C == 0 {
		goto bB
	}
	base.MemoryCopy(m, Q, aj, C)
bB:
	cI = 0
	if w == cI {
		cJ = cI
		goto bC
	}
	if C == 0 {
		goto bD
	}
	base.MemoryCopy(m, w, aJ, C)
bD:
	cJ = w + C
bC:
	e5 = Q + C
	e6 = V - B
	if e6 == 0 {
		d = cJ
		b = cI
		e = u
		f = e5
		c = P
		g = v
		goto a
	}
	if aJ != 0 {
		goto bE
	}
	e7 = 0
bF:
	e8 = base.B2i32(6 < uint32(B))
	bl = e7
	bm = cJ
	cK = e5
	bn = e6
	bo = aj + C
	goto bz
bE:
	e7 = aJ + C
	goto bF
bG:
	h7 = *(*int32)(unsafe.Add(a, _consts[3]))
	h8 = Fn1132(m, h7)
	a = m.M
	return -1
ab:
	ff = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fg = l0 + 12
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if fh == l0+540 {
		goto bH
	}
	Fn2365(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
bH:
	if ff != 0 {
		goto bI
	}
	fi = 536870911
bJ:
	if !(uint32(i) <= uint32(fi)) {
		hA = *(*int32)(unsafe.Add(a, _consts[3]))
		hB = Fn1132(m, hA)
		a = m.M
		return -1
	}
	fj = 0
	aL = Fn2362(m, i<<(uint(base.B2i32(ff != fj))%32)<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aL
	if aL == fj {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = i
	fk = l0 + 16
	hC = *(*int32)(unsafe.Add(a, uint32(fk)))
	if hC == 0 {
		cP = aL
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = aL + i<<2
	cP = aL
	goto j
bI:
	fi = 268435455
	goto bJ
ad:
	cQ = fm
	goto ae
ah:
	cU = fu
	goto ai
aj:
	hG = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = hG
	fv = -4
	cV = cQ + fv
	cW = cU + fv
	goto ak
al:
	fA = fw
	goto am
ap:
	fL = -1
	if fK < 0 {
		l = an
		h = fL
		r = W
		k = R
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(W))) = hL
	if an != 0 {
		goto bK
	}
	bt = 0
	cX = aO
bL:
	fN = W + -4
	fO = ao + -1
	if fO != 0 {
		goto bM
	}
	l = bt
	h = 0
	r = fN
	k = R
	goto c
bK:
	hM = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(an))) = hM
	fM = -4
	bt = an + fM
	cX = aO + fM
	goto bL
bM:
	fP = ap + -4
	if !(2 <= aN) {
		c6 = bt
		c7 = fN
		c8 = cX
		c9 = R
		da = X
		db = fO
		dc = fP
		dd = aq
		goto k
	}
	fQ = 0
	bu = fQ
	ar = bt
	aP = cX
	aQ = fQ
bN:
	cY = W + bu
	fR = cY + -4
	hN = *(*int32)(unsafe.Add(a, uint32(X)))
	cZ = fP + bu
	hO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hP = *(*int32)(unsafe.Add(a, uint32(aM)))
	fS = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, hN, hO, l0)
	a = m.M
	if fS == 0 {
		goto bO
	}
	if fS < 0 {
		goto Y
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = hQ
	if ar != 0 {
		goto bP
	}
	bv = 0
	c0 = aP
bQ:
	if ao+-2 == aQ {
		goto X
	}
	c1 = bu + -4
	fU = aQ + 1
	if aQ+2 < aN {
		bu = c1
		ar = bv
		aP = c0
		aQ = fU
		goto bN
	}
	fV = -4
	c6 = bv
	c7 = W + c1 + fV
	c8 = c0
	c9 = R
	da = X
	db = fU ^ -1 + ao
	dc = ap + c1 + fV
	dd = aq
	goto k
bO:
	fW = 0
	bw = ar
	bx = aP
	c2 = fR
	by = aQ ^ -1 + ao
	bz = cZ
	goto aq
bP:
	hR = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = hR
	fT = -4
	bv = ar + fT
	c0 = aP + fT
	goto bQ
ar:
	hT = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = hT
	fX = -4
	bA = bw + fX
	bB = aq + fX
	goto as
bR:
	gn = bE + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gn
	fB = a0
	fC = bN
	fD = bM
	fE = aZ
	fF = bK
	aN = gn
	fG = bO
	fH = dt
	fI = bL
	goto an
au:
	df = 1
	dg = 0
	as = df
	f3 = dg
bS:
	hW = *(*int32)(unsafe.Add(a, uint32(f1-as<<2)))
	hX = *(*int32)(unsafe.Add(a, uint32(aM)))
	f4 = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, de, hW, l0)
	a = m.M
	if f4 < 0 {
		l = D
		h = aU
		r = S
		k = E
		goto c
	}
	if f4 != 0 {
		goto bT
	}
	bF = as
	di = f3
	goto m
bU:
	bF = dh
	di = as
	goto m
bT:
	f5 = 1
	dh = as<<(uint(f5)%32) | f5
	if dh < j {
		df = dh
		dg = as
		as = df
		f3 = dg
		goto bS
	}
	goto bU
av:
	f6 = bF
	goto aw
ay:
	if F < 0 {
		l = D
		h = aU
		r = S
		k = E
		goto c
	}
	gc = j - F
	if j == F {
		bG = D
		dn = S
		at = aR
		bH = j
		au = bD
		goto bV
	}
	G = gc << 2
	gd = bD - G
	dl = S - G
	h0 = base.B2i32(G == 0)
	if G == 0 {
		goto bW
	}
	ge = 4
	base.MemoryCopy(m, dl+ge, gd+ge, G)
bW:
	if aR != 0 {
		goto bX
	}
	dm = 0
bY:
	if D != 0 {
		goto bZ
	}
	aW = 0
b0:
	if aW == 0 {
		goto p
	}
	if G == 0 {
		goto p
	}
	gf = 4
	base.MemoryCopy(m, aW+gf, dm+gf, G)
p:
	if F == 0 {
		goto b1
	}
	bG = aW
	dn = dl
	at = dm
	bH = F
	au = gd
bV:
	h1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = h1
	if bG != 0 {
		goto b2
	}
	av = 0
	aX = aT
b3:
	gh = -4
	bI = dn + gh
	do = aS + gh
	aw = E + -1
	if aw == 1 {
		gq = av
		gr = bI
		gs = at
		gt = do
		gu = bH
		gv = au
		gw = aX
		goto i
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = Fn1616(m, l0, h3, cS, aw, E+-2)
	a = m.M
	if 0 <= ax {
		goto b4
	}
	l = av
	h = aU
	r = bI
	k = aw
	goto c
az:
	ga = aV
	goto aA
aB:
	gb = F
	goto aC
q:
	h5 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = h5
	if bJ != 0 {
		goto b5
	}
	a0 = 0
	bM = at
b6:
	bN = ds + -4
	bO = bH + -1
	if bO == 0 {
		l = a0
		h = 0
		r = bN
		k = aZ
		goto c
	}
	dt = au + -4
	if 6 < gc {
		D = a0
		S = bN
		aR = bM
		E = aZ
		aS = bK
		bC = bE
		j = bO
		bD = dt
		aT = bL
		goto l
	}
	if 6 < gi {
		D = a0
		S = bN
		aR = bM
		E = aZ
		aS = bK
		bC = bE
		j = bO
		bD = dt
		aT = bL
		goto l
	}
	goto bR
b1:
	l = aW
	h = 0
	r = dl
	k = E
	goto c
bX:
	dm = aR - G
	goto bY
bZ:
	aW = D - G
	goto b0
b2:
	h2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = h2
	gg = -4
	av = bG + gg
	aX = aT + gg
	goto b3
b4:
	gi = aw - ax
	if aw == ax {
		bJ = av
		ds = bI
		aZ = aw
		bK = do
		bL = aX
		goto q
	}
	H = gi << 2
	dp = do - H
	dq = bI - H
	h4 = base.B2i32(H == 0)
	if H == 0 {
		goto b7
	}
	gj = 4
	base.MemoryCopy(m, dq+gj, dp+gj, H)
b7:
	gk = aX - H
	if aX != 0 {
		goto b8
	}
	dr = 0
b9:
	if av != 0 {
		goto ca
	}
	aY = 0
cb:
	if aY == 0 {
		goto r
	}
	if H == 0 {
		goto r
	}
	gl = 4
	base.MemoryCopy(m, aY+gl, dr+gl, H)
r:
	switch ax {
	case 0:
		goto cc
	case 1:
		a2 = aY
		a3 = dq
		du = at
		dv = gk
		bP = dp
		ay = bH
		dw = au
		goto e
	default:
		bJ = aY
		ds = dq
		aZ = ax
		bK = dp
		bL = dr
		goto q
	}
b8:
	dr = gk
	goto b9
ca:
	aY = av - H
	goto cb
cc:
	return ax
b5:
	h6 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h6
	gm = -4
	a0 = bJ + gm
	bM = at + gm
	goto b6
V:
	if a4 == 0 {
		goto cd
	}
	gz = gx << 2
	base.MemoryCopy(m, a2+gz, du+gz, a4)
cd:
	gA = ay << 2
	ie = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(a3-gA))) = ie
	gB = 0
	gC = a2 - gA
	if gC == gB {
		n = gB
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = ig
	return 0
H:
	if a8 == 0 {
		goto ce
	}
	base.MemoryCopy(m, a5, dx, a8)
ce:
	gK = a7 << 2
	ij = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(a6+gK))) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(a5+gK))) = ik
	return 0
}
func Fn3606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var gR, b, ah, co, gS, cp, H, cq, gT, cr, gU, gV, cs, ct, gW, cu int32
	var o, B, ai, C, cv, gX, cw, cx, cy, cz, i, gY, gZ, g0, g1, g2 int32
	var g3, a0, cA, a1, g4, g5, g6, cB, aj, ak, a2, a3, cC, g7, g8, cD int32
	var cE, cF, I, cG, a4, a5, g9, cH, a6, cI, cJ, J, ha, hb, al, D int32
	var cK, cL, cM, a7, cN, cO, hc, p, cP, hd, cQ, cR, E, q, cS, he int32
	var cT, cU, a8, r, cV, hf, cW, cX, a9, cY, cZ, c0, ba, hg, bb, c1 int32
	var am, c2, c3, c4, bc, c5, c6, c7, bd, hh, hi, hj, be, c8, bf, c9 int32
	var da, db, hk, dc, hl, hm, K, dd, an, de, df, dg, bg, ao, hn, ho int32
	var ap, hp, hq, aq, hr, hs, ar, dh, di, dj, L, dk, bh, ht, s, N int32
	var hu, hv, hw, hx, bi, hy, dl, dm, bj, dn, as, bk, at, F, bl, au int32
	var av, aw, do, hz, G, dp, dq, dr, ds, dt, du, dv, dw, bm, hA, dx int32
	var dy, dz, hB, hC, hD, hE, hF, hG, O, ax, bn, ay, az, aA, bo, dA int32
	var hH, hI, P, dB, bp, hJ, dC, dD, dE, hK, hL, Q, aB, bq, br, bs int32
	var aC, R, dF, bt, bu, bv, dG, S, dH, dI, dJ, hM, hN, hO, hP, dK int32
	var dL, hQ, hR, bw, aD, bx, by, bz, bA, dM, hS, hT, dN, dO, dP, hU int32
	var hV, hW, j, hX, dQ, bB, dR, dS, dT, hY, t, hZ, bC, bD, dU, dV int32
	var dW, dX, dY, dZ, bE, d0, d1, d2, d3, T, d4, k, h0, d5, bF, d6 int32
	var d7, d8, h1, u, h2, bG, bH, d9, ea, eb, ec, ed, ee, bI, ef, eg int32
	var eh, ei, U, ej, bJ, h3, ek, bK, el, em, en, V, h4, v, h5, bL int32
	var bM, eo, ep, eq, er, es, et, bN, eu, ev, ew, ex, W, ey, X, bO int32
	var w, h6, h7, aE, aF, h8, h9, ez, eA, bP, Y, eB, eC, eD, eE, eF int32
	var bQ, eG, ia, eH, ib, d, ic, Z, id, ie, ig, aG, ih, eI, eJ, eK int32
	var eL, ii, bR, bS, eM, ij, aH, eN, eO, ik, eP, aI, eQ, il, eR, im int32
	var eS, eT, eU, bT, eV, in, bU, aa, io, x, ip, bV, bW, eW, eX, eY int32
	var eZ, e0, e1, bX, e2, e3, e4, e5, ab, e6, iq, ir, is, it, iu, bY int32
	var e7, bZ, ac, iv, y, iw, b0, b1, e8, e9, fa, fb, fc, fd, b2, fe int32
	var ff, fg, fh, ad, fi, ix, iy, fj, iz, iA, aJ, aK, iB, iC, fk, fl int32
	var b3, ae, fm, fn, fo, fp, fq, b4, fr, iD, fs, iE, e, ft, fu, iF int32
	var iG, iH, iI, z, fv, iJ, fw, fx, fy, f, b5, iK, iL, fz, iM, iN int32
	var iO, iP, iQ, fA, fB, b6, iR, fC, fD, aL, iS, iT, iU, iV, aM, iW int32
	var iX, iY, aN, fE, iZ, fF, i0, fG, fH, i1, fI, i2, b7, i3, i4, i5 int32
	var b8, fJ, i6, b9, i7, i8, i9, ca, cb, fK, fL, fM, ja, fN, fO, jb int32
	var fP, fQ, jc, fR, cc, fS, jd, je, fT, cd, fU, fV, jf, ce, jg, jh int32
	var ji, cf, jj, jk, aO, jl, jm, jn, cg, fW, jo, fX, jp, fY, fZ, ch int32
	var jq, f0, f1, ci, f2, f3, jr, js, f4, f5, f6, jt, ju, jv, jw, aP int32
	var jx, jy, jz, cj, f7, jA, f8, jB, f9, ga, ck, jC, gb, gc, jD, jE int32
	var jF, jG, jH, gd, jI, ge, gf, jJ, jK, gg, jL, gh, af, jM, A, jN int32
	var cl, cm, gi, gj, gk, gl, gm, gn, cn, gp, gq, gr, gs, ag, gt, jO int32
	var jP, aQ, g, h, aR, gu, gv, gw, l, n, aS, gx, gy, aT, gz, gA int32
	var gB, gC, gD, gE, aU, gF, gG, aV, aW, gH, gI, c, aX, gJ, gK, aY int32
	var gL, gM, aZ, gN, gO int32
	var gP, gQ, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int64
	_ = hj
	gR = m.G0
	b = gR - 240
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	if ah == 0 {
		goto ap
	}
	co = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	if co < 1 {
		goto aq
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	cp = co
	H = gS
ar:
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cq+-263) < 3 {
		goto as
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cq<<3)+uint32(_consts[5])))
	if gT&8 == 0 {
		goto at
	}
as:
	cr = H + 4
	gU = *(*int32)(unsafe.Add(a, uint32(cr)))
	gV = *(*int32)(unsafe.Add(a, uint32(ah+gU<<2)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = gV
at:
	cs = H + 24
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct < 0 {
		goto au
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ah+ct<<2)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = gW
au:
	cu = cp + -1
	if cu != 0 {
		cp = cu
		H = H + 44
		goto ar
	}
aq:
	Fn2365(m, ah)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l4+24))) = 0
ap:
	o = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	if o < 1 {
		goto av
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	ai = 0
	C = B
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(C+4)))
	gX = *(*int32)(unsafe.Add(a, uint32(C)))
	switch gX + -257 {
	case 0:
		goto ax
	default:
	case 3:
		goto ay
	}
H:
	cy = ai + 1
	if o != cy {
		ai = cy
		C = C + 44
		goto aw
	}
	if o == 1 {
		cA = 0
		goto az
	}
	cz = 0
	i = B
aA:
	gY = *(*int32)(unsafe.Add(a, uint32(i)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY<<3)+uint32(_consts[5]))))
	if gZ&8 == 0 {
		goto aB
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(i+36))) = g0
aB:
	g1 = *(*int32)(unsafe.Add(a, uint32(i+44)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1<<3)+uint32(_consts[5]))))
	if g2&8 == 0 {
		goto aC
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(i+48)))
	*(*int32)(unsafe.Add(a, uint32(i+80))) = g3
aC:
	a0 = cz + 2
	if o&2147483646 != a0 {
		cz = a0
		i = i + 88
		goto aA
	}
	if o&1 == 0 {
		goto I
	}
	cA = a0
az:
	a1 = B + cA*44
	g4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4<<3)+uint32(_consts[5]))))
	if g5&8 == 0 {
		goto I
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	*(*int32)(unsafe.Add(a, uint32(a1+36))) = g6
I:
	cB = 0
	aj = cB
	ak = cB
J:
	a2 = B + aj*44
	*(*int32)(unsafe.Add(a, uint32(a2+40))) = ak
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if 65535 < a3 {
		goto aD
	}
	cC = 1
aE:
	g7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[6]))))
	cD = aj + 1
	if cD != o {
		aj = cD
		ak = ak + base.B2i32(16777215 < a3) + cC + base.B2i32(255 < a3) + g8
		goto J
	}
	cE = 0
	cF = cE
	I = B
	cG = o
	a4 = cE
aF:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[6]))))
	cH = I + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 65535 < a6 {
		goto aG
	}
	cI = 1
aH:
	cJ = cI + base.B2i32(16777215 < a6) + base.B2i32(255 < a6)
	J = cF + g9 + cJ
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(a5<<3)+uint32(_consts[5]))))
	if ha&8 == 0 {
		a7 = a4
		goto aI
	}
	hb = *(*int32)(unsafe.Add(a, uint32(I+36)))
	al = *(*int32)(unsafe.Add(a, uint32(B+hb*44+40)))
	if a5 == 66 {
		goto aJ
	}
	if al < J {
		goto aK
	}
	D = al - J
K:
	*(*int32)(unsafe.Add(a, uint32(cH))) = D
	cK = 1
	if 65535 < D {
		goto aL
	}
	cL = cK
aM:
	if cL+base.B2i32(16777215 < D)+base.B2i32(255 < D) == cJ {
		goto aN
	}
	cM = cK
aO:
	a7 = cM
aI:
	cN = cG + -1
	if cN != 0 {
		cF = J
		I = I + 44
		cG = cN
		a4 = a7
		goto aF
	}
	cO = 0
	if a7 != 0 {
		aj = cO
		ak = cO
		goto J
	}
av:
	gP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gP
	hc = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hc
	p = Fn2372(m, 145)
	a = m.M
	if p == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20154224
	cP = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < cP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = cP + 1
aQ:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 128
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(p+144))) = uint8(hd)
	cR = p
aR:
	E = cR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	if E == 0 {
		goto e
	}
	q = Fn2372(m, 49)
	a = m.M
	if q == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	cS = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < cS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = cS + 1
aU:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 32
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(q+48))) = uint8(he)
	cU = q
aV:
	a8 = cU
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	if a8 == 0 {
		goto L
	}
	r = Fn2372(m, 33)
	a = m.M
	if r == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20154224
	cV = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < cV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = cV + 1
aY:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 16
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(r+32))) = uint8(hf)
	cX = r
aZ:
	a9 = cX
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	if a9 == 0 {
		goto L
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	if cY < 1 {
		L = cY
		goto M
	}
	cZ = 0
	c0 = cZ
	ba = cZ
a1:
	hg = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	bb = hg + ba
	c1 = bb + 4
	am = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 65535 < am {
		goto a2
	}
	c2 = 1
a3:
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[6]))))
	bc = c2 + base.B2i32(16777215 < am) + base.B2i32(255 < am) + c4
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c6 = bc + c5
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bd = *(*int32)(unsafe.Add(a, uint32(c7+8)))
	hh = base.I32_div_s(bd, int32(2))
	if c6 < hh {
		K = am
		dd = c7
		an = c4
		de = c6
		df = c3
		dg = c5
		goto N
	}
	if bd < 1073741824 {
		goto a4
	}
	hi = *(*int32)(unsafe.Add(a, _consts[3]))
	hj = Fn1132(m, hi)
	a = m.M
	c = 0
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aX == 0 {
		goto m
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gJ {
		goto m
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gK
	if gK != 0 {
		goto m
	}
	Fn2144(m, aX)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aY == 0 {
		goto n
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gL {
		goto n
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gM
	if gM != 0 {
		goto n
	}
	Fn2144(m, aY)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aZ == 0 {
		goto o
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gN {
		goto o
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gO
	if gO != 0 {
		goto o
	}
	Fn2144(m, aZ)
	a = m.M
o:
	m.G0 = b + 240
	return c
ay:
	if ai < cv {
		goto a5
	}
	cx = 75
a6:
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	goto H
ax:
	if ai < cv {
		goto a7
	}
	cw = 74
a8:
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	goto H
a7:
	cw = 76
	goto a8
a5:
	cx = 76
	goto a6
aD:
	cC = 2
	goto aE
aG:
	cI = 2
	goto aH
aJ:
	D = J - al + -6
	goto K
aK:
	D = J - al
	goto K
aL:
	cL = 2
	goto aM
aN:
	cM = a4
	goto aO
aP:
	cQ = Fn4137(m)
	a = m.M
	if cQ != 0 {
		cR = cQ
		goto aR
	}
	E = 0
	goto aS
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aU == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gF {
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gG
	if gG != 0 {
		goto p
	}
	Fn2144(m, aU)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV != 0 {
		goto a9
	}
	c = 0
	goto a
aT:
	cT = Fn4137(m)
	a = m.M
	if cT != 0 {
		cU = cT
		goto aV
	}
	a8 = 0
	goto aW
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gD {
		goto e
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gE
	if gE != 0 {
		goto e
	}
	Fn2144(m, E)
	a = m.M
	goto e
aX:
	cW = Fn4137(m)
	a = m.M
	if cW != 0 {
		cX = cW
		goto aZ
	}
	a9 = 0
	goto a0
M:
	if L+-1 < 0 {
		Q = L
		goto q
	}
	dk = L
	bh = L*44 + 8
ba:
	ht = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	s = ht + bh
	N = s + -44
	hu = *(*int32)(unsafe.Add(a, uint32(N)))
	if hu != -2 {
		goto c
	}
	hv = *(*int32)(unsafe.Add(a, uint32(s+-40)))
	if hv != -2 {
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(s+-36)))
	if hw != -2 {
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(s+-32)))
	if hx != -2 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+-52)))
	hy = *(*int32)(unsafe.Add(a, uint32(bi<<3)+uint32(_consts[5])))
	if hy&8 != 0 {
		goto O
	}
	if uint32(bi+-103) < 2 {
		goto O
	}
	if bi != 33 {
		goto bb
	}
O:
	gQ = -1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(N))) = gQ
c:
	dl = dk + -1
	if 0 < dl {
		dk = dl
		bh = bh + -44
		goto ba
	}
	dm = l4 + 16
	bj = *(*int32)(unsafe.Add(a, uint32(dm)))
	if bj < 1 {
		Q = bj
		goto q
	}
	dn = 0
	as = -1
	bk = bj
	at = as
	F = dn
	bl = dn
	au = as
	av = as
	aw = as
bc:
	do = 8
	hz = *(*int32)(unsafe.Add(a, uint32(l4+do)))
	G = hz + bl*44
	dp = G + 20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = G + 16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = G + 12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = G + do
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if av != dw {
		goto r
	}
	if au != du {
		goto r
	}
	if at != ds {
		goto r
	}
	if aw == dq {
		O = bk
		ax = at
		bn = F
		ay = au
		az = av
		aA = aw
		goto P
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	if F != 0 {
		goto bd
	}
	O = bk
	ax = ds
	bn = 0
	ay = du
	az = dw
	aA = dq
P:
	bo = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if 65535 < bo {
		goto be
	}
	dA = 1
bf:
	hH = *(*int32)(unsafe.Add(a, uint32(G)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[6]))))
	P = bn + base.B2i32(16777215 < bo) + dA + base.B2i32(255 < bo) + hI
	dB = bl + 1
	if dB < O {
		bk = O
		at = ax
		F = P
		bl = dB
		au = ay
		av = az
		aw = aA
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	if P == 0 {
		Q = O
		goto q
	}
	if 9 <= P {
		goto bg
	}
	dD = P
bh:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = jZ
	dE = 0
	hK = Fn3607(m, b+68, b, dD)
	a = m.M
	if hK < dE {
		c = dE
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	Q = hL
q:
	if Q < 1 {
		goto Q
	}
	aB = -1
	bq = 0
	br = Q
	bs = bq
	aC = bq
	R = aB
	dF = bq
	bt = aB
	bu = aB
	bv = aB
bi:
	dG = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	S = dG + bs
	dH = S + 24
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI == R {
		bw = br
		aD = R
		bx = bt
		by = bu
		bz = bv
		goto bj
	}
	if R < 0 {
		dK = br
		dL = dI
		goto bk
	}
	dJ = 0
	hM = *(*int32)(unsafe.Add(a, uint32(dG+R*44+40)))
	hN = Fn3608(m, b+68, bu, aC, hM, bt, bv)
	a = m.M
	if hN < dJ {
		c = dJ
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	hP = *(*int32)(unsafe.Add(a, uint32(dH)))
	dK = hO
	dL = hP
bk:
	hQ = *(*int32)(unsafe.Add(a, uint32(S+32)))
	hR = *(*int32)(unsafe.Add(a, uint32(S+28)))
	bw = dK
	aD = dL
	bx = hR
	by = aC
	bz = hQ
bj:
	bA = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if 65535 < bA {
		goto bl
	}
	dM = 1
bm:
	hS = *(*int32)(unsafe.Add(a, uint32(S)))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+uint32(_consts[6]))))
	dN = aC + base.B2i32(16777215 < bA) + dM + base.B2i32(255 < bA) + hT
	dO = dF + 1
	if dO < bw {
		br = bw
		bs = bs + 44
		aC = dN
		R = aD
		dF = dO
		bt = bx
		bu = by
		bv = bz
		goto bi
	}
	dP = 0
	if aD < dP {
		goto Q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU+aD*44+40)))
	hW = Fn3608(m, b+68, by, dN, hV, bx, bz)
	a = m.M
	if hW < 0 {
		c = dP
		goto a
	}
Q:
	j = b + 76
	hX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dQ = Fn779(m, j, hX)
	a = m.M
	if -1 < dQ {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dS
	if dS != 0 {
		goto s
	}
	Fn2144(m, bB)
	a = m.M
s:
	if dQ < 0 {
		c = 0
		goto a
	}
	dT = 0
	hY = *(*int32)(unsafe.Add(a, uint32(j)))
	t = Fn3916(m, l1, hY, dT)
	a = m.M
	if t != 0 {
		goto bn
	}
	d4 = -1
bo:
	if d4 < 0 {
		c = dT
		goto a
	}
	k = b + 88
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d5 = Fn779(m, k, h0)
	a = m.M
	if -1 < d5 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d6 {
		goto t
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = d7
	if d7 != 0 {
		goto t
	}
	Fn2144(m, bF)
	a = m.M
t:
	if d5 < 0 {
		c = 0
		goto a
	}
	d8 = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(k)))
	u = Fn3916(m, l1, h1, d8)
	a = m.M
	if u != 0 {
		goto bp
	}
	ej = -1
bq:
	if ej < 0 {
		c = d8
		goto a
	}
	bJ = b + 68
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ek = Fn779(m, bJ, h3<<1)
	a = m.M
	if -1 < ek {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	el = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < el {
		goto u
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = em
	if em != 0 {
		goto u
	}
	Fn2144(m, bK)
	a = m.M
u:
	if ek < 0 {
		c = 0
		goto a
	}
	en = 0
	V = b + 68
	h4 = *(*int32)(unsafe.Add(a, uint32(V)))
	v = Fn3916(m, l1, h4, en)
	a = m.M
	if v != 0 {
		goto br
	}
	ey = -1
bs:
	if ey < 0 {
		c = en
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	bO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
	w = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	if w != 0 {
		goto bt
	}
	d = 20309452
v:
	if d == 0 {
		goto w
	}
	ic = Fn1785(m, bO, b+236, b+96, b+176, 0)
	a = m.M
	if ic == 0 {
		goto R
	}
bu:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if Z != 0 {
		goto bv
	}
	Fn4147(m, 16960771, 714)
	a = m.M
S:
	eP = -1
bw:
	aI = eP
T:
	if aI != -1 {
		goto U
	}
	eQ = 0
	il = *(*int32)(unsafe.Add(a, _consts[3]))
	eR = *(*int32)(unsafe.Add(a, uint32(il+88)))
	if eR == eQ {
		eS = eQ
		goto bx
	}
	im = *(*int32)(unsafe.Add(a, uint32(eR+4)))
	eS = im
bx:
	if eS == 0 {
		goto U
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eT {
		goto w
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eU
	if eU != 0 {
		goto w
	}
	Fn2144(m, d)
	a = m.M
w:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gw
	l = X
	n = gw
f:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aS == 0 {
		goto x
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gx {
		goto x
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gy
	if gy != 0 {
		goto x
	}
	Fn2144(m, aS)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aT == 0 {
		goto y
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gz {
		goto y
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA
	if gA != 0 {
		goto y
	}
	Fn2144(m, aT)
	a = m.M
y:
	if n == 0 {
		c = l
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gB {
		c = l
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gC
	if gC != 0 {
		c = l
		goto a
	}
	Fn2144(m, n)
	a = m.M
	c = l
	goto a
by:
	L = dj
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = de
	bg = dd + dg<<1
	ao = bg + 16
	switch an ^ -1 + bc {
	default:
		ar = ao
	case 1:
		aq = ao
		goto V
	case 2:
		ap = ao
		goto W
	case 3:
		goto bz
	}
bA:
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(ar+1))) = uint8(K)
	if an == 0 {
		goto X
	}
	dh = an << 1
	if dh == 0 {
		goto X
	}
	base.MemoryFill(m, ar+2, int32(0), dh)
X:
	di = c0 + 1
	dj = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	if di < dj {
		c0 = di
		ba = ba + 44
		goto a1
	}
	goto by
a2:
	c2 = 2
	goto a3
a4:
	be = b + 68
	c8 = Fn779(m, be, bd<<1)
	a = m.M
	if -1 < c8 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = da
	if da != 0 {
		goto z
	}
	Fn2144(m, bf)
	a = m.M
z:
	if c8 < 0 {
		c = 0
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hk = *(*int32)(unsafe.Add(a, uint32(c1)))
	dc = *(*int32)(unsafe.Add(a, uint32(bb)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[6]))))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = hk
	dd = hm
	an = hl
	de = db + bc
	df = dc
	dg = db
	goto N
V:
	hr = 67
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(hr)
	hs = int32(uint32(K) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aq+1))) = uint8(hs)
	ar = aq + 2
	goto bA
W:
	hp = 67
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(hp)
	hq = int32(uint32(K) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ap+1))) = uint8(hq)
	aq = ap + 2
	goto V
bz:
	hn = 67
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(hn)
	ho = int32(uint32(K) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bg+17))) = uint8(ho)
	ap = bg + 18
	goto W
bb:
	jQ = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(N))) = jR
	goto c
bd:
	if 9 <= F {
		goto bB
	}
	dy = F
bC:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jV
	dz = 0
	hB = Fn3607(m, b+68, b+32, dy)
	a = m.M
	if hB < dz {
		c = dz
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(dm)))
	hD = *(*int32)(unsafe.Add(a, uint32(dp)))
	hE = *(*int32)(unsafe.Add(a, uint32(dr)))
	hF = *(*int32)(unsafe.Add(a, uint32(dt)))
	hG = *(*int32)(unsafe.Add(a, uint32(dv)))
	O = hC
	ax = hE
	bn = 0
	ay = hF
	az = hG
	aA = hD
	goto P
bB:
	bm = F
bD:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jT
	hA = Fn3607(m, b+68, b+48, 8)
	a = m.M
	if -1 < hA {
		goto bE
	}
	c = 0
	goto a
bF:
	dy = dx
	goto bC
bE:
	dx = bm + -8
	if 16 < bm {
		bm = dx
		goto bD
	}
	goto bF
be:
	dA = 2
	goto bf
bg:
	bp = P
bG:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jX
	hJ = Fn3607(m, b+68, b+16, 8)
	a = m.M
	if -1 < hJ {
		goto bH
	}
	c = 0
	goto a
bI:
	dD = dC
	goto bh
bH:
	dC = bp + -8
	if 16 < bp {
		bp = dC
		goto bG
	}
	goto bI
bl:
	dM = 2
	goto bm
bn:
	hZ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if hZ != 20216096 {
		goto bJ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = *(*int32)(unsafe.Add(a, uint32(t+20)))
	dU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dU + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	dV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dW
	if dW != 0 {
		goto Y
	}
	Fn2144(m, bC)
	a = m.M
Y:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		T = dX
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ == 0 {
		d3 = t
		goto Z
	}
	T = dX
g:
	d4 = T
	goto bo
Z:
	Fn2144(m, d3)
	a = m.M
	T = 0
	goto g
bJ:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d1 {
		T = d0
		goto g
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d2
	if d2 != 0 {
		T = d0
		goto g
	}
	d3 = bE
	goto Z
bp:
	h2 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if h2 != 20216096 {
		goto bL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = *(*int32)(unsafe.Add(a, uint32(u+20)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d9 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d9 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	ea = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ea {
		goto aa
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eb
	if eb != 0 {
		goto aa
	}
	Fn2144(m, bG)
	a = m.M
aa:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ed {
		U = ec
		goto h
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ee
	if ee == 0 {
		ei = u
		goto ab
	}
	U = ec
h:
	ej = U
	goto bq
ab:
	Fn2144(m, ei)
	a = m.M
	U = 0
	goto h
bL:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	ef = 0
	eg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eg {
		U = ef
		goto h
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eh
	if eh != 0 {
		U = ef
		goto h
	}
	ei = bI
	goto ab
br:
	h5 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if h5 != 20216096 {
		goto bN
	}
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	bM = *(*int32)(unsafe.Add(a, uint32(v+20)))
	eo = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eo {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eo + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	ep = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ep {
		goto ac
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eq
	if eq != 0 {
		goto ac
	}
	Fn2144(m, bL)
	a = m.M
ac:
	er = 0
	es = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < es {
		W = er
		goto i
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = et
	if et == 0 {
		ex = v
		goto ad
	}
	W = er
i:
	ey = W
	goto bs
ad:
	Fn2144(m, ex)
	a = m.M
	W = 0
	goto i
bN:
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	eu = 0
	ev = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ev {
		W = eu
		goto i
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ew
	if ew != 0 {
		W = eu
		goto i
	}
	ex = bN
	goto ad
bt:
	if !(-1 < w) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto v
	}
	if 20 < uint32(w) {
		goto bP
	}
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = h7 + w<<3
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9])))
	if aF == h6 {
		goto ae
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9]))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10]))) = h9 + -1
	Fn2197(m, aF)
	a = m.M
	bP = aF
bQ:
	*(*int32)(unsafe.Add(a, uint32(bP+12))) = -1
	Y = bP
bR:
	eB = w << 2
	if eB == 0 {
		goto bS
	}
	base.MemoryFill(m, Y+16, int32(0), eB)
bS:
	eC = *(*int32)(unsafe.Add(a, _consts[8]))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+3836)))
	eE = eD + 4
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bQ = Y + -8
	*(*int32)(unsafe.Add(a, uint32(eF))) = bQ
	eG = Y + -4
	ia = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eF | ia&3
	eH = eC + 3824
	ib = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ib + 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eD
	*(*int32)(unsafe.Add(a, uint32(eE))) = bQ
	d = Y
	goto v
af:
	d = 0
	goto v
bT:
	eA = Fn4137(m)
	a = m.M
	if eA != 0 {
		Y = eA
		goto bR
	}
	goto af
ae:
	ez = Fn4222(m, 20216096, w)
	a = m.M
	if ez != 0 {
		bP = ez
		goto bQ
	}
	goto af
bP:
	if 536870907 < uint32(w) {
		goto bT
	}
	goto ae
R:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	bU = 0
	aa = b + 172
	io = *(*int32)(unsafe.Add(a, uint32(aa)))
	x = Fn3916(m, l1, io, bU)
	a = m.M
	if x != 0 {
		goto bU
	}
	e6 = -1
bV:
	if 0 <= e6 {
		goto bW
	}
	g = 0
	h = bU
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aR == 0 {
		l = g
		n = h
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gu {
		l = g
		n = h
		goto f
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gv
	if gv != 0 {
		l = g
		n = h
		goto f
	}
	Fn2144(m, aR)
	a = m.M
	l = g
	n = h
	goto f
U:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eV {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eV + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(d+16+aI<<2))) = bT
	in = Fn1785(m, bO, b+236, b+96, b+176, 0)
	a = m.M
	if in != 0 {
		goto bu
	}
	goto R
bv:
	id = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id+87))))
	if ie&1 == 0 {
		ig = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ig, 16951298)
		a = m.M
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if !(15 < uint32(aG)) {
		ih = *(*int32)(unsafe.Add(a, uint32(Z+12)))
		aI = ih * (1 - aG&3)
		goto T
	}
	eI = 3
	eJ = int32(uint32(aG) >> (uint(eI) % 32))
	eK = aG & eI
	eL = eJ<<2 + Z
	ii = *(*int32)(unsafe.Add(a, uint32(eL+8)))
	bR = ii
	bS = eL + 4
	eM = eJ + -1
bY:
	if 3 < uint32(bR) {
		goto A
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bS)))
	aH = ij | bR<<30
	eN = eM + -1
	if 0 < eN {
		bR = aH
		bS = bS + -4
		eM = eN
		goto bY
	}
	if aH < 0 {
		goto bZ
	}
	aI = aH * (1 - eK)
	goto T
A:
	ik = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ik, 16803312)
	a = m.M
	goto S
bZ:
	if uint32(eK) < 2 {
		goto A
	}
	eO = -2147483648
	if aH == eO {
		eP = eO
		goto bw
	}
	goto A
bW:
	if l2 == 0 {
		goto b0
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq+87))))
	if ir&2 != 0 {
		goto b1
	}
b0:
	Fn4147(m, 16960581, 3284)
	a = m.M
	bY = 0
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	e7 = 0
	if bY == e7 {
		g = e7
		h = bU
		goto d
	}
	bZ = 0
	ac = b + 168
	iv = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = Fn3916(m, l1, iv, bZ)
	a = m.M
	if y != 0 {
		goto b3
	}
	fi = -1
b4:
	if 0 <= fi {
		goto b5
	}
	g = 0
	h = bZ
	goto d
bU:
	ip = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ip != 20216096 {
		goto b6
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	bW = *(*int32)(unsafe.Add(a, uint32(x+20)))
	eW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eW {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eW + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW
	eX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eX {
		goto ag
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eY
	if eY != 0 {
		goto ag
	}
	Fn2144(m, bV)
	a = m.M
ag:
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e0 {
		ab = eZ
		goto j
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e1
	if e1 == 0 {
		e5 = x
		goto ah
	}
	ab = eZ
j:
	e6 = ab
	goto bV
ah:
	Fn2144(m, e5)
	a = m.M
	ab = 0
	goto j
b6:
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e3 {
		ab = e2
		goto j
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e4
	if e4 != 0 {
		ab = e2
		goto j
	}
	e5 = bX
	goto ah
b1:
	is = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	it = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	iu = Fn2575(m, is, it)
	a = m.M
	bY = iu
	goto b2
b5:
	ix = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	iy = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	fj = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if l5 != 0 {
		goto b8
	}
	e = 20309452
B:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	ft = 0
	if e == ft {
		g = ft
		h = bZ
		goto d
	}
	fu = 0
	if -1 < l5 {
		goto b9
	}
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, iG, 16907759)
	a = m.M
	f = iF
C:
	if f == 0 {
		g = fu
		h = fu
		goto d
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b5
	iK = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(iK)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967295
	iL = 12
	*(*uint8)(unsafe.Add(a, uint32(b)+212)) = uint8(iL)
	fz = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(l6)>>3) & fz
	iM = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(iM)
	iN = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(iN)
	iO = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iQ
	fA = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = int32(uint32(l6)>>(uint(fA)%32)) & fz
	fB = b5
	b6 = b5
ca:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fC = b + 176 + b6<<3
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	if fD < 0 {
		goto cb
	}
	aL = fD + fB
cc:
	if aL <= iR {
		goto ai
	}
cd:
	iS = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	iT = Fn1785(m, iS, b+228, b+236, b+232, 0)
	a = m.M
	if iT == 0 {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	iV = m.G0
	aM = iV - 16
	m.G0 = aM
	iW = Fn1653(m, iU, aM+12)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if iX == 0 {
		aN = iW
		goto ce
	}
	iY = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, iY, 16791302)
	a = m.M
	aN = -1
ce:
	m.G0 = aM + 16
	if aN != -1 {
		goto cf
	}
	fE = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[3]))
	fF = *(*int32)(unsafe.Add(a, uint32(iZ+88)))
	if fF == fE {
		fG = fE
		goto cg
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(fF+4)))
	fG = i0
cg:
	if fG != 0 {
		goto b
	}
cf:
	fH = 4
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(fC+fH))))
	fI = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b7 = *(*int32)(unsafe.Add(a, uint32(fI+fH)))
	if b7 == 20193232 {
		goto D
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b7+84)))
	if i3&536870912 != 0 {
		goto D
	}
	i4 = Fn2627(m, b7, 20193232)
	a = m.M
	if i4 != 0 {
		goto D
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	b8 = -1
ch:
	if b8 < 0 {
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b9 = *(*int32)(unsafe.Add(a, uint32(fJ+4)))
	if b9 == 20193232 {
		goto E
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b9+84)))
	if i7&536870912 != 0 {
		goto E
	}
	i8 = Fn2627(m, b9, 20193232)
	a = m.M
	if i8 != 0 {
		goto E
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	ca = -1
ci:
	if ca < 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b8 != 0 {
		goto cj
	}
	fK = 32
ck:
	fL = fK | i1
	if ca != 0 {
		goto cl
	}
	fM = fL
cm:
	ja = fM & 255
	fN = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fN {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fN + 1
cn:
	fO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aN<<2+fO))) = cb
	*(*uint8)(unsafe.Add(a, uint32(f+aN+fO))) = uint8(ja)
	jb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if jb < aL {
		goto cd
	}
ai:
	fP = b6 + 1
	if fP != 6 {
		fB = aL
		b6 = fP
		goto ca
	}
	fQ = l0 + 16
	jc = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(jc+8)))
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cc
	fS = l0 + 20
	jd = *(*int32)(unsafe.Add(a, uint32(fS)))
	je = Fn1785(m, jd, b+228, b+236, b+232, cc)
	a = m.M
	if je == 0 {
		f4 = cc
		goto co
	}
	fT = 0
	cd = fT
	fU = fT
cp:
	fV = *(*int32)(unsafe.Add(a, uint32(fQ)))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ce = *(*int32)(unsafe.Add(a, uint32(fV+4)))
	if ce == 20193232 {
		goto F
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ce+84)))
	if jg&536870912 != 0 {
		goto F
	}
	jh = Fn2627(m, ce, 20193232)
	a = m.M
	if jh != 0 {
		goto F
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	cf = -1
cq:
	if cf < 0 {
		goto b
	}
	if cf == 0 {
		goto cr
	}
	ci = cd + 1
cs:
	f2 = 0
	f3 = f2 - ci
	jr = *(*int32)(unsafe.Add(a, uint32(fS)))
	js = Fn1785(m, jr, b+228, b+236, b+232, f2)
	a = m.M
	if js != 0 {
		cd = ci
		fU = f3
		goto cp
	}
	f4 = f3
co:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f5
	f6 = l0 + 24
	jt = *(*int32)(unsafe.Add(a, uint32(f6)))
	ju = Fn1785(m, jt, b+228, b+236, b+232, f5)
	a = m.M
	if ju == 0 {
		goto ct
	}
cu:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	jw = m.G0
	aP = jw - 16
	m.G0 = aP
	jx = Fn1653(m, jv, aP+12)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if jy == 0 {
		cj = jx
		goto cv
	}
	jz = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, jz, 16791302)
	a = m.M
	cj = -1
cv:
	m.G0 = aP + 16
	if cj != -1 {
		goto cw
	}
	f7 = 0
	jA = *(*int32)(unsafe.Add(a, _consts[3]))
	f8 = *(*int32)(unsafe.Add(a, uint32(jA+88)))
	if f8 == f7 {
		f9 = f7
		goto cx
	}
	jB = *(*int32)(unsafe.Add(a, uint32(f8+4)))
	f9 = jB
cx:
	if f9 != 0 {
		goto b
	}
cw:
	ga = f4 + fR + cj
	ck = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jC = 128
	gb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gb {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gb + 1
cy:
	gc = 16
	*(*int32)(unsafe.Add(a, uint32(e+ga<<2+gc))) = ck
	*(*uint8)(unsafe.Add(a, uint32(f+ga+gc))) = uint8(jC)
	jD = *(*int32)(unsafe.Add(a, uint32(f6)))
	jE = Fn1785(m, jD, b+228, b+236, b+232, 0)
	a = m.M
	if jE != 0 {
		goto cu
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l6
	jF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jH
	gd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gd
	jI = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jI
	ge = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ge != 0 {
		goto cz
	}
	gf = gd
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gf
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iy + fj
	jK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jK
	gg = 0
	jL = Fn919(m, b+96)
	a = m.M
	if jL < gg {
		aQ = gg
		goto G
	}
	gh = 0
	af = b + 164
	jM = *(*int32)(unsafe.Add(a, uint32(af)))
	A = Fn3916(m, l1, jM, gh)
	a = m.M
	if A != 0 {
		goto cB
	}
	gt = -1
cC:
	if gt < 0 {
		aQ = gh
		goto G
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jO
	jP = Fn921(m, b+96)
	a = m.M
	aQ = jP
G:
	g = aQ
	h = f
	goto d
b3:
	iw = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if iw != 20216096 {
		goto cD
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b1 = *(*int32)(unsafe.Add(a, uint32(y+20)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e8 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = e8 + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	e9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e9 {
		goto aj
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = fa
	if fa != 0 {
		goto aj
	}
	Fn2144(m, b0)
	a = m.M
aj:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fc {
		ad = fb
		goto k
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fd
	if fd == 0 {
		fh = y
		goto ak
	}
	ad = fb
k:
	fi = ad
	goto b4
ak:
	Fn2144(m, fh)
	a = m.M
	ad = 0
	goto k
cD:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	fe = 0
	ff = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ff {
		ad = fe
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fg
	if fg != 0 {
		ad = fe
		goto k
	}
	fh = b2
	goto ak
b8:
	if !(-1 < l5) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto B
	}
	if 20 < uint32(l5) {
		goto cF
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = iA + l5<<3
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9])))
	if aK == iz {
		goto al
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9]))) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10]))) = iC + -1
	Fn2197(m, aK)
	a = m.M
	b3 = aK
cG:
	*(*int32)(unsafe.Add(a, uint32(b3+12))) = -1
	ae = b3
cH:
	fm = l5 << 2
	if fm == 0 {
		goto cI
	}
	base.MemoryFill(m, ae+16, int32(0), fm)
cI:
	fn = *(*int32)(unsafe.Add(a, _consts[8]))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+3836)))
	fp = fo + 4
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	b4 = ae + -8
	*(*int32)(unsafe.Add(a, uint32(fq))) = b4
	fr = ae + -4
	iD = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq | iD&3
	fs = fn + 3824
	iE = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = iE + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fo
	*(*int32)(unsafe.Add(a, uint32(fp))) = b4
	e = ae
	goto B
am:
	e = 0
	goto B
cJ:
	fl = Fn4137(m)
	a = m.M
	if fl != 0 {
		ae = fl
		goto cH
	}
	goto am
al:
	fk = Fn4222(m, 20216096, l5)
	a = m.M
	if fk != 0 {
		b3 = fk
		goto cG
	}
	goto am
cF:
	if 536870907 < uint32(l5) {
		goto cJ
	}
	goto al
b9:
	if l5 == 0 {
		f = 20268832
		goto C
	}
	if !(uint32(l5) < 2147483631) {
		iH = 0
		iI = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, iI, 16928966)
		a = m.M
		f = iH
		goto C
	}
	z = Fn2372(m, l5+17)
	a = m.M
	if z == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20154224
	fv = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < fv {
		goto cL
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = fv + 1
cL:
	Fn2197(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(z+8))) = l5
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(z+l5+16))) = uint8(iJ)
	fx = z
cM:
	fy = fx
cN:
	f = fy
	goto C
cK:
	fw = Fn4137(m)
	a = m.M
	if fw != 0 {
		fx = fw
		goto cM
	}
	fy = 0
	goto cN
b:
	aQ = 0
	goto G
cb:
	aL = 2147483647
	goto cc
D:
	i5 = Fn1831(m, fI, i2)
	a = m.M
	b8 = i5
	goto ch
E:
	i9 = Fn1831(m, fJ, i6)
	a = m.M
	ca = i9
	goto ci
cj:
	fK = 48
	goto ck
cl:
	fM = fL | 64
	goto cm
F:
	ji = Fn1831(m, fV, jf)
	a = m.M
	cf = ji
	goto cq
cr:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	jk = m.G0
	aO = jk - 16
	m.G0 = aO
	jl = Fn1653(m, jj, aO+12)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if jm == 0 {
		cg = jl
		goto cO
	}
	jn = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, jn, 16791302)
	a = m.M
	cg = -1
cO:
	m.G0 = aO + 16
	if cg != -1 {
		goto cP
	}
	fW = 0
	jo = *(*int32)(unsafe.Add(a, _consts[3]))
	fX = *(*int32)(unsafe.Add(a, uint32(jo+88)))
	if fX == fW {
		fY = fW
		goto cQ
	}
	jp = *(*int32)(unsafe.Add(a, uint32(fX+4)))
	fY = jp
cQ:
	if fY != 0 {
		goto b
	}
cP:
	fZ = fU + fR + cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jq = 64
	f0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = f0 + 1
cR:
	f1 = 16
	*(*int32)(unsafe.Add(a, uint32(e+fZ<<2+f1))) = ch
	*(*uint8)(unsafe.Add(a, uint32(f+fZ+f1))) = uint8(jq)
	ci = cd
	goto cs
cz:
	gf = ge
	goto cA
cB:
	jN = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if jN != 20216096 {
		goto cS
	}
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	cm = *(*int32)(unsafe.Add(a, uint32(A+20)))
	gi = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gi {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gi + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	gj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gj {
		goto an
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gk
	if gk != 0 {
		goto an
	}
	Fn2144(m, cl)
	a = m.M
an:
	gl = 0
	gm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gm {
		ag = gl
		goto l
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gn
	if gn == 0 {
		gs = A
		goto ao
	}
	ag = gl
l:
	gt = ag
	goto cC
ao:
	Fn2144(m, gs)
	a = m.M
	ag = 0
	goto l
cS:
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	gp = 0
	gq = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gq {
		ag = gp
		goto l
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gr
	if gr != 0 {
		ag = gp
		goto l
	}
	gs = cn
	goto ao
a9:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	gH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gH {
		c = aW
		goto a
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gI
	if gI != 0 {
		c = aW
		goto a
	}
	Fn2144(m, aV)
	a = m.M
	c = aW
	goto a
}
func Fn4183(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, ak, bD, al, bE, bF, am, bG, bH, fl, fm, bI, bJ, an, bK, bL int32
	var o, v, fn, fo, ao, bM, fp, fq, ap, bN, aq, ar, z, Q, bO, bP int32
	var fr, as, R, at, S, au, av, bQ, aw, bR, T, ax, ay, fs, az, aA int32
	var aB, ft, bS, d, c, n, e, fu, A, b, w, aC, bT, bU, fv, fw int32
	var bV, bW, bX, aD, bY, aE, bZ, aF, b0, b1, fx, fy, b2, b3, b4, aG int32
	var b5, aH, b6, b7, b8, aI, b9, I, aJ, aK, ca, cb, aL, cc, aM, cd int32
	var C, ce, cf, U, cg, fz, fA, ch, fB, fC, aN, ci, cj, fD, fE, ck int32
	var fF, fG, J, cl, cm, aO, V, cn, co, fH, fI, cp, fJ, fK, aP, cq int32
	var cr, fL, fM, cs, fN, fO, ct, cu, aQ, cv, aR, cw, W, cx, aS, X int32
	var cy, cz, fP, fQ, cA, fR, fS, aT, cB, cC, fT, fU, cD, fV, fW, K int32
	var cE, aU, Y, cF, cG, fX, fY, cH, fZ, f0, aV, cI, cJ, f1, f2, cK int32
	var f3, f4, cL, cM, aW, cN, aX, cO, cP, cQ, cR, cS, h, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, r, c6, aY, aZ, Z, aa int32
	var a0, c7, c8, a1, c9, a2, ab, da, db, dc, f, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, p, dq, dr, ds, a3, dt, a4, du int32
	var dv, dw, dx, dy, a5, dz, a6, dA, dB, dC, dD, a7, dE, a8, dF, dG int32
	var dH, dI, f5, dJ, dK, dL, a9, dM, ba, dN, dO, L, dP, dQ, bb, dR int32
	var D, N, dS, bc, dT, dU, bd, dV, be, dW, dX, dY, dZ, d0, bf, d1 int32
	var O, bg, d2, d3, bh, d4, bi, d5, d6, d7, d8, f6, d9, ea, eb, ec int32
	var bj, ed, bk, ee, ef, g, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, q, et, eu, f7, ev, ew, ex, f8, f9, bl, ey, bm, ez int32
	var ac, eA, eB, eC, bn, ad, ae, bo, bp, eD, eE, bq, eF, br, af, eG int32
	var eH, i, j, k, l, bs, ga, eI, bt, eJ, t, gb, gc, u, gd, ge int32
	var E, F, B, G, eK, eL, eM, gf, x, y, H, P, ag, eN, eO, eP int32
	var gg, gh, eQ, eR, gi, gj, bu, eS, eT, eU, gk, gl, ah, bv, ai, eV int32
	var gm, gn, eW, gp, eX, gq, gr, eY, gs, eZ, bw, bx, gt, gu, e0, gv int32
	var e1, by, bz, e2, e3, e4, e5, bA, bB, bC, gw, gx int32
	var s, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, gy int64
	var gz, gA, gB, gC, gD, gE, fk int64
	_, _, _, _ = fo, gc, ge, gx
	if l0 == 0 {
		goto z
	}
	aj = 0
	ak = l0
A:
	bD = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	if bD < aj {
		goto B
	}
	al = bD
C:
	bE = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if bE != 0 {
		aj = al
		ak = bE
		goto A
	}
	bF = Fn2362(m, al)
	a = m.M
	if bF == 0 {
		goto r
	}
	am = l0
	bG = 0
D:
	bH = am + 48
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	fm = fl & 253
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(fm)
	bI = bG + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(am+16)))
	if bJ != 0 {
		am = bJ
		bG = bI
		goto D
	}
	bL = bI
	o = bF
E:
	v = Fn2362(m, bL)
	a = m.M
	if v != 0 {
		goto F
	}
	fn = *(*int32)(unsafe.Add(a, _consts[3]))
	fo = Fn1132(m, fn)
	a = m.M
	bA = -1
	bB = o
	bC = v
s:
	Fn2365(m, bB)
	a = m.M
	Fn2365(m, bC)
	a = m.M
	return bA
r:
	gw = *(*int32)(unsafe.Add(a, _consts[3]))
	gx = Fn1132(m, gw)
	a = m.M
	return -1
z:
	an = 0
	bK = Fn2362(m, an)
	a = m.M
	if bK == an {
		goto r
	}
	bL = an
	o = bK
	goto E
B:
	al = aj
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = l0
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = ao
	bM = l0 + 48
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	fq = fp | 2
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(fq)
	ap = ao
	bN = v + 4
	aq = ao
G:
	ar = bN + -4
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	Q = z + 20
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bO == 0 {
		goto H
	}
	base.MemoryFill(m, o, int32(0), bO)
H:
	bP = z + 44
	fr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1 <= fr {
		goto I
	}
	az = 0
	aA = ap
	aB = aq
J:
	ft = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1 <= ft {
		goto K
	}
	E = az
	F = aA
	B = ar
	G = aB
j:
	eK = *(*int32)(unsafe.Add(a, uint32(z+16)))
	eL = eK + 48
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if eM&2 != 0 {
		x = E
		y = F
		H = B
		P = G
		goto k
	}
	gf = eM | 2
	*(*uint8)(unsafe.Add(a, uint32(eL))) = uint8(gf)
	*(*int32)(unsafe.Add(a, uint32(B))) = eK
	x = E
	y = F
	H = B + 4
	P = G
k:
	if x < 1 {
		goto m
	}
	if x == 1 {
		eS = 0
		goto L
	}
	ag = y
	eN = 0
M:
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eO == -1 {
		goto N
	}
	eP = o + eO
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	gh = gg | 4
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(gh)
N:
	eQ = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if eQ == -1 {
		goto O
	}
	eR = o + eQ
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	gj = gi | 4
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(gj)
O:
	bu = eN + 2
	if x&2147483646 != bu {
		ag = ag + 16
		eN = bu
		goto M
	}
	if x&1 == 0 {
		goto m
	}
	eS = bu
L:
	eT = *(*int32)(unsafe.Add(a, uint32(y+eS<<3)))
	if eT == -1 {
		goto m
	}
	eU = o + eT
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	gl = gk | 4
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(gl)
m:
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ah < 1 {
		goto l
	}
	if ah == 1 {
		bx = 0
		goto P
	}
	bv = 0
	ai = 32
Q:
	eV = o + bv
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if gm != 0 {
		goto t
	}
	gn = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eW = gn + ai + -32
	gp = *(*int32)(unsafe.Add(a, uint32(eW)))
	switch gp + -83 {
	case 0:
		eX = 85
		goto u
	default:
	case 5:
		goto R
	}
t:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(eV+1))))
	if gq != 0 {
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eY = gr + ai
	gs = *(*int32)(unsafe.Add(a, uint32(eY)))
	switch gs + -83 {
	case 0:
		eZ = 85
		goto w
	default:
	case 5:
		goto S
	}
v:
	bw = bv + 2
	if ah&2147483646 != bw {
		bv = bw
		ai = ai + 64
		goto Q
	}
	if ah&1 == 0 {
		goto l
	}
	bx = bw
P:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(o+bx))))
	if gt != 0 {
		goto l
	}
	gu = *(*int32)(unsafe.Add(a, uint32(z+12)))
	e0 = gu + bx<<5
	gv = *(*int32)(unsafe.Add(a, uint32(e0)))
	switch gv + -83 {
	case 0:
		e1 = 85
		goto x
	default:
	case 5:
		goto T
	}
l:
	if H != v {
		ap = y
		bN = H
		aq = P
		goto G
	}
	by = 0
	bz = y
U:
	if bz == 0 {
		bA = by
		bB = o
		bC = v
		goto s
	}
	e2 = bz
	e3 = by
	e4 = o
	e5 = v
V:
	Fn2365(m, e2)
	a = m.M
	bA = e3
	bB = e4
	bC = e5
	goto s
y:
	switch bt + -257 {
	case 0, 3:
		x = i
		y = j
		H = k
		P = l
		goto k
	case 1, 2:
		E = i
		F = j
		B = k
		G = l
		goto j
	default:
	}
	if bt == 33 {
		x = i
		y = j
		H = k
		P = l
		goto k
	}
	E = i
	F = j
	B = k
	G = l
	goto j
h:
	gd = *(*int32)(unsafe.Add(a, _consts[3]))
	ge = Fn1132(m, gd)
	a = m.M
	e2 = u
	e3 = -1
	e4 = o
	e5 = v
	goto V
i:
	gb = *(*int32)(unsafe.Add(a, _consts[3]))
	gc = Fn1132(m, gb)
	a = m.M
	by = -1
	bz = t
	goto U
I:
	as = 0
	R = as
	at = as
	S = ap
	au = aq
	av = as
W:
	if at == au {
		goto X
	}
	T = S
	ax = au
Y:
	*(*int64)(unsafe.Add(a, uint32(T+av))) = -1
	ay = at + 1
	fs = *(*int32)(unsafe.Add(a, uint32(bP)))
	if ay < fs {
		R = R + 2
		at = ay
		S = T
		au = ax
		av = av + 8
		goto W
	}
	az = ay
	aA = T
	aB = ax
	goto J
X:
	bQ = 32
	if bQ < R {
		goto Z
	}
	aw = bQ
aa:
	bR = Fn2364(m, S, aw<<3)
	a = m.M
	if bR == 0 {
		t = S
		goto i
	}
	T = bR
	ax = aw
	goto Y
Z:
	aw = R
	goto aa
K:
	bS = z + 12
	d = az
	c = aA
	n = ar
	e = aB
	s = 0
ab:
	fu = *(*int32)(unsafe.Add(a, uint32(bS)))
	A = fu + base.I32_wrap_i64(s)<<5
	b = *(*int32)(unsafe.Add(a, uint32(A+4)))
	w = *(*int32)(unsafe.Add(a, uint32(A)))
	switch w + -6 {
	case 0:
		goto ac
	default:
	case 4:
		goto ad
	case 6, 9, 10, 16, 17, 18, 35, 64, 65:
		goto ae
	case 24, 88:
		goto af
	case 51:
		goto ag
	case 55:
		goto ah
	case 58, 59, 71, 72, 91, 98, 100, 102:
		goto ai
	case 62:
		goto aj
	case 73, 89:
		goto ak
	case 77:
		goto al
	case 78:
		goto am
	case 82:
		goto an
	case 99:
		goto ao
	case 101:
		goto ap
	case 105:
		goto aq
	case 106:
		goto ar
	case 107:
		goto as
	case 110:
		goto at
	}
	switch w {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		ef = 0
		goto au
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto av
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto aw
	case 4, 7, 35, 151, 152, 153, 251:
		goto ax
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto ay
	case 41:
		goto az
	case 43:
		goto aA
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto aB
	case 45:
		goto aC
	case 50:
		goto aD
	case 53:
		goto aE
	case 64:
		goto aF
	case 65:
		goto aG
	case 77:
		goto aH
	case 78:
		goto aI
	case 97:
		goto aJ
	case 104:
		goto aK
	case 106:
		goto aL
	case 108:
		goto aM
	default:
	case 144:
		goto aN
	case 145:
		goto aO
	case 146:
		goto aP
	case 147:
		goto aQ
	case 148:
		goto aR
	case 149:
		goto aS
	case 150:
		goto aT
	case 154:
		goto aU
	case 155:
		goto aV
	case 156:
		goto aW
	case 159:
		goto aX
	case 160:
		goto aY
	case 161:
		goto aZ
	case 162:
		goto a0
	case 163:
		goto a1
	case 164:
		goto a2
	case 165:
		goto a3
	case 249:
		goto a4
	case 250:
		goto a5
	}
	ef = -1
au:
	g = ef
a:
	switch w {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		es = 0
		goto a6
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto a7
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto a8
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto a9
	case 41:
		goto ba
	case 57:
		goto bb
	case 64:
		goto bc
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto bd
	case 79:
		goto be
	case 91:
		goto bf
	case 95:
		goto bg
	case 117:
		goto bh
	default:
	case 183:
		goto bi
	case 184:
		goto bj
	case 186:
		goto bk
	case 190:
		goto bl
	case 194:
		goto bm
	case 195:
		goto bn
	case 196:
		goto bo
	case 197:
		goto bp
	case 248:
		goto bq
	}
	es = -1
a6:
	q = es
e:
	et = *(*int32)(unsafe.Add(a, uint32(A)))
	eu = et + -263
	if uint32(eu) < 3 {
		goto br
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(et<<3)+uint32(_consts[5])))
	if f7&8 == 0 {
		bm = n
		goto bs
	}
br:
	ev = *(*int32)(unsafe.Add(a, uint32(A+24)))
	ew = ev + 48
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if ex&2 != 0 {
		bl = n
		ey = eu
		goto bt
	}
	f8 = ex | 2
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	bl = n + 4
	ey = f9 + -263
bt:
	if uint32(ey) < 3 {
		i = d
		j = c
		k = bl
		l = e
		goto d
	}
	bm = bl
bs:
	ez = 0
	if ez < g {
		goto bu
	}
	ac = ez
bv:
	eA = d - ac
	if 1 <= q {
		goto bw
	}
	i = eA
	j = c
	k = bm
	l = e
d:
	fk = s + 1
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fk < base.I64_extend_i32_s(bs) {
		d = i
		c = j
		n = k
		e = l
		s = fk
		goto ab
	}
	if bs < 1 {
		E = i
		F = j
		B = k
		G = l
		goto j
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bS)))
	eI = ga + bs<<5 + -32
	if eI == 0 {
		E = i
		F = j
		B = k
		G = l
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = bt + -74
	if 30 < uint32(eJ) {
		goto y
	}
	if int32(1)<<(uint(eJ)%32)&1610612743 == 0 {
		goto y
	}
	x = i
	y = j
	H = k
	P = l
	goto k
ao:
	d6 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	d7 = d6 + 48
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if d8&2 != 0 {
		d9 = n
		goto bx
	}
	f6 = d8 | 2
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(n))) = d6
	d9 = n + 4
bx:
	ea = d + -1
	if ea == e {
		goto by
	}
	bk = c
	ee = e
bz:
	*(*int64)(unsafe.Add(a, uint32(bk+ea<<3))) = s | -4294967296
	i = d
	j = bk
	k = d9
	l = ee
	goto d
af:
	dX = d + -1
	dY = dX << 3
	gE = *(*int64)(unsafe.Add(a, uint32(c+dY)))
	if dX == e {
		goto bA
	}
	O = c
	bg = e
bB:
	*(*int64)(unsafe.Add(a, uint32(O+dY))) = s | -4294967296
	if d == bg {
		goto bC
	}
	bi = O
	d5 = bg
bD:
	*(*int64)(unsafe.Add(a, uint32(bi+d<<3))) = gE
	i = d + 1
	j = bi
	k = n
	l = d5
	goto d
ak:
	dO = d + -1
	gD = *(*int64)(unsafe.Add(a, uint32(c+dO<<3)))
	if w == 95 {
		goto bE
	}
	L = dO
bF:
	if L == e {
		goto bG
	}
	D = c
	N = e
bH:
	*(*int64)(unsafe.Add(a, uint32(D+L<<3))) = s | -4294967296
	dS = 1
	bc = L + dS
	if b&dS != 0 {
		goto bI
	}
	i = bc
	j = D
	k = n
	l = N
	goto d
aj:
	dG = *(*int32)(unsafe.Add(a, uint32(A+24)))
	dH = dG + 48
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if dI&2 != 0 {
		dJ = n
		goto bJ
	}
	f5 = dI | 2
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	dJ = n + 4
bJ:
	if d == e {
		goto bK
	}
	ba = c
	dN = e
bL:
	*(*int64)(unsafe.Add(a, uint32(ba+d<<3))) = s | -4294967296
	i = d + 1
	j = ba
	k = dJ
	l = dN
	goto d
ac:
	dB = d + -1
	if dB == e {
		goto bM
	}
	a8 = c
	dF = e
bN:
	*(*int64)(unsafe.Add(a, uint32(a8+dB<<3))) = s | -4294967296
	i = d
	j = a8
	k = n
	l = dF
	goto d
ap:
	dv = d + -2
	dw = d + -1
	gC = *(*int64)(unsafe.Add(a, uint32(c+dw<<3)))
	if dv == e {
		goto bO
	}
	a6 = c
	dA = e
bP:
	*(*int64)(unsafe.Add(a, uint32(a6+dv<<3))) = gC
	i = dw
	j = a6
	k = n
	l = dA
	goto d
ad:
	gB = *(*int64)(unsafe.Add(a, uint32(c+d<<3+-8)))
	dq = d + -3
	if dq == e {
		goto bQ
	}
	a4 = c
	du = e
bR:
	*(*int64)(unsafe.Add(a, uint32(a4+dq<<3))) = gB
	i = d + -2
	j = a4
	k = n
	l = du
	goto d
ai:
	switch w {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		dc = 0
		goto bS
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto bT
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto bU
	case 4, 7, 35, 151, 152, 153, 251:
		goto bV
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto bW
	case 41:
		goto bX
	case 43:
		goto bY
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto bZ
	case 45:
		goto b0
	case 50:
		goto b1
	case 53:
		goto b2
	case 64:
		goto b3
	case 65:
		goto b4
	case 77:
		goto b5
	case 78:
		goto b6
	case 97:
		goto b7
	case 104:
		goto b8
	case 106:
		goto b9
	case 108:
		goto ca
	default:
	case 144:
		goto cb
	case 145:
		goto cc
	case 146:
		goto cd
	case 147:
		goto ce
	case 148:
		goto cf
	case 149:
		goto cg
	case 150:
		goto ch
	case 154:
		goto ci
	case 155:
		goto cj
	case 156:
		goto ck
	case 159:
		goto cl
	case 160:
		goto cm
	case 161:
		goto cn
	case 162:
		goto co
	case 163:
		goto cp
	case 164:
		goto cq
	case 165:
		goto cr
	case 249:
		goto cs
	case 250:
		goto ct
	}
	dc = -1
bS:
	f = dc
b:
	switch w {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		dp = 0
		goto cu
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto cv
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto cw
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto cx
	case 41:
		goto cy
	case 57:
		goto cz
	case 64:
		goto cA
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto cB
	case 79:
		goto cC
	case 91:
		goto cD
	case 95:
		goto cE
	case 117:
		goto cF
	default:
	case 183:
		goto cG
	case 184:
		goto cH
	case 186:
		goto cI
	case 190:
		goto cJ
	case 194:
		goto cK
	case 195:
		goto cL
	case 196:
		goto cM
	case 197:
		goto cN
	case 248:
		goto cO
	}
	dp = -1
cu:
	p = dp
f:
	if f-p < 1 {
		i = d
		j = c
		k = n
		l = e
		goto d
	}
	i = p + d - f
	j = c
	k = n
	l = e
	goto d
ae:
	switch w {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		cS = 0
		goto cP
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto cQ
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto cR
	case 4, 7, 35, 151, 152, 153, 251:
		goto cS
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto cT
	case 41:
		goto cU
	case 43:
		goto cV
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto cW
	case 45:
		goto cX
	case 50:
		goto cY
	case 53:
		goto cZ
	case 64:
		goto c0
	case 65:
		goto c1
	case 77:
		goto c2
	case 78:
		goto c3
	case 97:
		goto c4
	case 104:
		goto c5
	case 106:
		goto c6
	case 108:
		goto c7
	default:
	case 144:
		goto c8
	case 145:
		goto c9
	case 146:
		goto da
	case 147:
		goto db
	case 148:
		goto dc
	case 149:
		goto dd
	case 150:
		goto de
	case 154:
		goto df
	case 155:
		goto dg
	case 156:
		goto dh
	case 159:
		goto di
	case 160:
		goto dj
	case 161:
		goto dk
	case 162:
		goto dl
	case 163:
		goto dm
	case 164:
		goto dn
	case 165:
		goto do
	case 249:
		goto dp
	case 250:
		goto dq
	}
	cS = -1
cP:
	h = cS
c:
	switch w {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		c5 = 0
		goto dr
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto ds
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto dt
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto du
	case 41:
		goto dv
	case 57:
		goto dw
	case 64:
		goto dx
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto dy
	case 79:
		goto dz
	case 91:
		goto dA
	case 95:
		goto dB
	case 117:
		goto dC
	default:
	case 183:
		goto dD
	case 184:
		goto dE
	case 186:
		goto dF
	case 190:
		goto dG
	case 194:
		goto dH
	case 195:
		goto dI
	case 196:
		goto dJ
	case 197:
		goto dK
	case 248:
		goto dL
	}
	c5 = -1
dr:
	r = c5
g:
	c6 = r - h
	if c6 < 1 {
		i = d
		j = c
		k = n
		l = e
		goto d
	}
	aY = d << 3
	aZ = d
	Z = c
	aa = d << 1
	a0 = e
	c7 = c6
dM:
	if aZ == a0 {
		goto dN
	}
	a2 = a0
	ab = Z
dO:
	*(*int64)(unsafe.Add(a, uint32(ab+aY))) = s | -4294967296
	da = aZ + 1
	db = c7 + -1
	if db != 0 {
		aY = aY + 8
		aZ = da
		Z = ab
		aa = aa + 2
		a0 = a2
		c7 = db
		goto dM
	}
	i = da
	j = ab
	k = n
	l = a2
	goto d
at:
	cP = 3
	cQ = c + (d-b)<<(uint(cP)%32)
	gz = *(*int64)(unsafe.Add(a, uint32(cQ)))
	cR = c + d<<(uint(cP)%32) + -8
	gA = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = gA
	*(*int64)(unsafe.Add(a, uint32(cR))) = gz
	i = d
	j = c
	k = n
	l = e
	goto d
ag:
	gy = *(*int64)(unsafe.Add(a, uint32(c+(d-b)<<3)))
	if d == e {
		goto dP
	}
	aX = c
	cO = e
dQ:
	*(*int64)(unsafe.Add(a, uint32(aX+d<<3))) = gy
	i = d + 1
	j = aX
	k = n
	l = cO
	goto d
as:
	W = d + -1
	cx = *(*int32)(unsafe.Add(a, uint32(c+W<<3)))
	if W < 1 {
		goto n
	}
	aS = b >> 4
	if d == 2 {
		cB = 0
		goto dR
	}
	X = c
	cy = 0
dS:
	fe = *(*int64)(unsafe.Add(a, uint32(X)))
	if aS != base.I32_wrap_i64(int64(uint64(fe)>>32)) {
		goto dT
	}
	cz = o + base.I32_wrap_i64(fe)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	fQ = fP | 1
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(fQ)
dT:
	ff = *(*int64)(unsafe.Add(a, uint32(X+8)))
	if aS != base.I32_wrap_i64(int64(uint64(ff)>>32)) {
		goto dU
	}
	cA = o + base.I32_wrap_i64(ff)
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	fS = fR | 1
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(fS)
dU:
	aT = cy + 2
	if W&2147483646 != aT {
		X = X + 16
		cy = aT
		goto dS
	}
	if W&1 == 0 {
		goto n
	}
	cB = aT
dR:
	fg = *(*int64)(unsafe.Add(a, uint32(c+cB<<3)))
	if aS != base.I32_wrap_i64(int64(uint64(fg)>>32)) {
		goto n
	}
	cC = o + base.I32_wrap_i64(fg)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	fU = fT | 1
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(fU)
n:
	if cx == -1 {
		goto dV
	}
	cD = o + cx
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	fW = fV | 2
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(fW)
dV:
	K = d + -2
	cE = *(*int32)(unsafe.Add(a, uint32(c+K<<3)))
	if K < 1 {
		goto o
	}
	aU = b & 15
	if d == 3 {
		cI = 0
		goto dW
	}
	Y = c
	cF = 0
dX:
	fh = *(*int64)(unsafe.Add(a, uint32(Y)))
	if aU != base.I32_wrap_i64(int64(uint64(fh)>>32)) {
		goto dY
	}
	cG = o + base.I32_wrap_i64(fh)
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	fY = fX | 1
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(fY)
dY:
	fi = *(*int64)(unsafe.Add(a, uint32(Y+8)))
	if aU != base.I32_wrap_i64(int64(uint64(fi)>>32)) {
		goto dZ
	}
	cH = o + base.I32_wrap_i64(fi)
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	f0 = fZ | 1
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(f0)
dZ:
	aV = cF + 2
	if K&2147483646 != aV {
		Y = Y + 16
		cF = aV
		goto dX
	}
	if d&1 == 0 {
		goto o
	}
	cI = aV
dW:
	fj = *(*int64)(unsafe.Add(a, uint32(c+cI<<3)))
	if aU != base.I32_wrap_i64(int64(uint64(fj)>>32)) {
		goto o
	}
	cJ = o + base.I32_wrap_i64(fj)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	f2 = f1 | 1
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(f2)
o:
	if cE != -1 {
		goto d0
	}
	i = K
	j = c
	k = n
	l = e
	goto d
ar:
	J = d + -1
	cl = J << 3
	cm = *(*int32)(unsafe.Add(a, uint32(c+cl)))
	if J < 1 {
		goto p
	}
	aO = b >> 4
	if d == 2 {
		cq = 0
		goto d1
	}
	V = c
	cn = 0
d2:
	fb = *(*int64)(unsafe.Add(a, uint32(V)))
	if aO != base.I32_wrap_i64(int64(uint64(fb)>>32)) {
		goto d3
	}
	co = o + base.I32_wrap_i64(fb)
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	fI = fH | 1
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(fI)
d3:
	fc = *(*int64)(unsafe.Add(a, uint32(V+8)))
	if aO != base.I32_wrap_i64(int64(uint64(fc)>>32)) {
		goto d4
	}
	cp = o + base.I32_wrap_i64(fc)
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	fK = fJ | 1
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(fK)
d4:
	aP = cn + 2
	if J&2147483646 != aP {
		V = V + 16
		cn = aP
		goto d2
	}
	if J&1 == 0 {
		goto p
	}
	cq = aP
d1:
	fd = *(*int64)(unsafe.Add(a, uint32(c+cq<<3)))
	if aO != base.I32_wrap_i64(int64(uint64(fd)>>32)) {
		goto p
	}
	cr = o + base.I32_wrap_i64(fd)
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	fM = fL | 1
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(fM)
p:
	if cm == -1 {
		goto d5
	}
	cs = o + cm
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fO = fN | 2
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(fO)
d5:
	if J == e {
		goto d6
	}
	aR = c
	cw = e
d7:
	*(*int64)(unsafe.Add(a, uint32(aR+cl))) = base.I64_extend_i32_u(b&15)<<32 | s
	i = d
	j = aR
	k = n
	l = cw
	goto d
aq:
	C = d + -1
	ce = *(*int32)(unsafe.Add(a, uint32(c+C<<3)))
	if C < 1 {
		goto q
	}
	if d == 2 {
		ci = 0
		goto d8
	}
	cf = 0
	U = c
d9:
	e8 = *(*int64)(unsafe.Add(a, uint32(U)))
	if b != base.I32_wrap_i64(int64(uint64(e8)>>32)) {
		goto ea
	}
	cg = o + base.I32_wrap_i64(e8)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	fA = fz | 1
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(fA)
ea:
	e9 = *(*int64)(unsafe.Add(a, uint32(U+8)))
	if b != base.I32_wrap_i64(int64(uint64(e9)>>32)) {
		goto eb
	}
	ch = o + base.I32_wrap_i64(e9)
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	fC = fB | 1
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(fC)
eb:
	aN = cf + 2
	if C&2147483646 != aN {
		cf = aN
		U = U + 16
		goto d9
	}
	if C&1 == 0 {
		goto q
	}
	ci = aN
d8:
	fa = *(*int64)(unsafe.Add(a, uint32(c+ci<<3)))
	if b != base.I32_wrap_i64(int64(uint64(fa)>>32)) {
		goto q
	}
	cj = o + base.I32_wrap_i64(fa)
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	fE = fD | 1
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(fE)
q:
	if ce != -1 {
		goto ec
	}
	i = C
	j = c
	k = n
	l = e
	goto d
an:
	if d == e {
		goto ed
	}
	I = c
	aJ = e
ee:
	*(*int64)(unsafe.Add(a, uint32(I+d<<3))) = base.I64_extend_i32_u(b>>4)<<32 | s
	aK = d + 1
	if aK == aJ {
		goto ef
	}
	aM = I
	cd = aJ
eg:
	*(*int64)(unsafe.Add(a, uint32(aM+aK<<3))) = base.I64_extend_i32_u(b&15)<<32 | s
	i = d + 2
	j = aM
	k = n
	l = cd
	goto d
am:
	if d < 1 {
		goto eh
	}
	aF = c
	b0 = 0
ei:
	e7 = *(*int64)(unsafe.Add(a, uint32(aF)))
	if b != base.I32_wrap_i64(int64(uint64(e7)>>32)) {
		goto ej
	}
	b1 = o + base.I32_wrap_i64(e7)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	fy = fx | 1
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(fy)
ej:
	b2 = b0 + 1
	if b2 < d {
		aF = aF + 8
		b0 = b2
		goto ei
	}
eh:
	if d == e {
		goto ek
	}
	aH = c
	b6 = e
el:
	*(*int64)(unsafe.Add(a, uint32(aH+d<<3))) = base.I64_extend_i32_u(b)<<32 | s
	i = d + 1
	j = aH
	k = n
	l = b6
	goto d
al:
	if d == e {
		goto em
	}
	aE = c
	bZ = e
en:
	*(*int64)(unsafe.Add(a, uint32(aE+d<<3))) = base.I64_extend_i32_u(b)<<32 | s
	i = d + 1
	j = aE
	k = n
	l = bZ
	goto d
ah:
	if d < 1 {
		i = d
		j = c
		k = n
		l = e
		goto d
	}
	aC = c
	bT = 0
eo:
	e6 = *(*int64)(unsafe.Add(a, uint32(aC)))
	if b != base.I32_wrap_i64(int64(uint64(e6)>>32)) {
		goto ep
	}
	bU = o + base.I32_wrap_i64(e6)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	fw = fv | 1
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(fw)
ep:
	bV = bT + 1
	if bV < d {
		aC = aC + 8
		bT = bV
		goto eo
	}
	i = d
	j = c
	k = n
	l = e
	goto d
em:
	bW = d << 1
	bX = 32
	if bX < bW {
		goto eq
	}
	aD = bX
er:
	bY = Fn2364(m, c, aD<<3)
	a = m.M
	if bY == 0 {
		t = c
		goto i
	}
	aE = bY
	bZ = aD
	goto en
eq:
	aD = bW
	goto er
ek:
	b3 = d << 1
	b4 = 32
	if b4 < b3 {
		goto es
	}
	aG = b4
et:
	b5 = Fn2364(m, c, aG<<3)
	a = m.M
	if b5 == 0 {
		t = c
		goto i
	}
	aH = b5
	b6 = aG
	goto el
es:
	aG = b3
	goto et
ed:
	b7 = d << 1
	b8 = 32
	if b8 < b7 {
		goto eu
	}
	aI = b8
ev:
	b9 = Fn2364(m, c, aI<<3)
	a = m.M
	if b9 == 0 {
		t = c
		goto i
	}
	I = b9
	aJ = aI
	goto ee
eu:
	aI = b7
	goto ev
ef:
	ca = aK << 1
	cb = 32
	if cb < ca {
		goto ew
	}
	aL = cb
ex:
	cc = Fn2364(m, I, aL<<3)
	a = m.M
	if cc == 0 {
		u = I
		goto h
	}
	aM = cc
	cd = aL
	goto eg
ew:
	aL = ca
	goto ex
ec:
	ck = o + ce
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	fG = fF | 2
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(fG)
	i = C
	j = c
	k = n
	l = e
	goto d
d6:
	ct = e << 1
	cu = 32
	if cu < ct {
		goto ey
	}
	aQ = cu
ez:
	cv = Fn2364(m, c, aQ<<3)
	a = m.M
	if cv == 0 {
		u = c
		goto h
	}
	aR = cv
	cw = aQ
	goto d7
ey:
	aQ = ct
	goto ez
d0:
	cK = o + cE
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	f4 = f3 | 2
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(f4)
	i = K
	j = c
	k = n
	l = e
	goto d
dP:
	cL = d << 1
	cM = 32
	if cM < cL {
		goto eA
	}
	aW = cM
eB:
	cN = Fn2364(m, c, aW<<3)
	a = m.M
	if cN == 0 {
		u = c
		goto h
	}
	aX = cN
	cO = aW
	goto dQ
eA:
	aW = cL
	goto eB
cU:
	h = 5
	goto c
c7:
	h = b + 1
	goto c
c6:
	h = b + 1
	goto c
c5:
	h = b + 1
	goto c
c4:
	h = b + 2
	goto c
c3:
	h = b + 1
	goto c
c2:
	h = b + 1
	goto c
dq:
	h = b + 3
	goto c
dp:
	h = b + 2
	goto c
c1:
	h = b + 1
	goto c
c0:
	h = b + 4
	goto c
do:
	h = b + 2
	goto c
dn:
	h = b + 2
	goto c
dm:
	h = b + 2
	goto c
dl:
	h = b + 2
	goto c
dk:
	h = b + 2
	goto c
dj:
	h = b + 2
	goto c
di:
	h = b + 2
	goto c
dh:
	h = b + 3
	goto c
dg:
	h = b + 3
	goto c
df:
	h = b + 3
	goto c
cZ:
	h = b + 3
	goto c
cT:
	h = 1
	goto c
cS:
	h = 4
	goto c
de:
	h = b + 2
	goto c
dd:
	h = b + 2
	goto c
dc:
	h = b + 2
	goto c
db:
	h = b + 2
	goto c
da:
	h = b + 2
	goto c
c9:
	h = b + 2
	goto c
c8:
	h = b + 2
	goto c
cY:
	h = b + 2
	goto c
cX:
	h = b << 1
	goto c
cW:
	h = b
	goto c
cV:
	h = b&1 | 2
	goto c
cQ:
	h = 3
	goto c
cR:
	h = 2
	goto c
dv:
	r = 6
	goto g
dC:
	r = b&255 + b>>8 + 1
	goto g
dB:
	c4 = 1
	r = b&c4 + c4
	goto g
dK:
	c3 = 1
	r = b&c3 + c3
	goto g
dJ:
	c2 = 1
	r = b&c2 + c2
	goto g
dA:
	c1 = 1
	r = b&c1 + c1
	goto g
dI:
	c0 = 1
	r = b&c0 + c0
	goto g
dH:
	cZ = 1
	r = b&cZ + cZ
	goto g
dG:
	cY = 1
	r = b&cY + cY
	goto g
dF:
	cX = 1
	r = b&cX + cX
	goto g
dE:
	cW = 1
	r = b&cW + cW
	goto g
dD:
	cV = 1
	r = b&cV + cV
	goto g
dz:
	cU = 1
	r = b&cU + cU
	goto g
dL:
	cT = 1
	r = b&cT + cT
	goto g
dy:
	r = b
	goto g
dx:
	r = b + 3
	goto g
dw:
	r = b + 1
	goto g
du:
	r = 3
	goto g
dt:
	r = 2
	goto g
ds:
	r = 1
	goto g
dN:
	c8 = 32
	if c8 < aa {
		goto eC
	}
	a1 = c8
eD:
	c9 = Fn2364(m, Z, a1<<3)
	a = m.M
	if c9 == 0 {
		t = Z
		goto i
	}
	a2 = a1
	ab = c9
	goto dO
eC:
	a1 = aa
	goto eD
bX:
	f = 5
	goto b
ca:
	f = b + 1
	goto b
b9:
	f = b + 1
	goto b
b8:
	f = b + 1
	goto b
b7:
	f = b + 2
	goto b
b6:
	f = b + 1
	goto b
b5:
	f = b + 1
	goto b
ct:
	f = b + 3
	goto b
cs:
	f = b + 2
	goto b
b4:
	f = b + 1
	goto b
b3:
	f = b + 4
	goto b
cr:
	f = b + 2
	goto b
cq:
	f = b + 2
	goto b
cp:
	f = b + 2
	goto b
co:
	f = b + 2
	goto b
cn:
	f = b + 2
	goto b
cm:
	f = b + 2
	goto b
cl:
	f = b + 2
	goto b
ck:
	f = b + 3
	goto b
cj:
	f = b + 3
	goto b
ci:
	f = b + 3
	goto b
b2:
	f = b + 3
	goto b
bW:
	f = 1
	goto b
bV:
	f = 4
	goto b
ch:
	f = b + 2
	goto b
cg:
	f = b + 2
	goto b
cf:
	f = b + 2
	goto b
ce:
	f = b + 2
	goto b
cd:
	f = b + 2
	goto b
cc:
	f = b + 2
	goto b
cb:
	f = b + 2
	goto b
b1:
	f = b + 2
	goto b
b0:
	f = b << 1
	goto b
bZ:
	f = b
	goto b
bY:
	f = b&1 | 2
	goto b
bT:
	f = 3
	goto b
bU:
	f = 2
	goto b
cy:
	p = 6
	goto f
cF:
	p = b&255 + b>>8 + 1
	goto f
cE:
	do = 1
	p = b&do + do
	goto f
cN:
	dn = 1
	p = b&dn + dn
	goto f
cM:
	dm = 1
	p = b&dm + dm
	goto f
cD:
	dl = 1
	p = b&dl + dl
	goto f
cL:
	dk = 1
	p = b&dk + dk
	goto f
cK:
	dj = 1
	p = b&dj + dj
	goto f
cJ:
	di = 1
	p = b&di + di
	goto f
cI:
	dh = 1
	p = b&dh + dh
	goto f
cH:
	dg = 1
	p = b&dg + dg
	goto f
cG:
	df = 1
	p = b&df + df
	goto f
cC:
	de = 1
	p = b&de + de
	goto f
cO:
	dd = 1
	p = b&dd + dd
	goto f
cB:
	p = b
	goto f
cA:
	p = b + 3
	goto f
cz:
	p = b + 1
	goto f
cx:
	p = 3
	goto f
cw:
	p = 2
	goto f
cv:
	p = 1
	goto f
bQ:
	dr = e << 1
	ds = 32
	if ds < dr {
		goto eE
	}
	a3 = ds
eF:
	dt = Fn2364(m, c, a3<<3)
	a = m.M
	if dt == 0 {
		u = c
		goto h
	}
	a4 = dt
	du = a3
	goto bR
eE:
	a3 = dr
	goto eF
bO:
	dx = e << 1
	dy = 32
	if dy < dx {
		goto eG
	}
	a5 = dy
eH:
	dz = Fn2364(m, c, a5<<3)
	a = m.M
	if dz == 0 {
		u = c
		goto h
	}
	a6 = dz
	dA = a5
	goto bP
eG:
	a5 = dx
	goto eH
bM:
	dC = e << 1
	dD = 32
	if dD < dC {
		goto eI
	}
	a7 = dD
eJ:
	dE = Fn2364(m, c, a7<<3)
	a = m.M
	if dE == 0 {
		t = c
		goto i
	}
	a8 = dE
	dF = a7
	goto bN
eI:
	a7 = dC
	goto eJ
bK:
	dK = d << 1
	dL = 32
	if dL < dK {
		goto eK
	}
	a9 = dL
eL:
	dM = Fn2364(m, c, a9<<3)
	a = m.M
	if dM == 0 {
		t = c
		goto i
	}
	ba = dM
	dN = a9
	goto bL
eK:
	a9 = dK
	goto eL
bG:
	dP = e << 1
	dQ = 32
	if dQ < dP {
		goto eM
	}
	bb = dQ
eN:
	dR = Fn2364(m, c, bb<<3)
	a = m.M
	if dR == 0 {
		u = c
		goto h
	}
	D = dR
	N = bb
	goto bH
bE:
	L = d + -3
	goto bF
eM:
	bb = dP
	goto eN
bI:
	if bc == N {
		goto eO
	}
	be = D
	dW = N
eP:
	*(*int64)(unsafe.Add(a, uint32(be+bc<<3))) = gD
	i = L + 2
	j = be
	k = n
	l = dW
	goto d
eO:
	dT = N << 1
	dU = 32
	if dU < dT {
		goto eQ
	}
	bd = dU
eR:
	dV = Fn2364(m, D, bd<<3)
	a = m.M
	if dV == 0 {
		u = D
		goto h
	}
	be = dV
	dW = bd
	goto eP
eQ:
	bd = dT
	goto eR
bA:
	dZ = e << 1
	d0 = 32
	if d0 < dZ {
		goto eS
	}
	bf = d0
eT:
	d1 = Fn2364(m, c, bf<<3)
	a = m.M
	if d1 == 0 {
		u = c
		goto h
	}
	O = d1
	bg = bf
	goto bB
eS:
	bf = dZ
	goto eT
bC:
	d2 = d << 1
	d3 = 32
	if d3 < d2 {
		goto eU
	}
	bh = d3
eV:
	d4 = Fn2364(m, O, bh<<3)
	a = m.M
	if d4 == 0 {
		u = O
		goto h
	}
	bi = d4
	d5 = bh
	goto bD
eU:
	bh = d2
	goto eV
by:
	eb = e << 1
	ec = 32
	if ec < eb {
		goto eW
	}
	bj = ec
eX:
	ed = Fn2364(m, c, bj<<3)
	a = m.M
	if ed == 0 {
		t = c
		goto i
	}
	bk = ed
	ee = bj
	goto bz
eW:
	bj = eb
	goto eX
az:
	g = 5
	goto a
aM:
	g = b + 1
	goto a
aL:
	g = b + 1
	goto a
aK:
	g = b + 1
	goto a
aJ:
	g = b + 2
	goto a
aI:
	g = b + 1
	goto a
aH:
	g = b + 1
	goto a
a5:
	g = b + 3
	goto a
a4:
	g = b + 2
	goto a
aG:
	g = b + 1
	goto a
aF:
	g = b + 4
	goto a
a3:
	g = b + 2
	goto a
a2:
	g = b + 2
	goto a
a1:
	g = b + 2
	goto a
a0:
	g = b + 2
	goto a
aZ:
	g = b + 2
	goto a
aY:
	g = b + 2
	goto a
aX:
	g = b + 2
	goto a
aW:
	g = b + 3
	goto a
aV:
	g = b + 3
	goto a
aU:
	g = b + 3
	goto a
aE:
	g = b + 3
	goto a
ay:
	g = 1
	goto a
ax:
	g = 4
	goto a
aT:
	g = b + 2
	goto a
aS:
	g = b + 2
	goto a
aR:
	g = b + 2
	goto a
aQ:
	g = b + 2
	goto a
aP:
	g = b + 2
	goto a
aO:
	g = b + 2
	goto a
aN:
	g = b + 2
	goto a
aD:
	g = b + 2
	goto a
aC:
	g = b << 1
	goto a
aB:
	g = b
	goto a
aA:
	g = b&1 | 2
	goto a
av:
	g = 3
	goto a
aw:
	g = 2
	goto a
ba:
	q = 6
	goto e
bh:
	q = b&255 + b>>8 + 1
	goto e
bg:
	er = 1
	q = b&er + er
	goto e
bp:
	eq = 1
	q = b&eq + eq
	goto e
bo:
	ep = 1
	q = b&ep + ep
	goto e
bf:
	eo = 1
	q = b&eo + eo
	goto e
bn:
	en = 1
	q = b&en + en
	goto e
bm:
	em = 1
	q = b&em + em
	goto e
bl:
	el = 1
	q = b&el + el
	goto e
bk:
	ek = 1
	q = b&ek + ek
	goto e
bj:
	ej = 1
	q = b&ej + ej
	goto e
bi:
	ei = 1
	q = b&ei + ei
	goto e
be:
	eh = 1
	q = b&eh + eh
	goto e
bq:
	eg = 1
	q = b&eg + eg
	goto e
bd:
	q = b
	goto e
bc:
	q = b + 3
	goto e
bb:
	q = b + 1
	goto e
a9:
	q = 3
	goto e
a8:
	q = 2
	goto e
a7:
	q = 1
	goto e
bu:
	ac = g
	goto bv
bw:
	eB = 3
	eC = 1
	bn = d<<(uint(eB)%32) - ac<<(uint(eB)%32)
	ad = d<<(uint(eC)%32) - ac<<(uint(eC)%32)
	ae = c
	bo = eA
	bp = e
	eD = q
eY:
	if bo == bp {
		goto eZ
	}
	br = bp
	af = ae
e0:
	*(*int64)(unsafe.Add(a, uint32(af+bn))) = s | -4294967296
	eG = bo + 1
	eH = eD + -1
	if eH != 0 {
		bn = bn + 8
		ad = ad + 2
		ae = af
		bo = eG
		bp = br
		eD = eH
		goto eY
	}
	i = eG
	j = af
	k = bm
	l = br
	goto d
eZ:
	eE = 32
	if eE < ad {
		goto e1
	}
	bq = eE
e2:
	eF = Fn2364(m, ae, bq<<3)
	a = m.M
	if eF == 0 {
		t = ae
		goto i
	}
	br = bq
	af = eF
	goto e0
e1:
	bq = ad
	goto e2
u:
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	goto t
R:
	eX = 86
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	goto v
S:
	eZ = 86
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	goto l
T:
	e1 = 86
	goto x
}
func Fn4207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fr, b, c, bv, al, bw, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var d, fC, fD, bx, fE, y, fF, am, fG, by, fH, bz, an, fI, bA, J int32
	var K, bB, bC, bD, bE, bF, bG, L, fJ, N, fK, bH, bI, fL, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, fM, bS, ao, fN, u, bT, fO, bU, ap int32
	var bV, i, bW, o, aq, bX, ar, bY, bZ, as, b0, v, z, b1, at, au int32
	var av, fP, b2, b3, fQ, b4, fR, b5, b6, fS, b7, b8, b9, ca, e, fT int32
	var g, cb, p, cc, fU, fV, aw, cd, ce, cf, ax, O, fW, fX, fY, cg int32
	var fZ, ay, az, f0, ch, ci, f1, f2, f3, cj, f4, f5, ck, cl, cm, cn int32
	var co, f6, aA, aB, aC, f7, cp, cq, f8, cr, f9, cs, ct, ga, cu, cv int32
	var cw, cx, cy, cz, q, gb, A, gc, gd, cA, P, cB, cC, ge, cD, cE int32
	var cF, gf, cG, Q, cH, gg, gh, gi, cI, R, gj, S, cJ, gk, gl, cK int32
	var gm, cL, aD, gn, cM, gp, T, cN, cO, U, cP, gq, cQ, cR, f, cS int32
	var gr, B, cT, gs, gt, gu, gv, gw, aE, V, gx, aF, aG, cU, cV, W int32
	var cW, cX, gy, cY, cZ, c0, gz, c1, k, aH, c2, X, Y, c3, gA, c4 int32
	var aI, c5, c6, c7, c8, c9, da, aJ, db, gB, dc, aK, gC, dd, de, df int32
	var gD, gE, aL, aM, aN, gF, dg, dh, r, di, dj, dk, gG, dl, C, gH int32
	var dm, gI, dn, do, gJ, dp, w, dq, dr, ds, dt, aO, gK, du, gL, dv int32
	var gM, dw, dx, gN, dy, dz, dA, aP, dB, gO, dC, dD, gP, dE, aQ, gQ int32
	var aR, aS, dF, aT, gR, dG, dH, gS, dI, gT, dJ, dK, gU, dL, dM, l int32
	var dN, aU, dO, aV, dP, aW, aX, dQ, dR, dS, aY, dT, gV, dU, aZ, a0 int32
	var a1, D, dV, gW, gX, gY, gZ, g0, a2, Z, g1, a3, g2, dW, dX, s int32
	var E, dY, g3, g4, g5, g6, g7, a4, aa, g8, a5, dZ, d0, d1, d2, g9 int32
	var d3, n, h, ha, F, hb, hc, d4, hd, d5, a6, he, hf, a7, d6, d7 int32
	var ab, d8, d9, ea, hg, eb, ec, hh, ed, hi, hj, hk, ee, hl, ef, a8 int32
	var eg, eh, ei, a9, ac, ej, ek, el, hm, em, en, eo, ep, hn, ho, ba int32
	var eq, er, ad, es, hp, et, hq, hr, bb, eu, hs, bc, ht, ev, ew, ex int32
	var ey, hu, G, hv, bd, hw, ez, hx, eA, hy, hz, eB, be, hA, eC, ae int32
	var hB, hC, hD, H, I, hE, hF, eD, hG, eE, bf, hH, hI, bg, eF, eG int32
	var af, eH, eI, eJ, bh, eK, bi, hJ, eL, eM, hK, eN, hL, eO, eP, hM int32
	var eQ, hN, eR, hO, eS, eT, ag, eU, eV, bj, hP, eW, bk, eX, eY, eZ int32
	var e0, ah, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, j, t, fb, bl int32
	var bm, fc, fd, fe, ff, hQ, hR, hS, hT, fg, hU, hV, hW, hX, hY, hZ int32
	var bn, fh, fi int32
	var x, fj, bo, ai, bp, fk, bq, fl, br, aj, bs, fm, bt, h0, h1, bu int64
	var fn, fo, h2, h3, h4, fp, h5, h6, h7, h8 int64
	var fq, ak, h9, ia float64
	_, _, _ = gi, gP, hh
	fr = m.G0
	b = fr - 304
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = c + 3808
	al = *(*int32)(unsafe.Add(a, uint32(bv)))
	if al != 0 {
		goto I
	}
	bw = 1
J:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if al != 0 {
		bn = 0
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(c+3812))) = fs
	if l1 != -1 {
		d = l1
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+3784)))
	fu = *(*int32)(unsafe.Add(a, uint32(c+3780)))
	if ft <= fu {
		goto n
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+3832)))
	fw = *(*int32)(unsafe.Add(a, uint32(c+3828)))
	fx = base.I32_div_s(fw, int32(4))
	if fv < fx {
		goto n
	}
	d = 2
g:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	if l2 == 1 {
		goto K
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4208(m, fC, 16789872, d, b+128)
	a = m.M
K:
	fD = *(*int32)(unsafe.Add(a, uint32(c+3824)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	bx = b + 128
	fE = m.G0
	y = fE - 16
	m.G0 = y
	fF = Fn12324(m, 20130272, y)
	a = m.M
	if fF != 0 {
		goto L
	}
	fj = 9223372036854775807
	bo = *(*int64)(unsafe.Add(a, uint32(y)))
	if uint64(bo+9223372036) < 18446744073 {
		goto M
	}
	ai = bo>>63 ^ fj
N:
	am = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bp = base.I64_extend_i32_s(am)
	if am < 1 {
		goto O
	}
	if ai <= bp^9223372036854775807 {
		goto h
	}
	bq = fj
o:
	*(*int64)(unsafe.Add(a, uint32(bx))) = bq
P:
	m.G0 = y + 16
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c+3736))))
	if fG&1 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	by = b + 112
	fH = m.G0
	bz = 16
	an = fH - bz
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = by
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5016(m, 20299796, fI, 17057818, by)
	a = m.M
	m.G0 = an + bz
	bA = 0
	J = bA
	K = bA
R:
	bB = c + 3740 + J<<4
	bC = -1
	bD = bB
S:
	bE = bC + 1
	bF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bB != bF {
		bC = bE
		bD = bF
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bG = b + 192 + K
	L = 100 - K
	fJ = m.G0
	N = fJ - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b + 96
	if 2147483646 < uint32(L) {
		bI = -666
		goto T
	}
	fK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bH = Fn12661(m, bG, L, 16942855, fK)
	a = m.M
	if L == 0 {
		bJ = bH
		goto U
	}
	bI = bH
T:
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(bG+L+-1))) = uint8(fL)
	bJ = bI
U:
	m.G0 = N + 16
	if 1 < uint32(J) {
		goto V
	}
	bK = bJ + K
	if uint32(bK) < 100 {
		J = J + 1
		K = bK
		goto R
	}
V:
	bM = c + 3788
	bN = -1
	bO = bM
W:
	bP = bN + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bM != bQ {
		bN = bP
		bO = bQ
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 192
	bR = b + 80
	fM = m.G0
	bS = 16
	ao = fM - bS
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bR
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5038(m, 20299796, fN, 17055511, bR)
	a = m.M
	m.G0 = ao + bS
Q:
	u = d + 1
	if 2 < u {
		goto X
	}
	bT = c + u<<4 + 3752
	fO = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO + 1
	if d < 0 {
		goto p
	}
X:
	bU = 1
	if bU < u {
		goto Y
	}
	ap = bU
Z:
	bV = ap & 7
	if u < 8 {
		bX = 0
		goto aa
	}
	i = c
	bW = 0
ab:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(i+3864))) = o
	*(*int32)(unsafe.Add(a, uint32(i+3848))) = o
	*(*int32)(unsafe.Add(a, uint32(i+3832))) = o
	*(*int32)(unsafe.Add(a, uint32(i+3816))) = o
	*(*int32)(unsafe.Add(a, uint32(i+3800))) = o
	*(*int32)(unsafe.Add(a, uint32(i+3784))) = o
	*(*int32)(unsafe.Add(a, uint32(i+3768))) = o
	*(*int32)(unsafe.Add(a, uint32(i+3752))) = o
	aq = bW + 8
	if ap&2147483640 != aq {
		i = i + 128
		bW = aq
		goto ab
	}
	if bV == 0 {
		goto ac
	}
	bX = aq
aa:
	ar = bX<<4 + c + 3752
	bY = bV
ad:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	bZ = bY + -1
	if bZ != 0 {
		ar = ar + 16
		bY = bZ
		goto ad
	}
ac:
	if d == 0 {
		goto p
	}
	as = c + 3740
	b0 = as + d<<4
	v = as
	z = as
	b1 = d
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if z == at {
		goto af
	}
	au = 4
	av = b0 + au
	fP = *(*int32)(unsafe.Add(a, uint32(av)))
	b2 = -4
	b3 = fP & b2
	*(*int32)(unsafe.Add(a, uint32(b3))) = at
	fQ = *(*int32)(unsafe.Add(a, uint32(v+au)))
	b4 = at + au
	fR = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = 3
	*(*int32)(unsafe.Add(a, uint32(b4))) = fR&b5 | b3
	b6 = fQ & b2
	*(*int32)(unsafe.Add(a, uint32(b6))) = b0
	fS = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = fS&b5 | b6
af:
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	*(*int32)(unsafe.Add(a, uint32(v+4))) = z
	b7 = 16
	b8 = b1 + -1
	if b8 != 0 {
		v = v + b7
		z = z + b7
		b1 = b8
		goto ae
	}
p:
	b9 = c + 3740
	ca = 4
	e = b9 + d<<(uint(ca)%32)
	fT = Fn4209(m, e, b+184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fT
	if d < 2 {
		goto ag
	}
	g = e
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if e == cb {
		goto ai
	}
	p = cb
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	fU = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if fU != 20216096 {
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if fV != 20216096 {
		goto b
	}
	fh = 0
	aw = p + fh
	cd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cd == fh {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if ce < 1 {
		ay = cd
		goto ak
	}
	cf = ce
	ax = p + 24
al:
	O = *(*int32)(unsafe.Add(a, uint32(ax)))
	if O == 0 {
		goto b
	}
	fW = Fn4217(m, O)
	a = m.M
	if fW == 0 {
		goto am
	}
	fX = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fX != 20216096 {
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O+-8)))
	if fY != 0 {
		goto b
	}
am:
	cg = cf + -1
	if cg != 0 {
		cf = cg
		ax = ax + 4
		goto al
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = fZ
ak:
	fi = 4
	az = p + fi
	f0 = *(*int32)(unsafe.Add(a, uint32(az)))
	ch = f0 & -4
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay
	ci = ay + fi
	f1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = f1&3 | ch
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = f2
	f3 = *(*int32)(unsafe.Add(a, _consts[8]))
	cj = f3 + 3824
	f4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = f4 + -1
	f5 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = f5 & 1
b:
	if e != cc {
		p = cc
		goto aj
	}
ai:
	if e == g {
		goto an
	}
	if d != 1 {
		goto ao
	}
	ck = -1
	cl = e
ap:
	cm = ck + 1
	cn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if e != cn {
		ck = cm
		cl = cn
		goto ap
	}
	co = c + 3832
	f6 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = f6 + cm
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA == e {
		goto aq
	}
	aB = 4
	aC = g + aB
	f7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	cp = -4
	cq = f7 & cp
	*(*int32)(unsafe.Add(a, uint32(cq))) = aA
	f8 = *(*int32)(unsafe.Add(a, uint32(e+aB)))
	cr = aA + aB
	f9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = 3
	*(*int32)(unsafe.Add(a, uint32(cr))) = f9&cs | cq
	ct = f8 & cp
	*(*int32)(unsafe.Add(a, uint32(ct))) = g
	ga = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ga&cs | ct
aq:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = e
ar:
	cy = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b+184 == cz {
		goto q
	}
	q = cz
as:
	gb = *(*int32)(unsafe.Add(a, uint32(q)))
	A = gb & -2
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	gc = *(*int32)(unsafe.Add(a, uint32(q+12)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+188)))
	if gd == 0 {
		goto at
	}
	cA = 4
	P = q + cA
	cB = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cB & -3
	cC = A + cA
	ge = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = 3
	cE = cB & -4
	*(*int32)(unsafe.Add(a, uint32(cC))) = ge&cD | cE
	*(*int32)(unsafe.Add(a, uint32(cE))) = A
	cF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(cF))) = q
	gf = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cF | gf&cD
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
at:
	if b+184 != A {
		q = A
		goto as
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b+176 == cG {
		goto q
	}
	Q = cG
au:
	cH = b + 176
	gg = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+92)))
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, Q+8, 1780, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cH != cI {
		Q = cI
		goto au
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c+3736))))
	if gj&2 == 0 {
		T = R
		goto r
	}
	if b+184 == R {
		T = R
		goto r
	}
	S = R
av:
	cJ = 12
	gk = *(*int32)(unsafe.Add(a, uint32(S+cJ)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+cJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S + 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16927205
	cK = b + 64
	gm = m.G0
	cL = 16
	aD = gm - cL
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cK
	gn = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5038(m, 20299796, gn, 17056251, cK)
	a = m.M
	m.G0 = aD + cL
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if b+184 != cM {
		S = cM
		goto av
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	T = gp
r:
	cN = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cN
	cO = 0
	if b+184 == T {
		aN = cO
		goto s
	}
	U = T
aw:
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	gq = *(*int32)(unsafe.Add(a, uint32(U+12)))
	cQ = *(*int32)(unsafe.Add(a, uint32(gq+104)))
	if cQ == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(U+cQ+8)))
	if cR == 0 {
		goto t
	}
	f = cR
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(f+24)))
	gr = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if gr == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if B == 20198636 {
		goto ay
	}
	cT = *(*int32)(unsafe.Add(a, uint32(B+4)))
	gs = *(*int32)(unsafe.Add(a, uint32(cT+84)))
	if -1 < gs {
		goto v
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(B+84))))
	if gt&2 == 0 {
		goto v
	}
	gu = *(*int32)(unsafe.Add(a, _consts[8]))
	gv = Fn2607(m, gu, B)
	a = m.M
	aE = gv + 24
az:
	V = *(*int32)(unsafe.Add(a, uint32(f+24)))
	gx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if gx != f {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = V
aA:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 20198636
	aF = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if aF == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF+24))) = V
aB:
	if V == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(V+20))) = aF
aC:
	*(*int64)(unsafe.Add(a, uint32(f+20))) = 0
ay:
	aG = f + -4
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cU&2 != 0 {
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cV + 1
aD:
	W = f + -8
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	cX = cW + 4
	gy = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = 3
	cZ = cU & -4
	*(*int32)(unsafe.Add(a, uint32(cX))) = gy&cY | cZ
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cW
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c0))) = W
	gz = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = c0 | gz&cY
	*(*int32)(unsafe.Add(a, uint32(W))) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = W
u:
	if cS != 0 {
		f = cS
		goto ax
	}
t:
	if b+184 != cP {
		U = cP
		goto aw
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c1 == b+192 {
		aN = cO
		goto s
	}
	k = c1
	aH = 0
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	X = k + 8
	Y = Fn862(m, c2, X)
	a = m.M
	if Y != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2
	c3 = b + 48
	gA = m.G0
	c4 = 16
	aI = gA - c4
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = c3
	Fn4120(m, 16982334, c3, 0)
	a = m.M
	m.G0 = aI + c4
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c7 {
		goto w
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c8
	if c8 != 0 {
		goto w
	}
	Fn2144(m, X)
	a = m.M
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c9 != k {
		goto aG
	}
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = 4
	db = da + aJ
	gB = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = 3
	aK = k + aJ
	gC = *(*int32)(unsafe.Add(a, uint32(aK)))
	dd = gC & -4
	*(*int32)(unsafe.Add(a, uint32(db))) = gB&dc | dd
	*(*int32)(unsafe.Add(a, uint32(dd))) = da
	de = g + aJ
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = k
	gD = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = df | gD&dc
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(de))) = k
	gE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aL = gE
	aM = aH
aH:
	if aL != b+192 {
		k = aL
		aH = aM
		goto aE
	}
	aN = aM
s:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gF + aN
	dg = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dh == b+184 {
		goto j
	}
	r = dh
aI:
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	dj = 4
	dk = di + dj
	gG = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = 3
	C = r + dj
	gH = *(*int32)(unsafe.Add(a, uint32(C)))
	dm = gH & -4
	*(*int32)(unsafe.Add(a, uint32(dk))) = gG&dl | dm
	*(*int32)(unsafe.Add(a, uint32(dm))) = di
	gI = *(*int32)(unsafe.Add(a, uint32(C)))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(C))) = gI&dl | dn
	*(*int32)(unsafe.Add(a, uint32(dn))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = b + 192
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if do&1 != 0 {
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	dp = *(*int32)(unsafe.Add(a, uint32(gJ+196)))
	if dp == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = do | 1
	w = r + 8
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dq + 1
aJ:
	m.T0[dp].(func(*base.Module, int32))(m, w)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dr {
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ds
	if ds != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dt != b+184 {
		r = dt
		goto aI
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aO == b+192 {
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	du = aO + 4
	gL = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = 3
	gM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dw = -4
	dx = gM & dw
	*(*int32)(unsafe.Add(a, uint32(du))) = gL&dv | dx
	*(*int32)(unsafe.Add(a, uint32(dx))) = aO
	gN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dy = gK & dw
	dz = b + 184
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gN&dv | dy
	dA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dz == dA {
		goto j
	}
	aP = dA
aK:
	dB = aP + 4
	gO = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = gO & -3
	dC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b+184 != dC {
		aP = dC
		goto aK
	}
j:
	dD = b + 192
	gP = Fn4209(m, b+184, dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dD == dE {
		goto aL
	}
	aQ = dE
aM:
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = gQ & -2
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if b+192 != aR {
		aQ = aR
		goto aM
	}
aL:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aS == b+184 {
		goto aN
	}
	dF = 4
	aT = g + dF
	gR = *(*int32)(unsafe.Add(a, uint32(aT)))
	dG = -4
	dH = gR & dG
	*(*int32)(unsafe.Add(a, uint32(dH))) = aS
	gS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dI = aS + dF
	gT = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = 3
	*(*int32)(unsafe.Add(a, uint32(dI))) = gT&dJ | dH
	dK = gS & dG
	*(*int32)(unsafe.Add(a, uint32(dK))) = g
	gU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = gU&dJ | dK
aN:
	dL = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b+192 == dM {
		goto x
	}
	l = dM
aO:
	dN = l + 8
	aU = l + 12
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 20228184 {
		goto k
	}
	dP = 20228184
	aW = *(*int32)(unsafe.Add(a, uint32(aV+172)))
	if aW != 0 {
		goto aP
	}
	aX = aV
aQ:
	if aX != dP {
		goto aR
	}
	a0 = 1
y:
	if a0 != 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if a1 == 20228640 {
		goto k
	}
	if a1 != 20228852 {
		dW = a1
		goto aS
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if D == 20198636 {
		goto aT
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D+4)))
	gW = *(*int32)(unsafe.Add(a, uint32(dV+84)))
	if -1 < gW {
		goto z
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(D+84))))
	if gX&2 == 0 {
		goto z
	}
	gY = *(*int32)(unsafe.Add(a, _consts[8]))
	gZ = Fn2607(m, gY, D)
	a = m.M
	a2 = gZ + 24
aU:
	Z = *(*int32)(unsafe.Add(a, uint32(l+32)))
	g1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if g1 != dN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = Z
aV:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = 20198636
	a3 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if a3 == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3+24))) = Z
aW:
	if Z == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(Z+20))) = a3
aX:
	*(*int64)(unsafe.Add(a, uint32(l+28))) = 0
aT:
	g2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	dW = g2
aS:
	dX = *(*int32)(unsafe.Add(a, uint32(dW+104)))
	if dX == 0 {
		goto A
	}
aY:
	s = *(*int32)(unsafe.Add(a, uint32(dN+dX)))
	if s == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if E == 20198636 {
		goto aZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(E+4)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dY+84)))
	if -1 < g3 {
		goto B
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(E+84))))
	if g4&2 == 0 {
		goto B
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[8]))
	g6 = Fn2607(m, g5, E)
	a = m.M
	a4 = g6 + 24
a0:
	aa = *(*int32)(unsafe.Add(a, uint32(s+24)))
	g8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if g8 != s {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa
a1:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 20198636
	a5 = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if a5 == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5+24))) = aa
a2:
	if aa == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa+20))) = a5
a3:
	*(*int64)(unsafe.Add(a, uint32(s+20))) = 0
aZ:
	goto aY
I:
	bw = al
	goto J
f:
	m.G0 = b + 304
	return bn
a4:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(c+3808))) = bL
	bn = bL
	goto f
n:
	fy = *(*int32)(unsafe.Add(a, uint32(c+3768)))
	fz = *(*int32)(unsafe.Add(a, uint32(c+3764)))
	if !(fy <= fz) {
		d = 1
		goto g
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c+3752)))
	fB = *(*int32)(unsafe.Add(a, uint32(c+3748)))
	if fA <= fB {
		goto a4
	}
	d = 0
	goto g
L:
	*(*int64)(unsafe.Add(a, uint32(bx))) = 0
	goto P
M:
	ai = bo * 1000000000
	goto N
h:
	bq = ai + bp
	goto o
O:
	if am == 0 {
		goto h
	}
	fk = int64(-9223372036854775807 - 1)
	if ai < fk-bp {
		bq = fk
		goto o
	}
	goto h
Y:
	ap = u
	goto Z
ag:
	g = b9 + u<<(uint(ca)%32)
	goto ah
an:
	*(*int32)(unsafe.Add(a, uint32(c+3832))) = 0
	cu = -1
	cv = e
a5:
	cw = cu + 1
	cx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if e != cx {
		cu = cw
		cv = cx
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c+3828))) = cw
	goto ar
v:
	gw = *(*int32)(unsafe.Add(a, uint32(cT+104)))
	aE = B + gw
	goto az
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c5 {
		goto i
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c6
	if c6 != 0 {
		goto i
	}
	Fn2144(m, Y)
	a = m.M
	goto i
aG:
	aL = c9
	aM = aH + 1
	goto aH
x:
	dZ = -1
	d0 = b + 192
a6:
	d1 = dZ + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if b+192 != d2 {
		dZ = d1
		d0 = d2
		goto a6
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g9 + d1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d3 == b+192 {
		goto a7
	}
	n = d3
a8:
	h = n + 8
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c+3736))))
	if ha&32 == 0 {
		goto a9
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3816)))
	if h == 0 {
		goto C
	}
	hb = *(*int32)(unsafe.Add(a, uint32(F+4)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb+84)))
	if hc&33554432 == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d4 + 1
ba:
	hd = *(*int32)(unsafe.Add(a, uint32(F+16)))
	d5 = F + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if hd <= a6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = a6 + 1
	he = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(he+a6<<2))) = h
	a7 = 0
D:
	if -1 < a7 {
		goto a
	}
	d6 = 0
	d7 = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6
	if ab == d6 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d8 {
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9
	if d9 != 0 {
		goto a
	}
	Fn2144(m, ab)
	a = m.M
a:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ei != n {
		ba = ei
		goto bc
	}
	a9 = 4
	ac = n + a9
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ej & -3
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	el = ek + a9
	hm = *(*int32)(unsafe.Add(a, uint32(el)))
	em = 3
	en = ej & -4
	*(*int32)(unsafe.Add(a, uint32(el))) = hm&em | en
	*(*int32)(unsafe.Add(a, uint32(en))) = ek
	eo = g + a9
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = n
	hn = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ep | hn&em
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(eo))) = n
	ho = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ba = ho
bc:
	if ba != b+192 {
		n = ba
		goto a8
	}
a7:
	eq = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b+176 == er {
		ex = eq
		goto bd
	}
	ad = er
	es = eq
be:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(c+3736))))
	if hp&4 != 0 {
		et = 12
		hq = *(*int32)(unsafe.Add(a, uint32(ad+et)))
		hr = *(*int32)(unsafe.Add(a, uint32(hq+et)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad + 8
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = hr
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16927203
		bb = 16
		eu = b + bb
		hs = m.G0
		bc = hs - bb
		m.G0 = bc
		*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eu
		ht = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn5038(m, 20299796, ht, 17056251, eu)
		a = m.M
		m.G0 = bc + bb
	}
	ev = es + 1
	ew = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b+176 != ew {
		ad = ew
		es = ev
		goto be
	}
	ex = ev
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ex
	ey = b + 136
	hu = m.G0
	G = hu - 16
	m.G0 = G
	hv = Fn12324(m, 20130272, G)
	a = m.M
	if hv != 0 {
		goto bf
	}
	fl = 9223372036854775807
	br = *(*int64)(unsafe.Add(a, uint32(G)))
	if uint64(br+9223372036) < 18446744073 {
		goto bg
	}
	aj = br>>63 ^ fl
bh:
	bd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bs = base.I64_extend_i32_s(bd)
	if bd < 1 {
		goto bi
	}
	if aj <= bs^9223372036854775807 {
		goto l
	}
	bt = fl
E:
	*(*int64)(unsafe.Add(a, uint32(ey))) = bt
bj:
	m.G0 = G + 16
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	bu = h0 - h1
	hw = m.G0
	ez = hw - 16
	fn = 1000000000
	fo = base.I64_div_s(bu, fn)
	if bu-fo*fn != 0 {
		goto bk
	}
	ak = base.F64_convert_i64_s(fo)
bl:
	*(*float64)(unsafe.Add(a, uint32(ez)+8)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ak
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c+3736))))
	if hx&1 != 0 {
		eA = *(*int32)(unsafe.Add(a, uint32(b)+152))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = eA
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = ak
		hy = *(*int32)(unsafe.Add(a, uint32(b)+148))
		*(*int32)(unsafe.Add(a, uint32(b))) = eA + hy
		hz = m.G0
		eB = 16
		be = hz - eB
		m.G0 = be
		*(*int32)(unsafe.Add(a, uint32(be)+12)) = b
		hA = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn5016(m, 20299796, hA, 17055661, b)
		a = m.M
		m.G0 = be + eB
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b+176 == eC {
		goto d
	}
	ae = eC
bm:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c+3736))))
	if hB&32 != 0 {
		goto bn
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC+188)))
	if hD == 0 {
		goto F
	}
bn:
	H = *(*int32)(unsafe.Add(a, uint32(c+3816)))
	I = ae + 8
	if I == 0 {
		goto G
	}
	hE = *(*int32)(unsafe.Add(a, uint32(H+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE+84)))
	if hF&33554432 == 0 {
		goto G
	}
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eD + 1
bo:
	hG = *(*int32)(unsafe.Add(a, uint32(H+16)))
	eE = H + 8
	bf = *(*int32)(unsafe.Add(a, uint32(eE)))
	if hG <= bf {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = bf + 1
	hH = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*int32)(unsafe.Add(a, uint32(hH+bf<<2))) = I
	bg = 0
H:
	if -1 < bg {
		goto F
	}
	eF = 0
	eG = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eF
	if af == eF {
		goto d
	}
	eH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eH {
		goto d
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eI
	if eI != 0 {
		goto d
	}
	Fn2144(m, af)
	a = m.M
d:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bh == b+176 {
		goto bq
	}
	eK = 4
	bi = g + eK
	hJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	eL = -4
	eM = hJ & eL
	*(*int32)(unsafe.Add(a, uint32(eM))) = bh
	hK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eN = bh + eK
	hL = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = 3
	*(*int32)(unsafe.Add(a, uint32(eN))) = hL&eO | eM
	eP = hK & eL
	*(*int32)(unsafe.Add(a, uint32(eP))) = g
	hM = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hM&eO | eP
bq:
	eQ = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	if d == 2 {
		hN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn2156(m, hN+5792, 0)
		a = m.M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if eR == 0 {
		goto c
	}
	hO = *(*int32)(unsafe.Add(a, uint32(eR+4)))
	if hO == 0 {
		goto c
	}
	if l2 != 1 {
		goto br
	}
	eS = 0
	eT = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eS
	if ag == eS {
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eU {
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eV
	if eV != 0 {
		goto c
	}
	Fn2144(m, ag)
	a = m.M
c:
	eX = c + 3804
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = eY + 840
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0 + 1
	ah = *(*int32)(unsafe.Add(a, uint32(eX)))
	if d != 0 {
		goto bs
	}
	e1 = ah + 528
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(e1))))
	e3 = base.I32_rem_s(e2+1, int32(11))
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(e3)
	e4 = 48
	j = ah + e3*e4
	t = ah + e2*e4
bt:
	fb = j + 40
	h2 = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(fb))) = h2
	bl = j + 32
	h3 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(bl))) = h3
	bm = j + 24
	h4 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(bm))) = h4
	fc = j + 16
	fp = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(fc))) = fp
	fd = j + 8
	h5 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(fd))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(j))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(j))) = h7
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(fc))) = base.I32_wrap_i64(fp) + fe
	ff = j + 20
	hQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(ff))) = hQ + hR
	hS = *(*int32)(unsafe.Add(a, uint32(bm)))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(bm))) = hS + hT
	fg = j + 28
	hU = *(*int32)(unsafe.Add(a, uint32(fg)))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(fg))) = hU + hV
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+160))
	ia = *(*float64)(unsafe.Add(a, uint32(bl)))
	*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(h9, ia)
	hW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(fb))) = hW
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(fd))) = h8
	*(*int32)(unsafe.Add(a, uint32(eY+840))) = e0 + 2
	if l2 == fe {
		goto bu
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4208(m, hX, 16873807, d, b+128)
	a = m.M
bu:
	*(*int64)(unsafe.Add(a, uint32(c+3808))) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bn = hY + hZ
	goto f
m:
	a0 = aZ
	goto y
aP:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if dS < 1 {
		aZ = dR
		goto m
	}
	aY = aW + 16
	dT = dS
bv:
	gV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if gV == dP {
		goto bw
	}
	dU = dT + -1
	if dU == 0 {
		aZ = dR
		goto m
	}
	aY = aY + 4
	dT = dU
	goto bv
bx:
	aZ = 0
	goto m
aR:
	dQ = *(*int32)(unsafe.Add(a, uint32(aX+128)))
	if dQ != 0 {
		aX = dQ
		goto aQ
	}
	goto bx
bw:
	a0 = 1
	goto y
z:
	g0 = *(*int32)(unsafe.Add(a, uint32(dV+104)))
	a2 = D + g0
	goto aU
A:
	if b+192 != dO {
		l = dO
		goto aO
	}
	goto x
B:
	g7 = *(*int32)(unsafe.Add(a, uint32(dY+104)))
	a4 = E + g7
	goto a0
a9:
	ea = n + 12
	hg = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(hg+96)))
	if eb == 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ec + 1
by:
	hh = m.T0[eb].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ed == 0 {
		goto bz
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	if hi != 0 {
		hj = *(*int32)(unsafe.Add(a, uint32(ea)))
		hk = *(*int32)(unsafe.Add(a, uint32(hj+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = hk
		ee = b + 32
		hl = m.G0
		ef = 16
		a8 = hl - ef
		m.G0 = a8
		*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ee
		Fn4120(m, 16858824, ee, 0)
		a = m.M
		m.G0 = a8 + ef
	}
bz:
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto a
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
C:
	Fn4147(m, 16960581, 569)
	a = m.M
	a7 = -1
	goto D
bb:
	hf = Fn1566(m, F, h)
	a = m.M
	a7 = hf
	goto D
bf:
	*(*int64)(unsafe.Add(a, uint32(ey))) = 0
	goto bj
bg:
	aj = br * 1000000000
	goto bh
l:
	bt = aj + bs
	goto E
bi:
	if bd == 0 {
		goto l
	}
	fm = int64(-9223372036854775807 - 1)
	if aj < fm-bs {
		bt = fm
		goto E
	}
	goto l
bk:
	fq = base.F64_convert_i64_s(bu)
	*(*float64)(unsafe.Add(a, uint32(ez)+8)) = fq
	ak = base.F64_div(fq, float64(1e+09))
	goto bl
F:
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b+176 != eJ {
		ae = eJ
		goto bm
	}
	goto d
G:
	Fn4147(m, 16960581, 569)
	a = m.M
	bg = -1
	goto H
bp:
	hI = Fn1566(m, H, I)
	a = m.M
	bg = hI
	goto H
br:
	bj = 0
	hP = m.G0
	eW = 16
	bk = hP - eW
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	Fn4120(m, 16880446, bj, bj)
	a = m.M
	m.G0 = bk + eW
	goto c
bs:
	e5 = ah + d*152
	e6 = e5 + 528
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(e6))))
	e8 = base.I32_rem_s(e7+1, int32(3))
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(e8)
	e9 = e5 + 384
	fa = 48
	j = e9 + e8*fa
	t = e9 + e7*fa
	goto bt
}
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bg, b, bh, bi, T, bj, U, bk, V, W, X, Y, Z, bl, bm, t int32
	var bn, aa, e, ab, bo, bp, bq, ac, ad, br, u, bs, v, bt, ae, f int32
	var af, bu, bv, bw, ag, ah, bx, w, by, x, bz, ai, g, aj, bA, bB int32
	var bC, ak, al, bD, y, bE, z, bF, am, h, an, bG, bH, bI, ao, ap int32
	var bJ, A, bK, B, bL, aq, i, ar, bM, bN, bO, as, at, bP, C, au int32
	var av, aw, N, bQ, c, D, bR, bS, bT, d, ax, bU, bV, E, O, bW int32
	var ay, F, az, aA, bX, bY, bZ, aB, k, aC, aD, aE, b0, b1, q, aF int32
	var aG, aH, b2, P, aI, j, r, aJ, aK, l, aL, aM, aN, aO, b3, aP int32
	var aQ, n, b4, aR, aS, b5, b6, b7, G, Q, b8, aT, H, aU, aV, b9 int32
	var ca, cb, aW, aX, aY, aZ, cc, a0, cd, a1, ce, cf, a2, R, cg, o int32
	var a3, ch, ci, p, cj, I, a4, ck, cl, cm, cn, J, S, a5, a6, s int32
	var a7, a8, a9, co, ba, K, bb, bc, cp, cq, bd, L, be, bf int32
	_, _ = b3, cn
	bg = m.G0
	b = bg - 48
	m.G0 = b
	bh = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	if bi == 0 {
		goto a
	}
	T = 0
	bj = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if U == T {
		V = T
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = bk
D:
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if W == 0 {
		goto o
	}
	X = l0 + 40
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		goto o
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
	bl = Fn6206(m, l0, W, Y)
	a = m.M
	if bl < Z {
		goto a
	}
o:
	bm = m.G0
	t = bm - 16
	m.G0 = t
	if l1 != 0 {
		goto E
	}
	e = 20198636
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ab == 0 {
		u = e
		goto f
	}
	bo = Fn1799(m, ab, e, t+12)
	a = m.M
	if bo != 0 {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bq = Fn1807(m, bp, e, e)
	a = m.M
	if bq == 0 {
		u = e
		goto f
	}
G:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = br
f:
	m.G0 = t + 16
	bs = m.G0
	v = bs - 16
	m.G0 = v
	if l2 != 0 {
		goto H
	}
	f = 20198636
I:
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if af == 0 {
		w = f
		goto g
	}
	bu = Fn1799(m, af, f, v+12)
	a = m.M
	if bu != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bw = Fn1807(m, bv, f, f)
	a = m.M
	if bw == 0 {
		w = f
		goto g
	}
J:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bx
g:
	m.G0 = v + 16
	by = m.G0
	x = by - 16
	m.G0 = x
	if l3 != 0 {
		goto K
	}
	g = 20198636
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aj == 0 {
		y = g
		goto h
	}
	bA = Fn1799(m, aj, g, x+12)
	a = m.M
	if bA != 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bC = Fn1807(m, bB, g, g)
	a = m.M
	if bC == 0 {
		y = g
		goto h
	}
M:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bD
h:
	m.G0 = x + 16
	bE = m.G0
	z = bE - 16
	m.G0 = z
	if l4 != 0 {
		goto N
	}
	h = 20198636
O:
	an = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if an == 0 {
		A = h
		goto i
	}
	bG = Fn1799(m, an, h, z+12)
	a = m.M
	if bG != 0 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bI = Fn1807(m, bH, h, h)
	a = m.M
	if bI == 0 {
		A = h
		goto i
	}
P:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bJ
i:
	m.G0 = z + 16
	bK = m.G0
	B = bK - 16
	m.G0 = B
	if l5 != 0 {
		goto Q
	}
	i = 20198636
R:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ar == 0 {
		C = i
		goto j
	}
	bM = Fn1799(m, ar, i, B+12)
	a = m.M
	if bM != 0 {
		goto S
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bO = Fn1807(m, bN, i, i)
	a = m.M
	if bO == 0 {
		C = i
		goto j
	}
S:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto t
	}
	Fn2144(m, i)
	a = m.M
t:
	bP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bP
j:
	m.G0 = B + 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	au = 17037709
	av = 16
	aw = b + av
	N = 0
	bQ = m.G0
	c = bQ - av
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	D = Fn4648(m, au, N)
	a = m.M
	if D < N {
		d = N
		goto k
	}
	if D != 0 {
		goto T
	}
	d = 20198636
k:
	m.G0 = c + 16
	ax = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d != 0 {
		goto U
	}
	if ax == 0 {
		goto u
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[14]))
	if bV == bU {
		goto u
	}
	E = 20453936
	O = 0
V:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ay = bW + O
	F = *(*int32)(unsafe.Add(a, uint32(ay)))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto l
	}
	Fn2144(m, F)
	a = m.M
l:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(E+-28)))
	m.T0[bY].(func(*base.Module, int32, int32))(m, bX, 0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if bZ != 0 {
		E = E + 32
		O = O + 4
		goto V
	}
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aB == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB+132))) = 2863
a:
	m.G0 = b + 48
	return
E:
	bn = Fn12685(m, l1)
	a = m.M
	aa = Fn3123(m, l1, bn, 16798100)
	a = m.M
	if aa != 0 {
		e = aa
		goto F
	}
	u = 0
	goto f
H:
	bt = Fn12685(m, l2)
	a = m.M
	ae = Fn3123(m, l2, bt, 16798100)
	a = m.M
	if ae != 0 {
		f = ae
		goto I
	}
	w = 0
	goto g
K:
	bz = Fn12685(m, l3)
	a = m.M
	ai = Fn3123(m, l3, bz, 16798100)
	a = m.M
	if ai != 0 {
		g = ai
		goto L
	}
	y = 0
	goto h
N:
	bF = Fn12685(m, l4)
	a = m.M
	am = Fn3123(m, l4, bF, 16798100)
	a = m.M
	if am != 0 {
		h = am
		goto O
	}
	A = 0
	goto i
Q:
	bL = Fn12685(m, l5)
	a = m.M
	aq = Fn3123(m, l5, bL, 16798100)
	a = m.M
	if aq != 0 {
		i = aq
		goto R
	}
	C = 0
	goto j
T:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	if D == 1 {
		bS = Fn4649(m, c+8, c+4)
		a = m.M
		d = bS
		goto k
	}
	bT = Fn4650(m, c+8, c+4, 0, D)
	a = m.M
	d = bT
	goto k
U:
	k = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	if k != 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
X:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	q = Fn860(m, b1, k, d, b0)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto v
	}
	Fn2144(m, k)
	a = m.M
v:
	if q != 0 {
		goto b
	}
	aH = 631
	b2 = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = Fn4110(m, P)
	a = m.M
	j = Fn1776(m)
	a = m.M
	if j == b2 {
		goto c
	}
	r = Fn925(m, 16961100, 16894078, aH)
	a = m.M
	if r != 0 {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	Fn4131(m, aI)
	a = m.M
Z:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n+520)))
	switch b4 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto w
	}
	Fn2144(m, d)
	a = m.M
w:
	if q != 0 {
		goto ae
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if b5 == 0 {
		goto x
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b7 == b6 {
		goto x
	}
	G = 20453936
	Q = 0
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aT = b8 + Q
	H = *(*int32)(unsafe.Add(a, uint32(aT)))
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto m
	}
	Fn2144(m, H)
	a = m.M
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(G+-28)))
	m.T0[ca].(func(*base.Module, int32, int32))(m, b9, 0)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if cb != 0 {
		G = G + 32
		Q = Q + 4
		goto af
	}
x:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aW == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aW+132))) = 2863
ag:
	goto a
Y:
	l = Fn1402(m, P, r, j, 0)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto y
	}
	Fn2144(m, j)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto z
	}
	Fn2144(m, r)
	a = m.M
z:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+20))) = aH
	Fn4100(m, P, aI)
	a = m.M
	b3 = Fn5136(m, l)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto A
	}
	Fn2144(m, l)
	a = m.M
A:
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(n+520))) = 2
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(n+304))) = 36
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(n+520))) = 2
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(n+304))) = 44
	goto b
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto B
	}
	Fn2144(m, q)
	a = m.M
B:
	aZ = 0
	cc = *(*int32)(unsafe.Add(a, _consts[3]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if a0 == aZ {
		a1 = aZ
		goto ah
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = cd
ah:
	if a1 == 0 {
		goto a
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = cf + 88
	R = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ce
	*(*int32)(unsafe.Add(a, uint32(b))) = 16894078
	cg = m.G0
	o = cg - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	a3 = o + 12
	Fn2994(m, a3)
	a = m.M
	ch = Fn3065(m, a3, 16911619, b)
	a = m.M
	if -1 < ch {
		goto ai
	}
	Fn2998(m, o+12)
	a = m.M
	p = 0
aj:
	m.G0 = o + 48
	if p == 0 {
		goto ak
	}
	cj = m.G0
	I = cj - 16
	m.G0 = I
	a4 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if ck&64 != 0 {
		goto al
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	cm = *(*int32)(unsafe.Add(a, _consts[11]))
	cn = Fn4103(m, cm, 17046154, I)
	a = m.M
	s = -1
d:
	m.G0 = I + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto C
	}
	Fn2144(m, p)
	a = m.M
C:
	if -1 < s {
		goto e
	}
ak:
	a9 = 0
	co = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = co + 88
	K = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	if K == a9 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto e
	}
	Fn2144(m, K)
	a = m.M
e:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = cq + 88
	L = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = R
	if L == cp {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto n
	}
	Fn2144(m, L)
	a = m.M
n:
	goto a
ai:
	ci = Fn3011(m, o+12)
	a = m.M
	p = ci
	goto aj
al:
	J = Fn1146(m, R, p)
	a = m.M
	if J == 0 {
		s = -1
		goto d
	}
	S = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		s = S
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		s = S
		goto d
	}
	Fn2144(m, J)
	a = m.M
	s = S
	goto d
}
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f6, b, K, cU, aX, af, h, i, aY, l, n, j, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, cV, f7, cW, f8, cX int32
	var f9, cY, ga, cZ, gb, c0, gc, c1, gd, c2, ge, c3, gf, c4, gg, c5 int32
	var gh, c6, gi, c7, gj, c8, gk, c9, gl, da, gm, be, ar, as, bf, at int32
	var bg, ag, bh, bi, ah, bj, db, gn, bk, dc, bl, bm, au, av, t, k int32
	var ai, gp, dd, bn, gq, de, gr, d, o, q, aj, Q, gs, ak, df, dg int32
	var bo, dh, di, dj, dk, dl, dm, dn, gt, do, dp, bp, bq, r, aw, br int32
	var dq, dr, bs, ds, gu, bt, dt, gv, bu, du, dv, gw, bv, dw, gx, bw int32
	var dx, gy, bx, dy, gz, dz, dA, dB, by, bz, gA, bA, gB, dC, dD, gC int32
	var dE, bB, dF, ax, gD, dG, bC, bD, f, gE, ay, bE, dH, dI, gF, dJ int32
	var gG, az, gH, L, dK, dL, dM, aA, dN, dO, dP, G, aa, dQ, dR, bF int32
	var bG, dS, dT, gI, bH, dU, dV, aB, bI, dW, gJ, gK, gL, dX, dY, bJ int32
	var bK, dZ, d0, gM, bL, d1, d2, aC, gN, d3, gO, bM, gP, gQ, gR, al int32
	var d4, gS, d5, gT, c, e, s, gU, d6, ab, gV, aD, gW, R, bN, d7 int32
	var d8, gX, d9, bO, ea, bP, gY, gZ, g0, g1, g2, eb, x, bQ, ec, g3 int32
	var ed, ee, g4, g5, g6, g7, ef, ac, g8, aE, g9, S, bR, eg, eh, ha int32
	var ei, bS, ej, bT, hb, hc, hd, he, hf, ek, y, bU, el, hg, em, en int32
	var hh, hi, hj, am, hk, eo, ad, hl, aF, hm, T, bV, ep, eq, hn, er int32
	var bW, es, bX, ho, hp, hq, hr, et, z, bY, eu, hs, ev, ew, ht, hu int32
	var hv, N, hw, ex, H, hx, aG, hy, U, bZ, ey, ez, hz, eA, b0, eB int32
	var b1, hA, hB, hC, hD, hE, ae, A, b2, eC, hF, eD, eE, hG, hH, hI int32
	var O, hJ, eF, I, hK, aH, hL, V, b3, eG, eH, hM, eI, b4, eJ, b5 int32
	var hN, hO, hP, hQ, an, B, b6, eK, hR, eL, eM, hS, hT, hU, aI, b7 int32
	var b8, eN, ao, b9, ca, eO, eP, C, W, aJ, aK, aL, hV, aM, hW, X int32
	var cb, eQ, eR, hX, eS, cc, eT, cd, hY, hZ, h0, h1, h2, ce, D, cf int32
	var eU, h3, eV, eW, h4, h5, h6, h7, aN, cg, eX, eY, h8, eZ, h9, ia int32
	var P, ib, ch, ic, ci, e0, id, e1, e2, e3, cj, ck, e4, ie, cl, ig int32
	var e5, e6, ih, e7, cm, e8, aO, ii, e9, cn, co, Y, ij, ap, J, aq int32
	var ik, fa, cp, il, fb, im, p, aP, fc, cq, fd, in, cr, fe, io, cs int32
	var ff, fg, ip, ct, fh, iq, cu, fi, ir, cv, fj, is, fk, fl, fm, cw int32
	var cx, it, cy, iu, fn, fo, iv, fp, cz, fq, aQ, iw, fr, cA, cB, aR int32
	var cC, fs, g, ix, aS, cD, ft, fu, iy, fv, iz, fw, iA, aT, cE, fx int32
	var fy, iB, fz, iC, fA, iD, cF, iE, cG, fB, iF, fC, fD, fE, cH, cI int32
	var fF, iG, cJ, iH, fG, fH, iI, fI, cK, fJ, aU, iJ, fK, cL, cM, aV int32
	var u, iK, aW, fL, iL, Z, cN, fM, fN, iM, fO, cO, fP, cP, iN, iO int32
	var iP, iQ, fQ, fR, iR, E, v, w, F, iS int32
	var iT, fS, fT, fU, iU, fV, iV, cQ, iW, fW, fX, fY, iX, fZ, cR, iY int64
	var f0, f1, f2, iZ, cS, i0, f3, f4, f5, i1, cT, i2 int64
	f6 = m.G0
	b = f6 - 32
	m.G0 = b
	if l2 <= -1 {
		goto Y
	}
	if l2 != 0 {
		goto Z
	}
	bl = 0
	bm = 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
aa:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iS
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
	m.G0 = b + 32
	return
q:
	Fn11158(m, l1, l2, 0, Q, 19623956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11158(m, l1, l2, Y, l2, 19623972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	au = K
	av = 0
	t = ah
	k = ag
ad:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if -1 < ai {
		goto ae
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	dd = gp & 63
	bn = ai & 31
	if 4294967263 < uint32(ai) {
		goto af
	}
	d = bn<<6 | dd
	o = t + 2
s:
	q = av - t + o
	if d != 931 {
		goto ag
	}
	aj = 131
	Q = av + ag
	if Q == 0 {
		u = aj
		goto a
	}
	if uint32(Q) < uint32(l2) {
		goto ah
	}
	if Q == l2 {
		goto t
	}
	goto q
Z:
	K = Fn12723(m, l2)
	a = m.M
	if K == 0 {
		goto ab
	}
	if uint32(l2) < 16 {
		as = 0
		bf = K
		at = l2
		bg = l1
		goto u
	}
	cU = l2 & 2147483632
	aX = l2
	af = 0
ai:
	h = K + af
	i = l1 + af
	aY = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	l = -1
	n = 128
	j = 7
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(i+j))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(i+8))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(i+9))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(i+10))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(i+11))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(i+12))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(i+13))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(i+14))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(i+15))))
	if (int32(uint32((aY^l)&n)>>(uint(j)%32))+int32(uint32((aZ^l)&n)>>(uint(j)%32))+int32(uint32((a0^l)&n)>>(uint(j)%32))+int32(uint32((a1^l)&n)>>(uint(j)%32))+int32(uint32((a2^l)&n)>>(uint(j)%32))+int32(uint32((a3^l)&n)>>(uint(j)%32))+int32(uint32((a4^l)&n)>>(uint(j)%32))+int32(uint32((a5^l)&n)>>(uint(j)%32))+int32(uint32((a6^l)&n)>>(uint(j)%32))+int32(uint32((a7^l)&n)>>(uint(j)%32))+int32(uint32((a8^l)&n)>>(uint(j)%32))+int32(uint32((a9^l)&n)>>(uint(j)%32))+int32(uint32((ba^l)&n)>>(uint(j)%32))+int32(uint32((bb^l)&n)>>(uint(j)%32))+int32(uint32((bc^l)&n)>>(uint(j)%32))+int32(uint32((bd^l)&n)>>(uint(j)%32)))&255 == 16 {
		goto aj
	}
	as = af
	bf = h
	at = aX
	bg = i
u:
	ag = as
	bh = bf
	bi = at
	ah = bg
ak:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if bj < 0 {
		goto ac
	}
	if uint32((bj+-65)&255) < 26 {
		goto al
	}
	db = 0
am:
	gn = db | bj
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(gn)
	bk = 1
	dc = bi + -1
	if dc != 0 {
		ag = ag + bk
		bh = bh + bk
		bi = dc
		ah = ah + bk
		goto ak
	}
	bl = at + as
	bm = K
	goto p
an:
	if ar == 0 {
		bl = cU
		bm = K
		goto p
	}
	as = cU
	bf = K + be
	at = ar
	bg = l1 + be
	goto u
aj:
	if uint32((bd+-65)&255) < 26 {
		goto ao
	}
	cV = 0
ap:
	f7 = cV | bd
	*(*uint8)(unsafe.Add(a, uint32(h+15))) = uint8(f7)
	if uint32((bc+-65)&255) < 26 {
		goto aq
	}
	cW = 0
ar:
	f8 = cW | bc
	*(*uint8)(unsafe.Add(a, uint32(h+14))) = uint8(f8)
	if uint32((bb+-65)&255) < 26 {
		goto as
	}
	cX = 0
at:
	f9 = cX | bb
	*(*uint8)(unsafe.Add(a, uint32(h+13))) = uint8(f9)
	if uint32((ba+-65)&255) < 26 {
		goto au
	}
	cY = 0
av:
	ga = cY | ba
	*(*uint8)(unsafe.Add(a, uint32(h+12))) = uint8(ga)
	if uint32((a9+-65)&255) < 26 {
		goto aw
	}
	cZ = 0
ax:
	gb = cZ | a9
	*(*uint8)(unsafe.Add(a, uint32(h+11))) = uint8(gb)
	if uint32((a8+-65)&255) < 26 {
		goto ay
	}
	c0 = 0
az:
	gc = c0 | a8
	*(*uint8)(unsafe.Add(a, uint32(h+10))) = uint8(gc)
	if uint32((a7+-65)&255) < 26 {
		goto aA
	}
	c1 = 0
aB:
	gd = c1 | a7
	*(*uint8)(unsafe.Add(a, uint32(h+9))) = uint8(gd)
	if uint32((a6+-65)&255) < 26 {
		goto aC
	}
	c2 = 0
aD:
	ge = c2 | a6
	*(*uint8)(unsafe.Add(a, uint32(h+8))) = uint8(ge)
	if uint32((a5+-65)&255) < 26 {
		goto aE
	}
	c3 = 0
aF:
	gf = c3 | a5
	*(*uint8)(unsafe.Add(a, uint32(h+7))) = uint8(gf)
	if uint32((a4+-65)&255) < 26 {
		goto aG
	}
	c4 = 0
aH:
	gg = c4 | a4
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(gg)
	if uint32((a3+-65)&255) < 26 {
		goto aI
	}
	c5 = 0
aJ:
	gh = c5 | a3
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(gh)
	if uint32((a2+-65)&255) < 26 {
		goto aK
	}
	c6 = 0
aL:
	gi = c6 | a2
	*(*uint8)(unsafe.Add(a, uint32(h+4))) = uint8(gi)
	if uint32((a1+-65)&255) < 26 {
		goto aM
	}
	c7 = 0
aN:
	gj = c7 | a1
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(gj)
	if uint32((a0+-65)&255) < 26 {
		goto aO
	}
	c8 = 0
aP:
	gk = c8 | a0
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(gk)
	if uint32((aY+-65)&255) < 26 {
		goto aQ
	}
	c9 = 0
aR:
	gl = c9 | aY
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(gl)
	if uint32((aZ+-65)&255) < 26 {
		goto aS
	}
	da = 0
aT:
	gm = da | aZ
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(gm)
	be = af + 16
	ar = aX + -16
	if 15 < uint32(ar) {
		aX = ar
		af = be
		goto ai
	}
	goto an
ao:
	cV = 32
	goto ap
aq:
	cW = 32
	goto ar
as:
	cX = 32
	goto at
au:
	cY = 32
	goto av
aw:
	cZ = 32
	goto ax
ay:
	c0 = 32
	goto az
aA:
	c1 = 32
	goto aB
aC:
	c2 = 32
	goto aD
aE:
	c3 = 32
	goto aF
aG:
	c4 = 32
	goto aH
aI:
	c5 = 32
	goto aJ
aK:
	c6 = 32
	goto aL
aM:
	c7 = 32
	goto aN
aO:
	c8 = 32
	goto aP
aQ:
	c9 = 32
	goto aR
aS:
	da = 32
	goto aT
al:
	db = 32
	goto am
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if w != ah+bi {
		au = E
		av = F
		t = w
		k = v
		goto ad
	}
	goto aa
a:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(iK-k) {
		goto v
	}
	aW = b + 8
	fL = 2
	iL = m.G0
	Z = iL - 16
	m.G0 = Z
	cN = fL + k
	if uint32(fL) <= uint32(cN) {
		goto aU
	}
	fM = 0
	Fn8633(m, fM, fM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = Q + 2
	if Y == 0 {
		goto h
	}
	if uint32(Y) < uint32(l2) {
		goto aV
	}
	if Y == l2 {
		goto h
	}
	goto r
w:
	if 127807 < uint32(f+-192) {
		goto aW
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>10))+uint32(_consts[15]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h7<<4|int32(uint32(f)>>6)&15)+uint32(_consts[16]))))
	if uint32(aN) < 46 {
		goto aX
	}
	cg = aN + -46
	if 71 <= uint32(aN) {
		goto aY
	}
	eX = 1
	eY = cg << (uint(eX) % 32)
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[17]))))
	iW = *(*int64)(unsafe.Add(a, uint32(h8<<3)+uint32(_consts[18])))
	eZ = eX << (uint(cg) % 32)
	if eZ&33539069 != 0 {
		goto aZ
	}
	fW = -1
a0:
	fX = iW ^ fW
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[19]))))
	fY = base.I64_extend_i32_u(h9)
	if eZ&4258818 == 0 {
		goto a1
	}
	cR = base.I64_rotl(fX, fY&255)
x:
	if base.I32_wrap_i64(int64(uint64(cR)>>(uint(base.I64_extend_i32_u(f))%64)))&1 != 0 {
		goto c
	}
aW:
	if uint32(f) < 453 {
		u = aj
		goto a
	}
	ib = base.B2i32(8071 < uint32(f))
	if 8071 < uint32(f) {
		goto a2
	}
	ch = 1
a3:
	ic = *(*int32)(unsafe.Add(a, uint32(ch<<2)+uint32(_consts[20])))
	if uint32(f) < uint32(ic&2097151) {
		goto a4
	}
	ci = ch
a5:
	e0 = 2
	id = *(*int32)(unsafe.Add(a, uint32(ci<<(uint(e0)%32))+uint32(_consts[20])))
	e1 = 11
	e2 = id << (uint(e1) % 32)
	e3 = f << (uint(e1) % 32)
	cj = ci + base.B2i32(uint32(e2) < uint32(e3)) + base.B2i32(e2 == e3)
	ck = cj << (uint(e0) % 32)
	e4 = 21
	ie = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[20])))
	cl = int32(uint32(ie) >> (uint(e4) % 32))
	if 1 < uint32(cj) {
		e6 = e4
		goto y
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[21])))
	e5 = int32(uint32(ig) >> 21)
	if cj != 0 {
		e6 = e5
		goto y
	}
	e7 = 0
	cm = e5
a6:
	if cm+(cl^-1) == 0 {
		co = cl
		goto z
	}
	e8 = 0
	aO = cl
a7:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[22]))))
	e9 = e8 + ii
	if uint32(f-e7) < uint32(e9) {
		co = aO
		goto z
	}
	cn = aO + 1
	if cm+-1 != cn {
		e8 = e9
		aO = cn
		goto a7
	}
	co = cn
z:
	if co&1 == 0 {
		u = aj
		goto a
	}
	goto c
i:
	if base.I32_wrap_i64(int64(uint64(cQ)>>(uint(base.I64_extend_i32_u(f))%64)))&1 != 0 {
		goto c
	}
	goto w
d:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(W) <= uint32(hV-k) {
		ce = au
		goto A
	}
	aM = b + 8
	hW = m.G0
	X = hW - 16
	m.G0 = X
	cb = W + k
	if uint32(W) <= uint32(cb) {
		goto a8
	}
	eQ = 0
	Fn8633(m, eQ, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	eO = 0
	if uint32(ao) < 2048 {
		C = ao
		W = 2
		aJ = b9
		aK = ca
		aL = eO
		goto d
	}
	if uint32(ao) < 65536 {
		goto a9
	}
	eP = 4
ba:
	C = ao
	W = eP
	aJ = b9
	aK = ca
	aL = eO
	goto d
C:
	eN = 1
	if uint32(aI) < 128 {
		C = aI
		W = eN
		aJ = b7
		aK = b8
		aL = eN
		goto d
	}
	ao = aI
	b9 = b7
	ca = b8
	goto B
bb:
	G = b + 20
	if uint32(d) < 131072 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == -1 {
		ao = d
		b9 = o
		ca = q
		goto B
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e != 0 {
		goto bd
	}
	aI = c
	b7 = o
	b8 = q
	goto C
D:
	if uint32(aA+-65) < 26 {
		goto be
	}
	dP = aA
bf:
	aI = dP
	b7 = dN
	b8 = dO
	goto C
ag:
	if uint32(d) < 192 {
		aA = d
		dN = o
		dO = q
		goto D
	}
	if 256 <= uint32(d) {
		goto bb
	}
	if d == 215 {
		goto bg
	}
	dL = d + 32
bh:
	if 222 < uint32(d) {
		goto bi
	}
	dM = dL
bj:
	C = dM
	W = 2
	aJ = o
	aK = q
	aL = 0
	goto d
ae:
	dK = t + 1
	aA = ai & 255
	dN = dK
	dO = av - t + dK
	goto D
af:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	de = dd<<6 | gq&63
	if !(4294967280 <= uint32(ai)) {
		d = de | bn<<12
		o = t + 3
		goto s
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	d = de<<6 | gr&63 | bn<<18&1835008
	o = t + 4
	goto s
t:
	ak = l1 + Q
bk:
	df = -1
	dg = ak + df
	bo = int32(*(*int8)(unsafe.Add(a, uint32(dg))))
	if df < bo {
		aw = bo
		br = dg
		goto bl
	}
	dh = ak + -2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	dj = base.I32_extend8_s(di)
	if dj < -64 {
		goto bm
	}
	bp = di & 31
	bq = dh
bn:
	r = bp<<6 | bo&63
	if 2 <= uint32(bp) {
		goto bo
	}
	aw = r
	br = bq
bl:
	dq = aw + -39
	if uint32(dq) <= 19 {
		goto bp
	}
bq:
	switch aw + -94 {
	case 0, 2:
		az = br
		goto j
	default:
		f = aw
	}
E:
	if uint32(f&2097119+-65) < 26 {
		goto c
	}
	if uint32(f) < 170 {
		u = aj
		goto a
	}
	if 125951 < uint32(f) {
		goto w
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>10))+uint32(_consts[23]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(gE<<4|int32(uint32(f)>>6)&15)+uint32(_consts[24]))))
	if uint32(ay) < 62 {
		goto br
	}
	bE = ay + -62
	if 83 <= uint32(ay) {
		goto bs
	}
	dH = 1
	dI = bE << (uint(dH) % 32)
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[25]))))
	iT = *(*int64)(unsafe.Add(a, uint32(gF<<3)+uint32(_consts[26])))
	dJ = dH << (uint(bE) % 32)
	if dJ&1046526 != 0 {
		goto bt
	}
	fS = -1
bu:
	fT = iT ^ fS
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[27]))))
	fU = base.I64_extend_i32_u(gG)
	if dJ&1247233 == 0 {
		goto bv
	}
	cQ = base.I64_rotl(fT, fU&255)
	goto i
ah:
	gs = int32(*(*int8)(unsafe.Add(a, uint32(l1+Q))))
	if gs < -64 {
		goto q
	}
	goto t
bs:
	gH = m.G0
	L = gH - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 21
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bE
	fV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = fV | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = fV | base.I64_extend_i32_u(L+12)
	Fn8594(m, 16778292, L+16, 19630200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	iU = *(*int64)(unsafe.Add(a, uint32(ay<<3)+uint32(_consts[26])))
	cQ = iU
	goto i
bv:
	cQ = int64(uint64(fT) >> (uint(fU) % 64))
	goto i
j:
	if l1 != az {
		ak = az
		goto bk
	}
	u = aj
	goto a
bp:
	if int32(1)<<(uint(dq)%32)&524417 == 0 {
		goto bq
	}
	az = br
	goto j
bo:
	if uint32(r) <= 167 {
		f = r
		goto E
	}
	dr = 0
	if uint32(r) < 73459 {
		goto bw
	}
	bs = 18
bx:
	ds = bs | 9
	gu = *(*int32)(unsafe.Add(a, uint32(ds<<2)+uint32(_consts[28])))
	if uint32(r) < uint32(gu&2097151) {
		goto by
	}
	bt = ds
bz:
	dt = bt | 4
	gv = *(*int32)(unsafe.Add(a, uint32(dt<<2)+uint32(_consts[28])))
	if uint32(r) < uint32(gv&2097151) {
		goto bA
	}
	bu = dt
bB:
	du = 2
	dv = bu + du
	gw = *(*int32)(unsafe.Add(a, uint32(dv<<(uint(du)%32))+uint32(_consts[28])))
	if uint32(r) < uint32(gw&2097151) {
		goto bC
	}
	bv = dv
bD:
	dw = bv + 1
	gx = *(*int32)(unsafe.Add(a, uint32(dw<<2)+uint32(_consts[28])))
	if uint32(r) < uint32(gx&2097151) {
		goto bE
	}
	bw = dw
bF:
	dx = bw + 1
	gy = *(*int32)(unsafe.Add(a, uint32(dx<<2)+uint32(_consts[28])))
	if uint32(r) < uint32(gy&2097151) {
		goto bG
	}
	bx = dx
bH:
	dy = 2
	gz = *(*int32)(unsafe.Add(a, uint32(bx<<(uint(dy)%32))+uint32(_consts[28])))
	dz = 11
	dA = gz << (uint(dz) % 32)
	dB = r << (uint(dz) % 32)
	by = base.B2i32(dA == dB) + base.B2i32(uint32(dA) < uint32(dB)) + bx
	bz = by << (uint(dy) % 32)
	gA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[28])))
	bA = int32(uint32(gA) >> 21)
	if 34 < uint32(by) {
		dD = 927
		goto bI
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[29])))
	dC = int32(uint32(gB) >> 21)
	if by == 0 {
		dE = dr
		bB = dC
		goto bJ
	}
	dD = dC
bI:
	gC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[30])))
	dE = gC & 2097151
	bB = dD
bJ:
	if bB+(bA^-1) == 0 {
		bD = bA
		goto F
	}
	dF = 0
	ax = bA
bK:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[31]))))
	dG = dF + gD
	if uint32(r-dE) < uint32(dG) {
		bD = ax
		goto F
	}
	bC = ax + 1
	if bB+-1 != bC {
		dF = dG
		ax = bC
		goto bK
	}
	bD = bC
F:
	if bD&1 != 0 {
		az = bq
		goto j
	}
	f = r
	goto E
bm:
	dk = ak + -3
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	dm = base.I32_extend8_s(dl)
	if dm < -64 {
		goto bL
	}
	do = dl & 15
	dp = dk
bM:
	bp = do<<6 | dj&63
	bq = dp
	goto bn
bL:
	dn = ak + -4
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	do = gt&7<<6 | dm&63
	dp = dn
	goto bM
bw:
	bs = dr
	goto bx
by:
	bt = bs
	goto bz
bA:
	bu = bt
	goto bB
bC:
	bv = bu
	goto bD
bE:
	bw = bv
	goto bF
bG:
	bx = bw
	goto bH
bt:
	fS = 0
	goto bu
bg:
	dL = d
	goto bh
bi:
	dM = d
	goto bj
be:
	dP = aA | 32
	goto bf
bc:
	aa = int32(uint32(d)>>16) * 24
	dQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	switch dR {
	case 0:
		goto k
	case 1:
		dV = 0
		goto bN
	default:
	}
	bF = 0
	bG = dR
bO:
	dS = int32(uint32(bG) >> 1)
	dT = dS + bF
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(dQ+dT*6))))
	if uint32(d&65535) < uint32(gI) {
		goto bP
	}
	bH = dT
bQ:
	dU = bG - dS
	if 1 < uint32(dU) {
		bF = bH
		bG = dU
		goto bO
	}
	dV = bH
bN:
	aB = dQ + dV*6
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	dW = d & 65535
	if uint32(dW) < uint32(bI) {
		goto k
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB+2))))
	if uint32((bI+gJ)&65535) < uint32(dW) {
		goto k
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+3)))
	if (bI^d)&gK&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(G)+4)) = 0
		gL = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
		*(*int32)(unsafe.Add(a, uint32(G))) = d&65536 | (gL+d)&65535
		goto e
	}
k:
	dX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[35])))
	switch dY {
	case 0:
		goto bR
	case 1:
		d2 = 0
		goto bS
	default:
	}
	bJ = 0
	bK = dY
bT:
	dZ = int32(uint32(bK) >> 1)
	d0 = dZ + bJ
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(dX+d0<<3))))
	if uint32(d&65535) < uint32(gM) {
		goto bU
	}
	bL = d0
bV:
	d1 = bK - dZ
	if 1 < uint32(d1) {
		bJ = bL
		bK = d1
		goto bT
	}
	d2 = bL
bS:
	aC = dX + d2<<3
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if gN == d&65535 {
		goto bW
	}
bR:
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	if d3 == 0 {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	al = gO
	d4 = d3 << 4
bX:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if gS == d&65535 {
		goto bY
	}
	d5 = d4 + -16
	if d5 == 0 {
		goto G
	}
	al = al + 16
	d4 = d5
	goto bX
bP:
	bH = bF
	goto bQ
G:
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	goto e
bW:
	bM = d & 65536
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+6)))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bM | gP
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+4)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bM | gQ
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bM | gR
	goto e
bU:
	bL = bJ
	goto bV
bY:
	gT = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = gT
	iV = *(*int64)(unsafe.Add(a, uint32(al)+4))
	*(*int64)(unsafe.Add(a, uint32(G))) = iV
	goto e
bd:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s != 0 {
		goto bZ
	}
	gU = base.B2i32(uint32(c) < 128)
	if gU == 0 {
		goto b0
	}
	ab = 1
H:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ab) <= uint32(gV-k) {
		eb = au
		goto I
	}
	aD = b + 8
	gW = m.G0
	R = gW - 16
	m.G0 = R
	bN = ab + k
	if uint32(ab) <= uint32(bN) {
		goto b1
	}
	d7 = 0
	Fn8633(m, d7, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = ab + k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	hJ = base.B2i32(uint32(e) < 128)
	if hJ == 0 {
		goto b2
	}
	I = 1
J:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(I) <= uint32(hK-O) {
		goto K
	}
	aH = b + 8
	hL = m.G0
	V = hL - 16
	m.G0 = V
	b3 = I + O
	if uint32(I) <= uint32(b3) {
		goto b3
	}
	eG = 0
	Fn8633(m, eG, eG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = ac + k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	hk = base.B2i32(uint32(e) < 128)
	if hk == 0 {
		goto b4
	}
	ad = 1
L:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ad) <= uint32(hl-am) {
		goto M
	}
	aF = b + 8
	hm = m.G0
	T = hm - 16
	m.G0 = T
	bV = ad + am
	if uint32(ad) <= uint32(bV) {
		goto b5
	}
	ep = 0
	Fn8633(m, ep, ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(c)
	goto g
b7:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c)
	goto f
bZ:
	g7 = base.B2i32(uint32(c) < 128)
	if g7 == 0 {
		goto b8
	}
	ac = 1
N:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ac) <= uint32(g8-k) {
		ek = au
		goto O
	}
	aE = b + 8
	g9 = m.G0
	S = g9 - 16
	m.G0 = S
	bR = ac + k
	if uint32(ac) <= uint32(bR) {
		goto b9
	}
	eg = 0
	Fn8633(m, eg, eg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	if !(2048 <= uint32(c)) {
		ab = 2
		goto H
	}
	if uint32(c) < 65536 {
		goto ca
	}
	d6 = 4
cb:
	ab = d6
	goto H
ca:
	d6 = 3
	goto cb
I:
	x = eb + k
	if uint32(c) < 128 {
		goto b7
	}
	bQ = c&63 | -128
	ec = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto cc
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(bQ)
	g3 = ec | 192
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(g3)
	goto f
cd:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eb = g2
	goto I
b1:
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	gX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d9 = d8 << 1
	if uint32(bN) < uint32(d9) {
		goto ce
	}
	bO = bN
cf:
	ea = 8
	if uint32(ea) < uint32(bO) {
		goto cg
	}
	bP = ea
ch:
	Fn11123(m, R+4, d8, gX, bP)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if gY != 1 {
		goto ci
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, gZ, g0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	bO = d9
	goto cf
cg:
	bP = bO
	goto ch
ci:
	g1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = g1
	m.G0 = R + 16
	goto cd
cc:
	ed = int32(uint32(c) >> 12)
	ee = ec&63 | -128
	if !(65535 < uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(bQ)
		*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(ee)
		g4 = ed | 224
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(g4)
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(ee)
	g5 = ed&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(g5)
	g6 = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(g6)
	goto f
b8:
	if !(2048 <= uint32(c)) {
		ac = 2
		goto N
	}
	if uint32(c) < 65536 {
		goto cj
	}
	ef = 4
ck:
	ac = ef
	goto N
cj:
	ef = 3
	goto ck
O:
	y = ek + k
	if uint32(c) < 128 {
		goto b6
	}
	bU = c&63 | -128
	el = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto cl
	}
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(bU)
	hg = el | 192
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(hg)
	goto g
cm:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ek = hf
	goto O
b9:
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	ha = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ei = eh << 1
	if uint32(bR) < uint32(ei) {
		goto cn
	}
	bS = bR
co:
	ej = 8
	if uint32(ej) < uint32(bS) {
		goto cp
	}
	bT = ej
cq:
	Fn11123(m, S+4, eh, ha, bT)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if hb != 1 {
		goto cr
	}
	hc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8633(m, hc, hd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	bS = ei
	goto co
cp:
	bT = bS
	goto cq
cr:
	he = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bT
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = he
	m.G0 = S + 16
	goto cm
cl:
	em = int32(uint32(c) >> 12)
	en = el&63 | -128
	if !(65535 < uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(bU)
		*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(en)
		hh = em | 224
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(hh)
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(y)+3)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(en)
	hi = em&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(hi)
	hj = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(hj)
	goto g
b4:
	if !(2048 <= uint32(e)) {
		ad = 2
		goto L
	}
	if uint32(e) < 65536 {
		goto cs
	}
	eo = 4
ct:
	ad = eo
	goto L
cs:
	eo = 3
	goto ct
M:
	et = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = et + am
	if uint32(e) < 128 {
		goto cu
	}
	bY = e&63 | -128
	eu = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto cv
	}
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(bY)
	hs = eu | 192
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(hs)
l:
	N = ad + am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	hw = base.B2i32(uint32(s) < 128)
	if hw == 0 {
		goto cw
	}
	H = 1
P:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(H) <= uint32(hx-N) {
		ae = et
		goto Q
	}
	aG = b + 8
	hy = m.G0
	U = hy - 16
	m.G0 = U
	bZ = H + N
	if uint32(H) <= uint32(bZ) {
		goto cx
	}
	ey = 0
	Fn8633(m, ey, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	goto M
b5:
	eq = *(*int32)(unsafe.Add(a, uint32(aF)))
	hn = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	er = eq << 1
	if uint32(bV) < uint32(er) {
		goto cz
	}
	bW = bV
cA:
	es = 8
	if uint32(es) < uint32(bW) {
		goto cB
	}
	bX = es
cC:
	Fn11123(m, T+4, eq, hn, bX)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ho != 1 {
		goto cD
	}
	hp = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn8633(m, hp, hq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	bW = er
	goto cA
cB:
	bX = bW
	goto cC
cD:
	hr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = hr
	m.G0 = T + 16
	goto cy
cu:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e)
	goto l
cv:
	ev = int32(uint32(e) >> 12)
	ew = eu&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(bY)
		*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(ew)
		ht = ev | 224
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ht)
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(z)+3)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(ew)
	hu = ev&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(hu)
	hv = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(hv)
	goto l
cw:
	if !(2048 <= uint32(s)) {
		H = 2
		goto P
	}
	if uint32(s) < 65536 {
		goto cE
	}
	ex = 4
cF:
	H = ex
	goto P
cE:
	ex = 3
	goto cF
Q:
	A = ae + N
	if uint32(s) < 128 {
		goto cG
	}
	b2 = s&63 | -128
	eC = int32(uint32(s) >> 6)
	if 2048 <= uint32(s) {
		goto cH
	}
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(b2)
	hF = eC | 192
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(hF)
	E = ae
	v = H + N
	w = o
	F = q
	goto b
cI:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = hE
	goto Q
cx:
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	hz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eA = ez << 1
	if uint32(bZ) < uint32(eA) {
		goto cJ
	}
	b0 = bZ
cK:
	eB = 8
	if uint32(eB) < uint32(b0) {
		goto cL
	}
	b1 = eB
cM:
	Fn11123(m, U+4, ez, hz, b1)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if hA != 1 {
		goto cN
	}
	hB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn8633(m, hB, hC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	b0 = eA
	goto cK
cL:
	b1 = b0
	goto cM
cN:
	hD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = hD
	m.G0 = U + 16
	goto cI
cH:
	eD = int32(uint32(s) >> 12)
	eE = eC&63 | -128
	if 65535 < uint32(s) {
		goto cO
	}
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(eE)
	hG = eD | 224
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(hG)
	E = ae
	v = H + N
	w = o
	F = q
	goto b
cG:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(s)
	E = ae
	v = H + N
	w = o
	F = q
	goto b
cO:
	*(*uint8)(unsafe.Add(a, uint32(A)+3)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(eE)
	hH = eD&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(hH)
	hI = int32(uint32(s)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(hI)
	E = ae
	v = H + N
	w = o
	F = q
	goto b
b2:
	if !(2048 <= uint32(e)) {
		I = 2
		goto J
	}
	if uint32(e) < 65536 {
		goto cP
	}
	eF = 4
cQ:
	I = eF
	goto J
cP:
	eF = 3
	goto cQ
K:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = an + O
	if uint32(e) < 128 {
		goto cR
	}
	b6 = e&63 | -128
	eK = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto cS
	}
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(b6)
	hR = eK | 192
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hR)
	E = an
	v = I + O
	w = o
	F = q
	goto b
b3:
	eH = *(*int32)(unsafe.Add(a, uint32(aH)))
	hM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eI = eH << 1
	if uint32(b3) < uint32(eI) {
		goto cT
	}
	b4 = b3
cU:
	eJ = 8
	if uint32(eJ) < uint32(b4) {
		goto cV
	}
	b5 = eJ
cW:
	Fn11123(m, V+4, eH, hM, b5)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if hN != 1 {
		goto cX
	}
	hO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn8633(m, hO, hP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	b4 = eI
	goto cU
cV:
	b5 = b4
	goto cW
cX:
	hQ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = b5
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = hQ
	m.G0 = V + 16
	goto K
cS:
	eL = int32(uint32(e) >> 12)
	eM = eK&63 | -128
	if 65535 < uint32(e) {
		goto cY
	}
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(eM)
	hS = eL | 224
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hS)
	E = an
	v = I + O
	w = o
	F = q
	goto b
cR:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(e)
	E = an
	v = I + O
	w = o
	F = q
	goto b
cY:
	*(*uint8)(unsafe.Add(a, uint32(B)+3)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(eM)
	hT = eL&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(hT)
	hU = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hU)
	E = an
	v = I + O
	w = o
	F = q
	goto b
a9:
	eP = 3
	goto ba
A:
	D = ce + k
	if aL != 0 {
		goto cZ
	}
	cf = C&63 | -128
	eU = int32(uint32(C) >> 6)
	if 2048 <= uint32(C) {
		goto c0
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(cf)
	h3 = eU | 192
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(h3)
m:
	E = ce
	v = W + k
	w = aJ
	F = aK
	goto b
c1:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ce = h2
	goto A
a8:
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	hX = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eS = eR << 1
	if uint32(cb) < uint32(eS) {
		goto c2
	}
	cc = cb
c3:
	eT = 8
	if uint32(eT) < uint32(cc) {
		goto c4
	}
	cd = eT
c5:
	Fn11123(m, X+4, eR, hX, cd)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if hY != 1 {
		goto c6
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn8633(m, hZ, h0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	cc = eS
	goto c3
c4:
	cd = cc
	goto c5
c6:
	h1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cd
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = h1
	m.G0 = X + 16
	goto c1
c0:
	eV = int32(uint32(C) >> 12)
	eW = eU&63 | -128
	if 65535 < uint32(C) {
		goto c7
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(eW)
	h4 = eV | 224
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(h4)
	goto m
cZ:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(C)
	goto m
c7:
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(eW)
	h5 = eV&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(h5)
	h6 = int32(uint32(C)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(h6)
	goto m
aY:
	ia = m.G0
	P = ia - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cg
	fZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = fZ | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = fZ | base.I64_extend_i32_u(P+12)
	Fn8594(m, 16778292, P+16, 19630200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	iX = *(*int64)(unsafe.Add(a, uint32(aN<<3)+uint32(_consts[18])))
	cR = iX
	goto x
aZ:
	fW = 0
	goto a0
a1:
	cR = int64(uint64(fX) >> (uint(fY) % 64))
	goto x
a2:
	ch = 2
	goto a3
a4:
	ci = ib
	goto a5
y:
	ih = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[38])))
	e7 = ih & 2097151
	cm = e6
	goto a6
h:
	ap = 130
	if Y == l2 {
		u = ap
		goto a
	}
	J = l1 + Y
c8:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if aq <= -1 {
		goto c9
	}
	aR = aq & 255
	cC = J + 1
da:
	fs = aR + -39
	if 19 < uint32(fs) {
		goto db
	}
	if int32(1)<<(uint(fs)%32)&524417 != 0 {
		aV = cC
		goto n
	}
db:
	switch aR + -94 {
	case 0, 2:
		aV = cC
		goto n
	default:
		g = aR
	}
R:
	if uint32(g&2097119+-65) < 26 {
		goto o
	}
	if uint32(g) < 170 {
		u = ap
		goto a
	}
	if 125951 < uint32(g) {
		fw = 0
		goto dc
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>10))+uint32(_consts[23]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ix<<4|int32(uint32(g)>>6)&15)+uint32(_consts[24]))))
	if uint32(aS) < 62 {
		goto dd
	}
	cD = aS + -62
	if 83 <= uint32(aS) {
		goto de
	}
	ft = 1
	fu = cD << (uint(ft) % 32)
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[25]))))
	iY = *(*int64)(unsafe.Add(a, uint32(iy<<3)+uint32(_consts[26])))
	fv = ft << (uint(cD) % 32)
	if fv&1046526 != 0 {
		goto df
	}
	f0 = -1
dg:
	f1 = iY ^ f0
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[27]))))
	f2 = base.I64_extend_i32_u(iz)
	if fv&1247233 == 0 {
		goto dh
	}
	cS = base.I64_rotl(f1, f2&255)
S:
	fw = base.I32_wrap_i64(int64(uint64(cS) >> (uint(base.I64_extend_i32_u(g)) % 64)))
dc:
	if fw&1 != 0 {
		goto o
	}
	if 127807 < uint32(g+-192) {
		fA = 0
		goto di
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>10))+uint32(_consts[15]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(iA<<4|int32(uint32(g)>>6)&15)+uint32(_consts[16]))))
	if uint32(aT) < 46 {
		goto dj
	}
	cE = aT + -46
	if 71 <= uint32(aT) {
		goto dk
	}
	fx = 1
	fy = cE << (uint(fx) % 32)
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[17]))))
	i0 = *(*int64)(unsafe.Add(a, uint32(iB<<3)+uint32(_consts[18])))
	fz = fx << (uint(cE) % 32)
	if fz&33539069 != 0 {
		goto dl
	}
	f3 = -1
dm:
	f4 = i0 ^ f3
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[19]))))
	f5 = base.I64_extend_i32_u(iC)
	if fz&4258818 == 0 {
		goto dn
	}
	cT = base.I64_rotl(f4, f5&255)
T:
	fA = base.I32_wrap_i64(int64(uint64(cT) >> (uint(base.I64_extend_i32_u(g)) % 64)))
di:
	if fA&1 != 0 {
		goto o
	}
	if uint32(g) < 453 {
		u = ap
		goto a
	}
	iD = base.B2i32(8071 < uint32(g))
	if 8071 < uint32(g) {
		goto do
	}
	cF = 1
dp:
	iE = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[20])))
	if uint32(g) < uint32(iE&2097151) {
		goto dq
	}
	cG = cF
dr:
	fB = 2
	iF = *(*int32)(unsafe.Add(a, uint32(cG<<(uint(fB)%32))+uint32(_consts[20])))
	fC = 11
	fD = iF << (uint(fC) % 32)
	fE = g << (uint(fC) % 32)
	cH = cG + base.B2i32(uint32(fD) < uint32(fE)) + base.B2i32(fD == fE)
	cI = cH << (uint(fB) % 32)
	fF = 21
	iG = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[20])))
	cJ = int32(uint32(iG) >> (uint(fF) % 32))
	if 1 < uint32(cH) {
		fH = fF
		goto U
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[21])))
	fG = int32(uint32(iH) >> 21)
	if cH != 0 {
		fH = fG
		goto U
	}
	fI = 0
	cK = fG
ds:
	if cK+(cJ^-1) == 0 {
		cM = cJ
		goto V
	}
	fJ = 0
	aU = cJ
dt:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[22]))))
	fK = fJ + iJ
	if uint32(g-fI) < uint32(fK) {
		cM = aU
		goto V
	}
	cL = aU + 1
	if cK+-1 != cL {
		fJ = fK
		aU = cL
		goto dt
	}
	cM = cL
V:
	if cM&1 == 0 {
		u = ap
		goto a
	}
o:
	u = 131
	goto a
aV:
	ij = int32(*(*int8)(unsafe.Add(a, uint32(l1+Y))))
	if ij < -64 {
		goto r
	}
	goto h
du:
	u = ap
	goto a
n:
	if aV != l1+l2 {
		J = aV
		goto c8
	}
	goto du
c9:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	fa = ik & 63
	cp = aq & 31
	if 4294967263 < uint32(aq) {
		goto dv
	}
	p = cp<<6 | fa
	aP = J + 2
W:
	if uint32(p) < 128 {
		aR = p
		cC = aP
		goto da
	}
	if uint32(p) <= 167 {
		g = p
		goto R
	}
	fc = 0
	if uint32(p) < 73459 {
		goto dw
	}
	cq = 18
dx:
	fd = cq | 9
	in = *(*int32)(unsafe.Add(a, uint32(fd<<2)+uint32(_consts[28])))
	if uint32(p) < uint32(in&2097151) {
		goto dy
	}
	cr = fd
dz:
	fe = cr | 4
	io = *(*int32)(unsafe.Add(a, uint32(fe<<2)+uint32(_consts[28])))
	if uint32(p) < uint32(io&2097151) {
		goto dA
	}
	cs = fe
dB:
	ff = 2
	fg = cs + ff
	ip = *(*int32)(unsafe.Add(a, uint32(fg<<(uint(ff)%32))+uint32(_consts[28])))
	if uint32(p) < uint32(ip&2097151) {
		goto dC
	}
	ct = fg
dD:
	fh = ct + 1
	iq = *(*int32)(unsafe.Add(a, uint32(fh<<2)+uint32(_consts[28])))
	if uint32(p) < uint32(iq&2097151) {
		goto dE
	}
	cu = fh
dF:
	fi = cu + 1
	ir = *(*int32)(unsafe.Add(a, uint32(fi<<2)+uint32(_consts[28])))
	if uint32(p) < uint32(ir&2097151) {
		goto dG
	}
	cv = fi
dH:
	fj = 2
	is = *(*int32)(unsafe.Add(a, uint32(cv<<(uint(fj)%32))+uint32(_consts[28])))
	fk = 11
	fl = is << (uint(fk) % 32)
	fm = p << (uint(fk) % 32)
	cw = base.B2i32(fl == fm) + base.B2i32(uint32(fl) < uint32(fm)) + cv
	cx = cw << (uint(fj) % 32)
	it = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[28])))
	cy = int32(uint32(it) >> 21)
	if 34 < uint32(cw) {
		fo = 927
		goto dI
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[29])))
	fn = int32(uint32(iu) >> 21)
	if cw == 0 {
		fp = fc
		cz = fn
		goto dJ
	}
	fo = fn
dI:
	iv = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[30])))
	fp = iv & 2097151
	cz = fo
dJ:
	if cz+(cy^-1) == 0 {
		cB = cy
		goto X
	}
	fq = 0
	aQ = cy
dK:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[31]))))
	fr = fq + iw
	if uint32(p-fp) < uint32(fr) {
		cB = aQ
		goto X
	}
	cA = aQ + 1
	if cz+-1 != cA {
		fq = fr
		aQ = cA
		goto dK
	}
	cB = cA
X:
	if cB&1 != 0 {
		aV = aP
		goto n
	}
	g = p
	goto R
dv:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	fb = fa<<6 | il&63
	if !(4294967280 <= uint32(aq)) {
		p = fb | cp<<12
		aP = J + 3
		goto W
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	p = fb<<6 | im&63 | cp<<18&1835008
	aP = J + 4
	goto W
dw:
	cq = fc
	goto dx
dy:
	cr = cq
	goto dz
dA:
	cs = cr
	goto dB
dC:
	ct = cs
	goto dD
dE:
	cu = ct
	goto dF
dG:
	cv = cu
	goto dH
de:
	Fn8611(m, cD, 21, 19630200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	iZ = *(*int64)(unsafe.Add(a, uint32(aS<<3)+uint32(_consts[26])))
	cS = iZ
	goto S
df:
	f0 = 0
	goto dg
dh:
	cS = int64(uint64(f1) >> (uint(f2) % 64))
	goto S
dk:
	Fn8611(m, cE, 25, 19630200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	i1 = *(*int64)(unsafe.Add(a, uint32(aT<<3)+uint32(_consts[18])))
	cT = i1
	goto T
dl:
	f3 = 0
	goto dm
dn:
	cT = int64(uint64(f4) >> (uint(f5) % 64))
	goto T
do:
	cF = 2
	goto dp
dq:
	cG = iD
	goto dr
U:
	iI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[38])))
	fI = iI & 2097151
	cK = fH
	goto ds
v:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fR = fQ + k
	*(*uint8)(unsafe.Add(a, uint32(fR)+1)) = uint8(u)
	iR = 207
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(iR)
	E = fQ
	v = k + 2
	w = o
	F = q
	goto b
aU:
	fN = *(*int32)(unsafe.Add(a, uint32(aW)))
	iM = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fO = fN << 1
	if uint32(cN) < uint32(fO) {
		goto dL
	}
	cO = cN
dM:
	fP = 8
	if uint32(fP) < uint32(cO) {
		goto dN
	}
	cP = fP
dO:
	Fn11123(m, Z+4, fN, iM, cP)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if iN != 1 {
		goto dP
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn8633(m, iO, iP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	cO = fO
	goto dM
dN:
	cP = cO
	goto dO
dP:
	iQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cP
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = iQ
	m.G0 = Z + 16
	goto v
}
func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eD, b, eE, bs, eF, eG, eH, bt, eI, eJ, s, bu, bv, eK, eL, eM int32
	var eN, bw, ad, eO, o, eP, eQ, eR, eS, bx, eT, eU, t, by, bz, eV int32
	var eW, eX, eY, bA, O, aP, eZ, u, aQ, e0, e1, e2, bB, bC, E, e3 int32
	var bD, bE, e4, bF, e5, bG, bH, e6, bI, bJ, bK, e7, P, bL, bM, bN int32
	var ae, af, ag, c, e8, e9, bO, F, bP, ah, bQ, fa, fb, bR, ai, fc int32
	var fd, fe, ff, G, bS, bT, fg, fh, fi, fj, aj, bU, fk, bV, i, fl int32
	var H, ak, bW, al, bX, bY, fm, bZ, aR, fn, aS, b0, am, Q, b1, aT int32
	var fo, aU, b2, l, fp, fq, fr, b3, fs, ft, v, b4, b5, fu, fv, fw int32
	var fx, b6, fy, j, fz, fA, b7, fB, g, b8, an, fC, ao, fD, fE, fF int32
	var fG, ap, fH, fI, b9, ca, cb, fJ, fK, aV, aW, fL, cc, aq, ar, as int32
	var at, au, n, cd, fM, fN, p, fO, aX, fP, fQ, e, ce, f, cf, fR int32
	var fS, cg, ch, av, ci, cj, ck, cl, fT, aY, aw, fU, fV, fW, fX, fY int32
	var cm, cn, aZ, co, cp, fZ, cq, f0, a0, cr, R, cs, ct, cu, cv, cw int32
	var I, f1, f2, f3, f4, a1, a2, cx, cy, cz, cA, a3, f5, cB, cC, a4 int32
	var cD, f6, cE, d, f7, f8, f9, ga, gb, gc, gd, cF, J, cG, ax, cH int32
	var ge, gf, gg, cI, gh, gi, w, cJ, cK, gj, gk, gl, gm, cL, k, gn int32
	var cM, gp, h, cN, ay, gq, az, gr, gs, gt, gu, aA, gv, gw, cO, cP int32
	var cQ, gx, gy, gz, gA, gB, cR, gC, gD, x, cS, cT, gE, gF, gG, gH int32
	var cU, gI, gJ, gK, gL, gM, gN, cV, gO, gP, y, cW, cX, gQ, gR, gS int32
	var gT, cY, S, a5, gU, z, a6, gV, gW, gX, cZ, c0, K, gY, c1, c2 int32
	var gZ, c3, g0, c4, c5, g1, c6, c7, c8, g2, T, c9, da, db, aB, aC int32
	var aD, q, U, g3, a7, aE, g4, g5, g6, L, aF, dc, N, g7, g8, g9 int32
	var dd, ha, hb, A, de, df, hc, hd, he, hf, dg, hg, B, hh, dh, di int32
	var V, hi, hj, dj, dk, W, hk, hl, dl, dm, a8, dn, hm, do, hn, ho int32
	var hp, dp, dq, a9, dr, hq, hr, ds, dt, du, dv, hs, dw, ht, hu, r int32
	var hv, aG, hw, hx, dx, dy, dz, dA, dB, dC, ba, dD, dE, dF, X, dG int32
	var dH, dI, hy, C, dJ, aH, hz, hA, dK, dL, Y, hB, hC, dM, dN, bb int32
	var dO, Z, hD, hE, dP, dQ, dR, hF, hG, aI, bc, dS, bd, dT, be, bf int32
	var dU, bg, dV, dW, bh, dX, aJ, hH, hI, dY, dZ, d0, d1, hJ, d2, aa int32
	var d3, d4, d5, d6, d7, d8, d9, hK, D, ea, aK, hL, hM, eb, ec, ab int32
	var hN, hO, ed, ee, bi, ef, ac, hP, hQ, eg, eh, ei, hR, hS, aL, bj int32
	var ej, bk, ek, bl, bm, el, bn, em, en, bo, eo, aM, hT, hU, ep, eq int32
	var er, es, hV, et, eu int32
	var bp, ev, ew, ex, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, ey, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp int64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, bq, jz, ez, eA, aN, jA, jB int64
	var jC, jD, jE, br, jF, eB, eC, aO int64
	_, _, _, _, _, _, _, _, _ = eF, eQ, e6, fp, ge, gz, gL, g1, g7
	eD = m.G0
	b = eD - 560
	m.G0 = b
	Fn9486(m, b+512, l1, l2, 2)
	a = m.M
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if eE != 1 {
		goto af
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+82)) = bp
	ev = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = bp
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bp
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ex
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ew
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 560
	return
af:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	eF = 0
	hW = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hW
	eG = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 559
	if eG == 2 {
		bw = 20511420
		goto ag
	}
	eH = 20511416
	bt = b + 52
	eI = 0
	eJ = m.G0
	s = eJ - 32
	m.G0 = s
	bu = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = eI
	bv = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bu
	eK = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eK
	hX = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = hX
	eL = *(*int32)(unsafe.Add(a, _consts[40]))
	if eL != 2 {
		goto ah
	}
	Fn4273(m, bv)
	a = m.M
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = bu
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if eN == eM {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = s + 32
	bw = 20511420
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+512, ad, bw)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if eO != 1 {
		goto ai
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ah:
	Fn8670(m, eH, s+8)
	a = m.M
	goto D
ai:
	o = *(*int32)(unsafe.Add(a, uint32(b)+516))
	eP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn9503(m, b+376, eP)
	a = m.M
	eQ = 0
	h2 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = h2
	eR = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if eR == 2 {
		bA = 20511516
		goto aj
	}
	eS = 20511512
	bx = b + 512
	eT = 0
	eU = m.G0
	t = eU - 32
	m.G0 = t
	by = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = eT
	bz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = by
	eV = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = eV
	h3 = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = h3
	eW = *(*int32)(unsafe.Add(a, _consts[44]))
	if eW != 2 {
		goto ak
	}
	Fn4273(m, bz)
	a = m.M
	eX = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = by
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if eY == eX {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = t + 32
	bA = 20511516
aj:
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	aP = b + 512
	eZ = m.G0
	u = eZ - 16
	m.G0 = u
	aQ = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if aQ == 20193232 {
		goto s
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aQ+84)))
	if e0&536870912 != 0 {
		goto s
	}
	e1 = Fn2627(m, aQ, 20193232)
	a = m.M
	if e1 != 0 {
		goto s
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	ag = -1
F:
	m.G0 = u + 16
	if ag < 0 {
		goto al
	}
	if ag == 0 {
		goto am
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bs != 0 {
		goto an
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+87)))
	if e9&32 != 0 {
		goto ao
	}
	bO = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < bO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = bO + 1
ap:
	F = l0 + 8
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aq:
	ah = Fn12722(m, 8)
	a = m.M
	if ah != 0 {
		goto ar
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8670(m, eS, t+8)
	a = m.M
	goto E
a:
	d8 = b + 424
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if d9 == 0 {
		goto as
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	D = hK + 12
	ea = d9
at:
	aK = *(*int32)(unsafe.Add(a, uint32(D+8)))
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[41]))
	if hL < hM {
		goto au
	}
	Fn8601(m, aK)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(D+-12)))
	if ab == 0 {
		goto e
	}
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[41]))
	if hN < hO {
		goto av
	}
	Fn8601(m, ab)
	a = m.M
e:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if bi == 0 {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ef + -1
	if ef != 1 {
		goto G
	}
	Fn8865(m, D)
	a = m.M
G:
	ac = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ac == 0 {
		goto f
	}
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[41]))
	if hP < hQ {
		goto aw
	}
	Fn8601(m, ac)
	a = m.M
f:
	ei = ea + -1
	if ei != 0 {
		D = D + 36
		ea = ei
		goto at
	}
as:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if hR != 0 {
		hS = *(*int32)(unsafe.Add(a, uint32(b)+428))
		Fn12726(m, hS)
		a = m.M
	}
	aL = b + 376
	bj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bj == 0 {
		goto H
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if ej == 0 {
		goto ax
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	jE = *(*int64)(unsafe.Add(a, uint32(bk)))
	ek = ej
	bl = bk
	bm = bk + 8
	br = (jE ^ -1) & -9187201950435737472
ay:
	if br != 0 {
		bo = bl
		eo = bm
		aO = br
		goto az
	}
	el = bl
	bn = bm
aA:
	em = bn + 8
	en = el + -128
	jF = *(*int64)(unsafe.Add(a, uint32(bn)))
	eB = -9187201950435737472
	eC = jF & eB
	if eC == eB {
		el = en
		bn = em
		goto aA
	}
	bo = en
	eo = em
	aO = eC ^ -9187201950435737472
az:
	aM = *(*int32)(unsafe.Add(a, uint32(bo-base.I32_wrap_i64(base.I64_ctz(aO))<<1&240+-16)))
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[41]))
	if hT < hU {
		goto aB
	}
	Fn8601(m, aM)
	a = m.M
u:
	er = ek + -1
	if er != 0 {
		ek = er
		bl = bo
		bm = eo
		br = (aO + -1) & aO
		goto ay
	}
ax:
	es = bj << 4
	if es+bj == -25 {
		goto H
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aL)))
	Fn12725(m, hV-es+-16)
	a = m.M
H:
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < et {
		goto b
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	if eu != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
	goto b
I:
	Fn2144(m, c)
	a = m.M
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 54
	*(*int32)(unsafe.Add(a, uint32(am))) = 19607640
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = am
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d5
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto a
	}
	goto I
aD:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if l == 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d2 + -1
	if d2 != 1 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+92)))
	Fn8868(m, aa+8)
	a = m.M
	if aa == -1 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d3 + -1
	if d3 != 1 {
		goto J
	}
	Fn12725(m, aa)
	a = m.M
J:
	goto a
g:
	if l == 0 {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dF + -1
	if dF != 1 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+92)))
	Fn8868(m, X+8)
	a = m.M
	if X == -1 {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dG + -1
	if dG != 1 {
		goto h
	}
	Fn12725(m, X)
	a = m.M
h:
	dH = b + 424
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	if dI == 0 {
		goto aE
	}
	hy = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	C = hy + 12
	dJ = dI
aF:
	aH = *(*int32)(unsafe.Add(a, uint32(C+8)))
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[41]))
	if hz < hA {
		goto aG
	}
	Fn8601(m, aH)
	a = m.M
v:
	Y = *(*int32)(unsafe.Add(a, uint32(C+-12)))
	if Y == 0 {
		goto i
	}
	hB = 0
	hC = *(*int32)(unsafe.Add(a, _consts[41]))
	if hB < hC {
		goto aH
	}
	Fn8601(m, Y)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if bb == 0 {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = dO + -1
	if dO != 1 {
		goto K
	}
	Fn8865(m, C)
	a = m.M
K:
	Z = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if Z == 0 {
		goto j
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[41]))
	if hD < hE {
		goto aI
	}
	Fn8601(m, Z)
	a = m.M
j:
	dR = dJ + -1
	if dR != 0 {
		C = C + 36
		dJ = dR
		goto aF
	}
aE:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if hF != 0 {
		hG = *(*int32)(unsafe.Add(a, uint32(b)+428))
		Fn12726(m, hG)
		a = m.M
	}
	aI = b + 376
	bc = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bc == 0 {
		goto L
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if dS == 0 {
		goto aJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aI)))
	jy = *(*int64)(unsafe.Add(a, uint32(bd)))
	dT = dS
	be = bd
	bf = bd + 8
	bq = (jy ^ -1) & -9187201950435737472
aK:
	if bq != 0 {
		bh = be
		dX = bf
		aN = bq
		goto aL
	}
	dU = be
	bg = bf
aM:
	dV = bg + 8
	dW = dU + -128
	jz = *(*int64)(unsafe.Add(a, uint32(bg)))
	ez = -9187201950435737472
	eA = jz & ez
	if eA == ez {
		dU = dW
		bg = dV
		goto aM
	}
	bh = dW
	dX = dV
	aN = eA ^ -9187201950435737472
aL:
	aJ = *(*int32)(unsafe.Add(a, uint32(bh-base.I32_wrap_i64(base.I64_ctz(aN))<<1&240+-16)))
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[41]))
	if hH < hI {
		goto aN
	}
	Fn8601(m, aJ)
	a = m.M
w:
	d0 = dT + -1
	if d0 != 0 {
		dT = d0
		be = bh
		bf = dX
		bq = (aN + -1) & aN
		goto aK
	}
aJ:
	d1 = bc << 4
	if d1+bc == -25 {
		goto L
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	Fn12725(m, hJ-d1+-16)
	a = m.M
L:
	goto b
c:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		goto M
	}
	Fn2144(m, f)
	a = m.M
M:
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto N
	}
	Fn2144(m, e)
	a = m.M
N:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dD {
		goto g
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE
	if dE != 0 {
		goto g
	}
	Fn2144(m, ba)
	a = m.M
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ju = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jx
	goto c
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hw = 0
	hx = *(*int32)(unsafe.Add(a, _consts[41]))
	if hw < hx {
		goto aO
	}
	Fn8601(m, aG)
	a = m.M
	goto c
aP:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fp = 0
	ih = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = ih
	fq = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if fq == 2 {
		b6 = 20511436
		goto aQ
	}
	fr = 20511432
	b3 = b + 512
	fs = 0
	ft = m.G0
	v = ft - 32
	m.G0 = v
	b4 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = fs
	b5 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = b5
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = b4
	fu = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = fu
	ii = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ii
	fv = *(*int32)(unsafe.Add(a, _consts[47]))
	if fv != 2 {
		goto aR
	}
	Fn4273(m, b5)
	a = m.M
	fw = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = b4
	fx = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if fx == fw {
		goto O
	}
	Fn8563(m)
	a = m.M
O:
	m.G0 = v + 32
	b6 = 20511436
aQ:
	if l2 != 0 {
		goto aS
	}
	fy = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(fy)
	aV = 2
aT:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	fL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aW != fL {
		goto P
	}
	cc = 4
	aq = b + 524
	ar = b + 228
	as = b + 532
	at = b + 296 | cc
	au = b + 216 | cc
	n = b + 224
	cd = o
aU:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fM != -1 {
		goto aV
	}
	fN = m.G0
	p = fN - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19590479
	fO = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= b1 {
		l = Q
		goto d
	}
	aT = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		aU = aT
		goto aX
	}
	Fn2144(m, c)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = fo
aX:
	if 1073741823 < aU {
		l = Q
		goto d
	}
	b2 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		l = Q
		goto d
	}
	Fn2144(m, c)
	a = m.M
	l = Q
	goto d
an:
	am = Fn12723(m, 8)
	a = m.M
	if am != 0 {
		goto aC
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if 1073741823 < aS {
		goto a
	}
	b0 = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 == 0 {
		goto I
	}
	goto a
R:
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = fn
	goto Q
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	Fn9226(m, b+512, b+52, l2, l3)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if fm != 1 {
		goto aW
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ig
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bZ {
		goto a
	}
	aR = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		aS = aR
		goto Q
	}
	Fn2144(m, c)
	a = m.M
	goto R
am:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	l = bX
	goto d
al:
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[3]))
	bR = fb + 88
	ai = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = fa
	if ai == 0 {
		goto aZ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fd = *(*int32)(unsafe.Add(a, _consts[48]))
	if fd == 2 {
		goto a0
	}
	fe = 0
	ff = m.G0
	G = ff - 16
	m.G0 = G
	bS = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = fe
	bT = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 559
	fg = *(*int32)(unsafe.Add(a, _consts[48]))
	if fg != 2 {
		goto a1
	}
	Fn4273(m, bT)
	a = m.M
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = bS
	fi = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if fi == fh {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	m.G0 = G + 16
a0:
	fj = *(*int32)(unsafe.Add(a, _consts[49]))
	if fc == fj {
		goto aP
	}
	aj = b + 448
	bU = 0
	fk = m.G0
	bV = 48
	i = fk - bV
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bU)
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(fl)
	Fn11411(m, i+36, i+47)
	a = m.M
	h4 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(aj))) = h7
	m.G0 = i + bV
a2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	al = b + 448
	h8 = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ib
	goto a
s:
	e2 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if e2 != 20225472 {
		goto a3
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if bB != -1 {
		bK = bB
		goto T
	}
a3:
	bC = Fn2165(m, O)
	a = m.M
	if bC != -1 {
		bK = bC
		goto T
	}
	E = Fn4125(m)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bD = *(*int32)(unsafe.Add(a, _consts[11]))
	if e3 == bD {
		goto a4
	}
	Fn4105(m, E)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	ag = -1
	goto F
T:
	e7 = Fn1781(m, ad, O, bK, u+12)
	a = m.M
	if e7 != -3 {
		goto a5
	}
	ae = 0
	af = -1
y:
	*(*int32)(unsafe.Add(a, uint32(aP))) = ae
	ag = af
	goto F
a4:
	bE = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if bE != 20193232 {
		goto a6
	}
	bG = 17036955
	bH = bD
a7:
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	e6 = Fn4103(m, bH, bG, u)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto x
	}
	Fn2144(m, E)
	a = m.M
	goto x
a6:
	e4 = Fn2627(m, bE, 20193232)
	a = m.M
	if e4 != 0 {
		goto a8
	}
	bF = 17036996
a9:
	e5 = *(*int32)(unsafe.Add(a, _consts[11]))
	bG = bF
	bH = e5
	goto a7
a8:
	bF = 17036955
	goto a9
a5:
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if P == 0 {
		bL = 0
		ae = bL
		af = bL
		goto y
	}
	bM = 1
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		ae = P
		af = bM
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bN + 1
	ae = P
	af = bM
	goto y
ba:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto R
ar:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(ah))) = c
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bQ)
	goto ba
aZ:
	H = b + 448
	ak = Fn12722(m, 8)
	a = m.M
	if ak != 0 {
		goto bb
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn11406(m, G+4)
	a = m.M
	goto S
bb:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19765396
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bW)
	goto a2
aR:
	Fn8670(m, fr, v+8)
	a = m.M
	goto O
aS:
	j = b + 176
	fz = *(*int32)(unsafe.Add(a, uint32(l2)))
	fA = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = 0
	fB = m.G0
	g = fB - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = b7
	b8 = Fn1799(m, fz, fA, g+44)
	a = m.M
	if b8 < b7 {
		goto bc
	}
	if b8 == 0 {
		goto bd
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, an)
	a = m.M
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fC == 0 {
		goto be
	}
	ij = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = il
	im = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = im
	b9 = 1
bf:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cb
	if cb != 0 {
		goto m
	}
	Fn2144(m, an)
	a = m.M
m:
	m.G0 = g + 96
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if fJ != 0 {
		goto aD
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	aV = fK
	goto aT
bg:
	Fn8570(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(fI)
	b9 = 0
	goto bf
bd:
	fH = 512
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(fH)
	goto m
bc:
	ao = Fn4125(m)
	a = m.M
	if ao == 0 {
		goto bh
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fE = *(*int32)(unsafe.Add(a, _consts[48]))
	if fE == 2 {
		goto bi
	}
	Fn8564(m, g+95)
	a = m.M
bi:
	fF = *(*int32)(unsafe.Add(a, _consts[49]))
	if fD == fF {
		goto bg
	}
	Fn8565(m, g+56, ao)
	a = m.M
bj:
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(fG)
	ap = g + 56
	in = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = in
	io = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = iq
	goto m
bh:
	Fn8566(m, g+56)
	a = m.M
	goto bj
P:
	hu = m.G0
	r = hu - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19590536
	hv = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn11145(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	goto P
aV:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aX
	fP = Fn1785(m, cd, b+56, b+12, b+512, aX)
	a = m.M
	if fP == 0 {
		goto bl
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fQ + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ce + 1
bm:
	f = *(*int32)(unsafe.Add(a, uint32(b)+512))
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
bn:
	fR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+87)))
	if fS&16 != 0 {
		goto bo
	}
	cg = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < cg {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = cg + 1
bp:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
bq:
	av = Fn12722(m, 8)
	a = m.M
	if av != 0 {
		goto br
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	gb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gb
	iF = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iF
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+87)))
	if gd&32 != 0 {
		goto bt
	}
	cF = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < cF {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = cF + 1
bu:
	J = l0 + 8
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cG + 1
bv:
	ax = Fn12722(m, 8)
	a = m.M
	if ax != 0 {
		goto bw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cp
	if cp != 0 {
		goto U
	}
	Fn2144(m, aZ)
	a = m.M
U:
	Fn9504(m, b+336, l1, l2, l3)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if fZ != 1 {
		goto bx
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ix
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
bo:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cj + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ck = Fn3114(m, e, b+12)
	a = m.M
	if ck != 0 {
		goto bs
	}
	cl = b + 520
	fT = m.G0
	aY = fT - 16
	m.G0 = aY
	aw = Fn4125(m)
	a = m.M
	if aw == 0 {
		goto bz
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fV = *(*int32)(unsafe.Add(a, _consts[48]))
	if fV == 2 {
		goto bA
	}
	Fn8564(m, aY+15)
	a = m.M
bA:
	fW = *(*int32)(unsafe.Add(a, _consts[49]))
	if fU == fW {
		goto bB
	}
	Fn8565(m, cl, aw)
	a = m.M
bC:
	m.G0 = aY + 16
	ir = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = ir
	is = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = it
	fX = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fY
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
	goto k
br:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(av))) = e
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ci)
	goto k
bB:
	Fn8570(m, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8566(m, cl)
	a = m.M
	goto bC
bx:
	cq = b + 336 | 4
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cr = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if R == cr {
		a4 = cr
		goto V
	}
	cs = R & 3
	ct = 0
	if uint32(R) < 4 {
		cx = ct
		cy = ct
		goto bD
	}
	cu = 0
	cv = cu
	cw = cu
	I = a0 + 141
bE:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(I+-108))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(I+-72))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(I+-36))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a1 = cv + f1 + f2 + f3 + f4
	a2 = cw + 4
	if R&-4 != a2 {
		cv = a1
		cw = a2
		I = I + 144
		goto bE
	}
	if cs == 0 {
		a4 = a1
		goto V
	}
	cx = a1
	cy = a2
bD:
	cz = cx
	cA = cs
	a3 = cy*36 + a0 + 33
bF:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cB = cz + f5
	cC = cA + -1
	if cC != 0 {
		cz = cB
		cA = cC
		a3 = a3 + 36
		goto bF
	}
	a4 = cB
V:
	cD = 112
	f6 = m.G0
	cE = f6 - 16
	m.G0 = cE
	d = Fn12722(m, cD)
	a = m.M
	if d != 0 {
		goto bG
	}
	Fn8571(m, 8, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	f7 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(f7)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	iy = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = iD
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = f8
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = f0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(base.B2i32(bs == 0))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	iE = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = iE
	f9 = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = f9
	goto b
bG:
	m.G0 = cE + 16
	goto bH
bt:
	ge = 0
	iG = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = iG
	gf = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if gf == 2 {
		cL = 20511452
		goto bI
	}
	gg = 20511448
	cI = b + 512
	gh = 0
	gi = m.G0
	w = gi - 32
	m.G0 = w
	cJ = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = gh
	cK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = cK
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = cJ
	gj = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = gj
	iH = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = iH
	gk = *(*int32)(unsafe.Add(a, _consts[52]))
	if gk != 2 {
		goto bJ
	}
	Fn4273(m, cK)
	a = m.M
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = cJ
	gm = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if gm == gl {
		goto W
	}
	Fn8563(m)
	a = m.M
W:
	m.G0 = w + 32
	cL = 20511452
bI:
	k = b + 256
	gn = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = 0
	gp = m.G0
	h = gp - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cM
	cN = Fn1799(m, f, gn, h+44)
	a = m.M
	if cN < cM {
		goto bK
	}
	if cN == 0 {
		goto bL
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, ay)
	a = m.M
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gq == 0 {
		goto bM
	}
	iI = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = iL
	cO = 1
bN:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ
	if cQ != 0 {
		goto n
	}
	Fn2144(m, ay)
	a = m.M
n:
	m.G0 = h + 96
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if gx != 1 {
		goto bO
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto l
bP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto l
bw:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(ax))) = f
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cH)
	goto bP
bJ:
	Fn8670(m, gg, w+8)
	a = m.M
	goto W
bQ:
	Fn8570(m, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(gw)
	cO = 0
	goto bN
bL:
	gv = 512
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(gv)
	goto n
bK:
	az = Fn4125(m)
	a = m.M
	if az == 0 {
		goto bR
	}
	gr = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gs = *(*int32)(unsafe.Add(a, _consts[48]))
	if gs == 2 {
		goto bS
	}
	Fn8564(m, h+95)
	a = m.M
bS:
	gt = *(*int32)(unsafe.Add(a, _consts[49]))
	if gr == gt {
		goto bQ
	}
	Fn8565(m, h+56, az)
	a = m.M
bT:
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gu)
	aA = h + 56
	iM = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = iP
	goto n
bR:
	Fn8566(m, h+56)
	a = m.M
	goto bT
bO:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	if gy&1 != 0 {
		goto bU
	}
	gz = 0
	iU = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = iU
	gA = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if gA == 2 {
		cU = 20511468
		goto bV
	}
	gB = 20511464
	cR = b + 512
	gC = 0
	gD = m.G0
	x = gD - 32
	m.G0 = x
	cS = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = gC
	cT = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = cT
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cS
	gE = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = gE
	iV = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = iV
	gF = *(*int32)(unsafe.Add(a, _consts[54]))
	if gF != 2 {
		goto bW
	}
	Fn4273(m, cT)
	a = m.M
	gG = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = cS
	gH = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if gH == gG {
		goto X
	}
	Fn8563(m)
	a = m.M
X:
	m.G0 = x + 32
	cU = 20511468
bV:
	gI = *(*int32)(unsafe.Add(a, uint32(cU)))
	Fn9505(m, b+296, f, gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if gJ == 0 {
		goto bX
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto l
o:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto Y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		goto Y
	}
	Fn2144(m, f)
	a = m.M
Y:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto Z
	}
	Fn2144(m, e)
	a = m.M
Z:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ht = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if hs == ht {
		cd = dw
		goto aU
	}
	goto bk
bU:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= dr {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dr + 1
bY:
	js = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = js
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	hq = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = hq
	jt = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(as))) = jt
	hr = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+545)) = uint8(hr)
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = 0
	Fn9507(m, b+376, b+12, b+512)
	a = m.M
	goto o
bW:
	Fn8670(m, gB, x+8)
	a = m.M
	goto X
bX:
	gK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gK
	i0 = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i0
	gL = 0
	i1 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = i1
	gM = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 559
	if gM == 2 {
		cY = 20511484
		goto bZ
	}
	gN = 20511480
	cV = b + 512
	gO = 0
	gP = m.G0
	y = gP - 32
	m.G0 = y
	cW = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = gO
	cX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cX
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = cW
	gQ = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = gQ
	i2 = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = i2
	gR = *(*int32)(unsafe.Add(a, _consts[56]))
	if gR != 2 {
		goto b0
	}
	Fn4273(m, cX)
	a = m.M
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = cW
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if gT == gS {
		goto aa
	}
	Fn8563(m)
	a = m.M
aa:
	m.G0 = y + 32
	cY = 20511484
bZ:
	S = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	a5 = b + 12
	gU = m.G0
	z = gU - 16
	m.G0 = z
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a6 == 20193232 {
		goto z
	}
	gV = *(*int32)(unsafe.Add(a, uint32(a6+84)))
	if gV&536870912 != 0 {
		goto z
	}
	gW = Fn2627(m, a6, 20193232)
	a = m.M
	if gW != 0 {
		goto z
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	aD = -1
ab:
	m.G0 = z + 16
	if aD < 0 {
		goto b1
	}
	if aD == 0 {
		goto b2
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= U {
		N = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	if U == 1073741823 {
		N = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		N = q
		goto p
	}
	Fn2144(m, q)
	a = m.M
	N = q
p:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	g7 = 0
	jc = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jc
	g8 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 559
	if g8 == 2 {
		dg = 20511500
		goto b3
	}
	g9 = 20511496
	dd = b + 12
	ha = 0
	hb = m.G0
	A = hb - 32
	m.G0 = A
	de = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = ha
	df = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = de
	hc = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = hc
	jd = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = jd
	hd = *(*int32)(unsafe.Add(a, _consts[58]))
	if hd != 2 {
		goto b4
	}
	Fn4273(m, df)
	a = m.M
	he = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = de
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if hf == he {
		goto ac
	}
	Fn8563(m)
	a = m.M
ac:
	m.G0 = A + 32
	dg = 20511500
b3:
	Fn9425(m, b+512, f, dg)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if hg != 1 {
		goto b5
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
A:
	V = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if V == 0 {
		goto q
	}
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[41]))
	if hi < hj {
		goto b6
	}
	Fn8601(m, V)
	a = m.M
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if W == 0 {
		goto r
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[41]))
	if hk < hl {
		goto b7
	}
	Fn8601(m, W)
	a = m.M
b8:
	goto l
b0:
	Fn8670(m, gN, y+8)
	a = m.M
	goto aa
b9:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dn {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dn + 1
ca:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	do = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do
	hn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = do
	jq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(as))) = jq
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+545)) = uint8(ho)
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hm
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = N
	jr = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jr
	hp = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hp
	Fn9507(m, b+376, b+12, b+512)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto o
	}
	Fn2144(m, B)
	a = m.M
	goto o
b2:
	N = 0
	goto p
b1:
	g3 = m.G0
	a7 = g3 - 16
	m.G0 = a7
	aE = Fn4125(m)
	a = m.M
	if aE == 0 {
		ey = 0
		goto cb
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	g5 = *(*int32)(unsafe.Add(a, _consts[48]))
	if g5 == 2 {
		goto cc
	}
	Fn8564(m, a7+15)
	a = m.M
cc:
	g6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if g4 == g6 {
		goto cd
	}
	Fn8565(m, b+520, aE)
	a = m.M
	ey = 1
cb:
	*(*int64)(unsafe.Add(a, uint32(b+512))) = ey
	m.G0 = a7 + 16
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	if i3 != 1 {
		goto ce
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i7
cf:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto ad
z:
	gX = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if gX != 20225472 {
		goto cg
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if cZ != -1 {
		c8 = cZ
		goto ae
	}
cg:
	c0 = Fn2165(m, S)
	a = m.M
	if c0 != -1 {
		c8 = c0
		goto ae
	}
	K = Fn4125(m)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(K+4)))
	c1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if gY == c1 {
		goto ch
	}
	Fn4105(m, K)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	aD = -1
	goto ab
ae:
	g2 = Fn1781(m, f, S, c8, z+12)
	a = m.M
	if g2 != -3 {
		goto ci
	}
	aB = 0
	aC = -1
C:
	*(*int32)(unsafe.Add(a, uint32(a5))) = aB
	aD = aC
	goto ab
ch:
	c2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if c2 != 20193232 {
		goto cj
	}
	c4 = 17036955
	c5 = c1
ck:
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = K
	g1 = Fn4103(m, c5, c4, z)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto B
	}
	Fn2144(m, K)
	a = m.M
	goto B
cj:
	gZ = Fn2627(m, c2, 20193232)
	a = m.M
	if gZ != 0 {
		goto cl
	}
	c3 = 17036996
cm:
	g0 = *(*int32)(unsafe.Add(a, _consts[11]))
	c4 = c3
	c5 = g0
	goto ck
cl:
	c3 = 17036955
	goto cm
ci:
	T = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if T == 0 {
		c9 = 0
		aB = c9
		aC = c9
		goto C
	}
	da = 1
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		aB = T
		aC = da
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = db + 1
	aB = T
	aC = da
	goto C
cd:
	Fn8570(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	L = b + 480
	aF = Fn12722(m, 8)
	a = m.M
	if aF != 0 {
		goto cn
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	goto cf
cn:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aF))) = 19765396
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(dc)
	goto co
b4:
	Fn8670(m, g9, A+8)
	a = m.M
	goto ac
b5:
	B = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	Fn9226(m, b+136, b+132, l2, l3)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if hh != 1 {
		goto b9
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jl
	Fn9506(m, b+144, b+96, b+512)
	a = m.M
	jm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto A
	}
	Fn2144(m, B)
	a = m.M
	goto A
q:
	goto ad
b6:
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dk
	if dk != 0 {
		goto q
	}
	Fn2144(m, V)
	a = m.M
	goto q
r:
	goto b8
b7:
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dl {
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dm
	if dm != 0 {
		goto r
	}
	Fn2144(m, W)
	a = m.M
	goto r
aO:
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dx {
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dy
	if dy != 0 {
		goto c
	}
	Fn2144(m, aG)
	a = m.M
	goto c
aG:
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dK {
		goto v
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dL
	if dL != 0 {
		goto v
	}
	Fn2144(m, aH)
	a = m.M
	goto v
aH:
	dM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dN
	if dN != 0 {
		goto i
	}
	Fn2144(m, Y)
	a = m.M
	goto i
aI:
	dP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dP {
		goto j
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ
	if dQ != 0 {
		goto j
	}
	Fn2144(m, Z)
	a = m.M
	goto j
aN:
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dY {
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dZ
	if dZ != 0 {
		goto w
	}
	Fn2144(m, aJ)
	a = m.M
	goto w
au:
	eb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eb {
		goto t
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ec
	if ec != 0 {
		goto t
	}
	Fn2144(m, aK)
	a = m.M
	goto t
av:
	ed = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ed {
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ee
	if ee != 0 {
		goto e
	}
	Fn2144(m, ab)
	a = m.M
	goto e
aw:
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eg {
		goto f
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eh
	if eh != 0 {
		goto f
	}
	Fn2144(m, ac)
	a = m.M
	goto f
aB:
	ep = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eq
	if eq != 0 {
		goto u
	}
	Fn2144(m, aM)
	a = m.M
	goto u
}
func Fn9516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aY, bZ, b, aK, aZ, aL, aM, a0, a1, a2, aN, a3, b0, a4, aO, aP int32
	var a5, a6, aw, a7, a8, ak, a9, b1, aQ, b2, b3, ba, b4, ah, b5, b6 int32
	var al, b7, an, b8, b9, bb, bc, bd, am, be, ax, bf, ai, ca, cb, cc int32
	var aR, bg, bh, bi, bj, bk, cd, n, P, ay, ce, cf, cg, az, bl, bm int32
	var aA, B, bn, ch, k, bo, aB, ci, cj, ck, cl, aC, cm, cn, co, o int32
	var bp, bq, Q, l, aj, cp, j, cq, cr, aD, cs, br, bs, aS, ct, aT int32
	var cu, cv, ao, bt, R, ap, bu, bv, aE, cw, aF, bw, bx, cx, by, aq int32
	var bz, cy, bA, cz, aG, bB, bC, bD, bE, bF, bG, bH, bI, bJ, aU, bK int32
	var cA, bL, bM, bN, bO, bP int32
	var ar, as, c, d, e, f, g, h, i, C, S, D, aH, bQ, E, T int64
	var bR, F, U, p, G, aI, V, aJ, bS, H, W, bT, I, X, q, Y int64
	var J, Z, K, aa, r, ab, L, ac, N, ad, s, ae, cB, cC, bU, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, bV, cZ, c0, c1, c2, c3, c4, aV, c5, c6, c7 int64
	var c8, c9, da, at, au, t, u, v, w, x, y, z, af, A, O, ag int64
	var bW, bX, aW, bY, av, aX, db, dc, dd, de, df int64
	_, _ = b8, cv
	aY = 0
	bZ = m.G0
	b = bZ - 128
	m.G0 = b
	if l1 == aY {
		goto q
	}
	if l1 == 20198636 {
		bL = 0
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aK == 20213584 {
		goto g
	}
	aZ = 20213584
	aL = *(*int32)(unsafe.Add(a, uint32(aK+172)))
	if aL != 0 {
		goto r
	}
	aM = aK
s:
	if aM != aZ {
		goto t
	}
	aP = 1
h:
	if aP != 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < a5 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = a5 + 1
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a6 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6 + 1
v:
	aw = Fn12723(m, 8)
	a = m.M
	if aw == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 20213584
	*(*int32)(unsafe.Add(a, uint32(aw))) = l1
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aw
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a8
c:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bP
	if bP != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
a:
	m.G0 = b + 128
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bN
	if bN != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	goto a
x:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bH
	if bH != 0 {
		goto i
	}
	Fn2144(m, aj)
	a = m.M
i:
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto j
	}
	Fn2144(m, P)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aU == 0 {
		goto c
	}
	bK = aU << 2 & -8
	if bK+aU == -17 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12726(m, cA-bK+-8)
	a = m.M
	goto c
w:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a9 != 0 {
		aQ = a9
		goto y
	}
	b1 = Fn8643(m)
	a = m.M
	aQ = b1
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ba = *(*int32)(unsafe.Add(a, _consts[61]))
	if ba != 0 {
		ah = ba
		goto z
	}
	b4 = Fn8644(m)
	a = m.M
	ah = b4
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	as = ar ^ base.I64_extend_i32_u(b6)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	C = -6364136223846793006
	S = (as<<(uint(c)%64) | as&d<<(uint(e)%64) | (as&f<<(uint(g)%64) | as&h<<(uint(i)%64)) | (int64(uint64(ar)>>(uint(i)%64))&h | int64(uint64(ar)>>(uint(g)%64))&f | (int64(uint64(ar)>>(uint(e)%64))&d | int64(uint64(ar)>>(uint(c)%64))))) * C
	D = 3278503208170049880
	aH = S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64)))) ^ as*D
	bQ = *(*int64)(unsafe.Add(a, uint32(ah)+56))
	E = aH ^ bQ
	T = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * C
	bR = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	F = E*D ^ (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))) ^ bR
	U = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * C
	p = U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64)))) ^ F*D
	G = *(*int64)(unsafe.Add(a, uint32(ah)))
	aI = G ^ -1
	V = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * aI
	aJ = G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(V<<(uint(c)%64)|V&d<<(uint(e)%64)|(V&f<<(uint(g)%64)|V&h<<(uint(i)%64))|(int64(uint64(V)>>(uint(i)%64))&h|int64(uint64(V)>>(uint(g)%64))&f|(int64(uint64(V)>>(uint(e)%64))&d|int64(uint64(V)>>(uint(c)%64))))^p*aJ, p)
	bS = *(*int64)(unsafe.Add(a, uint32(ah)+48))
	H = aH ^ bS
	W = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * C
	bT = *(*int64)(unsafe.Add(a, uint32(ah)+40))
	I = H*D ^ (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))) ^ bT
	X = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * C
	q = X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64)))) ^ I*D
	Y = (q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))) * aI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(Y<<(uint(c)%64)|Y&d<<(uint(e)%64)|(Y&f<<(uint(g)%64)|Y&h<<(uint(i)%64))|(int64(uint64(Y)>>(uint(i)%64))&h|int64(uint64(Y)>>(uint(g)%64))&f|(int64(uint64(Y)>>(uint(e)%64))&d|int64(uint64(Y)>>(uint(c)%64))))^q*aJ, q)
	J = aH ^ bT
	Z = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * C
	K = bQ ^ (J*D ^ (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))))
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * C
	r = aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64)))) ^ K*D
	ab = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(ab<<(uint(c)%64)|ab&d<<(uint(e)%64)|(ab&f<<(uint(g)%64)|ab&h<<(uint(i)%64))|(int64(uint64(ab)>>(uint(i)%64))&h|int64(uint64(ab)>>(uint(g)%64))&f|(int64(uint64(ab)>>(uint(e)%64))&d|int64(uint64(ab)>>(uint(c)%64))))^r*aJ, r)
	L = aH ^ bR
	ac = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * C
	N = bS ^ (L*D ^ (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))))
	ad = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * C
	s = ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64)))) ^ N*D
	ae = (s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))) * aI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(ae<<(uint(c)%64)|ae&d<<(uint(e)%64)|(ae&f<<(uint(g)%64)|ae&h<<(uint(i)%64))|(int64(uint64(ae)>>(uint(i)%64))&h|int64(uint64(ae)>>(uint(g)%64))&f|(int64(uint64(ae)>>(uint(e)%64))&d|int64(uint64(ae)>>(uint(c)%64))))^s*aJ, s)
	al = b + 48
	b7 = m.G0
	an = b7 - 16
	m.G0 = an
	if ak != 0 {
		goto A
	}
	b8 = 0
	cB = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(al))) = cC
B:
	m.G0 = an + 16
	cD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bk {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk + 1
C:
	cd = m.G0
	n = cd - 80
	m.G0 = n
	P = Fn571(m, l1)
	a = m.M
	if P != 0 {
		goto D
	}
	ay = Fn4125(m)
	a = m.M
	if ay == 0 {
		goto E
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cf = *(*int32)(unsafe.Add(a, _consts[48]))
	if cf == 2 {
		goto F
	}
	Fn8564(m, n+79)
	a = m.M
F:
	cg = *(*int32)(unsafe.Add(a, _consts[49]))
	if ce == cg {
		goto G
	}
	Fn8565(m, n+40, ay)
	a = m.M
H:
	az = n + 40
	cJ = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cM
	Fn8600(m, 19764688, 29, n, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	aP = aO
	goto h
r:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	if a2 < 1 {
		aO = a1
		goto d
	}
	aN = aL + 16
	a3 = a2
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b0 == aZ {
		goto J
	}
	a4 = a3 + -1
	if a4 == 0 {
		aO = a1
		goto d
	}
	aN = aN + 4
	a3 = a4
	goto I
K:
	aO = 0
	goto d
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(aM+128)))
	if a0 != 0 {
		aM = a0
		goto s
	}
	goto K
J:
	aP = 1
	goto h
A:
	if uint32(ak) < 15 {
		goto L
	}
	if 536870911 < uint32(ak) {
		goto M
	}
	b9 = base.I32_div_u_s(ak<<3, int32(7))
	am = int32(1) << (uint(32-base.I32_clz(b9+-1)) % 32)
N:
	bU = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(am)
	if base.I32_wrap_i64(int64(uint64(bU)>>32)) != 0 {
		goto b
	}
	be = base.I32_wrap_i64(bU)
	if 4294967288 < uint32(be) {
		goto b
	}
	ax = am + 8
	bf = (be + 7) & -8
	ai = ax + bf
	if uint32(ai) < uint32(ax) {
		goto b
	}
	if 2147483640 < uint32(ai) {
		goto b
	}
	if ai != 0 {
		goto O
	}
	bg = 8
P:
	bh = bg + bf
	if ax == 0 {
		goto Q
	}
	base.MemoryFill(m, bh, int32(255), ax)
Q:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 0
	bi = am + -1
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(al))) = bh
	if uint32(am) < 9 {
		goto R
	}
	bj = int32(uint32(am)>>3) * 7
S:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bj
	goto B
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bb = 4
	bc = 8
	if uint32(ak) < uint32(bb) {
		goto T
	}
	bd = ak&bc + bc
U:
	am = bd
	goto N
T:
	bd = bb
	goto U
O:
	if 7 < uint32(ai) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 0
	ca = Fn12730(m, an+12, 8, ai)
	a = m.M
	if ca != 0 {
		goto W
	}
	cb = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aR = cb
X:
	if aR != 0 {
		bg = aR
		goto P
	}
W:
	Fn8571(m, 8, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cc = Fn12722(m, ai)
	a = m.M
	aR = cc
	goto X
R:
	bj = bi
	goto S
Y:
	aA = aY
e:
	B = b + 48
	bn = 0
	ch = m.G0
	k = ch - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bn
	bo = Fn597(m, P, k+8)
	a = m.M
	if bo < bn {
		goto Z
	}
	if bo != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
k:
	m.G0 = k + 96
	cn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch cn {
	case 0:
		goto ab
	default:
	case 2:
		goto ac
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cY
	co = m.G0
	o = co - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 96
	bV = 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bV)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bV)%64) | base.I64_extend_i32_u(o)
	Fn8594(m, 16780435, o+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8570(m, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bm
	if bm != 0 {
		goto l
	}
	Fn2144(m, l1)
	a = m.M
l:
	m.G0 = n + 80
	goto Y
E:
	Fn8566(m, n+40)
	a = m.M
	goto H
ad:
	Fn11121(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	aC = k + 56
	cN = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(aC)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(B)+28)) = cU
	cm = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = cm
	goto k
ae:
	Fn8566(m, k+56)
	a = m.M
	goto m
af:
	Fn8565(m, k+56, aB)
	a = m.M
	goto m
aa:
	cl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto k
Z:
	aB = Fn4125(m)
	a = m.M
	if aB == 0 {
		goto ae
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cj = *(*int32)(unsafe.Add(a, _consts[48]))
	if cj == 2 {
		goto ag
	}
	Fn8564(m, k+95)
	a = m.M
ag:
	ck = *(*int32)(unsafe.Add(a, _consts[49]))
	if ci != ck {
		goto af
	}
	Fn8570(m, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	l = b + 48
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cp = m.G0
	j = cp - 80
	m.G0 = j
	Fn9706(m, j+8, aj)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(j)+16))
	c5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if c5 != 1 {
		goto ah
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = c8
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aV
	aS = 1
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	m.G0 = j + 80
	ct = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ct != 0 {
		goto x
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au = at ^ base.I64_extend_i32_u(aT)
	t = 56
	u = 65280
	v = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	af = (au<<(uint(t)%64) | au&u<<(uint(v)%64) | (au&w<<(uint(x)%64) | au&y<<(uint(z)%64)) | (int64(uint64(at)>>(uint(z)%64))&y | int64(uint64(at)>>(uint(x)%64))&w | (int64(uint64(at)>>(uint(v)%64))&u | int64(uint64(at)>>(uint(t)%64))))) * -6364136223846793006
	A = af<<(uint(t)%64) | af&u<<(uint(v)%64) | (af&w<<(uint(x)%64) | af&y<<(uint(z)%64)) | (int64(uint64(af)>>(uint(z)%64))&y | int64(uint64(af)>>(uint(x)%64))&w | (int64(uint64(af)>>(uint(v)%64))&u | int64(uint64(af)>>(uint(t)%64)))) ^ au*3278503208170049880
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ag = (A<<(uint(t)%64) | A&u<<(uint(v)%64) | (A&w<<(uint(x)%64) | A&y<<(uint(z)%64)) | (int64(uint64(A)>>(uint(z)%64))&y | int64(uint64(A)>>(uint(x)%64))&w | (int64(uint64(A)>>(uint(v)%64))&u | int64(uint64(A)>>(uint(t)%64))))) * (O ^ -1)
	bW = base.I64_rotl(ag<<(uint(t)%64)|ag&u<<(uint(v)%64)|(ag&w<<(uint(x)%64)|ag&y<<(uint(z)%64))|(int64(uint64(ag)>>(uint(z)%64))&y|int64(uint64(ag)>>(uint(x)%64))&w|(int64(uint64(ag)>>(uint(v)%64))&u|int64(uint64(ag)>>(uint(t)%64))))^A*(O<<(uint(t)%64)|O&u<<(uint(v)%64)|(O&w<<(uint(x)%64)|O&y<<(uint(z)%64))|(int64(uint64(O)>>(uint(z)%64))&y|int64(uint64(O)>>(uint(x)%64))&w|(int64(uint64(O)>>(uint(v)%64))&u|int64(uint64(O)>>(uint(t)%64))))), A)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cu != 0 {
		goto ai
	}
	cv = Fn9517(m, b, b+16)
	a = m.M
ai:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = int64(uint64(bW) >> 25)
	bt = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = ao & base.I32_wrap_i64(bW)
	bu = bt
	bv = bt
	aE = aA
aj:
	aW = *(*int64)(unsafe.Add(a, uint32(R+ap)))
	bY = aW ^ bX&127*72340172838076673
	av = (bY ^ -1) & (bY + -72340172838076673) & -9187201950435737472
ak:
	if av == 0 {
		goto al
	}
	cw = *(*int32)(unsafe.Add(a, uint32(R-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(av)))>>3)+ap)&ao<<2+-4)))
	if aT != cw {
		av = (av + -1) & av
		goto ak
	}
	aG = aE
am:
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		aA = aG
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bC
	if bC != 0 {
		aA = aG
		goto e
	}
	Fn2144(m, aj)
	a = m.M
	aA = aG
	goto e
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		goto o
	}
	Fn2144(m, P)
	a = m.M
o:
	Q = Fn12723(m, 48)
	a = m.M
	if Q == 0 {
		goto ad
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = c4
	bL = Q
	goto f
an:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8600(m, 20089860, 55, j+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if !(4294967295 < uint64(aV)) {
		*(*uint32)(unsafe.Add(a, uint32(l)+4)) = uint32(aV)
		aS = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 64
	cq = Fn8815(m, j+8, 19642000, 38)
	a = m.M
	if cq != 0 {
		goto ao
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)+72))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = cr
	c9 = *(*int64)(unsafe.Add(a, uint32(j)+64))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = c9
	aD = Fn12722(m, 12)
	a = m.M
	if aD == 0 {
		goto an
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cs
	da = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(aD))) = da
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aD
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(br)
	aS = bs
	goto n
p:
	bF = bv + 8
	ap = (bF + ap) & ao
	bu = bD
	bv = bF
	aE = bE
	goto aj
ap:
	bD = 0
	bE = aE
	goto p
al:
	aX = aW & -9187201950435737472
	if bu == 1 {
		aF = aE
		goto aq
	}
	if aX == 0 {
		goto ap
	}
	aF = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aX)))>>3) + ap) & ao
aq:
	if aX&(aW<<1) == 0 {
		bD = 1
		bE = aF
		goto p
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(R+aF))))
	if bw < 0 {
		by = bw
		aq = aF
		goto ar
	}
	db = *(*int64)(unsafe.Add(a, uint32(R)))
	bx = int32(uint32(base.I32_wrap_i64(base.I64_ctz(db&-9187201950435737472))) >> 3)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(R+bx))))
	by = cx
	aq = bx
ar:
	bz = base.I32_wrap_i64(bX) & 127
	*(*uint8)(unsafe.Add(a, uint32(R+aq))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(R+(aq+-8)&ao+8))) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(R-aq<<2+-4))) = aT
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy + bA
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz - by&bA
	aG = aq
	goto am
}
func Fn9535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a2, b2, b, aj, aR, a3, aS, aT, a4, a5, a6, aU, a7, b3, a8, aV int32
	var aW, a9, ba, az, bb, bc, ak, bd, b4, aX, b5, b6, be, b7, ag, b8 int32
	var b9, al, ca, aq, cb, cc, bf, bg, bh, am, bi, aA, bj, ah, cd, ce int32
	var cf, aY, bk, bl, bm, bn, an, bo, aB, cg, l, O, aC, ch, ci, cj int32
	var aD, bp, bq, aE, A, br, ck, j, bs, aF, cl, cm, cn, co, aG, cp int32
	var cq, cr, n, ai, aH, cs, ct, bt, aI, cu, cv, cw, cx, ao, bu, bv int32
	var cy, cz, cA, cB, aJ, bw, cC, bx, k, cD, by, bz, P, ap, aK, bA int32
	var bB, bC, bD, bE, aZ, bF, cE, cF, cG, ar, bG, Q, as, bH, bI, aL int32
	var cH, aM, bJ, bK, cI, bL, at, bM, cJ, bN, cK, aN, bO, bP, bQ, bR int32
	var bS int32
	var au, av, c, d, e, f, g, h, i, B, R, C, aO, bT, D, S int64
	var bU, E, T, o, F, aP, U, aQ, bV, G, V, bW, H, W, p, X int64
	var I, Y, J, Z, q, aa, K, ab, L, ac, r, ad, cL, cM, bX, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, bY, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, aw, ax, s, t, u, v, w, x, y, ae, z, N int64
	var af, bZ, b0, a0, b1, ay, a1, dn int64
	_, _ = cb, cG
	a2 = 0
	b2 = m.G0
	b = b2 - 176
	m.G0 = b
	if l1 == a2 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == 20198636 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aR == 20213584 {
		goto e
	}
	a3 = 20213584
	aS = *(*int32)(unsafe.Add(a, uint32(aR+172)))
	if aS != 0 {
		goto r
	}
	aT = aR
s:
	if aT != a3 {
		goto t
	}
	aW = 1
f:
	if aW != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < a9 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = a9 + 1
u:
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
v:
	az = Fn12723(m, 8)
	a = m.M
	if az == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 20213584
	*(*int32)(unsafe.Add(a, uint32(az))) = aj
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = az
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
a:
	m.G0 = b + 176
	return
w:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bd = *(*int32)(unsafe.Add(a, _consts[60]))
	if bd != 0 {
		aX = bd
		goto x
	}
	b4 = Fn8643(m)
	a = m.M
	aX = b4
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	be = *(*int32)(unsafe.Add(a, _consts[61]))
	if be != 0 {
		ag = be
		goto y
	}
	b7 = Fn8644(m)
	a = m.M
	ag = b7
y:
	b8 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(ag+8)))
	av = au ^ base.I64_extend_i32_u(b9)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	B = -6364136223846793006
	R = (av<<(uint(c)%64) | av&d<<(uint(e)%64) | (av&f<<(uint(g)%64) | av&h<<(uint(i)%64)) | (int64(uint64(au)>>(uint(i)%64))&h | int64(uint64(au)>>(uint(g)%64))&f | (int64(uint64(au)>>(uint(e)%64))&d | int64(uint64(au)>>(uint(c)%64))))) * B
	C = 3278503208170049880
	aO = R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64)))) ^ av*C
	bT = *(*int64)(unsafe.Add(a, uint32(ag)+56))
	D = aO ^ bT
	S = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * B
	bU = *(*int64)(unsafe.Add(a, uint32(ag)+32))
	E = D*C ^ (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))) ^ bU
	T = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * B
	o = T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64)))) ^ E*C
	F = *(*int64)(unsafe.Add(a, uint32(ag)))
	aP = F ^ -1
	U = (o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))) * aP
	aQ = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(U<<(uint(c)%64)|U&d<<(uint(e)%64)|(U&f<<(uint(g)%64)|U&h<<(uint(i)%64))|(int64(uint64(U)>>(uint(i)%64))&h|int64(uint64(U)>>(uint(g)%64))&f|(int64(uint64(U)>>(uint(e)%64))&d|int64(uint64(U)>>(uint(c)%64))))^o*aQ, o)
	bV = *(*int64)(unsafe.Add(a, uint32(ag)+48))
	G = aO ^ bV
	V = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * B
	bW = *(*int64)(unsafe.Add(a, uint32(ag)+40))
	H = G*C ^ (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))) ^ bW
	W = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * B
	p = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ H*C
	X = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * aP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(X<<(uint(c)%64)|X&d<<(uint(e)%64)|(X&f<<(uint(g)%64)|X&h<<(uint(i)%64))|(int64(uint64(X)>>(uint(i)%64))&h|int64(uint64(X)>>(uint(g)%64))&f|(int64(uint64(X)>>(uint(e)%64))&d|int64(uint64(X)>>(uint(c)%64))))^p*aQ, p)
	I = aO ^ bW
	Y = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * B
	J = bT ^ (I*C ^ (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))))
	Z = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * B
	q = Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64)))) ^ J*C
	aa = (q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))) * aP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(aa<<(uint(c)%64)|aa&d<<(uint(e)%64)|(aa&f<<(uint(g)%64)|aa&h<<(uint(i)%64))|(int64(uint64(aa)>>(uint(i)%64))&h|int64(uint64(aa)>>(uint(g)%64))&f|(int64(uint64(aa)>>(uint(e)%64))&d|int64(uint64(aa)>>(uint(c)%64))))^q*aQ, q)
	K = aO ^ bU
	ab = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * B
	L = bV ^ (K*C ^ (ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64))))))
	ac = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * B
	r = ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64)))) ^ L*C
	ad = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * aP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(ad<<(uint(c)%64)|ad&d<<(uint(e)%64)|(ad&f<<(uint(g)%64)|ad&h<<(uint(i)%64))|(int64(uint64(ad)>>(uint(i)%64))&h|int64(uint64(ad)>>(uint(g)%64))&f|(int64(uint64(ad)>>(uint(e)%64))&d|int64(uint64(ad)>>(uint(c)%64))))^r*aQ, r)
	al = b + 48
	ca = m.G0
	aq = ca - 16
	m.G0 = aq
	if ak != 0 {
		goto z
	}
	cb = 0
	cL = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(al))) = cM
A:
	m.G0 = aq + 16
	cN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bo {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bo + 1
B:
	aB = b + 136
	cg = m.G0
	l = cg - 80
	m.G0 = l
	O = Fn571(m, an)
	a = m.M
	if O != 0 {
		goto C
	}
	aC = Fn4125(m)
	a = m.M
	if aC == 0 {
		goto D
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ci = *(*int32)(unsafe.Add(a, _consts[48]))
	if ci == 2 {
		goto E
	}
	Fn8564(m, l+79)
	a = m.M
E:
	cj = *(*int32)(unsafe.Add(a, _consts[49]))
	if ch == cj {
		goto F
	}
	Fn8565(m, l+40, aC)
	a = m.M
G:
	aD = l + 40
	cT = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cW
	Fn8600(m, 19764688, 29, l, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	aW = aV
	goto f
r:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if a6 < 1 {
		aV = a5
		goto c
	}
	aU = aS + 16
	a7 = a6
H:
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b3 == a3 {
		goto I
	}
	a8 = a7 + -1
	if a8 == 0 {
		aV = a5
		goto c
	}
	aU = aU + 4
	a7 = a8
	goto H
J:
	aV = 0
	goto c
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(aT+128)))
	if a4 != 0 {
		aT = a4
		goto s
	}
	goto J
I:
	aW = 1
	goto f
z:
	if uint32(ak) < 15 {
		goto K
	}
	if 536870911 < uint32(ak) {
		goto L
	}
	cc = base.I32_div_u_s(ak<<3, int32(7))
	am = int32(1) << (uint(32-base.I32_clz(cc+-1)) % 32)
M:
	bX = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(am)
	if base.I32_wrap_i64(int64(uint64(bX)>>32)) != 0 {
		goto b
	}
	bi = base.I32_wrap_i64(bX)
	if 4294967288 < uint32(bi) {
		goto b
	}
	aA = am + 8
	bj = (bi + 7) & -8
	ah = aA + bj
	if uint32(ah) < uint32(aA) {
		goto b
	}
	if 2147483640 < uint32(ah) {
		goto b
	}
	if ah != 0 {
		goto N
	}
	bk = 8
O:
	bl = bk + bj
	if aA == 0 {
		goto P
	}
	base.MemoryFill(m, bl, int32(255), aA)
P:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 0
	bm = am + -1
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(al))) = bl
	if uint32(am) < 9 {
		goto Q
	}
	bn = int32(uint32(am)>>3) * 7
R:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bn
	goto A
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bf = 4
	bg = 8
	if uint32(ak) < uint32(bf) {
		goto S
	}
	bh = ak&bg + bg
T:
	am = bh
	goto M
S:
	bh = bf
	goto T
N:
	if 7 < uint32(ah) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	cd = Fn12730(m, aq+12, 8, ah)
	a = m.M
	if cd != 0 {
		goto V
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aY = ce
W:
	if aY != 0 {
		bk = aY
		goto O
	}
V:
	Fn8571(m, 8, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cf = Fn12722(m, ah)
	a = m.M
	aY = cf
	goto W
Q:
	bn = bm
	goto R
X:
	aE = a2
d:
	A = b + 48
	br = 0
	ck = m.G0
	j = ck - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = br
	bs = Fn597(m, O, j+8)
	a = m.M
	if bs < br {
		goto Y
	}
	if bs != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
g:
	m.G0 = j + 96
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch cq {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	cr = m.G0
	n = cr - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 96
	bY = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bY)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bY)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8570(m, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bq
	if bq != 0 {
		goto h
	}
	Fn2144(m, an)
	a = m.M
h:
	m.G0 = l + 80
	goto X
D:
	Fn8566(m, l+40)
	a = m.M
	goto G
ac:
	Fn8570(m, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn11121(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	aG = j + 56
	cX = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(j)+20))
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(j)+36))
	*(*int64)(unsafe.Add(a, uint32(A)+28)) = c4
	cp = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = cp
	goto g
ae:
	Fn8566(m, j+56)
	a = m.M
	goto i
af:
	Fn8565(m, j+56, aF)
	a = m.M
	goto i
Z:
	co = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto g
Y:
	aF = Fn4125(m)
	a = m.M
	if aF == 0 {
		goto ae
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cm = *(*int32)(unsafe.Add(a, _consts[48]))
	if cm == 2 {
		goto ag
	}
	Fn8564(m, j+95)
	a = m.M
ag:
	cn = *(*int32)(unsafe.Add(a, _consts[49]))
	if cl != cn {
		goto af
	}
	Fn8570(m, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ax = aw ^ base.I64_extend_i32_u(aH)
	s = 56
	t = 65280
	u = 40
	v = 16711680
	w = 24
	x = 4278190080
	y = 8
	ae = (ax<<(uint(s)%64) | ax&t<<(uint(u)%64) | (ax&v<<(uint(w)%64) | ax&x<<(uint(y)%64)) | (int64(uint64(aw)>>(uint(y)%64))&x | int64(uint64(aw)>>(uint(w)%64))&v | (int64(uint64(aw)>>(uint(u)%64))&t | int64(uint64(aw)>>(uint(s)%64))))) * -6364136223846793006
	z = ae<<(uint(s)%64) | ae&t<<(uint(u)%64) | (ae&v<<(uint(w)%64) | ae&x<<(uint(y)%64)) | (int64(uint64(ae)>>(uint(y)%64))&x | int64(uint64(ae)>>(uint(w)%64))&v | (int64(uint64(ae)>>(uint(u)%64))&t | int64(uint64(ae)>>(uint(s)%64)))) ^ ax*3278503208170049880
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	af = (z<<(uint(s)%64) | z&t<<(uint(u)%64) | (z&v<<(uint(w)%64) | z&x<<(uint(y)%64)) | (int64(uint64(z)>>(uint(y)%64))&x | int64(uint64(z)>>(uint(w)%64))&v | (int64(uint64(z)>>(uint(u)%64))&t | int64(uint64(z)>>(uint(s)%64))))) * (N ^ -1)
	bZ = base.I64_rotl(af<<(uint(s)%64)|af&t<<(uint(u)%64)|(af&v<<(uint(w)%64)|af&x<<(uint(y)%64))|(int64(uint64(af)>>(uint(y)%64))&x|int64(uint64(af)>>(uint(w)%64))&v|(int64(uint64(af)>>(uint(u)%64))&t|int64(uint64(af)>>(uint(s)%64))))^z*(N<<(uint(s)%64)|N&t<<(uint(u)%64)|(N&v<<(uint(w)%64)|N&x<<(uint(y)%64))|(int64(uint64(N)>>(uint(y)%64))&x|int64(uint64(N)>>(uint(w)%64))&v|(int64(uint64(N)>>(uint(u)%64))&t|int64(uint64(N)>>(uint(s)%64))))), z)
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cF != 0 {
		goto ai
	}
	cG = Fn9517(m, b, b+16)
	a = m.M
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = int64(uint64(bZ) >> 25)
	bG = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	as = ar & base.I32_wrap_i64(bZ)
	bH = bG
	bI = bG
	aL = aE
aj:
	a0 = *(*int64)(unsafe.Add(a, uint32(Q+as)))
	b1 = a0 ^ b0&127*72340172838076673
	ay = (b1 ^ -1) & (b1 + -72340172838076673) & -9187201950435737472
ak:
	if ay == 0 {
		goto al
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(ay)))>>3)+as)&ar<<2+-4)))
	if aH != cH {
		ay = (ay + -1) & ay
		goto ak
	}
	aN = aL
am:
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bO {
		aE = aN
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bP
	if bP != 0 {
		aE = aN
		goto d
	}
	Fn2144(m, ai)
	a = m.M
	aE = aN
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dj = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		goto k
	}
	Fn2144(m, ai)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto l
	}
	Fn2144(m, O)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aZ == 0 {
		goto a
	}
	bF = aZ << 2 & -8
	if bF+aZ == -17 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12726(m, cE-bF+-8)
	a = m.M
	goto a
an:
	ap = b + 136
	aK = Fn12722(m, 8)
	a = m.M
	if aK != 0 {
		goto ao
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto m
	}
	Fn2144(m, O)
	a = m.M
m:
	P = Fn12723(m, 48)
	a = m.M
	if P == 0 {
		goto ad
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(P))) = di
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH = Fn2165(m, ai)
	a = m.M
	if aH != -1 {
		goto ah
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	bt = ct + 88
	aI = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cs
	if aI == 0 {
		goto an
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cv = *(*int32)(unsafe.Add(a, _consts[48]))
	if cv == 2 {
		goto ap
	}
	cw = 0
	cx = m.G0
	ao = cx - 16
	m.G0 = ao
	bu = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cw
	bv = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = b + 175
	cy = *(*int32)(unsafe.Add(a, _consts[48]))
	if cy != 2 {
		goto aq
	}
	Fn4273(m, bv)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = bu
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if cA == cz {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = ao + 16
ap:
	cB = *(*int32)(unsafe.Add(a, _consts[49]))
	if cu == cB {
		goto ac
	}
	aJ = b + 136
	bw = 0
	cC = m.G0
	bx = 48
	k = cC - bx
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(bw)
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+47)) = uint8(cD)
	Fn11411(m, k+36, k+47)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = dc
	m.G0 = k + bx
	goto j
aq:
	Fn11406(m, ao+4)
	a = m.M
	goto n
ao:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aK))) = 19765396
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+28)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bA)
	goto j
o:
	bS = bI + 8
	as = (bS + as) & ar
	bH = bQ
	bI = bS
	aL = bR
	goto aj
ar:
	bQ = 0
	bR = aL
	goto o
al:
	a1 = a0 & -9187201950435737472
	if bH == 1 {
		aM = aL
		goto as
	}
	if a1 == 0 {
		goto ar
	}
	aM = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a1)))>>3) + as) & ar
as:
	if a1&(a0<<1) == 0 {
		bQ = 1
		bR = aM
		goto o
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(Q+aM))))
	if bJ < 0 {
		bL = bJ
		at = aM
		goto at
	}
	dn = *(*int64)(unsafe.Add(a, uint32(Q)))
	bK = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dn&-9187201950435737472))) >> 3)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bK))))
	bL = cI
	at = bK
at:
	bM = base.I32_wrap_i64(b0) & 127
	*(*uint8)(unsafe.Add(a, uint32(Q+at))) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(Q+(at+-8)&ar+8))) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(Q-at<<2+-4))) = aH
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ + bN
	cK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK - bL&bN
	aN = at
	goto am
}
func Fn9708(m *base.Module, l0 int32) int32 {
	a := m.M
	var bQ, c1, c, bq, c2, bR, c3, c4, c5, c6, a7, br, bS, c7, bT, bU int32
	var bV, bW, bX, bY, c8, bs, bt, bZ, b0, b1, c9, b2, da, bu, db, dc int32
	var b3, dd, ah, de, df, dg, aU, bv, bw, b4, bx, by, bz, b, b5, dh int32
	var b6, k, l, b7, b8, a8, b9, ca, cb, di, dj, aV, cc, N, aW, cd int32
	var ce, aX, bA, dk, dl, bB, bC, bD, cf, cg, ch, ci, cj, bE, a9, ck int32
	var cl, dm, cm, aY, cn, ba, aj, dn, do, co, dp, n, dq, cp, cq, cr int32
	var dr, o, bb, cs, ct, bF, aZ, bG, cu, bH, bI, cv, cw, bJ, cx, cy int32
	var bK, cz, cA, bL, ds, dt, cB, cC, ak int32
	var du, dv, a0, a1, d, e, f, g, h, i, j, u, O, v, bc, cD int64
	var w, P, cE, x, Q, p, y, bd, R, be, cF, z, S, cG, A, T int64
	var q, U, B, V, C, W, r, X, D, Y, E, Z, s, aa, cH, cI int64
	var cJ, dw, dx, dy, dz, cK, dA, dB, dC, dD, dE, dF, cL, dG, dH, bM int64
	var cM, cN, dI, dJ, dK, dL, bf, bg, a2, a3, al, am, an, ao, ap, aq int64
	var ar, a4, a5, ab, dM, dN, dO, F, as, at, au, av, aw, ax, ay, dP int64
	var dQ, G, ac, dR, cO, dS, H, az, aA, aB, aC, aD, aE, aF, cP, dT int64
	var I, ad, cQ, cR, dU, J, aG, aH, aI, aJ, aK, aL, aM, dV, K, ae int64
	var cS, ai, a6, bh, bi, bj, bk, bl, bm, bn, af, L, aN, aO, aP, aQ int64
	var aR, aS, aT, t, ag, cT, cU, bN, cV, cW, bo, cX, bO, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, cY, eh, ei, ej, ek, el, em, en, bP, eo, cZ, c0, bp, ep int64
	var eq, er, es, et, eu int64
	_, _ = c7, dj
	bQ = 0
	c1 = m.G0
	c = c1 - 224
	m.G0 = c
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bQ
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if bR != 0 {
		goto j
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = c2
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if c4 == c3 {
		goto l
	}
	c5 = 0
	c6 = m.G0
	a7 = c6 - 16
	m.G0 = a7
	br = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if br == 1 {
		goto m
	}
	bS = br
n:
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(bS)
	if br != 1 {
		goto c
	}
	c7 = 0
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	bU = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(a7)+15)) = uint8(bT)
	if bT == bU {
		goto o
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[65]))
	if bW == bV {
		goto p
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[66]))
	c8 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, _consts[67])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[65])) = bX
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(bX)
	bs = bV
q:
	bt = *(*int32)(unsafe.Add(a, uint32(bY+bs)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bZ {
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = b0
	if b0 != 0 {
		goto e
	}
	Fn2144(m, bt)
	a = m.M
e:
	b1 = bs + 4
	if bW<<2 != b1 {
		bs = b1
		goto q
	}
	if c8 == 0 {
		goto c
	}
	Fn12725(m, bY)
	a = m.M
c:
	m.G0 = a7 + 16
l:
	b2 = *(*int32)(unsafe.Add(a, _consts[60]))
	if b2 != 0 {
		bu = b2
		goto r
	}
	da = Fn8643(m)
	a = m.M
	bu = da
r:
	db = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	b3 = *(*int32)(unsafe.Add(a, _consts[61]))
	if b3 != 0 {
		ah = b3
		goto s
	}
	dd = Fn8644(m)
	a = m.M
	ah = dd
s:
	de = *(*int32)(unsafe.Add(a, uint32(db)+12))
	df = m.T0[de].(func(*base.Module, int32) int32)(m, dc)
	a = m.M
	dg = 0
	du = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dv
	a0 = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	a1 = a0 ^ base.I64_extend_i32_u(df)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	u = -6364136223846793006
	O = (a1<<(uint(d)%64) | a1&e<<(uint(f)%64) | (a1&g<<(uint(h)%64) | a1&i<<(uint(j)%64)) | (int64(uint64(a0)>>(uint(j)%64))&i | int64(uint64(a0)>>(uint(h)%64))&g | (int64(uint64(a0)>>(uint(f)%64))&e | int64(uint64(a0)>>(uint(d)%64))))) * u
	v = 3278503208170049880
	bc = O<<(uint(d)%64) | O&e<<(uint(f)%64) | (O&g<<(uint(h)%64) | O&i<<(uint(j)%64)) | (int64(uint64(O)>>(uint(j)%64))&i | int64(uint64(O)>>(uint(h)%64))&g | (int64(uint64(O)>>(uint(f)%64))&e | int64(uint64(O)>>(uint(d)%64)))) ^ a1*v
	cD = *(*int64)(unsafe.Add(a, uint32(ah)+56))
	w = bc ^ cD
	P = (w<<(uint(d)%64) | w&e<<(uint(f)%64) | (w&g<<(uint(h)%64) | w&i<<(uint(j)%64)) | (int64(uint64(w)>>(uint(j)%64))&i | int64(uint64(w)>>(uint(h)%64))&g | (int64(uint64(w)>>(uint(f)%64))&e | int64(uint64(w)>>(uint(d)%64))))) * u
	cE = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	x = w*v ^ (P<<(uint(d)%64) | P&e<<(uint(f)%64) | (P&g<<(uint(h)%64) | P&i<<(uint(j)%64)) | (int64(uint64(P)>>(uint(j)%64))&i | int64(uint64(P)>>(uint(h)%64))&g | (int64(uint64(P)>>(uint(f)%64))&e | int64(uint64(P)>>(uint(d)%64))))) ^ cE
	Q = (x<<(uint(d)%64) | x&e<<(uint(f)%64) | (x&g<<(uint(h)%64) | x&i<<(uint(j)%64)) | (int64(uint64(x)>>(uint(j)%64))&i | int64(uint64(x)>>(uint(h)%64))&g | (int64(uint64(x)>>(uint(f)%64))&e | int64(uint64(x)>>(uint(d)%64))))) * u
	p = Q<<(uint(d)%64) | Q&e<<(uint(f)%64) | (Q&g<<(uint(h)%64) | Q&i<<(uint(j)%64)) | (int64(uint64(Q)>>(uint(j)%64))&i | int64(uint64(Q)>>(uint(h)%64))&g | (int64(uint64(Q)>>(uint(f)%64))&e | int64(uint64(Q)>>(uint(d)%64)))) ^ x*v
	y = *(*int64)(unsafe.Add(a, uint32(ah)))
	bd = y ^ -1
	R = (p<<(uint(d)%64) | p&e<<(uint(f)%64) | (p&g<<(uint(h)%64) | p&i<<(uint(j)%64)) | (int64(uint64(p)>>(uint(j)%64))&i | int64(uint64(p)>>(uint(h)%64))&g | (int64(uint64(p)>>(uint(f)%64))&e | int64(uint64(p)>>(uint(d)%64))))) * bd
	be = y<<(uint(d)%64) | y&e<<(uint(f)%64) | (y&g<<(uint(h)%64) | y&i<<(uint(j)%64)) | (int64(uint64(y)>>(uint(j)%64))&i | int64(uint64(y)>>(uint(h)%64))&g | (int64(uint64(y)>>(uint(f)%64))&e | int64(uint64(y)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = base.I64_rotl(R<<(uint(d)%64)|R&e<<(uint(f)%64)|(R&g<<(uint(h)%64)|R&i<<(uint(j)%64))|(int64(uint64(R)>>(uint(j)%64))&i|int64(uint64(R)>>(uint(h)%64))&g|(int64(uint64(R)>>(uint(f)%64))&e|int64(uint64(R)>>(uint(d)%64))))^p*be, p)
	cF = *(*int64)(unsafe.Add(a, uint32(ah)+48))
	z = bc ^ cF
	S = (z<<(uint(d)%64) | z&e<<(uint(f)%64) | (z&g<<(uint(h)%64) | z&i<<(uint(j)%64)) | (int64(uint64(z)>>(uint(j)%64))&i | int64(uint64(z)>>(uint(h)%64))&g | (int64(uint64(z)>>(uint(f)%64))&e | int64(uint64(z)>>(uint(d)%64))))) * u
	cG = *(*int64)(unsafe.Add(a, uint32(ah)+40))
	A = z*v ^ (S<<(uint(d)%64) | S&e<<(uint(f)%64) | (S&g<<(uint(h)%64) | S&i<<(uint(j)%64)) | (int64(uint64(S)>>(uint(j)%64))&i | int64(uint64(S)>>(uint(h)%64))&g | (int64(uint64(S)>>(uint(f)%64))&e | int64(uint64(S)>>(uint(d)%64))))) ^ cG
	T = (A<<(uint(d)%64) | A&e<<(uint(f)%64) | (A&g<<(uint(h)%64) | A&i<<(uint(j)%64)) | (int64(uint64(A)>>(uint(j)%64))&i | int64(uint64(A)>>(uint(h)%64))&g | (int64(uint64(A)>>(uint(f)%64))&e | int64(uint64(A)>>(uint(d)%64))))) * u
	q = T<<(uint(d)%64) | T&e<<(uint(f)%64) | (T&g<<(uint(h)%64) | T&i<<(uint(j)%64)) | (int64(uint64(T)>>(uint(j)%64))&i | int64(uint64(T)>>(uint(h)%64))&g | (int64(uint64(T)>>(uint(f)%64))&e | int64(uint64(T)>>(uint(d)%64)))) ^ A*v
	U = (q<<(uint(d)%64) | q&e<<(uint(f)%64) | (q&g<<(uint(h)%64) | q&i<<(uint(j)%64)) | (int64(uint64(q)>>(uint(j)%64))&i | int64(uint64(q)>>(uint(h)%64))&g | (int64(uint64(q)>>(uint(f)%64))&e | int64(uint64(q)>>(uint(d)%64))))) * bd
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_rotl(U<<(uint(d)%64)|U&e<<(uint(f)%64)|(U&g<<(uint(h)%64)|U&i<<(uint(j)%64))|(int64(uint64(U)>>(uint(j)%64))&i|int64(uint64(U)>>(uint(h)%64))&g|(int64(uint64(U)>>(uint(f)%64))&e|int64(uint64(U)>>(uint(d)%64))))^q*be, q)
	B = bc ^ cG
	V = (B<<(uint(d)%64) | B&e<<(uint(f)%64) | (B&g<<(uint(h)%64) | B&i<<(uint(j)%64)) | (int64(uint64(B)>>(uint(j)%64))&i | int64(uint64(B)>>(uint(h)%64))&g | (int64(uint64(B)>>(uint(f)%64))&e | int64(uint64(B)>>(uint(d)%64))))) * u
	C = cD ^ (B*v ^ (V<<(uint(d)%64) | V&e<<(uint(f)%64) | (V&g<<(uint(h)%64) | V&i<<(uint(j)%64)) | (int64(uint64(V)>>(uint(j)%64))&i | int64(uint64(V)>>(uint(h)%64))&g | (int64(uint64(V)>>(uint(f)%64))&e | int64(uint64(V)>>(uint(d)%64))))))
	W = (C<<(uint(d)%64) | C&e<<(uint(f)%64) | (C&g<<(uint(h)%64) | C&i<<(uint(j)%64)) | (int64(uint64(C)>>(uint(j)%64))&i | int64(uint64(C)>>(uint(h)%64))&g | (int64(uint64(C)>>(uint(f)%64))&e | int64(uint64(C)>>(uint(d)%64))))) * u
	r = W<<(uint(d)%64) | W&e<<(uint(f)%64) | (W&g<<(uint(h)%64) | W&i<<(uint(j)%64)) | (int64(uint64(W)>>(uint(j)%64))&i | int64(uint64(W)>>(uint(h)%64))&g | (int64(uint64(W)>>(uint(f)%64))&e | int64(uint64(W)>>(uint(d)%64)))) ^ C*v
	X = (r<<(uint(d)%64) | r&e<<(uint(f)%64) | (r&g<<(uint(h)%64) | r&i<<(uint(j)%64)) | (int64(uint64(r)>>(uint(j)%64))&i | int64(uint64(r)>>(uint(h)%64))&g | (int64(uint64(r)>>(uint(f)%64))&e | int64(uint64(r)>>(uint(d)%64))))) * bd
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_rotl(X<<(uint(d)%64)|X&e<<(uint(f)%64)|(X&g<<(uint(h)%64)|X&i<<(uint(j)%64))|(int64(uint64(X)>>(uint(j)%64))&i|int64(uint64(X)>>(uint(h)%64))&g|(int64(uint64(X)>>(uint(f)%64))&e|int64(uint64(X)>>(uint(d)%64))))^r*be, r)
	D = bc ^ cE
	Y = (D<<(uint(d)%64) | D&e<<(uint(f)%64) | (D&g<<(uint(h)%64) | D&i<<(uint(j)%64)) | (int64(uint64(D)>>(uint(j)%64))&i | int64(uint64(D)>>(uint(h)%64))&g | (int64(uint64(D)>>(uint(f)%64))&e | int64(uint64(D)>>(uint(d)%64))))) * u
	E = cF ^ (D*v ^ (Y<<(uint(d)%64) | Y&e<<(uint(f)%64) | (Y&g<<(uint(h)%64) | Y&i<<(uint(j)%64)) | (int64(uint64(Y)>>(uint(j)%64))&i | int64(uint64(Y)>>(uint(h)%64))&g | (int64(uint64(Y)>>(uint(f)%64))&e | int64(uint64(Y)>>(uint(d)%64))))))
	Z = (E<<(uint(d)%64) | E&e<<(uint(f)%64) | (E&g<<(uint(h)%64) | E&i<<(uint(j)%64)) | (int64(uint64(E)>>(uint(j)%64))&i | int64(uint64(E)>>(uint(h)%64))&g | (int64(uint64(E)>>(uint(f)%64))&e | int64(uint64(E)>>(uint(d)%64))))) * u
	s = Z<<(uint(d)%64) | Z&e<<(uint(f)%64) | (Z&g<<(uint(h)%64) | Z&i<<(uint(j)%64)) | (int64(uint64(Z)>>(uint(j)%64))&i | int64(uint64(Z)>>(uint(h)%64))&g | (int64(uint64(Z)>>(uint(f)%64))&e | int64(uint64(Z)>>(uint(d)%64)))) ^ E*v
	aa = (s<<(uint(d)%64) | s&e<<(uint(f)%64) | (s&g<<(uint(h)%64) | s&i<<(uint(j)%64)) | (int64(uint64(s)>>(uint(j)%64))&i | int64(uint64(s)>>(uint(h)%64))&g | (int64(uint64(s)>>(uint(f)%64))&e | int64(uint64(s)>>(uint(d)%64))))) * bd
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_rotl(aa<<(uint(d)%64)|aa&e<<(uint(f)%64)|(aa&g<<(uint(h)%64)|aa&i<<(uint(j)%64))|(int64(uint64(aa)>>(uint(j)%64))&i|int64(uint64(aa)>>(uint(h)%64))&g|(int64(uint64(aa)>>(uint(f)%64))&e|int64(uint64(aa)>>(uint(d)%64))))^s*be, s)
	aU = c + 4
	bw = 1
	bx = dg
	bz = bQ
	bv = bw
	b4 = bx
	by = bz
t:
	b = c + 96
	switch b4 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15:
		goto J
	case 16:
		goto K
	case 17:
		goto L
	case 18:
		goto M
	case 19:
		goto N
	case 20:
		goto O
	case 21:
		goto P
	case 22:
		goto Q
	case 23:
		goto R
	case 24:
		goto S
	case 25:
		goto T
	case 26:
		goto U
	case 27:
		goto V
	case 28:
		goto W
	case 29:
		goto X
	case 30:
		goto Y
	case 31:
		goto Z
	case 32:
		goto aa
	case 33:
		goto ab
	case 34:
		goto ac
	case 35:
		goto ad
	case 36:
		goto ae
	case 37:
		goto af
	case 38:
		goto ag
	case 39:
		goto ah
	case 40:
		goto ai
	case 41:
		goto aj
	case 42:
		goto ak
	case 43:
		goto al
	case 44:
		goto am
	case 45:
		goto an
	case 46:
		goto ao
	case 47:
		goto ap
	case 48:
		goto aq
	case 49:
		goto ar
	case 50:
		goto as
	case 51:
		goto at
	case 52:
		goto au
	case 53:
		goto av
	case 54:
		goto aw
	case 55:
		goto ax
	case 56:
		goto ay
	case 57:
		goto az
	case 58:
		goto aA
	case 59:
		goto aB
	case 60:
		goto aC
	case 61:
		goto aD
	case 62:
		goto aE
	case 63:
		goto aF
	case 64:
		goto aG
	case 65:
		goto aH
	case 66:
		goto aI
	case 67:
		goto aJ
	case 68:
		goto aK
	case 69:
		goto aL
	case 70:
		goto aM
	case 71:
		goto aN
	case 72:
		goto aO
	case 73:
		goto aP
	case 74:
		goto aQ
	case 75:
		goto aR
	case 76:
		goto aS
	case 77:
		goto aT
	case 78:
		goto aU
	case 79:
		goto aV
	case 80:
		goto aW
	case 81:
		goto aX
	case 82:
		goto aY
	case 83:
		goto aZ
	case 84:
		goto a0
	case 85:
		goto a1
	case 86:
		goto a2
	case 87:
		goto a3
	case 88:
		goto a4
	case 89:
		goto a5
	case 90:
		goto a6
	case 91:
		goto a7
	case 92:
		goto a8
	case 93:
		goto a9
	case 94:
		goto ba
	case 95:
		goto bb
	case 96:
		goto bc
	case 97:
		goto bd
	case 98:
		goto be
	case 99:
		goto bf
	case 100:
		goto bg
	case 101:
		goto bh
	case 102:
		goto bi
	case 103:
		goto bj
	case 104:
		goto bk
	case 105:
		goto bl
	case 106:
		goto bm
	case 107:
		goto bn
	case 108:
		goto bo
	case 109:
		goto bp
	case 110:
		goto bq
	case 111:
		goto br
	case 112:
		goto bs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if b5 == -1 {
		goto f
	}
	dw = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dz
	cK = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = cK
	if base.I32_wrap_i64(cK) == -2147483588 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 176
	dh = Fn9377(m, b5, c)
	a = m.M
	if dh != 0 {
		goto bu
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	k = *(*int32)(unsafe.Add(a, uint32(c)+184))
	l = *(*int32)(unsafe.Add(a, uint32(c)+180))
	dA = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dF
	cL = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cL
	dG = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = dH
	bM = (cL + base.I64_extend_i32_u(k)) * 6364136223846793005
	if 8 < uint32(k) {
		goto bv
	}
	if 1 < uint32(k) {
		goto bw
	}
	cM = 0
	if k != 1 {
		bf = cM
		bg = cM
		goto d
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	bf = cN
	bg = cN
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	a3 = a2 ^ bf
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a5 = a4 ^ bg
	ab = (a3<<(uint(al)%64) | a3&am<<(uint(an)%64) | (a3&ao<<(uint(ap)%64) | a3&aq<<(uint(ar)%64)) | (int64(uint64(a2)>>(uint(ar)%64))&aq | int64(uint64(a2)>>(uint(ap)%64))&ao | (int64(uint64(a2)>>(uint(an)%64))&am | int64(uint64(a2)>>(uint(al)%64))))) * (a5 ^ -1)
	dM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ai = base.I64_rotl(ab<<(uint(al)%64)|ab&am<<(uint(an)%64)|(ab&ao<<(uint(ap)%64)|ab&aq<<(uint(ar)%64))|(int64(uint64(ab)>>(uint(ar)%64))&aq|int64(uint64(ab)>>(uint(ap)%64))&ao|(int64(uint64(ab)>>(uint(an)%64))&am|int64(uint64(ab)>>(uint(al)%64))))^(dM+bM)^(a5<<(uint(al)%64)|a5&am<<(uint(an)%64)|(a5&ao<<(uint(ap)%64)|a5&aq<<(uint(ar)%64))|(int64(uint64(a4)>>(uint(ar)%64))&aq|int64(uint64(a4)>>(uint(ap)%64))&ao|(int64(uint64(a4)>>(uint(an)%64))&am|int64(uint64(a4)>>(uint(al)%64)))))*a3, int64(23))
g:
	a6 = ai ^ 255
	bh = 56
	bi = 65280
	bj = 40
	bk = 16711680
	bl = 24
	bm = 4278190080
	bn = 8
	af = (a6<<(uint(bh)%64) | a6&bi<<(uint(bj)%64) | (a6&bk<<(uint(bl)%64) | a6&bm<<(uint(bn)%64)) | (int64(uint64(ai)>>(uint(bn)%64))&bm | int64(uint64(ai)>>(uint(bl)%64))&bk | (int64(uint64(ai)>>(uint(bj)%64))&bi | int64(uint64(ai)>>(uint(bh)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af<<(uint(bh)%64) | af&bi<<(uint(bj)%64) | (af&bk<<(uint(bl)%64) | af&bm<<(uint(bn)%64)) | (int64(uint64(af)>>(uint(bn)%64))&bm | int64(uint64(af)>>(uint(bl)%64))&bk | (int64(uint64(af)>>(uint(bj)%64))&bi | int64(uint64(af)>>(uint(bh)%64)))) ^ a6*3278503208170049880
	L = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aN = 56
	aO = 65280
	aP = 40
	aQ = 16711680
	aR = 24
	aS = 4278190080
	aT = 8
	t = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ag = (t<<(uint(aN)%64) | t&aO<<(uint(aP)%64) | (t&aQ<<(uint(aR)%64) | t&aS<<(uint(aT)%64)) | (int64(uint64(t)>>(uint(aT)%64))&aS | int64(uint64(t)>>(uint(aR)%64))&aQ | (int64(uint64(t)>>(uint(aP)%64))&aO | int64(uint64(t)>>(uint(aN)%64))))) * (L ^ -1)
	cT = base.I64_rotl((L<<(uint(aN)%64)|L&aO<<(uint(aP)%64)|(L&aQ<<(uint(aR)%64)|L&aS<<(uint(aT)%64))|(int64(uint64(L)>>(uint(aT)%64))&aS|int64(uint64(L)>>(uint(aR)%64))&aQ|(int64(uint64(L)>>(uint(aP)%64))&aO|int64(uint64(L)>>(uint(aN)%64)))))*t^(ag<<(uint(aN)%64)|ag&aO<<(uint(aP)%64)|(ag&aQ<<(uint(aR)%64)|ag&aS<<(uint(aT)%64))|(int64(uint64(ag)>>(uint(aT)%64))&aS|int64(uint64(ag)>>(uint(aR)%64))&aQ|(int64(uint64(ag)>>(uint(aP)%64))&aO|int64(uint64(ag)>>(uint(aN)%64))))), t)
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if di != 0 {
		goto bx
	}
	dj = Fn9709(m, c+48, c+64)
	a = m.M
bx:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cU = int64(uint64(cT) >> 25)
	cc = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aW = aV & base.I32_wrap_i64(cT)
	cd = cc
	ce = cc
	aX = by
by:
	bN = *(*int64)(unsafe.Add(a, uint32(N+aW)))
	cV = bN ^ cU&127*72340172838076673
	cW = (cV ^ -1) & (cV + -72340172838076673) & -9187201950435737472
	if cW == 0 {
		goto bz
	}
	bo = cW
bA:
	bA = N + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3)+aW)&aV)*56
	dk = *(*int32)(unsafe.Add(a, uint32(bA+-48)))
	if k != dk {
		goto bB
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bA+-52)))
	bB = 0
	if k == bB {
		bE = bB
		goto h
	}
	bC = l
	bD = dl
	cf = k
bC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if cg != ch {
		goto bD
	}
	ci = 1
	cj = cf + -1
	if cj != 0 {
		bC = bC + ci
		bD = bD + ci
		cf = cj
		goto bC
	}
	bE = bB
h:
	if bE == 0 {
		goto bE
	}
bB:
	cX = (bo + -1) & bo
	if cX != 0 {
		bo = cX
		goto bA
	}
bz:
	bO = bN & -9187201950435737472
	if cd == 1 {
		a9 = aX
		goto bF
	}
	if bO == 0 {
		goto bG
	}
	a9 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bO)))>>3) + aW) & aV
bF:
	if bO&(bN<<1) != 0 {
		goto bH
	}
	cp = 1
	cq = a9
bI:
	cr = ce + 8
	aW = (cr + aW) & aV
	cd = cp
	ce = cr
	aX = cq
	goto by
j:
	Fn4781(m, bR)
	a = m.M
	goto k
m:
	bS = c5
	goto n
p:
	c9 = 0
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(c9)
	goto c
o:
	Fn10203(m, a7+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eh = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = em
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ct)))
	aZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if aZ == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if bG == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if cu == 0 {
		goto bJ
	}
	en = *(*int64)(unsafe.Add(a, uint32(aZ)))
	bH = aZ
	bI = aZ + 8
	bP = (en ^ -1) & -9187201950435737472
	cv = cu
bK:
	if bP != 0 {
		bK = bH
		cz = bI
		bp = bP
		goto bL
	}
	cw = bH
	bJ = bI
bM:
	cx = bJ + 8
	cy = cw + -448
	eo = *(*int64)(unsafe.Add(a, uint32(bJ)))
	cZ = -9187201950435737472
	c0 = eo & cZ
	if c0 == cZ {
		cw = cy
		bJ = cx
		goto bM
	}
	bK = cy
	cz = cx
	bp = c0 ^ -9187201950435737472
bL:
	cA = 0
	bL = bK + (cA-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3))*56
	ds = *(*int32)(unsafe.Add(a, uint32(bL+-56)))
	if ds != cA {
		dt = *(*int32)(unsafe.Add(a, uint32(bL+-52)))
		Fn12726(m, dt)
		a = m.M
	}
	Fn9357(m, bL+-40)
	a = m.M
	cB = cv + -1
	if cB != 0 {
		bH = bK
		bI = cz
		bP = (bp + -1) & bp
		cv = cB
		goto bK
	}
bJ:
	cC = bG * 56
	if cC+bG != -65 {
		Fn12726(m, aZ-cC+-56)
		a = m.M
	}
i:
	ak = *(*int32)(unsafe.Add(a, uint32(ct)))
	ep = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = eu
	m.G0 = c + 224
	return 1
bs:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483760
	goto a
br:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483759
	goto a
bq:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483758
	goto a
bp:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483757
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483540
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483541
	goto a
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483542
	goto a
bl:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483753
	goto a
bk:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483752
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483751
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483750
	goto a
bh:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483749
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483748
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483747
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483746
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483745
	goto a
bc:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483744
	goto a
bb:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483743
	goto a
ba:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483742
	goto a
a9:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483741
	goto a
a8:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483740
	goto a
a7:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483739
	goto a
a6:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483738
	goto a
a5:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483737
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483736
	goto a
a3:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	*(*int64)(unsafe.Add(a, uint32(b))) = cJ
	goto a
a2:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483734
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483733
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483732
	goto a
aZ:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483731
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483730
	goto a
aX:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483729
	goto a
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483728
	goto a
aV:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483727
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483726
	goto a
aT:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483725
	goto a
aS:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483724
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483723
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483722
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483721
	goto a
aO:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483720
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483719
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483718
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483717
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483716
	goto a
aJ:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483715
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483714
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483713
	goto a
aG:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483712
	goto a
aF:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483711
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483710
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483709
	goto a
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483708
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483707
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483706
	goto a
az:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483705
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483704
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483703
	goto a
aw:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483702
	goto a
av:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483701
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483700
	goto a
at:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483699
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483698
	goto a
ar:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483697
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483696
	goto a
ap:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483695
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483694
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483693
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483692
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483691
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483690
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483689
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483688
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483687
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483686
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483685
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483684
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483683
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483682
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483681
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483680
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483679
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483678
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483677
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483676
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483675
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483674
	goto a
T:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483673
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cH
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483672
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483625
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483626
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483627
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483628
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483629
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483666
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483665
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483664
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483663
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483662
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483661
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483660
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483659
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483658
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483657
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483656
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483655
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483654
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483653
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483652
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483651
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483650
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483649
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483648
	goto a
b:
	cs = bv + 1
	if cs != 114 {
		bw = cs
		bx = bv
		bz = bb
		bv = bw
		b4 = bx
		by = bz
		goto t
	}
	goto f
bt:
	Fn9357(m, c+136)
	a = m.M
	bb = by
	goto b
bu:
	dr = m.G0
	o = dr - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(o))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c + 223
	cY = 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cY)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cY)%64) | base.I64_extend_i32_u(o)
	Fn8594(m, 16780435, o+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	if 16 < uint32(k) {
		goto bN
	}
	dN = *(*int64)(unsafe.Add(a, uint32(c)))
	dO = *(*int64)(unsafe.Add(a, uint32(l)))
	F = dN ^ dO
	as = 56
	at = 65280
	au = 40
	av = 16711680
	aw = 24
	ax = 4278190080
	ay = 8
	dP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l+k+-8)))
	G = dP ^ dQ
	ac = (F<<(uint(as)%64) | F&at<<(uint(au)%64) | (F&av<<(uint(aw)%64) | F&ax<<(uint(ay)%64)) | (int64(uint64(F)>>(uint(ay)%64))&ax | int64(uint64(F)>>(uint(aw)%64))&av | (int64(uint64(F)>>(uint(au)%64))&at | int64(uint64(F)>>(uint(as)%64))))) * (G ^ -1)
	dR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ai = base.I64_rotl(ac<<(uint(as)%64)|ac&at<<(uint(au)%64)|(ac&av<<(uint(aw)%64)|ac&ax<<(uint(ay)%64))|(int64(uint64(ac)>>(uint(ay)%64))&ax|int64(uint64(ac)>>(uint(aw)%64))&av|(int64(uint64(ac)>>(uint(au)%64))&at|int64(uint64(ac)>>(uint(as)%64))))^(dR+bM)^(G<<(uint(as)%64)|G&at<<(uint(au)%64)|(G&av<<(uint(aw)%64)|G&ax<<(uint(ay)%64))|(int64(uint64(G)>>(uint(ay)%64))&ax|int64(uint64(G)>>(uint(aw)%64))&av|(int64(uint64(G)>>(uint(au)%64))&at|int64(uint64(G)>>(uint(as)%64)))))*F, int64(23))
	goto g
bw:
	b7 = l + k
	if !(3 < uint32(k)) {
		dI = int64(*(*uint8)(unsafe.Add(a, uint32(b7+-1))))
		dJ = int64(*(*uint16)(unsafe.Add(a, uint32(l))))
		bf = dJ
		bg = dI
		goto d
	}
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(b7+-4))))
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	bf = dL
	bg = dK
	goto d
bN:
	cO = *(*int64)(unsafe.Add(a, uint32(c)))
	b8 = l + k + -16
	dS = *(*int64)(unsafe.Add(a, uint32(b8)))
	H = cO ^ dS
	az = 56
	aA = 65280
	aB = 40
	aC = 16711680
	aD = 24
	aE = 4278190080
	aF = 8
	cP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dT = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	I = cP ^ dT
	ad = (H<<(uint(az)%64) | H&aA<<(uint(aB)%64) | (H&aC<<(uint(aD)%64) | H&aE<<(uint(aF)%64)) | (int64(uint64(H)>>(uint(aF)%64))&aE | int64(uint64(H)>>(uint(aD)%64))&aC | (int64(uint64(H)>>(uint(aB)%64))&aA | int64(uint64(H)>>(uint(az)%64))))) * (I ^ -1)
	cQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a8 = l
	b9 = k
	cR = base.I64_rotl(ad<<(uint(az)%64)|ad&aA<<(uint(aB)%64)|(ad&aC<<(uint(aD)%64)|ad&aE<<(uint(aF)%64))|(int64(uint64(ad)>>(uint(aF)%64))&aE|int64(uint64(ad)>>(uint(aD)%64))&aC|(int64(uint64(ad)>>(uint(aB)%64))&aA|int64(uint64(ad)>>(uint(az)%64))))^(cQ+bM)^(I<<(uint(az)%64)|I&aA<<(uint(aB)%64)|(I&aC<<(uint(aD)%64)|I&aE<<(uint(aF)%64))|(int64(uint64(I)>>(uint(aF)%64))&aE|int64(uint64(I)>>(uint(aD)%64))&aC|(int64(uint64(I)>>(uint(aB)%64))&aA|int64(uint64(I)>>(uint(az)%64)))))*H, int64(23))
bO:
	dU = *(*int64)(unsafe.Add(a, uint32(a8)))
	J = cO ^ dU
	aG = 56
	aH = 65280
	aI = 40
	aJ = 16711680
	aK = 24
	aL = 4278190080
	aM = 8
	dV = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	K = cP ^ dV
	ae = (J<<(uint(aG)%64) | J&aH<<(uint(aI)%64) | (J&aJ<<(uint(aK)%64) | J&aL<<(uint(aM)%64)) | (int64(uint64(J)>>(uint(aM)%64))&aL | int64(uint64(J)>>(uint(aK)%64))&aJ | (int64(uint64(J)>>(uint(aI)%64))&aH | int64(uint64(J)>>(uint(aG)%64))))) * (K ^ -1)
	cS = base.I64_rotl(ae<<(uint(aG)%64)|ae&aH<<(uint(aI)%64)|(ae&aJ<<(uint(aK)%64)|ae&aL<<(uint(aM)%64))|(int64(uint64(ae)>>(uint(aM)%64))&aL|int64(uint64(ae)>>(uint(aK)%64))&aJ|(int64(uint64(ae)>>(uint(aI)%64))&aH|int64(uint64(ae)>>(uint(aG)%64))))^(cR+cQ)^(K<<(uint(aG)%64)|K&aH<<(uint(aI)%64)|(K&aJ<<(uint(aK)%64)|K&aL<<(uint(aM)%64))|(int64(uint64(K)>>(uint(aM)%64))&aL|int64(uint64(K)>>(uint(aK)%64))&aJ|(int64(uint64(K)>>(uint(aI)%64))&aH|int64(uint64(K)>>(uint(aG)%64)))))*J, int64(23))
	ca = 16
	cb = b9 + -16
	if uint32(ca) < uint32(cb) {
		a8 = a8 + ca
		b9 = cb
		cR = cS
		goto bO
	}
	ai = cS
	goto g
bG:
	cp = 0
	cq = aX
	goto bI
bE:
	n = bA + -40
	d7 = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(n))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = eg
	if b6 != 0 {
		Fn12726(m, l)
		a = m.M
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq == -1 {
		bb = aX
		goto b
	}
	Fn9357(m, c)
	a = m.M
	bb = aX
	goto b
bD:
	bE = cg - ch
	goto h
bH:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(N+a9))))
	if ck < 0 {
		cm = ck
		aY = a9
		goto bP
	}
	dW = *(*int64)(unsafe.Add(a, uint32(N)))
	cl = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dW&-9187201950435737472))) >> 3)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(N+cl))))
	cm = dm
	aY = cl
bP:
	cn = base.I32_wrap_i64(cU) & 127
	*(*uint8)(unsafe.Add(a, uint32(N+aY))) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(N+(aY+-8)&aV+8))) = uint8(cn)
	dX = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(aU)+32)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(aU))) = d1
	ba = N + (0-aY)*56
	*(*int32)(unsafe.Add(a, uint32(ba+-48))) = k
	*(*int32)(unsafe.Add(a, uint32(ba+-52))) = l
	*(*int32)(unsafe.Add(a, uint32(ba+-56))) = b6
	aj = ba + -44
	d2 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = d6
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+60))
	co = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = do + co
	dp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dp - cm&co
	bb = aY
	goto b
}
func Fn10130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bR, bS, b, bT, bU, aN, bV, bW, T, aO, aP, bX, bY, bZ, b0, aQ int32
	var b1, b2, b3, j, b4, aR, b5, as, b6, b7, aS, b8, U, at, b9, ca int32
	var au, ad, aT, ae, Y, aU, cb, k, aV, l, cc, D, cd, ce, aW, aX int32
	var af, aY, aZ, a0, av, V, ag, aw, ax, cf, cg, a1, a2, a3, ch, ci int32
	var a4, ah, cj, ck, cl, cm, Z, a5, a6, cn, co, cp, cq, ai, a7, cr int32
	var a8, n, cs, aa, aj, a9, ba, bb, bc, bd, ct, ak, cu, W, ay, be int32
	var cv, bf, az, bg, cw, cx, cy, cz, cA, aA, al, bh, bi, bj, bk, E int32
	var bl, bm, am, cB, cC, bn, bo, cD, X, bp, aB, bq, aC, br, bs, bt int32
	var cE, aD, bu, aE, bv, aF, aG, aH, bw, bx, by, bz, aI, bA, bB, cF int32
	var cG, bC, bD, cH, cI, aJ, bE, aK, bF, bG, bH, cJ, an, bI, bJ, bK int32
	var aL int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, ab, ac, c, d, e, f, g, h int64
	var i, s, F, t, ao, bL, u, G, bM, v, H, o, w, ap, I, aq int64
	var bN, x, J, bO, y, K, p, L, z, N, A, O, q, P, B, Q int64
	var C, R, r, S, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aM, dh, bP int64
	var bQ, ar, di, dj, dk, dl, dm, dn, do int64
	_ = bR
	bR = 0
	bS = m.G0
	b = bS - 192
	m.G0 = b
	cK = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cK
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 191
	if bT == 2 {
		aQ = 20507012
		goto o
	}
	bU = 20507008
	aN = b + 64
	bV = 0
	bW = m.G0
	T = bW - 32
	m.G0 = T
	aO = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = bV
	aP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aO
	bX = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bX
	cL = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = cL
	bY = *(*int32)(unsafe.Add(a, _consts[69]))
	if bY != 2 {
		goto p
	}
	Fn4273(m, aP)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = aO
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if b0 == bZ {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = T + 32
	aQ = 20507012
o:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Fn9513(m, b, b1, b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b3 != 1 {
		goto q
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
a:
	m.G0 = b + 192
	return
p:
	Fn8670(m, bU, T+8)
	a = m.M
	goto c
r:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b4 == 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[60]))
	if aR != 0 {
		as = aR
		goto u
	}
	b5 = Fn8643(m)
	a = m.M
	as = b5
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	aS = *(*int32)(unsafe.Add(a, _consts[61]))
	if aS != 0 {
		U = aS
		goto v
	}
	b8 = Fn8644(m)
	a = m.M
	U = b8
v:
	at = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b))) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	ab = *(*int64)(unsafe.Add(a, uint32(U+8)))
	ac = ab ^ base.I64_extend_i32_u(ca)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	s = -6364136223846793006
	F = (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64))))) * s
	t = 3278503208170049880
	ao = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64)))) ^ ac*t
	bL = *(*int64)(unsafe.Add(a, uint32(U)+56))
	u = ao ^ bL
	G = (u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))) * s
	bM = *(*int64)(unsafe.Add(a, uint32(U)+32))
	v = u*t ^ (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) ^ bM
	H = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * s
	o = H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64)))) ^ v*t
	w = *(*int64)(unsafe.Add(a, uint32(U)))
	ap = w ^ -1
	I = (o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))) * ap
	aq = w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(I<<(uint(c)%64)|I&d<<(uint(e)%64)|(I&f<<(uint(g)%64)|I&h<<(uint(i)%64))|(int64(uint64(I)>>(uint(i)%64))&h|int64(uint64(I)>>(uint(g)%64))&f|(int64(uint64(I)>>(uint(e)%64))&d|int64(uint64(I)>>(uint(c)%64))))^o*aq, o)
	bN = *(*int64)(unsafe.Add(a, uint32(U)+48))
	x = ao ^ bN
	J = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * s
	bO = *(*int64)(unsafe.Add(a, uint32(U)+40))
	y = x*t ^ (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) ^ bO
	K = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * s
	p = K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64)))) ^ y*t
	L = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(L<<(uint(c)%64)|L&d<<(uint(e)%64)|(L&f<<(uint(g)%64)|L&h<<(uint(i)%64))|(int64(uint64(L)>>(uint(i)%64))&h|int64(uint64(L)>>(uint(g)%64))&f|(int64(uint64(L)>>(uint(e)%64))&d|int64(uint64(L)>>(uint(c)%64))))^p*aq, p)
	z = ao ^ bO
	N = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * s
	A = bL ^ (z*t ^ (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))))
	O = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * s
	q = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64)))) ^ A*t
	P = (q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))) * ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(P<<(uint(c)%64)|P&d<<(uint(e)%64)|(P&f<<(uint(g)%64)|P&h<<(uint(i)%64))|(int64(uint64(P)>>(uint(i)%64))&h|int64(uint64(P)>>(uint(g)%64))&f|(int64(uint64(P)>>(uint(e)%64))&d|int64(uint64(P)>>(uint(c)%64))))^q*aq, q)
	B = ao ^ bM
	Q = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * s
	C = bN ^ (B*t ^ (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))))
	R = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * s
	r = R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64)))) ^ C*t
	S = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(S<<(uint(c)%64)|S&d<<(uint(e)%64)|(S&f<<(uint(g)%64)|S&h<<(uint(i)%64))|(int64(uint64(S)>>(uint(i)%64))&h|int64(uint64(S)>>(uint(g)%64))&f|(int64(uint64(S)>>(uint(e)%64))&d|int64(uint64(S)>>(uint(c)%64))))^r*aq, r)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 17179869184
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if au == at {
		E = at
		goto d
	}
	ad = b + 152
	aT = 0
	ae = aT
	Y = aT
	aU = 4
w:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = *(*int32)(unsafe.Add(a, uint32(cb+ae)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
x:
	l = b + 64
	cc = m.G0
	D = cc - 48
	m.G0 = D
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+87)))
	if ce&16 != 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < aW {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = aW + 1
z:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + 1
A:
	af = Fn12722(m, 8)
	a = m.M
	if af == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = af
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(aY)
	ax = aZ
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	m.G0 = D + 48
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cf == 0 {
		goto C
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
f:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		X = Y
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		X = Y
		goto b
	}
	Fn2144(m, j)
	a = m.M
	X = Y
b:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto D
	}
	aB = bp
	bq = X
E:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs
	if bs != 0 {
		goto h
	}
	Fn2144(m, aC)
	a = m.M
h:
	bt = bq + -1
	if bt != 0 {
		aB = aB + 4
		bq = bt
		goto E
	}
D:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cE != 0 {
		Fn12726(m, bp)
		a = m.M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bu == 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	dg = *(*int64)(unsafe.Add(a, uint32(aE)))
	bv = bu
	aF = aE + 8
	aG = aE
	aM = (dg ^ -1) & -9187201950435737472
G:
	if aM != 0 {
		bz = aF
		aI = aG
		ar = aM
		goto H
	}
	aH = aF
	bw = aG
I:
	bx = aH + 8
	by = bw + -96
	dh = *(*int64)(unsafe.Add(a, uint32(aH)))
	bP = -9187201950435737472
	bQ = dh & bP
	if bQ == bP {
		aH = bx
		bw = by
		goto I
	}
	bz = bx
	aI = by
	ar = bQ ^ -9187201950435737472
H:
	bA = 0
	bB = aI + (bA-int32(uint32(base.I32_wrap_i64(base.I64_ctz(ar)))>>3))*12
	cF = *(*int32)(unsafe.Add(a, uint32(bB+-12)))
	if cF != bA {
		cG = *(*int32)(unsafe.Add(a, uint32(bB+-8)))
		Fn12726(m, cG)
		a = m.M
	}
	bC = bv + -1
	if bC != 0 {
		bv = bC
		aF = bz
		aG = aI
		aM = (ar + -1) & ar
		goto G
	}
F:
	bD = aD * 12 & -8
	if bD+aD == -25 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12726(m, cH-bD+-16)
	a = m.M
	goto a
s:
	aL = Fn12723(m, l3)
	a = m.M
	if aL == 0 {
		goto r
	}
	if l3 == 0 {
		goto J
	}
	base.MemoryCopy(m, aL, l2, l3)
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1
	goto a
t:
	an = Fn12723(m, 8)
	a = m.M
	if an == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(an))) = 19598461
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
L:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cI
	di = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = do
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bo
	if E == 0 {
		goto M
	}
	aJ = am
	bE = E
N:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bG
	if bG != 0 {
		goto i
	}
	Fn2144(m, aK)
	a = m.M
i:
	bH = bE + -1
	if bH != 0 {
		aJ = aJ + 4
		bE = bH
		goto N
	}
M:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cJ == 0 {
		goto a
	}
	Fn12726(m, am)
	a = m.M
	goto a
d:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10108(m, b+64, am, E)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cB == 0 {
		goto O
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	X = E
	goto b
P:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8633(m, 1, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = 0
	a0 = Fn3114(m, k, D+44)
	a = m.M
	if a0 == 0 {
		Fn8616(m, D+8)
		a = m.M
		cS = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = cS
		av = D + 16
		cT = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(av)+16))
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = cV
		ax = 1
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)+44))
	if V != 0 {
		goto R
	}
	aw = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	ax = 0
	goto e
R:
	ag = Fn12722(m, V)
	a = m.M
	if ag == 0 {
		goto Q
	}
	if V == 0 {
		aw = ag
		goto k
	}
	base.MemoryCopy(m, ag, a0, V)
	aw = ag
	goto k
S:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y != ct {
		aA = aU
		goto l
	}
	ak = b + 52
	cu = m.G0
	W = cu - 16
	m.G0 = W
	ay = 4
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bf = be << 1
	if uint32(ay) < uint32(bf) {
		goto T
	}
	az = ay
U:
	bg = 4
	Fn8635(m, W+ay, be, cv, az, bg, bg)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cw != 1 {
		goto V
	}
	cx = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn8633(m, cx, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = Fn2153(m, k)
	a = m.M
	if a3 != 0 {
		goto S
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = ci + 88
	ah = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ch
	if ah == 0 {
		goto W
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ck = *(*int32)(unsafe.Add(a, _consts[48]))
	if ck == 2 {
		goto X
	}
	cl = 0
	cm = m.G0
	Z = cm - 16
	m.G0 = Z
	a5 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cl
	a6 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = b + 191
	cn = *(*int32)(unsafe.Add(a, _consts[48]))
	if cn != 2 {
		goto Y
	}
	Fn4273(m, a6)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = a5
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if cp == co {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = Z + 16
X:
	cq = *(*int32)(unsafe.Add(a, _consts[49]))
	if cj == cq {
		goto P
	}
	ai = b + 152
	a7 = 0
	cr = m.G0
	a8 = 48
	n = cr - a8
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(a7)
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(cs)
	Fn11411(m, n+36, n+47)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = c3
	m.G0 = n + a8
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	c4 = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	if a2 == 0 {
		goto f
	}
	Fn12726(m, a1)
	a = m.M
	goto f
W:
	aa = b + 152
	aj = Fn12722(m, 8)
	a = m.M
	if aj != 0 {
		goto aa
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11406(m, Z+4)
	a = m.M
	goto m
aa:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19765396
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+28)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(a9)
	goto Z
l:
	*(*int32)(unsafe.Add(a, uint32(aA+ae))) = a3
	al = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	Fn9497(m, b, b+64)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(au) < uint32(bj) {
		goto ab
	}
	bk = bj
ac:
	if uint32(al) < uint32(bk) {
		ae = ae + 4
		Y = al
		aU = aA
		goto w
	}
	E = al
	goto d
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = cA
	goto l
T:
	az = bf
	goto U
V:
	cz = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = az
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cz
	m.G0 = W + 16
	goto ad
ab:
	bk = au
	goto ac
O:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10109(m, b+104, am, E, l2, l3)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cD != 1 {
		goto L
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
	if bo == 0 {
		X = E
		goto b
	}
	Fn12726(m, bn)
	a = m.M
	X = E
	goto b
K:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var di, b, aW, aX, aY, az, dj, dk, dl, aZ, aA, h, bP, aa, dm, bQ int32
	var a0, dn, bR, do, R, aB, a1, bS, a2, S, bT, E, bU, bV, a3, bW int32
	var bX, bY, bZ, b0, b1, b2, dp, b3, b4, b5, b6, b7, b8, F, G, dq int32
	var i, ab, dr, b9, a4, ds, ca, dt, ac, ad, du, c, dv, p, ae, dw int32
	var cb, a5, dx, cc, dy, af, T, k, a6, l, ag, dz, cd, a7, dA, ce int32
	var dB, w, j, dC, aC, aD, dD, H, a8, cf, cg, dE, ch, ci, a9, ba int32
	var dF, dG, dH, dI, dJ, bb, dK, dL, aE, aF, dM, I, bc, cj, ck, dN int32
	var cl, cm, bd, be, dO, dP, dQ, dR, dS, bf, cn, bg, co, dT, ah, e int32
	var cp, dU, n, x, dV, dW, dX, dY, cq, dZ, cr, d0, d1, d2, d3, q int32
	var ai, d4, cs, bh, d5, ct, d6, aj, aG, d7, J, d8, aH, aI, d9, K int32
	var bi, cu, cv, ea, cw, cx, bj, bk, eb, ec, ed, ee, cy, ef, cz, eg int32
	var aJ, cA, eh, f, bl, ei, ak, ej, cB, bm, ek, cC, el, aK, aL, r int32
	var al, em, cD, bn, en, cE, eo, y, U, ep, cF, am, cG, V, bo, bp int32
	var bq, eq, an, ao, s, ap, er, cH, br, es, cI, et, z, aq, cJ, ar int32
	var as, at, eu, aM, cK, ev, g, bs, ew, au, ex, cL, bt, ey, cM, ez int32
	var aN, aO, t, av, eA, cN, bu, eB, cO, eC, A, W, u, eD, v, aw int32
	var eE, cP, bv, eF, cQ, eG, X, aP, eH, eI, eJ, aQ, aR, eK, L, bw int32
	var cR, cS, eL, cT, cU, bx, by, eM, eN, eO, eP, eQ, eR, eS, eT, bz int32
	var cV, eU, eV, eW, cW, aS, eX, bA, Y, bB, eY, bC, bD, bE, cX, cY int32
	var cZ, c0, c1, bF, eZ, e0, e1, e2, c2, e3, c3, o, c4, B, ax, e4 int32
	var c5, bG, e5, c6, e6, N, Z, e7, aT, aU, e8, O, bH, c7, c8, e9 int32
	var c9, da, bI, bJ, fa, fb, fc, fd, fe, bK, bL, aV, bM, db, ff, fg int32
	var fh, dc, C, D, d, P, Q, fi, dd, fj, fk, fl, fm, fn, fo, de int32
	var fp, df, fq, fr, fs, ft, bN, ay, dg, fu, fv, bO, fw, fx int32
	var fy, fz, dh, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga int64
	_, _, _ = dv, ei, ew
	di = m.G0
	b = di - 192
	m.G0 = b
	if l3 <= -1 {
		goto aa
	}
	aW = Fn12723(m, l3)
	a = m.M
	if aW == 0 {
		goto ab
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	aZ = l2 + l3
	aA = aX
	h = l2
ac:
	if h != aZ {
		goto ad
	}
	bP = 0
	bS = aA
	a2 = aZ
	S = bP
	bT = bP
ae:
	E = aZ
af:
	if a2 == E {
		F = bT
		goto ag
	}
	bU = -1
	bV = E + bU
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	if bU < a3 {
		b7 = a3
		b8 = bV
		goto ah
	}
	bW = E + -2
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bY = base.I32_extend8_s(bX)
	if bY < -64 {
		goto ai
	}
	b5 = bW
	b6 = bX & 31
aj:
	b7 = b6<<6 | a3&63
	b8 = b5
ah:
	if uint32(b7) < 33 {
		E = b8
		goto af
	}
	F = bS - a2 + E
ag:
	G = l2 + S
	if az == 0 {
		goto F
	}
	if uint32(l3) <= uint32(F-S) {
		goto ak
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	m.T0[dq].(func(*base.Module, int32, int32))(m, az, 1)
	a = m.M
ak:
	i = G
G:
	if i == l2+F {
		goto F
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if ab <= -1 {
		goto al
	}
	ac = i + 1
	ad = ab & 255
l:
	if 13 < uint32(ad) {
		i = ac
		goto G
	}
	if int32(1)<<(uint(ad)%32)&9728 == 0 {
		i = ac
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	m.T0[du].(func(*base.Module, int32, int32))(m, az, 9)
	a = m.M
F:
	c = l2 + F
	dv = base.B2i32(F == S)
	if F == S {
		goto am
	}
	p = G
an:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if ae <= -1 {
		goto ao
	}
	af = p + 1
	T = ae & 255
m:
	if 13 < uint32(T) {
		goto H
	}
	if int32(1)<<(uint(T)%32)&9728 == 0 {
		goto H
	}
	if af != c {
		p = af
		goto an
	}
I:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ah != 0 {
		goto ap
	}
aq:
	bO = 6
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bO)
	fw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fw != 0 {
		fx = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn12726(m, fx)
		a = m.M
	}
a:
	m.G0 = b + 192
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = *(*int32)(unsafe.Add(a, uint32(C)+20))
	P = *(*int32)(unsafe.Add(a, uint32(C)+32))
	Q = P + 1
	if Q == 0 {
		goto n
	}
	if uint32(Q) < uint32(D) {
		goto ar
	}
	if Q == D {
		goto n
	}
as:
	Fn11158(m, d, D, Q, D, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dc == 0 {
		goto aq
	}
	C = dc
	goto d
b:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d8 != n {
		goto K
	}
	aH = b + 56
	aI = 1
	d9 = m.G0
	K = d9 - 16
	m.G0 = K
	bi = aI + n
	if uint32(aI) <= uint32(bi) {
		goto at
	}
	cu = 0
	Fn8633(m, cu, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = 2
	goto b
aa:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bS = a1
	a2 = R
	S = aA
	bT = a1
	goto ae
ad:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if aa <= -1 {
		goto av
	}
	R = h + 1
	aB = aa & 255
o:
	a1 = R - h + aA
	if uint32(aB) < 33 {
		aA = a1
		h = R
		goto ac
	}
	goto au
av:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bQ = dm & 63
	a0 = aa & 31
	if !(4294967263 < uint32(aa)) {
		R = h + 2
		aB = a0<<6 | bQ
		goto o
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bR = bQ<<6 | dn&63
	if !(4294967280 <= uint32(aa)) {
		R = h + 3
		aB = bR | a0<<12
		goto o
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	R = h + 4
	aB = bR<<6 | do&63 | a0<<18&1835008
	goto o
ai:
	bZ = E + -3
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	b1 = base.I32_extend8_s(b0)
	if b1 < -64 {
		goto aw
	}
	b3 = bZ
	b4 = b0 & 15
ax:
	b5 = b3
	b6 = b4<<6 | bY&63
	goto aj
aw:
	b2 = E + -4
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	b3 = b2
	b4 = dp&7<<6 | b1&63
	goto ax
al:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	b9 = dr & 63
	a4 = ab & 31
	if !(4294967263 < uint32(ab)) {
		ac = i + 2
		ad = a4<<6 | b9
		goto l
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ca = b9<<6 | ds&63
	if !(4294967280 <= uint32(ab)) {
		ac = i + 3
		ad = ca | a4<<12
		goto l
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	ac = i + 4
	ad = ca<<6 | dt&63 | a4<<18&1835008
	goto l
ap:
	if F == S {
		C = ah
		goto d
	}
	q = G
ay:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if ai <= -1 {
		goto az
	}
	aj = q + 1
	aG = ai & 255
p:
	switch aG + -9 {
	case 0, 1, 4:
		goto aA
	default:
		C = ah
		goto d
	case 26:
		goto aB
	}
L:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dU
	fy = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fz
	dh = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	fA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fA
	n = base.I32_wrap_i64(dh)
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch cp + -2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	default:
		goto c
	}
aG:
	if 25 < uint32(T&2097119+-65) {
		goto I
	}
	k = G
	a6 = aW
	l = 0
M:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if ag <= -1 {
		goto aH
	}
	w = k + 1
	j = ag & 255
q:
	if 13 < uint32(j) {
		goto N
	}
	if int32(1)<<(uint(j)%32)&9728 == 0 {
		goto N
	}
	if w != c {
		k = w
		goto M
	}
	co = l
aI:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if dT == 1 {
		e = c
		cp = co
		goto L
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto I
ao:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	cb = dw & 63
	a5 = ae & 31
	if !(4294967263 < uint32(ae)) {
		af = p + 2
		T = a5<<6 | cb
		goto m
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cc = cb<<6 | dx&63
	if !(4294967280 <= uint32(ae)) {
		af = p + 3
		T = cc | a5<<12
		goto m
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	af = p + 4
	T = cc<<6 | dy&63 | a5<<18&1835008
	goto m
H:
	goto aG
aH:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cd = dz & 63
	a7 = ag & 31
	if !(4294967263 < uint32(ag)) {
		w = k + 2
		j = a7<<6 | cd
		goto q
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ce = cd<<6 | dA&63
	if !(4294967280 <= uint32(ag)) {
		w = k + 3
		j = ce | a7<<12
		goto q
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	w = k + 4
	j = ce<<6 | dB&63 | a7<<18&1835008
	goto q
N:
	if uint32(j+-97) < 26 {
		goto r
	}
	if uint32(j+-48) < 10 {
		goto r
	}
	switch j + -43 {
	case 0, 2, 3:
		goto r
	default:
	case 15:
		e = w
		cp = l
		goto L
	}
	if 25 < uint32(j+-65) {
		goto aJ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dC != l {
		bb = a6
		goto O
	}
	aC = b + 20
	aD = 1
	dD = m.G0
	H = dD - 16
	m.G0 = H
	a8 = aD + l
	if uint32(aD) <= uint32(a8) {
		goto aK
	}
	cf = 0
	Fn8633(m, cf, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bg = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	if w != c {
		k = w
		a6 = cn
		l = bg
		goto M
	}
	co = bg
	goto aI
r:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dL != l {
		bf = a6
		goto Q
	}
	aE = b + 20
	aF = 1
	dM = m.G0
	I = dM - 16
	m.G0 = I
	bc = aF + l
	if uint32(aF) <= uint32(bc) {
		goto aL
	}
	cj = 0
	Fn8633(m, cj, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dK = j | 32
	*(*uint8)(unsafe.Add(a, uint32(bb+l))) = uint8(dK)
	cn = bb
	goto P
aM:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = dJ
	goto O
aK:
	cg = *(*int32)(unsafe.Add(a, uint32(aC)))
	dE = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ch = 8
	ci = cg << 1
	if uint32(a8) < uint32(ci) {
		goto aN
	}
	a9 = a8
aO:
	if uint32(a9) < uint32(ch) {
		goto aP
	}
	ba = a9
aQ:
	Fn12274(m, H+4, cg, dE, ba, aD, aD)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if dF != 1 {
		goto aR
	}
	dG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, dG, dH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	a9 = ci
	goto aO
aP:
	ba = ch
	goto aQ
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dI
	m.G0 = H + 16
	goto aM
Q:
	*(*uint8)(unsafe.Add(a, uint32(bf+l))) = uint8(j)
	cn = bf
	goto P
aS:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = dS
	goto Q
aL:
	ck = *(*int32)(unsafe.Add(a, uint32(aE)))
	dN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cl = 8
	cm = ck << 1
	if uint32(bc) < uint32(cm) {
		goto aT
	}
	bd = bc
aU:
	if uint32(bd) < uint32(cl) {
		goto aV
	}
	be = bd
aW:
	Fn12274(m, I+4, ck, dN, be, aF, aF)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dO != 1 {
		goto aX
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, dP, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bd = cm
	goto aU
aV:
	be = cl
	goto aW
aX:
	dR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = be
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dR
	m.G0 = I + 16
	goto aS
aY:
	d3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d3 != 1701603686 {
		goto c
	}
	J = 0
	goto b
aD:
	cq = 1
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	cr = x + 2
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if (dZ^29559|(d0^115))&65535 == 0 {
		J = cq
		goto b
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if (d1^29798|(d2^112))&65535 == 0 {
		J = cq
		goto b
	}
	goto c
aC:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if dY != 29559 {
		goto c
	}
	J = 1
	goto b
aF:
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(x+4))))
	if dW^1886680168|(dX^115) != 0 {
		goto c
	}
	J = 1
	goto b
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if dV != 1886680168 {
		goto aY
	}
	J = 1
	goto b
aB:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d7
	fB = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fE
	Fn12275(m, l0, b+152, ah, G, c)
	a = m.M
	goto a
az:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	cs = d4 & 63
	bh = ai & 31
	if !(4294967263 < uint32(ai)) {
		aj = q + 2
		aG = bh<<6 | cs
		goto p
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	ct = cs<<6 | d5&63
	if !(4294967280 <= uint32(ai)) {
		aj = q + 3
		aG = ct | bh<<12
		goto p
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	aj = q + 4
	aG = ct<<6 | d6&63 | bh<<18&1835008
	goto p
aA:
	if aj != c {
		q = aj
		goto ay
	}
	C = ah
	goto d
K:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ef = 58
	*(*uint8)(unsafe.Add(a, uint32(cy+n))) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 1
	switch J {
	default:
	case 1:
		goto aZ
	case 2:
		goto a0
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cz == 0 {
		goto R
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	aJ = b + 152
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = 20105244
	bl = eh
a1:
	ei = base.B2i32(f == 20105246)
	if f == 20105246 {
		goto s
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if ak <= -1 {
		goto a2
	}
	aK = f + 1
	aL = ak & 255
t:
	if bl == cA {
		goto s
	}
	r = bl
a3:
	al = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if al <= -1 {
		goto a4
	}
	y = r + 1
	U = al & 255
u:
	if 13 < uint32(U) {
		goto S
	}
	if int32(1)<<(uint(U)%32)&9728 == 0 {
		goto S
	}
	if y != cA {
		r = y
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = y
a5:
	if f == 20105246 {
		goto R
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	m.T0[ep].(func(*base.Module, int32, int32))(m, cz, 4)
	a = m.M
R:
	cF = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == cF {
		aS = cF
		goto e
	}
	cG = 0
	V = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if V == cG {
		aS = cG
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(am)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(V) < uint32(bp) {
		goto a6
	}
	if V == bp {
		goto T
	}
a7:
	Fn11158(m, bo, bp, 0, V, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	goto K
at:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cw = 8
	cx = cv << 1
	if uint32(bi) < uint32(cx) {
		goto a9
	}
	bj = bi
ba:
	if uint32(bj) < uint32(cw) {
		goto bb
	}
	bk = bj
bc:
	Fn12274(m, K+4, cv, ea, bk, aI, aI)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if eb != 1 {
		goto bd
	}
	ec = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, ec, ed)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bj = cx
	goto ba
bb:
	bk = cw
	goto bc
bd:
	ee = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ee
	m.G0 = K + 16
	goto a8
f:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c2 == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	if e == c {
		goto g
	}
	o = e
	c4 = 1
	B = c3
U:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if ax <= -1 {
		goto be
	}
	N = o + 1
	Z = ax & 255
w:
	switch Z + -9 {
	case 0, 1, 4:
		goto bf
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		aV = B
		goto h
	case 38:
		goto bg
	default:
	}
	if Z != 92 {
		aV = B
		goto h
	}
bg:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if e7 != B {
		bK = c4
		goto V
	}
	aT = b + 152
	aU = 1
	e8 = m.G0
	O = e8 - 16
	m.G0 = O
	bH = aU + B
	if uint32(aU) <= uint32(bH) {
		goto bh
	}
	c7 = 0
	Fn8633(m, c7, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e2
	fV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fY
	Fn12282(m, l0, b+152, e1, e0, 2, n)
	a = m.M
	goto a
bj:
	bA = *(*int32)(unsafe.Add(a, uint32(at)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(at)+32))
	if Y == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if uint32(Y) < uint32(bB) {
		goto bk
	}
	if Y == bB {
		goto x
	}
bl:
	Fn11158(m, bA, bB, 0, Y, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eX
	fN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fQ
	Fn12280(m, l0, b+152, e, c, aS)
	a = m.M
	goto a
T:
	if V != 4 {
		aS = 0
		goto e
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if eW == 1701603686 {
		goto bm
	}
	cW = 0
bn:
	aS = cW
	goto e
a6:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(bo+V))))
	if eV < -64 {
		goto a7
	}
	goto T
a0:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eu
	fF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	aM = b + 152
	cK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = 20105244
	bs = ev
bo:
	ew = base.B2i32(g == 20105246)
	if g == 20105246 {
		goto y
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if au <= -1 {
		goto bp
	}
	aN = g + 1
	aO = au & 255
z:
	if bs == cK {
		goto y
	}
	t = bs
bq:
	av = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if av <= -1 {
		goto br
	}
	A = t + 1
	W = av & 255
A:
	if 13 < uint32(W) {
		goto W
	}
	if int32(1)<<(uint(W)%32)&9728 == 0 {
		goto W
	}
	if A != cK {
		t = A
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = A
bs:
	if g == 20105246 {
		goto bi
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(eD)
	if e == c {
		goto X
	}
	v = e
bt:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aw <= -1 {
		goto bu
	}
	X = v + 1
	aP = aw & 255
B:
	switch aP + -9 {
	case 0, 1, 4:
		goto bv
	default:
	case 38:
		goto bw
	}
X:
	Fn12277(m, b, b+96, e, c)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = eH
	cV = eI
bx:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eU
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fM
	Fn12279(m, l0, b+152, 2, n, u, u, u, b+135, 0, bz, u, cV, bz)
	a = m.M
	goto a
aZ:
	bq = 0
	eq = base.B2i32(e == c)
	if eq == bq {
		goto by
	}
	ar = c
	as = bq
i:
	if 1 < uint32(as) {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at != 0 {
		goto bj
	}
	goto f
s:
	goto a5
a2:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cB = ej & 63
	bm = ak & 31
	if !(4294967263 < uint32(ak)) {
		aK = f + 2
		aL = bm<<6 | cB
		goto t
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cC = cB<<6 | ek&63
	if !(4294967280 <= uint32(ak)) {
		aK = f + 3
		aL = cC | bm<<12
		goto t
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	aK = f + 4
	aL = cC<<6 | el&63 | bm<<18&1835008
	goto t
S:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = y
	if U == aL {
		f = aK
		bl = y
		goto a1
	}
	goto s
a4:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	cD = em & 63
	bn = al & 31
	if !(4294967263 < uint32(al)) {
		y = r + 2
		U = bn<<6 | cD
		goto u
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	cE = cD<<6 | en&63
	if !(4294967280 <= uint32(al)) {
		y = r + 3
		U = cE | bn<<12
		goto u
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	y = r + 4
	U = cE<<6 | eo&63 | bn<<18&1835008
	goto u
by:
	an = e
	ao = bq
bz:
	s = an
bA:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if ap <= -1 {
		goto bB
	}
	z = s + 1
	aq = ap & 255
C:
	switch aq + -9 {
	case 0, 1, 4:
		goto bC
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		ar = an
		as = ao
		goto i
	case 38:
		goto bD
	default:
	}
	if aq != 92 {
		ar = an
		as = ao
		goto i
	}
bD:
	cJ = ao + 1
	if z != c {
		an = z
		ao = cJ
		goto bz
	}
	ar = z
	as = cJ
	goto i
bE:
	ar = an
	as = ao
	goto i
bB:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	cH = er & 63
	br = ap & 31
	if !(4294967263 < uint32(ap)) {
		z = s + 2
		aq = br<<6 | cH
		goto C
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	cI = cH<<6 | es&63
	if !(4294967280 <= uint32(ap)) {
		z = s + 3
		aq = cI | br<<12
		goto C
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	z = s + 4
	aq = cI<<6 | et&63 | br<<18&1835008
	goto C
bC:
	if z != c {
		s = z
		goto bA
	}
	goto bE
y:
	goto bs
bp:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cL = ex & 63
	bt = au & 31
	if !(4294967263 < uint32(au)) {
		aN = g + 2
		aO = bt<<6 | cL
		goto z
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cM = cL<<6 | ey&63
	if !(4294967280 <= uint32(au)) {
		aN = g + 3
		aO = cM | bt<<12
		goto z
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	aN = g + 4
	aO = cM<<6 | ez&63 | bt<<18&1835008
	goto z
W:
	*(*int32)(unsafe.Add(a, uint32(aM))) = A
	if W == aO {
		g = aN
		bs = A
		goto bo
	}
	goto y
br:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	cN = eA & 63
	bu = av & 31
	if !(4294967263 < uint32(av)) {
		A = t + 2
		W = bu<<6 | cN
		goto A
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cO = cN<<6 | eB&63
	if !(4294967280 <= uint32(av)) {
		A = t + 3
		W = cO | bu<<12
		goto A
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	A = t + 4
	W = cO<<6 | eC&63 | bu<<18&1835008
	goto A
bw:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eJ != u {
		goto Y
	}
	aQ = b + 96
	aR = 1
	eK = m.G0
	L = eK - 16
	m.G0 = L
	bw = aR + u
	if uint32(aR) <= uint32(bw) {
		goto bF
	}
	cR = 0
	Fn8633(m, cR, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	goto X
bu:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	cP = eE & 63
	bv = aw & 31
	if !(4294967263 < uint32(aw)) {
		X = v + 2
		aP = bv<<6 | cP
		goto B
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	cQ = cP<<6 | eF&63
	if !(4294967280 <= uint32(aw)) {
		X = v + 3
		aP = cQ | bv<<12
		goto B
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	X = v + 4
	aP = cQ<<6 | eG&63 | bv<<18&1835008
	goto B
bv:
	if X != c {
		v = X
		goto bt
	}
	goto bG
Y:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eR = 47
	*(*uint8)(unsafe.Add(a, uint32(eQ+u))) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u + 1
	Fn12278(m, b+8, b+96, u, X, c)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = eS
	cV = eT
	goto bx
bF:
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eL = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cT = 8
	cU = cS << 1
	if uint32(bw) < uint32(cU) {
		goto bH
	}
	bx = bw
bI:
	if uint32(bx) < uint32(cT) {
		goto bJ
	}
	by = bx
bK:
	Fn12274(m, L+4, cS, eL, by, aR, aR)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if eM != 1 {
		goto bL
	}
	eN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, eN, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	bx = cU
	goto bI
bJ:
	by = cT
	goto bK
bL:
	eP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = by
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = eP
	m.G0 = L + 16
	goto Y
bm:
	cW = am
	goto bn
x:
	if Y != n {
		goto f
	}
	bC = 0
	if n == bC {
		bF = bC
		goto Z
	}
	bD = bA
	bE = cy
	cX = n
bM:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if cY != cZ {
		goto bN
	}
	c0 = 1
	c1 = cX + -1
	if c1 != 0 {
		bD = bD + c0
		bE = bE + c0
		cX = c1
		goto bM
	}
	bF = bC
Z:
	if bF != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eZ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fU
	Fn12281(m, l0, b+152, e, c, 1, at)
	a = m.M
	goto a
bk:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(bA+Y))))
	if eY < -64 {
		goto bl
	}
	goto x
bN:
	bF = cY - cZ
	goto Z
v:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fh
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f2
	Fn12282(m, l0, b+152, ar, c, 1, n)
	a = m.M
	goto a
g:
	fg = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	m.T0[fg].(func(*base.Module, int32, int32))(m, c2, 3)
	a = m.M
	goto v
bO:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	db = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aV != 2 {
		goto bP
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if db != 0 {
		Fn12726(m, bM)
		a = m.M
	}
	if ff != 12079 {
		goto g
	}
	goto v
be:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	c5 = e4 & 63
	bG = ax & 31
	if !(4294967263 < uint32(ax)) {
		N = o + 2
		Z = bG<<6 | c5
		goto w
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	c6 = c5<<6 | e5&63
	if !(4294967280 <= uint32(ax)) {
		N = o + 3
		Z = c6 | bG<<12
		goto w
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	N = o + 4
	Z = c6<<6 | e6&63 | bG<<18&1835008
	goto w
h:
	goto bO
bf:
	if N != c {
		o = N
		goto U
	}
	aV = B
	goto h
V:
	*(*uint8)(unsafe.Add(a, uint32(bK+B))) = uint8(Z)
	bL = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	if N != c {
		o = N
		c4 = bK
		B = bL
		goto U
	}
	aV = bL
	goto h
bQ:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bK = fe
	goto V
bh:
	c8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c9 = 8
	da = c8 << 1
	if uint32(bH) < uint32(da) {
		goto bR
	}
	bI = bH
bS:
	if uint32(bI) < uint32(c9) {
		goto bT
	}
	bJ = bI
bU:
	Fn12274(m, O+4, c8, e9, bJ, aU, aU)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fa != 1 {
		goto bV
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, fb, fc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	bI = da
	goto bS
bT:
	bJ = c9
	goto bU
bV:
	fd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = fd
	m.G0 = O + 16
	goto bQ
bP:
	if db == 0 {
		goto g
	}
	Fn12726(m, bM)
	a = m.M
	goto g
n:
	dd = 7
	if D == Q {
		bO = dd
		goto J
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d+Q))))
	if fj != 47 {
		bO = dd
		goto J
	}
	if P == 0 {
		goto D
	}
	if uint32(P) < uint32(D) {
		goto bW
	}
	if P == D {
		goto D
	}
bX:
	Fn11158(m, d, D, 0, P, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fi = int32(*(*int8)(unsafe.Add(a, uint32(d+Q))))
	if fi < -64 {
		goto as
	}
	goto n
D:
	switch P + -2 {
	case 0:
		goto bY
	case 1:
		goto bZ
	case 2:
		goto b0
	case 3:
		goto b1
	default:
	}
j:
	ay = 2
k:
	dg = ay & 255
	if dg == 0 {
		goto b2
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fu
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f6
	Fn12281(m, l0, b+152, G, c, dg, C)
	a = m.M
	goto a
bW:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(d+P))))
	if fk < -64 {
		goto bX
	}
	goto D
b2:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fv
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ga
	Fn12280(m, l0, b+152, G, c, C)
	a = m.M
	goto a
E:
	ay = bN
	goto k
b3:
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	if ft != 1701603686 {
		goto j
	}
	bN = 0
	goto E
bZ:
	de = 1
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	df = d + 2
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if (fp^29559|(fq^115))&65535 == 0 {
		bN = de
		goto E
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if (fr^29798|(fs^112))&65535 == 0 {
		bN = de
		goto E
	}
	goto j
bY:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if fo != 29559 {
		goto j
	}
	ay = 1
	goto k
b1:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if fm^1886680168|(fn^115) != 0 {
		goto j
	}
	ay = 1
	goto k
b0:
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if fl != 1886680168 {
		goto b3
	}
	ay = 1
	goto k
}
func Fn11711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aF, by, b, bz, aG, bA, bB, bC, aH, bD, aI, Q, f, i, A, aJ int32
	var bE, bF, bG, bH, bI, bJ, aK, V, bK, bL, j, bM, bN, bO, W, X int32
	var Y, aL, aM, bP, bQ, bR, bS, Z, aa, aN, aO, aP, aQ, aR, aS, ab int32
	var B, bT, K, bU, L, aT, N, bV, aU, bW, ac, aV, bX, aW, bY, k int32
	var bZ, b0, aX, ad, b1, E, b2, b3, b4, b5, aY, b6, aZ, F, e, g int32
	var l, a0, b7, b8, ae, af, ag, ah, ai, R, a1, a2, a3, aj, C, b9 int32
	var S, ca, ak, a4, D, cb, a5, cc, a6, a7, cd, O, ce, n, cf, cg int32
	var ch, ci, cj, ck, a8, al, cl, G, cm, cn, co, am, an, ao, a9, ba int32
	var cp, bb, cq, cr, cs, bc, ap, ct, H, cu, cv, cw, cx, cy, cz, cA int32
	var cB, T, aq, ar, cC, h, bd, cD, be, cE, cF, cG, I, cH, o, cI int32
	var cJ, p, cK, cL, q, cM, cN, r, cO, cP, s, cQ, cR, cS, as, cT int32
	var t, cU, cV, u, cW, at, cX, v, cY, cZ, w, c0, c1, c2, bf, au int32
	var c3, c4, c5, c6, av, c7, aw, c8, U, bg, c9, da, db, J, dc, dd int32
	var de, x, df, dg, y, dh, ax, ay, bh, az, bi, bj, P, di, aA, aB int32
	var aC, bk, bl, z, c, d int32
	var dj, dk, dl, bm, dm, dn, bn, bo, do, dp, dq, aD, aE, dr, bp, bq int64
	var ds, dt, br, bs, bt, bu, bv, du, dv, bw, bx int64
	aF = 0
	by = m.G0
	b = by - 224
	m.G0 = b
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bz != 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	bA = *(*int32)(unsafe.Add(a, uint32(aG)+324))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if uint32(bB<<1) < uint32(l5) {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+2368))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+2372))
	bD = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = bC + (bD+-1)&-8 + 8
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+168, aI, Q, f, i, A)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bE == 1 {
		goto s
	}
	ax = aF
	ay = aF
h:
	bh = l1
	az = 0
	bi = ax
	bj = ay
t:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	P = az
e:
	di = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if di == 0 {
		z = P
		goto b
	}
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aC = aB << (uint(aA) % 32)
	bk = aC | aA
	bx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if uint32(l5) <= uint32(aC) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aC<<2))) = base.I32_wrap_i64(bx) + 1
u:
	if uint32(l5) <= uint32(bk) {
		c = aA
		d = aB
		goto a
	}
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(l4+bk<<2))) = base.I32_wrap_i64(int64(uint64(bx)>>32)) + bl
	c = bl
	d = aB
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	m.G0 = b + 224
	return
b:
	c = 0
	d = z
	goto a
v:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if c1 == 1 {
		goto w
	}
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if du^2|dv == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if c2 == 2 {
		goto y
	}
	Fn11704(m, b+168, l1, l2+216, l3)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bf != 2 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = au
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 2 <= uint32(c3) {
		goto A
	}
	Fn12726(m, au)
	a = m.M
	Fn11712(m, b+64, l1, l2, l3, l4, l5)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = c5
	d = c4
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	bv = 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4630))<<(uint(bv)%64) | base.I64_extend_i32_u(b+196)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(int32(4956))<<(uint(bv)%64) | base.I64_extend_i32_u(b+208)
	cZ = m.G0
	w = cZ - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 16778523
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn11145(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	at = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	if uint32(f) < uint32(at) {
		goto c
	}
	if uint32(at+1) < uint32(i) {
		goto c
	}
	cX = m.G0
	v = cX - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 19772560
	cY = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19772680
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn11145(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11706(m, b+92, l1, l2, l3)
	a = m.M
	P = l3
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	bu = 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4630))<<(uint(bu)%64) | base.I64_extend_i32_u(b+92)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(int32(4956))<<(uint(bu)%64) | base.I64_extend_i32_u(b+208)
	cV = m.G0
	u = cV - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 16778523
	cW = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn11145(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	if uint32(e) < uint32(as) {
		goto d
	}
	if uint32(as+1) < uint32(g) {
		goto d
	}
	cT = m.G0
	t = cT - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 19772560
	cU = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19772680
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn11145(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11712(m, b+40, l1, l2, l3, l4, l5)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = cS
	d = cR
	goto a
D:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	bt = 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4630))<<(uint(bt)%64) | base.I64_extend_i32_u(b+208)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(int32(4956))<<(uint(bt)%64) | base.I64_extend_i32_u(b+136)
	cP = m.G0
	s = cP - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 16778523
	cQ = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn11145(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8672(m, 19631636, 43, 19772648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cN = m.G0
	r = cN - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19772560
	cO = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19772632
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn11145(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8594(m, 19779544, 81, 19772664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	bs = 32
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(int32(4630))<<(uint(bs)%64) | base.I64_extend_i32_u(b+196)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_extend_i32_u(int32(4956))<<(uint(bs)%64) | base.I64_extend_i32_u(b+92)
	cL = m.G0
	q = cL - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 16778523
	cM = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn11145(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8672(m, 19631636, 43, 19772696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8672(m, 19631636, 43, 19772648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cJ = m.G0
	p = cJ - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19772560
	cK = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19772632
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8594(m, 19779544, 81, 19772664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	br = 32
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(int32(4630))<<(uint(br)%64) | base.I64_extend_i32_u(b+204)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_extend_i32_u(int32(4956))<<(uint(br)%64) | base.I64_extend_i32_u(b+196)
	cH = m.G0
	o = cH - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 16778523
	cI = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8672(m, 19631636, 43, 19772696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+2368))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+2372))
	b6 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = b5 + (b6+-1)&-8 + 8
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+168, aZ, F, e, g, l)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b7 != 1 {
		z = l3
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2388)))
	if b8&1 == 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	if uint32(e) < uint32(ae) {
		goto d
	}
	if uint32(ae+1) < uint32(g) {
		goto d
	}
	Fn8594(m, 19779544, 81, 19772712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2388)))
	if bS&1 == 0 {
		goto S
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	if uint32(f) < uint32(Z) {
		goto c
	}
	if uint32(Z+1) < uint32(i) {
		goto c
	}
	Fn8594(m, 19779544, 81, 19772712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+324))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if uint32(bH<<1) < uint32(l5) {
		goto T
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if bI == 1 {
		goto Q
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dj^2|dk == 0 {
		goto U
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bJ == 2 {
		goto P
	}
	Fn11704(m, b+168, l1, l2+216, l3)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aK != 2 {
		goto V
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32(bK) < 2 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+92)
	bL = m.G0
	j = bL - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 16779917
	bM = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if bP == -1 {
		goto v
	}
	Fn11712(m, b+80, l1, l2, l3, l4, l5)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = bR
	d = bQ
	goto a
f:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bO == 0 {
		z = l3
		goto b
	}
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Y = X << (uint(W) % 32)
	aL = Y | W
	bm = *(*int64)(unsafe.Add(a, uint32(b)+140))
	if uint32(l5) <= uint32(Y) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l4+Y<<2))) = base.I32_wrap_i64(bm) + 1
X:
	if uint32(l5) <= uint32(aL) {
		c = W
		d = X
		goto a
	}
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(l4+aL<<2))) = base.I32_wrap_i64(int64(uint64(bm)>>32)) + aM
	c = aM
	d = X
	goto a
V:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	bN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	goto f
W:
	Fn12726(m, V)
	a = m.M
	Fn11706(m, b+136, l1, l2, l3)
	a = m.M
	goto f
U:
	Fn11706(m, b+136, l1, l2, l3)
	a = m.M
	goto f
S:
	aa = l1 + 1712
	dm = *(*int64)(unsafe.Add(a, uint32(aa)))
	dn = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if dm^2|dn == 0 {
		goto B
	}
	aN = l2 + 216
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	aQ = 0
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aR = aQ
	aS = i
	ab = aQ
Y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if uint32(B) < uint32(ab) {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = B
	if uint32(f) < uint32(B) {
		goto c
	}
	K = B + 1
	if uint32(K) < uint32(i) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	if bU == 2 {
		goto O
	}
	Fn11702(m, b+168, aa, l2+24, b+136, aR)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aT == 2 {
		goto Z
	}
	if aT != 1 {
		ac = aS
		aV = ab
		goto aa
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = A
	if uint32(f) < uint32(A) {
		goto m
	}
	if uint32(A+1) < uint32(N) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	if aO&1 != 0 {
		goto N
	}
	if bn^2|bo == 0 {
		goto M
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bV == 2 {
		goto L
	}
	Fn11703(m, b+208, l1, aN, b+168)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aU == 2 {
		goto i
	}
	if aU != 1 {
		goto ab
	}
	if B == -1 {
		goto ac
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ac = K
	aV = bW
aa:
	if uint32(A) <= uint32(ac) {
		ax = ac
		ay = L
		goto h
	}
	if B == -1 {
		goto ad
	}
	m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+168, aI, Q, f, K, A)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bX == 0 {
		ax = K
		ay = L
		goto h
	}
	aR = bT
	aS = K
	ab = aV
	goto Y
n:
	if aO&1 != 0 {
		goto K
	}
	if bn^2|bo == 0 {
		goto ae
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if b0 == 2 {
		goto af
	}
	Fn11704(m, b+168, l1, aN, l3)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aX != 2 {
		goto ag
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b1 = m.G0
	E = b1 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ad
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32(b2) < 2 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(E+4)
	Fn8594(m, 16779917, E+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if L&1 != 0 {
		goto i
	}
	goto n
ai:
	bh = aW
	az = 1
	bi = N
	bj = L
	goto t
ad:
	Fn8672(m, 19631636, 43, 19772544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8672(m, 19631636, 43, 19772528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(N) <= uint32(aW) {
		goto ai
	}
	bY = m.G0
	k = bY - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19767312
	bZ = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto aj
ag:
	do = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = do
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	P = l3
	goto e
ae:
	Fn11706(m, b+92, l1, l2, l3)
	a = m.M
	P = l3
	goto e
af:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn11706(m, b+92, l1, l2, l3)
	a = m.M
	P = l3
	goto e
ah:
	Fn12725(m, ad)
	a = m.M
	m.G0 = E + 16
	goto ak
R:
	af = l1 + 1712
	dp = *(*int64)(unsafe.Add(a, uint32(af)))
	dq = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if dp^2|dq == 0 {
		goto C
	}
	ag = b + 116
	ah = l2 + 216
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	a1 = 0
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a2 = a1
	a3 = g
	aj = a1
al:
	C = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if uint32(C) < uint32(aj) {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	if uint32(e) < uint32(C) {
		goto d
	}
	S = C + 1
	if uint32(S) < uint32(g) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	if ca == 2 {
		goto J
	}
	Fn11702(m, b+168, af, l2+24, b+136, a2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a4 == 2 {
		goto am
	}
	if a4 != 1 {
		a6 = a3
		a7 = aj
		goto an
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	if uint32(e) < uint32(l) {
		goto l
	}
	if uint32(l+1) < uint32(D) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	if ai&1 != 0 {
		goto I
	}
	if aD^2|aE == 0 {
		goto H
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cb == 2 {
		goto G
	}
	Fn11703(m, b+208, l1, ah, b+168)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if a5 == 2 {
		goto j
	}
	if a5 != 1 {
		goto ao
	}
	if C == -1 {
		goto ap
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a6 = S
	a7 = cc
an:
	if uint32(l) <= uint32(a6) {
		z = l3
		goto b
	}
	if C == -1 {
		goto aq
	}
	m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+168, aZ, F, e, S, l)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cd != 0 {
		a2 = b9
		a3 = S
		aj = a7
		goto al
	}
	z = l3
	goto b
o:
	ci = *(*int32)(unsafe.Add(a, uint32(aG)+324))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if uint32(cj<<1) < uint32(l5) {
		goto ar
	}
	if ai&1 != 0 {
		goto F
	}
	if aD^2|aE == 0 {
		goto as
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ck == 2 {
		goto at
	}
	Fn11704(m, b+168, l1, ah, l3)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a8 != 2 {
		goto au
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cl = m.G0
	G = cl - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = al
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32(cm) < 2 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(G+4)
	Fn8594(m, 16779917, G+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if ak&1 != 0 {
		goto j
	}
	goto o
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	if uint32(e) < uint32(O) {
		goto k
	}
	if uint32(O+1) < uint32(D) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	Fn11712(m, b+48, l1, l2, b+168, l4, l5)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = ch
	d = cg
	goto a
aq:
	Fn8672(m, 19631636, 43, 19772544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8672(m, 19631636, 43, 19772528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	O = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(D) <= uint32(O) {
		goto aw
	}
	ce = m.G0
	n = ce - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19767312
	cf = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cf)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	goto ax
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if cp == -1 {
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+304))
	cr = *(*int32)(unsafe.Add(a, uint32(bb)+308))
	if cq == cr {
		goto az
	}
ay:
	if ai&1 != 0 {
		goto E
	}
	if aD^2|aE == 0 {
		goto aA
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cs == 2 {
		goto D
	}
	Fn11704(m, b+168, l1, ah, l3)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bc != 2 {
		goto aB
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ct = m.G0
	H = ct - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32(cu) < 2 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(H+4)
	Fn8594(m, 16779917, H+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	co = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if co == 0 {
		z = l3
		goto b
	}
	am = 1
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ao = an << (uint(am) % 32)
	a9 = ao | am
	bp = *(*int64)(unsafe.Add(a, uint32(b)+140))
	if uint32(l5) <= uint32(ao) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l4+ao<<2))) = base.I32_wrap_i64(bp) + 1
aD:
	if uint32(l5) <= uint32(a9) {
		c = am
		d = an
		goto a
	}
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l4+a9<<2))) = base.I32_wrap_i64(int64(uint64(bp)>>32)) + ba
	c = ba
	d = an
	goto a
au:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dr
	cn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a8
	goto g
as:
	Fn11706(m, b+136, l1, l2, l3)
	a = m.M
	goto g
at:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn11706(m, b+136, l1, l2, l3)
	a = m.M
	goto g
av:
	Fn12725(m, al)
	a = m.M
	m.G0 = G + 16
	goto aE
aB:
	if bc == 0 {
		z = l3
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	T = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ar = b + 108
	cC = m.G0
	h = cC - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if uint32(T+1) < uint32(aq) {
		goto aF
	}
	if uint32(T) <= uint32(bd) {
		goto aG
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bd
	bq = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(bq)%64) | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4956))<<(uint(bq)%64) | base.I64_extend_i32_u(h+4)
	Fn8594(m, 16778523, h+16, 19766456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn11712(m, b+8, l1, l2, l3, l4, l5)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = cA
	d = cz
	goto a
az:
	Fn11712(m, b+32, l1, l2, l3, l4, l5)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = cy
	d = cx
	goto a
aH:
	Fn11712(m, b+16, l1, l2, l3, l4, l5)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = cw
	d = cv
	goto a
aC:
	Fn12725(m, ap)
	a = m.M
	m.G0 = H + 16
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	ds = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dt
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cD
	Fn11712(m, b+24, l1, l2, b+168, l4, l5)
	a = m.M
	be = 1
	cE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cE != be {
		goto aJ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = be
	d = cF
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = aq
	m.G0 = h + 32
	goto aI
aJ:
	cG = m.G0
	I = cG - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(I))) = 19775860
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(I)
	Fn8594(m, 16780778, I+8, 19775880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	bw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4630))<<(uint(bw)%64) | base.I64_extend_i32_u(b+208)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(int32(4956))<<(uint(bw)%64) | base.I64_extend_i32_u(b+136)
	dg = m.G0
	y = dg - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 16778523
	dh = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = y + 12
	Fn11145(m, y+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+208)
	de = m.G0
	x = de - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 16779917
	df = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn11145(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11712(m, b+56, l1, l2, l3, l4, l5)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = dd
	d = dc
	goto a
z:
	if bf == 0 {
		z = l3
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	av = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	if uint32(U+1) < uint32(av) {
		goto p
	}
	if uint32(aw) < uint32(U) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	Fn11712(m, b+72, l1, l2, b+168, l4, l5)
	a = m.M
	bg = 1
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c9 == bg {
		da = *(*int32)(unsafe.Add(a, uint32(b)+76))
		c = bg
		d = da
		goto a
	}
	db = m.G0
	J = db - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(J))) = 19775860
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(J)
	Fn8594(m, 16780778, J+8, 19775880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
