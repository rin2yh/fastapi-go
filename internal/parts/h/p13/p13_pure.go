//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p12"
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
	nf = Fn9480(m, ne)
	a = m.M
	Fn5228(m, nf, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	nc = *(*int32)(unsafe.Add(a, _consts[1]))
	nd = Fn9480(m, nc)
	a = m.M
	Fn5228(m, nd, 1, 16849211, 16846863, -1)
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
	m2 = Fn9480(m, m1)
	a = m.M
	Fn5228(m, m2, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	mZ = *(*int32)(unsafe.Add(a, _consts[1]))
	m0 = Fn9480(m, mZ)
	a = m.M
	Fn5228(m, m0, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	mX = *(*int32)(unsafe.Add(a, _consts[1]))
	mY = Fn9480(m, mX)
	a = m.M
	Fn5228(m, mY, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	mV = *(*int32)(unsafe.Add(a, _consts[1]))
	mW = Fn9480(m, mV)
	a = m.M
	Fn5228(m, mW, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	mT = *(*int32)(unsafe.Add(a, _consts[1]))
	mU = Fn9480(m, mT)
	a = m.M
	Fn5228(m, mU, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	mR = *(*int32)(unsafe.Add(a, _consts[1]))
	mS = Fn9480(m, mR)
	a = m.M
	Fn5228(m, mS, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	mP = *(*int32)(unsafe.Add(a, _consts[1]))
	mQ = Fn9480(m, mP)
	a = m.M
	Fn5228(m, mQ, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	mN = *(*int32)(unsafe.Add(a, _consts[1]))
	mO = Fn9480(m, mN)
	a = m.M
	Fn5228(m, mO, 1, 16849211, 16842733, -1)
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
	Fn485(m, l0, 16779905, ep, ep, en)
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
	Fn485(m, l0, 16816814, dQ, dQ, dO)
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
	Fn485(m, l0, 16816814, ed, ed, eb)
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
	mM = Fn9480(m, mL)
	a = m.M
	Fn5228(m, mM, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	mJ = *(*int32)(unsafe.Add(a, _consts[1]))
	mK = Fn9480(m, mJ)
	a = m.M
	Fn5228(m, mK, 1, 16849211, 16842733, -1)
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
	Fn485(m, l0, 16816814, eV, eV, eT)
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
	mB = Fn9480(m, mA)
	a = m.M
	Fn5228(m, mB, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	my = *(*int32)(unsafe.Add(a, _consts[1]))
	mz = Fn9480(m, my)
	a = m.M
	Fn5228(m, mz, 1, 16849211, 16846863, -1)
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
	mr = Fn9480(m, mq)
	a = m.M
	Fn5228(m, mr, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	mo = *(*int32)(unsafe.Add(a, _consts[1]))
	mp = Fn9480(m, mo)
	a = m.M
	Fn5228(m, mp, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	mm = *(*int32)(unsafe.Add(a, _consts[1]))
	mn = Fn9480(m, mm)
	a = m.M
	Fn5228(m, mn, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	mk = *(*int32)(unsafe.Add(a, _consts[1]))
	ml = Fn9480(m, mk)
	a = m.M
	Fn5228(m, ml, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	mi = *(*int32)(unsafe.Add(a, _consts[1]))
	mj = Fn9480(m, mi)
	a = m.M
	Fn5228(m, mj, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	mg = *(*int32)(unsafe.Add(a, _consts[1]))
	mh = Fn9480(m, mg)
	a = m.M
	Fn5228(m, mh, 1, 16849211, 16846863, -1)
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
	Fn485(m, l0, 16816814, fn, fn, fl)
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
	Fn485(m, l0, 16814547, fE, fE, e)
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
	Fn485(m, l0, 17016303, fV, fV, fU)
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
	Fn485(m, l0, 17016370, f2, f2, f0)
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
	Fn485(m, l0, 16779905, gC, gC, gA)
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
	Fn485(m, l0, 16816814, gs, gs, gq)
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
	Fn485(m, l0, 16816814, g8, g8, g6)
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
	Fn5245(m, 16849211, 16842733)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn5245(m, 16849211, 16846863)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn5245(m, 16849211, 16842733)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn5245(m, 16849211, 16846863)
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
	Fn485(m, l0, 16816814, hB, hB, df)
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
	Fn485(m, l0, 16816814, hX, hX, dl)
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
	am = Fn3330(m, 16990233, af+16)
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
	lY = Fn3703(m, lU, am, lV, lW, lX, cg)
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
	Fn2323(m, am)
	a = m.M
ar:
	lZ = *(*int32)(unsafe.Add(a, _consts[2]))
	l2 = Fn4474(m, lZ)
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
	Fn2323(m, am)
	a = m.M
	an = cg
	goto k
do:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(af))) = cf
	l3 = Fn484(m, l0, 16990367, af)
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
	Fn5245(m, 16849211, 16842733)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	Fn5245(m, 16849211, 16846863)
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
func Fn1727(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1750(m, l0, gT, Y, bR, bR+-1)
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
	ia = Fn1228(m, h9)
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
	Fn2582(m, dZ)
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
		gW = Fn1228(m, gV)
		a = m.M
		return -1
	}
	d1 = 0
	aB = Fn2579(m, s<<(uint(base.B2i32(dX != d1))%32)<<2)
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
	h8 = Fn1228(m, h7)
	a = m.M
	return -1
ab:
	ff = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fg = l0 + 12
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if fh == l0+540 {
		goto bH
	}
	Fn2582(m, fh)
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
		hB = Fn1228(m, hA)
		a = m.M
		return -1
	}
	fj = 0
	aL = Fn2579(m, i<<(uint(base.B2i32(ff != fj))%32)<<2)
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
	ax = Fn1750(m, l0, h3, cS, aw, E+-2)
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
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ce, hg, b, aw, hh, hi, hj, hk, cf, cg, hl, hm, aZ, ch, ci, ax int32
	var cj, ck, cl, cm, cn, hn, co, cp, cq, cr, ho, hp, hq, cs, hr, ct int32
	var aa, hs, ht, hu, hv, aH, aI, hw, hx, cu, ay, hy, cv, a0, ap, a1 int32
	var cw, cx, cy, hz, a2, a3, cz, cA, cB, cC, aq, cD, a4, hA, hB, hC int32
	var cE, cF, a5, hD, ak, cG, a6, hE, hF, az, hG, cH, cI, cJ, cK, aJ int32
	var cL, cM, aA, cN, cO, a7, cP, ar, cQ, a8, hH, hI, hJ, cR, cS, cT int32
	var a9, cU, cV, ba, ab, cW, cX, hK, cY, hL, hM, cZ, c0, c, bb, ac int32
	var bc, c1, c2, c3, aB, as, c4, bd, hN, hO, w, c5, c6, be, hP, hQ int32
	var hR, c7, c8, bf, q, c9, da, bg, hS, db, dc, hT, x, dd, de, df int32
	var dg, dh, di, hU, dj, dk, hV, hW, y, hX, hY, dl, bh, hZ, h0, h1 int32
	var dm, dn, bi, ad, do, dp, dq, dr, h2, bj, h3, ds, dt, du, h4, dv int32
	var dw, h5, h6, z, h7, h8, dx, bk, h9, ia, ib, dy, dz, bl, ae, dA int32
	var dB, dC, dD, dE, dF, ic, aC, dG, dH, id, dI, aK, dJ, dK, aL, dL int32
	var bm, bn, dM, dN, A, bo, dO, bp, ie, ig, B, dP, dQ, bq, ih, ii int32
	var ij, dR, dS, br, aD, bs, dT, dU, ik, af, dV, dW, il, dX, dY, im int32
	var C, dZ, d0, d1, d2, d3, d4, in, d5, d6, io, ip, D, iq, ir, d7 int32
	var bt, is, it, iu, d8, d9, bu, E, ea, eb, ec, ed, ee, iv, ef, eg int32
	var iw, aM, eh, bv, ix, iy, ei, bw, iz, iA, F, ej, ek, bx, iB, iC int32
	var iD, el, em, by, r, en, eo, aN, iE, ep, eq, iF, G, er, bz, aO int32
	var aP, bA, es, et, eu, ev, ew, ex, iG, ey, ez, iH, iI, H, iJ, iK int32
	var eA, bB, iL, iM, iN, eB, eC, bC, Y, eD, iO, eE, eF, iP, eG, eH int32
	var eI, eJ, eK, iQ, eL, eM, eN, eO, eP, eQ, eR, bD, iR, eS, iS, aQ int32
	var aR, l, eT, eU, eV, aS, eW, eX, bE, eY, eZ, e0, aT, e1, I, e2 int32
	var e3, bF, iT, iU, J, e4, e5, bG, iV, iW, iX, e6, e7, bH, aE, e8 int32
	var e9, iY, ag, aU, iZ, fa, fb, i0, K, fc, bI, fd, fe, ff, fg, fh int32
	var fi, i1, fj, fk, i2, i3, L, i4, i5, fl, bJ, i6, i7, i8, fm, fn int32
	var bK, s, fo, fp, fq, fr, i9, fs, ft, ja, bL, N, fu, fv, bM, jb int32
	var jc, O, fw, fx, bN, jd, je, jf, fy, fz, bO, aF, fA, fB, jg, ah int32
	var fC, jh, fD, fE, ji, bP, fF, fG, bQ, jj, jk, P, fH, fI, bR, jl int32
	var jm, jn, fJ, fK, bS, aG, fL, fM, jo, ai, fN, fO, jp, fP, fQ, jq int32
	var fR, fS, at, al, Z, bT, bU, fT, fU, fV, fW, fX, aV, au, fY, Q int32
	var fZ, bV, jr, js, R, f0, f1, bW, jt, ju, jv, f2, f3, bX, t, f4 int32
	var f5, f6, f7, jw, f8, f9, jx, S, ga, bY, gb, gc, gd, ge, gf, gg int32
	var jy, gh, gi, jz, jA, T, jB, jC, gj, bZ, jD, jE, jF, gk, gl, b0 int32
	var u, gm, gn, b1, jG, gp, gq, jH, b2, U, gr, gs, b3, jI, jJ, V int32
	var gt, gu, b4, jK, jL, jM, gv, gw, b5, v, gx, gy, gz, jN, gA, gB int32
	var jO, b6, gC, d, i, jP, av, gD, b7, b8, gE, jQ, gF, gG, jR, jS int32
	var gH, gI, jT, b9, gJ, gK, jU, jV, aj, gL, gM, gN, gO, gP, gQ, n int32
	var o, aW, e, f, g, ca, gR, gS, am, an, ao, cb, gT, cc, gU, gV int32
	var gW, gX, p, h, j, k, gY, gZ, cd, g0, g1, aX, g2, g3, g4, g5 int32
	var aY, g6, g7, W, X int32
	var g8, g9, ha, hb, hc, hd, he, hf int64
	_, _, _ = hu, hy, h3
	ce = 0
	hg = m.G0
	b = hg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	aw = 19620436
	hh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(hh+87))))
	if hi&1 == ce {
		W = b
		X = aw
		goto d
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+87))))
	if hk&1 == 0 {
		W = b
		X = aw
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cf {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cf + 1
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cg {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cg + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	hl = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl+87))))
	if hm&1 == 0 {
		goto bd
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aZ {
		ci = aZ
		goto be
	}
	ch = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch
	ci = ch
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	ax = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	switch ax&3 + -1 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
		ak = l2
		cG = ax
		a6 = 0
	}
bh:
	if 8 < uint32(cG&-5) {
		goto S
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if hE != 1 {
		goto S
	}
	p = l0
	h = b
	j = 19674560
	k = 0
e:
	gY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gY {
		goto T
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gZ
	if gZ != 0 {
		goto T
	}
	Fn2323(m, p)
	a = m.M
T:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+76))
	g0 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g0 {
		goto U
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = g1
	if g1 != 0 {
		goto U
	}
	Fn2323(m, cd)
	a = m.M
U:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if aX == 0 {
		goto i
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g2 {
		goto i
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = g3
	if g3 != 0 {
		goto i
	}
	Fn2323(m, aX)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto j
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aY == 0 {
		W = h
		X = j
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g6 {
		W = h
		X = j
		goto d
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g7
	if g7 != 0 {
		W = h
		X = j
		goto d
	}
	Fn2323(m, aY)
	a = m.M
	W = h
	X = j
d:
	m.G0 = W + 80
	return X
V:
	gX = 0
	p = l0
	h = b
	j = gX
	k = gX
	goto e
k:
	c1 = bb + 8
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = 3
	aB = (1 - c2&c3) * int32(uint32(c2)>>(uint(c3)%32))
	if aB != 0 {
		goto bi
	}
	d = 19674576
	i = 0
c:
	if bc == 0 {
		goto W
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if jP&3 == 1 {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gD = 8
	b7 = *(*int32)(unsafe.Add(a, uint32(av+gD)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+gD)))
	if 15 < uint32(b7|b8) {
		goto bj
	}
	gE = 12
	jQ = *(*int32)(unsafe.Add(a, uint32(d+gE)))
	gF = 1
	gG = 3
	jR = *(*int32)(unsafe.Add(a, uint32(av+gE)))
	jS = Fn1835(m, base.I64_extend_i32_s(jQ*(gF-b8&gG))-base.I64_extend_i32_s(jR*(gF-b7&gG)))
	a = m.M
	aj = jS
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	if aj != 0 {
		goto bk
	}
	e = d
	f = i
	g = 0
a:
	ca = 0
	gR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gR {
		am = ca
		an = f
		ao = g
		goto g
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gS
	if gS != 0 {
		am = ca
		an = f
		ao = g
		goto g
	}
	Fn2323(m, e)
	a = m.M
	am = ca
	an = f
	ao = g
g:
	if an < 1 {
		p = c
		h = b
		j = am
		k = ao
		goto e
	}
	cb = b
	gT = an
bl:
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	gU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gU {
		goto X
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gV
	if gV != 0 {
		goto X
	}
	Fn2323(m, cc)
	a = m.M
X:
	gW = gT + -1
	if gW != 0 {
		cb = cb + 4
		gT = gW
		goto bl
	}
	p = c
	h = b
	j = am
	k = ao
	goto e
bg:
	if 15 < uint32(ax) {
		goto bm
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if 4294966265 < uint32(ct+-6) {
		goto bn
	}
bm:
	aa = int32(uint32(ax) >> 3)
	if aa < 536870909 {
		goto bo
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ht, 16845704)
	a = m.M
	ap = hs
Y:
	if ap != 0 {
		goto bp
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	p = l0
	h = b
	j = a1
	k = a1
	goto e
bf:
	cs = 0
	hr = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, hr, 16984340)
	a = m.M
	p = l0
	h = b
	j = cs
	k = cs
	goto e
bd:
	if l2 == 19619644 {
		goto bq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck
	if ck != 0 {
		goto Z
	}
	Fn2323(m, l0)
	a = m.M
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cl {
		W = b
		X = aw
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = cm
	if cm != 0 {
		W = b
		X = aw
		goto d
	}
	Fn2323(m, l1)
	a = m.M
	W = b
	X = aw
	goto d
bq:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	hn = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if hn&3 != 2 {
		c = l0
		bb = l1
		ac = cn
		bc = 0
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cp
	if cp != 0 {
		goto aa
	}
	Fn2323(m, l0)
	a = m.M
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = cr
	if cr != 0 {
		goto ab
	}
	Fn2323(m, l1)
	a = m.M
ab:
	ho = *(*int32)(unsafe.Add(a, _consts[6]))
	hp = *(*int32)(unsafe.Add(a, uint32(ho+20)))
	hq = m.T0[hp].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 19619644)
	a = m.M
	W = b
	X = hq
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	if 1073741823 < a3 {
		goto ad
	}
	cA = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cA
	if cA != 0 {
		goto ad
	}
	Fn2323(m, l2)
	a = m.M
ad:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = b + 72
	aq = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = aq + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(cD)))
	hA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if hA != 1 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = 2 - a4&3 | a4&-8
bs:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 != 0 {
		goto bt
	}
	p = l0
	h = b
	j = 0
	k = cB
	goto e
bn:
	a2 = 19665168 - ct<<4 + 9392
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	if a2 == 0 {
		goto V
	}
	a3 = ci
	cz = a2
	goto ac
bp:
	cw = 2
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = ax&-8 | cw
	cx = aa << (uint(cw) % 32)
	if cx == 0 {
		goto bu
	}
	cy = 12
	base.MemoryCopy(m, ap+cy, l2+cy, cx)
bu:
	hz = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = hz
	cz = ap
	goto ac
bo:
	hu = base.B2i32(1 < uint32(aa))
	if 1 < uint32(aa) {
		goto ae
	}
	hv = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8])))
	if aI == hv {
		goto ae
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8]))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9]))) = hx + -1
	Fn2386(m, aI)
	a = m.M
	a0 = aI
bv:
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = aa<<3 | base.B2i32(aa == 0)
	ap = a0
	goto Y
ae:
	if 1 < uint32(aa) {
		goto bw
	}
	cu = 1
bx:
	ay = Fn2589(m, cu<<2+12)
	a = m.M
	if ay == 0 {
		hy = Fn4493(m)
		a = m.M
		ap = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 19610276
	cv = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < cv {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = cv + 1
by:
	Fn2386(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = 1
	a0 = ay
	goto bv
bw:
	cu = aa
	goto bx
br:
	hB = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	hC = Fn1835(m, 0-base.I64_extend_i32_s((1-a4&3)*hB))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC))) = hC
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cF
	if cF != 0 {
		goto af
	}
	Fn2323(m, aq)
	a = m.M
af:
	goto bs
bt:
	hD = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	ak = a5
	cG = hD
	a6 = 1
	goto bh
S:
	hF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if hF&3 == 2 {
		goto bz
	}
	ba = l1
	ab = l0
bA:
	cW = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if cW&3 == 2 {
		goto ag
	}
	cX = 3
	hK = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if uint32(int32(uint32(hK)>>(uint(cX)%32))) < uint32(int32(uint32(cW)>>(uint(cX)%32))) {
		goto ag
	}
	c = ab
	bb = ba
	ac = ak
	bc = a6
	goto k
bz:
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(az) {
		goto bB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	cH = az & 3
	cI = hG * (1 - cH)
	if uint32(cI+-1025) < 4294966266 {
		cJ = cH
		goto ah
	}
	aA = cI<<4 + 19674560
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	if aA == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = cO
	if cO != 0 {
		goto aj
	}
	Fn2323(m, l1)
	a = m.M
aj:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	cP = b + 76
	ar = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = ar + 8
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	hH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if hH != 1 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 2 - a8&3 | a8&-8
bD:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cT != 0 {
		goto bE
	}
	p = l0
	h = b
	j = 0
	k = a7
	goto e
ah:
	cK = int32(uint32(az) >> 3)
	aJ = Fn1781(m, cK)
	a = m.M
	if aJ != 0 {
		goto bF
	}
	aA = 0
	goto ai
bB:
	cJ = az & 3
	goto ah
bF:
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = cJ | az&-8
	cL = cK << 2
	if cL == 0 {
		goto bG
	}
	cM = 12
	base.MemoryCopy(m, aJ+cM, l1+cM, cL)
bG:
	aA = aJ
	goto ai
bC:
	hI = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	hJ = Fn1835(m, 0-base.I64_extend_i32_s((1-a8&3)*hI))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP))) = hJ
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS
	if cS != 0 {
		goto ak
	}
	Fn2323(m, ar)
	a = m.M
ak:
	goto bD
bE:
	a9 = Fn1895(m, l0, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	if a9 == 0 {
		p = l0
		h = b
		j = 0
		k = a7
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cU {
		goto al
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV
	if cV != 0 {
		goto al
	}
	Fn2323(m, l0)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ba = cT
	ab = a9
	goto bA
ag:
	cY = 0
	hL = Fn1851(m, ab, ak, b+68)
	a = m.M
	if !(cY <= hL) {
		p = ab
		h = b
		j = 0
		k = cY
		goto e
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c0
	if c0 != 0 {
		goto am
	}
	Fn2323(m, ab)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c = hM
	bb = ba
	ac = ak
	bc = a6
	goto k
b:
	aW = 0
	if n == aW {
		am = aW
		an = o
		ao = aW
		goto g
	}
	e = n
	f = o
	g = aW
	goto a
an:
	n = gQ
	o = 0
	goto b
ao:
	e = gO
	f = gP
	g = 0
	goto a
bi:
	as = *(*int32)(unsafe.Add(a, uint32(c1+aB<<2)))
	if 1 < aB {
		goto ap
	}
	if 3 < uint32(as) {
		goto ap
	}
	if uint32(as) < 2 {
		goto bH
	}
	c4 = c + 8
	bd = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 15 < uint32(bd|bd) {
		goto bI
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g8 = base.I64_extend_i32_s(hN * (1 - bd&3))
	hO = Fn1835(m, g8*g8)
	a = m.M
	q = hO
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	if q != 0 {
		goto bJ
	}
	dA = 19674576
bK:
	dB = 0
	e = dA
	f = dB
	g = dB
	goto a
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < aB {
		goto bL
	}
	if 1073741823 < aK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
bM:
	dJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < dJ {
		goto ar
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, _consts[11])) = dK
	if dK != 0 {
		goto ar
	}
	Fn2323(m, 19674576)
	a = m.M
ar:
	aL = 2
bN:
	if uint32(aL) <= uint32(as) {
		aL = aL << 1
		goto bN
	}
	dL = 2
	bm = c
	bn = int32(uint32(aL) >> (uint(dL) % 32))
	dM = base.B2i32(aB != dL)
	dN = as
bO:
	if bn == 0 {
		bv = bm
		goto as
	}
	A = bm
	bo = bn
bP:
	dO = A + 8
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 15 < uint32(bp|bp) {
		goto bQ
	}
	ie = *(*int32)(unsafe.Add(a, uint32(A+12)))
	g9 = base.I64_extend_i32_s(ie * (1 - bp&3))
	ig = Fn1835(m, g9*g9)
	a = m.M
	aD = ig
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	bs = 0
	if aD == bs {
		n = A
		o = bs
		goto b
	}
	if A == 0 {
		af = aD
		goto bR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dU
	if dU != 0 {
		goto au
	}
	Fn2323(m, A)
	a = m.M
au:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+68))
	af = ik
bR:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dW == dV {
		C = af
		goto av
	}
	il = Fn1851(m, af, dW, b+68)
	a = m.M
	if 0 <= il {
		goto bS
	}
	gQ = af
	goto an
aw:
	if aC == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dH
	if dH != 0 {
		goto l
	}
	Fn2323(m, aC)
	a = m.M
l:
	id = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	d = id
	i = dI
	goto c
bT:
	dC = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < dC {
		goto ax
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, _consts[11])) = dD
	if dD != 0 {
		goto ax
	}
	Fn2323(m, 19674576)
	a = m.M
ax:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dE
	if ac != 0 {
		goto bU
	}
	d = ae
	i = dE
	goto c
bH:
	bj = 19674576
	if as == 1 {
		goto bV
	}
	d = bj
	i = 0
	goto c
bI:
	w = Fn1909(m, c, c)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if (c5^c5)&3 == 0 {
		bf = w
		goto m
	}
	if w == 0 {
		bf = w
		goto m
	}
	c6 = w + 8
	be = *(*int32)(unsafe.Add(a, uint32(c6)))
	hP = *(*int32)(unsafe.Add(a, uint32(w)))
	if hP != 1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = 2 - be&3 | be&-8
	q = w
	goto aq
m:
	q = bf
	goto aq
bW:
	hQ = *(*int32)(unsafe.Add(a, uint32(w+12)))
	hR = Fn1835(m, 0-base.I64_extend_i32_s(hQ*(1-be&3)))
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		goto ay
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		goto ay
	}
	Fn2323(m, w)
	a = m.M
ay:
	bf = hR
	goto m
bJ:
	c9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < c9 {
		goto az
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, _consts[11])) = da
	if da != 0 {
		goto az
	}
	Fn2323(m, 19674576)
	a = m.M
az:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	if ac == bg {
		x = q
		goto aA
	}
	hS = Fn1851(m, q, ac, b+68)
	a = m.M
	if 0 <= hS {
		goto bX
	}
	e = q
	f = bg
	g = 0
	goto a
aA:
	if as == 3 {
		goto bY
	}
	d = x
	i = 0
	goto c
bX:
	if q == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dc
	if dc != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
n:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	x = hT
	goto aA
bY:
	dd = 8
	de = c + dd
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = x + dd
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 15 < uint32(df|dh) {
		goto bZ
	}
	di = 12
	hU = *(*int32)(unsafe.Add(a, uint32(c+di)))
	dj = 1
	dk = 3
	hV = *(*int32)(unsafe.Add(a, uint32(x+di)))
	hW = Fn1835(m, base.I64_extend_i32_s(hU*(dj-df&dk))*base.I64_extend_i32_s(hV*(dj-dh&dk)))
	a = m.M
	ad = hW
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	if ad == 0 {
		gQ = x
		goto an
	}
	if x == 0 {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < do {
		goto o
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dp
	if dp != 0 {
		goto o
	}
	Fn2323(m, x)
	a = m.M
o:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	if ac != 0 {
		goto b0
	}
	d = ad
	i = dq
	goto c
bZ:
	y = Fn1909(m, x, c)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(de)))
	hY = *(*int32)(unsafe.Add(a, uint32(dg)))
	if (hX^hY)&3 == 0 {
		bi = y
		goto p
	}
	if y == 0 {
		bi = y
		goto p
	}
	dl = y + 8
	bh = *(*int32)(unsafe.Add(a, uint32(dl)))
	hZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if hZ != 1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = 2 - bh&3 | bh&-8
	ad = y
	goto aB
p:
	ad = bi
	goto aB
b1:
	h0 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	h1 = Fn1835(m, 0-base.I64_extend_i32_s(h0*(1-bh&3)))
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto aC
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto aC
	}
	Fn2323(m, y)
	a = m.M
aC:
	bi = h1
	goto p
b0:
	dr = 0
	h2 = Fn1851(m, ad, ac, b+68)
	a = m.M
	if dr <= h2 {
		aC = ad
		goto aw
	}
	gO = ad
	gP = dr
	goto ao
bV:
	h3 = 19674584
	ds = *(*int32)(unsafe.Add(a, _consts[12]))
	dt = c + 8
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 15 < uint32(ds|du) {
		goto b2
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[13]))
	dv = 1
	dw = 3
	h5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h6 = Fn1835(m, base.I64_extend_i32_s(h4*(dv-ds&dw))*base.I64_extend_i32_s(h5*(dv-du&dw)))
	a = m.M
	ae = h6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	if ae != 0 {
		goto bT
	}
	dA = bj
	goto bK
b2:
	z = Fn1909(m, c, bj)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, _consts[12]))
	h8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if (h7^h8)&3 == 0 {
		bl = z
		goto q
	}
	if z == 0 {
		bl = z
		goto q
	}
	dx = z + 8
	bk = *(*int32)(unsafe.Add(a, uint32(dx)))
	h9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if h9 != 1 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = 2 - bk&3 | bk&-8
	ae = z
	goto aD
q:
	ae = bl
	goto aD
b3:
	ia = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ib = Fn1835(m, 0-base.I64_extend_i32_s(ia*(1-bk&3)))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dy {
		goto aE
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dz
	if dz != 0 {
		goto aE
	}
	Fn2323(m, z)
	a = m.M
aE:
	bl = ib
	goto q
bU:
	dF = 0
	ic = Fn1851(m, ae, ac, b+68)
	a = m.M
	if ic < dF {
		gO = ae
		gP = dF
		goto ao
	}
	aC = ae
	goto aw
bL:
	if 1073741823 < aK {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ei = c + 8
	bw = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 15 < uint32(bw|bw) {
		goto b5
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ha = base.I64_extend_i32_s(iz * (1 - bw&3))
	iA = Fn1835(m, ha*ha)
	a = m.M
	r = iA
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	en = 1
	if r != 0 {
		goto b6
	}
	e = 19674576
	f = en
	g = 0
	goto a
as:
	if dM&1 == 0 {
		goto b7
	}
	d = bv
	i = 0
	goto c
b8:
	bv = aM
	goto as
bQ:
	B = Fn1909(m, A, A)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if (dP^dP)&3 == 0 {
		br = B
		goto r
	}
	if B == 0 {
		br = B
		goto r
	}
	dQ = B + 8
	bq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ih = *(*int32)(unsafe.Add(a, uint32(B)))
	if ih != 1 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 2 - bq&3 | bq&-8
	aD = B
	goto at
r:
	aD = br
	goto at
b9:
	ii = *(*int32)(unsafe.Add(a, uint32(B+12)))
	ij = Fn1835(m, 0-base.I64_extend_i32_s(ii*(1-bq&3)))
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dR {
		goto aG
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dS
	if dS != 0 {
		goto aG
	}
	Fn2323(m, B)
	a = m.M
aG:
	br = ij
	goto r
av:
	if bo&dN != 0 {
		goto ca
	}
	aM = C
aH:
	eh = int32(uint32(bo) >> 1)
	if eh != 0 {
		A = aM
		bo = eh
		goto bP
	}
	goto b8
bS:
	if af == 0 {
		goto s
	}
	dX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dX {
		goto s
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dY
	if dY != 0 {
		goto s
	}
	Fn2323(m, af)
	a = m.M
s:
	im = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	C = im
	goto av
ca:
	dZ = 8
	d0 = c + dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = C + dZ
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 15 < uint32(d1|d3) {
		goto cb
	}
	d4 = 12
	in = *(*int32)(unsafe.Add(a, uint32(c+d4)))
	d5 = 1
	d6 = 3
	io = *(*int32)(unsafe.Add(a, uint32(C+d4)))
	ip = Fn1835(m, base.I64_extend_i32_s(in*(d5-d1&d6))*base.I64_extend_i32_s(io*(d5-d3&d6)))
	a = m.M
	E = ip
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	if E != 0 {
		goto cc
	}
	n = C
	o = bs
	goto b
cb:
	D = Fn1909(m, C, c)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(d0)))
	ir = *(*int32)(unsafe.Add(a, uint32(d2)))
	if (iq^ir)&3 == 0 {
		bu = D
		goto t
	}
	if D == 0 {
		bu = D
		goto t
	}
	d7 = D + 8
	bt = *(*int32)(unsafe.Add(a, uint32(d7)))
	is = *(*int32)(unsafe.Add(a, uint32(D)))
	if is != 1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2 - bt&3 | bt&-8
	E = D
	goto aI
t:
	E = bu
	goto aI
cd:
	it = *(*int32)(unsafe.Add(a, uint32(D+12)))
	iu = Fn1835(m, 0-base.I64_extend_i32_s(it*(1-bt&3)))
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d8 {
		goto aJ
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d9
	if d9 != 0 {
		goto aJ
	}
	Fn2323(m, D)
	a = m.M
aJ:
	bu = iu
	goto t
cc:
	if C == 0 {
		goto u
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ea {
		goto u
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eb
	if eb != 0 {
		goto u
	}
	Fn2323(m, C)
	a = m.M
u:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ed == ec {
		aM = E
		goto aH
	}
	ee = 0
	iv = Fn1851(m, E, ed, b+68)
	a = m.M
	if !(ee <= iv) {
		e = E
		f = ee
		g = 0
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto aK
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto aK
	}
	Fn2323(m, E)
	a = m.M
aK:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aM = iw
	goto aH
b7:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iy = *(*int32)(unsafe.Add(a, uint32(ix+12)))
	bm = bv
	bn = 536870912
	dM = 1
	dN = iy
	goto bO
b5:
	F = Fn1909(m, c, c)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if (ej^ej)&3 == 0 {
		by = F
		goto v
	}
	if F == 0 {
		by = F
		goto v
	}
	ek = F + 8
	bx = *(*int32)(unsafe.Add(a, uint32(ek)))
	iB = *(*int32)(unsafe.Add(a, uint32(F)))
	if iB != 1 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = 2 - bx&3 | bx&-8
	r = F
	goto aF
v:
	r = by
	goto aF
ce:
	iC = *(*int32)(unsafe.Add(a, uint32(F+12)))
	iD = Fn1835(m, 0-base.I64_extend_i32_s(iC*(1-bx&3)))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto aL
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		goto aL
	}
	Fn2323(m, F)
	a = m.M
aL:
	by = iD
	goto v
b6:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eo
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == eo {
		G = r
		goto aM
	}
	iE = Fn1851(m, r, aN, b+68)
	a = m.M
	if 0 <= iE {
		goto cf
	}
	e = 19674576
	f = en
	g = r
	goto a
aM:
	er = 19674576
	bz = b
	aO = 1
cg:
	aP = bz + 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	es = 8
	et = G + es
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = bA + es
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 15 < uint32(eu|ew) {
		goto ch
	}
	ex = 12
	iG = *(*int32)(unsafe.Add(a, uint32(G+ex)))
	ey = 1
	ez = 3
	iH = *(*int32)(unsafe.Add(a, uint32(bA+ex)))
	iI = Fn1835(m, base.I64_extend_i32_s(iG*(ey-eu&ez))*base.I64_extend_i32_s(iH*(ey-ew&ez)))
	a = m.M
	Y = iI
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if Y == 0 {
		e = er
		f = aO
		g = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = Y
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	if aN == eD {
		goto ci
	}
	iO = Fn1851(m, Y, aN, b+68)
	a = m.M
	if iO < 0 {
		e = er
		f = aO
		g = G
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eE {
		goto aO
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eF
	if eF != 0 {
		goto aO
	}
	Fn2323(m, Y)
	a = m.M
aO:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aP))) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
ci:
	eG = aO + 1
	if eG != 16 {
		bz = aP
		aO = eG
		goto cg
	}
	if G == 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eH {
		goto w
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eI
	if eI != 0 {
		goto w
	}
	Fn2323(m, G)
	a = m.M
w:
	eJ = 16
	eK = 1
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eL = *(*int32)(unsafe.Add(a, uint32(iQ+8)))
	eM = 3
	eN = (eK - eL&eM) * int32(uint32(eL)>>(uint(eM)%32))
	if eK <= eN {
		goto cj
	}
	d = 19674576
	i = eJ
	goto c
cf:
	if r == 0 {
		goto x
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto x
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eq
	if eq != 0 {
		goto x
	}
	Fn2323(m, r)
	a = m.M
x:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	G = iF
	goto aM
ch:
	H = Fn1909(m, bA, G)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(et)))
	iK = *(*int32)(unsafe.Add(a, uint32(ev)))
	if (iJ^iK)&3 == 0 {
		bC = H
		goto y
	}
	if H == 0 {
		bC = H
		goto y
	}
	eA = H + 8
	bB = *(*int32)(unsafe.Add(a, uint32(eA)))
	iL = *(*int32)(unsafe.Add(a, uint32(H)))
	if iL != 1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = 2 - bB&3 | bB&-8
	Y = H
	goto aN
y:
	Y = bC
	goto aN
ck:
	iM = *(*int32)(unsafe.Add(a, uint32(H+12)))
	iN = Fn1835(m, 0-base.I64_extend_i32_s(iM*(1-bB&3)))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eB {
		goto aP
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eC
	if eC != 0 {
		goto aP
	}
	Fn2323(m, H)
	a = m.M
aP:
	bC = iN
	goto y
cj:
	eO = 0
	eP = eO
	eQ = 19674576
	eR = eO
	bD = eN
cl:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eS = bD + -1
	iS = *(*int32)(unsafe.Add(a, uint32(iR+eS<<2+12)))
	aQ = 29
	aR = eP
	l = eQ
	eT = eR
cm:
	eU = 1
	eV = int32(uint32(iS)>>(uint(aQ)%32)) & eU
	aS = eV | eT<<(uint(eU)%32)
	if aS == 0 {
		goto cn
	}
	eW = aR + 1
	if eW != 5 {
		at = eW
		al = l
		Z = aS
		goto h
	}
	if eV != 0 {
		aT = 0
		e1 = aS
		goto co
	}
	eX = 0
	bE = aS
cp:
	eY = 1
	eZ = bE >> (uint(eY) % 32)
	e0 = eX + eY
	if bE&2 == 0 {
		eX = e0
		bE = eZ
		goto cp
	}
	aT = e0
	e1 = eZ
co:
	I = l
	e2 = 5
cq:
	e3 = I + 8
	bF = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 15 < uint32(bF|bF) {
		goto cr
	}
	iT = *(*int32)(unsafe.Add(a, uint32(I+12)))
	hb = base.I64_extend_i32_s(iT * (1 - bF&3))
	iU = Fn1835(m, hb*hb)
	a = m.M
	aE = iU
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	if aE == 0 {
		bT = I
		goto z
	}
	if I == 0 {
		ag = aE
		goto cs
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e8 {
		goto aR
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e9
	if e9 != 0 {
		goto aR
	}
	Fn2323(m, I)
	a = m.M
aR:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ag = iY
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU != 0 {
		goto ct
	}
	K = ag
cu:
	fc = e2 + -1
	if aT != fc {
		I = K
		e2 = fc
		goto cq
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+e1<<1&-4)))
	fd = 8
	fe = bI + fd
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = K + fd
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 15 < uint32(ff|fh) {
		goto cv
	}
	fi = 12
	i1 = *(*int32)(unsafe.Add(a, uint32(bI+fi)))
	fj = 1
	fk = 3
	i2 = *(*int32)(unsafe.Add(a, uint32(K+fi)))
	i3 = Fn1835(m, base.I64_extend_i32_s(i1*(fj-ff&fk))*base.I64_extend_i32_s(i2*(fj-fh&fk)))
	a = m.M
	s = i3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s == 0 {
		bT = K
		goto z
	}
	if K == 0 {
		goto A
	}
	fo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fo {
		goto A
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fp
	if fp != 0 {
		goto A
	}
	Fn2323(m, K)
	a = m.M
A:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fq
	if aU == fq {
		bL = s
		goto aT
	}
	fr = 0
	i9 = Fn1851(m, s, aU, b+68)
	a = m.M
	if fr <= i9 {
		goto cw
	}
	e = s
	f = 16
	g = fr
	goto a
cx:
	if Z != 0 {
		goto cy
	}
	d = al
	i = eJ
	goto c
cz:
	if 2 <= bD {
		eP = at
		eQ = al
		eR = Z
		bD = eS
		goto cl
	}
	goto cx
z:
	n = bT
	o = 16
	goto b
h:
	if aQ == 0 {
		goto cz
	}
	aQ = aQ + -1
	aR = at
	l = al
	eT = Z
	goto cm
aU:
	at = 0
	al = fS
	Z = 0
	goto h
cn:
	fG = l + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 15 < uint32(bQ|bQ) {
		goto cA
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	hd = base.I64_extend_i32_s(jj * (1 - bQ&3))
	jk = Fn1835(m, hd*hd)
	a = m.M
	aG = jk
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if aG == 0 {
		bT = l
		goto z
	}
	if l == 0 {
		ai = aG
		goto cB
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fL {
		goto aW
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fM
	if fM != 0 {
		goto aW
	}
	Fn2323(m, l)
	a = m.M
aW:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = jo
cB:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fO != 0 {
		goto cC
	}
	at = aR
	al = ai
	Z = fN
	goto h
cr:
	J = Fn1909(m, I, I)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if (e4^e4)&3 == 0 {
		bH = J
		goto B
	}
	if J == 0 {
		bH = J
		goto B
	}
	e5 = J + 8
	bG = *(*int32)(unsafe.Add(a, uint32(e5)))
	iV = *(*int32)(unsafe.Add(a, uint32(J)))
	if iV != 1 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = 2 - bG&3 | bG&-8
	aE = J
	goto aQ
B:
	aE = bH
	goto aQ
cD:
	iW = *(*int32)(unsafe.Add(a, uint32(J+12)))
	iX = Fn1835(m, 0-base.I64_extend_i32_s(iW*(1-bG&3)))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e6 {
		goto aX
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e7
	if e7 != 0 {
		goto aX
	}
	Fn2323(m, J)
	a = m.M
aX:
	bH = iX
	goto B
ct:
	iZ = Fn1851(m, ag, aU, b+68)
	a = m.M
	if !(0 <= iZ) {
		n = ag
		o = 16
		goto b
	}
	if ag == 0 {
		goto C
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fa {
		goto C
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fb
	if fb != 0 {
		goto C
	}
	Fn2323(m, ag)
	a = m.M
C:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	K = i0
	goto cu
cv:
	L = Fn1909(m, K, bI)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	i5 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if (i4^i5)&3 == 0 {
		bK = L
		goto D
	}
	if L == 0 {
		bK = L
		goto D
	}
	fl = L + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(fl)))
	i6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if i6 != 1 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = 2 - bJ&3 | bJ&-8
	s = L
	goto aS
D:
	s = bK
	goto aS
cE:
	i7 = *(*int32)(unsafe.Add(a, uint32(L+12)))
	i8 = Fn1835(m, 0-base.I64_extend_i32_s(i7*(1-bJ&3)))
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fm {
		goto aY
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fn
	if fn != 0 {
		goto aY
	}
	Fn2323(m, L)
	a = m.M
aY:
	bK = i8
	goto D
aT:
	if aT < 1 {
		fS = bL
		goto aU
	}
	N = bL
	fu = aT + 1
cF:
	fv = N + 8
	bM = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 15 < uint32(bM|bM) {
		goto cG
	}
	jb = *(*int32)(unsafe.Add(a, uint32(N+12)))
	hc = base.I64_extend_i32_s(jb * (1 - bM&3))
	jc = Fn1835(m, hc*hc)
	a = m.M
	aF = jc
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	if aF != 0 {
		goto cH
	}
	n = N
	o = 16
	goto b
cw:
	if s == 0 {
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fs {
		goto E
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ft
	if ft != 0 {
		goto E
	}
	Fn2323(m, s)
	a = m.M
E:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bL = ja
	goto aT
cG:
	O = Fn1909(m, N, N)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if (fw^fw)&3 == 0 {
		bO = O
		goto F
	}
	if O == 0 {
		bO = O
		goto F
	}
	fx = O + 8
	bN = *(*int32)(unsafe.Add(a, uint32(fx)))
	jd = *(*int32)(unsafe.Add(a, uint32(O)))
	if jd != 1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = 2 - bN&3 | bN&-8
	aF = O
	goto aZ
F:
	aF = bO
	goto aZ
cI:
	je = *(*int32)(unsafe.Add(a, uint32(O+12)))
	jf = Fn1835(m, 0-base.I64_extend_i32_s(je*(1-bN&3)))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fy {
		goto a0
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fz
	if fz != 0 {
		goto a0
	}
	Fn2323(m, O)
	a = m.M
a0:
	bO = jf
	goto F
cH:
	if N == 0 {
		ah = aF
		goto cJ
	}
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fA {
		goto a1
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fB
	if fB != 0 {
		goto a1
	}
	Fn2323(m, N)
	a = m.M
a1:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ah = jg
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fC != 0 {
		goto cK
	}
	bP = ah
cL:
	fF = fu + -1
	if uint32(fF) <= 1 {
		fS = bP
		goto aU
	}
	N = bP
	fu = fF
	goto cF
cK:
	jh = Fn1851(m, ah, fC, b+68)
	a = m.M
	if !(0 <= jh) {
		n = ah
		o = 16
		goto b
	}
	if ah == 0 {
		goto G
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fD {
		goto G
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fE
	if fE != 0 {
		goto G
	}
	Fn2323(m, ah)
	a = m.M
G:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bP = ji
	goto cL
cA:
	P = Fn1909(m, l, l)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if (fH^fH)&3 == 0 {
		bS = P
		goto H
	}
	if P == 0 {
		bS = P
		goto H
	}
	fI = P + 8
	bR = *(*int32)(unsafe.Add(a, uint32(fI)))
	jl = *(*int32)(unsafe.Add(a, uint32(P)))
	if jl != 1 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = 2 - bR&3 | bR&-8
	aG = P
	goto aV
H:
	aG = bS
	goto aV
cM:
	jm = *(*int32)(unsafe.Add(a, uint32(P+12)))
	jn = Fn1835(m, 0-base.I64_extend_i32_s(jm*(1-bR&3)))
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fJ {
		goto a2
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fK
	if fK != 0 {
		goto a2
	}
	Fn2323(m, P)
	a = m.M
a2:
	bS = jn
	goto H
cC:
	jp = Fn1851(m, ai, fO, b+68)
	a = m.M
	if !(0 <= jp) {
		n = ai
		o = 16
		goto b
	}
	if ai == 0 {
		goto I
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fP {
		goto I
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fQ
	if fQ != 0 {
		goto I
	}
	Fn2323(m, ai)
	a = m.M
I:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fR
	at = aR
	al = jq
	Z = fR
	goto h
cy:
	if Z&1 == 0 {
		goto cN
	}
	fX = Z
	aV = 0
cO:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fY = at
	Q = al
cP:
	fZ = Q + 8
	bV = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 15 < uint32(bV|bV) {
		goto cQ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	he = base.I64_extend_i32_s(jr * (1 - bV&3))
	js = Fn1835(m, he*he)
	a = m.M
	t = js
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	f4 = 16
	if t != 0 {
		goto cR
	}
	n = Q
	o = f4
	goto b
cN:
	bU = Z
	fT = 0
cS:
	fU = 1
	fV = bU >> (uint(fU) % 32)
	fW = fT + fU
	if bU&2 == 0 {
		bU = fV
		fT = fW
		goto cS
	}
	fX = fV
	aV = fW
	goto cO
cT:
	bY = *(*int32)(unsafe.Add(a, uint32(b+fX<<1&-4)))
	gb = 8
	gc = bY + gb
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = S + gb
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 15 < uint32(gd|gf) {
		goto cU
	}
	gg = 12
	jy = *(*int32)(unsafe.Add(a, uint32(bY+gg)))
	gh = 1
	gi = 3
	jz = *(*int32)(unsafe.Add(a, uint32(S+gg)))
	jA = Fn1835(m, base.I64_extend_i32_s(jy*(gh-gd&gi))*base.I64_extend_i32_s(jz*(gh-gf&gi)))
	a = m.M
	u = jA
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	if u != 0 {
		goto cV
	}
	n = S
	o = f4
	goto b
cQ:
	R = Fn1909(m, Q, Q)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if (f0^f0)&3 == 0 {
		bX = R
		goto J
	}
	if R == 0 {
		bX = R
		goto J
	}
	f1 = R + 8
	bW = *(*int32)(unsafe.Add(a, uint32(f1)))
	jt = *(*int32)(unsafe.Add(a, uint32(R)))
	if jt != 1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = 2 - bW&3 | bW&-8
	t = R
	goto a3
J:
	t = bX
	goto a3
cW:
	ju = *(*int32)(unsafe.Add(a, uint32(R+12)))
	jv = Fn1835(m, 0-base.I64_extend_i32_s(ju*(1-bW&3)))
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f3
	if f3 != 0 {
		goto a5
	}
	Fn2323(m, R)
	a = m.M
a5:
	bX = jv
	goto J
cR:
	if Q == 0 {
		goto K
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f5 {
		goto K
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f6
	if f6 != 0 {
		goto K
	}
	Fn2323(m, Q)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if au != 0 {
		goto cX
	}
	S = t
cY:
	ga = fY + -1
	if aV != ga {
		fY = ga
		Q = S
		goto cP
	}
	goto cT
cX:
	f7 = 0
	jw = Fn1851(m, t, au, b+68)
	a = m.M
	if !(f7 <= jw) {
		e = t
		f = 16
		g = f7
		goto a
	}
	if t == 0 {
		goto L
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f8 {
		goto L
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f9
	if f9 != 0 {
		goto L
	}
	Fn2323(m, t)
	a = m.M
L:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	S = jx
	goto cY
cU:
	T = Fn1909(m, S, bY)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(gc)))
	jC = *(*int32)(unsafe.Add(a, uint32(ge)))
	if (jB^jC)&3 == 0 {
		b0 = T
		goto M
	}
	if T == 0 {
		b0 = T
		goto M
	}
	gj = T + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(gj)))
	jD = *(*int32)(unsafe.Add(a, uint32(T)))
	if jD != 1 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = 2 - bZ&3 | bZ&-8
	u = T
	goto a4
M:
	u = b0
	goto a4
cZ:
	jE = *(*int32)(unsafe.Add(a, uint32(T+12)))
	jF = Fn1835(m, 0-base.I64_extend_i32_s(jE*(1-bZ&3)))
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gk {
		goto a6
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gl
	if gl != 0 {
		goto a6
	}
	Fn2323(m, T)
	a = m.M
a6:
	b0 = jF
	goto M
cV:
	if S == 0 {
		goto N
	}
	gm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gm {
		goto N
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gn
	if gn != 0 {
		goto N
	}
	Fn2323(m, S)
	a = m.M
N:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	if au == b1 {
		b2 = u
		goto a7
	}
	jG = Fn1851(m, u, au, b+68)
	a = m.M
	if 0 <= jG {
		goto c0
	}
	e = u
	f = 16
	g = b1
	goto a
a7:
	if 1 <= aV {
		goto c1
	}
	d = b2
	i = 16
	goto c
c0:
	if u == 0 {
		goto O
	}
	gp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gp {
		goto O
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gq
	if gq != 0 {
		goto O
	}
	Fn2323(m, u)
	a = m.M
O:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	b2 = jH
	goto a7
c1:
	U = b2
	gr = aV + 1
c2:
	gs = U + 8
	b3 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 15 < uint32(b3|b3) {
		goto c3
	}
	jI = *(*int32)(unsafe.Add(a, uint32(U+12)))
	hf = base.I64_extend_i32_s(jI * (1 - b3&3))
	jJ = Fn1835(m, hf*hf)
	a = m.M
	v = jJ
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	if v != 0 {
		goto c4
	}
	n = U
	o = 16
	goto b
c5:
	d = b6
	i = 16
	goto c
c3:
	V = Fn1909(m, U, U)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if (gt^gt)&3 == 0 {
		b5 = V
		goto P
	}
	if V == 0 {
		b5 = V
		goto P
	}
	gu = V + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(gu)))
	jK = *(*int32)(unsafe.Add(a, uint32(V)))
	if jK != 1 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = 2 - b4&3 | b4&-8
	v = V
	goto a8
P:
	v = b5
	goto a8
c6:
	jL = *(*int32)(unsafe.Add(a, uint32(V+12)))
	jM = Fn1835(m, 0-base.I64_extend_i32_s(jL*(1-b4&3)))
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gv {
		goto a9
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gw
	if gw != 0 {
		goto a9
	}
	Fn2323(m, V)
	a = m.M
a9:
	b5 = jM
	goto P
c4:
	if U == 0 {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gy
	if gy != 0 {
		goto Q
	}
	Fn2323(m, U)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if au != 0 {
		goto c7
	}
	b6 = v
c8:
	gC = gr + -1
	if 1 < uint32(gC) {
		U = b6
		gr = gC
		goto c2
	}
	goto c5
c7:
	gz = 0
	jN = Fn1851(m, v, au, b+68)
	a = m.M
	if !(gz <= jN) {
		e = v
		f = 16
		g = gz
		goto a
	}
	if v == 0 {
		goto R
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gA {
		goto R
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gB
	if gB != 0 {
		goto R
	}
	Fn2323(m, v)
	a = m.M
R:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	b6 = jO
	goto c8
W:
	am = d
	an = i
	ao = 0
	goto g
bj:
	gH = 3
	gI = b7 & gH
	if b8&gH != 2 {
		goto c9
	}
	if gI != 2 {
		goto da
	}
	jT = Fn1857(m, av, d)
	a = m.M
	aj = jT
	goto f
c9:
	if gI != 2 {
		goto db
	}
	jU = Fn1858(m, d, av)
	a = m.M
	aj = jU
	goto f
da:
	b9 = Fn1858(m, d, av)
	a = m.M
	if b9 == 0 {
		aj = 0
		goto f
	}
	gJ = b9 + 8
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 2 - gK&3 | gK&-8
	aj = b9
	goto f
db:
	jV = Fn1857(m, d, av)
	a = m.M
	aj = jV
	goto f
bk:
	gL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gL {
		goto ba
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gM
	if gM != 0 {
		goto ba
	}
	Fn2323(m, d)
	a = m.M
ba:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gN
	am = aj
	an = i
	ao = gN
	goto g
}
func Fn3325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var la, b, lb, bD, lc, bE, ld, ej, bF, le, cf, Y, ek, el, em, en int32
	var cg, eo, ep, eq, ch, er, es, lf, ax, Z, lg, et, lh, li, ci, ay int32
	var az, eu, lj, cj, lk, bG, ll, ev, ck, lm, ln, lo, cl, j, ew, ex int32
	var cm, C, i, cn, ey, ez, lp, co, eA, lq, lr, eB, ls, lt, aa, cp int32
	var lu, lv, lw, lx, cq, u, ab, bH, cr, cs, ly, eC, ct, eD, eE, lz int32
	var lA, eF, eG, cu, lB, eH, cv, eI, eJ, lC, lD, eK, cw, cx, lE, D int32
	var k, d, aA, eL, eM, cy, eN, eO, eP, eQ, eR, lF, lG, eS, eT, cz int32
	var cA, lH, eU, eV, cB, eW, lI, lJ, eX, cC, cD, lK, e, aB, c, p int32
	var cE, lL, lM, lN, eY, eZ, e0, lO, lP, lQ, e1, e2, e3, E, e4, lR int32
	var lS, lT, e5, e6, F, e7, lU, lV, lW, e8, e9, G, fa, lX, lY, lZ int32
	var fb, fc, fd, ac, l3, l4, l5, fe, l6, l7, ad, cF, l8, l9, cG, ff int32
	var aC, fg, aD, fh, aE, ma, fi, fj, mb, fk, cH, mc, fl, md, fm, cI int32
	var me, fn, mf, fo, cJ, mg, fp, mh, fq, cK, mi, fr, mj, fs, cL, mk int32
	var ft, ml, fu, cM, mm, fv, mn, fw, cN, mo, fx, mp, fy, cO, mq, fz int32
	var mr, fA, cP, ms, fB, mt, fC, cQ, mu, fD, mv, fE, cR, mw, fF, mx int32
	var fG, cS, my, fH, mz, fI, cT, mA, fJ, mB, fK, cU, mC, fL, mD, fM int32
	var cV, mE, fN, mF, fO, cW, mG, fP, mH, fQ, cX, mI, fR, mJ, fS, cY int32
	var mK, fT, mL, fU, cZ, mM, fV, mN, fW, c0, mO, fX, aF, fY, mP, fZ int32
	var c1, mQ, f0, mR, f1, c2, mS, f2, mT, f3, c3, mU, f4, mV, f5, c4 int32
	var mW, c5, f6, mX, c6, mY, f7, mZ, f8, m0, f9, c7, c8, ga, m1, ae int32
	var m2, bI, m3, bJ, m4, bK, m5, c9, af, gb, gc, gd, ge, da, gf, gg int32
	var gh, db, gi, gj, m6, aG, gk, gl, m7, dc, gm, m8, gn, gp, bL, m9 int32
	var dd, bM, na, gq, bN, gr, nb, de, df, gs, nc, gt, aH, dg, gu, gv int32
	var aI, gw, gx, aJ, aK, nd, ne, gy, H, gz, gA, gB, gC, gD, gE, aL int32
	var dh, di, gF, nf, ng, gG, gH, nh, aM, bO, ni, aN, gI, nj, gJ, nk int32
	var dj, nl, nm, nn, gK, gL, aO, no, np, gM, nq, gN, gO, nr, ns, gP int32
	var nt, ag, gQ, dk, gR, gS, bP, nu, dl, bQ, nv, gT, bR, gU, nw, dm int32
	var dn, gV, nx, gW, aP, do, gX, gY, aQ, dp, gZ, g0, ah, g1, g2, aR int32
	var ny, nz, g3, I, g4, g5, g6, g7, g8, g9, aS, dq, dr, ha, nA, nB int32
	var hb, hc, nC, aT, bS, nD, aU, hd, nE, he, nF, ds, nG, nH, nI, hf int32
	var hg, aV, nJ, nK, hh, nL, hi, hj, nM, nN, hk, nO, ai, hl, bT, hm int32
	var dt, du, nP, hn, nQ, aW, ho, nR, aX, dv, hp, hq, bU, hr, hs, nS int32
	var v, aY, nT, nU, ht, J, hu, hv, hw, hx, hy, hz, aZ, dw, dx, hA int32
	var nV, nW, hB, hC, nX, a0, bV, nY, a1, hD, nZ, hE, n0, dy, n1, n2 int32
	var n3, hF, hG, a2, n4, n5, hH, n6, hI, hJ, n7, n8, hK, n9, aj, hL int32
	var hM, hN, hO, hP, oa, w, a3, ob, oc, hQ, K, hR, hS, hT, hU, hV int32
	var hW, a4, dz, dA, hX, od, oe, hY, hZ, of, a5, bW, og, a6, h0, oh int32
	var h1, oi, dB, oj, ok, ol, h2, h3, a7, om, on, h4, oo, h5, h6, op int32
	var oq, h7, or, ak, h8, h9, ia, ib, ic, os, dC, L, ot, al, id, ie int32
	var ou, dD, ig, ih, a8, q, a9, ov, ow, ii, N, ij, ik, il, im, in int32
	var io, ba, dE, dF, ip, ox, oy, iq, ir, oz, bb, bX, oA, bc, is, oB int32
	var it, oC, dG, oD, oE, oF, iu, iv, bd, oG, oH, iw, oI, ix, iy, oJ int32
	var oK, iz, oL, am, iA, iB, iC, iD, iE, iF, oM, r, iG, oN, an, oO int32
	var oP, oQ, n, iH, x, dH, iI, iJ, oR, oS, oT, oU, oV, iK, be, iL int32
	var iM, iN, iO, iP, ao, oW, s, iQ, iR, bf, oX, oY, iS, O, iT, iU int32
	var iV, iW, iX, iY, bg, dI, dJ, iZ, oZ, o0, i0, i1, o1, bh, bY, o2 int32
	var bi, i2, o3, i3, o4, dK, o5, o6, o7, i4, i5, bj, o8, o9, i6, pa int32
	var i7, i8, pb, pc, i9, pd, ap, ja, jb, jc, jd, je, jf, aq, pe, pf int32
	var pg, ph, ar, pi, pj, pk, o, jg, y, dL, jh, ji, pl, pm, pn, po int32
	var pp, jj, bk, jk, jl, jm, jn, jo, as, pq, t, bl, pr, ps, jp, P int32
	var jq, jr, js, jt, ju, jv, bm, dM, dN, jw, pt, pu, jx, jy, pv, bn int32
	var bZ, pw, bo, jz, px, jA, py, dO, pz, pA, pB, jB, jC, bp, pC, pD int32
	var jD, pE, jE, jF, pF, pG, jG, pH, at, jH, jI, jJ, jK, Q, jL, jM int32
	var jN, b0, jO, dP, dQ, pI, jP, pJ, bq, jQ, pK, br, dR, jR, jS, b1 int32
	var jT, pL, b2, pM, b3, pN, jU, b4, pO, dS, au, jV, jW, jX, jY, dT int32
	var jZ, j0, j1, dU, j2, j3, pP, bs, j4, pQ, dV, j5, pR, pS, pT, pU int32
	var j6, j7, pV, j8, j9, pW, ka, dW, pX, kb, pY, kc, dX, pZ, kd, p0 int32
	var ke, dY, p1, kf, p2, kg, dZ, p3, kh, p4, ki, d0, p5, g, f, kj int32
	var b5, b6, d1, kk, av, p6, p7, p8, p9, kl, d2, bt, km, R, b7, kn int32
	var qa, S, bu, b8, ko, qb, qc, qd, bv, qe, qf, kp, kq, kr, ks, kt int32
	var ku, qg, qh, kv, z, kw, qi, b9, kx, d3, ky, d4, kz, kA, d5, kB int32
	var d6, kC, T, qj, bw, qk, ql, kD, qm, qn, aw, d7, qo, qp, d8, kE int32
	var d9, U, bx, kF, ca, cb, kG, qq, qr, qs, by, qt, qu, kH, kI, kJ int32
	var kK, kL, kM, qv, qw, kN, A, kO, qx, cc, kP, ea, kQ, eb, kR, kS int32
	var ec, kT, ed, kU, V, qy, qz, W, bz, cd, kV, qA, qB, qC, bA, qD int32
	var qE, kW, kX, kY, kZ, k0, k1, qF, qG, k2, B, k3, qH, ce, k4, ee int32
	var k5, ef, k6, k7, eg, k8, eh, k9, X, qI, qJ, qK, l, ei, h int32
	var bB, bC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lo, ni, np, nD, nK, nY, n5, og, on, oA, oH, o2, o9, pw, pD, qa
	_ = qK
	la = m.G0
	b = la - 560
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = l2
	if l1&3 == 0 {
		Y = l1
		goto j
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if lb != 0 {
		goto aX
	}
	Z = l1 - l1
aY:
	lg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+32))) = uint8(lg)
	et = l0 + 24
	lh = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = Z + lh + 100
	li = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = li
	ci = l1 + Z
	ay = l1
aZ:
	if uint32(ci) <= uint32(ay) {
		goto X
	}
	if ay&3 == 0 {
		goto a0
	}
	cj = ay
a1:
	lk = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	if -1 < lk {
		ay = cj + 1
		goto aZ
	}
a2:
	if Z < 1 {
		ck = 0
		goto Y
	}
	bG = 0
a3:
	ll = int32(*(*int8)(unsafe.Add(a, uint32(l1+bG))))
	if ll < 0 {
		ck = bG
		goto Y
	}
	ev = bG + 1
	if Z != ev {
		bG = ev
		goto a3
	}
	ck = Z
Y:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ck))))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lm
	ln = *(*int32)(unsafe.Add(a, _consts[5]))
	lo = Fn4454(m, ln, 16782070, b+512)
	a = m.M
	h = -1
b:
	m.G0 = b + 560
	return h
k:
	Z = ax - l1
	goto aY
j:
	ek = Y + -5
	el = Y + -4
a4:
	em = 4
	en = ek + em
	cg = el + em
	eo = *(*int32)(unsafe.Add(a, uint32(cg)))
	ep = -2139062144
	if (16843008-eo|eo)&ep == ep {
		ek = en
		el = cg
		goto a4
	}
	eq = en
	ch = cg
a5:
	er = 1
	es = eq + er
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if lf != 0 {
		eq = es
		ch = ch + er
		goto a5
	}
	ax = es
	goto k
aX:
	bD = l1 + 1
	if bD&3 == 0 {
		Y = bD
		goto j
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if lc == 0 {
		ax = bD
		goto k
	}
	bE = l1 + 2
	if bE&3 == 0 {
		Y = bE
		goto j
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if ld == 0 {
		ax = bE
		goto k
	}
	ej = 3
	bF = l1 + ej
	if bF&ej == 0 {
		Y = bF
		goto j
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if le == 0 {
		ax = bF
		goto k
	}
	cf = l1 + 4
	if cf&3 != 0 {
		ax = cf
		goto k
	}
	Y = cf
	goto j
X:
	cl = l0 + 12
	j = l0 + 20
	ew = l0 + 8
	ex = l0 + 4
	cm = l0 + 16
	C = l0 + 32
	i = l1
Z:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cn == 37 {
		goto a6
	}
	if cn == 0 {
		h = cn
		goto b
	}
	ey = 37
	ez = Fn9533(m, i, ey)
	a = m.M
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if lp == ey {
		goto a7
	}
	co = 0
a8:
	if co == 0 {
		goto a9
	}
	dV = co - i
ba:
	j5 = -1
	pR = Fn3257(m, l0, i, dV)
	a = m.M
	if j5 < pR {
		i = i + dV
		goto Z
	}
	h = j5
	goto b
a0:
	az = ay
bb:
	eu = az + 4
	if uint32(ci) < uint32(eu) {
		goto bc
	}
	lj = *(*int32)(unsafe.Add(a, uint32(az)))
	if lj&-2139062144 == 0 {
		az = eu
		goto bb
	}
	goto a2
bc:
	if az == ci {
		goto X
	}
	cj = az
	goto a1
e:
	h = -1
	goto b
bd:
	h = -1
	goto b
aa:
	if ei != 0 {
		i = ei
		goto Z
	}
	goto bd
c:
	ei = l + 1
	goto aa
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	qJ = *(*int32)(unsafe.Add(a, _consts[14]))
	qK = Fn4454(m, qJ, 16834852, b)
	a = m.M
	h = -1
	goto b
a:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+528)))
	b5 = base.B2i32(kj == 45)
	b6 = g - b5
	if b6 < c {
		goto be
	}
	d1 = b6
bf:
	kk = d1 + b5
	if kk < d {
		goto bg
	}
	av = kk
bh:
	p6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(p6) < 127 {
		goto bi
	}
	if av == 0 {
		goto E
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	p8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if p7-p8 < av {
		goto ab
	}
E:
	kl = av - b5
	if k&17 == 16 {
		goto bj
	}
	d2 = d1
bk:
	bt = kl - d2
	km = 0
	if km < bt {
		goto bl
	}
	R = km
bm:
	b7 = 1
	kn = k & b7
	qa = base.B2i32(bt < b7)
	if bt < b7 {
		goto ac
	}
	if kn != 0 {
		goto ac
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = 32
	ko = *(*int32)(unsafe.Add(a, uint32(S+4)))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(ko+87))))
	if qb&16 != 0 {
		goto bn
	}
	Fn4503(m, 16937790, 10231)
	a = m.M
	T = -1
f:
	if T == -1 {
		goto e
	}
	qj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = qj + R
ac:
	if kj != 45 {
		goto bo
	}
	bw = 45
	qk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qk) < uint32(bw) {
		goto bp
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	kD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < ql-kD {
		aw = kD
		goto ad
	}
bp:
	qm = Fn3247(m, l0, 1, bw)
	a = m.M
	if 0 <= qm {
		goto bq
	}
	kE = -1
br:
	if kE == -1 {
		goto e
	}
bo:
	d9 = d2 - b6
	if d9 < 1 {
		goto bs
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	kF = 0
	if kF < d9 {
		goto bt
	}
	ca = kF
bu:
	cb = 48
	kG = *(*int32)(unsafe.Add(a, uint32(U+4)))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(kG+87))))
	if qq&16 != 0 {
		goto bv
	}
	Fn4503(m, 16937790, 10231)
	a = m.M
	V = -1
g:
	if V == -1 {
		goto e
	}
	qy = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = qy + ca
bs:
	qz = Fn3257(m, l0, b+528|b5, b6)
	a = m.M
	if qz < 0 {
		goto e
	}
	if bt < b7 {
		l = f
		goto c
	}
	if kn == 0 {
		l = f
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = 32
	kV = *(*int32)(unsafe.Add(a, uint32(W+4)))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(kV+87))))
	if qA&16 != 0 {
		goto bw
	}
	Fn4503(m, 16937790, 10231)
	a = m.M
	X = -1
h:
	if X == -1 {
		goto e
	}
	qI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = qI + R
	l = f
	goto c
bx:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if pS != 0 {
		j6 = jL
		goto by
	}
	pT = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(pT)
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	j6 = pU
by:
	j7 = j6&255 + -88
	switch j7 {
	case 0, 12, 17, 23, 29, 32:
		goto bz
	default:
		goto d
	}
a9:
	if i&3 == 0 {
		au = i
		goto l
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if pL != 0 {
		goto bA
	}
	j4 = i - i
bB:
	pQ = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(pQ)
	dV = j4
	goto ba
a6:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if eA == 37 {
		goto bC
	}
	u = i + 2
	ab = 0
	bH = eA
bD:
	cr = bH & 255
	switch cr + -35 {
	case 0:
		goto bE
	default:
	case 10:
		cs = 1
		goto F
	case 13:
		goto bF
	}
	if cr != 42 {
		goto bG
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eC + 4
	ct = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = 31
	eE = ct >> (uint(eD) % 32)
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	D = u
	k = int32(uint32(ct)>>(uint(eD)%32)) | ab
	d = ct ^ eE - eE
	aA = lz
G:
	eL = -1
	if aA&255 == 46 {
		goto bH
	}
	e = D
	aB = aA
	c = eL
B:
	switch aB&255 + -106 {
	case 0:
		goto bI
	default:
	case 2:
		goto bJ
	case 10:
		goto bK
	case 16:
		goto bL
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if e0 == 0 {
		goto d
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if lO != 0 {
		e1 = e0
		goto bM
	}
	lP = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lP)
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e1 = lQ
bM:
	e2 = e1 & 255
	e3 = e2 + -65
	switch e3 {
	case 0:
		goto ae
	default:
		goto d
	case 13:
		goto af
	case 17:
		goto ag
	case 18:
		goto ah
	case 19:
		goto ai
	case 20:
		goto aj
	case 21:
		goto ak
	case 23, 35, 40, 46, 52, 55:
		goto al
	case 34, 47:
		goto bN
	case 50:
		goto am
	}
a7:
	co = ez
	goto a8
bC:
	lq = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(lq) < 37 {
		goto bO
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cm)))
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < lr-eB {
		aa = eB
		goto an
	}
bO:
	ls = Fn3247(m, l0, 1, 37)
	a = m.M
	if 0 <= ls {
		goto bP
	}
	h = -1
	goto b
an:
	cp = *(*int32)(unsafe.Add(a, uint32(ex)))
	lu = *(*int32)(unsafe.Add(a, uint32(ew)))
	switch lu + -1 {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cp+aa<<2))) = 37
	cq = aa
ao:
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
	ei = i + 2
	goto aa
bP:
	lt = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = lt
	goto an
bR:
	lx = 37
	*(*uint16)(unsafe.Add(a, uint32(cp+aa<<1))) = uint16(lx)
	cq = aa
	goto ao
bQ:
	lv = 37
	*(*uint8)(unsafe.Add(a, uint32(cp+aa))) = uint8(lv)
	lw = *(*int32)(unsafe.Add(a, uint32(j)))
	cq = lw
	goto ao
F:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	u = u + 1
	ab = cs | ab
	bH = ly
	goto bD
bE:
	cs = 8
	goto F
bF:
	cs = 16
	goto F
bG:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cr<<2)+uint32(_consts[15]))))
	if lA&4 == 0 {
		eF = -1
		D = u + eF
		k = ab
		d = eF
		aA = bH
		goto G
	}
	eG = base.I32_extend8_s(bH) + -48
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[15]))))
	if lB&4 == 0 {
		D = u
		k = ab
		d = eG
		aA = cu
		goto G
	}
	eH = u
	cv = eG
	eI = cu
bS:
	eJ = base.I32_extend8_s(eI)
	lC = base.I32_div_s(-2147483601-eJ, int32(10))
	if cv <= lC {
		goto bT
	}
	lD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, lD, 16881336)
	a = m.M
	h = -1
	goto b
bU:
	D = cw
	k = ab
	d = eK
	aA = cx
	goto G
bT:
	eK = eJ + cv*10 + -48
	cw = eH + 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[15]))))
	if lE&4 != 0 {
		eH = cw
		cv = eK
		eI = cx
		goto bS
	}
	goto bU
bH:
	eM = D + 1
	cy = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	eN = cy & 255
	if eN != 42 {
		goto bV
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eO + 4
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP < 0 {
		goto bW
	}
	eQ = eP
bX:
	eR = D + 2
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	e = eR
	aB = lF
	c = eQ
	goto B
bV:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(eN<<2)+uint32(_consts[15]))))
	if lG&4 == 0 {
		e = eM
		aB = cy
		c = eL
		goto B
	}
	eS = cy + -48
	eT = 2
	cz = D + eT
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(cA<<(uint(eT)%32))+uint32(_consts[15]))))
	if lH&4 == 0 {
		e = cz
		aB = cA
		c = eS
		goto B
	}
	eU = cz
	eV = cA
	cB = eS
bY:
	eW = base.I32_extend8_s(eV)
	lI = base.I32_div_s(-2147483601-eW, int32(10))
	if cB <= lI {
		goto bZ
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, lJ, 16881318)
	a = m.M
	h = -1
	goto b
bW:
	eQ = -2
	goto bX
b0:
	e = cC
	aB = cD
	c = eX
	goto B
bZ:
	eX = eW + cB*10 + -48
	cC = eU + 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(cD<<2)+uint32(_consts[15]))))
	if lK&4 != 0 {
		eU = cC
		eV = cD
		cB = eX
		goto bY
	}
	goto b0
b1:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = jM + 4
	jN = -1
	b0 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if c == jN {
		goto b2
	}
	jO = 0
	if c < 1 {
		bq = jO
		goto H
	}
	dP = jO
	dQ = b0
b3:
	pI = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if pI == 0 {
		bq = dP
		goto H
	}
	jP = dP + 1
	if c != jP {
		dP = jP
		dQ = dQ + 4
		goto b3
	}
	bq = c
H:
	jQ = -1
	if jQ < d {
		goto b4
	}
	pK = Fn3306(m, l0, b0, bq)
	a = m.M
	jT = pK
b5:
	if jT <= -1 {
		h = jN
		goto b
	}
	l = p
	goto c
b6:
	Q = e + 2
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if jL != 0 {
		goto bx
	}
	goto d
af:
	je = *(*int32)(unsafe.Add(a, uint32(b)+520))
	jf = 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = je + jf
	aq = *(*int32)(unsafe.Add(a, uint32(je)))
	pe = *(*int32)(unsafe.Add(a, uint32(aq+jf)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe+84)))
	if pf < 0 {
		goto b7
	}
	pg = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, pg, 16894080)
	a = m.M
	h = -1
	goto b
ai:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+520))
	iF = 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = iE + iF
	oM = *(*int32)(unsafe.Add(a, uint32(iE)))
	r = *(*int32)(unsafe.Add(a, uint32(oM+iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iG {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iG + 1
b8:
	if k&8 == 0 {
		goto b9
	}
	oN = m.G0
	an = oN - 16
	m.G0 = an
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if oO&2 != 0 {
		goto ca
	}
	oP = *(*int32)(unsafe.Add(a, uint32(r+12)))
	oQ = Fn3310(m, oP)
	a = m.M
	ao = oQ
m:
	m.G0 = an + 16
	s = ao
cb:
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto ap
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto ap
	}
	Fn2323(m, r)
	a = m.M
ap:
	if s != 0 {
		goto cc
	}
	h = -1
	goto b
ae:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ic + 4
	os = *(*int32)(unsafe.Add(a, uint32(ic)))
	dC = 0
	L = Fn2334(m, os)
	a = m.M
	if L == dC {
		a8 = dC
		goto n
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if ot&64 == 0 {
		goto cd
	}
	q = L
ce:
	if q != 0 {
		goto cf
	}
	h = -1
	goto b
ag:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hP + 4
	oa = *(*int32)(unsafe.Add(a, uint32(hP)))
	w = Fn2334(m, oa)
	a = m.M
	if w != 0 {
		goto cg
	}
	h = -1
	goto b
ah:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hs + 4
	nS = *(*int32)(unsafe.Add(a, uint32(hs)))
	v = Fn2333(m, nS)
	a = m.M
	if v != 0 {
		goto ch
	}
	h = -1
	goto b
ci:
	bT = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if c == -1 {
		goto cj
	}
	hm = 0
	if c < 1 {
		aW = hm
		goto I
	}
	dt = hm
	du = bT
ck:
	nP = *(*int32)(unsafe.Add(a, uint32(du)))
	if nP == 0 {
		aW = dt
		goto I
	}
	hn = dt + 1
	if c != hn {
		dt = hn
		du = du + 4
		goto ck
	}
	aW = c
I:
	ho = -1
	if ho < d {
		goto cl
	}
	nR = Fn3306(m, l0, bT, aW)
	a = m.M
	hr = nR
cm:
	if 0 <= hr {
		l = p
		goto c
	}
	h = -1
	goto b
aq:
	g2 = -1
	aR = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	ny = base.B2i32(c < aR)
	if base.B2i32(c != g2)&ny != 0 {
		goto ar
	}
	if aR < d {
		goto ar
	}
	nz = Fn3254(m, l0, ah)
	a = m.M
	hl = nz
cn:
	if hl != -1 {
		l = g1
		goto c
	}
	h = g2
	goto b
co:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+520))
	gZ = dp + 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dp + 8
	if g0 == 0 {
		goto ci
	}
	ah = g0
	g1 = p
	goto aq
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+520))
	gR = dk + 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dk + 8
	if gS != 0 {
		ah = gS
		g1 = e
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(gR)))
	nu = m.G0
	dl = nu - 16
	m.G0 = dl
	if c == -1 {
		goto cp
	}
	if c < 1 {
		bR = 0
		goto as
	}
	bQ = 0
cq:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bQ))))
	if nv == 0 {
		bR = bQ
		goto as
	}
	gT = bQ + 1
	if c != gT {
		bQ = gT
		goto cq
	}
	bR = c
as:
	if bR == c {
		goto cr
	}
	gU = 0
cs:
	dm = bR
	dn = gU
ct:
	gV = -1
	if gV < d {
		goto cu
	}
	nx = Fn3392(m, l0, bP, dm, 3, 16913575, dn)
	a = m.M
	aQ = nx
C:
	m.G0 = dl + 16
	if 0 <= aQ {
		l = e
		goto c
	}
	h = -1
	goto b
aj:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gw + 4
	gx = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(gw)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	nd = base.B2i32(c < aK)
	if base.B2i32(c != gx)&nd != 0 {
		goto at
	}
	if aK < d {
		goto at
	}
	ne = Fn3254(m, l0, aJ)
	a = m.M
	gQ = ne
cv:
	if gQ != -1 {
		l = e
		goto c
	}
	h = gx
	goto b
am:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gn + 4
	gp = -1
	bL = *(*int32)(unsafe.Add(a, uint32(gn)))
	m9 = m.G0
	dd = m9 - 16
	m.G0 = dd
	if c == gp {
		goto cw
	}
	if c < 1 {
		bN = 0
		goto au
	}
	bM = 0
cx:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(bL+bM))))
	if na == 0 {
		bN = bM
		goto au
	}
	gq = bM + 1
	if c != gq {
		bM = gq
		goto cx
	}
	bN = c
au:
	if bN == c {
		goto cy
	}
	gr = 0
cz:
	de = bN
	df = gr
cA:
	gs = -1
	if gs < d {
		goto cB
	}
	nc = Fn3392(m, l0, bL, de, 3, 16913575, df)
	a = m.M
	aI = nc
D:
	m.G0 = dd + 16
	if -1 < aI {
		l = e
		goto c
	}
	h = gp
	goto b
cC:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = f7 + 4
	mZ = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mZ
	f8 = b + 96
	m0 = m.G0
	f9 = 16
	c7 = m0 - f9
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = f8
	c8 = Fn9518(m, b+528, 16850983, f8)
	a = m.M
	m.G0 = c7 + f9
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(b)+529)))
	if ga == 120 {
		dc = c8
		goto av
	}
	if ga != 88 {
		goto cD
	}
	m1 = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+529)) = uint8(m1)
	dc = c8
av:
	gm = -1
	m8 = Fn3257(m, l0, b+528, dc)
	a = m.M
	if gm < m8 {
		l = e
		goto c
	}
	h = gm
	goto b
al:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fX + 4
	aF = *(*int32)(unsafe.Add(a, uint32(fX)))
	switch e2 + -88 {
	case 0:
		goto cE
	default:
	case 23:
		goto cF
	case 29:
		goto cG
	case 32:
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	c5 = 16
	f6 = b + c5
	mX = m.G0
	c6 = mX - c5
	m.G0 = c6
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = f6
	mY = Fn9518(m, b+528, 16935498, f6)
	a = m.M
	m.G0 = c6 + c5
	g = mY
	f = e
	goto a
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	fV = b + 432
	mN = m.G0
	fW = 16
	c0 = mN - fW
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = fV
	mO = Fn9518(m, b+528, 16922576, fV)
	a = m.M
	m.G0 = c0 + fW
	g = mO
	f = G
	goto a
cJ:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	fT = b + 496
	mL = m.G0
	fU = 16
	cZ = mL - fU
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = fT
	mM = Fn9518(m, b+528, 16944997, fT)
	a = m.M
	m.G0 = cZ + fU
	g = mM
	f = G
	goto a
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	fR = b + 480
	mJ = m.G0
	fS = 16
	cY = mJ - fS
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = fR
	mK = Fn9518(m, b+528, 16781524, fR)
	a = m.M
	m.G0 = cY + fS
	g = mK
	f = G
	goto a
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	fP = b + 464
	mH = m.G0
	fQ = 16
	cX = mH - fQ
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = fP
	mI = Fn9518(m, b+528, 16783609, fP)
	a = m.M
	m.G0 = cX + fQ
	g = mI
	f = G
	goto a
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	fN = b + 448
	mF = m.G0
	fO = 16
	cW = mF - fO
	m.G0 = cW
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fN
	mG = Fn9518(m, b+528, 16851607, fN)
	a = m.M
	m.G0 = cW + fO
	g = mG
	f = G
	goto a
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aE
	fL = b + 352
	mD = m.G0
	fM = 16
	cV = mD - fM
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = fL
	mE = Fn9518(m, b+528, 16919594, fL)
	a = m.M
	m.G0 = cV + fM
	g = mE
	f = F
	goto a
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aE
	fJ = b + 416
	mB = m.G0
	fK = 16
	cU = mB - fK
	m.G0 = cU
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = fJ
	mC = Fn9518(m, b+528, 16944984, fJ)
	a = m.M
	m.G0 = cU + fK
	g = mC
	f = F
	goto a
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aE
	fH = b + 400
	mz = m.G0
	fI = 16
	cT = mz - fI
	m.G0 = cT
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = fH
	mA = Fn9518(m, b+528, 16781495, fH)
	a = m.M
	m.G0 = cT + fI
	g = mA
	f = F
	goto a
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aE
	fF = b + 384
	mx = m.G0
	fG = 16
	cS = mx - fG
	m.G0 = cS
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = fF
	my = Fn9518(m, b+528, 16783516, fF)
	a = m.M
	m.G0 = cS + fG
	g = my
	f = F
	goto a
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aE
	fD = b + 368
	mv = m.G0
	fE = 16
	cR = mv - fE
	m.G0 = cR
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = fD
	mw = Fn9518(m, b+528, 16851074, fD)
	a = m.M
	m.G0 = cR + fE
	g = mw
	f = F
	goto a
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aD
	fB = b + 272
	mt = m.G0
	fC = 16
	cQ = mt - fC
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = fB
	mu = Fn9518(m, b+528, 16919573, fB)
	a = m.M
	m.G0 = cQ + fC
	g = mu
	f = E
	goto a
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aD
	fz = b + 336
	mr = m.G0
	fA = 16
	cP = mr - fA
	m.G0 = cP
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fz
	ms = Fn9518(m, b+528, 16944980, fz)
	a = m.M
	m.G0 = cP + fA
	g = ms
	f = E
	goto a
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aD
	fx = b + 320
	mp = m.G0
	fy = 16
	cO = mp - fy
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = fx
	mq = Fn9518(m, b+528, 16781487, fx)
	a = m.M
	m.G0 = cO + fy
	g = mq
	f = E
	goto a
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
	fv = b + 304
	mn = m.G0
	fw = 16
	cN = mn - fw
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = fv
	mo = Fn9518(m, b+528, 16783498, fv)
	a = m.M
	m.G0 = cN + fw
	g = mo
	f = E
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aD
	ft = b + 288
	ml = m.G0
	fu = 16
	cM = ml - fu
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = ft
	mm = Fn9518(m, b+528, 16850986, ft)
	a = m.M
	m.G0 = cM + fu
	g = mm
	f = E
	goto a
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	fr = b + 112
	mj = m.G0
	fs = 16
	cL = mj - fs
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = fr
	mk = Fn9518(m, b+528, 16922572, fr)
	a = m.M
	m.G0 = cL + fs
	g = mk
	f = p
	goto a
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aC
	fp = b + 176
	mh = m.G0
	fq = 16
	cK = mh - fq
	m.G0 = cK
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = fp
	mi = Fn9518(m, b+528, 16944993, fp)
	a = m.M
	m.G0 = cK + fq
	g = mi
	f = p
	goto a
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aC
	fn = b + 160
	mf = m.G0
	fo = 16
	cJ = mf - fo
	m.G0 = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = fn
	mg = Fn9518(m, b+528, 16781520, fn)
	a = m.M
	m.G0 = cJ + fo
	g = mg
	f = p
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	fl = b + 144
	md = m.G0
	fm = 16
	cI = md - fm
	m.G0 = cI
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = fl
	me = Fn9518(m, b+528, 16783605, fl)
	a = m.M
	m.G0 = cI + fm
	g = me
	f = p
	goto a
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	fj = b + 128
	mb = m.G0
	fk = 16
	cH = mb - fk
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = fj
	mc = Fn9518(m, b+528, 16851603, fj)
	a = m.M
	m.G0 = cH + fk
	g = mc
	f = p
	goto a
c2:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+520))
	fi = (ma + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fi + 8
	bB = *(*int64)(unsafe.Add(a, uint32(fi)))
	switch fc {
	case 0:
		goto cJ
	default:
		goto cI
	case 23:
		goto cM
	case 29:
		goto cL
	case 32:
		goto cK
	}
c3:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fh + 4
	aE = *(*int32)(unsafe.Add(a, uint32(fh)))
	switch e9 {
	case 0:
		goto cO
	default:
		goto cN
	case 23:
		goto cR
	case 29:
		goto cQ
	case 32:
		goto cP
	}
c4:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fg + 4
	aD = *(*int32)(unsafe.Add(a, uint32(fg)))
	switch e6 {
	case 0:
		goto cT
	default:
		goto cS
	case 23:
		goto cW
	case 29:
		goto cV
	case 32:
		goto cU
	}
c5:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ff + 4
	aC = *(*int32)(unsafe.Add(a, uint32(ff)))
	switch eZ + -88 {
	case 0:
		goto cY
	default:
		goto cX
	case 23:
		goto c1
	case 29:
		goto c0
	case 32:
		goto cZ
	}
bN:
	if -1 < d {
		goto d
	}
	if -1 < c {
		goto d
	}
	switch e3 {
	case 0:
		goto ae
	default:
		goto d
	case 13:
		goto af
	case 17:
		goto ag
	case 18:
		goto ah
	case 19:
		goto ai
	case 20:
		goto aj
	case 21:
		goto ak
	case 23, 35, 40, 46, 52, 55:
		goto al
	case 34:
		goto c6
	case 47:
		goto cC
	case 50:
		goto am
	}
bI:
	G = e + 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if fa == 0 {
		goto d
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if lX != 0 {
		fb = fa
		goto c7
	}
	lY = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lY)
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	fb = lZ
c7:
	fc = fb&255 + -88
	switch fc {
	case 0, 12, 17, 23, 29, 32:
		goto c2
	default:
		goto d
	}
bK:
	F = e + 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if e7 == 0 {
		goto d
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if lU != 0 {
		e8 = e7
		goto c8
	}
	lV = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lV)
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	e8 = lW
c8:
	e9 = e8&255 + -88
	switch e9 {
	case 0, 12, 17, 23, 29, 32:
		goto c3
	default:
		goto d
	}
bL:
	E = e + 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if e4 == 0 {
		goto d
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if lR != 0 {
		e5 = e4
		goto c9
	}
	lS = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lS)
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	e5 = lT
c9:
	e6 = e5&255 + -88
	switch e6 {
	case 0, 12, 17, 23, 29, 32:
		goto c4
	default:
		goto d
	}
bJ:
	p = e + 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cE == 108 {
		goto b6
	}
	if cE == 0 {
		goto d
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if lL != 0 {
		eY = cE
		goto da
	}
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lM)
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	eY = lN
da:
	eZ = eY & 255
	switch eZ + -86 {
	case 0:
		goto co
	default:
		goto d
	case 2, 14, 19, 25, 31, 34:
		goto c5
	case 29:
		goto b1
	}
c6:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fd + 4
	ac = *(*int32)(unsafe.Add(a, uint32(fd)))
	if !(uint32(ac) < 1114112) {
		l3 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, l3, 17019018)
		a = m.M
		h = -1
		goto b
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(l4) < uint32(ac) {
		goto db
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < l5-fe {
		ad = fe
		goto aw
	}
db:
	l6 = Fn3247(m, l0, 1, ac)
	a = m.M
	if 0 <= l6 {
		goto dc
	}
	h = -1
	goto b
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(ex)))
	l8 = *(*int32)(unsafe.Add(a, uint32(ew)))
	switch l8 + -1 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cF+ad<<2))) = ac
	cG = ad
ax:
	*(*int32)(unsafe.Add(a, uint32(j))) = cG + 1
	l = e
	goto c
dc:
	l7 = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = l7
	goto aw
de:
	*(*uint16)(unsafe.Add(a, uint32(cF+ad<<1))) = uint16(ac)
	cG = ad
	goto ax
dd:
	*(*uint8)(unsafe.Add(a, uint32(cF+ad))) = uint8(ac)
	l9 = *(*int32)(unsafe.Add(a, uint32(j)))
	cG = l9
	goto ax
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	f4 = b + 80
	mV = m.G0
	f5 = 16
	c4 = mV - f5
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = f4
	mW = Fn9518(m, b+528, 16945959, f4)
	a = m.M
	m.G0 = c4 + f5
	g = mW
	f = e
	goto a
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	f2 = b + 64
	mT = m.G0
	f3 = 16
	c3 = mT - f3
	m.G0 = c3
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = f2
	mU = Fn9518(m, b+528, 16782442, f2)
	a = m.M
	m.G0 = c3 + f3
	g = mU
	f = e
	goto a
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	f0 = b + 48
	mR = m.G0
	f1 = 16
	c2 = mR - f1
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = f0
	mS = Fn9518(m, b+528, 16783727, f0)
	a = m.M
	m.G0 = c2 + f1
	g = mS
	f = e
	goto a
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	fY = b + 32
	mP = m.G0
	fZ = 16
	c1 = mP - fZ
	m.G0 = c1
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = fY
	mQ = Fn9518(m, b+528, 16852031, fY)
	a = m.M
	m.G0 = c1 + fZ
	g = mQ
	f = e
	goto a
cD:
	ae = b + 528
	if ae&3 == 0 {
		af = ae
		goto o
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if m2 != 0 {
		goto df
	}
	gk = ae - ae
dg:
	gl = gk + 1
	if gl == 0 {
		goto dh
	}
	base.MemoryCopy(m, b+528|2, b+528, gl)
dh:
	m7 = 30768
	*(*uint16)(unsafe.Add(a, uint32(b)+528)) = uint16(m7)
	dc = c8 + 2
	goto av
p:
	gk = aG - ae
	goto dg
o:
	gb = af + -5
	gc = af + -4
di:
	gd = 4
	ge = gb + gd
	da = gc + gd
	gf = *(*int32)(unsafe.Add(a, uint32(da)))
	gg = -2139062144
	if (16843008-gf|gf)&gg == gg {
		gb = ge
		gc = da
		goto di
	}
	gh = ge
	db = da
dj:
	gi = 1
	gj = gh + gi
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if m6 != 0 {
		gh = gj
		db = db + gi
		goto dj
	}
	aG = gj
	goto p
df:
	bI = b + 529
	if bI&3 == 0 {
		af = bI
		goto o
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if m3 == 0 {
		aG = bI
		goto p
	}
	bJ = b + 530
	if bJ&3 == 0 {
		af = bJ
		goto o
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if m4 == 0 {
		aG = bJ
		goto p
	}
	bK = b + 531
	if bK&3 == 0 {
		af = bK
		goto o
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if m5 == 0 {
		aG = bK
		goto p
	}
	c9 = b + 532
	if c9&3 != 0 {
		aG = c9
		goto p
	}
	af = c9
	goto o
cw:
	nb = Fn9540(m, bL)
	a = m.M
	de = nb
	df = 0
	goto cA
cy:
	gr = dd + 12
	goto cz
cB:
	gt = 0
	aH = Fn3308(m, bL, de, gt, 16913575, df)
	a = m.M
	if aH == gt {
		aI = gs
		goto D
	}
	dg = Fn3327(m, l0, aH, d, -1, k)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gu {
		aI = dg
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gv
	if gv != 0 {
		aI = dg
		goto D
	}
	Fn2323(m, aH)
	a = m.M
	aI = dg
	goto D
at:
	if c < aK {
		goto dk
	}
	gy = aK
dl:
	if c == -1 {
		goto dm
	}
	H = gy
dn:
	gz = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	if gz&64 != 0 {
		gE = 127
		goto do
	}
	gA = 2
	gB = int32(uint32(gz)>>(uint(gA)%32)) & 7
	if gB == gA {
		goto dp
	}
	gC = 1114111
dq:
	if gB == 1 {
		goto dr
	}
	gD = gC
ds:
	gE = gD
do:
	if d < H {
		goto dt
	}
	aL = d
du:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dh) < uint32(gE) {
		goto dv
	}
	gF = dh
dw:
	if aL == 0 {
		goto J
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ng = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if nf-ng < aL {
		gG = gF
		goto ay
	}
J:
	aM = d - H
	bO = 0
	ni = base.B2i32(bO < aM)
	if bO < aM {
		goto dx
	}
	aN = bO
dy:
	gI = k & 1
	if gI != 0 {
		goto dz
	}
	if bO < aM {
		goto dA
	}
dz:
	nj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	gL = nj
dB:
	aO = 0
	no = *(*int32)(unsafe.Add(a, uint32(l0)))
	np = Fn3298(m, no, gL, aJ, aO, H, aO)
	a = m.M
	gM = l0 + 20
	nq = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = nq + H
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN
	if gI == aO {
		ag = aO
		goto q
	}
	if aM < 1 {
		ag = aO
		goto q
	}
	gO = -1
	nr = *(*int32)(unsafe.Add(a, uint32(l0)))
	ns = Fn3329(m, nr, gN, aN, 32)
	a = m.M
	if ns == gO {
		ag = gO
		goto q
	}
	gP = l0 + 20
	nt = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = nt + aN
	ag = 0
q:
	gQ = ag
	goto cv
dk:
	gy = c
	goto dl
dm:
	H = aK
	goto dn
dp:
	gC = 65535
	goto dq
dr:
	gD = 255
	goto ds
dt:
	aL = H
	goto du
ay:
	gH = -1
	nh = Fn3247(m, l0, aL, gG)
	a = m.M
	if nh == gH {
		ag = gH
		goto q
	}
	goto J
dC:
	if aL == 0 {
		goto J
	}
	gG = di
	goto ay
dv:
	di = Fn3319(m, aJ, 0, H)
	a = m.M
	if uint32(dh) < uint32(di) {
		goto dC
	}
	gF = di
	goto dw
dx:
	aN = aM
	goto dy
dA:
	gJ = -1
	nk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = l0 + 20
	nl = *(*int32)(unsafe.Add(a, uint32(dj)))
	nm = Fn3329(m, nk, nl, aN, 32)
	a = m.M
	if nm == gJ {
		ag = gJ
		goto q
	}
	nn = *(*int32)(unsafe.Add(a, uint32(dj)))
	gK = nn + aN
	*(*int32)(unsafe.Add(a, uint32(dj))) = gK
	gL = gK
	goto dB
cp:
	nw = Fn9540(m, bP)
	a = m.M
	dm = nw
	dn = 0
	goto ct
cr:
	gU = dl + 12
	goto cs
cu:
	gW = 0
	aP = Fn3308(m, bP, dm, gW, 16913575, dn)
	a = m.M
	if aP == gW {
		aQ = gV
		goto C
	}
	do = Fn3327(m, l0, aP, d, -1, k)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gX {
		aQ = do
		goto C
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gY
	if gY != 0 {
		aQ = do
		goto C
	}
	Fn2323(m, aP)
	a = m.M
	aQ = do
	goto C
ar:
	if c < aR {
		goto dD
	}
	g3 = aR
dE:
	if c == -1 {
		goto dF
	}
	I = g3
dG:
	g4 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	if g4&64 != 0 {
		g9 = 127
		goto dH
	}
	g5 = 2
	g6 = int32(uint32(g4)>>(uint(g5)%32)) & 7
	if g6 == g5 {
		goto dI
	}
	g7 = 1114111
dJ:
	if g6 == 1 {
		goto dK
	}
	g8 = g7
dL:
	g9 = g8
dH:
	if d < I {
		goto dM
	}
	aS = d
dN:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dq) < uint32(g9) {
		goto dO
	}
	ha = dq
dP:
	if aS == 0 {
		goto K
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	nB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if nA-nB < aS {
		hb = ha
		goto az
	}
K:
	aT = d - I
	bS = 0
	nD = base.B2i32(bS < aT)
	if bS < aT {
		goto dQ
	}
	aU = bS
dR:
	hd = k & 1
	if hd != 0 {
		goto dS
	}
	if bS < aT {
		goto dT
	}
dS:
	nE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	hg = nE
dU:
	aV = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	nK = Fn3298(m, nJ, hg, ah, aV, I, aV)
	a = m.M
	hh = l0 + 20
	nL = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = nL + I
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	if hd == aV {
		ai = aV
		goto r
	}
	if aT < 1 {
		ai = aV
		goto r
	}
	hj = -1
	nM = *(*int32)(unsafe.Add(a, uint32(l0)))
	nN = Fn3329(m, nM, hi, aU, 32)
	a = m.M
	if nN == hj {
		ai = hj
		goto r
	}
	hk = l0 + 20
	nO = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = nO + aU
	ai = 0
r:
	hl = ai
	goto cn
dD:
	g3 = c
	goto dE
dF:
	I = aR
	goto dG
dI:
	g7 = 65535
	goto dJ
dK:
	g8 = 255
	goto dL
dM:
	aS = I
	goto dN
az:
	hc = -1
	nC = Fn3247(m, l0, aS, hb)
	a = m.M
	if nC == hc {
		ai = hc
		goto r
	}
	goto K
dV:
	if aS == 0 {
		goto K
	}
	hb = dr
	goto az
dO:
	dr = Fn3319(m, ah, 0, I)
	a = m.M
	if uint32(dq) < uint32(dr) {
		goto dV
	}
	ha = dr
	goto dP
dQ:
	aU = aT
	goto dR
dT:
	he = -1
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = l0 + 20
	nG = *(*int32)(unsafe.Add(a, uint32(ds)))
	nH = Fn3329(m, nF, nG, aU, 32)
	a = m.M
	if nH == he {
		ai = he
		goto r
	}
	nI = *(*int32)(unsafe.Add(a, uint32(ds)))
	hf = nI + aU
	*(*int32)(unsafe.Add(a, uint32(ds))) = hf
	hg = hf
	goto dU
cj:
	nQ = Fn9555(m, bT)
	a = m.M
	aW = nQ
	goto I
cl:
	aX = Fn3305(m, bT, aW)
	a = m.M
	if aX == 0 {
		bU = ho
		goto L
	}
	dv = Fn3327(m, l0, aX, d, -1, k)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hp {
		bU = dv
		goto L
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hq
	if hq != 0 {
		bU = dv
		goto L
	}
	Fn2323(m, aX)
	a = m.M
	bU = dv
L:
	hr = bU
	goto cm
ch:
	aY = *(*int32)(unsafe.Add(a, uint32(v+8)))
	nT = base.B2i32(c < aY)
	if base.B2i32(c != -1)&nT != 0 {
		goto aA
	}
	if aY < d {
		goto aA
	}
	nU = Fn3254(m, l0, v)
	a = m.M
	hL = nU
dW:
	hM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hM {
		goto aB
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hN
	if hN != 0 {
		goto aB
	}
	Fn2323(m, v)
	a = m.M
aB:
	hO = -1
	if hL != hO {
		l = e
		goto c
	}
	h = hO
	goto b
aA:
	if c < aY {
		goto dX
	}
	ht = aY
dY:
	if c == -1 {
		goto dZ
	}
	J = ht
d0:
	hu = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if hu&64 != 0 {
		hz = 127
		goto d1
	}
	hv = 2
	hw = int32(uint32(hu)>>(uint(hv)%32)) & 7
	if hw == hv {
		goto d2
	}
	hx = 1114111
d3:
	if hw == 1 {
		goto d4
	}
	hy = hx
d5:
	hz = hy
d1:
	if d < J {
		goto d6
	}
	aZ = d
d7:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dw) < uint32(hz) {
		goto d8
	}
	hA = dw
d9:
	if aZ == 0 {
		goto M
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	nW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if nV-nW < aZ {
		hB = hA
		goto aC
	}
M:
	a0 = d - J
	bV = 0
	nY = base.B2i32(bV < a0)
	if bV < a0 {
		goto ea
	}
	a1 = bV
eb:
	hD = k & 1
	if hD != 0 {
		goto ec
	}
	if bV < a0 {
		goto ed
	}
ec:
	nZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	hG = nZ
ee:
	a2 = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n5 = Fn3298(m, n4, hG, v, a2, J, a2)
	a = m.M
	hH = l0 + 20
	n6 = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = n6 + J
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	if hD == a2 {
		aj = a2
		goto s
	}
	if a0 < 1 {
		aj = a2
		goto s
	}
	hJ = -1
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n8 = Fn3329(m, n7, hI, a1, 32)
	a = m.M
	if n8 == hJ {
		aj = hJ
		goto s
	}
	hK = l0 + 20
	n9 = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = n9 + a1
	aj = 0
s:
	hL = aj
	goto dW
dX:
	ht = c
	goto dY
dZ:
	J = aY
	goto d0
d2:
	hx = 65535
	goto d3
d4:
	hy = 255
	goto d5
d6:
	aZ = J
	goto d7
aC:
	hC = -1
	nX = Fn3247(m, l0, aZ, hB)
	a = m.M
	if nX == hC {
		aj = hC
		goto s
	}
	goto M
ef:
	if aZ == 0 {
		goto M
	}
	hB = dx
	goto aC
d8:
	dx = Fn3319(m, v, 0, J)
	a = m.M
	if uint32(dw) < uint32(dx) {
		goto ef
	}
	hA = dx
	goto d9
ea:
	a1 = a0
	goto eb
ed:
	hE = -1
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = l0 + 20
	n1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	n2 = Fn3329(m, n0, n1, a1, 32)
	a = m.M
	if n2 == hE {
		aj = hE
		goto s
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	hF = n3 + a1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hF
	hG = hF
	goto ee
cg:
	a3 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ob = base.B2i32(c < a3)
	if base.B2i32(c != -1)&ob != 0 {
		goto aD
	}
	if a3 < d {
		goto aD
	}
	oc = Fn3254(m, l0, w)
	a = m.M
	h8 = oc
eg:
	h9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h9 {
		goto aE
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ia
	if ia != 0 {
		goto aE
	}
	Fn2323(m, w)
	a = m.M
aE:
	ib = -1
	if h8 != ib {
		l = e
		goto c
	}
	h = ib
	goto b
aD:
	if c < a3 {
		goto eh
	}
	hQ = a3
ei:
	if c == -1 {
		goto ej
	}
	K = hQ
ek:
	hR = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if hR&64 != 0 {
		hW = 127
		goto el
	}
	hS = 2
	hT = int32(uint32(hR)>>(uint(hS)%32)) & 7
	if hT == hS {
		goto em
	}
	hU = 1114111
en:
	if hT == 1 {
		goto eo
	}
	hV = hU
ep:
	hW = hV
el:
	if d < K {
		goto eq
	}
	a4 = d
er:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dz) < uint32(hW) {
		goto es
	}
	hX = dz
et:
	if a4 == 0 {
		goto N
	}
	od = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	oe = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if od-oe < a4 {
		hY = hX
		goto aF
	}
N:
	a5 = d - K
	bW = 0
	og = base.B2i32(bW < a5)
	if bW < a5 {
		goto eu
	}
	a6 = bW
ev:
	h0 = k & 1
	if h0 != 0 {
		goto ew
	}
	if bW < a5 {
		goto ex
	}
ew:
	oh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h3 = oh
ey:
	a7 = 0
	om = *(*int32)(unsafe.Add(a, uint32(l0)))
	on = Fn3298(m, om, h3, w, a7, K, a7)
	a = m.M
	h4 = l0 + 20
	oo = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = oo + K
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	if h0 == a7 {
		ak = a7
		goto t
	}
	if a5 < 1 {
		ak = a7
		goto t
	}
	h6 = -1
	op = *(*int32)(unsafe.Add(a, uint32(l0)))
	oq = Fn3329(m, op, h5, a6, 32)
	a = m.M
	if oq == h6 {
		ak = h6
		goto t
	}
	h7 = l0 + 20
	or = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = or + a6
	ak = 0
t:
	h8 = ak
	goto eg
eh:
	hQ = c
	goto ei
ej:
	K = a3
	goto ek
em:
	hU = 65535
	goto en
eo:
	hV = 255
	goto ep
eq:
	a4 = K
	goto er
aF:
	hZ = -1
	of = Fn3247(m, l0, a4, hY)
	a = m.M
	if of == hZ {
		ak = hZ
		goto t
	}
	goto N
ez:
	if a4 == 0 {
		goto N
	}
	hY = dA
	goto aF
es:
	dA = Fn3319(m, w, 0, K)
	a = m.M
	if uint32(dz) < uint32(dA) {
		goto ez
	}
	hX = dA
	goto et
eu:
	a6 = a5
	goto ev
ex:
	h1 = -1
	oi = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = l0 + 20
	oj = *(*int32)(unsafe.Add(a, uint32(dB)))
	ok = Fn3329(m, oi, oj, a6, 32)
	a = m.M
	if ok == h1 {
		ak = h1
		goto t
	}
	ol = *(*int32)(unsafe.Add(a, uint32(dB)))
	h2 = ol + a6
	*(*int32)(unsafe.Add(a, uint32(dB))) = h2
	h3 = h2
	goto ey
cf:
	a9 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ov = base.B2i32(c < a9)
	if base.B2i32(c != -1)&ov != 0 {
		goto aG
	}
	if a9 < d {
		goto aG
	}
	ow = Fn3254(m, l0, q)
	a = m.M
	iA = ow
eA:
	iB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iB {
		goto aH
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iC
	if iC != 0 {
		goto aH
	}
	Fn2323(m, q)
	a = m.M
aH:
	iD = -1
	if iA != iD {
		l = e
		goto c
	}
	h = iD
	goto b
n:
	q = a8
	goto ce
cd:
	al = Fn3367(m, L, 16913536)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < id {
		goto aI
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ie
	if ie != 0 {
		goto aI
	}
	Fn2323(m, L)
	a = m.M
aI:
	if al == 0 {
		a8 = dC
		goto n
	}
	ou = *(*int32)(unsafe.Add(a, uint32(al+8)))
	dD = Fn3342(m, al+16, ou, 0)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ig {
		a8 = dD
		goto n
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ih
	if ih != 0 {
		a8 = dD
		goto n
	}
	Fn2323(m, al)
	a = m.M
	a8 = dD
	goto n
aG:
	if c < a9 {
		goto eB
	}
	ii = a9
eC:
	if c == -1 {
		goto eD
	}
	N = ii
eE:
	ij = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if ij&64 != 0 {
		io = 127
		goto eF
	}
	ik = 2
	il = int32(uint32(ij)>>(uint(ik)%32)) & 7
	if il == ik {
		goto eG
	}
	im = 1114111
eH:
	if il == 1 {
		goto eI
	}
	in = im
eJ:
	io = in
eF:
	if d < N {
		goto eK
	}
	ba = d
eL:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dE) < uint32(io) {
		goto eM
	}
	ip = dE
eN:
	if ba == 0 {
		goto O
	}
	ox = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	oy = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ox-oy < ba {
		iq = ip
		goto aJ
	}
O:
	bb = d - N
	bX = 0
	oA = base.B2i32(bX < bb)
	if bX < bb {
		goto eO
	}
	bc = bX
eP:
	is = k & 1
	if is != 0 {
		goto eQ
	}
	if bX < bb {
		goto eR
	}
eQ:
	oB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	iv = oB
eS:
	bd = 0
	oG = *(*int32)(unsafe.Add(a, uint32(l0)))
	oH = Fn3298(m, oG, iv, q, bd, N, bd)
	a = m.M
	iw = l0 + 20
	oI = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = oI + N
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	if is == bd {
		am = bd
		goto u
	}
	if bb < 1 {
		am = bd
		goto u
	}
	iy = -1
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	oK = Fn3329(m, oJ, ix, bc, 32)
	a = m.M
	if oK == iy {
		am = iy
		goto u
	}
	iz = l0 + 20
	oL = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = oL + bc
	am = 0
u:
	iA = am
	goto eA
eB:
	ii = c
	goto eC
eD:
	N = a9
	goto eE
eG:
	im = 65535
	goto eH
eI:
	in = 255
	goto eJ
eK:
	ba = N
	goto eL
aJ:
	ir = -1
	oz = Fn3247(m, l0, ba, iq)
	a = m.M
	if oz == ir {
		am = ir
		goto u
	}
	goto O
eT:
	if ba == 0 {
		goto O
	}
	iq = dF
	goto aJ
eM:
	dF = Fn3319(m, q, 0, N)
	a = m.M
	if uint32(dE) < uint32(dF) {
		goto eT
	}
	ip = dF
	goto eN
eO:
	bc = bb
	goto eP
eR:
	it = -1
	oC = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = l0 + 20
	oD = *(*int32)(unsafe.Add(a, uint32(dG)))
	oE = Fn3329(m, oC, oD, bc, 32)
	a = m.M
	if oE == it {
		am = it
		goto u
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dG)))
	iu = oF + bc
	*(*int32)(unsafe.Add(a, uint32(dG))) = iu
	iv = iu
	goto eS
b9:
	oW = Fn2858(m, r, 46)
	a = m.M
	s = oW
	goto cb
ca:
	n = *(*int32)(unsafe.Add(a, uint32(r+440)))
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iH + 1
eU:
	x = Fn2859(m, r)
	a = m.M
	if x != 0 {
		goto eV
	}
	dH = 0
	iI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iI {
		ao = dH
		goto m
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iJ
	if iJ == 0 {
		iP = dH
		goto aK
	}
	ao = dH
	goto m
aK:
	Fn2323(m, n)
	a = m.M
	ao = iP
	goto m
eV:
	oR = *(*int32)(unsafe.Add(a, uint32(x+4)))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(oR+87))))
	if oS&16 == 0 {
		goto P
	}
	oT = Fn3440(m, x, 19707264)
	a = m.M
	if oT != 0 {
		goto P
	}
	oU = Fn3440(m, x, 19701904)
	a = m.M
	if oU != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 58
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	oV = Fn3330(m, 16946405, an)
	a = m.M
	be = oV
aL:
	iL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iL {
		goto aM
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iM
	if iM != 0 {
		goto aM
	}
	Fn2323(m, x)
	a = m.M
aM:
	iN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iN {
		ao = be
		goto m
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iO
	if iO != 0 {
		ao = be
		goto m
	}
	iP = be
	goto aK
P:
	iK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iK {
		be = n
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iK + 1
	be = n
	goto aL
cc:
	bf = *(*int32)(unsafe.Add(a, uint32(s+8)))
	oX = base.B2i32(c < bf)
	if base.B2i32(c != -1)&oX != 0 {
		goto aN
	}
	if bf < d {
		goto aN
	}
	oY = Fn3254(m, l0, s)
	a = m.M
	ja = oY
eW:
	jb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jb {
		goto aO
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jc
	if jc != 0 {
		goto aO
	}
	Fn2323(m, s)
	a = m.M
aO:
	jd = -1
	if ja != jd {
		l = e
		goto c
	}
	h = jd
	goto b
aN:
	if c < bf {
		goto eX
	}
	iS = bf
eY:
	if c == -1 {
		goto eZ
	}
	O = iS
e0:
	iT = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if iT&64 != 0 {
		iY = 127
		goto e1
	}
	iU = 2
	iV = int32(uint32(iT)>>(uint(iU)%32)) & 7
	if iV == iU {
		goto e2
	}
	iW = 1114111
e3:
	if iV == 1 {
		goto e4
	}
	iX = iW
e5:
	iY = iX
e1:
	if d < O {
		goto e6
	}
	bg = d
e7:
	dI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dI) < uint32(iY) {
		goto e8
	}
	iZ = dI
e9:
	if bg == 0 {
		goto Q
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if oZ-o0 < bg {
		i0 = iZ
		goto aP
	}
Q:
	bh = d - O
	bY = 0
	o2 = base.B2i32(bY < bh)
	if bY < bh {
		goto fa
	}
	bi = bY
fb:
	i2 = k & 1
	if i2 != 0 {
		goto fc
	}
	if bY < bh {
		goto fd
	}
fc:
	o3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i5 = o3
fe:
	bj = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o9 = Fn3298(m, o8, i5, s, bj, O, bj)
	a = m.M
	i6 = l0 + 20
	pa = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = pa + O
	*(*int32)(unsafe.Add(a, uint32(i6))) = i7
	if i2 == bj {
		ap = bj
		goto v
	}
	if bh < 1 {
		ap = bj
		goto v
	}
	i8 = -1
	pb = *(*int32)(unsafe.Add(a, uint32(l0)))
	pc = Fn3329(m, pb, i7, bi, 32)
	a = m.M
	if pc == i8 {
		ap = i8
		goto v
	}
	i9 = l0 + 20
	pd = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = pd + bi
	ap = 0
v:
	ja = ap
	goto eW
eX:
	iS = c
	goto eY
eZ:
	O = bf
	goto e0
e2:
	iW = 65535
	goto e3
e4:
	iX = 255
	goto e5
e6:
	bg = O
	goto e7
aP:
	i1 = -1
	o1 = Fn3247(m, l0, bg, i0)
	a = m.M
	if o1 == i1 {
		ap = i1
		goto v
	}
	goto Q
ff:
	if bg == 0 {
		goto Q
	}
	i0 = dJ
	goto aP
e8:
	dJ = Fn3319(m, s, 0, O)
	a = m.M
	if uint32(dI) < uint32(dJ) {
		goto ff
	}
	iZ = dJ
	goto e9
fa:
	bi = bh
	goto fb
fd:
	i3 = -1
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = l0 + 20
	o5 = *(*int32)(unsafe.Add(a, uint32(dK)))
	o6 = Fn3329(m, o4, o5, bi, 32)
	a = m.M
	if o6 == i3 {
		ap = i3
		goto v
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	i4 = o7 + bi
	*(*int32)(unsafe.Add(a, uint32(dK))) = i4
	i5 = i4
	goto fe
b7:
	if k&8 == 0 {
		goto fg
	}
	ph = m.G0
	ar = ph - 16
	m.G0 = ar
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+85))))
	if pi&2 != 0 {
		goto fh
	}
	pj = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	pk = Fn3310(m, pj)
	a = m.M
	as = pk
w:
	m.G0 = ar + 16
	t = as
fi:
	if t != 0 {
		goto fj
	}
	h = -1
	goto b
fg:
	pq = Fn2858(m, aq, 46)
	a = m.M
	t = pq
	goto fi
fh:
	o = *(*int32)(unsafe.Add(a, uint32(aq+440)))
	jg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jg {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jg + 1
fk:
	y = Fn2859(m, aq)
	a = m.M
	if y != 0 {
		goto fl
	}
	dL = 0
	jh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jh {
		as = dL
		goto w
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ji
	if ji == 0 {
		jo = dL
		goto aQ
	}
	as = dL
	goto w
aQ:
	Fn2323(m, o)
	a = m.M
	as = jo
	goto w
fl:
	pl = *(*int32)(unsafe.Add(a, uint32(y+4)))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(pl+87))))
	if pm&16 == 0 {
		goto R
	}
	pn = Fn3440(m, y, 19707264)
	a = m.M
	if pn != 0 {
		goto R
	}
	po = Fn3440(m, y, 19701904)
	a = m.M
	if po != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 58
	*(*int32)(unsafe.Add(a, uint32(ar))) = y
	pp = Fn3330(m, 16946405, ar)
	a = m.M
	bk = pp
aR:
	jk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jk {
		goto aS
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jl
	if jl != 0 {
		goto aS
	}
	Fn2323(m, y)
	a = m.M
aS:
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jm {
		as = bk
		goto w
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jn
	if jn != 0 {
		as = bk
		goto w
	}
	jo = bk
	goto aQ
R:
	jj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jj {
		bk = o
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jj + 1
	bk = o
	goto aR
fj:
	bl = *(*int32)(unsafe.Add(a, uint32(t+8)))
	pr = base.B2i32(c < bl)
	if base.B2i32(c != -1)&pr != 0 {
		goto aT
	}
	if bl < d {
		goto aT
	}
	ps = Fn3254(m, l0, t)
	a = m.M
	jH = ps
fm:
	jI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jI {
		goto aU
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jJ
	if jJ != 0 {
		goto aU
	}
	Fn2323(m, t)
	a = m.M
aU:
	jK = -1
	if jH != jK {
		l = e
		goto c
	}
	h = jK
	goto b
aT:
	if c < bl {
		goto fn
	}
	jp = bl
fo:
	if c == -1 {
		goto fp
	}
	P = jp
fq:
	jq = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if jq&64 != 0 {
		jv = 127
		goto fr
	}
	jr = 2
	js = int32(uint32(jq)>>(uint(jr)%32)) & 7
	if js == jr {
		goto fs
	}
	jt = 1114111
ft:
	if js == 1 {
		goto fu
	}
	ju = jt
fv:
	jv = ju
fr:
	if d < P {
		goto fw
	}
	bm = d
fx:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dM) < uint32(jv) {
		goto fy
	}
	jw = dM
fz:
	if bm == 0 {
		goto S
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	pu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if pt-pu < bm {
		jx = jw
		goto aV
	}
S:
	bn = d - P
	bZ = 0
	pw = base.B2i32(bZ < bn)
	if bZ < bn {
		goto fA
	}
	bo = bZ
fB:
	jz = k & 1
	if jz != 0 {
		goto fC
	}
	if bZ < bn {
		goto fD
	}
fC:
	px = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	jC = px
fE:
	bp = 0
	pC = *(*int32)(unsafe.Add(a, uint32(l0)))
	pD = Fn3298(m, pC, jC, t, bp, P, bp)
	a = m.M
	jD = l0 + 20
	pE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = pE + P
	*(*int32)(unsafe.Add(a, uint32(jD))) = jE
	if jz == bp {
		at = bp
		goto x
	}
	if bn < 1 {
		at = bp
		goto x
	}
	jF = -1
	pF = *(*int32)(unsafe.Add(a, uint32(l0)))
	pG = Fn3329(m, pF, jE, bo, 32)
	a = m.M
	if pG == jF {
		at = jF
		goto x
	}
	jG = l0 + 20
	pH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = pH + bo
	at = 0
x:
	jH = at
	goto fm
fn:
	jp = c
	goto fo
fp:
	P = bl
	goto fq
fs:
	jt = 65535
	goto ft
fu:
	ju = 255
	goto fv
fw:
	bm = P
	goto fx
aV:
	jy = -1
	pv = Fn3247(m, l0, bm, jx)
	a = m.M
	if pv == jy {
		at = jy
		goto x
	}
	goto S
fF:
	if bm == 0 {
		goto S
	}
	jx = dN
	goto aV
fy:
	dN = Fn3319(m, t, 0, P)
	a = m.M
	if uint32(dM) < uint32(dN) {
		goto fF
	}
	jw = dN
	goto fz
fA:
	bo = bn
	goto fB
fD:
	jA = -1
	py = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = l0 + 20
	pz = *(*int32)(unsafe.Add(a, uint32(dO)))
	pA = Fn3329(m, py, pz, bo, 32)
	a = m.M
	if pA == jA {
		at = jA
		goto x
	}
	pB = *(*int32)(unsafe.Add(a, uint32(dO)))
	jB = pB + bo
	*(*int32)(unsafe.Add(a, uint32(dO))) = jB
	jC = jB
	goto fE
b2:
	pJ = Fn9555(m, b0)
	a = m.M
	bq = pJ
	goto H
b4:
	br = Fn3305(m, b0, bq)
	a = m.M
	if br == 0 {
		b1 = jQ
		goto T
	}
	dR = Fn3327(m, l0, br, d, -1, k)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jR {
		b1 = dR
		goto T
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jS
	if jS != 0 {
		b1 = dR
		goto T
	}
	Fn2323(m, br)
	a = m.M
	b1 = dR
T:
	jT = b1
	goto b5
y:
	j4 = bs - i
	goto bB
l:
	jV = au + -5
	jW = au + -4
fG:
	jX = 4
	jY = jV + jX
	dT = jW + jX
	jZ = *(*int32)(unsafe.Add(a, uint32(dT)))
	j0 = -2139062144
	if (16843008-jZ|jZ)&j0 == j0 {
		jV = jY
		jW = dT
		goto fG
	}
	j1 = jY
	dU = dT
fH:
	j2 = 1
	j3 = j1 + j2
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if pP != 0 {
		j1 = j3
		dU = dU + j2
		goto fH
	}
	bs = j3
	goto y
bA:
	b2 = i + 1
	if b2&3 == 0 {
		au = b2
		goto l
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if pM == 0 {
		bs = b2
		goto y
	}
	b3 = i + 2
	if b3&3 == 0 {
		au = b3
		goto l
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if pN == 0 {
		bs = b3
		goto y
	}
	jU = 3
	b4 = i + jU
	if b4&jU == 0 {
		au = b4
		goto l
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if pO == 0 {
		bs = b4
		goto y
	}
	dS = i + 4
	if dS&3 != 0 {
		bs = dS
		goto y
	}
	au = dS
	goto l
bz:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+520))
	j8 = (pV + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = j8 + 8
	bC = *(*int64)(unsafe.Add(a, uint32(j8)))
	switch j7 {
	case 0:
		goto fI
	default:
	case 23:
		goto fJ
	case 29:
		goto fK
	case 32:
		goto fL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	kh = b + 192
	p4 = m.G0
	ki = 16
	d0 = p4 - ki
	m.G0 = d0
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = kh
	p5 = Fn9518(m, b+528, 16922194, kh)
	a = m.M
	m.G0 = d0 + ki
	g = p5
	f = Q
	goto a
fI:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	kf = b + 256
	p2 = m.G0
	kg = 16
	dZ = p2 - kg
	m.G0 = dZ
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = kf
	p3 = Fn9518(m, b+528, 16944988, kf)
	a = m.M
	m.G0 = dZ + kg
	g = p3
	f = Q
	goto a
fL:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	kd = b + 240
	p0 = m.G0
	ke = 16
	dY = p0 - ke
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = kd
	p1 = Fn9518(m, b+528, 16781515, kd)
	a = m.M
	m.G0 = dY + ke
	g = p1
	f = Q
	goto a
fK:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	kb = b + 224
	pY = m.G0
	kc = 16
	dX = pY - kc
	m.G0 = dX
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = kb
	pZ = Fn9518(m, b+528, 16783600, kb)
	a = m.M
	m.G0 = dX + kc
	g = pZ
	f = Q
	goto a
fJ:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	j9 = b + 208
	pW = m.G0
	ka = 16
	dW = pW - ka
	m.G0 = dW
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = j9
	pX = Fn9518(m, b+528, 16851598, j9)
	a = m.M
	m.G0 = dW + ka
	g = pX
	f = Q
	goto a
be:
	d1 = c
	goto bf
bg:
	av = d
	goto bh
ab:
	p9 = Fn3247(m, l0, av, 127)
	a = m.M
	if p9 == -1 {
		goto e
	}
	goto E
bi:
	if av == 0 {
		goto E
	}
	goto ab
bj:
	d2 = kl
	goto bk
bl:
	R = bt
	goto bm
bn:
	if ko != 19646544 {
		goto U
	}
	qc = *(*int32)(unsafe.Add(a, uint32(S)))
	if qc != 1 {
		goto U
	}
	qd = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if qd != -1 {
		goto U
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S+16)))
	if bv&3 == 0 {
		goto fM
	}
U:
	qe = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, qe, 16927319)
	a = m.M
	T = -1
	goto f
fM:
	if !(-1 < bu) {
		qf = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, qf, 16906276)
		a = m.M
		T = -1
		goto f
	}
	kp = bv & 64
	if kp != 0 {
		ku = 127
		goto fN
	}
	kq = 2
	kr = int32(uint32(bv)>>(uint(kq)%32)) & 7
	if kr == kq {
		goto fO
	}
	ks = 1114111
fP:
	if kr == 1 {
		goto fQ
	}
	kt = ks
fR:
	ku = kt
fN:
	if uint32(b8) <= uint32(ku) {
		goto fS
	}
	qg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, qg, 16842603)
	a = m.M
	T = -1
	goto f
fO:
	ks = 65535
	goto fP
fQ:
	kt = 255
	goto fR
fS:
	qh = *(*int32)(unsafe.Add(a, uint32(S+8)))
	kv = qh - bu
	if kv < R {
		goto fT
	}
	z = R
fU:
	if !(1 <= z) {
		T = 0
		goto f
	}
	if bv&32 == 0 {
		goto fV
	}
	if kp != 0 {
		goto fW
	}
	kw = 28
fX:
	b9 = S + kw
fY:
	switch int32(uint32(bv)>>2)&7 + -1 {
	default:
	case 1:
		goto fZ
	case 2:
		goto f0
	case 3:
		goto f1
	}
	if z == 0 {
		goto z
	}
	base.MemoryFill(m, b9+bu, b8, z)
	T = z
	goto f
fT:
	z = kv
	goto fU
fV:
	qi = *(*int32)(unsafe.Add(a, uint32(S+28)))
	b9 = qi
	goto fY
fW:
	kw = 20
	goto fX
f0:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	T = z
	goto f
f1:
	kA = 2
	d5 = b9 + bu<<(uint(kA)%32)
	kB = d5 + z<<(uint(kA)%32)
	if uint32(kB) <= uint32(d5) {
		goto z
	}
	d6 = d5
f2:
	*(*int32)(unsafe.Add(a, uint32(d6))) = b8
	kC = d6 + 4
	if uint32(kC) < uint32(kB) {
		d6 = kC
		goto f2
	}
	goto z
fZ:
	kx = 1
	d3 = b9 + bu<<(uint(kx)%32)
	ky = d3 + z<<(uint(kx)%32)
	if uint32(ky) <= uint32(d3) {
		goto z
	}
	d4 = d3
f3:
	*(*uint16)(unsafe.Add(a, uint32(d4))) = uint16(b8)
	kz = d4 + 2
	if uint32(kz) < uint32(ky) {
		d4 = kz
		goto f3
	}
	goto z
ad:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	qo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch qo + -1 {
	case 0:
		goto f4
	case 1:
		goto f5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d7+aw<<2))) = bw
	d8 = aw
aW:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = d8 + 1
	kE = 0
	goto br
bq:
	qn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aw = qn
	goto ad
f5:
	*(*uint16)(unsafe.Add(a, uint32(d7+aw<<1))) = uint16(bw)
	d8 = aw
	goto aW
f4:
	*(*uint8)(unsafe.Add(a, uint32(d7+aw))) = uint8(bw)
	qp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d8 = qp
	goto aW
bt:
	ca = d9
	goto bu
bv:
	if kG != 19646544 {
		goto V
	}
	qr = *(*int32)(unsafe.Add(a, uint32(U)))
	if qr != 1 {
		goto V
	}
	qs = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if qs != -1 {
		goto V
	}
	by = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if by&3 == 0 {
		goto f6
	}
V:
	qt = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, qt, 16927319)
	a = m.M
	V = -1
	goto g
f6:
	if !(-1 < bx) {
		qu = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, qu, 16906276)
		a = m.M
		V = -1
		goto g
	}
	kH = by & 64
	if kH != 0 {
		kM = 127
		goto f7
	}
	kI = 2
	kJ = int32(uint32(by)>>(uint(kI)%32)) & 7
	if kJ == kI {
		goto f8
	}
	kK = 1114111
f9:
	if kJ == 1 {
		goto ga
	}
	kL = kK
gb:
	kM = kL
f7:
	if uint32(cb) <= uint32(kM) {
		goto gc
	}
	qv = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, qv, 16842603)
	a = m.M
	V = -1
	goto g
f8:
	kK = 65535
	goto f9
ga:
	kL = 255
	goto gb
gc:
	qw = *(*int32)(unsafe.Add(a, uint32(U+8)))
	kN = qw - bx
	if kN < ca {
		goto gd
	}
	A = ca
ge:
	if !(1 <= A) {
		V = 0
		goto g
	}
	if by&32 == 0 {
		goto gf
	}
	if kH != 0 {
		goto gg
	}
	kO = 28
gh:
	cc = U + kO
gi:
	switch int32(uint32(by)>>2)&7 + -1 {
	default:
	case 1:
		goto gj
	case 2:
		goto gk
	case 3:
		goto gl
	}
	if A == 0 {
		goto A
	}
	base.MemoryFill(m, cc+bx, cb, A)
	V = A
	goto g
gd:
	A = kN
	goto ge
gf:
	qx = *(*int32)(unsafe.Add(a, uint32(U+28)))
	cc = qx
	goto gi
gg:
	kO = 20
	goto gh
gk:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	V = A
	goto g
gl:
	kS = 2
	ec = cc + bx<<(uint(kS)%32)
	kT = ec + A<<(uint(kS)%32)
	if uint32(kT) <= uint32(ec) {
		goto A
	}
	ed = ec
gm:
	*(*int32)(unsafe.Add(a, uint32(ed))) = cb
	kU = ed + 4
	if uint32(kU) < uint32(kT) {
		ed = kU
		goto gm
	}
	goto A
gj:
	kP = 1
	ea = cc + bx<<(uint(kP)%32)
	kQ = ea + A<<(uint(kP)%32)
	if uint32(kQ) <= uint32(ea) {
		goto A
	}
	eb = ea
gn:
	*(*uint16)(unsafe.Add(a, uint32(eb))) = uint16(cb)
	kR = eb + 2
	if uint32(kR) < uint32(kQ) {
		eb = kR
		goto gn
	}
	goto A
bw:
	if kV != 19646544 {
		goto W
	}
	qB = *(*int32)(unsafe.Add(a, uint32(W)))
	if qB != 1 {
		goto W
	}
	qC = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if qC != -1 {
		goto W
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if bA&3 == 0 {
		goto gp
	}
W:
	qD = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, qD, 16927319)
	a = m.M
	X = -1
	goto h
gp:
	if !(-1 < bz) {
		qE = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4467(m, qE, 16906276)
		a = m.M
		X = -1
		goto h
	}
	kW = bA & 64
	if kW != 0 {
		k1 = 127
		goto gq
	}
	kX = 2
	kY = int32(uint32(bA)>>(uint(kX)%32)) & 7
	if kY == kX {
		goto gr
	}
	kZ = 1114111
gs:
	if kY == 1 {
		goto gt
	}
	k0 = kZ
gu:
	k1 = k0
gq:
	if uint32(cd) <= uint32(k1) {
		goto gv
	}
	qF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, qF, 16842603)
	a = m.M
	X = -1
	goto h
gr:
	kZ = 65535
	goto gs
gt:
	k0 = 255
	goto gu
gv:
	qG = *(*int32)(unsafe.Add(a, uint32(W+8)))
	k2 = qG - bz
	if k2 < R {
		goto gw
	}
	B = R
gx:
	if !(1 <= B) {
		X = 0
		goto h
	}
	if bA&32 == 0 {
		goto gy
	}
	if kW != 0 {
		goto gz
	}
	k3 = 28
gA:
	ce = W + k3
gB:
	switch int32(uint32(bA)>>2)&7 + -1 {
	default:
	case 1:
		goto gC
	case 2:
		goto gD
	case 3:
		goto gE
	}
	if B == 0 {
		goto i
	}
	base.MemoryFill(m, ce+bz, cd, B)
	X = B
	goto h
gw:
	B = k2
	goto gx
gy:
	qH = *(*int32)(unsafe.Add(a, uint32(W+28)))
	ce = qH
	goto gB
gz:
	k3 = 20
	goto gA
gD:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = B
	goto h
gE:
	k7 = 2
	eg = ce + bz<<(uint(k7)%32)
	k8 = eg + B<<(uint(k7)%32)
	if uint32(k8) <= uint32(eg) {
		goto i
	}
	eh = eg
gF:
	*(*int32)(unsafe.Add(a, uint32(eh))) = cd
	k9 = eh + 4
	if uint32(k9) < uint32(k8) {
		eh = k9
		goto gF
	}
	goto i
gC:
	k4 = 1
	ee = ce + bz<<(uint(k4)%32)
	k5 = ee + B<<(uint(k4)%32)
	if uint32(k5) <= uint32(ee) {
		goto i
	}
	ef = ee
gG:
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(cd)
	k6 = ef + 2
	if uint32(k6) < uint32(k5) {
		ef = k6
		goto gG
	}
	goto i
	goto i
}
func Fn3891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	gT = *(*int32)(unsafe.Add(a, uint32(cq<<3)+uint32(_consts[18])))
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
	Fn2582(m, ah)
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
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY<<3)+uint32(_consts[18]))))
	if gZ&8 == 0 {
		goto aB
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(i+36))) = g0
aB:
	g1 = *(*int32)(unsafe.Add(a, uint32(i+44)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1<<3)+uint32(_consts[18]))))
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
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4<<3)+uint32(_consts[18]))))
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
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[19]))))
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
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[19]))))
	cH = I + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 65535 < a6 {
		goto aG
	}
	cI = 1
aH:
	cJ = cI + base.B2i32(16777215 < a6) + base.B2i32(255 < a6)
	J = cF + g9 + cJ
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(a5<<3)+uint32(_consts[18]))))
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
	p = Fn2589(m, 145)
	a = m.M
	if p == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19575216
	cP = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < cP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = cP + 1
aQ:
	Fn2386(m, p)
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
	q = Fn2589(m, 49)
	a = m.M
	if q == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19575216
	cS = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < cS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = cS + 1
aU:
	Fn2386(m, q)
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
	r = Fn2589(m, 33)
	a = m.M
	if r == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19575216
	cV = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < cV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = cV + 1
aY:
	Fn2386(m, r)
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
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[19]))))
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
	hj = Fn1228(m, hi)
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
	Fn2323(m, aX)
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
	Fn2323(m, aY)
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
	Fn2323(m, aZ)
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
	cQ = Fn4493(m)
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
	Fn2323(m, aU)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV != 0 {
		goto a9
	}
	c = 0
	goto a
aT:
	cT = Fn4493(m)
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
	Fn2323(m, E)
	a = m.M
	goto e
aX:
	cW = Fn4493(m)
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
	hy = *(*int32)(unsafe.Add(a, uint32(bi<<3)+uint32(_consts[18])))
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
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[19]))))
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
	hK = Fn3892(m, b+68, b, dD)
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
	hN = Fn3893(m, b+68, bu, aC, hM, bt, bv)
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
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+uint32(_consts[19]))))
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
	hW = Fn3893(m, b+68, by, dN, hV, bx, bz)
	a = m.M
	if hW < 0 {
		c = dP
		goto a
	}
Q:
	j = b + 76
	hX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dQ = Fn816(m, j, hX)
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
	Fn2323(m, bB)
	a = m.M
s:
	if dQ < 0 {
		c = 0
		goto a
	}
	dT = 0
	hY = *(*int32)(unsafe.Add(a, uint32(j)))
	t = Fn4236(m, l1, hY, dT)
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
	d5 = Fn816(m, k, h0)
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
	Fn2323(m, bF)
	a = m.M
t:
	if d5 < 0 {
		c = 0
		goto a
	}
	d8 = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(k)))
	u = Fn4236(m, l1, h1, d8)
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
	ek = Fn816(m, bJ, h3<<1)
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
	Fn2323(m, bK)
	a = m.M
u:
	if ek < 0 {
		c = 0
		goto a
	}
	en = 0
	V = b + 68
	h4 = *(*int32)(unsafe.Add(a, uint32(V)))
	v = Fn4236(m, l1, h4, en)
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
	d = 19731580
v:
	if d == 0 {
		goto w
	}
	ic = Fn1938(m, bO, b+236, b+96, b+176, 0)
	a = m.M
	if ic == 0 {
		goto R
	}
bu:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if Z != 0 {
		goto bv
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, d)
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
	Fn2323(m, aS)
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
	Fn2323(m, aT)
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
	Fn2323(m, n)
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
	c8 = Fn816(m, be, bd<<1)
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
	Fn2323(m, bf)
	a = m.M
z:
	if c8 < 0 {
		c = 0
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hk = *(*int32)(unsafe.Add(a, uint32(c1)))
	dc = *(*int32)(unsafe.Add(a, uint32(bb)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[19]))))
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
	hB = Fn3892(m, b+68, b+32, dy)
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
	hA = Fn3892(m, b+68, b+48, 8)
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
	hJ = Fn3892(m, b+68, b+16, 8)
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
	if hZ != 19637168 {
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
	Fn2323(m, bC)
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
	Fn2323(m, d3)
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
	if h2 != 19637168 {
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
	Fn2323(m, bG)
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
	Fn2323(m, ei)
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
	if h5 != 19637168 {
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
	Fn2323(m, bL)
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
	Fn2323(m, ex)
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
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto v
	}
	if 20 < uint32(w) {
		goto bP
	}
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = h7 + w<<3
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	if aF == h6 {
		goto ae
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8]))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9]))) = h9 + -1
	Fn2386(m, aF)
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
	eC = *(*int32)(unsafe.Add(a, _consts[7]))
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
	eA = Fn4493(m)
	a = m.M
	if eA != 0 {
		Y = eA
		goto bR
	}
	goto af
ae:
	ez = Fn4590(m, 19637168, w)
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
	x = Fn4236(m, l1, io, bU)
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
	Fn2323(m, aR)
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
	in = Fn1938(m, bO, b+236, b+96, b+176, 0)
	a = m.M
	if in != 0 {
		goto bu
	}
	goto R
bv:
	id = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id+87))))
	if ie&1 == 0 {
		ig = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4467(m, ig, 16928100)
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
	ik = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ik, 16800745)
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
	Fn4503(m, 16937432, 3284)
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
	y = Fn4236(m, l1, iv, bZ)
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
	if ip != 19637168 {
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
	Fn2323(m, bV)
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
	Fn2323(m, e5)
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
	iu = Fn2802(m, is, it)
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
	e = 19731580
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
	iG = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, iG, 16883995)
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
	iT = Fn1938(m, iS, b+228, b+236, b+232, 0)
	a = m.M
	if iT == 0 {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	iV = m.G0
	aM = iV - 16
	m.G0 = aM
	iW = Fn1789(m, iU, aM+12)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if iX == 0 {
		aN = iW
		goto ce
	}
	iY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, iY, 16788227)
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
	if b7 == 19614240 {
		goto D
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b7+84)))
	if i3&536870912 != 0 {
		goto D
	}
	i4 = Fn2866(m, b7, 19614240)
	a = m.M
	if i4 != 0 {
		goto D
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	b8 = -1
ch:
	if b8 < 0 {
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b9 = *(*int32)(unsafe.Add(a, uint32(fJ+4)))
	if b9 == 19614240 {
		goto E
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b9+84)))
	if i7&536870912 != 0 {
		goto E
	}
	i8 = Fn2866(m, b9, 19614240)
	a = m.M
	if i8 != 0 {
		goto E
	}
	Fn4503(m, 16937485, 5251)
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
	je = Fn1938(m, jd, b+228, b+236, b+232, cc)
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
	if ce == 19614240 {
		goto F
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ce+84)))
	if jg&536870912 != 0 {
		goto F
	}
	jh = Fn2866(m, ce, 19614240)
	a = m.M
	if jh != 0 {
		goto F
	}
	Fn4503(m, 16937485, 5251)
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
	js = Fn1938(m, jr, b+228, b+236, b+232, f2)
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
	ju = Fn1938(m, jt, b+228, b+236, b+232, f5)
	a = m.M
	if ju == 0 {
		goto ct
	}
cu:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	jw = m.G0
	aP = jw - 16
	m.G0 = aP
	jx = Fn1789(m, jv, aP+12)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if jy == 0 {
		cj = jx
		goto cv
	}
	jz = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, jz, 16788227)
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
	jE = Fn1938(m, jD, b+228, b+236, b+232, 0)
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
	jL = Fn981(m, b+96)
	a = m.M
	if jL < gg {
		aQ = gg
		goto G
	}
	gh = 0
	af = b + 164
	jM = *(*int32)(unsafe.Add(a, uint32(af)))
	A = Fn4236(m, l1, jM, gh)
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
	jP = Fn983(m, b+96)
	a = m.M
	aQ = jP
G:
	g = aQ
	h = f
	goto d
b3:
	iw = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if iw != 19637168 {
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
	Fn2323(m, b0)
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
	Fn2323(m, fh)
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
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto B
	}
	if 20 < uint32(l5) {
		goto cF
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = iA + l5<<3
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[8])))
	if aK == iz {
		goto al
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[8]))) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9]))) = iC + -1
	Fn2386(m, aK)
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
	fn = *(*int32)(unsafe.Add(a, _consts[7]))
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
	fl = Fn4493(m)
	a = m.M
	if fl != 0 {
		ae = fl
		goto cH
	}
	goto am
al:
	fk = Fn4590(m, 19637168, l5)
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
		f = 19690960
		goto C
	}
	if !(uint32(l5) < 2147483631) {
		iH = 0
		iI = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, iI, 16905618)
		a = m.M
		f = iH
		goto C
	}
	z = Fn2589(m, l5+17)
	a = m.M
	if z == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 19575216
	fv = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < fv {
		goto cL
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = fv + 1
cL:
	Fn2386(m, z)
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
	fw = Fn4493(m)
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
	i5 = Fn1989(m, fI, i2)
	a = m.M
	b8 = i5
	goto ch
E:
	i9 = Fn1989(m, fJ, i6)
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
	ji = Fn1989(m, fV, jf)
	a = m.M
	cf = ji
	goto cq
cr:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	jk = m.G0
	aO = jk - 16
	m.G0 = aO
	jl = Fn1789(m, jj, aO+12)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if jm == 0 {
		cg = jl
		goto cO
	}
	jn = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, jn, 16788227)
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
	if jN != 19637168 {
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
	Fn2323(m, cl)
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
	Fn2323(m, gs)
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
	Fn2323(m, aV)
	a = m.M
	c = aW
	goto a
}
func Fn3913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, Y, s, Z, t, aa, u, v, ab, w, e, ac, k, l, x, y int32
	var z, A, c, B, C, D, E, o, F, G, H, p, I, J, K, ad int32
	var ae, q, L, r, N, h, af, O, ag, P, ah, Q, R, ai, S, i int32
	var j, T, U, f, aj, n, V, ak, al, W, am, an, ao, b, X, d int32
	_ = aj
	g = 0
	if l0 == g {
		e = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 0 {
		e = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z != 25 {
		e = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa != 22 {
		e = g
		goto b
	}
	u = 4
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	ab = *(*int32)(unsafe.Add(a, uint32(v+u)))
	if ab == 19646544 {
		goto g
	}
	w = 0
h:
	e = w
b:
	if e == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ac < 2 {
		goto e
	}
	k = 0
	if l0 == k {
		d = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 1 {
		goto i
	}
	x = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y+32)))
	A = *(*int32)(unsafe.Add(a, uint32(y+36)))
	c = Fn5197(m, l1, 48)
	a = m.M
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 26
	*(*int32)(unsafe.Add(a, uint32(c+44))) = A + 4
	*(*int32)(unsafe.Add(a, uint32(c+40))) = z
	*(*int32)(unsafe.Add(a, uint32(c+36))) = A
	*(*int32)(unsafe.Add(a, uint32(c+32))) = z
j:
	if c == 0 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	o = 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F < 1 {
		r = o
		goto d
	}
	G = F
	H = o
l:
	p = l0 + 8
	I = 0
	J = G
m:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if K == 0 {
		q = J
		goto f
	}
	ad = Fn3914(m, K, l1, l2)
	a = m.M
	if ad != 0 {
		goto n
	}
	return 0
a:
	return d
d:
	N = 1
	if r != 0 {
		d = N
		goto a
	}
	h = 0
	if l0 == h {
		i = h
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		i = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if ag != 25 {
		i = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if ah != 22 {
		i = h
		goto c
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	ai = *(*int32)(unsafe.Add(a, uint32(R+Q)))
	if ai == 19646544 {
		goto o
	}
	S = 0
p:
	i = S
c:
	if i == 0 {
		d = N
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = 0
	U = 12
	f = Fn5197(m, l1, U)
	a = m.M
	if f != 0 {
		goto q
	}
	aj = Fn4493(m)
	a = m.M
	n = 0
r:
	if n == 0 {
		d = T
		goto a
	}
	V = j + 4
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(j+32)))
	W = 36
	am = *(*int32)(unsafe.Add(a, uint32(j+W)))
	an = *(*int32)(unsafe.Add(a, uint32(j+40)))
	ao = *(*int32)(unsafe.Add(a, uint32(j+44)))
	b = Fn5197(m, l1, W)
	a = m.M
	if b == 0 {
		goto s
	}
	X = 20
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+28))) = an
	*(*int32)(unsafe.Add(a, uint32(b+24))) = am
	*(*int32)(unsafe.Add(a, uint32(b+X))) = al
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
s:
	if b == 0 {
		d = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b
	d = 1
	goto a
e:
	D = 0
	E = base.B2i32(e != D)
	if l0 == D {
		r = E
		goto d
	}
	o = E
	goto k
g:
	w = v
	goto h
i:
	if l < 1 {
		d = k
		goto a
	}
	B = l<<2 + -4
	if B == 0 {
		goto t
	}
	base.MemoryCopy(m, l0+8, l0+12, B)
t:
	C = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	G = C
	H = 0
	goto l
u:
	r = H
	goto d
f:
	L = I + 1
	if L < q {
		p = p + 4
		I = L
		J = q
		goto m
	}
	goto u
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = ae
	goto f
o:
	S = R
	goto p
q:
	base.MemoryFill(m, f, int32(0), U)
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	n = f
	goto r
}
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, cy, hu, d, n, cz, hv, K, cA, hw, hx, hy, hz, hA, aH, hB int32
	var hC, cB, hD, hE, L, cC, cD, aI, cE, o, hF, cF, hG, cG, hH, cH int32
	var hI, cI, hJ, v, hK, aJ, cJ, hL, hM, k, cK, cL, aK, hN, hO, hP int32
	var aL, cM, hQ, aM, cN, e, cO, hR, N, O, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, aN, cY, cZ, c0, aO, c1, c2, c3, hS, hT, aP, c4, aQ int32
	var c5, hU, w, aR, aS, c6, hV, hW, hX, hY, hZ, c7, h, c8, c9, h0 int32
	var P, da, db, aT, dc, dd, h1, h2, aU, de, h3, df, h4, Q, dg, dh int32
	var aV, di, p, h5, dj, h6, dk, h7, dl, h8, dm, h9, x, ia, aW, dn int32
	var ib, ic, l, do, dp, aX, id, ie, ig, aY, dq, ih, aZ, dr, f, ds int32
	var ii, R, S, dt, du, dv, dw, dx, dy, dz, dA, dB, a0, dC, dD, dE int32
	var a1, dF, dG, dH, ij, ik, a2, dI, a3, dJ, il, y, a4, a5, dK, im int32
	var in, io, ip, iq, dL, i, dM, dN, ir, T, dO, dP, a6, dQ, dR, is int32
	var it, a7, dS, iu, dT, iv, U, dU, dV, a8, dW, q, iw, dX, ix, dY int32
	var iy, dZ, iz, d0, iA, z, iB, a9, d1, V, d2, d3, ba, d4, d5, iC int32
	var iD, bb, d6, W, d7, d8, bc, d9, ea, iE, iF, iG, bd, eb, g, ec int32
	var iH, X, Y, ed, ee, ef, eg, eh, ei, ej, ek, el, be, em, en, eo int32
	var bf, ep, eq, er, iI, iJ, bg, es, bh, et, iK, A, bi, bj, eu, iL int32
	var iM, iN, iO, iP, ev, j, ew, Z, ex, ey, bk, ez, eA, iQ, iR, bl int32
	var eB, iS, aa, iT, eC, eD, eE, iU, eF, iV, eG, iW, B, bm, iX, iY int32
	var iZ, i0, i1, i2, i3, eH, eI, r, eJ, i4, ab, eK, eL, bn, eM, eN int32
	var i5, i6, bo, eO, ac, eP, eQ, bp, eR, eS, i7, i8, bq, eT, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, eU, jk, jl, jm, ad, eV, eW int32
	var br, eX, s, jn, eY, jo, eZ, jp, e0, jq, e1, jr, C, js, bs, e2 int32
	var jt, ju, jv, jw, jx, jy, D, e3, e4, bt, jz, jA, jB, bu, e5, jC int32
	var bv, e6, ae, e7, bw, e8, e9, fa, jD, jE, bx, fb, fc, jF, af, fd int32
	var fe, by, ff, fg, jG, jH, bz, fh, jI, jJ, jK, jL, E, fi, fj, bA int32
	var jM, jN, jO, bB, fk, jP, bC, fl, ag, fm, bD, fn, fo, fp, jQ, jR int32
	var bE, fq, fr, jS, ah, fs, ft, bF, fu, fv, jT, jU, bG, fw, jV, jW int32
	var F, fx, fy, bH, jX, jY, jZ, bI, fz, j0, bJ, fA, ai, fB, bK, fC int32
	var fD, fE, j1, j2, bL, fF, fG, j3, aj, fH, fI, bM, fJ, fK, j4, j5 int32
	var bN, fL, j6, j7, ak, fM, bO, fN, fO, fP, j8, j9, bP, fQ, al, fR int32
	var fS, bQ, fT, fU, ka, kb, bR, fV, am, kc, fW, bS, bT, bU, kd, ke int32
	var fX, kf, fY, kg, an, fZ, f0, bV, f1, f2, kh, ki, bW, f3, ao, kj int32
	var f4, bX, bY, bZ, kk, kl, f5, km, f6, kn, ap, f7, f8, b0, f9, ga int32
	var ko, kp, b1, gb, gc, kq, gd, kr, aq, ge, b2, gf, gg, gh, ks, kt int32
	var b3, gi, gj, b4, ar, gk, ku, gl, as, kv, gm, kw, at, gn, b5, gp int32
	var gq, gr, kx, ky, b6, gs, au, gt, b7, gu, gv, gw, kz, kA, b8, gx int32
	var G, gy, gz, b9, kB, kC, kD, ca, gA, kE, cb, gB, av, gC, gD, cc int32
	var gE, gF, kF, kG, cd, gG, aw, gH, ce, gI, gJ, gK, kH, kI, cf, gL int32
	var gM, cg, ax, gN, kJ, gO, ay, kK, gP, kL, az, gQ, ch, gR, gS, gT int32
	var kM, kN, ci, gU, aA, gV, cj, gW, gX, gY, kO, kP, ck, gZ, H, g0 int32
	var g1, cl, kQ, kR, kS, cm, g2, kT, cn, g3, aB, g4, g5, co, g6, g7 int32
	var kU, kV, cp, g8, g9, kW, kX, kY, ha, kZ, k0, k1, k2, k3, hb, cq int32
	var aC, hc, k4, hd, aD, cr, k5, k6, he, k7, aE, hf, hg, cs, hh, hi int32
	var k8, k9, ct, hj, la, aF, lb, hk, hl, cu, lc, hm, ld, le, I, cv int32
	var lf, lg, lh, li, lj, lk, ll, hn, ho, t, lm, aG, ln, hp, hq, cw int32
	var lo, hr, lp, lq, J, cx, lr, ls, lt, lu, lv, lw, lx, hs, ht, u int32
	var b int32
	_, _ = hz, hD
	c = 0
	cy = 16861844
	hu = m.G0
	d = hu - 112
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	cz = *(*int32)(unsafe.Add(a, uint32(n+788)))
	if uint32(cz) <= uint32(d) {
		aH = c
		goto O
	}
	if uint32(d) < uint32(cz+-16384) {
		aH = c
		goto O
	}
	hv = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if uint32(d) < uint32(hv) {
		goto aI
	}
	K = n + 44
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if cA != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	hw = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cy
	hx = base.I32_div_s(hw-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hx
	hy = *(*int32)(unsafe.Add(a, _consts[21]))
	hz = Fn4459(m, n, hy, 16832682, d+16)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = hA + -1
aJ:
	aH = base.B2i32(cA == 0)
O:
	m.G0 = d + 112
	if aH != 0 {
		b = c
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch hE + -1 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	case 11:
		goto aV
	case 12:
		goto aW
	case 13:
		goto aX
	case 14:
		goto aY
	case 15:
		goto aZ
	case 16:
		goto a0
	case 17:
		goto a1
	case 18:
		goto a2
	case 19:
		goto a3
	default:
	case 24:
		goto a4
	case 26:
		goto a5
	case 27:
		goto a6
	}
a:
	b = 1
b:
	return b
aI:
	hB = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cy
	hC = base.I32_div_s(hB-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = hC
	cB = d + 32
	hD = Fn9512(m, cB, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	lm = m.G0
	aG = lm - 16
	m.G0 = aG
	ln = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if ln != 0 {
		goto a7
	}
	u = 1
k:
	m.G0 = aG + 16
	if u == 0 {
		b = c
		goto b
	}
	goto a
a5:
	la = m.G0
	aF = la - 16
	m.G0 = aF
	lb = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if lb != 0 {
		goto a8
	}
	t = 1
l:
	m.G0 = aF + 16
	if t != 0 {
		goto a
	}
	b = c
	goto b
aZ:
	k2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k3 = Fn3915(m, k2, l1, l2)
	a = m.M
	if k3 == 0 {
		b = c
		goto b
	}
	hb = 8
	cq = *(*int32)(unsafe.Add(a, uint32(l0+hb)))
	aC = 0
a9:
	hc = 0
	if cq == hc {
		hd = hc
		goto ba
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	hd = k4
ba:
	if hd <= aC {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(cq+hb+aC<<2)))
	if aD == 0 {
		goto p
	}
	cr = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	k6 = Fn3920(m, k5, l1, l2)
	a = m.M
	if k6 == cr {
		b = cr
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if he == 0 {
		goto bb
	}
	k7 = Fn3915(m, he, l1, l2)
	a = m.M
	if k7 == 0 {
		b = cr
		goto b
	}
bb:
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if aE == 0 {
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if hf < 1 {
		goto p
	}
	hg = 0
	cs = aE + 8
	hh = hf
bc:
	hi = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hi == 0 {
		ct = hh
		goto P
	}
	k8 = Fn3914(m, hi, l1, l2)
	a = m.M
	if k8 != 0 {
		goto bd
	}
	return 0
a4:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k1 = Fn3915(m, k0, l1, l2)
	a = m.M
	if k1 != 0 {
		goto a
	}
	b = c
	goto b
a3:
	kX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kY = Fn3915(m, kX, l1, l2)
	a = m.M
	if kY == 0 {
		b = c
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ha == 0 {
		goto a
	}
	kZ = Fn3915(m, ha, l1, l2)
	a = m.M
	if kZ != 0 {
		goto a
	}
	b = c
	goto b
f:
	g9 = l2 + 40
	kW = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = kW + -1
	goto a
a2:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aw == 0 {
		goto u
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gH < 1 {
		goto u
	}
	ce = aw + 8
	gI = 0
	gJ = gH
be:
	gK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if gK == 0 {
		cf = gJ
		goto Q
	}
	kH = Fn3914(m, gK, l1, l2)
	a = m.M
	if kH != 0 {
		goto bf
	}
	return 0
a1:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aq == 0 {
		goto v
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ge < 1 {
		goto v
	}
	b2 = aq + 8
	gf = 0
	gg = ge
bg:
	gh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gh == 0 {
		b3 = gg
		goto R
	}
	ks = Fn3914(m, gh, l1, l2)
	a = m.M
	if ks != 0 {
		goto bh
	}
	return 0
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gc == 0 {
		goto bi
	}
	kq = Fn3915(m, gc, l1, l2)
	a = m.M
	if kq == 0 {
		b = c
		goto b
	}
bi:
	gd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if gd == 0 {
		goto a
	}
	kr = Fn3915(m, gd, l1, l2)
	a = m.M
	if kr != 0 {
		goto a
	}
	b = c
	goto b
aY:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ao == 0 {
		goto S
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if kj < 1 {
		goto S
	}
	f4 = 0
	bX = ao + 8
bj:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY == 0 {
		goto T
	}
	bZ = 0
	kk = *(*int32)(unsafe.Add(a, uint32(bY)))
	kl = Fn3915(m, kk, l1, l2)
	a = m.M
	if kl == bZ {
		b = bZ
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	if f5 == 0 {
		goto T
	}
	km = Fn3915(m, f5, l1, l2)
	a = m.M
	if km == 0 {
		b = bZ
		goto b
	}
T:
	f6 = f4 + 1
	kn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if f6 < kn {
		f4 = f6
		bX = bX + 4
		goto bj
	}
S:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ap == 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if f7 < 1 {
		goto a
	}
	f8 = 0
	b0 = ap + 8
	f9 = f7
bk:
	ga = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ga == 0 {
		b1 = f9
		goto U
	}
	ko = Fn3914(m, ga, l1, l2)
	a = m.M
	if ko != 0 {
		goto bl
	}
	return 0
aX:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if am == 0 {
		goto V
	}
	kc = *(*int32)(unsafe.Add(a, uint32(am)))
	if kc < 1 {
		goto V
	}
	fW = 0
	bS = am + 8
bm:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT == 0 {
		goto W
	}
	bU = 0
	kd = *(*int32)(unsafe.Add(a, uint32(bT)))
	ke = Fn3915(m, kd, l1, l2)
	a = m.M
	if ke == bU {
		b = bU
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if fX == 0 {
		goto W
	}
	kf = Fn3915(m, fX, l1, l2)
	a = m.M
	if kf == 0 {
		b = bU
		goto b
	}
W:
	fY = fW + 1
	kg = *(*int32)(unsafe.Add(a, uint32(am)))
	if fY < kg {
		fW = fY
		bS = bS + 4
		goto bm
	}
V:
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if an == 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if fZ < 1 {
		goto a
	}
	f0 = 0
	bV = an + 8
	f1 = fZ
bn:
	f2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if f2 == 0 {
		bW = f1
		goto X
	}
	kh = Fn3914(m, f2, l1, l2)
	a = m.M
	if kh != 0 {
		goto bo
	}
	return 0
aW:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j7 = Fn3915(m, j6, l1, l2)
	a = m.M
	if j7 == 0 {
		b = c
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ak == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fM < 1 {
		goto w
	}
	bO = ak + 8
	fN = 0
	fO = fM
bp:
	fP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if fP == 0 {
		bP = fO
		goto Y
	}
	j8 = Fn3914(m, fP, l1, l2)
	a = m.M
	if j8 != 0 {
		goto bq
	}
	return 0
aV:
	jV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jW = Fn3915(m, jV, l1, l2)
	a = m.M
	if jW == 0 {
		b = c
		goto b
	}
	F = 0
	fx = 1
	fy = l2 + 24
	bH = l2 + 40
	jX = *(*int32)(unsafe.Add(a, uint32(bH)))
	jY = Fn4148(m, fy, jX+fx)
	a = m.M
	if jY < F {
		fA = F
		goto br
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = 1
	fz = jZ + bI
	*(*int32)(unsafe.Add(a, uint32(bH))) = fz
	j0 = *(*int32)(unsafe.Add(a, uint32(fy)))
	bJ = j0 + fz*3
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(bJ+2))) = uint8(fx)
	*(*uint8)(unsafe.Add(a, uint32(bJ+bI))) = uint8(F)
	fA = bI
br:
	if fA == 0 {
		b = F
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ai == 0 {
		goto x
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fB < 1 {
		goto x
	}
	bK = ai + 8
	fC = 0
	fD = fB
bs:
	fE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if fE == 0 {
		bL = fD
		goto Z
	}
	j1 = Fn3914(m, fE, l1, l2)
	a = m.M
	if j1 != 0 {
		goto bt
	}
	return 0
aU:
	jI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jJ = Fn3915(m, jI, l1, l2)
	a = m.M
	if jJ == 0 {
		b = c
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jL = Fn3915(m, jK, l1, l2)
	a = m.M
	if jL == 0 {
		b = c
		goto b
	}
	E = 0
	fi = 1
	fj = l2 + 24
	bA = l2 + 40
	jM = *(*int32)(unsafe.Add(a, uint32(bA)))
	jN = Fn4148(m, fj, jM+fi)
	a = m.M
	if jN < E {
		fl = E
		goto bu
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = 1
	fk = jO + bB
	*(*int32)(unsafe.Add(a, uint32(bA))) = fk
	jP = *(*int32)(unsafe.Add(a, uint32(fj)))
	bC = jP + fk*3
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(bC+2))) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(bC+bB))) = uint8(E)
	fl = bB
bu:
	if fl == 0 {
		b = E
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag == 0 {
		goto y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fm < 1 {
		goto y
	}
	bD = ag + 8
	fn = 0
	fo = fm
bv:
	fp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if fp == 0 {
		bE = fo
		goto aa
	}
	jQ = Fn3914(m, fp, l1, l2)
	a = m.M
	if jQ != 0 {
		goto bw
	}
	return 0
aT:
	jv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jw = Fn3915(m, jv, l1, l2)
	a = m.M
	if jw == 0 {
		b = c
		goto b
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jy = Fn3915(m, jx, l1, l2)
	a = m.M
	if jy == 0 {
		b = c
		goto b
	}
	D = 0
	e3 = 1
	e4 = l2 + 24
	bt = l2 + 40
	jz = *(*int32)(unsafe.Add(a, uint32(bt)))
	jA = Fn4148(m, e4, jz+e3)
	a = m.M
	if jA < D {
		e6 = D
		goto bx
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 1
	e5 = jB + bu
	*(*int32)(unsafe.Add(a, uint32(bt))) = e5
	jC = *(*int32)(unsafe.Add(a, uint32(e4)))
	bv = jC + e5*3
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(bv+2))) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(bv+bu))) = uint8(D)
	e6 = bu
bx:
	if e6 == 0 {
		b = D
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if e7 < 1 {
		goto z
	}
	bw = ae + 8
	e8 = 0
	e9 = e7
by:
	fa = *(*int32)(unsafe.Add(a, uint32(bw)))
	if fa == 0 {
		bx = e9
		goto ab
	}
	jD = Fn3914(m, fa, l1, l2)
	a = m.M
	if jD != 0 {
		goto bz
	}
	return 0
aQ:
	jl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jm = Fn3915(m, jl, l1, l2)
	a = m.M
	if jm == 0 {
		b = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad == 0 {
		goto A
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if eV < 1 {
		goto A
	}
	eW = eV
	br = ad + 8
	eX = 0
bA:
	s = *(*int32)(unsafe.Add(a, uint32(br)))
	if s == 0 {
		bs = eW
		goto ac
	}
	jn = *(*int32)(unsafe.Add(a, uint32(s)))
	switch jn + -1 {
	case 0:
		goto bB
	case 1:
		goto bC
	case 2:
		goto bD
	default:
	}
g:
	C = 1
q:
	if C != 0 {
		goto bE
	}
	return 0
aS:
	jf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jg = Fn3915(m, jf, l1, l2)
	a = m.M
	if jg == 0 {
		b = c
		goto b
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if jh&1 != 0 {
		goto bF
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jj = Fn3915(m, ji, l1, l2)
	a = m.M
	if jj == 0 {
		b = c
		goto b
	}
bF:
	eU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eU == 0 {
		goto a
	}
	jk = Fn3915(m, eU, l1, l2)
	a = m.M
	if jk != 0 {
		goto a
	}
	b = c
	goto b
aR:
	jb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jc = Fn3915(m, jb, l1, l2)
	a = m.M
	if jc == 0 {
		b = c
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	je = Fn3915(m, jd, l1, l2)
	a = m.M
	if je != 0 {
		goto a
	}
	b = c
	goto b
aP:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ac == 0 {
		goto B
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eP < 1 {
		goto B
	}
	eQ = eP
	bp = ac + 8
	eR = 0
bG:
	eS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if eS == 0 {
		bq = eQ
		goto ad
	}
	i7 = Fn3915(m, eS, l1, l2)
	a = m.M
	if i7 != 0 {
		goto bH
	}
	return 0
aO:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ab == 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eK < 1 {
		goto a
	}
	eL = 0
	bn = ab + 8
	eM = eK
bI:
	eN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if eN == 0 {
		bo = eM
		goto ae
	}
	i5 = Fn3915(m, eN, l1, l2)
	a = m.M
	if i5 != 0 {
		goto bJ
	}
	return 0
aN:
	iS = m.G0
	aa = iS - 16
	m.G0 = aa
	iT = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if iT != 0 {
		goto bK
	}
	r = 1
m:
	m.G0 = aa + 16
	if r == 0 {
		b = c
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eJ == 0 {
		goto a
	}
	i4 = Fn3915(m, eJ, l1, l2)
	a = m.M
	if i4 != 0 {
		goto a
	}
	b = c
	goto b
aM:
	U = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if U == 0 {
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	if dU < 1 {
		goto C
	}
	dV = dU
	a8 = U + 8
	dW = 0
bL:
	q = *(*int32)(unsafe.Add(a, uint32(a8)))
	if q == 0 {
		a9 = dV
		goto af
	}
	iw = *(*int32)(unsafe.Add(a, uint32(q)))
	switch iw + -1 {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	default:
	}
h:
	z = 1
r:
	if z != 0 {
		goto bP
	}
	return 0
aL:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if Q == 0 {
		goto D
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dg < 1 {
		goto D
	}
	dh = dg
	aV = Q + 8
	di = 0
bQ:
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	if p == 0 {
		aW = dh
		goto ag
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(p)))
	switch h5 + -1 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
	}
i:
	x = 1
s:
	if x != 0 {
		goto bU
	}
	return 0
aK:
	L = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if L == 0 {
		goto E
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L)))
	if cC < 1 {
		goto E
	}
	cD = cC
	aI = L + 8
	cE = 0
bV:
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	if o == 0 {
		aJ = cD
		goto ah
	}
	hF = *(*int32)(unsafe.Add(a, uint32(o)))
	switch hF + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	case 2:
		goto bY
	default:
	}
j:
	v = 1
t:
	if v != 0 {
		goto bZ
	}
	return 0
E:
	hL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hM = Fn3917(m, hL, l1, l2)
	a = m.M
	if hM == 0 {
		b = c
		goto b
	}
	k = 0
	cK = 1
	cL = l2 + 24
	aK = l2 + 40
	hN = *(*int32)(unsafe.Add(a, uint32(aK)))
	hO = Fn4148(m, cL, hN+cK)
	a = m.M
	if hO < k {
		cN = k
		goto b0
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = 1
	cM = hP + aL
	*(*int32)(unsafe.Add(a, uint32(aK))) = cM
	hQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	aM = hQ + cM*3
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(aM+2))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(aM+aL))) = uint8(cK)
	cN = aL
b0:
	if cN == 0 {
		b = k
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cO = Fn3907(m, e)
	a = m.M
	if cO == 0 {
		goto ai
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if hR < 2 {
		goto ai
	}
	N = 0
	if e == N {
		h = N
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O != 1 {
		goto b1
	}
	cP = e + 8
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+32)))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ+36)))
	cT = Fn3767(m, cR, cS, cR, cS+4, l1)
	a = m.M
	if cT == 0 {
		h = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = cT
	aN = 0
b2:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if cY < 1 {
		aQ = aN
		goto F
	}
	cZ = cY
	c0 = aN
b3:
	aO = e + 8
	c1 = 0
	c2 = cZ
b4:
	c3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if c3 == 0 {
		aP = c2
		goto aj
	}
	hS = Fn3914(m, c3, l1, l2)
	a = m.M
	if hS != 0 {
		goto b5
	}
	c8 = 0
b6:
	if c8 == 0 {
		b = k
		goto b
	}
	c9 = l2 + 40
	h0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = h0 + -1
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if P == 0 {
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if da < 1 {
		goto G
	}
	db = da
	aT = P + 8
	dc = 0
b7:
	dd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dd == 0 {
		aU = db
		goto ak
	}
	h1 = Fn3915(m, dd, l1, l2)
	a = m.M
	if h1 != 0 {
		goto b8
	}
	return 0
ah:
	cJ = cE + 1
	if cJ < aJ {
		cD = aJ
		aI = aI + 4
		cE = cJ
		goto bV
	}
	goto E
bZ:
	hK = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = hK
	goto ah
bY:
	cI = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cI == 0 {
		goto j
	}
	hJ = Fn3915(m, cI, l1, l2)
	a = m.M
	if hJ != 0 {
		goto j
	}
	v = 0
	goto t
bX:
	cH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cH == 0 {
		goto j
	}
	hI = Fn3915(m, cH, l1, l2)
	a = m.M
	if hI != 0 {
		goto j
	}
	v = 0
	goto t
bW:
	cF = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cF == 0 {
		goto b9
	}
	hG = Fn3915(m, cF, l1, l2)
	a = m.M
	if hG == 0 {
		v = 0
		goto t
	}
b9:
	cG = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cG == 0 {
		goto j
	}
	hH = Fn3915(m, cG, l1, l2)
	a = m.M
	if hH != 0 {
		goto j
	}
	v = 0
	goto t
c:
	c8 = h
	goto b6
F:
	c5 = 1
	if aQ != 0 {
		h = c5
		goto c
	}
	hU = Fn3907(m, e)
	a = m.M
	if hU == 0 {
		h = c5
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aR = 0
	aS = Fn3727(m, 1, l1)
	a = m.M
	if aS == aR {
		h = aR
		goto c
	}
	c6 = w + 4
	hV = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(w+32)))
	hX = *(*int32)(unsafe.Add(a, uint32(w+36)))
	hY = *(*int32)(unsafe.Add(a, uint32(w+40)))
	hZ = *(*int32)(unsafe.Add(a, uint32(w+44)))
	c7 = Fn3789(m, aS, hW, hX, hY, hZ, l1)
	a = m.M
	if c7 == 0 {
		h = aR
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	h = 1
	goto c
ai:
	cW = 0
	cX = base.B2i32(cO != cW)
	if e == cW {
		aQ = cX
		goto F
	}
	aN = cX
	goto b2
b1:
	if O < 1 {
		h = N
		goto c
	}
	cU = O<<2 + -4
	if cU == 0 {
		goto ca
	}
	base.MemoryCopy(m, e+8, e+12, cU)
ca:
	cV = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	cZ = cV
	c0 = 0
	goto b3
cb:
	aQ = c0
	goto F
aj:
	c4 = c1 + 1
	if c4 < aP {
		aO = aO + 4
		c1 = c4
		c2 = aP
		goto b4
	}
	goto cb
b5:
	hT = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = hT
	goto aj
G:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if h3&1 != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if df == 0 {
		goto a
	}
	h4 = Fn3915(m, df, l1, l2)
	a = m.M
	if h4 != 0 {
		goto a
	}
	b = k
	goto b
ak:
	de = dc + 1
	if de < aU {
		db = aU
		aT = aT + 4
		dc = de
		goto b7
	}
	goto G
b8:
	h2 = *(*int32)(unsafe.Add(a, uint32(P)))
	aU = h2
	goto ak
D:
	ib = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ic = Fn3917(m, ib, l1, l2)
	a = m.M
	if ic == 0 {
		b = c
		goto b
	}
	l = 0
	do = 1
	dp = l2 + 24
	aX = l2 + 40
	id = *(*int32)(unsafe.Add(a, uint32(aX)))
	ie = Fn4148(m, dp, id+do)
	a = m.M
	if ie < l {
		dr = l
		goto cc
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 1
	dq = ig + aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq
	ih = *(*int32)(unsafe.Add(a, uint32(dp)))
	aZ = ih + dq*3
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(aZ+2))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(aZ+aY))) = uint8(do)
	dr = aY
cc:
	if dr == 0 {
		b = l
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ds = Fn3907(m, f)
	a = m.M
	if ds == 0 {
		goto al
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ii < 2 {
		goto al
	}
	R = 0
	if f == R {
		i = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S != 1 {
		goto cd
	}
	dt = f + 8
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+32)))
	dw = *(*int32)(unsafe.Add(a, uint32(du+36)))
	dx = Fn3767(m, dv, dw, dv, dw+4, l1)
	a = m.M
	if dx == 0 {
		i = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = dx
	a0 = 0
ce:
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if dC < 1 {
		a3 = a0
		goto H
	}
	dD = dC
	dE = a0
cf:
	a1 = f + 8
	dF = 0
	dG = dD
cg:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dH == 0 {
		a2 = dG
		goto am
	}
	ij = Fn3914(m, dH, l1, l2)
	a = m.M
	if ij != 0 {
		goto ch
	}
	dM = 0
ci:
	if dM == 0 {
		b = l
		goto b
	}
	dN = l2 + 40
	ir = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ir + -1
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T == 0 {
		goto I
	}
	dO = *(*int32)(unsafe.Add(a, uint32(T)))
	if dO < 1 {
		goto I
	}
	dP = dO
	a6 = T + 8
	dQ = 0
cj:
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if dR == 0 {
		a7 = dP
		goto an
	}
	is = Fn3915(m, dR, l1, l2)
	a = m.M
	if is != 0 {
		goto ck
	}
	return 0
ag:
	dn = di + 1
	if dn < aW {
		dh = aW
		aV = aV + 4
		di = dn
		goto bQ
	}
	goto D
bU:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)))
	aW = ia
	goto ag
bT:
	dm = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dm == 0 {
		goto i
	}
	h9 = Fn3915(m, dm, l1, l2)
	a = m.M
	if h9 != 0 {
		goto i
	}
	x = 0
	goto s
bS:
	dl = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dl == 0 {
		goto i
	}
	h8 = Fn3915(m, dl, l1, l2)
	a = m.M
	if h8 != 0 {
		goto i
	}
	x = 0
	goto s
bR:
	dj = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dj == 0 {
		goto cl
	}
	h6 = Fn3915(m, dj, l1, l2)
	a = m.M
	if h6 == 0 {
		x = 0
		goto s
	}
cl:
	dk = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dk == 0 {
		goto i
	}
	h7 = Fn3915(m, dk, l1, l2)
	a = m.M
	if h7 != 0 {
		goto i
	}
	x = 0
	goto s
d:
	dM = i
	goto ci
H:
	dJ = 1
	if a3 != 0 {
		i = dJ
		goto d
	}
	il = Fn3907(m, f)
	a = m.M
	if il == 0 {
		i = dJ
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a4 = 0
	a5 = Fn3727(m, 1, l1)
	a = m.M
	if a5 == a4 {
		i = a4
		goto d
	}
	dK = y + 4
	im = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(a5+8))) = im
	in = *(*int32)(unsafe.Add(a, uint32(y+32)))
	io = *(*int32)(unsafe.Add(a, uint32(y+36)))
	ip = *(*int32)(unsafe.Add(a, uint32(y+40)))
	iq = *(*int32)(unsafe.Add(a, uint32(y+44)))
	dL = Fn3789(m, a5, in, io, ip, iq, l1)
	a = m.M
	if dL == 0 {
		i = a4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	i = 1
	goto d
al:
	dA = 0
	dB = base.B2i32(ds != dA)
	if f == dA {
		a3 = dB
		goto H
	}
	a0 = dB
	goto ce
cd:
	if S < 1 {
		i = R
		goto d
	}
	dy = S<<2 + -4
	if dy == 0 {
		goto cm
	}
	base.MemoryCopy(m, f+8, f+12, dy)
cm:
	dz = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	dD = dz
	dE = 0
	goto cf
cn:
	a3 = dE
	goto H
am:
	dI = dF + 1
	if dI < a2 {
		a1 = a1 + 4
		dF = dI
		dG = a2
		goto cg
	}
	goto cn
ch:
	ik = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = ik
	goto am
I:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if iu&1 != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dT == 0 {
		goto a
	}
	iv = Fn3915(m, dT, l1, l2)
	a = m.M
	if iv != 0 {
		goto a
	}
	b = l
	goto b
an:
	dS = dQ + 1
	if dS < a7 {
		dP = a7
		a6 = a6 + 4
		dQ = dS
		goto cj
	}
	goto I
ck:
	it = *(*int32)(unsafe.Add(a, uint32(T)))
	a7 = it
	goto an
C:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V == 0 {
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if d2 < 1 {
		goto J
	}
	d3 = d2
	ba = V + 8
	d4 = 0
co:
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if d5 == 0 {
		bb = d3
		goto ao
	}
	iC = Fn3915(m, d5, l1, l2)
	a = m.M
	if iC != 0 {
		goto cp
	}
	return 0
af:
	d1 = dW + 1
	if d1 < a9 {
		dV = a9
		a8 = a8 + 4
		dW = d1
		goto bL
	}
	goto C
bP:
	iB = *(*int32)(unsafe.Add(a, uint32(U)))
	a9 = iB
	goto af
bO:
	d0 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if d0 == 0 {
		goto h
	}
	iA = Fn3915(m, d0, l1, l2)
	a = m.M
	if iA != 0 {
		goto h
	}
	z = 0
	goto r
bN:
	dZ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dZ == 0 {
		goto h
	}
	iz = Fn3915(m, dZ, l1, l2)
	a = m.M
	if iz != 0 {
		goto h
	}
	z = 0
	goto r
bM:
	dX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dX == 0 {
		goto cq
	}
	ix = Fn3915(m, dX, l1, l2)
	a = m.M
	if ix == 0 {
		z = 0
		goto r
	}
cq:
	dY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dY == 0 {
		goto h
	}
	iy = Fn3915(m, dY, l1, l2)
	a = m.M
	if iy != 0 {
		goto h
	}
	z = 0
	goto r
J:
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W == 0 {
		goto K
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d7 < 1 {
		goto K
	}
	d8 = d7
	bc = W + 8
	d9 = 0
cr:
	ea = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ea == 0 {
		bd = d8
		goto ap
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ea+4)))
	iF = Fn3915(m, iE, l1, l2)
	a = m.M
	if iF != 0 {
		goto cs
	}
	return 0
ao:
	d6 = d4 + 1
	if d6 < bb {
		d3 = bb
		ba = ba + 4
		d4 = d6
		goto co
	}
	goto J
cp:
	iD = *(*int32)(unsafe.Add(a, uint32(V)))
	bb = iD
	goto ao
K:
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ec = Fn3907(m, g)
	a = m.M
	if ec == 0 {
		goto aq
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if iH < 2 {
		goto aq
	}
	X = 0
	if g == X {
		j = X
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 1 {
		goto ct
	}
	ed = g + 8
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+32)))
	eg = *(*int32)(unsafe.Add(a, uint32(ee+36)))
	eh = Fn3767(m, ef, eg, ef, eg+4, l1)
	a = m.M
	if eh == 0 {
		j = X
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = eh
	be = 0
cu:
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if em < 1 {
		bh = be
		goto L
	}
	en = em
	eo = be
cv:
	bf = g + 8
	ep = 0
	eq = en
cw:
	er = *(*int32)(unsafe.Add(a, uint32(bf)))
	if er == 0 {
		bg = eq
		goto ar
	}
	iI = Fn3914(m, er, l1, l2)
	a = m.M
	if iI != 0 {
		goto cx
	}
	ew = 0
cy:
	if ew == 0 {
		b = c
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if Z == 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ex < 1 {
		goto a
	}
	ey = 0
	bk = Z + 8
	ez = ex
cz:
	eA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if eA == 0 {
		bl = ez
		goto as
	}
	iQ = Fn3915(m, eA, l1, l2)
	a = m.M
	if iQ != 0 {
		goto cA
	}
	return 0
ap:
	eb = d9 + 1
	if eb < bd {
		d8 = bd
		bc = bc + 4
		d9 = eb
		goto cr
	}
	goto K
cs:
	iG = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = iG
	goto ap
e:
	ew = j
	goto cy
L:
	et = 1
	if bh != 0 {
		j = et
		goto e
	}
	iK = Fn3907(m, g)
	a = m.M
	if iK == 0 {
		j = et
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bi = 0
	bj = Fn3727(m, 1, l1)
	a = m.M
	if bj == bi {
		j = bi
		goto e
	}
	eu = A + 4
	iL = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bj+8))) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(A+32)))
	iN = *(*int32)(unsafe.Add(a, uint32(A+36)))
	iO = *(*int32)(unsafe.Add(a, uint32(A+40)))
	iP = *(*int32)(unsafe.Add(a, uint32(A+44)))
	ev = Fn3789(m, bj, iM, iN, iO, iP, l1)
	a = m.M
	if ev == 0 {
		j = bi
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	j = 1
	goto e
aq:
	ek = 0
	el = base.B2i32(ec != ek)
	if g == ek {
		bh = el
		goto L
	}
	be = el
	goto cu
ct:
	if Y < 1 {
		j = X
		goto e
	}
	ei = Y<<2 + -4
	if ei == 0 {
		goto cB
	}
	base.MemoryCopy(m, g+8, g+12, ei)
cB:
	ej = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ej
	en = ej
	eo = 0
	goto cv
cC:
	bh = eo
	goto L
ar:
	es = ep + 1
	if es < bg {
		bf = bf + 4
		ep = es
		eq = bg
		goto cw
	}
	goto cC
cx:
	iJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = iJ
	goto ar
as:
	eB = ey + 1
	if eB < bl {
		ey = eB
		bk = bk + 4
		ez = bl
		goto cz
	}
	goto a
cA:
	iR = *(*int32)(unsafe.Add(a, uint32(Z)))
	bl = iR
	goto as
bK:
	eC = 1
	eD = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	if eD < eC {
		r = eC
		goto m
	}
	eE = 1
	iU = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	eF = iU + eD*3
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if iV != eE {
		r = eE
		goto m
	}
	eG = 1
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(eF+eG))))
	if iW != 0 {
		r = eG
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 16852406
	B = Fn3330(m, 16871856, aa)
	a = m.M
	if B == 0 {
		goto cD
	}
	bm = 1
	iX = *(*int32)(unsafe.Add(a, uint32(l2)))
	iY = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	i0 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	i1 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	i2 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i3 = Fn4524(m, B, iX, iY, iZ+bm, i0, i1+bm, i2)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		goto at
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		goto at
	}
	Fn2323(m, B)
	a = m.M
at:
	if -1 < i3 {
		r = bm
		goto m
	}
cD:
	r = 0
	goto m
ae:
	eO = eL + 1
	if eO < bo {
		eL = eO
		bn = bn + 4
		eM = bo
		goto bI
	}
	goto a
bJ:
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	bo = i6
	goto ae
B:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ja = Fn3915(m, i9, l1, l2)
	a = m.M
	if ja != 0 {
		goto a
	}
	b = c
	goto b
ad:
	eT = eR + 1
	if eT < bq {
		eQ = bq
		bp = bp + 4
		eR = eT
		goto bG
	}
	goto B
bH:
	i8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = i8
	goto ad
A:
	jt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ju = Fn3915(m, jt, l1, l2)
	a = m.M
	if ju != 0 {
		goto a
	}
	b = c
	goto b
ac:
	e2 = eX + 1
	if e2 < bs {
		eW = bs
		br = br + 4
		eX = e2
		goto bA
	}
	goto A
bE:
	js = *(*int32)(unsafe.Add(a, uint32(ad)))
	bs = js
	goto ac
bD:
	e1 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e1 == 0 {
		goto g
	}
	jr = Fn3915(m, e1, l1, l2)
	a = m.M
	if jr != 0 {
		goto g
	}
	C = 0
	goto q
bC:
	e0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e0 == 0 {
		goto g
	}
	jq = Fn3915(m, e0, l1, l2)
	a = m.M
	if jq != 0 {
		goto g
	}
	C = 0
	goto q
bB:
	eY = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if eY == 0 {
		goto cE
	}
	jo = Fn3915(m, eY, l1, l2)
	a = m.M
	if jo == 0 {
		C = 0
		goto q
	}
cE:
	eZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if eZ == 0 {
		goto g
	}
	jp = Fn3915(m, eZ, l1, l2)
	a = m.M
	if jp != 0 {
		goto g
	}
	C = 0
	goto q
z:
	fc = l2 + 40
	jF = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = jF + -1
	af = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if af == 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(af)))
	if fd < 1 {
		goto a
	}
	fe = 0
	by = af + 8
	ff = fd
cF:
	fg = *(*int32)(unsafe.Add(a, uint32(by)))
	if fg == 0 {
		bz = ff
		goto au
	}
	jG = Fn3914(m, fg, l1, l2)
	a = m.M
	if jG != 0 {
		goto cG
	}
	return 0
ab:
	fb = e8 + 1
	if fb < bx {
		bw = bw + 4
		e8 = fb
		e9 = bx
		goto by
	}
	goto z
bz:
	jE = *(*int32)(unsafe.Add(a, uint32(ae)))
	bx = jE
	goto ab
au:
	fh = fe + 1
	if fh < bz {
		fe = fh
		by = by + 4
		ff = bz
		goto cF
	}
	goto a
cG:
	jH = *(*int32)(unsafe.Add(a, uint32(af)))
	bz = jH
	goto au
y:
	fr = l2 + 40
	jS = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = jS + -1
	ah = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ah == 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fs < 1 {
		goto a
	}
	ft = 0
	bF = ah + 8
	fu = fs
cH:
	fv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if fv == 0 {
		bG = fu
		goto av
	}
	jT = Fn3914(m, fv, l1, l2)
	a = m.M
	if jT != 0 {
		goto cI
	}
	return 0
aa:
	fq = fn + 1
	if fq < bE {
		bD = bD + 4
		fn = fq
		fo = bE
		goto bv
	}
	goto y
bw:
	jR = *(*int32)(unsafe.Add(a, uint32(ag)))
	bE = jR
	goto aa
av:
	fw = ft + 1
	if fw < bG {
		ft = fw
		bF = bF + 4
		fu = bG
		goto cH
	}
	goto a
cI:
	jU = *(*int32)(unsafe.Add(a, uint32(ah)))
	bG = jU
	goto av
x:
	fG = l2 + 40
	j3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = j3 + -1
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj == 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fH < 1 {
		goto a
	}
	fI = 0
	bM = aj + 8
	fJ = fH
cJ:
	fK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fK == 0 {
		bN = fJ
		goto aw
	}
	j4 = Fn3914(m, fK, l1, l2)
	a = m.M
	if j4 != 0 {
		goto cK
	}
	return 0
Z:
	fF = fC + 1
	if fF < bL {
		bK = bK + 4
		fC = fF
		fD = bL
		goto bs
	}
	goto x
bt:
	j2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bL = j2
	goto Z
aw:
	fL = fI + 1
	if fL < bN {
		fI = fL
		bM = bM + 4
		fJ = bN
		goto cJ
	}
	goto a
cK:
	j5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bN = j5
	goto aw
w:
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al == 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if fR < 1 {
		goto a
	}
	fS = 0
	bQ = al + 8
	fT = fR
cL:
	fU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if fU == 0 {
		bR = fT
		goto ax
	}
	ka = Fn3914(m, fU, l1, l2)
	a = m.M
	if ka != 0 {
		goto cM
	}
	return 0
Y:
	fQ = fN + 1
	if fQ < bP {
		bO = bO + 4
		fN = fQ
		fO = bP
		goto bp
	}
	goto w
bq:
	j9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bP = j9
	goto Y
ax:
	fV = fS + 1
	if fV < bR {
		fS = fV
		bQ = bQ + 4
		fT = bR
		goto cL
	}
	goto a
cM:
	kb = *(*int32)(unsafe.Add(a, uint32(al)))
	bR = kb
	goto ax
X:
	f3 = f0 + 1
	if f3 < bW {
		f0 = f3
		bV = bV + 4
		f1 = bW
		goto bn
	}
	goto a
bo:
	ki = *(*int32)(unsafe.Add(a, uint32(an)))
	bW = ki
	goto X
U:
	gb = f8 + 1
	if gb < b1 {
		f8 = gb
		b0 = b0 + 4
		f9 = b1
		goto bk
	}
	goto a
bl:
	kp = *(*int32)(unsafe.Add(a, uint32(ap)))
	b1 = kp
	goto U
v:
	gj = 8
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+gj)))
	ar = 0
cN:
	gk = 0
	if b4 == gk {
		gl = gk
		goto cO
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b4)))
	gl = ku
cO:
	if gl <= ar {
		goto cP
	}
	as = *(*int32)(unsafe.Add(a, uint32(b4+gj+ar<<2)))
	if as == 0 {
		goto n
	}
	kv = *(*int32)(unsafe.Add(a, uint32(as)))
	if kv != 1 {
		goto n
	}
	gm = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if gm == 0 {
		goto ay
	}
	kw = Fn3915(m, gm, l1, l2)
	a = m.M
	if kw != 0 {
		goto ay
	}
	return 0
R:
	gi = gf + 1
	if gi < b3 {
		b2 = b2 + 4
		gf = gi
		gg = b3
		goto bg
	}
	goto v
bh:
	kt = *(*int32)(unsafe.Add(a, uint32(aq)))
	b3 = kt
	goto R
cP:
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au == 0 {
		goto M
	}
	gt = *(*int32)(unsafe.Add(a, uint32(au)))
	if gt < 1 {
		goto M
	}
	b7 = au + 8
	gu = 0
	gv = gt
cQ:
	gw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if gw == 0 {
		b8 = gv
		goto az
	}
	kz = Fn3914(m, gw, l1, l2)
	a = m.M
	if kz != 0 {
		goto cR
	}
	return 0
n:
	ar = ar + 1
	goto cN
ay:
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if at == 0 {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(at)))
	if gn < 1 {
		goto n
	}
	b5 = at + 8
	gp = gn
	gq = 0
cS:
	gr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if gr == 0 {
		b6 = gp
		goto aA
	}
	kx = Fn3914(m, gr, l1, l2)
	a = m.M
	if kx != 0 {
		goto cT
	}
	return 0
aA:
	gs = gq + 1
	if gs < b6 {
		b5 = b5 + 4
		gp = b6
		gq = gs
		goto cS
	}
	goto n
cT:
	ky = *(*int32)(unsafe.Add(a, uint32(at)))
	b6 = ky
	goto aA
M:
	G = 0
	gy = 1
	gz = l2 + 24
	b9 = l2 + 40
	kB = *(*int32)(unsafe.Add(a, uint32(b9)))
	kC = Fn4148(m, gz, kB+gy)
	a = m.M
	if kC < G {
		gB = G
		goto cU
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = 1
	gA = kD + ca
	*(*int32)(unsafe.Add(a, uint32(b9))) = gA
	kE = *(*int32)(unsafe.Add(a, uint32(gz)))
	cb = kE + gA*3
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(gy)
	*(*uint8)(unsafe.Add(a, uint32(cb+2))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(cb+ca))) = uint8(G)
	gB = ca
cU:
	if gB == 0 {
		b = G
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if av == 0 {
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(av)))
	if gC < 1 {
		goto f
	}
	gD = 0
	cc = av + 8
	gE = gC
cV:
	gF = *(*int32)(unsafe.Add(a, uint32(cc)))
	if gF == 0 {
		cd = gE
		goto aB
	}
	kF = Fn3914(m, gF, l1, l2)
	a = m.M
	if kF != 0 {
		goto cW
	}
	return 0
az:
	gx = gu + 1
	if gx < b8 {
		b7 = b7 + 4
		gu = gx
		gv = b8
		goto cQ
	}
	goto M
cR:
	kA = *(*int32)(unsafe.Add(a, uint32(au)))
	b8 = kA
	goto az
aB:
	gG = gD + 1
	if gG < cd {
		gD = gG
		cc = cc + 4
		gE = cd
		goto cV
	}
	goto f
cW:
	kG = *(*int32)(unsafe.Add(a, uint32(av)))
	cd = kG
	goto aB
u:
	gM = 8
	cg = *(*int32)(unsafe.Add(a, uint32(l0+gM)))
	ax = 0
cX:
	gN = 0
	if cg == gN {
		gO = gN
		goto cY
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	gO = kJ
cY:
	if gO <= ax {
		goto cZ
	}
	ay = *(*int32)(unsafe.Add(a, uint32(cg+gM+ax<<2)))
	if ay == 0 {
		goto o
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if kK != 1 {
		goto o
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if gP == 0 {
		goto aC
	}
	kL = Fn3915(m, gP, l1, l2)
	a = m.M
	if kL != 0 {
		goto aC
	}
	return 0
Q:
	gL = gI + 1
	if gL < cf {
		ce = ce + 4
		gI = gL
		gJ = cf
		goto be
	}
	goto u
bf:
	kI = *(*int32)(unsafe.Add(a, uint32(aw)))
	cf = kI
	goto Q
cZ:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA == 0 {
		goto N
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gV < 1 {
		goto N
	}
	cj = aA + 8
	gW = 0
	gX = gV
c0:
	gY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if gY == 0 {
		ck = gX
		goto aD
	}
	kO = Fn3914(m, gY, l1, l2)
	a = m.M
	if kO != 0 {
		goto c1
	}
	return 0
o:
	ax = ax + 1
	goto cX
aC:
	az = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if az == 0 {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if gQ < 1 {
		goto o
	}
	ch = az + 8
	gR = gQ
	gS = 0
c2:
	gT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if gT == 0 {
		ci = gR
		goto aE
	}
	kM = Fn3914(m, gT, l1, l2)
	a = m.M
	if kM != 0 {
		goto c3
	}
	return 0
aE:
	gU = gS + 1
	if gU < ci {
		ch = ch + 4
		gR = ci
		gS = gU
		goto c2
	}
	goto o
c3:
	kN = *(*int32)(unsafe.Add(a, uint32(az)))
	ci = kN
	goto aE
N:
	H = 0
	g0 = 1
	g1 = l2 + 24
	cl = l2 + 40
	kQ = *(*int32)(unsafe.Add(a, uint32(cl)))
	kR = Fn4148(m, g1, kQ+g0)
	a = m.M
	if kR < H {
		g3 = H
		goto c4
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 1
	g2 = kS + cm
	*(*int32)(unsafe.Add(a, uint32(cl))) = g2
	kT = *(*int32)(unsafe.Add(a, uint32(g1)))
	cn = kT + g2*3
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(g0)
	*(*uint8)(unsafe.Add(a, uint32(cn+2))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(cn+cm))) = uint8(H)
	g3 = cm
c4:
	if g3 == 0 {
		b = H
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aB == 0 {
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if g4 < 1 {
		goto f
	}
	g5 = 0
	co = aB + 8
	g6 = g4
c5:
	g7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if g7 == 0 {
		cp = g6
		goto aF
	}
	kU = Fn3914(m, g7, l1, l2)
	a = m.M
	if kU != 0 {
		goto c6
	}
	return 0
aD:
	gZ = gW + 1
	if gZ < ck {
		cj = cj + 4
		gW = gZ
		gX = ck
		goto c0
	}
	goto N
c1:
	kP = *(*int32)(unsafe.Add(a, uint32(aA)))
	ck = kP
	goto aD
aF:
	g8 = g5 + 1
	if g8 < cp {
		g5 = g8
		co = co + 4
		g6 = cp
		goto c5
	}
	goto f
c6:
	kV = *(*int32)(unsafe.Add(a, uint32(aB)))
	cp = kV
	goto aF
p:
	aC = aC + 1
	goto a9
P:
	hj = hg + 1
	if hj < ct {
		hg = hj
		cs = cs + 4
		hh = ct
		goto bc
	}
	goto p
bd:
	k9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ct = k9
	goto P
a8:
	hk = 1
	hl = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	if hl < hk {
		t = hk
		goto l
	}
	cu = 1
	lc = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	hm = lc + hl*3
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if ld != cu {
		t = cu
		goto l
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(hm+2))))
	if le != 0 {
		t = cu
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 16873242
	I = Fn3330(m, 16871856, aF)
	a = m.M
	if I == 0 {
		goto c7
	}
	cv = 1
	lf = *(*int32)(unsafe.Add(a, uint32(l2)))
	lg = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	lh = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	li = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	lj = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	lk = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ll = Fn4524(m, I, lf, lg, lh+cv, li, lj+cv, lk)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hn {
		goto aG
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ho
	if ho != 0 {
		goto aG
	}
	Fn2323(m, I)
	a = m.M
aG:
	if -1 < ll {
		t = cv
		goto l
	}
c7:
	t = 0
	goto l
a7:
	hp = 1
	hq = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	if hq < hp {
		u = hp
		goto k
	}
	cw = 1
	lo = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	hr = lo + hq*3
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if lp != cw {
		u = cw
		goto k
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(hr+2))))
	if lq != 0 {
		u = cw
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 16885771
	J = Fn3330(m, 16871856, aG)
	a = m.M
	if J == 0 {
		goto c8
	}
	cx = 1
	lr = *(*int32)(unsafe.Add(a, uint32(l2)))
	ls = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	lt = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	lu = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	lv = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	lw = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	lx = Fn4524(m, J, lr, ls, lt+cx, lu, lv+cx, lw)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hs {
		goto aH
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ht
	if ht != 0 {
		goto aH
	}
	Fn2323(m, J)
	a = m.M
aH:
	if -1 < lx {
		u = cx
		goto k
	}
c8:
	u = 0
	goto k
}
func Fn4014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g5, b, f, x, ba, bb, g6, y, U, g7, cj, bc, ck, cl, V, g8 int32
	var cm, ao, ap, g9, bd, c, cn, co, be, z, cp, cq, cr, bf, cs, ct int32
	var ha, cu, e, hb, cv, i, hc, hd, aq, ar, he, hf, cw, q, cx, cy int32
	var cz, cA, cB, bg, cC, hg, cD, hh, W, cE, bh, as, hi, cF, cG, hj int32
	var hk, hl, at, A, k, cH, cI, au, cJ, av, aw, hm, cK, hn, ho, hp int32
	var bi, cL, cM, bj, cN, bk, hq, cO, cP, hr, cQ, r, hs, ht, ax, ay int32
	var hu, hv, cR, cS, bl, E, cT, X, az, cU, bm, aA, cV, Y, hw, hx int32
	var cW, cX, cY, cZ, c0, bn, c1, hy, c2, hz, c3, F, c4, bo, aB, hA int32
	var c5, c6, c7, bp, aC, hB, c8, c9, hC, da, db, dc, dd, hD, hE, hF int32
	var hG, de, bq, aD, hH, df, dg, dh, di, br, aE, hI, dj, dk, hJ, hK int32
	var bs, hL, Z, dl, dm, bt, aF, bu, dn, l, hM, hN, hO, do, hP, dp int32
	var hQ, bv, dq, aG, dr, ds, aa, dt, du, G, bw, aH, dv, bx, by, hR int32
	var dw, bz, bA, hS, dx, bB, dy, dz, hT, hU, dA, dB, aI, aJ, hV, hW int32
	var dC, B, dD, dE, dF, dG, bC, dH, hX, dI, hY, d, dJ, hZ, dK, bD int32
	var dL, h0, dM, bE, dN, bF, n, dO, h1, h2, dP, h3, dQ, bG, h4, h5 int32
	var bH, h6, h7, dR, h8, dS, bI, h9, ia, bJ, aK, dT, dU, ib, dV, dW int32
	var ic, id, dX, ie, s, t, ig, ih, ii, dY, ij, ik, dZ, d0, u, d1 int32
	var d2, d3, il, im, in, io, d4, ip, d5, iq, bK, d6, aL, d7, d8, ab int32
	var d9, ea, eb, ec, ed, ir, is, it, iu, ee, ef, eg, iv, iw, ix, iy int32
	var eh, ac, ei, aM, aN, iz, iA, ej, o, ek, el, em, iB, en, eo, ep int32
	var eq, er, bL, es, iC, et, iD, p, eu, iE, ev, aO, ew, ex, C, ey int32
	var bM, bN, bO, ez, iF, eA, eB, bP, eC, eD, H, I, eE, iG, iH, eF int32
	var iI, iJ, eG, eH, iK, J, bQ, eI, ad, eJ, iL, eK, bR, ae, eL, K int32
	var iM, bS, iN, eM, eN, eO, eP, eQ, eR, bT, bU, eS, eT, eU, v, bV int32
	var eV, eW, g, eX, eY, eZ, iO, iP, iQ, iR, iS, e0, iT, e1, iU, bW int32
	var e2, aP, e3, e4, af, e5, e6, e7, e8, e9, iV, iW, iX, iY, bX, bY int32
	var iZ, i0, i1, fa, fb, i2, bZ, i3, fc, i4, fd, i5, fe, i6, b0, ff int32
	var aQ, fg, fh, ag, fi, fj, fk, fl, fm, i7, i8, i9, ja, jb, jc, fn int32
	var fo, fp, jd, je, fq, jf, fr, jg, b1, fs, aR, ft, fu, ah, fv, fw int32
	var fx, b2, aS, jh, fy, fz, fA, h, ji, fB, aT, fC, fD, fE, fF, L int32
	var fG, jj, aU, jk, jl, jm, b3, fH, fI, fJ, fK, fL, fM, b4, jn, fN int32
	var fO, ai, jo, fP, fQ, jp, N, fR, jq, jr, fS, fT, fU, fV, js, O int32
	var fW, jt, ju, fX, fY, j, fZ, f0, f1, jv, P, f2, jw, jx, b5, f3 int32
	var f4, f5, jy, jz, jA, Q, f6, f7, f8, jB, jC, b6, f9, aV, ga, gb int32
	var aj, gc, gd, ge, gf, gg, jD, jE, jF, jG, gh, gi, gj, jH, jI, aW int32
	var jJ, jK, b7, jL, w, R, gk, gl, gm, gn, gp, S, jM, aX, jN, jO int32
	var jP, b8, gq, gr, gs, gt, gu, gv, b9, jQ, gw, gx, ca, jR, aY, gy int32
	var cb, gz, aZ, jS, a0, gA, gB, gC, gD, jT, cc, gE, a1, a2, gF, jU int32
	var a3, jV, ak, cd, jW, D, ce, jX, jY, jZ, gG, gH, T, j0, gI, gJ int32
	var j1, gK, j2, gL, gM, j3, gN, gO, gP, j4, al, gQ, gR, gS, a4, a5 int32
	var cf, cg, j5, am, gT, j6, j7, gU, gV, ch, a6, j8, gW, gX, gY, j9 int32
	var ka, gZ, kb, a7, g0, kc, g1, g2, a8, an, g3, kd, ke, g4, ci, kf int32
	var a9 int32
	var kg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hE, hK, im, is, iw, iP, iW, i8, jz, jE, jI, jR, j3
	g5 = m.G0
	b = g5 - 160
	m.G0 = b
	f = l1 & -2
	x = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ba = *(*int32)(unsafe.Add(a, uint32(x+52)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if bb == 0 {
		goto ax
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if ba < (g6-bb)>>2 {
		bd = bb
		goto ay
	}
ax:
	y = 16384
az:
	if y < ba<<2+4000 {
		y = y << 1
		goto az
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if U == 0 {
		goto D
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(g7) < uint32(y) {
		goto D
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = cj
	*(*int32)(unsafe.Add(a, uint32(U+8))) = cj
	bc = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bc
	cm = bc
	ao = U
	ap = bc
aA:
	if ap == 0 {
		goto aB
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = (g9 - ap + -12) >> 2
aB:
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = ao + y
	*(*int32)(unsafe.Add(a, uint32(l0+160))) = ao
	bd = ao + base.B2i32(cm == 0)<<2 + 12
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = bd + ba<<2
	c = bd
aC:
	if c == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l6
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if cn < 1073741824 {
		goto aE
	}
	co = x | 1
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l2
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c+36))) = be
	*(*int32)(unsafe.Add(a, uint32(c+28))) = x + 128
	*(*int32)(unsafe.Add(a, uint32(c+24))) = be
	kg = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = kg
	z = c + 40
	cp = x + 48
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = z + cq<<2
	if cq < 1 {
		goto aG
	}
	cr = 0
	bf = z
aH:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cs
	ct = cr + cs
	ha = *(*int32)(unsafe.Add(a, uint32(cp)))
	if ct < ha {
		cr = ct
		bf = bf + 4
		goto aH
	}
aG:
	cu = 24
	e = *(*int32)(unsafe.Add(a, uint32(f+cu)))
	hb = *(*int32)(unsafe.Add(a, uint32(e+36)))
	cv = *(*int32)(unsafe.Add(a, uint32(e+28)))
	i = hb + cv
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(e+cu))))
	if hc&8 == 0 {
		at = be
		A = cv
		goto E
	}
	hd = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22])))
	if ar == hd {
		goto aI
	}
	he = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22]))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[23]))) = hf + -1
	Fn2386(m, ar)
	a = m.M
	q = ar
aJ:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[7]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+3836)))
	cA = cz + 4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bg = q + -8
	*(*int32)(unsafe.Add(a, uint32(cB))) = bg
	cC = q + -4
	hg = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB | hg&3
	*(*int32)(unsafe.Add(a, uint32(q+28))) = cx
	*(*int32)(unsafe.Add(a, uint32(q+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = cx
	cD = cy + 3824
	hh = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = hh + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cz
	*(*int32)(unsafe.Add(a, uint32(cA))) = bg
	W = q
aK:
	if W != 0 {
		goto aL
	}
	if l4 < 1 {
		goto F
	}
	cE = l4
	bh = l3
aM:
	as = *(*int32)(unsafe.Add(a, uint32(bh)))
	if as&1 != 0 {
		goto G
	}
	hi = *(*int32)(unsafe.Add(a, uint32(as)))
	cF = hi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cF
	if cF != 0 {
		goto G
	}
	Fn2323(m, as)
	a = m.M
G:
	cG = cE + -1
	if cG != 0 {
		cE = cG
		bh = bh + 4
		goto aM
	}
F:
	if l5 == 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if gU+l4 <= l4 {
		goto a
	}
	gV = gU
	ch = l3 + l4<<2
aN:
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if a6&1 != 0 {
		goto H
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	gW = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gW
	if gW != 0 {
		goto H
	}
	Fn2323(m, a6)
	a = m.M
H:
	gX = gV + -1
	if gX != 0 {
		gV = gX
		ch = ch + 4
		goto aN
	}
a:
	gY = l0 + 64
	j9 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if j9 != c {
		goto aO
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = ka
	gZ = l0 + 68
	kb = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = kb + 1
aO:
	Fn4554(m, c)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	g0 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g0
	if a7&g0 != 0 {
		goto I
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a7)))
	g1 = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g1
	if g1 != 0 {
		goto I
	}
	Fn2323(m, a7)
	a = m.M
I:
	g2 = l0 + 160
	a8 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if c != a8+12 {
		goto aP
	}
	an = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = an
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = g3
	kd = *(*int32)(unsafe.Add(a, uint32(an+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = an + kd
	ke = *(*int32)(unsafe.Add(a, uint32(an+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = an + ke<<2 + 12
	g4 = l0 + 172
	ci = *(*int32)(unsafe.Add(a, uint32(g4)))
	if ci == g3 {
		goto aQ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	Fn2574(m, ci, kf)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(g4))) = a8
J:
	a9 = 0
h:
	m.G0 = b + 160
	return a9
i:
	if l5 == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if Z < 1 {
		goto j
	}
	dl = l5 + 16
	dm = l3 + l4<<2
	bt = Z
	aF = 0
	bu = dm
aR:
	dn = aF << 2
	l = *(*int32)(unsafe.Add(a, uint32(dl+dn)))
	if l == 0 {
		goto aS
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(hM+87))))
	if hN&16 != 0 {
		goto aT
	}
aS:
	hO = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hO
	do = 0
	hP = *(*int32)(unsafe.Add(a, _consts[16]))
	dp = b + 80
	hQ = m.G0
	bv = hQ - 16
	m.G0 = bv
	dq = l0 + 88
	aG = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = do
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = dp
	if aG == do {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dr {
		goto k
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ds
	if ds != 0 {
		goto k
	}
	Fn2323(m, aG)
	a = m.M
k:
	aa = Fn3324(m, 16814684, dp)
	a = m.M
	if aa == 0 {
		goto l
	}
	Fn4458(m, l0, hP, aa)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	if du != 0 {
		goto l
	}
	Fn2323(m, aa)
	a = m.M
l:
	m.G0 = bv + 16
b:
	if Z <= aF {
		goto a
	}
	fx = bt
	b2 = bu
aU:
	aS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if aS&1 != 0 {
		goto K
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aS)))
	fy = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fy
	if fy != 0 {
		goto K
	}
	Fn2323(m, aS)
	a = m.M
K:
	fz = fx + -1
	if fz != 0 {
		fx = fz
		b2 = b2 + 4
		goto aU
	}
	goto a
L:
	hL = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(z+i<<2))) = base.B2i32(1073741823 < hL) | bs
	goto i
aD:
	if l1&1 != 0 {
		goto M
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = hC + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = da
	if da != 0 {
		goto M
	}
	Fn2323(m, l1)
	a = m.M
M:
	if l2 == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dc
	if dc != 0 {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, _consts[24]))
	if dd == 0 {
		goto aV
	}
	hD = *(*int32)(unsafe.Add(a, _consts[25]))
	hE = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, l2, 1, hD)
	a = m.M
aV:
	hF = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+24)))
	m.T0[hG].(func(*base.Module, int32))(m, l2)
	a = m.M
m:
	if l4 == 0 {
		goto aW
	}
	de = l4
	bq = l3
aX:
	aD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if aD&1 != 0 {
		goto N
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aD)))
	df = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto N
	}
	Fn2323(m, aD)
	a = m.M
N:
	dg = de + -1
	if dg != 0 {
		de = dg
		bq = bq + 4
		goto aX
	}
aW:
	if l5 == 0 {
		goto O
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if dh < 1 {
		goto O
	}
	di = dh
	br = l3 + l4<<2
aY:
	aE = *(*int32)(unsafe.Add(a, uint32(br)))
	if aE&1 != 0 {
		goto P
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aE)))
	dj = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		goto P
	}
	Fn2323(m, aE)
	a = m.M
P:
	dk = di + -1
	if dk != 0 {
		di = dk
		br = br + 4
		goto aY
	}
O:
	hJ = *(*int32)(unsafe.Add(a, _consts[3]))
	hK = Fn1228(m, hJ)
	a = m.M
	goto J
D:
	ck = l0 + 160
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	V = Fn2573(m, y)
	a = m.M
	if V == 0 {
		c = 0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cl
	*(*int32)(unsafe.Add(a, uint32(V+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(V+4))) = y
	g8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = cl
	ao = V
	ap = g8
	goto aA
aE:
	*(*int32)(unsafe.Add(a, uint32(x))) = cn + 1
	co = x
	goto aF
E:
	if l4 < A {
		goto aZ
	}
	k = A
a0:
	if k < 1 {
		goto Q
	}
	cH = k & 3
	if uint32(k) < 4 {
		cL = 0
		goto a1
	}
	cI = 0
	au = cI
	cJ = cI
a2:
	av = c + au
	aw = l3 + au
	hm = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av+40))) = hm
	cK = 4
	hn = *(*int32)(unsafe.Add(a, uint32(aw+cK)))
	*(*int32)(unsafe.Add(a, uint32(av+44))) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	*(*int32)(unsafe.Add(a, uint32(av+48))) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(av+52))) = hp
	bi = cJ + cK
	if k&2147483644 != bi {
		au = au + 16
		cJ = bi
		goto a2
	}
	if cH == 0 {
		goto Q
	}
	cL = bi
a1:
	cM = cL << 2
	bj = cM + c + 40
	cN = cH
	bk = l3 + cM
a3:
	hq = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = hq
	cO = 4
	cP = cN + -1
	if cP != 0 {
		bj = bj + cO
		cN = cP
		bk = bk + cO
		goto a3
	}
Q:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if hr&4 == 0 {
		goto a4
	}
	if A < l4 {
		goto a5
	}
	bs = 19731580
	goto L
aL:
	hj = *(*int32)(unsafe.Add(a, uint32(e+24)))
	hk = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(z+i<<2+hj&4))) = base.B2i32(1073741823 < hk) | W
	hl = *(*int32)(unsafe.Add(a, uint32(e+28)))
	at = W
	A = hl
	goto E
aI:
	cw = Fn4588(m, 19611248)
	a = m.M
	if cw != 0 {
		q = cw
		goto aJ
	}
	Fn1928(m, 19614452)
	a = m.M
	W = 0
	goto aK
aZ:
	k = l4
	goto a0
a4:
	if l4 <= A {
		goto i
	}
	c7 = l4 - A
	bp = l3 + A<<2
a6:
	aC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if aC&1 != 0 {
		goto R
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aC)))
	c8 = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c8
	if c8 != 0 {
		goto R
	}
	Fn2323(m, aC)
	a = m.M
R:
	c9 = c7 + -1
	if c9 != 0 {
		c7 = c9
		bp = bp + 4
		goto a6
	}
	goto i
a5:
	cQ = l3 + k<<2
	r = l4 - k
	if r != 0 {
		goto a7
	}
	F = 19731580
e:
	if F != 0 {
		bs = F
		goto L
	}
	c4 = r
	bo = cQ
a8:
	aB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if aB&1 != 0 {
		goto S
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aB)))
	c5 = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c5
	if c5 != 0 {
		goto S
	}
	Fn2323(m, aB)
	a = m.M
S:
	c6 = c4 + -1
	if c6 == 0 {
		goto F
	}
	c4 = c6
	bo = bo + 4
	goto a8
a7:
	if !(-1 < r) {
		Fn4503(m, 16937735, 40)
		a = m.M
		F = 0
		goto e
	}
	if 20 < uint32(r) {
		goto a9
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = ht + r<<3
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	if ay == hs {
		goto T
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8]))) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9]))) = hv + -1
	Fn2386(m, ay)
	a = m.M
	bl = ay
ba:
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = -1
	E = bl
bb:
	cT = 0
	X = cT
	az = r + -1
	cU = cT
bc:
	bm = *(*int32)(unsafe.Add(a, uint32(cQ+X)))
	if bm&1 == 0 {
		Y = bm
		goto U
	}
	aA = bm & -2
	cV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cV {
		Y = aA
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cV + 1
	Y = aA
U:
	if cU&1 != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(E+X+16))) = Y
	hw = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+84)))
	cW = hx & 16384
	if az == 0 {
		goto be
	}
	c3 = int32(uint32(cW) >> 14)
bf:
	X = X + 4
	az = az + -1
	cU = c3
	goto bc
bg:
	cS = Fn4493(m)
	a = m.M
	if cS != 0 {
		E = cS
		goto bb
	}
	F = 0
	goto e
T:
	cR = Fn4590(m, 19637168, r)
	a = m.M
	if cR != 0 {
		bl = cR
		goto ba
	}
	F = 0
	goto e
a9:
	if 536870907 < uint32(r) {
		goto bg
	}
	goto T
V:
	F = E
	goto e
W:
	cX = *(*int32)(unsafe.Add(a, _consts[7]))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+3836)))
	cZ = cY + 4
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bn = E + -8
	*(*int32)(unsafe.Add(a, uint32(c0))) = bn
	c1 = E + -4
	hy = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0 | hy&3
	c2 = cX + 3824
	hz = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = hz + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cY
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bn
	goto V
bd:
	*(*int32)(unsafe.Add(a, uint32(E+X+16))) = Y
	if az == 0 {
		goto W
	}
	c3 = 1
	goto bf
be:
	if cW == 0 {
		goto V
	}
	goto W
j:
	h = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if l4 <= h {
		goto X
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if ji&4 != 0 {
		goto X
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if aT+h <= h {
		ai = 0
		goto Y
	}
	fC = 3
	fD = aT & fC
	if uint32(aT+-1) < uint32(fC) {
		fJ = 0
		fK = h
		goto bh
	}
	fE = 0
	fF = h
	L = c + h<<2
	fG = aT & -4
bi:
	jj = *(*int32)(unsafe.Add(a, uint32(L+40)))
	aU = 1
	jk = *(*int32)(unsafe.Add(a, uint32(L+44)))
	jl = *(*int32)(unsafe.Add(a, uint32(L+48)))
	jm = *(*int32)(unsafe.Add(a, uint32(L+52)))
	b3 = fE + base.B2i32(uint32(aU) < uint32(jj)) + base.B2i32(uint32(aU) < uint32(jk)) + base.B2i32(uint32(aU) < uint32(jl)) + base.B2i32(uint32(aU) < uint32(jm))
	fH = fF + 4
	fI = fG + -4
	if fI != 0 {
		fE = b3
		fF = fH
		L = L + 16
		fG = fI
		goto bi
	}
	if fD == 0 {
		ai = b3
		goto Y
	}
	fJ = b3
	fK = fH
bh:
	fL = fJ
	fM = fD
	b4 = fK<<2 + c + 40
bj:
	jn = *(*int32)(unsafe.Add(a, uint32(b4)))
	fN = fL + base.B2i32(1 < uint32(jn))
	fO = fM + -1
	if fO != 0 {
		fL = fN
		fM = fO
		b4 = b4 + 4
		goto bj
	}
	ai = fN
Y:
	jo = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if fB == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fB+8)))
	if fP == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h - fP
	fQ = b + 64
	jp = m.G0
	N = jp - 48
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = fQ
	fR = N + 12
	Fn3245(m, fR)
	a = m.M
	jq = Fn3325(m, fR, 16914838, fQ)
	a = m.M
	if -1 < jq {
		goto bk
	}
	Fn3249(m, N+12)
	a = m.M
	fS = 0
bl:
	m.G0 = N + 48
	fY = 16835006
	j = fS
bm:
	if j == 0 {
		goto a
	}
	if ai == 0 {
		goto bn
	}
	if l4 == 1 {
		goto bo
	}
	fZ = 16835006
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	if ai == 1 {
		goto bq
	}
	f0 = 16835006
br:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f0
	f1 = b + 32
	jv = m.G0
	P = jv - 48
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f1
	f2 = P + 12
	Fn3245(m, f2)
	a = m.M
	jw = Fn3325(m, f2, 17007838, f1)
	a = m.M
	if -1 < jw {
		goto bs
	}
	Fn3249(m, P+12)
	a = m.M
	b5 = 0
bt:
	m.G0 = P + 48
	if b5 != 0 {
		Q = b5
		f6 = 16892607
		goto aa
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f3 {
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f4
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f5 == 0 {
		aW = j
		goto ab
	}
	jy = *(*int32)(unsafe.Add(a, _consts[25]))
	jz = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, jy)
	a = m.M
	aW = j
ab:
	jJ = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ+24)))
	m.T0[jK].(func(*base.Module, int32))(m, aW)
	a = m.M
	goto a
f:
	fA = aF + 1
	if fA != Z {
		bt = bt + -1
		aF = fA
		bu = bu + 4
		goto aR
	}
	goto j
bu:
	*(*int32)(unsafe.Add(a, uint32(fp))) = G
	goto f
aT:
	G = *(*int32)(unsafe.Add(a, uint32(dm+dn)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+72)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if i <= aH {
		goto ac
	}
	dv = bw + aH<<2 + 16
	bx = aH
	by = dv
bv:
	hR = *(*int32)(unsafe.Add(a, uint32(by)))
	if hR != l {
		goto bw
	}
	fn = bx
bx:
	fo = 2
	fp = z + fn<<(uint(fo)%32)
	jd = *(*int32)(unsafe.Add(a, uint32(fp)))
	if uint32(jd) < uint32(fo) {
		goto bu
	}
	je = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = je
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	fq = 0
	jf = *(*int32)(unsafe.Add(a, _consts[16]))
	fr = b + 96
	jg = m.G0
	b1 = jg - 16
	m.G0 = b1
	fs = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fq
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fr
	if aR == fq {
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ft {
		goto n
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fu
	if fu != 0 {
		goto n
	}
	Fn2323(m, aR)
	a = m.M
n:
	ah = Fn3324(m, 17030181, fr)
	a = m.M
	if ah == 0 {
		goto o
	}
	Fn4458(m, l0, jf, ah)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fv {
		goto o
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fw
	if fw != 0 {
		goto o
	}
	Fn2323(m, ah)
	a = m.M
o:
	m.G0 = b1 + 16
	goto b
c:
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fk {
		goto b
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fl
	if fl != 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, _consts[24]))
	if fm == 0 {
		goto by
	}
	i7 = *(*int32)(unsafe.Add(a, _consts[25]))
	i8 = m.T0[fm].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, i7)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+24)))
	m.T0[ja].(func(*base.Module, int32))(m, d)
	a = m.M
	goto b
p:
	i4 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	fd = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[16]))
	fe = b + 112
	i6 = m.G0
	b0 = i6 - 16
	m.G0 = b0
	ff = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fd
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = fe
	if aQ == fd {
		goto q
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fg {
		goto q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fh
	if fh != 0 {
		goto q
	}
	Fn2323(m, aQ)
	a = m.M
q:
	ag = Fn3324(m, 17030322, fe)
	a = m.M
	if ag == 0 {
		goto r
	}
	Fn4458(m, l0, i5, ag)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fi {
		goto r
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fj
	if fj != 0 {
		goto r
	}
	Fn2323(m, ag)
	a = m.M
r:
	m.G0 = b0 + 16
	goto b
bz:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if at != 0 {
		goto bA
	}
	dz = e + 32
	hT = *(*int32)(unsafe.Add(a, uint32(dz)))
	if hT == 0 {
		goto g
	}
	hU = *(*int32)(unsafe.Add(a, uint32(f+20)))
	dA = 0
	dB = 0
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[26])))
	if aJ == dB {
		goto bB
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[26]))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[27]))) = hW + -1
	Fn2386(m, aJ)
	a = m.M
	B = aJ
bC:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = 0
	dD = *(*int32)(unsafe.Add(a, _consts[7]))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+3836)))
	dF = dE + 4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bC = B + -8
	*(*int32)(unsafe.Add(a, uint32(dG))) = bC
	dH = B + -4
	hX = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dG | hX&3
	*(*int32)(unsafe.Add(a, uint32(B+16))) = dA
	*(*int32)(unsafe.Add(a, uint32(B+8))) = dA
	dI = dD + 3824
	hY = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = hY + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dE
	*(*int32)(unsafe.Add(a, uint32(dF))) = bC
	d = B
bD:
	if d == 0 {
		goto b
	}
	dJ = e + 32
	hZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hZ < 1 {
		goto ad
	}
	dK = 0
	bD = dK
	dL = dK
bE:
	h0 = *(*int32)(unsafe.Add(a, uint32(e+72)))
	dM = *(*int32)(unsafe.Add(a, uint32(h0+bD<<2+16)))
	bE = dl
	dN = Z
	bF = dL
bF:
	n = *(*int32)(unsafe.Add(a, uint32(bE)))
	if n == dM {
		goto bG
	}
	dO = Fn2344(m, dM, n, 2)
	a = m.M
	if 0 < dO {
		goto bH
	}
	if 0 <= dO {
		aK = bF
		goto ae
	}
	goto c
bI:
	bz = dv
	bA = aH
bJ:
	hS = *(*int32)(unsafe.Add(a, uint32(bz)))
	dx = Fn2344(m, l, hS, 2)
	a = m.M
	if 0 < dx {
		goto bK
	}
	bB = int32(uint32(dx)>>27) & 16
bL:
	if bB == 0 {
		goto bM
	}
	switch bB + -16 {
	default:
		goto b
	case 1, 2, 3:
		goto bz
	case 4:
		fn = bA
		goto bx
	}
bw:
	dw = bx + 1
	if i != dw {
		bx = dw
		by = by + 4
		goto bv
	}
	goto bI
bM:
	dy = bA + 1
	if i != dy {
		bz = bz + 4
		bA = dy
		goto bJ
	}
	goto ac
bK:
	bB = 20
	goto bL
bA:
	bX = G & -2
	bY = *(*int32)(unsafe.Add(a, uint32(at+4)))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+87))))
	if iZ&32 != 0 {
		goto bN
	}
	if bY == 19614240 {
		goto bO
	}
	i0 = Fn2866(m, bY, 19614240)
	a = m.M
	if i0 == 0 {
		goto bP
	}
bO:
	i1 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, i1, 16789825)
	a = m.M
	bZ = -1
af:
	if bZ == -1 {
		goto b
	}
	if G&1 != 0 {
		goto f
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(G)))
	fc = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto f
	}
	Fn2323(m, G)
	a = m.M
	goto f
g:
	eh = *(*int32)(unsafe.Add(a, uint32(dz)))
	if i <= eh {
		goto p
	}
	ac = i - eh
	if -1 < ac {
		goto bQ
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	p = 0
ag:
	if p != 0 {
		goto bR
	}
	eu = 0
	iE = *(*int32)(unsafe.Add(a, _consts[3]))
	ev = iE + 88
	aO = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu
	if aO == eu {
		goto s
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto s
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto s
	}
	Fn2323(m, aO)
	a = m.M
s:
	goto p
bS:
	d = dB
	goto bD
bB:
	dC = Fn4588(m, 19608672)
	a = m.M
	if dC == 0 {
		goto bS
	}
	B = dC
	goto bC
ad:
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ee {
		goto g
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ef
	if ef != 0 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, _consts[24]))
	if eg == 0 {
		goto bT
	}
	iv = *(*int32)(unsafe.Add(a, _consts[25]))
	iw = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, iv)
	a = m.M
bT:
	ix = *(*int32)(unsafe.Add(a, uint32(d+4)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix+24)))
	m.T0[iy].(func(*base.Module, int32))(m, d)
	a = m.M
	goto g
bU:
	if aK == 0 {
		goto ad
	}
	dV = 17032464
	dW = Fn9540(m, dV)
	a = m.M
	if -1 < dW {
		goto bV
	}
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, id, 16876201)
	a = m.M
	s = ic
bW:
	if s == 0 {
		goto c
	}
	t = Fn594(m, d, 16903895)
	a = m.M
	if t != 0 {
		goto bX
	}
	u = 0
bY:
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d2
	if d2 != 0 {
		goto ah
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d3 == 0 {
		goto bZ
	}
	il = *(*int32)(unsafe.Add(a, _consts[25]))
	im = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, s, 1, il)
	a = m.M
bZ:
	in = *(*int32)(unsafe.Add(a, uint32(s+4)))
	io = *(*int32)(unsafe.Add(a, uint32(in+24)))
	m.T0[io].(func(*base.Module, int32))(m, s)
	a = m.M
ah:
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	d4 = 0
	ip = *(*int32)(unsafe.Add(a, _consts[16]))
	d5 = b + 144
	iq = m.G0
	bK = iq - 16
	m.G0 = bK
	d6 = l0 + 88
	aL = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d4
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = d5
	if aL == d4 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d8
	if d8 != 0 {
		goto t
	}
	Fn2323(m, aL)
	a = m.M
t:
	ab = Fn3324(m, 17029960, d5)
	a = m.M
	if ab == 0 {
		goto u
	}
	Fn4458(m, l0, ip, ab)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea
	if ea != 0 {
		goto u
	}
	Fn2323(m, ab)
	a = m.M
u:
	m.G0 = bK + 16
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ec
	if ec != 0 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, _consts[24]))
	if ed == 0 {
		goto b0
	}
	ir = *(*int32)(unsafe.Add(a, _consts[25]))
	is = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, u, 1, ir)
	a = m.M
b0:
	it = *(*int32)(unsafe.Add(a, uint32(u+4)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+24)))
	m.T0[iu].(func(*base.Module, int32))(m, u)
	a = m.M
	goto c
b1:
	dU = bD + 1
	ib = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dU < ib {
		bD = dU
		dL = aK
		goto bE
	}
	goto bU
ae:
	dT = dN + -1
	if dT != 0 {
		bE = bE + 4
		dN = dT
		bF = aK
		goto bF
	}
	goto b1
ai:
	aK = bF + 1
	goto ae
bG:
	if n == 0 {
		goto aj
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+84)))
	if h7&33554432 == 0 {
		goto aj
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
b2:
	h8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dS = d + 8
	bI = *(*int32)(unsafe.Add(a, uint32(dS)))
	if h8 <= bI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = bI + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(h9+bI<<2))) = n
	bJ = 0
ak:
	if bJ != 0 {
		goto c
	}
	goto ai
bH:
	if n == 0 {
		goto al
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+84)))
	if h2&33554432 == 0 {
		goto al
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dP {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dP + 1
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dQ = d + 8
	bG = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if h3 <= bG {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bG + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(h4+bG<<2))) = n
	bH = 0
am:
	if bH != 0 {
		goto c
	}
	goto ai
al:
	Fn4503(m, 16937432, 569)
	a = m.M
	bH = -1
	goto am
b5:
	h5 = Fn1700(m, d, n)
	a = m.M
	bH = h5
	goto am
aj:
	Fn4503(m, 16937432, 569)
	a = m.M
	bJ = -1
	goto ak
b3:
	ia = Fn1700(m, d, n)
	a = m.M
	bJ = ia
	goto ak
bV:
	dX = 0
	ie = Fn3308(m, dV, dW, 1, dX, dX)
	a = m.M
	s = ie
	goto bW
bX:
	ig = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig+87))))
	if ih&2 == 0 {
		goto b6
	}
	ii = *(*int32)(unsafe.Add(a, uint32(t+12)))
	dY = ii
b7:
	ij = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ik = Fn3437(m, s, dY, ij)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto an
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d0
	if d0 != 0 {
		goto an
	}
	Fn2323(m, t)
	a = m.M
an:
	u = ik
	goto bY
b6:
	dY = t + 16
	goto b7
bR:
	C = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if i <= C {
		goto ao
	}
	ey = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bM = (i - C) & 3
	if bM == 0 {
		bP = C
		goto b8
	}
	bN = ey
	bO = C<<2 + bw + 16
	ez = bM
b9:
	iF = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = iF
	eA = 4
	eB = ez + -1
	if eB != 0 {
		bN = bN + eA
		bO = bO + eA
		ez = eB
		goto b9
	}
	bP = C + bM
b8:
	if 4294967292 < uint32(C-i) {
		goto ao
	}
	eC = 2
	eD = bP << (uint(eC) % 32)
	H = eD + bw + 28
	I = ey + (eD - C<<(uint(eC)%32))
	eE = i - bP
ca:
	iG = *(*int32)(unsafe.Add(a, uint32(H+-12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	*(*int32)(unsafe.Add(a, uint32(I+4))) = iH
	eF = -4
	iI = *(*int32)(unsafe.Add(a, uint32(H+eF)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I+12))) = iJ
	eG = 16
	eH = eE + eF
	if eH != 0 {
		H = H + eG
		I = I + eG
		eE = eH
		goto ca
	}
ao:
	iK = m.G0
	J = iK - 16
	m.G0 = J
	bQ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if 749 < bQ {
		g = 0
		goto d
	}
	eI = Fn3380(m, l, J+12)
	a = m.M
	if eI != 0 {
		goto cb
	}
	g = 0
d:
	m.G0 = J + 16
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= eX {
		goto ap
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto ap
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[24]))
	if eZ == 0 {
		goto cc
	}
	iO = *(*int32)(unsafe.Add(a, _consts[25]))
	iP = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, p, 1, iO)
	a = m.M
cc:
	iQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+24)))
	m.T0[iR].(func(*base.Module, int32))(m, p)
	a = m.M
ap:
	if g == 0 {
		goto p
	}
	iS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	e0 = 0
	iT = *(*int32)(unsafe.Add(a, _consts[16]))
	e1 = b + 128
	iU = m.G0
	bW = iU - 16
	m.G0 = bW
	e2 = l0 + 88
	aP = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e0
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = e1
	if aP == e0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e4
	if e4 != 0 {
		goto v
	}
	Fn2323(m, aP)
	a = m.M
v:
	af = Fn3324(m, 16977327, e1)
	a = m.M
	if af == 0 {
		goto w
	}
	Fn4458(m, l0, iT, af)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	if e6 != 0 {
		goto w
	}
	Fn2323(m, af)
	a = m.M
w:
	m.G0 = bW + 16
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e7 {
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e8
	if e8 != 0 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e9 == 0 {
		goto cd
	}
	iV = *(*int32)(unsafe.Add(a, _consts[25]))
	iW = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, iV)
	a = m.M
cd:
	iX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX+24)))
	m.T0[iY].(func(*base.Module, int32))(m, g)
	a = m.M
	goto b
bQ:
	ei = 0
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[26])))
	if aN == ei {
		goto ce
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[26]))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27]))) = iA + -1
	Fn2386(m, aN)
	a = m.M
	o = aN
cf:
	if ac != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
ch:
	eo = *(*int32)(unsafe.Add(a, _consts[7]))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+3836)))
	eq = ep + 4
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bL = o + -8
	*(*int32)(unsafe.Add(a, uint32(er))) = bL
	es = o + -4
	iC = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = er | iC&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ac
	et = eo + 3824
	iD = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = iD + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ep
	*(*int32)(unsafe.Add(a, uint32(eq))) = bL
	p = o
	goto ag
aq:
	p = en
	goto ag
ce:
	ej = Fn4588(m, 19608672)
	a = m.M
	if ej == 0 {
		en = ei
		goto aq
	}
	o = ej
	goto cf
cg:
	ek = Fn2580(m, ac, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = ek
	if ek != 0 {
		goto ch
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < el {
		goto ar
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = em
	if em != 0 {
		goto ar
	}
	Fn2323(m, o)
	a = m.M
ar:
	iB = Fn4493(m)
	a = m.M
	en = iB
	goto aq
cb:
	ad = Fn2579(m, 160)
	a = m.M
	if ad == 0 {
		goto ci
	}
	eJ = 0
	if !(eJ < bQ) {
		Fn2582(m, ad)
		a = m.M
		g = eJ
		goto d
	}
	eK = 0
	bR = eK
	ae = eK
	eL = bQ
	K = 2147483647
cj:
	iM = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bS = *(*int32)(unsafe.Add(a, uint32(iM+bR)))
	iN = Fn3440(m, l, bS)
	a = m.M
	if iN != 0 {
		v = ae
		bV = K
		goto as
	}
	eM = Fn3380(m, bS, J+8)
	a = m.M
	if eM == 0 {
		goto ck
	}
	eN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eP = 6
	eQ = base.I32_div_s((eO+eN)<<1+eP, eP)
	eR = K + -1
	if eQ < eR {
		goto cl
	}
	bT = eR
cm:
	bU = Fn5864(m, eI, eN, eM, eO, bT, ad)
	a = m.M
	if bT < bU {
		v = ae
		bV = K
		goto as
	}
	eS = base.B2i32(ae == 0) | base.B2i32(bU < K)
	if eS != 0 {
		goto cn
	}
	eT = K
co:
	if eS != 0 {
		goto cp
	}
	eU = ae
cq:
	v = eU
	bV = eT
as:
	eV = eL + -1
	if eV != 0 {
		bR = bR + 4
		ae = v
		eL = eV
		K = bV
		goto cj
	}
	Fn2582(m, ad)
	a = m.M
	if v != 0 {
		goto cr
	}
	g = 0
	goto d
ci:
	iL = Fn4493(m)
	a = m.M
	g = iL
	goto d
ck:
	Fn2582(m, ad)
	a = m.M
	g = 0
	goto d
cl:
	bT = eQ
	goto cm
cn:
	eT = bU
	goto co
cp:
	eU = bS
	goto cq
cr:
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		g = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eW + 1
	g = v
	goto d
bN:
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fa + 1
cs:
	fb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fb {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fb + 1
ct:
	i2 = Fn1946(m, at, l, bX)
	a = m.M
	bZ = i2
	goto af
bP:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bZ = -1
	goto af
by:
	jb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+24)))
	m.T0[jc].(func(*base.Module, int32))(m, d)
	a = m.M
	goto b
X:
	if h <= l4 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if b7 != 0 {
		goto cu
	}
	w = 0
cv:
	R = h - w
	if R <= l4 {
		goto cw
	}
	gk = h - (w + l4)
	gl = gk & 3
	if 4294967292 < uint32(w-h+l4) {
		gs = 0
		gt = l4
		goto cx
	}
	gm = 0
	gn = l4
	gp = gk & -4
	S = c + l4<<2
cy:
	jM = *(*int32)(unsafe.Add(a, uint32(S+40)))
	aX = 1
	jN = *(*int32)(unsafe.Add(a, uint32(S+44)))
	jO = *(*int32)(unsafe.Add(a, uint32(S+48)))
	jP = *(*int32)(unsafe.Add(a, uint32(S+52)))
	b8 = gm + base.B2i32(jM == aX) + base.B2i32(jN == aX) + base.B2i32(jO == aX) + base.B2i32(jP == aX)
	gq = gn + 4
	gr = gp + -4
	if gr != 0 {
		gm = b8
		gn = gq
		gp = gr
		S = S + 16
		goto cy
	}
	if gl == 0 {
		ca = b8
		goto cz
	}
	gs = b8
	gt = gq
cx:
	gu = gs
	gv = gl
	b9 = gt<<2 + c + 40
cA:
	jQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	gw = gu + base.B2i32(jQ == 1)
	gx = gv + -1
	if gx != 0 {
		gu = gw
		gv = gx
		b9 = b9 + 4
		goto cA
	}
	ca = gw
cz:
	if ca != 0 {
		goto cB
	}
cw:
	if w == 0 {
		goto x
	}
	jR = base.B2i32(R < k)
	if R < k {
		goto cC
	}
	aY = 0
cD:
	if w <= aY {
		goto x
	}
	if R < k {
		goto cE
	}
	gy = R
cF:
	cb = aY<<2 + b7 + 16
	gz = aY
	aZ = gy<<2 + c + 40
cG:
	jS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1 < uint32(jS) {
		goto cH
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if gA < 1073741824 {
		goto cI
	}
	gB = a0 | 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gB
cH:
	gC = 4
	gD = gz + 1
	if gD < w {
		cb = cb + gC
		gz = gD
		aZ = aZ + gC
		goto cG
	}
x:
	jT = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if jT < 1 {
		a9 = c
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if i <= cc {
		a9 = c
		goto h
	}
	gE = i - cc
	a1 = cc<<2 + 40
	a2 = 0
cK:
	gF = c + a1
	jU = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1 < uint32(jU) {
		am = a2
		goto at
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if a3 == 0 {
		goto cL
	}
	jV = *(*int32)(unsafe.Add(a, uint32(e+72)))
	ak = *(*int32)(unsafe.Add(a, uint32(jV+a1+-24)))
	cd = b + 156
	jW = m.G0
	D = jW - 16
	m.G0 = D
	ce = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if ce == 19614240 {
		goto y
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ce+84)))
	if jX&536870912 != 0 {
		goto y
	}
	jY = Fn2866(m, ce, 19614240)
	a = m.M
	if jY != 0 {
		goto y
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	cf = -1
au:
	m.G0 = D + 16
	if cf <= -1 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cg != 0 {
		goto cM
	}
cL:
	am = a2 + 1
at:
	gT = gE + -1
	if gT != 0 {
		gE = gT
		a1 = a1 + 4
		a2 = am
		goto cK
	}
	if am == 0 {
		a9 = c
		goto h
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	Fn4059(m, l0, e, am, -1, z, j6)
	a = m.M
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if h == 1 {
		goto cN
	}
	fT = 16835006
cO:
	fU = 48
	fV = b + fU
	js = m.G0
	O = js - fU
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fV
	fW = O + 12
	Fn3245(m, fW)
	a = m.M
	jt = Fn3325(m, fW, 16919573, fV)
	a = m.M
	if -1 < jt {
		goto cP
	}
	Fn3249(m, O+12)
	a = m.M
	fX = 0
cQ:
	m.G0 = O + 48
	fY = fT
	j = fX
	goto bm
bk:
	jr = Fn3264(m, N+12)
	a = m.M
	fS = jr
	goto bl
cN:
	fT = 17038680
	goto cO
cP:
	ju = Fn3264(m, O+12)
	a = m.M
	fX = ju
	goto cQ
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	if l4 == 1 {
		goto cR
	}
	f7 = 16892607
cS:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f7
	*(*int32)(unsafe.Add(a, uint32(b))) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f8 = 0
	jB = *(*int32)(unsafe.Add(a, _consts[16]))
	jC = m.G0
	b6 = jC - 16
	m.G0 = b6
	f9 = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = f8
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b
	if aV == f8 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gb
	if gb != 0 {
		goto z
	}
	Fn2323(m, aV)
	a = m.M
z:
	aj = Fn3324(m, 16865218, b)
	a = m.M
	if aj == 0 {
		goto A
	}
	Fn4458(m, l0, jB, aj)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gc {
		goto A
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gd
	if gd != 0 {
		goto A
	}
	Fn2323(m, aj)
	a = m.M
A:
	m.G0 = b6 + 16
	ge = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ge {
		goto av
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto av
	}
	gg = *(*int32)(unsafe.Add(a, _consts[24]))
	if gg == 0 {
		goto cT
	}
	jD = *(*int32)(unsafe.Add(a, _consts[25]))
	jE = m.T0[gg].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, jD)
	a = m.M
cT:
	jF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF+24)))
	m.T0[jG].(func(*base.Module, int32))(m, j)
	a = m.M
av:
	gh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gh {
		goto a
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gi
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, _consts[24]))
	if gj == 0 {
		goto cU
	}
	jH = *(*int32)(unsafe.Add(a, _consts[25]))
	jI = m.T0[gj].(func(*base.Module, int32, int32, int32) int32)(m, Q, 1, jH)
	a = m.M
cU:
	aW = Q
	goto ab
bn:
	jA = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = jA
	f6 = 16822666
	goto aa
bo:
	fZ = 17038680
	goto bp
bq:
	f0 = 17038680
	goto br
bs:
	jx = Fn3264(m, P+12)
	a = m.M
	b5 = jx
	goto bt
cR:
	f7 = f6
	goto cS
cB:
	j7 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	Fn4059(m, l0, e, ca, w, z, j7)
	a = m.M
	goto a
cu:
	jL = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	w = jL
	goto cv
cC:
	aY = k - R
	goto cD
cE:
	gy = k
	goto cF
cI:
	*(*int32)(unsafe.Add(a, uint32(a0))) = gA + 1
	gB = a0
	goto cJ
cM:
	j5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = base.B2i32(1073741823 < j5) | cg
	am = a2
	goto at
y:
	jZ = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if jZ != 19646544 {
		goto cV
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if gG != -1 {
		gP = gG
		goto aw
	}
cV:
	gH = Fn2347(m, ak)
	a = m.M
	if gH != -1 {
		gP = gH
		goto aw
	}
	T = Fn4477(m)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	gI = *(*int32)(unsafe.Add(a, _consts[16]))
	if j0 == gI {
		goto cW
	}
	Fn4456(m, T)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	cf = -1
	goto au
aw:
	j4 = Fn1934(m, a3, ak, gP, D+12)
	a = m.M
	if j4 != -3 {
		goto cX
	}
	a4 = 0
	a5 = -1
C:
	*(*int32)(unsafe.Add(a, uint32(cd))) = a4
	cf = a5
	goto au
cW:
	gJ = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if gJ != 19614240 {
		goto cY
	}
	gL = 17017318
	gM = gI
cZ:
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	j3 = Fn4454(m, gM, gL, D)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gN {
		goto B
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gO
	if gO != 0 {
		goto B
	}
	Fn2323(m, T)
	a = m.M
	goto B
cY:
	j1 = Fn2866(m, gJ, 19614240)
	a = m.M
	if j1 != 0 {
		goto c0
	}
	gK = 17017359
c1:
	j2 = *(*int32)(unsafe.Add(a, _consts[16]))
	gL = gK
	gM = j2
	goto cZ
c0:
	gK = 17017318
	goto c1
cX:
	al = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if al == 0 {
		gQ = 0
		a4 = gQ
		a5 = gQ
		goto C
	}
	gR = 1
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		a4 = al
		a5 = gR
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gS + 1
	a4 = al
	a5 = gR
	goto C
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = c
	goto J
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dp, hj, b, dq, R, s, dr, f, ai, bT, h, ds, dt, t, du, dv int32
	var dw, dx, dy, dz, dA, dB, hk, dC, S, bU, dD, dE, dF, hl, dG, hm int32
	var aj, dH, bV, dI, hn, ak, ho, dJ, al, dK, am, an, hp, ao, dL, hq int32
	var k, ap, bW, aq, dM, dN, ar, as, dO, bX, dP, bY, at, bZ, b0, b1 int32
	var dQ, au, b2, av, hr, dR, aw, ax, dS, hs, dT, u, ht, hu, dU, hv int32
	var T, b3, dV, dW, dX, hw, dY, hx, ay, dZ, b4, d0, hy, az, hz, d1 int32
	var aA, d2, aB, aC, hA, aD, d3, hB, l, aE, d4, d5, aF, aG, d6, b5 int32
	var d7, b6, aH, b7, b8, b9, d8, aI, ca, aJ, hC, d9, aK, aL, ea, hD int32
	var eb, v, hE, cb, ec, ed, ee, hF, ef, eg, hG, eh, cc, hH, hI, w int32
	var hJ, cd, e, ei, ej, G, ce, aM, ek, cf, cg, ch, el, ci, em, en int32
	var cj, hK, hL, ck, U, eo, cl, hM, x, cm, hN, hO, hP, ep, eq, H int32
	var hQ, er, es, hR, et, hS, eu, ev, hT, ew, ex, ey, hU, V, ez, eA int32
	var eB, aN, aO, cn, eC, hV, aP, hW, hX, hY, co, cp, eD, eE, eF, hZ int32
	var eG, h0, eH, h1, h2, aQ, h3, h4, h5, cq, eI, h6, eJ, h7, eK, h8 int32
	var h9, i, ia, y, ib, ic, j, eL, z, I, id, J, eM, ie, ig, ih int32
	var eN, cr, cs, eO, ct, ii, eP, eQ, K, eR, cu, cv, n, eS, ij, ik int32
	var eT, il, W, cw, eU, eV, eW, im, eX, in, aR, eY, cx, eZ, io, aS int32
	var ip, e0, aT, e1, aU, aV, iq, aW, e2, ir, o, aX, e3, e4, aY, aZ int32
	var e5, cy, a0, cz, e6, cA, cB, cC, e7, a1, cD, a2, is, e8, a3, a4 int32
	var e9, it, fa, X, cE, fb, iu, fc, iv, fd, cF, iw, Y, cG, fe, ff int32
	var fg, ix, fh, iy, a5, fi, cH, fj, iz, a6, iA, fk, a7, fl, a8, a9 int32
	var iB, ba, fm, iC, p, bb, fn, fo, bc, bd, fp, cI, fq, be, cJ, fr int32
	var cK, cL, cM, fs, bf, cN, bg, iD, ft, bh, bi, fu, iE, L, fv, iF int32
	var fw, iG, iH, iI, bj, iJ, iK, iL, fx, fy, fz, Z, cO, bk, fA, fB int32
	var bl, fC, fD, bm, cP, iM, iN, cQ, bn, fE, fF, aa, bo, bp, fG, N int32
	var fH, cR, fI, fJ, iO, iP, cS, fK, fL, iQ, iR, cT, fM, fN, cU, fO int32
	var fP, iS, iT, fQ, fR, fS, fT, bq, br, fU, A, fV, fW, bs, fX, cV int32
	var fY, bt, fZ, f0, f1, f2, f3, f4, B, ab, f5, iU, cW, cX, f6, f7 int32
	var bu, iV, f8, iW, f9, bv, iX, ga, gb, q, gc, gd, ge, gf, cY, gg int32
	var cZ, c0, gh, iY, iZ, gi, C, c1, i0, i1, c2, c3, gj, gk, O, c4 int32
	var gl, gm, bw, i2, bx, i3, i4, i5, i6, i7, gn, i8, gp, ac, c5, gq int32
	var gr, gs, i9, gt, ja, by, gu, c6, gv, jb, bz, jc, gw, bA, gx, bB int32
	var bC, jd, bD, gy, je, c7, P, g, jf, jg, gz, gA, jh, gB, ji, r int32
	var jj, jk, jl, jm, ad, jn, bE, jo, gC, D, jp, ae, c8, gD, gE, gF int32
	var jq, gG, jr, bF, gH, c9, gI, js, bG, jt, gJ, bH, gK, bI, bJ, ju int32
	var bK, gL, jv, da, bL, Q, gM, jw, jx, jy, jz, jA, db, gN, jB, jC int32
	var jD, jE, gO, af, dc, gP, gQ, gR, jF, gS, jG, bM, gT, dd, gU, jH int32
	var bN, jI, gV, bO, gW, bP, bQ, jJ, bR, gX, jK, de, gY, E, df, gZ int32
	var jL, jM, g0, jN, dg, jO, g1, jP, jQ, jR, jS, g2, jT, g3, g4, jU int32
	var jV, ag, dh, di, dj, g5, ah, jW, jX, g6, jY, g7, dk, g8, jZ, F int32
	var dl, j0, j1, g9, j2, ha, hb, hc, j3, j4, j5, dm, hd, bS, j6, j7 int32
	var j8, he, j9, hf, ka, dn, do, hg, c, d int32
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int64
	var kH, kI, kJ, kK, hh, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV int64
	var kW, hi, kX, kY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hm, ho, hp, hx, hz, hA, hT, in, ip, iq, iy, iA, iB, iK, iN, ja
	_, _, _, _, _, _, _, _, _ = jc, jd, jg, jr, jt, ju, jG, jI, jJ
	dp = 0
	hj = m.G0
	b = hj - 32
	m.G0 = b
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dq == dp {
		ef = dp
		goto B
	}
	R = dq
V:
	s = R + 20
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if dr < 1 {
		goto C
	}
	f = R + 12
	ai = R + 24
	bT = dr
	h = 0
W:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	dt = h << 5
	t = ds + dt
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	if du&-2 != 258 {
		cb = bT
		ec = h
		goto D
	}
	if du == 258 {
		goto X
	}
	dv = 102
Y:
	*(*int32)(unsafe.Add(a, uint32(t))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(t+20)))
	dx = 16
	dy = *(*int32)(unsafe.Add(a, uint32(t+dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(t+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(t+8)))
	dB = *(*int32)(unsafe.Add(a, uint32(t+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	hk = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hk
	dC = b + dx
	S = bT + 1
	bU = *(*int32)(unsafe.Add(a, uint32(dC)))
	if bU != 0 {
		goto Z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if S < dD {
		goto aa
	}
	dE = S
ab:
	dF = dE + dD
	hl = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dG = Fn2580(m, dF, hl)
	a = m.M
	if dG != 0 {
		am = dG
		an = dF
		goto f
	}
	hm = Fn4493(m)
	a = m.M
	ao = -1
m:
	if ao != -1 {
		goto ac
	}
	c = b
	d = -1
a:
	m.G0 = c + 32
	return d
B:
	eg = Fn4545(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = eg
	if 0 <= eg {
		goto ad
	}
	c = b
	d = -1
	goto a
ae:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = hF
	goto B
C:
	ee = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if ee != 0 {
		R = ee
		goto V
	}
	goto ae
D:
	ed = ec + 1
	if ed < cb {
		bT = cb
		h = ed
		goto W
	}
	goto C
X:
	dv = 99
	goto Y
ac:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	hq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hq
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = k + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	bW = -1
	if ap == 0 {
		c = b
		d = bW
		goto a
	}
	aq = h + 1
	if k <= h {
		dT = dL
		goto af
	}
	if (k-h)&1 != 0 {
		goto ag
	}
	dO = ap
	bX = k
ah:
	if k == aq {
		goto ai
	}
	bY = dO
	bZ = bX << 5
	b1 = bX
	dP = bY
	at = bZ
	b0 = b1
aj:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	au = dQ + at
	b2 = -64
	av = dQ + dP<<5 + b2
	kf = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = ki
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = hr + at
	aw = dR + -32
	ax = dR + b2
	kj = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = km
	dS = b0 + -2
	if h < dS {
		bY = b0 + -1
		bZ = at + b2
		b1 = dS
		dP = bY
		at = bZ
		b0 = b1
		goto aj
	}
ai:
	hs = *(*int32)(unsafe.Add(a, uint32(f)))
	dT = hs
af:
	u = dT + dt
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = dy
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = dB
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967353
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hu
	dU = b + 16
	hv = *(*int32)(unsafe.Add(a, uint32(s)))
	T = hv + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if b3 != 0 {
		goto ak
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if T < dV {
		goto al
	}
	dW = T
am:
	dX = dW + dV
	hw = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dY = Fn2580(m, dX, hw)
	a = m.M
	if dY != 0 {
		aB = dY
		aC = dX
		goto g
	}
	hx = Fn4493(m)
	a = m.M
	aD = -1
n:
	if aD == -1 {
		c = b
		d = bW
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	hB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hB
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = l + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE == 0 {
		c = b
		d = bW
		goto a
	}
	if l <= aq {
		eb = d3
		goto an
	}
	if (h-l)&1 == 0 {
		goto ao
	}
	d6 = aE
	b5 = l
ap:
	if l+-2 == h {
		goto aq
	}
	b6 = d6
	b7 = b5 << 5
	b9 = b5
	d7 = b6
	aH = b7
	b8 = b9
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = d8 + aH
	ca = -64
	aJ = d8 + d7<<5 + ca
	kr = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = ku
	hC = *(*int32)(unsafe.Add(a, uint32(f)))
	d9 = hC + aH
	aK = d9 + -32
	aL = d9 + ca
	kv = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = ky
	ea = b8 + -2
	if aq < ea {
		b6 = b8 + -1
		b7 = aH + ca
		b9 = ea
		d7 = b6
		aH = b7
		b8 = b9
		goto ar
	}
aq:
	hD = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = hD
an:
	v = eb + aq<<5
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dy
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(v))) = 37
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dB
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = hE
	ec = h + 2
	goto D
as:
	hp = Fn4493(m)
	a = m.M
	ao = -1
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(dC))) = am
	*(*int32)(unsafe.Add(a, uint32(b+20))) = an
	ao = 0
	goto m
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if S < aj {
		am = bU
		an = aj
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bV = dH * aj
	dI = aj << 1
	if S < dI {
		ak = dI
		goto at
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ak = hn + S
at:
	if -1 < bV {
		goto au
	}
	ho = Fn4493(m)
	a = m.M
	ao = -1
	goto m
aa:
	dE = 0
	goto ab
au:
	dJ = ak * dH
	al = Fn2581(m, bU, dJ)
	a = m.M
	if al == 0 {
		goto as
	}
	dK = dJ - bV
	if dK == 0 {
		am = al
		an = ak
		goto f
	}
	base.MemoryFill(m, al+bV, int32(0), dK)
	am = al
	an = ak
	goto f
ag:
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	dN = 5
	ar = dM + k<<(uint(dN)%32)
	as = dM + ap<<(uint(dN)%32) + -64
	kb = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = ke
	dO = k
	bX = k + -1
	goto ah
av:
	hA = Fn4493(m)
	a = m.M
	aD = -1
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(dU))) = aB
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aC
	aD = 0
	goto n
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if T < ay {
		aB = b3
		aC = ay
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	b4 = dZ * ay
	d0 = ay << 1
	if T < d0 {
		az = d0
		goto aw
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	az = hy + T
aw:
	if -1 < b4 {
		goto ax
	}
	hz = Fn4493(m)
	a = m.M
	aD = -1
	goto n
al:
	dW = 0
	goto am
ax:
	d1 = az * dZ
	aA = Fn2581(m, b3, d1)
	a = m.M
	if aA == 0 {
		goto av
	}
	d2 = d1 - b4
	if d2 == 0 {
		aB = aA
		aC = az
		goto g
	}
	base.MemoryFill(m, aA+b4, int32(0), d2)
	aB = aA
	aC = az
	goto g
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	d5 = 5
	aF = d4 + l<<(uint(d5)%32)
	aG = d4 + aE<<(uint(d5)%32) + -64
	kn = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = kq
	d6 = l
	b5 = l + -1
	goto ap
ad:
	hG = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	eh = 8
	cc = *(*int32)(unsafe.Add(a, uint32(hG+eh)))
	hH = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+eh)))
	w = cc + hI
	if 536870911 < uint32(w) {
		goto E
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	cd = *(*int32)(unsafe.Add(a, uint32(hJ+8)))
	e = Fn2579(m, w<<2)
	a = m.M
	if e == 0 {
		goto E
	}
	if w == 0 {
		goto F
	}
	ei = 3
	ej = w & ei
	if uint32(w+-1) < uint32(ei) {
		cg = 0
		goto ay
	}
	G = e
	ce = 0
az:
	aM = cd + ce
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(G+12))) = aM + 3
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aM + 2
	ek = 4
	*(*int32)(unsafe.Add(a, uint32(G+ek))) = aM + 1
	cf = ce + ek
	if w&536870908 != cf {
		G = G + 16
		ce = cf
		goto az
	}
	if ej == 0 {
		goto F
	}
	cg = cf
ay:
	ch = cg + cd
	el = ej
	ci = e + cg<<2
aA:
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	em = el + -1
	if em != 0 {
		ch = ch + 1
		el = em
		ci = ci + 4
		goto aA
	}
F:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	cj = l1 + 20
	hK = *(*int32)(unsafe.Add(a, uint32(cj)))
	hL = Fn1938(m, hK, b+8, b+16, b+12, en)
	a = m.M
	if hL == 0 {
		goto aB
	}
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eo = 4
	cl = b + eo
	hM = m.G0
	x = hM - 16
	m.G0 = x
	cm = *(*int32)(unsafe.Add(a, uint32(ck+eo)))
	if cm == 19614240 {
		goto o
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cm+84)))
	if hN&536870912 != 0 {
		goto o
	}
	hO = Fn2866(m, cm, 19614240)
	a = m.M
	if hO != 0 {
		goto o
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cn = -1
G:
	m.G0 = x + 16
	if cn < 0 {
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eC == 0 {
		goto aD
	}
	hV = m.G0
	aP = hV - 16
	m.G0 = aP
	hW = Fn1789(m, eC, aP+12)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if hX == 0 {
		co = hW
		goto aE
	}
	hY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, hY, 16788227)
	a = m.M
	co = -1
aE:
	m.G0 = aP + 16
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eE
	if eE != 0 {
		goto H
	}
	Fn2323(m, cp)
	a = m.M
H:
	if co != -1 {
		goto aF
	}
	eF = 0
	hZ = *(*int32)(unsafe.Add(a, _consts[3]))
	eG = *(*int32)(unsafe.Add(a, uint32(hZ+88)))
	if eG == eF {
		eH = eF
		goto aG
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(eG+4)))
	eH = h0
aG:
	if eH != 0 {
		goto b
	}
aF:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h2 = m.G0
	aQ = h2 - 16
	m.G0 = aQ
	h3 = Fn1789(m, h1, aQ+12)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if h4 == 0 {
		cq = h3
		goto aH
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, h5, 16788227)
	a = m.M
	cq = -1
aH:
	m.G0 = aQ + 16
	if cq != -1 {
		goto aI
	}
	eI = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[3]))
	eJ = *(*int32)(unsafe.Add(a, uint32(h6+88)))
	if eJ == eI {
		eK = eI
		goto aJ
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(eJ+4)))
	eK = h7
aJ:
	if eK != 0 {
		goto b
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(e+cq<<2))) = co
aD:
	h8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	h9 = Fn1938(m, h8, b+8, b+16, b+12, 0)
	a = m.M
	if h9 != 0 {
		goto aC
	}
aB:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	ia = *(*int32)(unsafe.Add(a, uint32(cj)))
	y = *(*int32)(unsafe.Add(a, uint32(ia+8)))
	if y == 0 {
		goto aK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib+8)))
	j = Fn2576(m, ic+y, 4)
	a = m.M
	if j == 0 {
		goto aL
	}
	if y < 1 {
		goto aM
	}
	eL = y & 3
	if uint32(y) < 4 {
		cr = 0
		goto aN
	}
	z = 2
	I = e
aO:
	id = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 2
	*(*int32)(unsafe.Add(a, uint32(j+id<<(uint(J)%32)))) = z + -1
	eM = 4
	ie = *(*int32)(unsafe.Add(a, uint32(I+eM)))
	*(*int32)(unsafe.Add(a, uint32(j+ie<<(uint(J)%32)))) = z
	ig = *(*int32)(unsafe.Add(a, uint32(I+8)))
	*(*int32)(unsafe.Add(a, uint32(j+ig<<(uint(J)%32)))) = z + 1
	ih = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(j+ih<<(uint(J)%32)))) = z + J
	eN = z + eM
	if 0-y&2147483644+eN != J {
		z = eN
		I = I + 16
		goto aO
	}
	if eL == 0 {
		goto aP
	}
	cr = z + 2
aN:
	cs = cr + 1
	eO = eL
	ct = e + cr<<2
aQ:
	ii = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(j+ii<<2))) = cs
	eP = eO + -1
	if eP != 0 {
		cs = cs + 1
		eO = eP
		ct = ct + 4
		goto aQ
	}
aP:
	eQ = 0
	K = i + 12
	eR = i + 24
	cu = i + 20
	cv = eQ
	n = eQ
aR:
	eS = *(*int32)(unsafe.Add(a, uint32(j+cv<<2)))
	if eS == 0 {
		cE = n
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	ij = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ik
	eT = b + 16
	il = *(*int32)(unsafe.Add(a, uint32(cu)))
	W = il + 1
	cw = *(*int32)(unsafe.Add(a, uint32(eT)))
	if cw != 0 {
		goto aT
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if W < eU {
		goto aU
	}
	eV = W
aV:
	eW = eV + eU
	im = *(*int32)(unsafe.Add(a, uint32(b+24)))
	eX = Fn2580(m, eW, im)
	a = m.M
	if eX != 0 {
		aU = eX
		aV = eW
		goto h
	}
	in = Fn4493(m)
	a = m.M
	aW = -1
p:
	if aW == -1 {
		goto I
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	ir = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(eR))) = ir
	o = *(*int32)(unsafe.Add(a, uint32(cu)))
	aX = o + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = aX
	if aX == 0 {
		goto I
	}
	if o <= n {
		fa = e2
		goto aW
	}
	if (o-n)&1 != 0 {
		goto aX
	}
	e5 = aX
	cy = o
aY:
	if o == n+1 {
		goto aZ
	}
	cz = cy << 5
	cA = e5
	cC = cy
	a0 = cz
	e6 = cA
	cB = cC
a0:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a1 = e7 + a0
	cD = -64
	a2 = e7 + e6<<5 + cD
	kD = *(*int64)(unsafe.Add(a, uint32(a2)+24))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = kG
	is = *(*int32)(unsafe.Add(a, uint32(K)))
	e8 = is + a0
	a3 = e8 + -32
	a4 = e8 + cD
	kH = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(a4)+24))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = kK
	e9 = cB + -2
	if n < e9 {
		cz = a0 + cD
		cA = cB + -1
		cC = e9
		a0 = cz
		e6 = cA
		cB = cC
		goto a0
	}
aZ:
	it = *(*int32)(unsafe.Add(a, uint32(K)))
	fa = it
aW:
	X = fa + n<<5
	hh = -1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = 96
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = hh
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = 0
	cE = n + 1
aS:
	if cE < y {
		cv = cv + 1
		n = cE
		goto aR
	}
aM:
	Fn2578(m, j)
	a = m.M
aK:
	if cc == 0 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	fb = i + 12
	iu = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iu
	fc = i + 24
	iv = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iv
	fd = b + 16
	cF = i + 20
	iw = *(*int32)(unsafe.Add(a, uint32(cF)))
	Y = iw + 1
	cG = *(*int32)(unsafe.Add(a, uint32(fd)))
	if cG != 0 {
		goto a2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if Y < fe {
		goto a3
	}
	ff = Y
a4:
	fg = ff + fe
	ix = *(*int32)(unsafe.Add(a, uint32(b+24)))
	fh = Fn2580(m, fg, ix)
	a = m.M
	if fh != 0 {
		a8 = fh
		a9 = fg
		goto i
	}
	iy = Fn4493(m)
	a = m.M
	ba = -1
q:
	if ba == -1 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fm
	iC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(fc))) = iC
	p = *(*int32)(unsafe.Add(a, uint32(cF)))
	bb = p + 1
	*(*int32)(unsafe.Add(a, uint32(cF))) = bb
	if bb == 0 {
		goto b
	}
	if p < 1 {
		L = fm
		goto a5
	}
	if p&1 != 0 {
		goto a6
	}
	fp = bb
	cI = p
a7:
	if p == 1 {
		goto a8
	}
	fq = i + 12
	cJ = cI << 5
	cK = fp
	cM = cI + -1
	be = cJ
	fr = cK
	cL = cM
a9:
	fs = *(*int32)(unsafe.Add(a, uint32(fq)))
	bf = fs + be
	cN = -64
	bg = fs + fr<<5 + cN
	kP = *(*int64)(unsafe.Add(a, uint32(bg)+24))
	*(*int64)(unsafe.Add(a, uint32(bf)+24)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = kS
	iD = *(*int32)(unsafe.Add(a, uint32(fq)))
	ft = iD + be
	bh = ft + -32
	bi = ft + cN
	kT = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(bi)+24))
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = kW
	fu = cL + -2
	if fu != -1 {
		cJ = be + cN
		cK = cL
		cM = fu
		be = cJ
		fr = cK
		cL = cM
		goto a9
	}
a8:
	iE = *(*int32)(unsafe.Add(a, uint32(i+12)))
	L = iE
a5:
	hi = -1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = hi
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(L))) = 58
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = hi
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = 0
a1:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	iF = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	fw = 8
	iG = *(*int32)(unsafe.Add(a, uint32(iF+fw)))
	iH = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH+fw)))
	bj = iG + iI
	if 1 <= bj {
		goto ba
	}
	aa = 0
r:
	if fv == 0 {
		goto bb
	}
	bo = fv
bc:
	bp = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	if bp < 1 {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	if bp == 1 {
		fM = 0
		goto bd
	}
	N = fG
	fH = 0
be:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	fI = cR + -82
	if 28 < uint32(fI) {
		goto bf
	}
	if int32(1)<<(uint(fI)%32)&268451969 != 0 {
		goto J
	}
bf:
	if cR == 261 {
		goto J
	}
	if cR != 60 {
		goto bg
	}
J:
	fJ = N + 4
	iO = *(*int32)(unsafe.Add(a, uint32(fJ)))
	iP = *(*int32)(unsafe.Add(a, uint32(e+iO<<2)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = iP
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(N+32)))
	fK = cS + -82
	if 28 < uint32(fK) {
		goto bh
	}
	if int32(1)<<(uint(fK)%32)&268451969 != 0 {
		goto K
	}
bh:
	if cS == 261 {
		goto K
	}
	if cS != 60 {
		goto bi
	}
K:
	fL = N + 36
	iQ = *(*int32)(unsafe.Add(a, uint32(fL)))
	iR = *(*int32)(unsafe.Add(a, uint32(e+iQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = iR
bi:
	cT = fH + 2
	if bp&2147483646 != cT {
		N = N + 64
		fH = cT
		goto be
	}
	if bp&1 == 0 {
		goto s
	}
	fM = cT
bd:
	fN = fG + fM<<5
	cU = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = cU + -82
	if 28 < uint32(fO) {
		goto bj
	}
	if int32(1)<<(uint(fO)%32)&268451969 != 0 {
		goto L
	}
bj:
	if cU == 261 {
		goto L
	}
	if cU != 60 {
		goto s
	}
L:
	fP = fN + 4
	iS = *(*int32)(unsafe.Add(a, uint32(fP)))
	iT = *(*int32)(unsafe.Add(a, uint32(e+iS<<2)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = iT
s:
	fQ = *(*int32)(unsafe.Add(a, uint32(bo+16)))
	if fQ != 0 {
		bo = fQ
		goto bc
	}
bb:
	Fn2582(m, e)
	a = m.M
	fR = -1
	if aa <= fR {
		do = b
		goto t
	}
	fS = w + cd - aa
	*(*int32)(unsafe.Add(a, uint32(l3))) = fS
	if fS < 0 {
		c = b
		d = fR
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fT == 0 {
		goto M
	}
	bq = fT
bk:
	br = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	if br < 1 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	if br == 1 {
		fY = 0
		goto bl
	}
	A = fU
	fV = 0
bm:
	fW = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(fW+-266) < 4294967293 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 25
u:
	bs = A + 32
	fX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(fX+-266) < 4294967293 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(bs))) = 25
v:
	cV = fV + 2
	if br&2147483646 != cV {
		A = A + 64
		fV = cV
		goto bm
	}
	if br&1 == 0 {
		goto c
	}
	fY = cV
bl:
	bt = fU + fY<<5
	fZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(fZ+-266) < 4294967293 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(bt))) = 25
c:
	f0 = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	if f0 != 0 {
		bq = f0
		goto bk
	}
M:
	f1 = -1
	f2 = Fn4541(m, l0)
	a = m.M
	if f2 == f1 {
		cY = f1
		goto N
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f4 == f3 {
		ge = f3
		goto bq
	}
	B = 0
	ab = f4
br:
	f5 = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	if f5 < 1 {
		q = B
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	cW = iU + f5<<5
	cX = cW + -32
	if cX == 0 {
		q = B
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if uint32(f6+-74) < 3 {
		goto O
	}
	switch f6 + -257 {
	case 0, 3:
		goto O
	default:
		q = B
	}
d:
	gc = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if gc != 0 {
		B = q
		ab = gc
		goto br
	}
	gd = -1
	if q == gd {
		cY = gd
		goto N
	}
	ge = q
bq:
	gf = 0
	if gf < ge+f2 {
		goto M
	}
	cY = gf
N:
	gg = cY
bs:
	if gg == -1 {
		c = b
		d = -1
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cZ != 0 {
		goto bt
	}
	g3 = 0
bu:
	g4 = -1
	jU = Fn4546(m, g3)
	a = m.M
	if jU == g4 {
		c = b
		d = g4
		goto a
	}
	jV = m.G0
	ag = jV - 16
	m.G0 = ag
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dh == 0 {
		goto P
	}
	di = 0
	dj = dh
bv:
	*(*int32)(unsafe.Add(a, uint32(dj+4))) = di
	g5 = *(*int32)(unsafe.Add(a, uint32(dj+16)))
	if g5 != 0 {
		di = di + 1
		dj = g5
		goto bv
	}
	ah = dh
bw:
	jW = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	jX = Fn5002(m, l4, jW)
	a = m.M
	if jX != -1 {
		goto bx
	}
	dn = -1
Q:
	m.G0 = ag + 16
	c = b
	d = dn
	goto a
t:
	hg = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = hg
	c = do
	d = hg
	goto a
b:
	Fn2582(m, e)
	a = m.M
	do = b
	goto t
R:
	fE = e + cQ<<2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if fF == cQ+fx {
		goto by
	}
	aa = bn + 1
	goto r
bz:
	if bj&1 == 0 {
		aa = bm
		goto r
	}
	cQ = cP
	bn = bm
	goto R
E:
	iM = *(*int32)(unsafe.Add(a, _consts[3]))
	iN = Fn1228(m, iM)
	a = m.M
	do = b
	goto t
o:
	hP = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if hP != 19646544 {
		goto bA
	}
	ep = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if ep != -1 {
		ey = ep
		goto S
	}
bA:
	eq = Fn2347(m, U)
	a = m.M
	if eq != -1 {
		ey = eq
		goto S
	}
	H = Fn4477(m)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	er = *(*int32)(unsafe.Add(a, _consts[16]))
	if hQ == er {
		goto bB
	}
	Fn4456(m, H)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cn = -1
	goto G
S:
	hU = Fn1934(m, ck, U, ey, x+12)
	a = m.M
	if hU != -3 {
		goto bC
	}
	aN = 0
	aO = -1
x:
	*(*int32)(unsafe.Add(a, uint32(cl))) = aN
	cn = aO
	goto G
bB:
	es = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	if es != 19614240 {
		goto bD
	}
	eu = 17017318
	ev = er
bE:
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = H
	hT = Fn4454(m, ev, eu, x)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ew {
		goto w
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ex
	if ex != 0 {
		goto w
	}
	Fn2323(m, H)
	a = m.M
	goto w
bD:
	hR = Fn2866(m, es, 19614240)
	a = m.M
	if hR != 0 {
		goto bF
	}
	et = 17017359
bG:
	hS = *(*int32)(unsafe.Add(a, _consts[16]))
	eu = et
	ev = hS
	goto bE
bF:
	et = 17017318
	goto bG
bC:
	V = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if V == 0 {
		ez = 0
		aN = ez
		aO = ez
		goto x
	}
	eA = 1
	eB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eB {
		aN = V
		aO = eA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eB + 1
	aN = V
	aO = eA
	goto x
I:
	Fn2578(m, j)
	a = m.M
	goto b
ba:
	iL = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(iL+8)))
	fy = 0
	if bj == 1 {
		cQ = fy
		bn = fy
		goto R
	}
	fz = 0
	Z = e
	cO = fz
	bk = fz
bH:
	fA = fx + cO
	fB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fA != fB {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fB - bk
	bl = bk
bJ:
	fC = Z + 4
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	if fA+1 == fD {
		goto bK
	}
	bm = bl + 1
bL:
	cP = cO + 2
	if bj&2147483646 == cP {
		goto bz
	}
	Z = Z + 8
	cO = cP
	bk = bm
	goto bH
aL:
	iJ = *(*int32)(unsafe.Add(a, _consts[3]))
	iK = Fn1228(m, iJ)
	a = m.M
	goto b
bM:
	iq = Fn4493(m)
	a = m.M
	aW = -1
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(eT))) = aU
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aV
	aW = 0
	goto p
aT:
	aR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if W < aR {
		aU = cw
		aV = aR
		goto h
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cx = eY * aR
	eZ = aR << 1
	if W < eZ {
		aS = eZ
		goto bN
	}
	io = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aS = io + W
bN:
	if -1 < cx {
		goto bO
	}
	ip = Fn4493(m)
	a = m.M
	aW = -1
	goto p
aU:
	eV = 0
	goto aV
bO:
	e0 = aS * eY
	aT = Fn2581(m, cw, e0)
	a = m.M
	if aT == 0 {
		goto bM
	}
	e1 = e0 - cx
	if e1 == 0 {
		aU = aT
		aV = aS
		goto h
	}
	base.MemoryFill(m, aT+cx, int32(0), e1)
	aU = aT
	aV = aS
	goto h
aX:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	e4 = 5
	aY = e3 + o<<(uint(e4)%32)
	aZ = e3 + aX<<(uint(e4)%32) + -64
	kz = *(*int64)(unsafe.Add(a, uint32(aZ)+24))
	*(*int64)(unsafe.Add(a, uint32(aY)+24)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = kC
	e5 = o
	cy = o + -1
	goto aY
bP:
	iB = Fn4493(m)
	a = m.M
	ba = -1
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(fd))) = a8
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a9
	ba = 0
	goto q
a2:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if Y < a5 {
		a8 = cG
		a9 = a5
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cH = fi * a5
	fj = a5 << 1
	if Y < fj {
		a6 = fj
		goto bQ
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a6 = iz + Y
bQ:
	if -1 < cH {
		goto bR
	}
	iA = Fn4493(m)
	a = m.M
	ba = -1
	goto q
a3:
	ff = 0
	goto a4
bR:
	fk = a6 * fi
	a7 = Fn2581(m, cG, fk)
	a = m.M
	if a7 == 0 {
		goto bP
	}
	fl = fk - cH
	if fl == 0 {
		a8 = a7
		a9 = a6
		goto i
	}
	base.MemoryFill(m, a7+cH, int32(0), fl)
	a8 = a7
	a9 = a6
	goto i
a6:
	fn = *(*int32)(unsafe.Add(a, uint32(i+12)))
	fo = 5
	bc = fn + p<<(uint(fo)%32)
	bd = fn + bb<<(uint(fo)%32) + -64
	kL = *(*int64)(unsafe.Add(a, uint32(bd)+24))
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = kO
	fp = p
	cI = p + -1
	goto a7
bI:
	bl = bk + 1
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD - bl
	bm = bl
	goto bL
by:
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF - bn
	aa = bn
	goto r
bn:
	switch fW + -261 {
	case 0:
		goto bS
	default:
		goto u
	case 5:
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 111
	goto u
bS:
	*(*int32)(unsafe.Add(a, uint32(A))) = 83
	goto u
bo:
	switch fX + -261 {
	case 0:
	default:
		goto v
	case 5:
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = 83
	goto v
bT:
	*(*int32)(unsafe.Add(a, uint32(bs))) = 111
	goto v
bp:
	switch fZ + -261 {
	case 0:
	default:
		goto c
	case 5:
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 83
	goto c
bU:
	*(*int32)(unsafe.Add(a, uint32(bt))) = 111
	goto c
O:
	f7 = *(*int32)(unsafe.Add(a, uint32(cW+-8)))
	if f7 == 0 {
		goto bV
	}
	bu = f7
bW:
	iV = *(*int32)(unsafe.Add(a, uint32(bu+20)))
	if iV != 0 {
		goto bX
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	if f8 != 0 {
		bu = f8
		goto bW
	}
bV:
	iW = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, iW, 16794797)
	a = m.M
	gg = -1
	goto bs
bX:
	f9 = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if f9 == 0 {
		q = B
		goto d
	}
	bv = f9
bY:
	iX = *(*int32)(unsafe.Add(a, uint32(bv+20)))
	if iX != 0 {
		gb = bv
		goto bZ
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	if ga != 0 {
		bv = ga
		goto bY
	}
	gb = 0
bZ:
	if bu != gb {
		q = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = 25
	*(*int32)(unsafe.Add(a, uint32(cW+-28))) = 0
	q = B + 1
	goto d
bt:
	c0 = cZ
b0:
	gh = c0 + 48
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	iZ = iY & 253
	*(*uint8)(unsafe.Add(a, uint32(gh))) = uint8(iZ)
	gi = *(*int32)(unsafe.Add(a, uint32(c0+16)))
	if gi != 0 {
		c0 = gi
		goto b0
	}
	C = cZ
b1:
	c1 = C + 48
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	i1 = i0 | 2
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(i1)
	c2 = C + 20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3 < 1 {
		goto e
	}
	gj = C + 12
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	O = gk + c3<<5
	c4 = O + -32
	if c4 == 0 {
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 3 < uint32(gl+-99) {
		goto e
	}
	gm = O + -8
	bw = *(*int32)(unsafe.Add(a, uint32(gm)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+48))))
	if i2&2 != 0 {
		goto b2
	}
	bx = O + -24
	i3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	i7 = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	gn = C + 24
	i8 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i8
	gp = b + 16
	ac = c3 + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if c5 != 0 {
		goto b3
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ac < gq {
		goto b4
	}
	gr = ac
b5:
	gs = gr + gq
	i9 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	gt = Fn2580(m, gs, i9)
	a = m.M
	if gt != 0 {
		bB = gt
		bC = gs
		goto j
	}
	ja = Fn4493(m)
	a = m.M
	bD = -1
y:
	if bD != -1 {
		goto b6
	}
	c = b
	d = -1
	goto a
b7:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = jT
	goto bu
e:
	g2 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if g2 != 0 {
		C = g2
		goto b1
	}
	goto b7
b2:
	g = Fn2580(m, 1, 56)
	a = m.M
	if g != 0 {
		goto b8
	}
	jf = *(*int32)(unsafe.Add(a, _consts[3]))
	jg = Fn1228(m, jf)
	a = m.M
	c = b
	d = -1
	goto a
b6:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gy
	je = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(gn))) = je
	c7 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c7 + 1
	if 0 <= c7 {
		goto b9
	}
	c = b
	d = -1
	goto a
ca:
	jd = Fn4493(m)
	a = m.M
	bD = -1
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(gp))) = bB
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bC
	bD = 0
	goto y
b3:
	by = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if ac < by {
		bB = c5
		bC = by
		goto j
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c6 = gu * by
	gv = by << 1
	if ac < gv {
		bz = gv
		goto cb
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bz = jb + ac
cb:
	if -1 < c6 {
		goto cc
	}
	jc = Fn4493(m)
	a = m.M
	bD = -1
	goto y
b4:
	gr = 0
	goto b5
cc:
	gw = bz * gu
	bA = Fn2581(m, c5, gw)
	a = m.M
	if bA == 0 {
		goto ca
	}
	gx = gw - c6
	if gx == 0 {
		bB = bA
		bC = bz
		goto j
	}
	base.MemoryFill(m, bA+c6, int32(0), gx)
	bB = bA
	bC = bz
	goto j
b9:
	P = gy + c7<<5
	*(*int64)(unsafe.Add(a, uint32(P))) = 26
	*(*int32)(unsafe.Add(a, uint32(P+20))) = i3
	*(*int32)(unsafe.Add(a, uint32(P+16))) = i4
	*(*int32)(unsafe.Add(a, uint32(P+12))) = i5
	*(*int32)(unsafe.Add(a, uint32(P+8))) = i6
	*(*int32)(unsafe.Add(a, uint32(P+28))) = i7
	goto e
b8:
	gz = 4
	*(*int32)(unsafe.Add(a, uint32(g+gz))) = -1
	gA = l0 + gz
	jh = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jh
	*(*int32)(unsafe.Add(a, uint32(gA))) = g
	gB = O + -4
	ji = *(*int32)(unsafe.Add(a, uint32(gB)))
	r = O + -24
	jj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	ad = g + 12
	jn = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jn
	bE = g + 24
	jo = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jo
	gC = b + 16
	D = g + 20
	jp = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = jp + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if c8 != 0 {
		goto cd
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ae < gD {
		goto ce
	}
	gE = ae
cf:
	gF = gE + gD
	jq = *(*int32)(unsafe.Add(a, uint32(b+24)))
	gG = Fn2580(m, gF, jq)
	a = m.M
	if gG != 0 {
		bI = gG
		bJ = gF
		goto k
	}
	jr = Fn4493(m)
	a = m.M
	bK = -1
z:
	if bK == -1 {
		c = b
		d = -1
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ad))) = gL
	jv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bE))) = jv
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = da + 1
	bL = -1
	if da < 0 {
		c = b
		d = bL
		goto a
	}
	Q = gL + da<<5
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = jj
	*(*int32)(unsafe.Add(a, uint32(Q+16))) = jk
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = jl
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = jm
	*(*int64)(unsafe.Add(a, uint32(Q))) = 26
	*(*int32)(unsafe.Add(a, uint32(Q+28))) = ji
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	jw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(r)))
	jA = *(*int32)(unsafe.Add(a, uint32(gB)))
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if db < 1 {
		goto T
	}
	gN = gM + db<<5 + -32
	if gN == 0 {
		goto T
	}
	jB = *(*int32)(unsafe.Add(a, uint32(gN)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB<<3)+uint32(_consts[18]))))
	if jC&8 != 0 {
		c = b
		d = bL
		goto a
	}
T:
	jD = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	jE = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jE
	gO = b + 16
	af = db + 1
	dc = *(*int32)(unsafe.Add(a, uint32(gO)))
	if dc != 0 {
		goto cg
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if af < gP {
		goto ch
	}
	gQ = af
ci:
	gR = gQ + gP
	jF = *(*int32)(unsafe.Add(a, uint32(b+24)))
	gS = Fn2580(m, gR, jF)
	a = m.M
	if gS != 0 {
		bP = gS
		bQ = gR
		goto l
	}
	jG = Fn4493(m)
	a = m.M
	bR = -1
A:
	if bR == -1 {
		c = b
		d = bL
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ad))) = gX
	jK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bE))) = jK
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = de + 1
	if de < 0 {
		c = b
		d = bL
		goto a
	}
	gY = 5
	E = gX + de<<(uint(gY)%32)
	*(*int32)(unsafe.Add(a, uint32(E+20))) = jw
	df = 16
	*(*int32)(unsafe.Add(a, uint32(E+df))) = jx
	*(*int32)(unsafe.Add(a, uint32(E+12))) = jy
	gZ = 8
	*(*int32)(unsafe.Add(a, uint32(E+gZ))) = jz
	*(*int32)(unsafe.Add(a, uint32(E))) = 257
	jL = *(*int32)(unsafe.Add(a, uint32(ad)))
	jM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(jL+jM<<(uint(gY)%32)+-8))) = bw
	*(*int32)(unsafe.Add(a, uint32(E+4))) = jD
	*(*int32)(unsafe.Add(a, uint32(E+28))) = jA
	*(*int32)(unsafe.Add(a, uint32(c4))) = 201 - gl
	g0 = 44
	jN = *(*int32)(unsafe.Add(a, uint32(bw+g0)))
	*(*int32)(unsafe.Add(a, uint32(g+g0))) = jN
	dg = C + df
	jO = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = jO
	g1 = g + 48
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	jR = jP&247 | jQ&gZ
	*(*uint8)(unsafe.Add(a, uint32(g1))) = uint8(jR)
	jS = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(g+df))) = jS
	*(*int32)(unsafe.Add(a, uint32(dg))) = g
	goto e
cj:
	ju = Fn4493(m)
	a = m.M
	bK = -1
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(gC))) = bI
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bJ
	bK = 0
	goto z
cd:
	bF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if ae < bF {
		bI = c8
		bJ = bF
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c9 = gH * bF
	gI = bF << 1
	if ae < gI {
		bG = gI
		goto ck
	}
	js = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bG = js + ae
ck:
	if -1 < c9 {
		goto cl
	}
	jt = Fn4493(m)
	a = m.M
	bK = -1
	goto z
ce:
	gE = 0
	goto cf
cl:
	gJ = bG * gH
	bH = Fn2581(m, c8, gJ)
	a = m.M
	if bH == 0 {
		goto cj
	}
	gK = gJ - c9
	if gK == 0 {
		bI = bH
		bJ = bG
		goto k
	}
	base.MemoryFill(m, bH+c9, int32(0), gK)
	bI = bH
	bJ = bG
	goto k
cm:
	jJ = Fn4493(m)
	a = m.M
	bR = -1
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(gO))) = bP
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bQ
	bR = 0
	goto A
cg:
	bM = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if af < bM {
		bP = dc
		bQ = bM
		goto l
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dd = gT * bM
	gU = bM << 1
	if af < gU {
		bN = gU
		goto cn
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bN = jH + af
cn:
	if -1 < dd {
		goto co
	}
	jI = Fn4493(m)
	a = m.M
	bR = -1
	goto A
ch:
	gQ = 0
	goto ci
co:
	gV = bN * gT
	bO = Fn2581(m, dc, gV)
	a = m.M
	if bO == 0 {
		goto cm
	}
	gW = gV - dd
	if gW == 0 {
		bP = bO
		bQ = bN
		goto l
	}
	base.MemoryFill(m, bO+dd, int32(0), gW)
	bP = bO
	bQ = bN
	goto l
P:
	ka = Fn5003(m, l4)
	a = m.M
	dn = ka >> 31
	goto Q
bx:
	g6 = ah + 20
	jY = *(*int32)(unsafe.Add(a, uint32(g6)))
	if jY < 1 {
		goto cp
	}
	g7 = 0
	dk = g7
	g8 = g7
cq:
	jZ = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	F = jZ + dk
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(dl+-263) < 3 {
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(dl<<3)+uint32(_consts[18])))
	if j0&8 != 0 {
		goto U
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	hb = j1
cr:
	kX = *(*int64)(unsafe.Add(a, uint32(F+16)))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(F+8)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = kY
	hc = -1
	j3 = Fn5004(m, l4, dl, hb, ag)
	a = m.M
	if j3 == hc {
		dn = hc
		goto Q
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	j5 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	dm = j4 + j5*44
	hd = dm + -20
	bS = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if bS == 0 {
		goto cs
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(bS+44)))
	*(*int32)(unsafe.Add(a, uint32(dm+-16))) = j7
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(bS+48))))
	*(*int32)(unsafe.Add(a, uint32(dm+-12))) = j8 & 1
ct:
	he = g8 + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if he < j9 {
		dk = dk + 32
		g8 = he
		goto cq
	}
cp:
	hf = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	if hf != 0 {
		ah = hf
		goto bw
	}
	goto P
U:
	g9 = 4
	j2 = *(*int32)(unsafe.Add(a, uint32(F+24)))
	ha = *(*int32)(unsafe.Add(a, uint32(j2+g9)))
	*(*int32)(unsafe.Add(a, uint32(F+g9))) = ha
	hb = ha
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(hd))) = -1
	goto ct
}
func Fn4575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4576(m, fC, 16786708, d, b+128)
	a = m.M
K:
	fD = *(*int32)(unsafe.Add(a, uint32(c+3824)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	bx = b + 128
	fE = m.G0
	y = fE - 16
	m.G0 = y
	fF = Fn9177(m, 19551284, y)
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
	Fn5580(m, 19721924, fI, 17037064, by)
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
	bH = Fn9516(m, bG, L, 16919572, fK)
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
	Fn5620(m, 19721924, fN, 17034980, bR)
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
	fT = Fn4577(m, e, b+184)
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
	if fU != 19637168 {
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if fV != 19637168 {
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
	fW = Fn4585(m, O)
	a = m.M
	if fW == 0 {
		goto am
	}
	fX = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fX != 19637168 {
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
	f3 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, Q+8, 1781, cH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16903654
	cK = b + 64
	gm = m.G0
	cL = 16
	aD = gm - cL
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cK
	gn = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5620(m, 19721924, gn, 17035751, cK)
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
	if B == 19619644 {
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
	gu = *(*int32)(unsafe.Add(a, _consts[7]))
	gv = Fn2834(m, gu, B)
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
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 19619644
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
	Y = Fn903(m, c2, X)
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
	Fn4472(m, 16960792, c3, 0)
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
	Fn2323(m, X)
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
	Fn2323(m, w)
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
	gP = Fn4577(m, b+184, dD)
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
	if aV == 19649256 {
		goto k
	}
	dP = 19649256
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
	if a1 == 19649712 {
		goto k
	}
	if a1 != 19649924 {
		dW = a1
		goto aS
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if D == 19619644 {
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
	gY = *(*int32)(unsafe.Add(a, _consts[7]))
	gZ = Fn2834(m, gY, D)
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
	*(*int32)(unsafe.Add(a, uint32(l+16))) = 19619644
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
	if E == 19619644 {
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
	g5 = *(*int32)(unsafe.Add(a, _consts[7]))
	g6 = Fn2834(m, g5, E)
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
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 19619644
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
	Fn2323(m, Y)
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
	Fn2323(m, ab)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16903652
		bb = 16
		eu = b + bb
		hs = m.G0
		bc = hs - bb
		m.G0 = bc
		*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eu
		ht = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn5620(m, 19721924, ht, 17035751, eu)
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
	hv = Fn9177(m, 19551284, G)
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
		Fn5580(m, 19721924, hA, 17035130, b)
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
	Fn2323(m, af)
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
		Fn2338(m, hN+5792, 0)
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
	Fn2323(m, ag)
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
	Fn4576(m, hX, 16849301, d, b+128)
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
		Fn4472(m, 16834418, ee, 0)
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
	Fn2323(m, h)
	a = m.M
	goto a
C:
	Fn4503(m, 16937432, 569)
	a = m.M
	a7 = -1
	goto D
bb:
	hf = Fn1700(m, F, h)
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
	Fn4503(m, 16937432, 569)
	a = m.M
	bg = -1
	goto H
bp:
	hI = Fn1700(m, H, I)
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
	Fn4472(m, 16856017, bj, bj)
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
func Fn5023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, c, i, bo, E, bp, W, bq, F, X, G, Y, br, j, bs, H int32
	var Z, aa, k, x, ab, ac, ad, I, l, ae, af, ag, ah, bt, ai, d int32
	var aj, bu, n, ak, al, y, bv, o, bw, p, bx, by, q, am, an, ao int32
	var ap, aq, bz, bA, bB, ar, bC, bD, as, z, J, at, au, bE, K, av int32
	var L, aw, b, A, N, bF, bG, h, O, ax, ay, az, aA, bH, bI, aB int32
	var bJ, P, aC, B, aD, aE, r, aF, aG, bK, bL, aH, aI, aJ, aK, aL int32
	var bM, Q, aM, C, aN, aO, s, aP, aQ, aR, aS, R, aT, aU, t, S int32
	var aV, bN, bO, bP, aW, bQ, bR, bS, aX, bT, aY, bU, u, aZ, a0, f int32
	var bV, T, bW, bX, bY, a1, a2, bZ, U, b0, v, a3, a4, a5, a6, w int32
	var b1, a7, a8, a9, ba, b2, b3, b4, bb, bc, bd, D, be, bf, e, V int32
	var bg, bh, g, bi, bj, bk, bl, bm int32
	bn = m.G0
	c = bn - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	E = bo & -2
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(E+24))))
	if bp&1 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if W < 1 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E+76)))
	F = bq + 16
	X = W
	G = i + 40
F:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Y&16 == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	j = br & -2
	if j == 0 {
		goto e
	}
	if Y&64 == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bs != 19576648 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if H == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if Z < 1073741824 {
		k = Z
		x = H
		goto r
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if af != 0 {
		ah = af
		goto s
	}
	ag = Fn4552(m, i)
	a = m.M
	if ag != 0 {
		ah = ag
		goto s
	}
	d = 0
f:
	if d != 0 {
		goto G
	}
	aj = 0
	bu = *(*int32)(unsafe.Add(a, _consts[14]))
	n = Fn3310(m, 17030880)
	a = m.M
	if n == aj {
		goto g
	}
	Fn4458(m, l0, bu, n)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	bm = aj
H:
	m.G0 = c + 48
	return bm
G:
	y = -1
	bv = Fn2340(m, l1, 19698952, c+44)
	a = m.M
	if bv < 0 {
		g = y
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if o != 0 {
		av = o
		goto t
	}
	bw = Fn2340(m, l1, 19700032, c+40)
	a = m.M
	if bw < 0 {
		g = y
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if p != 0 {
		goto I
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[29]))
	q = Fn3310(m, 16942358)
	a = m.M
	if q == bx {
		goto h
	}
	Fn4458(m, l0, by, q)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	Fn2323(m, q)
	a = m.M
h:
	g = y
b:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto u
	}
	Fn2323(m, d)
	a = m.M
u:
	bk = 0
	if g < bk {
		goto J
	}
	bl = 19619644
K:
	bm = bl
	goto H
v:
	d = ai
	goto f
p:
	ac = i + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		l = ad
		goto w
	}
	I = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = I
	if I != 0 {
		l = I
		goto w
	}
	d = 0
	goto f
e:
	ab = X + -1
	if ab != 0 {
		F = F + 1
		X = ab
		G = G + 4
		goto F
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	if 1073741822 < k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	if k != 0 {
		goto c
	}
	Fn2323(m, x)
	a = m.M
	goto c
q:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto c
	}
	k = aa
	x = j
	goto r
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		ai = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	d = l
	goto f
s:
	bt = Fn1504(m, ah)
	a = m.M
	ai = bt
	goto v
t:
	L = 0
	aw = Fn508(m, av, L)
	a = m.M
	if aw == L {
		a8 = L
		goto x
	}
	b = aw
	A = 0
	N = 1
L:
	bF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+87))))
	if bG&16 != 0 {
		goto M
	}
	h = Fn2349(m, l1, 19702160)
	a = m.M
	if h != 0 {
		goto N
	}
	O = -1
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		e = O
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		e = O
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = O
a:
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		g = e
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bh
	if bh != 0 {
		g = e
		goto b
	}
	Fn2323(m, V)
	a = m.M
	g = e
	goto b
I:
	if p != 0 {
		goto O
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if aq == ao {
		goto P
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if bz != 0 {
		as = ao
		goto y
	}
P:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4466(m, ap, bB, 16896653)
	a = m.M
	z = bA
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		K = z
		goto Q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	if au != 0 {
		goto R
	}
	Fn2323(m, J)
	a = m.M
R:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = bE
Q:
	if K == 0 {
		g = y
		goto b
	}
	av = K
	goto t
y:
	z = as
	goto z
O:
	ar = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ar == 19611248 {
		goto S
	}
	if ar != 19614240 {
		goto T
	}
S:
	bC = Fn1993(m, p)
	a = m.M
	z = bC
	goto z
T:
	bD = Fn610(m, p, 19715004)
	a = m.M
	as = bD
	goto y
x:
	a9 = *(*int32)(unsafe.Add(a, _consts[17]))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ba != 0 {
		goto U
	}
	b2 = Fn4470(m, 0, a9)
	a = m.M
	bb = b2
V:
	if bb != 0 {
		goto W
	}
	e = -1
	goto a
X:
	a8 = w
	goto x
M:
	if o != 0 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16)))
	S = t & 32
	switch int32(uint32(t)>>2)&7 + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	if S == 0 {
		goto aa
	}
	if t&64 != 0 {
		goto ab
	}
	aX = 28
ac:
	aY = b + aX
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	u = bU
d:
	if u != 95 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		w = A
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		w = A
		goto i
	}
	Fn2323(m, b)
	a = m.M
	w = A
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = Fn508(m, b1, N)
	a = m.M
	if a7 != 0 {
		b = a7
		A = w
		N = N + 1
		goto L
	}
	goto X
N:
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	aA = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if bH&16 != 0 {
		goto ae
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	aB = 0
	bJ = m.G0
	P = bJ - 16
	m.G0 = P
	aC = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = c
	if B == aB {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto j
	}
	Fn2323(m, B)
	a = m.M
j:
	r = Fn3324(m, 16830999, c)
	a = m.M
	if r == 0 {
		goto k
	}
	Fn4458(m, l0, az, r)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto k
	}
	Fn2323(m, r)
	a = m.M
k:
	m.G0 = P + 16
af:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto B
	}
	Fn2323(m, h)
	a = m.M
B:
	R = -1
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		e = R
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		e = R
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = R
	goto a
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bL
	if o != 0 {
		goto ag
	}
	aH = 16940882
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	if o != 0 {
		goto ai
	}
	aI = 16780483
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	aJ = 16
	aK = c + aJ
	aL = 0
	bM = m.G0
	Q = bM - aJ
	m.G0 = Q
	aM = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aK
	if C == aL {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto l
	}
	Fn2323(m, C)
	a = m.M
l:
	s = Fn3324(m, 16830904, aK)
	a = m.M
	if s == 0 {
		goto m
	}
	Fn4458(m, l0, az, s)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto m
	}
	Fn2323(m, s)
	a = m.M
m:
	m.G0 = Q + 16
	goto af
ag:
	aH = 16942402
	goto ah
ai:
	aI = 16867557
	goto aj
A:
	f = Fn2349(m, l1, b)
	a = m.M
	if f != 0 {
		goto ak
	}
	v = -1
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	if a4 != 0 {
		goto D
	}
	Fn2323(m, b)
	a = m.M
D:
	if f == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto n
	}
	Fn2323(m, f)
	a = m.M
n:
	if v < 0 {
		e = v
		goto a
	}
	w = v
	goto i
Z:
	if S == 0 {
		goto al
	}
	if t&64 != 0 {
		goto am
	}
	aW = 28
an:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+aW))))
	u = bQ
	goto d
Y:
	if S == 0 {
		goto ao
	}
	if t&64 != 0 {
		goto ap
	}
	aV = 28
aq:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b+aV))))
	u = bN
	goto d
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	u = bP
	goto d
ap:
	aV = 20
	goto aq
al:
	bR = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	u = bS
	goto d
am:
	aW = 20
	goto an
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aY = bT
	goto ad
ab:
	aX = 20
	goto ac
ak:
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bV != 19611248 {
		goto ar
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if bW&32 != 0 {
		goto as
	}
	if T == 19614240 {
		goto at
	}
	bX = Fn2866(m, T, 19614240)
	a = m.M
	if bX == 0 {
		goto au
	}
at:
	bY = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, bY, 16789825)
	a = m.M
	U = -1
E:
	v = U
	goto C
ar:
	b0 = Fn512(m, d, b, f)
	a = m.M
	v = b0
	goto C
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a1 + 1
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
aw:
	bZ = Fn1946(m, d, b, f)
	a = m.M
	U = bZ
	goto E
au:
	Fn4503(m, 16937485, 2799)
	a = m.M
	U = -1
	goto E
W:
	bc = 0
	bd = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	if D == bc {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto o
	}
	Fn2323(m, D)
	a = m.M
o:
	e = a8
	goto a
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	b4 = Fn4470(m, b3, a9)
	a = m.M
	bb = b4
	goto V
J:
	bl = bk
	goto K
}
func Fn5100(m *base.Module, l0 int32) int32 {
	a := m.M
	var ik, c, a0, il, im, a1, bC, in, io, ip, bD, iq, cw, cx, ir, bE int32
	var cy, bF, cz, cA, is, it, d, bG, au, a2, cB, cC, cD, cE, iu, cF int32
	var iv, cG, cH, aa, iw, ix, cI, cJ, cK, cL, cM, iy, O, iz, iA, cN int32
	var cO, cP, ab, iB, iC, cQ, cR, cS, iD, aE, a3, iE, iF, iG, cT, iH int32
	var cU, cV, iI, aF, cW, bH, cX, iJ, cY, iK, cZ, iL, a4, bI, iM, iN int32
	var a5, iO, c0, aG, P, iP, iQ, c1, c2, c3, c4, c5, iR, c6, iS, c7 int32
	var iT, a6, bJ, iU, iV, a7, iW, c8, aH, Q, iX, iY, c9, da, db, iZ int32
	var aI, a8, i0, i1, i2, dc, i3, dd, de, i4, aJ, df, bK, dg, i5, dh int32
	var i6, di, i7, aK, a9, i8, i9, ja, dj, jb, dk, dl, jc, aL, dm, bL int32
	var dn, jd, do, je, dp, jf, ba, bM, jg, jh, bb, ji, dq, av, R, jj int32
	var jk, dr, ds, dt, du, dv, jl, dw, jm, dx, dy, dz, jn, dA, jo, dB int32
	var dC, jp, bc, bN, jq, jr, bd, js, dD, aw, S, jt, ju, dE, dF, dG int32
	var dH, w, dI, jv, dJ, jw, dK, jx, jy, aM, jz, jA, jB, jC, jD, ac int32
	var dL, jE, dM, aN, bO, s, jF, jG, dN, dO, dP, dQ, dR, dS, dT, jH int32
	var dU, jI, dV, jJ, jK, bP, be, jL, jM, bf, bQ, jN, jO, jP, bR, jQ int32
	var jR, dW, dX, dY, bg, dZ, jS, d0, jT, d1, jU, jV, d2, jW, jX, bh int32
	var jY, d3, jZ, j0, j1, T, j2, j3, d4, d5, d6, bi, j4, j5, j6, j7 int32
	var d7, j8, d8, j9, d9, bj, ea, eb, ec, ka, ed, kb, ee, kc, kd, C int32
	var ke, kf, bk, bl, kg, kh, ef, eg, bS, aO, eh, ei, ej, ek, el, bT int32
	var em, ki, en, kj, x, kk, kl, eo, ep, bU, eq, bV, er, es, et, km int32
	var eu, kn, ev, ko, bW, ew, ex, kp, kq, ey, kr, ez, U, eA, ks, eB int32
	var kt, eC, ku, kv, eD, bm, bn, kw, kx, eE, y, eF, eG, eH, ky, eI int32
	var eJ, eK, eL, eM, bX, eN, kz, eO, kA, D, kB, kC, eP, eQ, bY, eR int32
	var bZ, eS, eT, eU, kD, eV, kE, eW, kF, b0, eX, eY, kG, kH, kI, eZ int32
	var kJ, kK, bo, bp, kL, kM, e0, V, e1, e2, e3, e4, e5, b1, e6, kN int32
	var e7, kO, t, kP, kQ, e8, e9, b2, fa, fb, fc, kR, fd, kS, fe, bq int32
	var br, ff, fg, fh, bs, fi, kT, fj, kU, fk, kV, kW, W, kX, kY, fl int32
	var fm, fn, aP, E, fo, fp, fq, fr, b3, fs, kZ, ft, k0, J, k1, k2 int32
	var fu, fv, b4, fw, aQ, fx, fy, k3, fz, k4, fA, bt, fB, fC, fD, k5 int32
	var b5, b6, fE, F, fF, k6, fG, k7, fH, k8, b7, fI, fJ, u, fK, k9 int32
	var la, fL, lb, lc, ld, le, lf, fM, fN, fO, fP, b8, fQ, lg, fR, lh int32
	var li, b9, fS, fT, fU, fV, fW, fX, fY, ax, lj, fZ, f0, f1, ca, f2 int32
	var lk, f3, f4, f5, ll, lm, ln, f6, f7, lo, f8, lp, f9, bu, cb, ga int32
	var gb, z, lq, gc, lr, gd, ge, gf, gg, gh, ls, gi, lt, gj, gk, gl int32
	var gm, gn, lu, gp, lv, gq, gr, gs, gt, gu, lw, gv, lx, gw, gx, gy int32
	var gz, gA, ly, gB, lz, gC, gD, e, f, K, r, X, v, ad, A, ay int32
	var G, aR, L, bv, Y, cc, gE, gF, gG, lA, gH, lB, gI, gJ, ae, az int32
	var lC, af, lD, gK, gL, gM, cd, gN, lE, gO, gP, gQ, lF, gR, ce, gS int32
	var lG, gT, lH, gU, lI, gV, lJ, lK, lL, aA, lM, lN, gW, gX, gY, lO int32
	var gZ, lP, g0, bw, cf, ag, aS, bx, by, bz, g1, g2, g3, aT, lQ, g4 int32
	var g5, g6, cg, g7, lR, g8, g9, ha, lS, lT, hb, ch, aB, aC, hc, hd int32
	var he, hf, hg, hh, hi, H, g, h, i, j, k, l, n, o, p, q int32
	var hj, lU, hk, lV, hl, lW, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, lX, ci, I, ar, hG, hH, hI, cj, lY, lZ, l1, hJ int32
	var hK, l2, ck, hL, hM, hN, hO, hP, l3, hQ, l4, hR, bA, hS, hT, as int32
	var l5, hU, hV, aU, l6, hW, hX, hY, cl, hZ, l7, h0, h1, h2, h3, l8 int32
	var B, cm, cn, at, l9, ma, h4, h5, h6, co, aV, h7, aW, h8, mb, cp int32
	var mc, cq, aD, h9, ia, md, ib, me, mf, mg, mh, cr, N, mi, ic, mj int32
	var mk, ml, Z, mm, mn, id, ie, ig, b, ih, mo, cs, mp, mq, ii, mr int32
	var ij, ms, mt, mu, bB int32
	var mv, aX, mw, ct, mx, aY, my, aZ, mz, cu, mA, cv float64
	var mB, mC, mD, mE, mF, mG, mH, mI int64
	ik = m.G0
	c = ik - 112
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a0 == 0 {
		goto a2
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(il) <= uint32(a0) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a0 + 1
	cx = a0
a3:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	bE = ir
a4:
	cy = 1
	bF = l0 + 4
	cz = *(*int32)(unsafe.Add(a, uint32(bF)))
	cA = cz + cy
	*(*int32)(unsafe.Add(a, uint32(bF))) = cA
	if cA < 1501 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cz
	is = 0
	it = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, it, 16931510)
	a = m.M
	bB = is
D:
	m.G0 = c + 112
	return bB
ac:
	cs = 0
	mp = *(*int32)(unsafe.Add(a, _consts[30]))
	mq = *(*int32)(unsafe.Add(a, _consts[3]))
	ii = *(*int32)(unsafe.Add(a, uint32(mq+88)))
	if ii == cs {
		ij = cs
		goto a6
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ii+4)))
	ij = mr
a6:
	ms = Fn4470(m, ij, mp)
	a = m.M
	if ms == 0 {
		bB = cs
		goto D
	}
	mt = 0
	mu = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, mu, 16926708)
	a = m.M
	bB = mt
	goto D
a7:
	cw = Fn5094(m, 1, l0)
	a = m.M
	if cw == 0 {
		goto ac
	}
	cx = cw
	goto a3
ab:
	iq = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, iq, 16926666)
	a = m.M
	goto ac
a2:
	im = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if im != 0 {
		goto a7
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	in = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if bC == in {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bC + 1
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bD = io
a9:
	if bD != -1 {
		bE = bD
		goto a4
	}
	goto ab
a8:
	ip = Fn9478(m, a1)
	a = m.M
	bD = ip
	goto a9
a5:
	d = bE & -128
	bG = 0
	au = bE & 127
	switch au + -40 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	case 6:
		goto bc
	case 8:
		b = bG
		goto a
	case 18:
		goto bd
	case 20, 22:
		goto be
	case 25:
		goto bf
	case 30:
		goto bg
	case 33:
		goto bh
	case 38:
		goto bi
	case 43:
		goto bj
	case 44:
		goto bk
	case 50:
		goto bl
	case 51:
		goto bm
	case 57:
		dQ = bG
		goto ad
	case 59:
		goto bn
	case 62:
		goto bo
	case 63:
		goto bp
	case 65:
		goto bq
	case 68:
		goto br
	case 74:
		goto bs
	case 75:
		goto bt
	case 76:
		goto bu
	case 77:
		dX = cy
		goto ae
	case 80:
		goto bv
	case 81:
		goto bw
	case 82:
		bP = bG
		goto af
	case 83, 85:
		goto bx
	}
	lS = 0
	lT = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, lT, 17013379)
	a = m.M
	b = lS
a:
	ih = l0 + 4
	mo = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = mo + -1
	bB = b
	goto D
E:
	cn = 0
	at = Fn5094(m, B, l0)
	a = m.M
	if at == cn {
		b = cn
		goto a
	}
	if -1 < B {
		goto by
	}
	l9 = 0
	ma = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ma, 16884468)
	a = m.M
	N = l9
c:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	if N == 0 {
		b = cn
		goto a
	}
	if cm == 0 {
		Z = N
		goto bz
	}
	mi = *(*int32)(unsafe.Add(a, _consts[7]))
	ic = c + 96
	mj = *(*int32)(unsafe.Add(a, uint32(ic)))
	mk = Fn3312(m, mi, mj, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic))) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Z = ml
bz:
	if d != 0 {
		goto bA
	}
	b = Z
	goto a
ag:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	B = l8
	cm = bP
	goto E
g:
	I = Fn5100(m, l0)
	a = m.M
	if I == 0 {
		goto h
	}
	ar = Fn5100(m, l0)
	a = m.M
	if ar != 0 {
		goto bB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hG {
		goto h
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hH
	if hH != 0 {
		goto h
	}
	Fn2323(m, I)
	a = m.M
h:
	hP = 0
	l3 = *(*int32)(unsafe.Add(a, _consts[3]))
	hQ = *(*int32)(unsafe.Add(a, uint32(l3+88)))
	if hQ == hP {
		hR = hP
		goto bC
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(hQ+4)))
	hR = l4
bC:
	if hR == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bA == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hS {
		goto i
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hT
	if hT != 0 {
		goto i
	}
	Fn2323(m, bA)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if au == 125 {
		goto bD
	}
	b = as
	goto a
j:
	if ai == 0 {
		goto F
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hm {
		goto F
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hn
	if hn != 0 {
		goto F
	}
	Fn2323(m, ai)
	a = m.M
F:
	if ak == 0 {
		goto G
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ho {
		goto G
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hp
	if hp != 0 {
		goto G
	}
	Fn2323(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hq {
		goto H
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hr
	if hr != 0 {
		goto H
	}
	Fn2323(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	hs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hs {
		goto I
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ht
	if ht != 0 {
		goto I
	}
	Fn2323(m, al)
	a = m.M
I:
	if am == 0 {
		goto J
	}
	hu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hu {
		goto J
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hv
	if hv != 0 {
		goto J
	}
	Fn2323(m, am)
	a = m.M
J:
	if aq == 0 {
		goto K
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		goto K
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		goto K
	}
	Fn2323(m, aq)
	a = m.M
K:
	if ap == 0 {
		goto L
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hy {
		goto L
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hz
	if hz != 0 {
		goto L
	}
	Fn2323(m, ap)
	a = m.M
L:
	if ao == 0 {
		goto M
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hA {
		goto M
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hB
	if hB != 0 {
		goto M
	}
	Fn2323(m, ao)
	a = m.M
M:
	if an == 0 {
		goto N
	}
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto N
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto N
	}
	Fn2323(m, an)
	a = m.M
N:
	if ah == 0 {
		goto O
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hE {
		goto O
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hF
	if hF != 0 {
		goto O
	}
	Fn2323(m, ah)
	a = m.M
O:
	lX = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = lX
	goto a
b:
	hj = 0
	lU = *(*int32)(unsafe.Add(a, _consts[3]))
	hk = *(*int32)(unsafe.Add(a, uint32(lU+88)))
	if hk == hj {
		hl = hj
		goto bE
	}
	lV = *(*int32)(unsafe.Add(a, uint32(hk+4)))
	hl = lV
bE:
	if hl != 0 {
		ah = g
		ai = h
		aj = i
		ak = j
		al = k
		am = l
		an = n
		ao = o
		ap = p
		aq = q
		goto j
	}
	lW = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, lW, 16798427)
	a = m.M
	ah = g
	ai = h
	aj = i
	ak = j
	al = k
	am = l
	an = n
	ao = o
	ap = p
	aq = q
	goto j
d:
	H = 0
	g = H
	h = H
	i = H
	j = H
	k = H
	l = H
	n = H
	o = H
	p = H
	q = H
	goto b
ah:
	hi = 0
	g = hi
	h = e
	i = r
	j = f
	k = v
	l = A
	n = hi
	o = Y
	p = L
	q = G
	goto b
P:
	if ag == 0 {
		goto Q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hc {
		goto Q
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hd
	if hd != 0 {
		goto Q
	}
	Fn2323(m, ag)
	a = m.M
Q:
	if aB == 0 {
		goto R
	}
	he = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < he {
		goto R
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hf
	if hf != 0 {
		goto R
	}
	Fn2323(m, aB)
	a = m.M
R:
	if aC == 0 {
		goto S
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hg {
		goto S
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hh
	if hh != 0 {
		goto S
	}
	Fn2323(m, aC)
	a = m.M
S:
	b = ch
	goto a
ai:
	hb = 0
	ch = cf
	aB = hb
	aC = hb
	goto P
bd:
	if d != 0 {
		goto bF
	}
	bw = 0
aj:
	if bw < 0 {
		b = 0
		goto a
	}
	cf = 0
	ag = Fn5100(m, l0)
	a = m.M
	if ag == cf {
		goto ai
	}
	aS = Fn5100(m, l0)
	a = m.M
	if aS == 0 {
		goto ai
	}
	bx = Fn5100(m, l0)
	a = m.M
	if bx != 0 {
		goto bG
	}
	ch = cf
	aB = aS
	aC = 0
	goto P
bs:
	gR = Fn5094(m, 4, l0)
	a = m.M
	if gR == 0 {
		goto ak
	}
	ce = *(*int32)(unsafe.Add(a, uint32(gR)))
	if ce < 0 {
		goto ak
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	lG = *(*int32)(unsafe.Add(a, uint32(gS+8)))
	if ce < lG {
		goto bH
	}
ak:
	gT = 0
	lH = *(*int32)(unsafe.Add(a, _consts[3]))
	gU = *(*int32)(unsafe.Add(a, uint32(lH+88)))
	if gU == gT {
		gV = gT
		goto bI
	}
	lI = *(*int32)(unsafe.Add(a, uint32(gU+4)))
	gV = lI
bI:
	if gV == 0 {
		goto bJ
	}
	b = 0
	goto a
bn:
	ll = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ll != 0 {
		goto bK
	}
	lm = 0
	ln = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ln, 16924014)
	a = m.M
	b = lm
	goto a
be:
	fh = Fn5094(m, 4, l0)
	a = m.M
	if fh == 0 {
		goto bL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(fh)))
	if -1 < bs {
		goto bM
	}
bL:
	fi = 0
	kT = *(*int32)(unsafe.Add(a, _consts[3]))
	fj = *(*int32)(unsafe.Add(a, uint32(kT+88)))
	if fj == fi {
		fk = fi
		goto bN
	}
	kU = *(*int32)(unsafe.Add(a, uint32(fj+4)))
	fk = kU
bN:
	if fk == 0 {
		goto bO
	}
	b = 0
	goto a
bx:
	kK = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[22])))
	if bp == kK {
		goto bP
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[22]))) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[23]))) = kM + -1
	Fn2386(m, bp)
	a = m.M
	V = bp
bQ:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[7]))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+3836)))
	e4 = e3 + 4
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	b1 = V + -8
	*(*int32)(unsafe.Add(a, uint32(e5))) = b1
	e6 = V + -4
	kN = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e5 | kN&3
	*(*int32)(unsafe.Add(a, uint32(V+28))) = e1
	*(*int32)(unsafe.Add(a, uint32(V+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(V+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(V+8))) = e1
	e7 = e2 + 3824
	kO = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = kO + 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = e3
	*(*int32)(unsafe.Add(a, uint32(e4))) = b1
	t = V
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = t
	if t != 0 {
		goto bS
	}
	b = 0
	goto a
bm:
	ez = Fn5094(m, 4, l0)
	a = m.M
	if ez == 0 {
		goto bT
	}
	U = *(*int32)(unsafe.Add(a, uint32(ez)))
	if -1 < U {
		goto bU
	}
bT:
	eA = 0
	ks = *(*int32)(unsafe.Add(a, _consts[3]))
	eB = *(*int32)(unsafe.Add(a, uint32(ks+88)))
	if eB == eA {
		eC = eA
		goto bV
	}
	kt = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	eC = kt
bV:
	if eC == 0 {
		goto bW
	}
	b = 0
	goto a
al:
	if C != 0 {
		goto bX
	}
	x = 19731580
T:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = x
	if d == 0 {
		eq = x
		goto bY
	}
	if x == 0 {
		goto k
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kl = Fn1701(m, kk, x)
	a = m.M
	if kl <= -1 {
		goto bZ
	}
	bU = x
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bU
	eq = bU
bY:
	if eq != 0 {
		goto b1
	}
	b = 0
	goto a
ba:
	ea = Fn5094(m, 4, l0)
	a = m.M
	if ea == 0 {
		goto b2
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if -1 < eb {
		C = eb
		goto al
	}
b2:
	ec = 0
	ka = *(*int32)(unsafe.Add(a, _consts[3]))
	ed = *(*int32)(unsafe.Add(a, uint32(ka+88)))
	if ed == ec {
		ee = ec
		goto b3
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	ee = kb
b3:
	if ee == 0 {
		goto b4
	}
	b = 0
	goto a
bb:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bi == 0 {
		goto b5
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(j4) <= uint32(bi) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bi + 1
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = j5
an:
	if bj != -1 {
		C = bj
		goto al
	}
	b = 0
	goto a
ae:
	dY = Fn5094(m, 4, l0)
	a = m.M
	if dY == 0 {
		goto b6
	}
	bg = *(*int32)(unsafe.Add(a, uint32(dY)))
	if -1 < bg {
		goto b7
	}
b6:
	dZ = 0
	jS = *(*int32)(unsafe.Add(a, _consts[3]))
	d0 = *(*int32)(unsafe.Add(a, uint32(jS+88)))
	if d0 == dZ {
		d1 = dZ
		goto b8
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	d1 = jT
b8:
	if d1 == 0 {
		goto b9
	}
	b = 0
	goto a
bu:
	dX = 0
	goto ae
af:
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if be == 0 {
		goto ca
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(jL) <= uint32(be) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = be + 1
	h3 = be
	goto ag
bl:
	bP = 1
	goto af
ad:
	dR = Fn5094(m, 4, l0)
	a = m.M
	if dR == 0 {
		goto cb
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if -1 < dS {
		B = dS
		cm = dQ
		goto E
	}
cb:
	dT = 0
	jH = *(*int32)(unsafe.Add(a, _consts[3]))
	dU = *(*int32)(unsafe.Add(a, uint32(jH+88)))
	if dU == dT {
		dV = dT
		goto cc
	}
	jI = *(*int32)(unsafe.Add(a, uint32(dU+4)))
	dV = jI
cc:
	if dV == 0 {
		goto cd
	}
	b = 0
	goto a
bf:
	dQ = 1
	goto ad
bt:
	dH = Fn5094(m, 4, l0)
	a = m.M
	if dH == 0 {
		goto ce
	}
	w = *(*int32)(unsafe.Add(a, uint32(dH)))
	if -1 < w {
		goto cf
	}
ce:
	dI = 0
	jv = *(*int32)(unsafe.Add(a, _consts[3]))
	dJ = *(*int32)(unsafe.Add(a, uint32(jv+88)))
	if dJ == dI {
		dK = dI
		goto cg
	}
	jw = *(*int32)(unsafe.Add(a, uint32(dJ+4)))
	dK = jw
cg:
	if dK == 0 {
		goto ch
	}
	b = 0
	goto a
bw:
	du = Fn5094(m, 8, l0)
	a = m.M
	if du != 0 {
		goto ci
	}
	cu = float64(-1)
cj:
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = cu
	if base.F64_ne(cu, float64(-1)) != 0 {
		goto ap
	}
	dv = 0
	jl = *(*int32)(unsafe.Add(a, _consts[3]))
	dw = *(*int32)(unsafe.Add(a, uint32(jl+88)))
	if dw == dv {
		dx = dv
		goto ck
	}
	jm = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	dx = jm
ck:
	if dx == 0 {
		goto ap
	}
	b = 0
	goto a
bv:
	iZ = m.G0
	aI = iZ - 256
	m.G0 = aI
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a8 == 0 {
		goto cl
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(i0) <= uint32(a8) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a8 + 1
	de = a8
cm:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	aJ = i4
cn:
	df = Fn5094(m, aJ, l0)
	a = m.M
	if df != 0 {
		goto co
	}
	aY = float64(-1)
U:
	m.G0 = aI + 256
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = aY
	if base.F64_ne(aY, float64(-1)) != 0 {
		goto ar
	}
	dg = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[3]))
	dh = *(*int32)(unsafe.Add(a, uint32(i5+88)))
	if dh == dg {
		di = dg
		goto cp
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	di = i6
cp:
	if di == 0 {
		goto ar
	}
	b = 0
	goto a
bp:
	c4 = Fn5094(m, 8, l0)
	a = m.M
	if c4 != 0 {
		goto cq
	}
	ct = float64(-1)
cr:
	if base.F64_ne(ct, float64(-1)) != 0 {
		goto as
	}
	c5 = 0
	iR = *(*int32)(unsafe.Add(a, _consts[3]))
	c6 = *(*int32)(unsafe.Add(a, uint32(iR+88)))
	if c6 == c5 {
		c7 = c5
		goto cs
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	c7 = iS
cs:
	if c7 == 0 {
		goto as
	}
	b = 0
	goto a
bo:
	iD = m.G0
	aE = iD - 256
	m.G0 = aE
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a3 == 0 {
		goto ct
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(iE) <= uint32(a3) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a3 + 1
	cV = a3
cu:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	aF = iI
cv:
	cW = Fn5094(m, aF, l0)
	a = m.M
	if cW != 0 {
		goto cw
	}
	aX = float64(-1)
V:
	m.G0 = aE + 256
	if base.F64_ne(aX, float64(-1)) != 0 {
		goto au
	}
	cX = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[3]))
	cY = *(*int32)(unsafe.Add(a, uint32(iJ+88)))
	if cY == cX {
		cZ = cX
		goto cx
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	cZ = iK
cx:
	if cZ == 0 {
		goto au
	}
	b = 0
	goto a
br:
	ab = Fn5111(m, l0)
	a = m.M
	if d == 0 {
		b = ab
		goto a
	}
	if ab == 0 {
		goto l
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iC = Fn1701(m, iB, ab)
	a = m.M
	if iC <= -1 {
		goto cy
	}
	cS = ab
cz:
	b = cS
	goto a
bh:
	cL = Fn5094(m, 8, l0)
	a = m.M
	if cL != 0 {
		goto cA
	}
	O = 0
cB:
	if d == 0 {
		b = O
		goto a
	}
	if O == 0 {
		goto m
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iA = Fn1701(m, iz, O)
	a = m.M
	if iA <= -1 {
		goto cC
	}
	cP = O
cD:
	b = cP
	goto a
bq:
	cC = Fn5094(m, 4, l0)
	a = m.M
	if cC == 0 {
		goto cE
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD != -1 {
		cH = cD
		goto av
	}
cE:
	cE = 0
	iu = *(*int32)(unsafe.Add(a, _consts[3]))
	cF = *(*int32)(unsafe.Add(a, uint32(iu+88)))
	if cF == cE {
		cG = cE
		goto cF
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	cG = iv
cF:
	if cG == 0 {
		goto cG
	}
	b = 0
	goto a
bk:
	b = 19571608
	goto a
bg:
	b = 19571624
	goto a
bc:
	b = 19635908
	goto a
bj:
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cB {
		b = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cB + 1
	b = a2
	goto a
bi:
	b = 19619644
	goto a
av:
	aa = Fn1784(m, cH)
	a = m.M
	if d == 0 {
		b = aa
		goto a
	}
	if aa == 0 {
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ix = Fn1701(m, iw, aa)
	a = m.M
	if ix <= -1 {
		goto cH
	}
	cK = aa
cI:
	b = cK
	goto a
cG:
	cH = -1
	goto av
n:
	cK = 0
	goto cI
cH:
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cJ
	if cJ != 0 {
		goto n
	}
	Fn2323(m, aa)
	a = m.M
	goto n
cA:
	cM = 1
	iy = Fn1802(m, cL, 8, cM, cM)
	a = m.M
	O = iy
	goto cB
m:
	cP = 0
	goto cD
cC:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto m
	}
	Fn2323(m, O)
	a = m.M
	goto m
l:
	cS = 0
	goto cz
cy:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		goto l
	}
	Fn2323(m, ab)
	a = m.M
	goto l
au:
	iL = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[32])))
	if bI == iL {
		goto cJ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[32]))) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[33]))) = iN + -1
	aG = bI
aw:
	Fn2386(m, aG)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aG+8))) = aX
	P = aG
cK:
	if d == 0 {
		b = P
		goto a
	}
	if P == 0 {
		goto o
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iQ = Fn1701(m, iP, P)
	a = m.M
	if iQ <= -1 {
		goto cL
	}
	c3 = P
cM:
	b = c3
	goto a
cN:
	cU = Fn5094(m, 1, l0)
	a = m.M
	if cU != 0 {
		cV = cU
		goto cu
	}
	aX = float64(-1)
	goto V
at:
	iH = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, iH, 16926666)
	a = m.M
	aX = float64(-1)
	goto V
ct:
	iF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if iF != 0 {
		goto cN
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = Fn9502(m, iG)
	a = m.M
	if cT != -1 {
		aF = cT
		goto cv
	}
	goto at
cw:
	if aF == 0 {
		goto cO
	}
	base.MemoryCopy(m, aE, cW, aF)
cO:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+aF))) = uint8(bH)
	mv = Fn5793(m, aE, bH, bH)
	a = m.M
	aX = mv
	goto V
cJ:
	a5 = Fn2589(m, 16)
	a = m.M
	if a5 == 0 {
		iO = Fn4493(m)
		a = m.M
		P = iO
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = 19603868
	c0 = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < c0 {
		aG = a5
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = c0 + 1
	aG = a5
	goto aw
o:
	c3 = 0
	goto cM
cL:
	c1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c2
	if c2 != 0 {
		goto o
	}
	Fn2323(m, P)
	a = m.M
	goto o
as:
	iT = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	bJ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32])))
	if bJ == iT {
		goto cP
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32]))) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[33]))) = iV + -1
	aH = bJ
ax:
	Fn2386(m, aH)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aH+8))) = ct
	Q = aH
cQ:
	if d == 0 {
		b = Q
		goto a
	}
	if Q == 0 {
		goto p
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iY = Fn1701(m, iX, Q)
	a = m.M
	if iY <= -1 {
		goto cR
	}
	db = Q
cS:
	b = db
	goto a
cq:
	mw = Fn1467(m, c4, 1)
	a = m.M
	ct = mw
	goto cr
cP:
	a7 = Fn2589(m, 16)
	a = m.M
	if a7 == 0 {
		iW = Fn4493(m)
		a = m.M
		Q = iW
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = 19603868
	c8 = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < c8 {
		aH = a7
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = c8 + 1
	aH = a7
	goto ax
p:
	db = 0
	goto cS
cR:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		goto p
	}
	Fn2323(m, Q)
	a = m.M
	goto p
cT:
	dd = Fn5094(m, 1, l0)
	a = m.M
	if dd != 0 {
		de = dd
		goto cm
	}
	aY = float64(-1)
	goto U
aq:
	i3 = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, i3, 16926666)
	a = m.M
	aY = float64(-1)
	goto U
cl:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i1 != 0 {
		goto cT
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = Fn9502(m, i2)
	a = m.M
	if dc != -1 {
		aJ = dc
		goto cn
	}
	goto aq
co:
	if aJ == 0 {
		goto cU
	}
	base.MemoryCopy(m, aI, df, aJ)
cU:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ))) = uint8(bK)
	mx = Fn5793(m, aI, bK, bK)
	a = m.M
	aY = mx
	goto U
ar:
	i7 = m.G0
	aK = i7 - 256
	m.G0 = aK
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a9 == 0 {
		goto cV
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(i8) <= uint32(a9) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a9 + 1
	dl = a9
cW:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	aL = jc
cX:
	dm = Fn5094(m, aL, l0)
	a = m.M
	if dm != 0 {
		goto cY
	}
	aZ = float64(-1)
W:
	m.G0 = aK + 256
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aZ
	if base.F64_ne(aZ, float64(-1)) != 0 {
		goto az
	}
	dn = 0
	jd = *(*int32)(unsafe.Add(a, _consts[3]))
	do = *(*int32)(unsafe.Add(a, uint32(jd+88)))
	if do == dn {
		dp = dn
		goto cZ
	}
	je = *(*int32)(unsafe.Add(a, uint32(do+4)))
	dp = je
cZ:
	if dp == 0 {
		goto az
	}
	b = 0
	goto a
c0:
	dk = Fn5094(m, 1, l0)
	a = m.M
	if dk != 0 {
		dl = dk
		goto cW
	}
	aZ = float64(-1)
	goto W
ay:
	jb = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, jb, 16926666)
	a = m.M
	aZ = float64(-1)
	goto W
cV:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i9 != 0 {
		goto c0
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = Fn9502(m, ja)
	a = m.M
	if dj != -1 {
		aL = dj
		goto cX
	}
	goto ay
cY:
	if aL == 0 {
		goto c1
	}
	base.MemoryCopy(m, aK, dm, aL)
c1:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(aK+aL))) = uint8(bL)
	my = Fn5793(m, aK, bL, bL)
	a = m.M
	aZ = my
	goto W
az:
	mB = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c))) = mC
	jf = 0
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	bM = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
	if bM == jf {
		goto c2
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35]))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[36]))) = jh + -1
	av = bM
aA:
	Fn2386(m, av)
	a = m.M
	mD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(av+16))) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = mE
	R = av
c3:
	if d == 0 {
		b = R
		goto a
	}
	if R == 0 {
		goto q
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	jk = Fn1701(m, jj, R)
	a = m.M
	if jk <= -1 {
		goto c4
	}
	dt = R
c5:
	b = dt
	goto a
c2:
	bb = Fn2589(m, 24)
	a = m.M
	if bb == 0 {
		ji = Fn4493(m)
		a = m.M
		R = ji
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = 19579228
	dq = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < dq {
		av = bb
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = dq + 1
	av = bb
	goto aA
q:
	dt = 0
	goto c5
c4:
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ds
	if ds != 0 {
		goto q
	}
	Fn2323(m, R)
	a = m.M
	goto q
ci:
	mz = Fn1467(m, du, 1)
	a = m.M
	cu = mz
	goto cj
ap:
	dy = Fn5094(m, 8, l0)
	a = m.M
	if dy != 0 {
		goto c6
	}
	cv = float64(-1)
c7:
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = cv
	if base.F64_ne(cv, float64(-1)) != 0 {
		goto aB
	}
	dz = 0
	jn = *(*int32)(unsafe.Add(a, _consts[3]))
	dA = *(*int32)(unsafe.Add(a, uint32(jn+88)))
	if dA == dz {
		dB = dz
		goto c8
	}
	jo = *(*int32)(unsafe.Add(a, uint32(dA+4)))
	dB = jo
c8:
	if dB == 0 {
		goto aB
	}
	b = 0
	goto a
c6:
	mA = Fn1467(m, dy, 1)
	a = m.M
	cv = mA
	goto c7
aB:
	mF = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mG
	dC = c + 16
	jp = 0
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	bN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35])))
	if bN == jp {
		goto c9
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35]))) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[36]))) = jr + -1
	aw = bN
aC:
	Fn2386(m, aw)
	a = m.M
	mH = *(*int64)(unsafe.Add(a, uint32(dC)+8))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = mI
	S = aw
da:
	if d == 0 {
		b = S
		goto a
	}
	if S == 0 {
		goto r
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ju = Fn1701(m, jt, S)
	a = m.M
	if ju <= -1 {
		goto db
	}
	dG = S
dc:
	b = dG
	goto a
c9:
	bd = Fn2589(m, 24)
	a = m.M
	if bd == 0 {
		js = Fn4493(m)
		a = m.M
		S = js
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = 19579228
	dD = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < dD {
		aw = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = dD + 1
	aw = bd
	goto aC
r:
	dG = 0
	goto dc
db:
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dE {
		goto r
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dF
	if dF != 0 {
		goto r
	}
	Fn2323(m, S)
	a = m.M
	goto r
cf:
	aM = Fn5094(m, w, l0)
	a = m.M
	if aM != 0 {
		goto dd
	}
	b = 0
	goto a
ch:
	jx = 0
	jy = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, jy, 17013077)
	a = m.M
	b = jx
	goto a
dd:
	if -1 < w {
		goto de
	}
	jz = 0
	jA = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, jA, 16883995)
	a = m.M
	s = jz
e:
	if d == 0 {
		b = s
		goto a
	}
	if s == 0 {
		goto s
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	jG = Fn1701(m, jF, s)
	a = m.M
	if jG <= -1 {
		goto df
	}
	dP = s
dg:
	b = dP
	goto a
de:
	if aM == 0 {
		goto dh
	}
	if w == 1 {
		jB = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
		s = jB*24 + 19690980
		goto e
	}
dh:
	if w == 0 {
		s = 19690960
		goto e
	}
	if !(uint32(w) < 2147483631) {
		jC = 0
		jD = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, jD, 16905618)
		a = m.M
		s = jC
		goto e
	}
	ac = Fn2589(m, w+17)
	a = m.M
	if ac == 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 19575216
	dL = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < dL {
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = dL + 1
dj:
	Fn2386(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = w
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+w+16))) = uint8(jE)
	aN = ac
dk:
	if aM == 0 {
		bO = aN
		goto X
	}
	if w == 0 {
		bO = aN
		goto X
	}
	base.MemoryCopy(m, aN+16, aM, w)
	s = aN
	goto e
X:
	s = bO
	goto e
di:
	dM = Fn4493(m)
	a = m.M
	if dM != 0 {
		aN = dM
		goto dk
	}
	bO = 0
	goto X
s:
	dP = 0
	goto dg
df:
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto s
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto s
	}
	Fn2323(m, s)
	a = m.M
	goto s
cd:
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, jK, 17013169)
	a = m.M
	b = jJ
	goto a
dl:
	dW = Fn5094(m, 1, l0)
	a = m.M
	if dW != 0 {
		h3 = dW
		goto ag
	}
	b = 0
	goto a
ao:
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, jR, 16926666)
	a = m.M
	b = jQ
	goto a
ca:
	jM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if jM != 0 {
		goto dl
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if bQ == jN {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bQ + 1
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bR = jO
dn:
	if bR != -1 {
		B = bR
		cm = bP
		goto E
	}
	goto ao
dm:
	jP = Fn9478(m, bf)
	a = m.M
	bR = jP
	goto dn
b7:
	if bg == 0 {
		goto do
	}
	d2 = Fn5094(m, bg, l0)
	a = m.M
	if d2 != 0 {
		goto dp
	}
	b = 0
	goto a
b9:
	jU = 0
	jV = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, jV, 17013169)
	a = m.M
	b = jU
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bh
	if bh != 0 {
		goto dq
	}
	b = 0
	goto a
do:
	jX = *(*int32)(unsafe.Add(a, _consts[28]))
	bh = jX
	goto aD
dp:
	jW = Fn3308(m, d2, bg, 0, 16806747, 0)
	a = m.M
	bh = jW
	goto aD
dq:
	if dX != 0 {
		T = bh
		goto dr
	}
	jY = *(*int32)(unsafe.Add(a, _consts[7]))
	d3 = c + 96
	jZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	j0 = Fn3312(m, jY, jZ, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3))) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	T = j1
dr:
	if d == 0 {
		b = T
		goto a
	}
	if T == 0 {
		goto t
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j3 = Fn1701(m, j2, T)
	a = m.M
	if j3 <= -1 {
		goto ds
	}
	d6 = T
dt:
	b = d6
	goto a
t:
	d6 = 0
	goto dt
ds:
	d4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d4 {
		goto t
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d5
	if d5 != 0 {
		goto t
	}
	Fn2323(m, T)
	a = m.M
	goto t
aE:
	bj = -1
	goto an
aF:
	bj = d9
	goto an
du:
	d8 = Fn5094(m, 1, l0)
	a = m.M
	if d8 == 0 {
		goto aE
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	d9 = j9
	goto aF
am:
	j8 = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4467(m, j8, 16926666)
	a = m.M
	goto aE
b5:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j6 != 0 {
		goto du
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d7 = Fn9502(m, j7)
	a = m.M
	if d7 != -1 {
		d9 = d7
		goto aF
	}
	goto am
b4:
	kc = 0
	kd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, kd, 17013213)
	a = m.M
	b = kc
	goto a
bX:
	if !(-1 < C) {
		Fn4503(m, 16937735, 40)
		a = m.M
		x = 0
		goto T
	}
	if 20 < uint32(C) {
		goto dv
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[7]))
	bk = kf + C<<3
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	if bl == ke {
		goto aG
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8]))) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[9]))) = kh + -1
	Fn2386(m, bl)
	a = m.M
	bS = bl
dw:
	*(*int32)(unsafe.Add(a, uint32(bS+12))) = -1
	aO = bS
dx:
	eh = C << 2
	if eh == 0 {
		goto dy
	}
	base.MemoryFill(m, aO+16, int32(0), eh)
dy:
	ei = *(*int32)(unsafe.Add(a, _consts[7]))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+3836)))
	ek = ej + 4
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bT = aO + -8
	*(*int32)(unsafe.Add(a, uint32(el))) = bT
	em = aO + -4
	ki = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = el | ki&3
	en = ei + 3824
	kj = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = kj + 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ej
	*(*int32)(unsafe.Add(a, uint32(ek))) = bT
	x = aO
	goto T
aH:
	x = 0
	goto T
dz:
	eg = Fn4493(m)
	a = m.M
	if eg != 0 {
		aO = eg
		goto dx
	}
	goto aH
aG:
	ef = Fn4590(m, 19637168, C)
	a = m.M
	if ef != 0 {
		bS = ef
		goto dw
	}
	goto aH
dv:
	if 536870907 < uint32(C) {
		goto dz
	}
	goto aG
k:
	bU = 0
	goto b0
bZ:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto k
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep != 0 {
		goto k
	}
	Fn2323(m, x)
	a = m.M
	goto k
b1:
	if C < 1 {
		goto Y
	}
	bV = 16
	er = C
dA:
	es = Fn5100(m, l0)
	a = m.M
	if es != 0 {
		goto dB
	}
	et = 0
	km = *(*int32)(unsafe.Add(a, _consts[3]))
	eu = *(*int32)(unsafe.Add(a, uint32(km+88)))
	if eu == et {
		ev = et
		goto dC
	}
	kn = *(*int32)(unsafe.Add(a, uint32(eu+4)))
	ev = kn
dC:
	if ev != 0 {
		goto dD
	}
	ko = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, ko, 16900260)
	a = m.M
dD:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ex
	if ex == 0 {
		Fn2323(m, bW)
		a = m.M
		kp = *(*int32)(unsafe.Add(a, uint32(c)+96))
		b = kp
		goto a
	}
Y:
	kr = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = kr
	goto a
dB:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(kq+bV))) = es
	ey = er + -1
	if ey != 0 {
		bV = bV + 4
		er = ey
		goto dA
	}
	goto Y
bU:
	if -1 < U {
		goto dE
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	D = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	if d == 0 {
		eR = D
		goto dF
	}
	if D == 0 {
		goto u
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kC = Fn1701(m, kB, D)
	a = m.M
	if kC <= -1 {
		goto dG
	}
	bY = D
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bY
	eR = bY
dF:
	if eR != 0 {
		goto dI
	}
	b = 0
	goto a
bW:
	ku = 0
	kv = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, kv, 17012994)
	a = m.M
	b = ku
	goto a
dE:
	eD = 0
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[26])))
	if bn == eD {
		goto dJ
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[26]))) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[27]))) = kx + -1
	Fn2386(m, bn)
	a = m.M
	y = bn
dK:
	if U != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(y+12))) = 0
dM:
	eJ = *(*int32)(unsafe.Add(a, _consts[7]))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+3836)))
	eL = eK + 4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bX = y + -8
	*(*int32)(unsafe.Add(a, uint32(eM))) = bX
	eN = y + -4
	kz = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eM | kz&3
	*(*int32)(unsafe.Add(a, uint32(y+16))) = U
	*(*int32)(unsafe.Add(a, uint32(y+8))) = U
	eO = eJ + 3824
	kA = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = kA + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eK
	*(*int32)(unsafe.Add(a, uint32(eL))) = bX
	D = y
	goto aI
aJ:
	D = eI
	goto aI
dJ:
	eE = Fn4588(m, 19608672)
	a = m.M
	if eE == 0 {
		eI = eD
		goto aJ
	}
	y = eE
	goto dK
dL:
	eF = Fn2580(m, U, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+12))) = eF
	if eF != 0 {
		goto dM
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eG {
		goto aK
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eH
	if eH != 0 {
		goto aK
	}
	Fn2323(m, y)
	a = m.M
aK:
	ky = Fn4493(m)
	a = m.M
	eI = ky
	goto aJ
u:
	bY = 0
	goto dH
dG:
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto u
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto u
	}
	Fn2323(m, D)
	a = m.M
	goto u
dI:
	if U == 0 {
		goto Z
	}
	bZ = 0
	eS = U
dN:
	eT = Fn5100(m, l0)
	a = m.M
	if eT != 0 {
		goto dO
	}
	eU = 0
	kD = *(*int32)(unsafe.Add(a, _consts[3]))
	eV = *(*int32)(unsafe.Add(a, uint32(kD+88)))
	if eV == eU {
		eW = eU
		goto dP
	}
	kE = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	eW = kE
dP:
	if eW != 0 {
		goto dQ
	}
	kF = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, kF, 16784782)
	a = m.M
dQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eX {
		goto Z
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = eY
	if eY == 0 {
		Fn2323(m, b0)
		a = m.M
		kG = *(*int32)(unsafe.Add(a, uint32(c)+96))
		b = kG
		goto a
	}
Z:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = kJ
	goto a
dO:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+96))
	kI = *(*int32)(unsafe.Add(a, uint32(kH+12)))
	*(*int32)(unsafe.Add(a, uint32(kI+bZ))) = eT
	eZ = eS + -1
	if eZ != 0 {
		bZ = bZ + 4
		eS = eZ
		goto dN
	}
	goto Z
bP:
	e0 = Fn4588(m, 19611248)
	a = m.M
	if e0 != 0 {
		V = e0
		goto bQ
	}
	Fn1928(m, 19614452)
	a = m.M
	t = 0
	goto bR
bS:
	if au != 123 {
		goto dR
	}
	if d != 0 {
		goto dS
	}
	ci = 0
	goto g
dR:
	if d != 0 {
		goto dT
	}
	bq = 0
aL:
	if -1 < bq {
		ci = bq
		goto g
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = br
	ff = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ff {
		b = br
		goto a
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fg
	if fg != 0 {
		b = br
		goto a
	}
	Fn2323(m, t)
	a = m.M
	b = br
	goto a
dS:
	if t == 0 {
		goto v
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kQ = Fn1701(m, kP, t)
	a = m.M
	if kQ <= -1 {
		goto dU
	}
	b2 = t
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b2
	fa = 0
	if b2 != 0 {
		ci = fa
		goto g
	}
	b = fa
	goto a
v:
	b2 = 0
	goto dV
dU:
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e8 {
		goto v
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e9
	if e9 != 0 {
		goto v
	}
	Fn2323(m, t)
	a = m.M
	goto v
dT:
	fb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+8)))
	if !(fc < 2147483646) {
		kR = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, kR, 17012954)
		a = m.M
		bq = -1
		goto aL
	}
	fd = -1
	kS = Fn1701(m, fb, 19619644)
	a = m.M
	if fd < kS {
		goto dW
	}
	fe = fd
dX:
	bq = fe
	goto aL
dW:
	fe = fc
	goto dX
bM:
	if au != 62 {
		goto aM
	}
	if bs != 0 {
		goto aM
	}
	W = Fn5116(m)
	a = m.M
	if W != 0 {
		goto dY
	}
	b = 0
	goto a
bO:
	kV = 0
	kW = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, kW, 17013036)
	a = m.M
	b = kV
	goto a
aM:
	if au != 60 {
		goto dZ
	}
	aP = 0
	E = Fn2863(m, 19634640, aP)
	a = m.M
	if E == aP {
		J = aP
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(E+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(E+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(E+20))) = E + 32
	*(*int32)(unsafe.Add(a, uint32(E+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(E+8))) = 0
	fo = *(*int32)(unsafe.Add(a, _consts[7]))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+3836)))
	fq = fp + 4
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	b3 = E + -8
	*(*int32)(unsafe.Add(a, uint32(fr))) = b3
	fs = E + -4
	kZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fr | kZ&3
	ft = fo + 3824
	k0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = k0 + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fp
	*(*int32)(unsafe.Add(a, uint32(fq))) = b3
	J = E
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = J
	if d == 0 {
		b5 = J
		b6 = aP
		goto aN
	}
	if J == 0 {
		goto w
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	k2 = Fn1701(m, k1, J)
	a = m.M
	if k2 <= -1 {
		goto d1
	}
	b4 = J
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b4
	b5 = b4
	b6 = aP
aN:
	if b5 != 0 {
		goto d3
	}
	b = 0
	goto a
dY:
	if d == 0 {
		b = W
		goto a
	}
	if W == 0 {
		goto x
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kY = Fn1701(m, kX, W)
	a = m.M
	if kY <= -1 {
		goto d4
	}
	fn = W
d5:
	b = fn
	goto a
x:
	fn = 0
	goto d5
d4:
	fl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fl {
		goto x
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fm
	if fm != 0 {
		goto x
	}
	Fn2323(m, W)
	a = m.M
	goto x
dZ:
	fw = 0
	aQ = Fn2682(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aQ
	if d != 0 {
		goto d6
	}
	bt = 0
aO:
	if -1 < bt {
		goto aP
	}
	if aQ == 0 {
		b = fw
		goto a
	}
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fC {
		b = fB
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD
	if fD != 0 {
		goto aP
	}
	Fn2323(m, aQ)
	a = m.M
aP:
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b5 = k5
	b6 = bt
	goto aN
w:
	b4 = 0
	goto d2
d1:
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto w
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto w
	}
	Fn2323(m, J)
	a = m.M
	goto w
d6:
	fx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+8)))
	if !(fy < 2147483646) {
		k3 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, k3, 17012954)
		a = m.M
		bt = -1
		goto aO
	}
	fz = -1
	k4 = Fn1701(m, fx, 19619644)
	a = m.M
	if fz < k4 {
		goto d7
	}
	fA = fz
d8:
	bt = fA
	goto aO
d7:
	fA = fy
	goto d8
d3:
	if bs == 0 {
		goto f
	}
	fE = bs
d9:
	F = Fn5100(m, l0)
	a = m.M
	if F != 0 {
		goto ea
	}
	fF = 0
	k6 = *(*int32)(unsafe.Add(a, _consts[3]))
	fG = *(*int32)(unsafe.Add(a, uint32(k6+88)))
	if fG == fF {
		fH = fF
		goto eb
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(fG+4)))
	fH = k7
eb:
	if fH != 0 {
		goto ec
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, k8, 16794209)
	a = m.M
ec:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fI {
		goto f
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fJ
	if fJ != 0 {
		goto f
	}
	Fn2323(m, b7)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if au == 60 {
		b = ax
		goto a
	}
	if ax == 0 {
		goto y
	}
	if d == 0 {
		goto y
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fZ = lj + 12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = b6 << 2
	ca = *(*int32)(unsafe.Add(a, uint32(f0+f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f2 {
		f3 = f0
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2 + 1
	lk = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f3 = lk
ed:
	*(*int32)(unsafe.Add(a, uint32(f3+f1))) = ax
	f4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = f5
	if f5 != 0 {
		goto y
	}
	Fn2323(m, ca)
	a = m.M
y:
	b = ax
	goto a
ea:
	u = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if fK == 19634640 {
		goto ee
	}
	k9 = Fn2866(m, fK, 19634640)
	a = m.M
	if k9 == 0 {
		goto ef
	}
ee:
	la = Fn2691(m, u, F)
	a = m.M
	b9 = la
aQ:
	if b9 != -1 {
		goto eg
	}
	fS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fT
	if fT != 0 {
		goto aR
	}
	Fn2323(m, u)
	a = m.M
aR:
	fU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fV
	if fV != 0 {
		goto aS
	}
	Fn2323(m, F)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	goto f
eg:
	fW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fW {
		goto aT
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fX
	if fX != 0 {
		goto aT
	}
	Fn2323(m, F)
	a = m.M
aT:
	fY = fE + -1
	if fY != 0 {
		fE = fY
		goto d9
	}
	goto f
ef:
	fL = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if fL == 19635216 {
		goto eh
	}
	lb = Fn2866(m, fL, 19635216)
	a = m.M
	if lb == 0 {
		goto aU
	}
eh:
	lc = *(*int32)(unsafe.Add(a, uint32(u)))
	if lc != 1 {
		goto aU
	}
	ld = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ld != 19635216 {
		goto aa
	}
	le = Fn4594(m, u)
	a = m.M
	if le != 0 {
		goto aa
	}
	lf = Fn4594(m, F)
	a = m.M
	if lf == 0 {
		goto aa
	}
	fM = *(*int32)(unsafe.Add(a, _consts[7]))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+3836)))
	fO = fN + 4
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	b8 = u + -8
	*(*int32)(unsafe.Add(a, uint32(fP))) = b8
	fQ = u + -4
	lg = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fP | lg&3
	fR = fM + 3824
	lh = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = lh + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fN
	*(*int32)(unsafe.Add(a, uint32(fO))) = b8
aa:
	li = Fn2691(m, u, F)
	a = m.M
	b9 = li
	goto aQ
aU:
	Fn4503(m, 16937459, 3121)
	a = m.M
	b9 = -1
	goto aQ
bK:
	if d != 0 {
		goto ei
	}
	bu = 0
aV:
	if bu < 0 {
		b = 0
		goto a
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cb
	ga = Fn5094(m, 4, l0)
	a = m.M
	if ga == cb {
		goto ej
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if gb != -1 {
		ge = gb
		goto ek
	}
ej:
	z = 0
	lq = *(*int32)(unsafe.Add(a, _consts[3]))
	gc = *(*int32)(unsafe.Add(a, uint32(lq+88)))
	if gc == z {
		gd = z
		goto el
	}
	lr = *(*int32)(unsafe.Add(a, uint32(gc+4)))
	gd = lr
el:
	if gd != 0 {
		g = cb
		h = z
		i = z
		j = z
		k = z
		l = z
		n = z
		o = z
		p = z
		q = z
		goto b
	}
	ge = -1
ek:
	gf = Fn5094(m, 4, l0)
	a = m.M
	if gf == 0 {
		goto em
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if gg != -1 {
		gk = gg
		goto en
	}
em:
	gh = 0
	ls = *(*int32)(unsafe.Add(a, _consts[3]))
	gi = *(*int32)(unsafe.Add(a, uint32(ls+88)))
	if gi == gh {
		gj = gh
		goto eo
	}
	lt = *(*int32)(unsafe.Add(a, uint32(gi+4)))
	gj = lt
eo:
	if gj != 0 {
		goto d
	}
	gk = -1
en:
	gl = Fn5094(m, 4, l0)
	a = m.M
	if gl == 0 {
		goto ep
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if gm != -1 {
		gr = gm
		goto eq
	}
ep:
	gn = 0
	lu = *(*int32)(unsafe.Add(a, _consts[3]))
	gp = *(*int32)(unsafe.Add(a, uint32(lu+88)))
	if gp == gn {
		gq = gn
		goto er
	}
	lv = *(*int32)(unsafe.Add(a, uint32(gp+4)))
	gq = lv
er:
	if gq != 0 {
		goto d
	}
	gr = -1
eq:
	gs = Fn5094(m, 4, l0)
	a = m.M
	if gs == 0 {
		goto es
	}
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if gt != -1 {
		gx = gt
		goto et
	}
es:
	gu = 0
	lw = *(*int32)(unsafe.Add(a, _consts[3]))
	gv = *(*int32)(unsafe.Add(a, uint32(lw+88)))
	if gv == gu {
		gw = gu
		goto eu
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gv+4)))
	gw = lx
eu:
	if gw != 0 {
		goto d
	}
	gx = -1
et:
	gy = Fn5094(m, 4, l0)
	a = m.M
	if gy == 0 {
		goto ev
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	if gz != -1 {
		gD = gz
		goto ew
	}
ev:
	gA = 0
	ly = *(*int32)(unsafe.Add(a, _consts[3]))
	gB = *(*int32)(unsafe.Add(a, uint32(ly+88)))
	if gB == gA {
		gC = gA
		goto ex
	}
	lz = *(*int32)(unsafe.Add(a, uint32(gB+4)))
	gC = lz
ex:
	if gC != 0 {
		goto d
	}
	gD = -1
ew:
	e = Fn5100(m, l0)
	a = m.M
	if e == 0 {
		goto d
	}
	f = Fn5100(m, l0)
	a = m.M
	if f != 0 {
		goto ey
	}
	K = 0
	g = K
	h = e
	i = K
	j = K
	k = K
	l = K
	n = K
	o = K
	p = K
	q = K
	goto b
ei:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+8)))
	if !(f7 < 2147483646) {
		lo = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, lo, 17012954)
		a = m.M
		bu = -1
		goto aV
	}
	f8 = -1
	lp = Fn1701(m, f6, 19619644)
	a = m.M
	if f8 < lp {
		goto ez
	}
	f9 = f8
eA:
	bu = f9
	goto aV
ez:
	f9 = f7
	goto eA
ey:
	r = Fn5100(m, l0)
	a = m.M
	if r == 0 {
		X = 0
		g = X
		h = e
		i = X
		j = f
		k = X
		l = X
		n = X
		o = X
		p = X
		q = X
		goto b
	}
	v = Fn5100(m, l0)
	a = m.M
	if v == 0 {
		ad = 0
		g = ad
		h = e
		i = r
		j = f
		k = ad
		l = ad
		n = ad
		o = ad
		p = ad
		q = ad
		goto b
	}
	A = Fn5100(m, l0)
	a = m.M
	if A == 0 {
		ay = 0
		g = ay
		h = e
		i = r
		j = f
		k = v
		l = ay
		n = ay
		o = ay
		p = ay
		q = ay
		goto b
	}
	G = Fn5100(m, l0)
	a = m.M
	if G == 0 {
		aR = 0
		g = aR
		h = e
		i = r
		j = f
		k = v
		l = A
		n = aR
		o = aR
		p = aR
		q = aR
		goto b
	}
	L = Fn5100(m, l0)
	a = m.M
	if L == 0 {
		bv = 0
		g = bv
		h = e
		i = r
		j = f
		k = v
		l = A
		n = bv
		o = bv
		p = bv
		q = G
		goto b
	}
	Y = Fn5100(m, l0)
	a = m.M
	if Y == 0 {
		cc = 0
		g = cc
		h = e
		i = r
		j = f
		k = v
		l = A
		n = cc
		o = cc
		p = L
		q = G
		goto b
	}
	gE = Fn5094(m, 4, l0)
	a = m.M
	if gE == 0 {
		goto eB
	}
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF != -1 {
		gJ = gF
		goto eC
	}
eB:
	gG = 0
	lA = *(*int32)(unsafe.Add(a, _consts[3]))
	gH = *(*int32)(unsafe.Add(a, uint32(lA+88)))
	if gH == gG {
		gI = gG
		goto eD
	}
	lB = *(*int32)(unsafe.Add(a, uint32(gH+4)))
	gI = lB
eD:
	if gI != 0 {
		goto ah
	}
	gJ = -1
eC:
	ae = Fn5100(m, l0)
	a = m.M
	if ae == 0 {
		goto ah
	}
	az = Fn5100(m, l0)
	a = m.M
	if az == 0 {
		g = 0
		h = e
		i = r
		j = f
		k = v
		l = A
		n = ae
		o = Y
		p = L
		q = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gr
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gk
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ge
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gD
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	lC = Fn981(m, c+32)
	a = m.M
	if lC < 0 {
		goto eE
	}
	af = Fn983(m, c+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = af
	if af == 0 {
		g = az
		h = e
		i = r
		j = f
		k = v
		l = A
		n = ae
		o = Y
		p = L
		q = G
		goto b
	}
	if af == 0 {
		goto z
	}
	if d == 0 {
		goto z
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gK = lD + 12
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = bu << 2
	cd = *(*int32)(unsafe.Add(a, uint32(gL+gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gN {
		gO = gL
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gN + 1
	lE = *(*int32)(unsafe.Add(a, uint32(gK)))
	gO = lE
eF:
	*(*int32)(unsafe.Add(a, uint32(gO+gM))) = af
	gP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gP {
		goto z
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gQ
	if gQ != 0 {
		goto z
	}
	Fn2323(m, cd)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = af
	ah = az
	ai = e
	aj = r
	ak = f
	al = v
	am = A
	an = ae
	ao = Y
	ap = L
	aq = G
	goto j
eE:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if lF != 0 {
		ah = az
		ai = e
		aj = r
		ak = f
		al = v
		am = A
		an = ae
		ao = Y
		ap = L
		aq = G
		goto j
	}
	g = az
	h = e
	i = r
	j = f
	k = v
	l = A
	n = ae
	o = Y
	p = L
	q = G
	goto b
bH:
	lL = *(*int32)(unsafe.Add(a, uint32(gS+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(lL+ce<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aA
	if aA != 19619644 {
		goto eG
	}
	lM = 0
	lN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, lN, 17013416)
	a = m.M
	b = lM
	goto a
bJ:
	lJ = 0
	lK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, lK, 17013416)
	a = m.M
	b = lJ
	goto a
eG:
	gW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gW {
		b = aA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW + 1
	b = aA
	goto a
bF:
	gX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX+8)))
	if !(gY < 2147483646) {
		lO = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, lO, 17012954)
		a = m.M
		bw = -1
		goto aj
	}
	gZ = -1
	lP = Fn1701(m, gX, 19619644)
	a = m.M
	if gZ < lP {
		goto eH
	}
	g0 = gZ
eI:
	bw = g0
	goto aj
eH:
	g0 = gY
	goto eI
bG:
	if aS != 0 {
		goto eJ
	}
	by = 19619644
eK:
	if ag != 0 {
		goto eL
	}
	bz = 19619644
eM:
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g1 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g1 + 1
eN:
	g2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g2 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = g2 + 1
eO:
	if bx != 0 {
		goto eP
	}
	g3 = 19619644
eQ:
	aT = Fn2745(m, bz, by, g3)
	a = m.M
	if aT == 0 {
		goto A
	}
	if d == 0 {
		goto A
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g4 = lQ + 12
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = bw << 2
	cg = *(*int32)(unsafe.Add(a, uint32(g5+g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g7 {
		g8 = g5
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = g7 + 1
	lR = *(*int32)(unsafe.Add(a, uint32(g4)))
	g8 = lR
eR:
	*(*int32)(unsafe.Add(a, uint32(g8+g6))) = aT
	g9 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g9 {
		goto A
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ha
	if ha != 0 {
		goto A
	}
	Fn2323(m, cg)
	a = m.M
A:
	ch = aT
	aB = aS
	aC = bx
	goto P
eJ:
	by = aS
	goto eK
eL:
	bz = ag
	goto eM
eP:
	g3 = bx
	goto eQ
bB:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cj = *(*int32)(unsafe.Add(a, uint32(hI+4)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(cj+87))))
	if lY&32 != 0 {
		goto eS
	}
	if cj == 19614240 {
		goto eT
	}
	lZ = Fn2866(m, cj, 19614240)
	a = m.M
	if lZ == 0 {
		goto eU
	}
eT:
	l1 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, l1, 16789825)
	a = m.M
	ck = -1
aW:
	hL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hL {
		goto aX
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hM
	if hM != 0 {
		goto aX
	}
	Fn2323(m, I)
	a = m.M
aX:
	hN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hN {
		goto aY
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hO
	if hO != 0 {
		goto aY
	}
	Fn2323(m, ar)
	a = m.M
aY:
	if -1 < ck {
		goto g
	}
	goto h
eS:
	hJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hJ {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hJ + 1
eV:
	hK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hK {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = hK + 1
eW:
	l2 = Fn1946(m, hI, I, ar)
	a = m.M
	ck = l2
	goto aW
eU:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ck = -1
	goto aW
bD:
	if as == 0 {
		b = as
		goto a
	}
	l5 = Fn2076(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l5
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		goto aZ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		goto aZ
	}
	Fn2323(m, as)
	a = m.M
aZ:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aU == 0 {
		goto B
	}
	if d == 0 {
		goto B
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	hW = l6 + 12
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = ci << 2
	cl = *(*int32)(unsafe.Add(a, uint32(hX+hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hZ {
		h0 = hX
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hZ + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(hW)))
	h0 = l7
eX:
	*(*int32)(unsafe.Add(a, uint32(h0+hY))) = aU
	h1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < h1 {
		goto B
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = h2
	if h2 != 0 {
		goto B
	}
	Fn2323(m, cl)
	a = m.M
B:
	b = aU
	goto a
by:
	switch int32(0) {
	case 0:
		goto eY
	case 1:
		goto eZ
	default:
	case 3:
		goto e0
	}
	mg = 0
	mh = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, mh, 16921526)
	a = m.M
	cr = mg
a0:
	N = cr
	goto c
e0:
	mf = Fn3318(m, at, B)
	a = m.M
	N = mf
	goto c
eZ:
	me = Fn3317(m, at, B)
	a = m.M
	N = me
	goto c
eY:
	switch B {
	case 0:
		cr = 19697544
		goto a0
	case 1:
		goto e1
	default:
	}
	co = at + B
	aV = at
e2:
	h7 = 127
	if uint32(co) <= uint32(aV) {
		cq = h7
		goto a1
	}
	if aV&3 == 0 {
		goto e3
	}
	cp = aV
e4:
	mc = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	if -1 < mc {
		aV = cp + 1
		goto e2
	}
e5:
	cq = 255
a1:
	aD = Fn3297(m, B, cq)
	a = m.M
	if aD != 0 {
		goto e6
	}
	N = 0
	goto c
e1:
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	h5 = h4 & 255
	if h4 < 0 {
		goto e7
	}
	h6 = h5*24 + 19724404
e8:
	N = h6
	goto c
e7:
	h6 = h5<<5 + 19723380
	goto e8
e3:
	aW = aV
e9:
	h8 = aW + 4
	if uint32(co) < uint32(h8) {
		goto fa
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if mb&-2139062144 == 0 {
		aW = h8
		goto e9
	}
	goto e5
fa:
	if aW == co {
		cq = h7
		goto a1
	}
	cp = aW
	goto e4
e6:
	h9 = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	if h9&32 == 0 {
		goto fb
	}
	if h9&64 != 0 {
		goto fc
	}
	ia = 28
fd:
	ib = aD + ia
fe:
	if B == 0 {
		cr = aD
		goto a0
	}
	base.MemoryCopy(m, ib, at, B)
	N = aD
	goto c
fb:
	md = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	ib = md
	goto fe
fc:
	ia = 20
	goto fd
bA:
	if Z == 0 {
		goto C
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	mn = Fn1701(m, mm, Z)
	a = m.M
	if mn <= -1 {
		goto ff
	}
	ig = Z
fg:
	b = ig
	goto a
C:
	ig = 0
	goto fg
ff:
	id = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < id {
		goto C
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ie
	if ie != 0 {
		goto C
	}
	Fn2323(m, Z)
	a = m.M
	goto C
}
func Fn5236(m *base.Module, l0 int32) {
	a := m.M
	var Z, gQ, b, e, b8, gR, D, gS, gT, gU, gV, gW, gX, gY, gZ, b9 int32
	var aa, ca, g0, cb, E, cc, cd, g, c, f, ce, g1, cf, ab, g2, g3 int32
	var g4, ac, g5, cg, ad, ch, g6, F, g7, g8, ci, g9, cj, ae, ck, ha int32
	var G, hb, hc, cl, hd, cm, af, cn, he, H, hf, hg, co, hh, cp, ag int32
	var cq, hi, I, hj, hk, cr, hl, cs, ah, ct, hm, J, hn, ho, cu, hp int32
	var cv, ai, cw, hq, K, hr, hs, cx, ht, cy, aj, cz, hu, L, hv, hw int32
	var cA, hx, cB, ak, cC, hy, N, hz, hA, cD, hB, cE, al, cF, hC, O int32
	var hD, hE, cG, hF, cH, am, cI, hG, P, hH, hI, cJ, hJ, cK, an, hK int32
	var cL, v, hL, cM, cN, cO, cP, hM, cQ, ao, cR, cS, cT, cU, hN, hO int32
	var cV, hP, cW, ap, aq, cX, cY, hQ, cZ, w, hR, c0, c1, c2, c3, hS int32
	var c4, ar, c5, c6, c7, c8, hT, hU, c9, hV, da, as, at, db, dc, hW int32
	var dd, x, hX, de, df, dg, dh, hY, di, au, dj, dk, dl, dm, hZ, h0 int32
	var dn, h1, do, av, aw, dp, dq, dr, h2, ds, ax, h3, h4, dt, y, h5 int32
	var du, dv, dw, dx, h6, dy, ay, dz, dA, dB, dC, h7, h8, dD, h9, dE int32
	var az, aA, dF, dG, dH, ia, dI, aB, ib, ic, dJ, z, id, dK, dL, dM int32
	var dN, ie, dO, aC, dP, dQ, dR, dS, ig, ih, dT, ii, dU, aD, aE, dV int32
	var dW, dX, ij, dY, aF, ik, il, dZ, A, im, d0, d1, d2, d3, in, d4 int32
	var aG, d5, d6, d7, d8, io, ip, d9, iq, ea, aH, aI, eb, ec, ed, ee int32
	var ef, Q, R, ir, is, eg, o, eh, ei, ej, ek, aJ, el, it, em, iu int32
	var d, aK, iv, en, aL, iw, eo, ix, iy, aM, ep, aN, aO, eq, er, es int32
	var aP, et, iz, eu, aQ, aR, ev, iA, iB, ew, iC, ex, aS, iD, iE, p int32
	var aT, ey, ez, i, aU, iF, eA, aV, iG, iH, eB, iI, eC, aW, iJ, iK int32
	var aX, eD, eE, aY, iL, eF, aZ, eG, eH, eI, eJ, a0, iM, eK, a1, iN int32
	var iO, a2, iP, eL, a3, iQ, r, eM, h, s, a4, iR, eN, a5, eO, eP int32
	var a6, eQ, a7, a8, eR, eS, eT, a9, eU, iS, eV, ba, bb, iT, iU, eW int32
	var iV, eX, bc, iW, q, eY, eZ, j, bd, iX, e0, be, iY, iZ, e1, i0 int32
	var e2, bf, i1, i2, bg, e3, e4, bh, i3, e5, bi, e6, e7, e8, e9, bj int32
	var i4, fa, bk, i5, bl, i6, fb, bm, fc, fd, fe, ff, fg, fh, i7, fi int32
	var i8, fj, bn, i9, fk, bo, fl, fm, bp, ja, fn, bq, jb, br, fo, bs int32
	var bt, fp, fq, fr, bu, fs, jc, ft, bv, bw, bx, jd, je, by, fu, jf int32
	var bz, jg, jh, fv, ji, bA, jj, fw, bB, jk, jl, bC, fx, bD, bE, fy int32
	var fz, fA, bF, fB, jm, fC, bG, bH, jn, jo, bI, jp, fD, bJ, jq, jr int32
	var js, bK, jt, fE, bL, fF, bM, bN, ju, jv, bO, S, fG, fH, fI, fJ int32
	var bP, fK, jw, fL, jx, fM, t, bQ, jy, fN, bR, jz, bS, fO, bT, jA int32
	var jB, jC, jD, bU, bV, jE, fP, bW, fQ, fR, jF, jG, fS, u, fT, fU int32
	var fV, fW, jH, fX, fY, jI, jJ, jK, n, B, fZ, f0, f1, f2, f3, f4 int32
	var C, bX, f5, jL, f6, jM, k, T, f7, f8, bY, f9, jN, jO, jP, jQ int32
	var jR, ga, bZ, jS, gb, gc, gd, ge, b0, gf, jT, jU, jV, l, U, gg int32
	var b1, gh, jW, jX, gi, gj, gk, gl, gm, gn, gp, jY, gq, b2, jZ, j0 int32
	var gr, j1, gs, b3, j2, j3, j4, V, gt, gu, b4, gv, gw, j5, gx, gy int32
	var j6, gz, gA, W, gB, gC, gD, b5, gE, gF, gG, b6, j7, gH, X, gI int32
	var gJ, gK, Y, gL, gM, gN, b7, gO, gP, j8 int32
	var j9 int64
	_, _, _ = gZ, jF, j8
	Z = 0
	gQ = m.G0
	b = gQ - 464
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = uint16(Z)
	b8 = *(*int32)(unsafe.Add(a, uint32(e+3844)))
	gR = m.G0
	D = gR - 16
	m.G0 = D
	gS = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS+87))))
	if gT&32 != 0 {
		goto Z
	}
	gU = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, gU, 16779191)
	a = m.M
	aa = -1
u:
	m.G0 = D + 16
	if -1 < aa {
		goto h
	}
	ca = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[3]))
	cb = g0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	if E == ca {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		goto h
	}
	Fn2323(m, E)
	a = m.M
h:
	g = *(*int32)(unsafe.Add(a, uint32(e+3848)))
	if g == 0 {
		goto aa
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if f != 0 {
		ce = 0
		g1 = m.G0
		cf = 16
		ab = g1 - cf
		m.G0 = ab
		*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ce
		g2 = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn5580(m, 19721924, g2, 17035491, ce)
		a = m.M
		m.G0 = ab + cf
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c+3844)))
	g4 = Fn2031(m, g3, 16943626, 19619644)
	a = m.M
	if !(-1 < g4) {
		ac = 0
		g5 = m.G0
		cg = 16
		ad = g5 - cg
		m.G0 = ad
		*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
		Fn4472(m, 16943577, ac, ac)
		a = m.M
		m.G0 = ad + cg
	}
	ch = 16875198
	g6 = m.G0
	F = g6 - 16
	m.G0 = F
	if f == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	Fn5579(m, 17033524, F)
	a = m.M
ab:
	g7 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	g8 = Fn2031(m, g7, ch, 19619644)
	a = m.M
	m.G0 = F + 16
	if !(0 <= g8>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+448)) = 16875198
		ci = b + 448
		g9 = m.G0
		cj = 16
		ae = g9 - cj
		m.G0 = ae
		*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ci
		Fn4472(m, 16832586, ci, 0)
		a = m.M
		m.G0 = ae + cj
	}
	ck = 16783275
	ha = m.G0
	G = ha - 16
	m.G0 = G
	if f == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ck
	Fn5579(m, 17033524, G)
	a = m.M
ac:
	hb = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hc = Fn2031(m, hb, ck, 19619644)
	a = m.M
	m.G0 = G + 16
	if !(-1 < hc>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+432)) = 16783275
		cl = b + 432
		hd = m.G0
		cm = 16
		af = hd - cm
		m.G0 = af
		*(*int32)(unsafe.Add(a, uint32(af)+12)) = cl
		Fn4472(m, 16832586, cl, 0)
		a = m.M
		m.G0 = af + cm
	}
	cn = 16982989
	he = m.G0
	H = he - 16
	m.G0 = H
	if f == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	Fn5579(m, 17033524, H)
	a = m.M
ad:
	hf = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hg = Fn2031(m, hf, cn, 19619644)
	a = m.M
	m.G0 = H + 16
	if !(-1 < hg>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+416)) = 16982989
		co = b + 416
		hh = m.G0
		cp = 16
		ag = hh - cp
		m.G0 = ag
		*(*int32)(unsafe.Add(a, uint32(ag)+12)) = co
		Fn4472(m, 16832586, co, 0)
		a = m.M
		m.G0 = ag + cp
	}
	cq = 16982313
	hi = m.G0
	I = hi - 16
	m.G0 = I
	if f == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	Fn5579(m, 17033524, I)
	a = m.M
ae:
	hj = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hk = Fn2031(m, hj, cq, 19619644)
	a = m.M
	m.G0 = I + 16
	if !(-1 < hk>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = 16982313
		cr = b + 400
		hl = m.G0
		cs = 16
		ah = hl - cs
		m.G0 = ah
		*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cr
		Fn4472(m, 16832586, cr, 0)
		a = m.M
		m.G0 = ah + cs
	}
	ct = 16935506
	hm = m.G0
	J = hm - 16
	m.G0 = J
	if f == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ct
	Fn5579(m, 17033524, J)
	a = m.M
af:
	hn = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	ho = Fn2031(m, hn, ct, 19619644)
	a = m.M
	m.G0 = J + 16
	if !(-1 < ho>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = 16935506
		cu = b + 384
		hp = m.G0
		cv = 16
		ai = hp - cv
		m.G0 = ai
		*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cu
		Fn4472(m, 16832586, cu, 0)
		a = m.M
		m.G0 = ai + cv
	}
	cw = 16893309
	hq = m.G0
	K = hq - 16
	m.G0 = K
	if f == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cw
	Fn5579(m, 17033524, K)
	a = m.M
ag:
	hr = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hs = Fn2031(m, hr, cw, 19619644)
	a = m.M
	m.G0 = K + 16
	if !(-1 < hs>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = 16893309
		cx = b + 368
		ht = m.G0
		cy = 16
		aj = ht - cy
		m.G0 = aj
		*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cx
		Fn4472(m, 16832586, cx, 0)
		a = m.M
		m.G0 = aj + cy
	}
	cz = 16887458
	hu = m.G0
	L = hu - 16
	m.G0 = L
	if f == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cz
	Fn5579(m, 17033524, L)
	a = m.M
ah:
	hv = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hw = Fn2031(m, hv, cz, 19619644)
	a = m.M
	m.G0 = L + 16
	if !(-1 < hw>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+352)) = 16887458
		cA = b + 352
		hx = m.G0
		cB = 16
		ak = hx - cB
		m.G0 = ak
		*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cA
		Fn4472(m, 16832586, cA, 0)
		a = m.M
		m.G0 = ak + cB
	}
	cC = 16872980
	hy = m.G0
	N = hy - 16
	m.G0 = N
	if f == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cC
	Fn5579(m, 17033524, N)
	a = m.M
ai:
	hz = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hA = Fn2031(m, hz, cC, 19619644)
	a = m.M
	m.G0 = N + 16
	if !(-1 < hA>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = 16872980
		cD = b + 336
		hB = m.G0
		cE = 16
		al = hB - cE
		m.G0 = al
		*(*int32)(unsafe.Add(a, uint32(al)+12)) = cD
		Fn4472(m, 16832586, cD, 0)
		a = m.M
		m.G0 = al + cE
	}
	cF = 16942494
	hC = m.G0
	O = hC - 16
	m.G0 = O
	if f == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	Fn5579(m, 17033524, O)
	a = m.M
aj:
	hD = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hE = Fn2031(m, hD, cF, 19619644)
	a = m.M
	m.G0 = O + 16
	if !(-1 < hE>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = 16942494
		cG = b + 320
		hF = m.G0
		cH = 16
		am = hF - cH
		m.G0 = am
		*(*int32)(unsafe.Add(a, uint32(am)+12)) = cG
		Fn4472(m, 16832586, cG, 0)
		a = m.M
		m.G0 = am + cH
	}
	cI = 16874983
	hG = m.G0
	P = hG - 16
	m.G0 = P
	if f == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	Fn5579(m, 17033524, P)
	a = m.M
ak:
	hH = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hI = Fn2031(m, hH, cI, 19619644)
	a = m.M
	m.G0 = P + 16
	if !(-1 < hI>>31) {
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = 16874983
		cJ = b + 304
		hJ = m.G0
		cK = 16
		an = hJ - cK
		m.G0 = an
		*(*int32)(unsafe.Add(a, uint32(an)+12)) = cJ
		Fn4472(m, 16832586, cJ, 0)
		a = m.M
		m.G0 = an + cK
	}
	if f != 0 {
		goto al
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	cL = b + 460
	v = Fn3310(m, 16942071)
	a = m.M
	if v != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cO = -1
an:
	if !(-1 < cO) {
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = 16864070
		cP = b + 144
		hM = m.G0
		cQ = 16
		ao = hM - cQ
		m.G0 = ao
		*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cP
		Fn4472(m, 16832545, cP, 0)
		a = m.M
		m.G0 = ao + cQ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if cR != 0 {
		cU = cR
		goto ao
	}
	cS = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < cS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = cS + 1
ap:
	cT = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cT
	cU = cT
ao:
	hN = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hO = Fn2031(m, hN, 16864070, cU)
	a = m.M
	if !(-1 < hO) {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 16864070
		cV = b + 128
		hP = m.G0
		cW = 16
		ap = hP - cW
		m.G0 = ap
		*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cV
		Fn4472(m, 16832545, cV, 0)
		a = m.M
		m.G0 = ap + cW
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto v
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto v
	}
	Fn2323(m, aq)
	a = m.M
v:
	hQ = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	cZ = b + 460
	w = Fn3310(m, 16940393)
	a = m.M
	if w != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c2 = -1
ar:
	if !(-1 < c2) {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16784458
		c3 = b + 112
		hS = m.G0
		c4 = 16
		ar = hS - c4
		m.G0 = ar
		*(*int32)(unsafe.Add(a, uint32(ar)+12)) = c3
		Fn4472(m, 16832545, c3, 0)
		a = m.M
		m.G0 = ar + c4
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if c5 != 0 {
		c8 = c5
		goto as
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < c6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = c6 + 1
at:
	c7 = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c7
	c8 = c7
as:
	hT = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	hU = Fn2031(m, hT, 16784458, c8)
	a = m.M
	if !(-1 < hU) {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16784458
		c9 = b + 96
		hV = m.G0
		da = 16
		as = hV - da
		m.G0 = as
		*(*int32)(unsafe.Add(a, uint32(as)+12)) = c9
		Fn4472(m, 16832545, c9, 0)
		a = m.M
		m.G0 = as + da
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+460))
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < db {
		goto w
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dc
	if dc != 0 {
		goto w
	}
	Fn2323(m, at)
	a = m.M
w:
	hW = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	dd = b + 460
	x = Fn3310(m, 16941702)
	a = m.M
	if x != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	dg = -1
av:
	if !(-1 < dg) {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16835541
		dh = b + 80
		hY = m.G0
		di = 16
		au = hY - di
		m.G0 = au
		*(*int32)(unsafe.Add(a, uint32(au)+12)) = dh
		Fn4472(m, 16832545, dh, 0)
		a = m.M
		m.G0 = au + di
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if dj != 0 {
		dm = dj
		goto aw
	}
	dk = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < dk {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = dk + 1
ax:
	dl = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dl
	dm = dl
aw:
	hZ = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	h0 = Fn2031(m, hZ, 16835541, dm)
	a = m.M
	if !(-1 < h0) {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16835541
		dn = b + 64
		h1 = m.G0
		do = 16
		av = h1 - do
		m.G0 = av
		*(*int32)(unsafe.Add(a, uint32(av)+12)) = dn
		Fn4472(m, 16832545, dn, 0)
		a = m.M
		m.G0 = av + do
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+460))
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto i
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq == 0 {
		ed = aw
		goto x
	}
i:
	ee = 0
	ef = 0
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	if R == ef {
		goto ay
	}
	ir = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26]))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27]))) = is + -1
	Fn2386(m, R)
	a = m.M
	o = R
az:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+3836)))
	ej = ei + 4
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aJ = o + -8
	*(*int32)(unsafe.Add(a, uint32(ek))) = aJ
	el = o + -4
	it = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ek | it&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ee
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ee
	em = eh + 3824
	iu = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = iu + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ei
	*(*int32)(unsafe.Add(a, uint32(ej))) = aJ
	d = o
aA:
	if d == 0 {
		aK = 0
		iv = m.G0
		en = 16
		aL = iv - en
		m.G0 = aL
		*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aK
		Fn4472(m, 16820463, aK, aK)
		a = m.M
		m.G0 = aL + en
	}
	iw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if iw != 19611248 {
		goto aB
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eo
	ix = Fn1938(m, g, b+460, b+456, b+452, eo)
	a = m.M
	if ix == 0 {
		goto b
	}
	if d == 0 {
		goto aC
	}
aD:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+452))
	aM = *(*int32)(unsafe.Add(a, uint32(iy+4)))
	if aM == 19619052 {
		goto aE
	}
	ep = 19619052
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	if aN != 0 {
		goto aF
	}
	aO = aM
aG:
	if aO != ep {
		goto aH
	}
	aR = 1
y:
	if aR == 0 {
		goto aI
	}
aE:
	if f == 0 {
		goto aJ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+456))
	iA = *(*int32)(unsafe.Add(a, uint32(ev+4)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA+87))))
	if iB&16 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = ev
		ew = b + 32
		iC = m.G0
		ex = 16
		aS = iC - ex
		m.G0 = aS
		*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ew
		iD = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn5620(m, 19721924, iD, 17035660, ew)
		a = m.M
		m.G0 = aS + ex
	}
aJ:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+452))
	p = Fn3633(m, 19649256, iE, 0)
	a = m.M
	if p == 0 {
		goto aK
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+456))
	ey = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ey {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ey + 1
aL:
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ez {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ez + 1
aM:
	i = Fn2800(m, aT, p)
	a = m.M
	if i != 0 {
		goto aN
	}
	aU = 0
	iF = m.G0
	eA = 16
	aV = iF - eA
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aU
	Fn4472(m, 16820463, aU, aU)
	a = m.M
	m.G0 = aV + eA
e:
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eI {
		goto l
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eJ
	if eJ != 0 {
		goto l
	}
	Fn2323(m, p)
	a = m.M
l:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+456))
	iO = Fn512(m, g, iN, 19619644)
	a = m.M
	if !(-1 < iO) {
		a2 = 0
		iP = m.G0
		eL = 16
		a3 = iP - eL
		m.G0 = a3
		*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a2
		Fn4472(m, 16820463, a2, a2)
		a = m.M
		m.G0 = a3 + eL
	}
aI:
	iQ = Fn1938(m, g, b+460, b+456, b+452, 0)
	a = m.M
	if iQ != 0 {
		goto aD
	}
b:
	jr = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if jr != 19611248 {
		goto aO
	}
	Fn1976(m, g)
	a = m.M
z:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bM = fF + 3844
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		goto aP
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju+87))))
	if jv&32 != 0 {
		goto aQ
	}
aP:
	Fn4503(m, 16937485, 4552)
	a = m.M
	t = 0
aR:
	if t == 0 {
		bQ = 0
		jy = m.G0
		fN = 16
		bR = jy - fN
		m.G0 = bR
		*(*int32)(unsafe.Add(a, uint32(bR)+12)) = bQ
		Fn4472(m, 16811166, bQ, bQ)
		a = m.M
		m.G0 = bR + fN
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bM)))
	Fn1976(m, jz)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(bM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[41])))
	if bS == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	if fO == 0 {
		goto aS
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bT+84)))
	if jA&536870912 != 0 {
		goto aT
	}
aS:
	if bT == 19614240 {
		goto aU
	}
	jB = Fn2866(m, bT, 19614240)
	a = m.M
	if jB == 0 {
		goto A
	}
aU:
	jC = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, jC, 16789825)
	a = m.M
	bU = -1
B:
	if bU != 0 {
		bV = 0
		jE = m.G0
		fP = 16
		bW = jE - fP
		m.G0 = bW
		*(*int32)(unsafe.Add(a, uint32(bW)+12)) = bV
		Fn4472(m, 16811166, bV, bV)
		a = m.M
		m.G0 = bW + fP
	}
	if t == 0 {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fQ {
		goto m
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fR
	if fR != 0 {
		goto m
	}
	Fn2323(m, t)
	a = m.M
m:
	jF = Fn4575(m, l0, 2, 1)
	a = m.M
	jG = m.G0
	fS = 32
	u = jG - fS
	m.G0 = u
	fT = *(*int32)(unsafe.Add(a, uint32(e+3736)))
	if fT&fS != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e+3816)))
	if fU == 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(fU+8)))
	if fV < 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = fV
	fW = 0
	jH = *(*int32)(unsafe.Add(a, _consts[42]))
	fX = 16936688
	if fT&4 != 0 {
		goto aV
	}
	fY = 16867599
aW:
	jI = Fn3711(m, jH, fX, fW, fX, fW, fY, u+16)
	a = m.M
	if jI == 0 {
		goto aX
	}
	Fn4471(m, 16852281, 0)
	a = m.M
aX:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+3736))))
	if jJ&4 == 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(a, uint32(e+3816)))
	n = Fn2334(m, jK)
	a = m.M
	if n != 0 {
		goto aY
	}
	Fn4471(m, 16907269, 0)
	a = m.M
a:
	m.G0 = u + 32
	if d == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C+-1 < 0 {
		goto C
	}
	if f == 0 {
		goto aZ
	}
	bX = C<<2 + -4
	f5 = C
a0:
	jL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	f6 = *(*int32)(unsafe.Add(a, uint32(jL+bX)))
	jM = *(*int32)(unsafe.Add(a, uint32(f6+20)))
	k = *(*int32)(unsafe.Add(a, uint32(jM+8)))
	if k == 19619644 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T < 1 {
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+16)))
	if 1073741823 < uint32(T) {
		bY = T
		goto a1
	}
	f8 = T + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	bY = f8
a1:
	f9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	jN = *(*int32)(unsafe.Add(a, uint32(e+3844)))
	if f9 == jN {
		goto a2
	}
	jO = *(*int32)(unsafe.Add(a, uint32(e+3840)))
	if f9 != jO {
		goto a3
	}
a2:
	if 1073741823 < uint32(bY) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bY + -1
c:
	ge = f5 + -1
	if 0 < ge {
		bX = bX + -4
		f5 = ge
		goto a0
	}
C:
	gm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gm {
		goto n
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gn
	if gn != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	if f == 0 {
		goto a4
	}
	gp = 0
	jY = m.G0
	gq = 16
	b2 = jY - gq
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = gp
	jZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5620(m, 19721924, jZ, 17033120, gp)
	a = m.M
	m.G0 = b2 + gq
	j0 = *(*int32)(unsafe.Add(a, uint32(e+3840)))
	Fn2289(m, j0)
	a = m.M
	gr = 0
	j1 = m.G0
	gs = 16
	b3 = j1 - gs
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = gr
	j2 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5620(m, 19721924, j2, 17033208, gr)
	a = m.M
	m.G0 = b3 + gs
a5:
	j4 = *(*int32)(unsafe.Add(a, uint32(e+3844)))
	Fn2289(m, j4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e+3852)))
	if V == 0 {
		goto D
	}
	gt = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if gt < 1 {
		gF = V
		gG = gt
		goto a6
	}
	gu = 0
	b4 = gu
	gv = V
	gw = gu
a7:
	j5 = *(*int32)(unsafe.Add(a, uint32(gv+12)))
	gx = *(*int32)(unsafe.Add(a, uint32(j5+b4)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+4)))
	if gy == 19619052 {
		goto a8
	}
	j6 = Fn2866(m, gy, 19619052)
	a = m.M
	if j6 == 0 {
		goto f
	}
a8:
	gz = Fn2285(m, gx)
	a = m.M
	if gz == 0 {
		goto f
	}
	gA = gz + 16
	W = *(*int32)(unsafe.Add(a, uint32(gA)))
	if W == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gB {
		goto f
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gC
	if gC != 0 {
		goto f
	}
	Fn2323(m, W)
	a = m.M
f:
	gD = gw + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(e+3852)))
	gE = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	if gD < gE {
		b4 = b4 + 4
		gv = b5
		gw = gD
		goto a7
	}
	gF = b5
	gG = gE
a6:
	b6 = 0
	j7 = Fn1707(m, gF, b6, gG, b6)
	a = m.M
	if j7 == b6 {
		goto D
	}
	Fn4471(m, 16785000, 0)
	a = m.M
D:
	gH = e + 3888
	X = *(*int32)(unsafe.Add(a, uint32(gH)))
	if X == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto o
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gJ
	if gJ != 0 {
		goto o
	}
	Fn2323(m, X)
	a = m.M
o:
	gK = e + 3892
	Y = *(*int32)(unsafe.Add(a, uint32(gK)))
	if Y == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gL {
		goto p
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gM
	if gM != 0 {
		goto p
	}
	Fn2323(m, Y)
	a = m.M
p:
	gN = e + 3848
	b7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gO {
		goto E
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gP
	if gP != 0 {
		goto E
	}
	Fn2323(m, b7)
	a = m.M
E:
	j8 = Fn4575(m, l0, 2, 1)
	a = m.M
aa:
	m.G0 = b + 464
	return
Z:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[7]))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[43])))
	if gX == 0 {
		*(*int32)(unsafe.Add(a, uint32(D))) = Z
		gY = *(*int32)(unsafe.Add(a, _consts[5]))
		gZ = Fn4454(m, gY, 16935095, D)
		a = m.M
		aa = -1
		goto u
	}
	b9 = b8 + 16
	j9 = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(b9))) = j9 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(Z))
	aa = gV
	goto u
x:
	Fn2323(m, ed)
	a = m.M
	goto i
al:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 16864070
	dr = b + 288
	h2 = m.G0
	ds = 16
	ax = h2 - ds
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = dr
	h3 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5580(m, 19721924, h3, 17033540, dr)
	a = m.M
	m.G0 = ax + ds
	h4 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	dt = b + 460
	y = Fn3310(m, 16942071)
	a = m.M
	if y != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	dw = -1
ba:
	if !(0 <= dw) {
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = 16864070
		dx = b + 272
		h6 = m.G0
		dy = 16
		ay = h6 - dy
		m.G0 = ay
		*(*int32)(unsafe.Add(a, uint32(ay)+12)) = dx
		Fn4472(m, 16832545, dx, 0)
		a = m.M
		m.G0 = ay + dy
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if dz != 0 {
		dC = dz
		goto bb
	}
	dA = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < dA {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = dA + 1
bc:
	dB = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dB
	dC = dB
bb:
	h7 = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	h8 = Fn2031(m, h7, 16864070, dC)
	a = m.M
	if !(-1 < h8) {
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = 16864070
		dD = b + 256
		h9 = m.G0
		dE = 16
		az = h9 - dE
		m.G0 = az
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = dD
		Fn4472(m, 16832545, dD, 0)
		a = m.M
		m.G0 = az + dE
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+460))
	dF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dF {
		goto F
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG
	if dG != 0 {
		goto F
	}
	Fn2323(m, aA)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 16784458
	dH = b + 240
	ia = m.G0
	dI = 16
	aB = ia - dI
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dH
	ib = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5580(m, 19721924, ib, 17033540, dH)
	a = m.M
	m.G0 = aB + dI
	ic = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	dJ = b + 460
	z = Fn3310(m, 16940393)
	a = m.M
	if z != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dM = -1
be:
	if !(-1 < dM) {
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = 16784458
		dN = b + 224
		ie = m.G0
		dO = 16
		aC = ie - dO
		m.G0 = aC
		*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dN
		Fn4472(m, 16832545, dN, 0)
		a = m.M
		m.G0 = aC + dO
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if dP != 0 {
		dS = dP
		goto bf
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < dQ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = dQ + 1
bg:
	dR = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dR
	dS = dR
bf:
	ig = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	ih = Fn2031(m, ig, 16784458, dS)
	a = m.M
	if !(-1 < ih) {
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = 16784458
		dT = b + 208
		ii = m.G0
		dU = 16
		aD = ii - dU
		m.G0 = aD
		*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dT
		Fn4472(m, 16832545, dT, 0)
		a = m.M
		m.G0 = aD + dU
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+460))
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto G
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dW
	if dW != 0 {
		goto G
	}
	Fn2323(m, aE)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 16835541
	dX = b + 192
	ij = m.G0
	dY = 16
	aF = ij - dY
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dX
	ik = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5580(m, 19721924, ik, 17033540, dX)
	a = m.M
	m.G0 = aF + dY
	il = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	dZ = b + 460
	A = Fn3310(m, 16941702)
	a = m.M
	if A != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d2 = -1
bi:
	if !(-1 < d2) {
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = 16835541
		d3 = b + 176
		in = m.G0
		d4 = 16
		aG = in - d4
		m.G0 = aG
		*(*int32)(unsafe.Add(a, uint32(aG)+12)) = d3
		Fn4472(m, 16832545, d3, 0)
		a = m.M
		m.G0 = aG + d4
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if d5 != 0 {
		d8 = d5
		goto bj
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < d6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = d6 + 1
bk:
	d7 = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = d7
	d8 = d7
bj:
	io = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	ip = Fn2031(m, io, 16835541, d8)
	a = m.M
	if !(-1 < ip) {
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = 16835541
		d9 = b + 160
		iq = m.G0
		ea = 16
		aH = iq - ea
		m.G0 = aH
		*(*int32)(unsafe.Add(a, uint32(aH)+12)) = d9
		Fn4472(m, 16832545, d9, 0)
		a = m.M
		m.G0 = aH + ea
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eb {
		goto i
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec
	if ec != 0 {
		goto i
	}
	ed = aI
	goto x
am:
	hL = Fn1954(m, hK, v, cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto H
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto H
	}
	Fn2323(m, v)
	a = m.M
H:
	cO = hL
	goto an
aq:
	hR = Fn1954(m, hQ, w, cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto I
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto I
	}
	Fn2323(m, w)
	a = m.M
I:
	c2 = hR
	goto ar
au:
	hX = Fn1954(m, hW, x, dd)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = df
	if df != 0 {
		goto J
	}
	Fn2323(m, x)
	a = m.M
J:
	dg = hX
	goto av
a9:
	h5 = Fn1954(m, h4, y, dt)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < du {
		goto K
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dv
	if dv != 0 {
		goto K
	}
	Fn2323(m, y)
	a = m.M
K:
	dw = h5
	goto ba
bd:
	id = Fn1954(m, ic, z, dJ)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto L
	}
	Fn2323(m, z)
	a = m.M
L:
	dM = id
	goto be
bh:
	im = Fn1954(m, il, A, dZ)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	if d1 != 0 {
		goto M
	}
	Fn2323(m, A)
	a = m.M
M:
	d2 = im
	goto bi
bl:
	d = ef
	goto aA
ay:
	eg = Fn4588(m, 19608672)
	a = m.M
	if eg == 0 {
		goto bl
	}
	o = eg
	goto az
aC:
	if f == 0 {
		goto N
	}
bm:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+452))
	br = *(*int32)(unsafe.Add(a, uint32(jb+4)))
	if br == 19619052 {
		goto bn
	}
	fo = 19619052
	bs = *(*int32)(unsafe.Add(a, uint32(br+172)))
	if bs != 0 {
		goto bo
	}
	bt = br
bp:
	if bt != fo {
		goto bq
	}
	bw = 1
O:
	if bw == 0 {
		goto br
	}
bn:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+456))
	jd = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+87))))
	if je&16 == 0 {
		fv = bx
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	by = 16
	fu = b + by
	jf = m.G0
	bz = jf - by
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = fu
	jg = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5620(m, 19721924, jg, 17035660, fu)
	a = m.M
	m.G0 = bz + by
	jh = *(*int32)(unsafe.Add(a, uint32(b)+456))
	fv = jh
bs:
	ji = Fn512(m, g, fv, 19619644)
	a = m.M
	if !(-1 < ji) {
		bA = 0
		jj = m.G0
		fw = 16
		bB = jj - fw
		m.G0 = bB
		*(*int32)(unsafe.Add(a, uint32(bB)+12)) = bA
		Fn4472(m, 16820463, bA, bA)
		a = m.M
		m.G0 = bB + fw
	}
br:
	jk = Fn1938(m, g, b+460, b+456, b+452, 0)
	a = m.M
	if jk != 0 {
		goto bm
	}
	goto b
aB:
	r = Fn591(m, g)
	a = m.M
	if r == 0 {
		goto bt
	}
	eM = Fn592(m, r)
	a = m.M
	if eM == 0 {
		goto bu
	}
	h = eM
bv:
	s = Fn506(m, g, h)
	a = m.M
	if s != 0 {
		goto bw
	}
	a4 = 0
	iR = m.G0
	eN = 16
	a5 = iR - eN
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a4
	Fn4472(m, 16820463, a4, a4)
	a = m.M
	m.G0 = a5 + eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eO {
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eP
	if eP == 0 {
		goto P
	}
j:
	fg = Fn592(m, r)
	a = m.M
	if fg != 0 {
		h = fg
		goto bv
	}
bu:
	fh = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[3]))
	fi = *(*int32)(unsafe.Add(a, uint32(i7+88)))
	if fi == fh {
		fj = fh
		goto bx
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(fi+4)))
	fj = i8
bx:
	if fj != 0 {
		bn = 0
		i9 = m.G0
		fk = 16
		bo = i9 - fk
		m.G0 = bo
		*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bn
		Fn4472(m, 16820463, bn, bn)
		a = m.M
		m.G0 = bo + fk
	}
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto b
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fm
	if fm != 0 {
		goto b
	}
	Fn2323(m, r)
	a = m.M
	goto b
q:
	aR = aQ
	goto y
aF:
	er = 0
	es = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if es < 1 {
		aQ = er
		goto q
	}
	aP = aN + 16
	et = es
by:
	iz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if iz == ep {
		goto bz
	}
	eu = et + -1
	if eu == 0 {
		aQ = er
		goto q
	}
	aP = aP + 4
	et = eu
	goto by
bA:
	aQ = 0
	goto q
aH:
	eq = *(*int32)(unsafe.Add(a, uint32(aO+128)))
	if eq != 0 {
		aO = eq
		goto aG
	}
	goto bA
bz:
	aR = 1
	goto y
aK:
	a0 = 0
	iM = m.G0
	eK = 16
	a1 = iM - eK
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a0
	Fn4472(m, 16820463, a0, a0)
	a = m.M
	m.G0 = a1 + eK
	goto l
aN:
	if i == 0 {
		goto Q
	}
	iG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG+84)))
	if iH&33554432 == 0 {
		goto Q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eB + 1
bB:
	iI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	eC = d + 8
	aW = *(*int32)(unsafe.Add(a, uint32(eC)))
	if iI <= aW {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = aW + 1
	iJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(iJ+aW<<2))) = i
	aX = 0
R:
	if aX < 0 {
		goto bD
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eD {
		goto e
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eE
	if eE != 0 {
		goto e
	}
bE:
	Fn2323(m, i)
	a = m.M
	goto e
bD:
	aY = 0
	iL = m.G0
	eF = 16
	aZ = iL - eF
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aY
	Fn4472(m, 16820463, aY, aY)
	a = m.M
	m.G0 = aZ + eF
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eG {
		goto e
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eH
	if eH != 0 {
		goto e
	}
	goto bE
Q:
	Fn4503(m, 16937432, 569)
	a = m.M
	aX = -1
	goto R
bC:
	iK = Fn1700(m, d, i)
	a = m.M
	aX = iK
	goto R
bt:
	bp = 0
	ja = m.G0
	fn = 16
	bq = ja - fn
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bp
	Fn4472(m, 16820463, bp, bp)
	a = m.M
	m.G0 = bq + fn
	goto b
P:
	Fn2323(m, h)
	a = m.M
	goto j
bw:
	a6 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if a6 == 19619052 {
		goto bF
	}
	eQ = 19619052
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a7 != 0 {
		goto bG
	}
	a8 = a6
bH:
	if a8 != eQ {
		goto bI
	}
	bb = 1
S:
	if bb == 0 {
		goto bJ
	}
bF:
	if f == 0 {
		goto bK
	}
	iT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT+87))))
	if iU&16 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
		eW = b + 48
		iV = m.G0
		eX = 16
		bc = iV - eX
		m.G0 = bc
		*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eW
		iW = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn5620(m, 19721924, iW, 17035660, eW)
		a = m.M
		m.G0 = bc + eX
	}
bK:
	if d == 0 {
		goto k
	}
	q = Fn3633(m, 19649256, s, 0)
	a = m.M
	if q == 0 {
		goto bL
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eY + 1
bM:
	eZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eZ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ + 1
bN:
	j = Fn2800(m, h, q)
	a = m.M
	if j != 0 {
		goto bO
	}
	bd = 0
	iX = m.G0
	e0 = 16
	be = iX - e0
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = bd
	Fn4472(m, 16820463, bd, bd)
	a = m.M
	m.G0 = be + e0
g:
	e8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e8 {
		goto k
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e9
	if e9 != 0 {
		goto k
	}
	Fn2323(m, q)
	a = m.M
k:
	i5 = Fn512(m, g, h, 19619644)
	a = m.M
	if !(-1 < i5) {
		bl = 0
		i6 = m.G0
		fb = 16
		bm = i6 - fb
		m.G0 = bm
		*(*int32)(unsafe.Add(a, uint32(bm)+12)) = bl
		Fn4472(m, 16820463, bl, bl)
		a = m.M
		m.G0 = bm + fb
	}
bJ:
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		goto T
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		goto T
	}
	Fn2323(m, s)
	a = m.M
T:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto j
	}
	goto P
r:
	bb = ba
	goto S
bG:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if eT < 1 {
		ba = eS
		goto r
	}
	a9 = a7 + 16
	eU = eT
bP:
	iS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if iS == eQ {
		goto bQ
	}
	eV = eU + -1
	if eV == 0 {
		ba = eS
		goto r
	}
	a9 = a9 + 4
	eU = eV
	goto bP
bR:
	ba = 0
	goto r
bI:
	eR = *(*int32)(unsafe.Add(a, uint32(a8+128)))
	if eR != 0 {
		a8 = eR
		goto bH
	}
	goto bR
bQ:
	bb = 1
	goto S
bL:
	bj = 0
	i4 = m.G0
	fa = 16
	bk = i4 - fa
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	Fn4472(m, 16820463, bj, bj)
	a = m.M
	m.G0 = bk + fa
	goto k
bO:
	if j == 0 {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY+84)))
	if iZ&33554432 == 0 {
		goto U
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e1 + 1
bS:
	i0 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	e2 = d + 8
	bf = *(*int32)(unsafe.Add(a, uint32(e2)))
	if i0 <= bf {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = bf + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(i1+bf<<2))) = j
	bg = 0
V:
	if bg < 0 {
		goto bU
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e3 {
		goto g
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e4
	if e4 != 0 {
		goto g
	}
bV:
	Fn2323(m, j)
	a = m.M
	goto g
bU:
	bh = 0
	i3 = m.G0
	e5 = 16
	bi = i3 - e5
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bh
	Fn4472(m, 16820463, bh, bh)
	a = m.M
	m.G0 = bi + e5
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		goto g
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		goto g
	}
	goto bV
U:
	Fn4503(m, 16937432, 569)
	a = m.M
	bg = -1
	goto V
bT:
	i2 = Fn1700(m, d, j)
	a = m.M
	bg = i2
	goto V
N:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+452))
	bC = *(*int32)(unsafe.Add(a, uint32(jl+4)))
	if bC == 19619052 {
		goto bW
	}
	fx = 19619052
	bD = *(*int32)(unsafe.Add(a, uint32(bC+172)))
	if bD != 0 {
		goto bX
	}
	bE = bC
bY:
	if bE != fx {
		goto bZ
	}
	bH = 1
W:
	if bH == 0 {
		goto b0
	}
bW:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+456))
	jo = Fn512(m, g, jn, 19619644)
	a = m.M
	if !(-1 < jo) {
		bI = 0
		jp = m.G0
		fD = 16
		bJ = jp - fD
		m.G0 = bJ
		*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bI
		Fn4472(m, 16820463, bI, bI)
		a = m.M
		m.G0 = bJ + fD
	}
b0:
	jq = Fn1938(m, g, b+460, b+456, b+452, 0)
	a = m.M
	if jq != 0 {
		goto N
	}
	goto b
s:
	bw = bv
	goto O
bo:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	if fr < 1 {
		bv = fq
		goto s
	}
	bu = bs + 16
	fs = fr
b1:
	jc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if jc == fo {
		goto b2
	}
	ft = fs + -1
	if ft == 0 {
		bv = fq
		goto s
	}
	bu = bu + 4
	fs = ft
	goto b1
b3:
	bv = 0
	goto s
bq:
	fp = *(*int32)(unsafe.Add(a, uint32(bt+128)))
	if fp != 0 {
		bt = fp
		goto bp
	}
	goto b3
b2:
	bw = 1
	goto O
t:
	bH = bG
	goto W
bX:
	fz = 0
	fA = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	if fA < 1 {
		bG = fz
		goto t
	}
	bF = bD + 16
	fB = fA
b4:
	jm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if jm == fx {
		goto b5
	}
	fC = fB + -1
	if fC == 0 {
		bG = fz
		goto t
	}
	bF = bF + 4
	fB = fC
	goto b4
b6:
	bG = 0
	goto t
bZ:
	fy = *(*int32)(unsafe.Add(a, uint32(bE+128)))
	if fy != 0 {
		bE = fy
		goto bY
	}
	goto b6
b5:
	bH = 1
	goto W
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = g
	js = Fn920(m, 19708308, b+460, -2147483647, 0)
	a = m.M
	if js != 0 {
		goto z
	}
	bK = 0
	jt = m.G0
	fE = 16
	bL = jt - fE
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bK
	Fn4472(m, 16820340, bK, bK)
	a = m.M
	m.G0 = bL + fE
	goto z
aQ:
	bO = 0
	S = Fn2003(m, bN, bO)
	a = m.M
	if S == bO {
		fM = bO
		goto b7
	}
	fG = *(*int32)(unsafe.Add(a, _consts[7]))
	fH = *(*int32)(unsafe.Add(a, uint32(fG+3836)))
	fI = fH + 4
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	bP = S + -8
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bP
	fK = S + -4
	jw = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fJ | jw&3
	fL = fG + 3824
	jx = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = jx + 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fH
	*(*int32)(unsafe.Add(a, uint32(fI))) = bP
	fM = S
b7:
	t = fM
	goto aR
aT:
	jD = Fn1983(m, bS, fO, 1, 0)
	a = m.M
	bU = jD
	goto B
A:
	Fn4503(m, 16937485, 4369)
	a = m.M
	bU = -1
	goto B
aV:
	fY = 16852108
	goto aW
aY:
	B = Fn3355(m, n)
	a = m.M
	if B != 0 {
		goto b8
	}
	Fn4471(m, 16907269, 0)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fZ {
		goto a
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f0
	if f0 != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
	goto a
b8:
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 16
	Fn5579(m, 17033852, u)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f1 {
		goto X
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f2
	if f2 != 0 {
		goto X
	}
	Fn2323(m, n)
	a = m.M
X:
	f3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f3 {
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f4
	if f4 != 0 {
		goto a
	}
	Fn2323(m, B)
	a = m.M
	goto a
aZ:
	b0 = C<<2 + -4
	gf = C
b9:
	jT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT+b0)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU+20)))
	l = *(*int32)(unsafe.Add(a, uint32(jV+8)))
	if l == 19619644 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U < 1 {
		goto d
	}
	if 1073741823 < uint32(U) {
		b1 = U
		goto ca
	}
	gg = U + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gg
	b1 = gg
ca:
	gh = *(*int32)(unsafe.Add(a, uint32(l+8)))
	jW = *(*int32)(unsafe.Add(a, uint32(e+3844)))
	if gh == jW {
		goto Y
	}
	jX = *(*int32)(unsafe.Add(a, uint32(e+3840)))
	if gh == jX {
		goto Y
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if gi == 0 {
		goto cb
	}
	Fn2289(m, gi)
	a = m.M
cb:
	gj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gj {
		goto d
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gk
	if gk != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	gl = gf + -1
	if 0 < gl {
		b0 = b0 + -4
		gf = gl
		goto b9
	}
	goto C
a3:
	jP = *(*int32)(unsafe.Add(a, uint32(f7+4)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP+87))))
	if jQ&16 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = f7
		jR = m.G0
		ga = 16
		bZ = jR - ga
		m.G0 = bZ
		*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = b
		jS = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn5620(m, 19721924, jS, 17035686, b)
		a = m.M
		m.G0 = bZ + ga
	}
	gb = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if gb == 0 {
		goto cc
	}
	Fn2289(m, gb)
	a = m.M
cc:
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		goto c
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
	goto c
Y:
	if 1073741823 < uint32(b1) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b1 + -1
	goto d
a4:
	j3 = *(*int32)(unsafe.Add(a, uint32(e+3840)))
	Fn2289(m, j3)
	a = m.M
	goto a5
}
func Fn5530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a1, lK, d, J, eb, ec, ed, ee, cc, ef, lL, eg, lM, o, lN, bv int32
	var bw, lO, lP, eh, Y, ei, ej, ek, el, em, cd, en, lQ, eo, lR, e int32
	var a2, bx, K, ep, eq, er, es, ce, et, lS, eu, lT, p, by, L, ev int32
	var ew, ex, ey, cf, ez, lU, eA, lV, q, bz, N, eB, eC, eD, eE, cg int32
	var eF, lW, eG, lX, b, eH, bA, O, eI, eJ, eK, eL, ch, eM, lY, eN int32
	var lZ, r, l6, eO, bB, eP, eQ, bC, eR, eS, eT, l7, l8, l9, ma, bD int32
	var a3, mb, mc, eU, md, eV, me, eW, eX, mf, mg, mh, eY, eZ, mi, e0 int32
	var e1, ci, e2, mj, a4, mk, ml, e3, e4, mm, mn, mo, mp, mq, mr, ms int32
	var e5, mt, mu, mv, mw, mx, e6, c, my, mz, mA, e7, e8, mB, e9, fa int32
	var cj, fb, mC, a5, mD, mE, fc, fd, mF, mG, mH, mI, mJ, mK, mL, fe int32
	var mM, mN, mO, mP, mQ, am, ck, mR, mS, mT, ff, fg, mU, cl, fh, fi int32
	var fj, fk, mV, mW, fl, mX, mY, mZ, m0, m1, fm, fn, fo, fp, cm, fq int32
	var m2, fr, m3, m4, cn, fs, m5, m6, ft, fu, m7, m8, fv, fw, m9, fx int32
	var fy, co, fz, na, a6, nb, nc, fA, fB, nd, ne, nf, ng, nh, ni, nj int32
	var fC, nk, nl, nm, nn, no, np, aK, cp, nq, nr, ns, nt, fD, fE, aL int32
	var nu, fF, nv, fG, cq, fH, fI, nw, an, nx, ny, nz, fJ, fK, nA, fL int32
	var fM, cr, fN, nB, a7, nC, nD, fO, fP, nE, nF, nG, nH, nI, nJ, nK int32
	var fQ, nL, nM, nN, nO, nP, fR, nQ, aM, cs, nR, nS, nT, nU, fS, fT int32
	var aN, nV, fU, nW, fV, ct, fW, fX, nX, ao, nY, nZ, fY, n0, fZ, f0 int32
	var n1, f1, f2, cu, f3, n2, a8, n3, n4, f4, f5, n5, n6, n7, n8, n9 int32
	var oa, ob, f6, oc, od, oe, of, og, ap, cv, oh, oi, oj, f7, f8, ok int32
	var cw, f9, ga, cx, gb, ol, om, gc, on, oo, op, oq, or, gd, ge, gf int32
	var gg, cy, gh, os, gi, ot, ou, cz, aq, cA, ov, ow, ox, gj, gk, oy int32
	var cB, gl, gm, gn, gp, oz, oA, gq, oB, oC, oD, oE, oF, gr, gs, gt int32
	var gu, cC, gv, oG, gw, oH, oI, cD, gx, oJ, oK, gy, gz, oL, oM, gA int32
	var oN, oO, oP, oQ, oR, gB, gC, gD, gE, cE, gF, oS, gG, oT, oU, cF int32
	var gH, oV, oW, gI, cG, cH, oX, ar, cI, oY, oZ, o0, gJ, gK, aO, o1 int32
	var gL, gM, o2, gN, o3, gO, gP, o4, gQ, gR, gS, o5, a9, gT, gU, gV int32
	var bE, bF, cJ, gW, o6, bG, bH, o7, o8, cK, gX, gY, gZ, o9, g0, pa int32
	var g1, pb, cL, as, cM, pc, pd, pe, g2, g3, pf, bI, g4, g5, g6, cN int32
	var at, cO, pg, ph, pi, g7, g8, pj, bJ, g9, ha, hb, hc, pk, aP, cP int32
	var pl, pm, pn, po, hd, he, aQ, pp, hf, pq, hg, cQ, hh, hi, pr, au int32
	var av, cR, ps, pt, pu, hj, hk, pv, cS, hl, hm, cT, hn, pw, px, ho int32
	var py, pz, pA, pB, pC, hp, hq, hr, hs, cU, ht, pD, hu, pE, pF, cV int32
	var ba, pG, aR, cW, pH, pI, pJ, pK, hv, hw, aS, pL, hx, pM, hy, cX int32
	var hz, hA, pN, aw, w, cY, pO, pP, pQ, hB, hC, pR, bK, hD, hE, hF int32
	var cZ, pS, pT, pU, hG, hH, pV, bL, hI, hJ, hK, Z, pW, pX, pY, bM int32
	var hL, hM, bN, hN, hO, bO, hP, hQ, c0, hR, pZ, p0, hS, p1, p2, p3 int32
	var p4, p5, hT, hU, hV, hW, c1, hX, p6, hY, p7, p8, c2, c3, hZ, p9 int32
	var qa, h0, qb, qc, qd, qe, qf, h1, h2, h3, h4, c4, h5, qg, h6, qh int32
	var qi, c5, c6, h7, qj, qk, h8, ql, qm, qn, qo, qp, h9, ia, ib, ic int32
	var c7, id, qq, ie, qr, qs, c8, ig, ih, ii, bP, qt, qu, ij, qv, s int32
	var ik, P, E, t, C, F, G, qw, bQ, c9, il, qx, aT, da, qy, qz int32
	var im, in, db, qA, qB, qC, dc, dd, x, io, qD, ip, iq, ir, is, it int32
	var iu, iv, de, iw, qE, ix, qF, bR, Q, bb, y, iy, qG, iz, iA, iB int32
	var iC, iD, iE, iF, df, iG, qH, iH, qI, bS, u, dg, z, iI, qJ, iJ int32
	var iK, iL, iM, iN, iO, iP, dh, iQ, qK, iR, qL, bT, aa, di, A, iS int32
	var qM, iT, iU, iV, iW, iX, iY, iZ, dj, i0, qN, i1, qO, bU, ab, qP int32
	var i2, i3, i4, i5, i6, i7, i8, bc, qQ, qR, dk, bV, ac, ax, ad, ae int32
	var qS, qT, bW, aU, qU, qV, i9, qW, ja, qX, jb, dl, dm, jc, qY, qZ int32
	var jd, q0, q1, q2, q3, q4, je, jf, jg, jh, dn, ji, q5, jj, q6, q7 int32
	var do, dp, dq, bd, q8, ay, dr, q9, ra, rb, jk, jl, bX, aV, rc, jm int32
	var jn, rd, jo, re, jp, jq, rf, jr, js, jt, rg, rh, af, ju, ri, jv int32
	var rj, jw, jx, rk, bY, jy, ds, jz, rl, jA, rm, jB, rn, dt, bZ, jC int32
	var du, jD, ro, jE, rp, jF, rq, dv, b0, jG, dw, jH, rr, jI, rs, jJ int32
	var rt, dx, jK, ru, rv, jL, jM, dy, jN, jO, dz, rw, rx, jP, ry, be int32
	var rz, rA, jQ, jR, dA, jS, jT, rB, rC, jU, bf, rD, dB, jV, aW, jW int32
	var jX, rE, dC, rF, jY, rG, rH, jZ, dD, j0, b1, j1, dE, j2, rI, j3 int32
	var rJ, j4, rK, dF, b2, j5, dG, j6, rL, j7, rM, j8, rN, b3, j9, ka int32
	var aX, ag, R, S, T, az, kb, dH, dI, rO, rP, rQ, kc, kd, rR, dJ int32
	var dK, b4, dL, aA, dM, dN, rS, rT, rU, ke, kf, rV, dO, kg, kh, rW int32
	var b5, bg, rX, rY, ki, rZ, kj, r0, kk, r1, aB, kl, dP, dQ, r2, r3 int32
	var r4, km, kn, r5, dR, dS, b6, dT, aC, r6, ko, r7, r8, kp, dU, kq int32
	var kr, b7, dV, r9, sa, ks, sb, bh, sc, sd, kt, ku, dW, kv, kw, se int32
	var sf, kx, bi, sg, dX, ky, dY, dZ, kz, sh, d0, si, kA, sj, sk, kB int32
	var aD, ah, ai, aj, sl, sm, sn, bj, so, kC, kD, kE, sp, bk, sq, kF int32
	var kG, kH, sr, bl, ss, kI, kJ, kK, d1, kL, kM, st, su, b8, kN, kO int32
	var kP, kQ, kR, kS, kT, H, kU, kV, U, V, D, I, v, W, X, b9 int32
	var d2, bm, bn, ak, sv, kW, sw, d3, sx, sy, sz, bo, d4, kX, kY, sA int32
	var sB, d5, bp, d6, d7, sC, B, bq, sD, sE, sF, sG, kZ, sH, k0, k1 int32
	var sI, k2, k3, sJ, sK, k4, sL, sM, sN, al, k5, k6, ca, sO, k7, sP int32
	var k8, k9, la, sQ, sR, lb, lc, ld, sS, sT, le, lf, lg, lh, sU, sV int32
	var br, li, lj, sW, lk, sX, ll, lm, d8, sY, cb, d9, ln, lo, aY, aZ int32
	var lp, lq, lr, ls, lt, lu, bs, lv, lw, lx, ea, f, g, h, i, j int32
	var k, l, n, ly, lz, aE, aF, a0, aG, aH, aI, aJ, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, bt, bu int32
	_, _, _, _, _, _, _, _, _, _, _, _ = mh, mA, m8, nv, nz, nW, n0, o4, pq, pM, rf, rg
	a1 = 0
	lK = m.G0
	d = lK - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a1
	J = Fn2863(m, 19634640, a1)
	a = m.M
	if J == a1 {
		o = a1
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(J+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(J+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(J+20))) = J + 32
	*(*int32)(unsafe.Add(a, uint32(J+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(J+8))) = 0
	eb = *(*int32)(unsafe.Add(a, _consts[7]))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+3836)))
	ed = ec + 4
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	cc = J + -8
	*(*int32)(unsafe.Add(a, uint32(ee))) = cc
	ef = J + -4
	lL = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = ee | lL&3
	eg = eb + 3824
	lM = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = lM + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ec
	*(*int32)(unsafe.Add(a, uint32(ed))) = cc
	o = J
bN:
	if o == 0 {
		bt = d
		bu = a1
		goto m
	}
	lN = 0
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[22])))
	if bw == lN {
		goto bO
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[22]))) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[23]))) = lP + -1
	Fn2386(m, bw)
	a = m.M
	Y = bw
bP:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+3836)))
	el = ek + 4
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	cd = Y + -8
	*(*int32)(unsafe.Add(a, uint32(em))) = cd
	en = Y + -4
	lQ = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = em | lQ&3
	*(*int32)(unsafe.Add(a, uint32(Y+28))) = ei
	*(*int32)(unsafe.Add(a, uint32(Y+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = ei
	eo = ej + 3824
	lR = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = lR + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ek
	*(*int32)(unsafe.Add(a, uint32(el))) = cd
	e = Y
bQ:
	if e != 0 {
		goto bR
	}
	a2 = 0
	aE = d
	aF = a2
	a0 = o
	aG = a2
	aH = a2
	aI = a2
	aJ = a2
C:
	lA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lA {
		goto ac
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lB
	if lB != 0 {
		goto ac
	}
	Fn2323(m, a0)
	a = m.M
ac:
	if aJ == 0 {
		goto D
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lC {
		goto D
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lD
	if lD != 0 {
		goto D
	}
	Fn2323(m, aJ)
	a = m.M
D:
	if aI == 0 {
		goto E
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lE {
		goto E
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lF
	if lF != 0 {
		goto E
	}
	Fn2323(m, aI)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lG {
		goto F
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lH
	if lH != 0 {
		goto F
	}
	Fn2323(m, aH)
	a = m.M
F:
	if aG == 0 {
		bt = aE
		bu = aF
		goto m
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lI {
		bt = aE
		bu = aF
		goto m
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lJ
	if lJ != 0 {
		bt = aE
		bu = aF
		goto m
	}
	Fn2323(m, aG)
	a = m.M
	bt = aE
	bu = aF
m:
	m.G0 = bt + 80
	return bu
bR:
	bx = 0
	K = Fn2863(m, 19634640, bx)
	a = m.M
	if K == bx {
		p = bx
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(K+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(K+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(K+20))) = K + 32
	*(*int32)(unsafe.Add(a, uint32(K+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(K+8))) = 0
	ep = *(*int32)(unsafe.Add(a, _consts[7]))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+3836)))
	er = eq + 4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	ce = K + -8
	*(*int32)(unsafe.Add(a, uint32(es))) = ce
	et = K + -4
	lS = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = es | lS&3
	eu = ep + 3824
	lT = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = lT + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eq
	*(*int32)(unsafe.Add(a, uint32(er))) = ce
	p = K
bS:
	if p == 0 {
		lx = bx
		goto ad
	}
	by = 0
	L = Fn2863(m, 19634640, by)
	a = m.M
	if L == by {
		q = by
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(L+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(L+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(L+20))) = L + 32
	*(*int32)(unsafe.Add(a, uint32(L+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(L+8))) = 0
	ev = *(*int32)(unsafe.Add(a, _consts[7]))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+3836)))
	ex = ew + 4
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	cf = L + -8
	*(*int32)(unsafe.Add(a, uint32(ey))) = cf
	ez = L + -4
	lU = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey | lU&3
	eA = ev + 3824
	lV = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = lV + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ew
	*(*int32)(unsafe.Add(a, uint32(ex))) = cf
	q = L
bT:
	if q == 0 {
		lx = by
		goto ad
	}
	bz = 0
	N = Fn2863(m, 19634640, bz)
	a = m.M
	if N == bz {
		b = bz
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(N+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(N+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(N+20))) = N + 32
	*(*int32)(unsafe.Add(a, uint32(N+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(N+8))) = 0
	eB = *(*int32)(unsafe.Add(a, _consts[7]))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+3836)))
	eD = eC + 4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	cg = N + -8
	*(*int32)(unsafe.Add(a, uint32(eE))) = cg
	eF = N + -4
	lW = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE | lW&3
	eG = eB + 3824
	lX = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = lX + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = eC
	*(*int32)(unsafe.Add(a, uint32(eD))) = cg
	b = N
bU:
	if b != 0 {
		goto bV
	}
	eH = 0
	f = d
	g = bz
	h = o
	i = e
	j = eH
	k = q
	l = p
	n = eH
a:
	ly = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ly {
		aE = f
		aF = g
		a0 = h
		aG = j
		aH = k
		aI = l
		aJ = n
		goto C
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lz
	if lz != 0 {
		aE = f
		aF = g
		a0 = h
		aG = j
		aH = k
		aI = l
		aJ = n
		goto C
	}
	Fn2323(m, i)
	a = m.M
	aE = f
	aF = g
	a0 = h
	aG = j
	aH = k
	aI = l
	aJ = n
	goto C
bO:
	eh = Fn4588(m, 19611248)
	a = m.M
	if eh != 0 {
		Y = eh
		goto bP
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto bQ
ad:
	ea = 0
	f = d
	g = ea
	h = o
	i = e
	j = ea
	k = ea
	l = p
	n = lx
	goto a
bV:
	bA = 0
	O = Fn2863(m, 19634640, bA)
	a = m.M
	if O == bA {
		r = bA
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(O+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(O+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(O+20))) = O + 32
	*(*int32)(unsafe.Add(a, uint32(O+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(O+8))) = 0
	eI = *(*int32)(unsafe.Add(a, _consts[7]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+3836)))
	eK = eJ + 4
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ch = O + -8
	*(*int32)(unsafe.Add(a, uint32(eL))) = ch
	eM = O + -4
	lY = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL | lY&3
	eN = eI + 3824
	lZ = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = lZ + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = eJ
	*(*int32)(unsafe.Add(a, uint32(eK))) = ch
	r = O
bW:
	if r == 0 {
		f = d
		g = bA
		h = o
		i = e
		j = 0
		k = q
		l = p
		n = b
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if l6 != 1 {
		goto n
	}
	eO = 0
	bB = Fn557(m, p, l3, 112, 60, 16980072)
	a = m.M
	if bB == 0 {
		f = d
		g = eO
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eP {
		goto ae
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eQ
	if eQ != 0 {
		goto ae
	}
	Fn2323(m, bB)
	a = m.M
ae:
	if l1 == 0 {
		goto n
	}
	bC = Fn557(m, b, l1, 112, 60, 16980072)
	a = m.M
	if bC == 0 {
		f = d
		g = eO
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = eS
	if eS != 0 {
		goto n
	}
	Fn2323(m, bC)
	a = m.M
n:
	eT = l0 + 12
	l7 = *(*int32)(unsafe.Add(a, uint32(eT)))
	l8 = Fn1938(m, l7, d+56, d+64, d+60, 0)
	a = m.M
	if l8 == 0 {
		goto af
	}
bX:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ma = m.G0
	bD = ma - 16
	m.G0 = bD
	a3 = Fn1789(m, l9, bD+12)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if mb == 0 {
		goto bY
	}
	mc = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, mc, 16876685)
	a = m.M
bY:
	m.G0 = bD + 16
	if a3 != -1 {
		goto bZ
	}
	eU = 0
	md = *(*int32)(unsafe.Add(a, _consts[3]))
	eV = *(*int32)(unsafe.Add(a, uint32(md+88)))
	if eV == eU {
		eW = eU
		goto b0
	}
	me = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	eW = me
b0:
	if eW == 0 {
		goto b1
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
af:
	pY = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	switch pY {
	case 0, 3, 4, 5, 6:
		goto b2
	case 1:
		goto b3
	default:
	}
G:
	if l1 == 0 {
		goto o
	}
	bN = Fn557(m, b, l1, 112, 60, 16980072)
	a = m.M
	if bN != 0 {
		goto b4
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
bZ:
	e6 = a3 & 8
	c = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if a3&1 == 0 {
		goto b5
	}
	if e6 == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[44]))
	mA = Fn4454(m, mz, 16870851, d+48)
	a = m.M
	e7 = l0 + 32
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	mB = *(*int32)(unsafe.Add(a, uint32(e8+8)))
	if mB < 1 {
		goto ag
	}
	e9 = 0
	fa = e8
	cj = e9
	fb = e9
b7:
	mC = *(*int32)(unsafe.Add(a, uint32(fa+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(mC+cj)))
	mD = *(*int32)(unsafe.Add(a, uint32(a5+16)))
	mE = Fn3442(m, mD, c)
	a = m.M
	if mE == 0 {
		goto b8
	}
	fc = fb + 1
	fd = *(*int32)(unsafe.Add(a, uint32(e7)))
	mF = *(*int32)(unsafe.Add(a, uint32(fd+8)))
	if mF <= fc {
		goto ag
	}
	fa = fd
	cj = cj + 4
	fb = fc
	goto b7
b1:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = eX
	mf = 0
	mg = *(*int32)(unsafe.Add(a, _consts[44]))
	mh = Fn4454(m, mg, 16870851, d)
	a = m.M
	eY = l0 + 32
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	mi = *(*int32)(unsafe.Add(a, uint32(eZ+8)))
	if mi < 1 {
		goto ah
	}
	e0 = 0
	e1 = eZ
	ci = e0
	e2 = e0
b9:
	mj = *(*int32)(unsafe.Add(a, uint32(e1+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(mj+ci)))
	mk = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	ml = Fn3442(m, mk, eX)
	a = m.M
	if ml == 0 {
		goto ca
	}
	e3 = e2 + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(eY)))
	mm = *(*int32)(unsafe.Add(a, uint32(e4+8)))
	if mm <= e3 {
		goto ah
	}
	e1 = e4
	ci = ci + 4
	e2 = e3
	goto b9
ai:
	f = d
	g = mf
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
ah:
	mx = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4467(m, mx, 16865599)
	a = m.M
	goto ai
ca:
	mn = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	mq = Fn1790(m, mp)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	ms = Fn1790(m, mr)
	a = m.M
	e5 = 1
	mt = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	mu = Fn1790(m, mt)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	mw = Fn1790(m, mv)
	a = m.M
	Fn4521(m, mo, mq, ms+e5, mu, mw+e5)
	a = m.M
	goto ai
c:
	pW = *(*int32)(unsafe.Add(a, uint32(eT)))
	pX = Fn1938(m, pW, d+56, d+64, d+60, 0)
	a = m.M
	if pX != 0 {
		goto bX
	}
	goto af
b5:
	if e6 == 0 {
		goto cb
	}
	if l1 != 0 {
		goto cc
	}
	fu = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[44]))
	m8 = Fn4454(m, m7, 16869456, fu)
	a = m.M
	fv = l0 + 32
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	m9 = *(*int32)(unsafe.Add(a, uint32(fw+8)))
	if m9 < 1 {
		goto aj
	}
	fx = 0
	fy = fw
	co = fx
	fz = fx
cd:
	na = *(*int32)(unsafe.Add(a, uint32(fy+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(na+co)))
	nb = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	nc = Fn3442(m, nb, c)
	a = m.M
	if nc == 0 {
		goto ce
	}
	fA = fz + 1
	fB = *(*int32)(unsafe.Add(a, uint32(fv)))
	nd = *(*int32)(unsafe.Add(a, uint32(fB+8)))
	if nd <= fA {
		goto aj
	}
	fy = fB
	co = co + 4
	fz = fA
	goto cd
b6:
	am = Fn1784(m, 2)
	a = m.M
	if am != 0 {
		goto cf
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
ak:
	f = d
	g = my
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
ag:
	mQ = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4467(m, mQ, 16865599)
	a = m.M
	goto ak
b8:
	mG = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	mJ = Fn1790(m, mI)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(a5+24)))
	mL = Fn1790(m, mK)
	a = m.M
	fe = 1
	mM = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	mN = Fn1790(m, mM)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	mP = Fn1790(m, mO)
	a = m.M
	Fn4521(m, mH, mJ, mL+fe, mN, mP+fe)
	a = m.M
	goto ak
cf:
	ck = *(*int32)(unsafe.Add(a, uint32(e+4)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(ck+87))))
	if mR&32 != 0 {
		goto cg
	}
	if ck == 19614240 {
		goto ch
	}
	mS = Fn2866(m, ck, 19614240)
	a = m.M
	if mS == 0 {
		goto ci
	}
ch:
	mT = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, mT, 16789825)
	a = m.M
	cl = -1
al:
	fh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fi
	if fi != 0 {
		goto am
	}
	Fn2323(m, am)
	a = m.M
am:
	fj = 0
	if cl < fj {
		f = d
		g = fj
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if fk == 19634640 {
		goto cj
	}
	mV = Fn2866(m, fk, 19634640)
	a = m.M
	if mV == 0 {
		goto ck
	}
cj:
	mW = Fn2691(m, l3, c)
	a = m.M
	cn = mW
an:
	if cn < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if fs == 19634640 {
		goto ao
	}
	m5 = Fn2866(m, fs, 19634640)
	a = m.M
	if m5 != 0 {
		goto ao
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	ft = -1
cl:
	if ft < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	goto c
cg:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ff + 1
cm:
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fg + 1
cn:
	mU = Fn1946(m, e, c, am)
	a = m.M
	cl = mU
	goto al
ci:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cl = -1
	goto al
ck:
	fl = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if fl == 19635216 {
		goto co
	}
	mX = Fn2866(m, fl, 19635216)
	a = m.M
	if mX == 0 {
		goto ap
	}
co:
	mY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if mY != 1 {
		goto ap
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if mZ != 19635216 {
		goto H
	}
	m0 = Fn4594(m, l3)
	a = m.M
	if m0 != 0 {
		goto H
	}
	m1 = Fn4594(m, c)
	a = m.M
	if m1 == 0 {
		goto H
	}
	fm = *(*int32)(unsafe.Add(a, _consts[7]))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+3836)))
	fo = fn + 4
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cm = l3 + -8
	*(*int32)(unsafe.Add(a, uint32(fp))) = cm
	fq = l3 + -4
	m2 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp | m2&3
	fr = fm + 3824
	m3 = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = m3 + 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fn
	*(*int32)(unsafe.Add(a, uint32(fo))) = cm
H:
	m4 = Fn2691(m, l3, c)
	a = m.M
	cn = m4
	goto an
ap:
	Fn4503(m, 16937459, 3121)
	a = m.M
	cn = -1
	goto an
ao:
	m6 = Fn2689(m, l1, c)
	a = m.M
	ft = m6
	goto cl
cb:
	if a3&134 == 0 {
		goto cp
	}
	aq = Fn1784(m, 1)
	a = m.M
	if aq != 0 {
		goto cq
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cc:
	np = m.G0
	aK = np - 16
	m.G0 = aK
	cp = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cp == 19634640 {
		goto p
	}
	if cp == 19635216 {
		goto p
	}
	nq = Fn2866(m, cp, 19634640)
	a = m.M
	if nq != 0 {
		goto p
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ns = Fn2866(m, nr, 19635216)
	a = m.M
	if ns != 0 {
		goto p
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	an = -1
f:
	m.G0 = aK + 16
	if an < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if an != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	nx = 0
	ny = *(*int32)(unsafe.Add(a, _consts[44]))
	nz = Fn4454(m, ny, 16921170, d+16)
	a = m.M
	fJ = l0 + 32
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	nA = *(*int32)(unsafe.Add(a, uint32(fK+8)))
	if nA < 1 {
		goto aq
	}
	fL = 0
	fM = fK
	cr = fL
	fN = fL
cs:
	nB = *(*int32)(unsafe.Add(a, uint32(fM+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(nB+cr)))
	nC = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	nD = Fn3442(m, nC, c)
	a = m.M
	if nD == 0 {
		goto ct
	}
	fO = fN + 1
	fP = *(*int32)(unsafe.Add(a, uint32(fJ)))
	nE = *(*int32)(unsafe.Add(a, uint32(fP+8)))
	if nE <= fO {
		goto aq
	}
	fM = fP
	cr = cr + 4
	fN = fO
	goto cs
ar:
	f = d
	g = fu
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
aj:
	no = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4467(m, no, 16865599)
	a = m.M
	goto ar
ce:
	ne = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	nh = Fn1790(m, ng)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	nj = Fn1790(m, ni)
	a = m.M
	fC = 1
	nk = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	nl = Fn1790(m, nk)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	nn = Fn1790(m, nm)
	a = m.M
	Fn4521(m, nf, nh, nj+fC, nl, nn+fC)
	a = m.M
	goto ar
p:
	nt = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if nt != 19646544 {
		goto cu
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if fD != -1 {
		fI = fD
		goto as
	}
cu:
	fE = Fn2347(m, c)
	a = m.M
	if fE != -1 {
		fI = fE
		goto as
	}
	aL = Fn4477(m)
	a = m.M
	nu = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	fF = *(*int32)(unsafe.Add(a, _consts[16]))
	if nu == fF {
		goto cv
	}
	Fn4456(m, aL)
	a = m.M
	an = -1
	goto f
as:
	nw = Fn2663(m, l1, c, fI, aK+12)
	a = m.M
	an = nw
	goto f
cv:
	*(*int32)(unsafe.Add(a, uint32(aK))) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aL
	nv = Fn4454(m, fF, 17017394, aK)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		an = -1
		goto f
	}
	cq = -1
	fH = fG + cq
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		an = cq
		goto f
	}
	Fn2323(m, aL)
	a = m.M
	an = cq
	goto f
cr:
	fR = 0
	nQ = m.G0
	aM = nQ - 16
	m.G0 = aM
	cs = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if cs == 19634640 {
		goto q
	}
	if cs == 19635216 {
		goto q
	}
	nR = Fn2866(m, cs, 19634640)
	a = m.M
	if nR != 0 {
		goto q
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	nT = Fn2866(m, nS, 19635216)
	a = m.M
	if nT != 0 {
		goto q
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	ao = -1
g:
	m.G0 = aM + 16
	if ao < 0 {
		f = d
		g = fR
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if ao == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	nY = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[44]))
	fY = 32
	n0 = Fn4454(m, nZ, 17029579, d+fY)
	a = m.M
	fZ = l0 + fY
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(f0+8)))
	if n1 < 1 {
		goto at
	}
	f1 = 0
	f2 = f0
	cu = f1
	f3 = f1
cx:
	n2 = *(*int32)(unsafe.Add(a, uint32(f2+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n2+cu)))
	n3 = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	n4 = Fn3442(m, n3, c)
	a = m.M
	if n4 == 0 {
		goto cy
	}
	f4 = f3 + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	n5 = *(*int32)(unsafe.Add(a, uint32(f5+8)))
	if n5 <= f4 {
		goto at
	}
	f2 = f5
	cu = cu + 4
	f3 = f4
	goto cx
au:
	f = d
	g = nx
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
aq:
	nP = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4467(m, nP, 16865599)
	a = m.M
	goto au
ct:
	nF = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	nI = Fn1790(m, nH)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	nK = Fn1790(m, nJ)
	a = m.M
	fQ = 1
	nL = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	nM = Fn1790(m, nL)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(a7+32)))
	nO = Fn1790(m, nN)
	a = m.M
	Fn4521(m, nG, nI, nK+fQ, nM, nO+fQ)
	a = m.M
	goto au
q:
	nU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if nU != 19646544 {
		goto cz
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if fS != -1 {
		fX = fS
		goto av
	}
cz:
	fT = Fn2347(m, c)
	a = m.M
	if fT != -1 {
		fX = fT
		goto av
	}
	aN = Fn4477(m)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	fU = *(*int32)(unsafe.Add(a, _consts[16]))
	if nV == fU {
		goto cA
	}
	Fn4456(m, aN)
	a = m.M
	ao = -1
	goto g
av:
	nX = Fn2663(m, l4, c, fX, aM+12)
	a = m.M
	ao = nX
	goto g
cA:
	*(*int32)(unsafe.Add(a, uint32(aM))) = c
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aN
	nW = Fn4454(m, fU, 17017394, aM)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fV {
		ao = -1
		goto g
	}
	ct = -1
	fW = fV + ct
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW
	if fW != 0 {
		ao = ct
		goto g
	}
	Fn2323(m, aN)
	a = m.M
	ao = ct
	goto g
cw:
	ap = Fn1784(m, 4)
	a = m.M
	if ap == 0 {
		f = d
		g = fR
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e+4)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if oh&32 != 0 {
		goto cB
	}
	if cv == 19614240 {
		goto cC
	}
	oi = Fn2866(m, cv, 19614240)
	a = m.M
	if oi == 0 {
		goto cD
	}
cC:
	oj = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, oj, 16789825)
	a = m.M
	cw = -1
aw:
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f9 {
		goto ax
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ga
	if ga != 0 {
		goto ax
	}
	Fn2323(m, ap)
	a = m.M
ax:
	cx = 0
	if cw < cx {
		f = d
		g = cx
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if gb == 19634640 {
		goto cE
	}
	ol = Fn2866(m, gb, 19634640)
	a = m.M
	if ol == 0 {
		goto cF
	}
cE:
	om = Fn2691(m, l2, c)
	a = m.M
	cz = om
ay:
	if -1 < cz {
		goto c
	}
	f = d
	g = cx
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
az:
	f = d
	g = nY
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
at:
	og = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4467(m, og, 16865599)
	a = m.M
	goto az
cy:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(a8+20)))
	n9 = Fn1790(m, n8)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	ob = Fn1790(m, oa)
	a = m.M
	f6 = 1
	oc = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	od = Fn1790(m, oc)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(a8+32)))
	of = Fn1790(m, oe)
	a = m.M
	Fn4521(m, n7, n9, ob+f6, od, of+f6)
	a = m.M
	goto az
cB:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f7 + 1
cG:
	f8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f8 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = f8 + 1
cH:
	ok = Fn1946(m, e, c, ap)
	a = m.M
	cw = ok
	goto aw
cD:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cw = -1
	goto aw
cF:
	gc = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if gc == 19635216 {
		goto cI
	}
	on = Fn2866(m, gc, 19635216)
	a = m.M
	if on == 0 {
		goto aA
	}
cI:
	oo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if oo != 1 {
		goto aA
	}
	op = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if op != 19635216 {
		goto I
	}
	oq = Fn4594(m, l2)
	a = m.M
	if oq != 0 {
		goto I
	}
	or = Fn4594(m, c)
	a = m.M
	if or == 0 {
		goto I
	}
	gd = *(*int32)(unsafe.Add(a, _consts[7]))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+3836)))
	gf = ge + 4
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cy = l2 + -8
	*(*int32)(unsafe.Add(a, uint32(gg))) = cy
	gh = l2 + -4
	os = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gg | os&3
	gi = gd + 3824
	ot = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ot + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ge
	*(*int32)(unsafe.Add(a, uint32(gf))) = cy
I:
	ou = Fn2691(m, l2, c)
	a = m.M
	cz = ou
	goto ay
aA:
	Fn4503(m, 16937459, 3121)
	a = m.M
	cz = -1
	goto ay
cp:
	if l5 == 0 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	cH = d + 76
	oX = m.G0
	ar = oX - 16
	m.G0 = ar
	cI = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	if cI == 19614240 {
		goto J
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cI+84)))
	if oY&536870912 != 0 {
		goto J
	}
	oZ = Fn2866(m, cI, 19614240)
	a = m.M
	if oZ != 0 {
		goto J
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cJ = -1
aB:
	m.G0 = ar + 16
	if cJ < 0 {
		goto aC
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if gW == 0 {
		goto r
	}
	o6 = m.G0
	bG = o6 - 16
	m.G0 = bG
	bH = Fn1789(m, gW, bG+12)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	if o7 == 0 {
		goto cJ
	}
	o8 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, o8, 16876685)
	a = m.M
cJ:
	m.G0 = bG + 16
	cK = *(*int32)(unsafe.Add(a, uint32(d)+76))
	gX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gX {
		goto aD
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gY
	if gY != 0 {
		goto aD
	}
	Fn2323(m, cK)
	a = m.M
aD:
	if -1 < bH {
		goto cK
	}
	gZ = 0
	o9 = *(*int32)(unsafe.Add(a, _consts[3]))
	g0 = *(*int32)(unsafe.Add(a, uint32(o9+88)))
	if g0 == gZ {
		g1 = gZ
		goto cL
	}
	pa = *(*int32)(unsafe.Add(a, uint32(g0+4)))
	g1 = pa
cL:
	if g1 != 0 {
		goto aC
	}
	pb = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, pb, 16868393)
	a = m.M
aC:
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cq:
	cA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(cA+87))))
	if ov&32 != 0 {
		goto cM
	}
	if cA == 19614240 {
		goto cN
	}
	ow = Fn2866(m, cA, 19614240)
	a = m.M
	if ow == 0 {
		goto cO
	}
cN:
	ox = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, ox, 16789825)
	a = m.M
	cB = -1
aE:
	gl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gl {
		goto aF
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gm
	if gm != 0 {
		goto aF
	}
	Fn2323(m, aq)
	a = m.M
aF:
	gn = 0
	if cB < gn {
		f = d
		g = gn
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if gp == 19634640 {
		goto cP
	}
	oz = Fn2866(m, gp, 19634640)
	a = m.M
	if oz == 0 {
		goto cQ
	}
cP:
	oA = Fn2691(m, o, c)
	a = m.M
	cD = oA
aG:
	if cD < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if gx == 19634640 {
		goto aH
	}
	oJ = Fn2866(m, gx, 19634640)
	a = m.M
	if oJ != 0 {
		goto aH
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	gy = -1
cR:
	if gy < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if a3&1024 == 0 {
		goto cS
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if gz == 19634640 {
		goto cT
	}
	oL = Fn2866(m, gz, 19634640)
	a = m.M
	if oL == 0 {
		goto cU
	}
cT:
	oM = Fn2691(m, l4, c)
	a = m.M
	cF = oM
aI:
	if 0 <= cF {
		goto c
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cM:
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
cV:
	gk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gk {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gk + 1
cW:
	oy = Fn1946(m, e, c, aq)
	a = m.M
	cB = oy
	goto aE
cO:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cB = -1
	goto aE
cQ:
	gq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if gq == 19635216 {
		goto cX
	}
	oB = Fn2866(m, gq, 19635216)
	a = m.M
	if oB == 0 {
		goto aJ
	}
cX:
	oC = *(*int32)(unsafe.Add(a, uint32(o)))
	if oC != 1 {
		goto aJ
	}
	oD = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if oD != 19635216 {
		goto K
	}
	oE = Fn4594(m, o)
	a = m.M
	if oE != 0 {
		goto K
	}
	oF = Fn4594(m, c)
	a = m.M
	if oF == 0 {
		goto K
	}
	gr = *(*int32)(unsafe.Add(a, _consts[7]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+3836)))
	gt = gs + 4
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cC = o + -8
	*(*int32)(unsafe.Add(a, uint32(gu))) = cC
	gv = o + -4
	oG = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gu | oG&3
	gw = gr + 3824
	oH = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = oH + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gs
	*(*int32)(unsafe.Add(a, uint32(gt))) = cC
K:
	oI = Fn2691(m, o, c)
	a = m.M
	cD = oI
	goto aG
aJ:
	Fn4503(m, 16937459, 3121)
	a = m.M
	cD = -1
	goto aG
aH:
	oK = Fn2689(m, l3, c)
	a = m.M
	gy = oK
	goto cR
cS:
	gH = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if gH == 19634640 {
		goto aK
	}
	oV = Fn2866(m, gH, 19634640)
	a = m.M
	if oV != 0 {
		goto aK
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	gI = -1
cY:
	if 0 <= gI {
		goto c
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cU:
	gA = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if gA == 19635216 {
		goto cZ
	}
	oN = Fn2866(m, gA, 19635216)
	a = m.M
	if oN == 0 {
		goto aL
	}
cZ:
	oO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if oO != 1 {
		goto aL
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if oP != 19635216 {
		goto L
	}
	oQ = Fn4594(m, l4)
	a = m.M
	if oQ != 0 {
		goto L
	}
	oR = Fn4594(m, c)
	a = m.M
	if oR == 0 {
		goto L
	}
	gB = *(*int32)(unsafe.Add(a, _consts[7]))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+3836)))
	gD = gC + 4
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cE = l4 + -8
	*(*int32)(unsafe.Add(a, uint32(gE))) = cE
	gF = l4 + -4
	oS = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gE | oS&3
	gG = gB + 3824
	oT = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = oT + 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gC
	*(*int32)(unsafe.Add(a, uint32(gD))) = cE
L:
	oU = Fn2691(m, l4, c)
	a = m.M
	cF = oU
	goto aI
aL:
	Fn4503(m, 16937459, 3121)
	a = m.M
	cF = -1
	goto aI
aK:
	oW = Fn2689(m, l4, c)
	a = m.M
	gI = oW
	goto cY
d:
	if Z != 0 {
		goto c
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
r:
	if l1 == 0 {
		goto aM
	}
	hc = 0
	pk = m.G0
	aP = pk - 16
	m.G0 = aP
	cP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cP == 19634640 {
		goto s
	}
	if cP == 19635216 {
		goto s
	}
	pl = Fn2866(m, cP, 19634640)
	a = m.M
	if pl != 0 {
		goto s
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	pn = Fn2866(m, pm, 19635216)
	a = m.M
	if pn != 0 {
		goto s
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	au = -1
h:
	m.G0 = aP + 16
	if au < 0 {
		f = d
		g = hc
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	if au == 0 {
		goto aM
	}
	av = Fn1784(m, 4)
	a = m.M
	if av == 0 {
		f = d
		g = hc
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(cR+87))))
	if ps&32 != 0 {
		goto c0
	}
	if cR == 19614240 {
		goto c1
	}
	pt = Fn2866(m, cR, 19614240)
	a = m.M
	if pt == 0 {
		goto c2
	}
c1:
	pu = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, pu, 16789825)
	a = m.M
	cS = -1
aN:
	hl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hl {
		goto aO
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hm
	if hm != 0 {
		goto aO
	}
	Fn2323(m, av)
	a = m.M
aO:
	cT = 0
	if cS < cT {
		f = d
		g = cT
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if hn == 19634640 {
		goto c3
	}
	pw = Fn2866(m, hn, 19634640)
	a = m.M
	if pw == 0 {
		goto c4
	}
c3:
	px = Fn2691(m, l2, c)
	a = m.M
	cV = px
aP:
	if -1 < cV {
		goto c
	}
	f = d
	g = cT
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
cK:
	if bH&1 == 0 {
		goto c5
	}
	cL = 0
	as = Fn1784(m, 2)
	a = m.M
	if as == cL {
		f = d
		g = cL
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(cM+87))))
	if pc&32 != 0 {
		goto c6
	}
	if cM == 19614240 {
		goto c7
	}
	pd = Fn2866(m, cM, 19614240)
	a = m.M
	if pd == 0 {
		goto c8
	}
c7:
	pe = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, pe, 16789825)
	a = m.M
	bI = -1
aQ:
	g4 = base.B2i32(-1 < bI)
	g5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g5 {
		Z = g4
		goto d
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g6
	if g6 != 0 {
		Z = g4
		goto d
	}
	Fn2323(m, as)
	a = m.M
	if -1 < bI {
		goto c
	}
	f = d
	g = cL
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
J:
	o0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if o0 != 19646544 {
		goto c9
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if gJ != -1 {
		gS = gJ
		goto aR
	}
c9:
	gK = Fn2347(m, c)
	a = m.M
	if gK != -1 {
		gS = gK
		goto aR
	}
	aO = Fn4477(m)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	gL = *(*int32)(unsafe.Add(a, _consts[16]))
	if o1 == gL {
		goto da
	}
	Fn4456(m, aO)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cJ = -1
	goto aB
aR:
	o5 = Fn1934(m, cG, c, gS, ar+12)
	a = m.M
	if o5 != -3 {
		goto db
	}
	bE = 0
	bF = -1
N:
	*(*int32)(unsafe.Add(a, uint32(cH))) = bE
	cJ = bF
	goto aB
da:
	gM = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	if gM != 19614240 {
		goto dc
	}
	gO = 17017318
	gP = gL
dd:
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aO
	o4 = Fn4454(m, gP, gO, ar)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gQ {
		goto M
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gR
	if gR != 0 {
		goto M
	}
	Fn2323(m, aO)
	a = m.M
	goto M
dc:
	o2 = Fn2866(m, gM, 19614240)
	a = m.M
	if o2 != 0 {
		goto de
	}
	gN = 17017359
df:
	o3 = *(*int32)(unsafe.Add(a, _consts[16]))
	gO = gN
	gP = o3
	goto dd
de:
	gN = 17017318
	goto df
db:
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if a9 == 0 {
		gT = 0
		bE = gT
		bF = gT
		goto N
	}
	gU = 1
	gV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gV {
		bE = a9
		bF = gU
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gV + 1
	bE = a9
	bF = gU
	goto N
c5:
	if bH&134 == 0 {
		goto r
	}
	if bH&8 != 0 {
		goto r
	}
	cN = 0
	at = Fn1784(m, 3)
	a = m.M
	if at == cN {
		f = d
		g = cN
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(cO+87))))
	if pg&32 != 0 {
		goto dg
	}
	if cO == 19614240 {
		goto dh
	}
	ph = Fn2866(m, cO, 19614240)
	a = m.M
	if ph == 0 {
		goto di
	}
dh:
	pi = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, pi, 16789825)
	a = m.M
	bJ = -1
aS:
	g9 = base.B2i32(-1 < bJ)
	ha = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ha {
		Z = g9
		goto d
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hb
	if hb != 0 {
		Z = g9
		goto d
	}
	Fn2323(m, at)
	a = m.M
	if -1 < bJ {
		goto c
	}
	f = d
	g = cN
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
c6:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g2 + 1
dj:
	g3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = g3 + 1
dk:
	pf = Fn1946(m, e, c, as)
	a = m.M
	bI = pf
	goto aQ
c8:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bI = -1
	goto aQ
dg:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g7 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g7 + 1
dl:
	g8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g8 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g8 + 1
dm:
	pj = Fn1946(m, e, c, at)
	a = m.M
	bJ = pj
	goto aS
di:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bJ = -1
	goto aS
aM:
	ba = 0
	pG = m.G0
	aR = pG - 16
	m.G0 = aR
	cW = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if cW == 19634640 {
		goto t
	}
	if cW == 19635216 {
		goto t
	}
	pH = Fn2866(m, cW, 19634640)
	a = m.M
	if pH != 0 {
		goto t
	}
	pI = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	pJ = Fn2866(m, pI, 19635216)
	a = m.M
	if pJ != 0 {
		goto t
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	aw = -1
i:
	m.G0 = aR + 16
	if aw < 0 {
		f = d
		g = ba
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	w = Fn1784(m, 3)
	a = m.M
	if aw == 0 {
		goto dn
	}
	if w == 0 {
		f = d
		g = ba
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(cY+87))))
	if pO&32 != 0 {
		goto do
	}
	if cY == 19614240 {
		goto dp
	}
	pP = Fn2866(m, cY, 19614240)
	a = m.M
	if pP == 0 {
		goto dq
	}
dp:
	pQ = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, pQ, 16789825)
	a = m.M
	bK = -1
aT:
	hD = base.B2i32(-1 < bK)
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hE {
		Z = hD
		goto d
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hF
	if hF != 0 {
		Z = hD
		goto d
	}
	Fn2323(m, w)
	a = m.M
	if -1 < bK {
		goto c
	}
	f = d
	g = ba
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
s:
	po = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if po != 19646544 {
		goto dr
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if hd != -1 {
		hi = hd
		goto aU
	}
dr:
	he = Fn2347(m, c)
	a = m.M
	if he != -1 {
		hi = he
		goto aU
	}
	aQ = Fn4477(m)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	hf = *(*int32)(unsafe.Add(a, _consts[16]))
	if pp == hf {
		goto ds
	}
	Fn4456(m, aQ)
	a = m.M
	au = -1
	goto h
aU:
	pr = Fn2663(m, l1, c, hi, aP+12)
	a = m.M
	au = pr
	goto h
ds:
	*(*int32)(unsafe.Add(a, uint32(aP))) = c
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aQ
	pq = Fn4454(m, hf, 17017394, aP)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hg {
		au = -1
		goto h
	}
	cQ = -1
	hh = hg + cQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hh
	if hh != 0 {
		au = cQ
		goto h
	}
	Fn2323(m, aQ)
	a = m.M
	au = cQ
	goto h
c0:
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hj {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hj + 1
dt:
	hk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hk {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = hk + 1
du:
	pv = Fn1946(m, e, c, av)
	a = m.M
	cS = pv
	goto aN
c2:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cS = -1
	goto aN
c4:
	ho = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ho == 19635216 {
		goto dv
	}
	py = Fn2866(m, ho, 19635216)
	a = m.M
	if py == 0 {
		goto aV
	}
dv:
	pz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if pz != 1 {
		goto aV
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if pA != 19635216 {
		goto O
	}
	pB = Fn4594(m, l2)
	a = m.M
	if pB != 0 {
		goto O
	}
	pC = Fn4594(m, c)
	a = m.M
	if pC == 0 {
		goto O
	}
	hp = *(*int32)(unsafe.Add(a, _consts[7]))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+3836)))
	hr = hq + 4
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	cU = l2 + -8
	*(*int32)(unsafe.Add(a, uint32(hs))) = cU
	ht = l2 + -4
	pD = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hs | pD&3
	hu = hp + 3824
	pE = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = pE + 1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hq
	*(*int32)(unsafe.Add(a, uint32(hr))) = cU
O:
	pF = Fn2691(m, l2, c)
	a = m.M
	cV = pF
	goto aP
aV:
	Fn4503(m, 16937459, 3121)
	a = m.M
	cV = -1
	goto aP
t:
	pK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if pK != 19646544 {
		goto dw
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if hv != -1 {
		hA = hv
		goto aW
	}
dw:
	hw = Fn2347(m, c)
	a = m.M
	if hw != -1 {
		hA = hw
		goto aW
	}
	aS = Fn4477(m)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	hx = *(*int32)(unsafe.Add(a, _consts[16]))
	if pL == hx {
		goto dx
	}
	Fn4456(m, aS)
	a = m.M
	aw = -1
	goto i
aW:
	pN = Fn2663(m, l3, c, hA, aR+12)
	a = m.M
	aw = pN
	goto i
dx:
	*(*int32)(unsafe.Add(a, uint32(aR))) = c
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aS
	pM = Fn4454(m, hx, 17017394, aR)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hy {
		aw = -1
		goto i
	}
	cX = -1
	hz = hy + cX
	*(*int32)(unsafe.Add(a, uint32(aS))) = hz
	if hz != 0 {
		aw = cX
		goto i
	}
	Fn2323(m, aS)
	a = m.M
	aw = cX
	goto i
dn:
	if w == 0 {
		f = d
		g = ba
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if pS&32 != 0 {
		goto dy
	}
	if cZ == 19614240 {
		goto dz
	}
	pT = Fn2866(m, cZ, 19614240)
	a = m.M
	if pT == 0 {
		goto dA
	}
dz:
	pU = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, pU, 16789825)
	a = m.M
	bL = -1
aX:
	hI = base.B2i32(-1 < bL)
	hJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hJ {
		Z = hI
		goto d
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hK
	if hK != 0 {
		Z = hI
		goto d
	}
	Fn2323(m, w)
	a = m.M
	if -1 < bL {
		goto c
	}
	f = d
	g = ba
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
do:
	hB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hB {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hB + 1
dB:
	hC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hC {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hC + 1
dC:
	pR = Fn1946(m, e, c, w)
	a = m.M
	bK = pR
	goto aT
dq:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bK = -1
	goto aT
dy:
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hG {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hG + 1
dD:
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hH {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hH + 1
dE:
	pV = Fn1946(m, e, c, w)
	a = m.M
	bL = pV
	goto aX
dA:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bL = -1
	goto aX
u:
	ig = l0 + 28
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+8)))
	if ii < 1 {
		H = l0
		kU = l1
		kV = l2
		U = d
		V = o
		D = e
		I = r
		v = q
		W = p
		X = b
		b9 = ii
		goto aY
	}
	bP = l0
	qt = l1
	qu = l2
	ij = l4
	qv = l5
	s = d
	ik = ih
	P = o
	E = e
	t = r
	C = q
	F = p
	G = b
	qw = ig
	bQ = l0 + 40
	c9 = 0
dF:
	il = 0
	qx = *(*int32)(unsafe.Add(a, uint32(ik+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(qx+c9<<2)))
	da = aT + 60
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if qy&128 == il {
		in = il
		goto dG
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if qz == 1 {
		goto dH
	}
	im = qv
dI:
	in = im
dG:
	db = 0
	qA = *(*int32)(unsafe.Add(a, uint32(aT+56)))
	if qA == db {
		dc = db
		goto aZ
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(aT+52))))
	if qB&1 != 0 {
		dc = 0
		goto aZ
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bP+60))))
	dc = base.B2i32(qC&128 == 0)
aZ:
	dd = 0
	x = Fn2863(m, 19634640, dd)
	a = m.M
	if x == dd {
		bR = dd
		goto v
	}
	io = 0
	*(*int32)(unsafe.Add(a, uint32(x+96))) = io
	*(*int64)(unsafe.Add(a, uint32(x+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(x+20))) = x + 32
	*(*int32)(unsafe.Add(a, uint32(x+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(x+8))) = 0
	if G == io {
		goto a0
	}
	qD = Fn2673(m, x, G)
	a = m.M
	if qD == 0 {
		goto a0
	}
	ip = 0
	iq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iq {
		bR = ip
		goto v
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ir
	if ir != 0 {
		bR = ip
		goto v
	}
	Fn2323(m, x)
	a = m.M
	Q = 0
dJ:
	if Q == 0 {
		f = s
		g = db
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	bb = 0
	y = Fn2863(m, 19634640, bb)
	a = m.M
	if y == bb {
		bS = bb
		goto w
	}
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(y+96))) = iy
	*(*int64)(unsafe.Add(a, uint32(y+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(y+20))) = y + 32
	*(*int32)(unsafe.Add(a, uint32(y+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(y+8))) = 0
	if C == iy {
		goto a1
	}
	qG = Fn2673(m, y, C)
	a = m.M
	if qG == 0 {
		goto a1
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iA {
		bS = iz
		goto w
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		bS = iz
		goto w
	}
	Fn2323(m, y)
	a = m.M
	u = 0
dK:
	if u == 0 {
		goto a2
	}
	dg = 0
	z = Fn2863(m, 19634640, dg)
	a = m.M
	if z == dg {
		bT = dg
		goto x
	}
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(z+96))) = iI
	*(*int64)(unsafe.Add(a, uint32(z+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(z+20))) = z + 32
	*(*int32)(unsafe.Add(a, uint32(z+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(z+8))) = 0
	if F == iI {
		goto a3
	}
	qJ = Fn2673(m, z, F)
	a = m.M
	if qJ == 0 {
		goto a3
	}
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iK {
		bT = iJ
		goto x
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iL
	if iL != 0 {
		bT = iJ
		goto x
	}
	Fn2323(m, z)
	a = m.M
	aa = 0
dL:
	if aa == 0 {
		goto a2
	}
	di = 0
	A = Fn2863(m, 19634640, di)
	a = m.M
	if A == di {
		bU = di
		goto y
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(A+96))) = iS
	*(*int64)(unsafe.Add(a, uint32(A+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(A+20))) = A + 32
	*(*int32)(unsafe.Add(a, uint32(A+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(A+8))) = 0
	if ij == iS {
		goto a4
	}
	qM = Fn2673(m, A, ij)
	a = m.M
	if qM == 0 {
		goto a4
	}
	iT = 0
	iU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iU {
		bU = iT
		goto y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iV
	if iV != 0 {
		bU = iT
		goto y
	}
	Fn2323(m, A)
	a = m.M
	ab = 0
dM:
	if ab == 0 {
		aY = aa
		aZ = bb
		goto a5
	}
	qP = Fn5530(m, aT, Q, u, aa, ab, in)
	a = m.M
	if qP != 0 {
		goto dN
	}
	aY = aa
	aZ = ab
a5:
	lp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lp {
		goto a6
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lq
	if lq != 0 {
		goto a6
	}
	Fn2323(m, Q)
	a = m.M
a6:
	if u == 0 {
		goto P
	}
	lr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lr {
		goto P
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ls
	if ls != 0 {
		goto P
	}
	Fn2323(m, u)
	a = m.M
P:
	if aY == 0 {
		goto Q
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lt {
		goto Q
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lu
	if lu != 0 {
		goto Q
	}
	Fn2323(m, aY)
	a = m.M
Q:
	bs = 0
	if aZ == bs {
		f = s
		g = bs
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	lv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lv {
		f = s
		g = bs
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lw
	if lw != 0 {
		f = s
		g = bs
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	Fn2323(m, aZ)
	a = m.M
	f = s
	g = bs
	h = P
	i = E
	j = t
	k = C
	l = F
	n = G
	goto a
b3:
	c0 = 19699560
	hR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if hR == 19634640 {
		goto dO
	}
	pZ = Fn2866(m, hR, 19634640)
	a = m.M
	if pZ == 0 {
		goto dP
	}
dO:
	p0 = Fn2691(m, b, c0)
	a = m.M
	c2 = p0
a7:
	if c2 < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	c3 = 19699668
	hZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if hZ == 19634640 {
		goto dQ
	}
	p9 = Fn2866(m, hZ, 19634640)
	a = m.M
	if p9 == 0 {
		goto dR
	}
dQ:
	qa = Fn2691(m, b, c3)
	a = m.M
	c5 = qa
a8:
	if c5 < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	c6 = 19699776
	h7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h7 == 19634640 {
		goto dS
	}
	qj = Fn2866(m, h7, 19634640)
	a = m.M
	if qj == 0 {
		goto dT
	}
dS:
	qk = Fn2691(m, b, c6)
	a = m.M
	c8 = qk
a9:
	if c8 < 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	goto u
b2:
	bM = Fn557(m, b, o, 112, 60, 16980072)
	a = m.M
	if bM == 0 {
		f = d
		g = 0
		h = o
		i = e
		j = r
		k = q
		l = p
		n = b
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hL {
		goto G
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hM
	if hM != 0 {
		goto G
	}
	Fn2323(m, bM)
	a = m.M
	goto G
o:
	bO = Fn557(m, p, l3, 112, 60, 16980072)
	a = m.M
	if bO != 0 {
		goto dU
	}
	f = d
	g = 0
	h = o
	i = e
	j = r
	k = q
	l = p
	n = b
	goto a
b4:
	hN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hN {
		goto o
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hO
	if hO != 0 {
		goto o
	}
	Fn2323(m, bN)
	a = m.M
	goto o
dU:
	hP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hP {
		goto u
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hQ
	if hQ != 0 {
		goto u
	}
	Fn2323(m, bO)
	a = m.M
	goto u
dP:
	hS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if hS == 19635216 {
		goto dV
	}
	p1 = Fn2866(m, hS, 19635216)
	a = m.M
	if p1 == 0 {
		goto ba
	}
dV:
	p2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if p2 != 1 {
		goto ba
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if p3 != 19635216 {
		goto R
	}
	p4 = Fn4594(m, b)
	a = m.M
	if p4 != 0 {
		goto R
	}
	p5 = Fn4594(m, c0)
	a = m.M
	if p5 == 0 {
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, _consts[7]))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+3836)))
	hV = hU + 4
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	c1 = b + -8
	*(*int32)(unsafe.Add(a, uint32(hW))) = c1
	hX = b + -4
	p6 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hW | p6&3
	hY = hT + 3824
	p7 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = p7 + 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hU
	*(*int32)(unsafe.Add(a, uint32(hV))) = c1
R:
	p8 = Fn2691(m, b, c0)
	a = m.M
	c2 = p8
	goto a7
ba:
	Fn4503(m, 16937459, 3121)
	a = m.M
	c2 = -1
	goto a7
dR:
	h0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h0 == 19635216 {
		goto dW
	}
	qb = Fn2866(m, h0, 19635216)
	a = m.M
	if qb == 0 {
		goto bb
	}
dW:
	qc = *(*int32)(unsafe.Add(a, uint32(b)))
	if qc != 1 {
		goto bb
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if qd != 19635216 {
		goto S
	}
	qe = Fn4594(m, b)
	a = m.M
	if qe != 0 {
		goto S
	}
	qf = Fn4594(m, c3)
	a = m.M
	if qf == 0 {
		goto S
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[7]))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+3836)))
	h3 = h2 + 4
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	c4 = b + -8
	*(*int32)(unsafe.Add(a, uint32(h4))) = c4
	h5 = b + -4
	qg = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h4 | qg&3
	h6 = h1 + 3824
	qh = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = qh + 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = h2
	*(*int32)(unsafe.Add(a, uint32(h3))) = c4
S:
	qi = Fn2691(m, b, c3)
	a = m.M
	c5 = qi
	goto a8
bb:
	Fn4503(m, 16937459, 3121)
	a = m.M
	c5 = -1
	goto a8
dT:
	h8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h8 == 19635216 {
		goto dX
	}
	ql = Fn2866(m, h8, 19635216)
	a = m.M
	if ql == 0 {
		goto bc
	}
dX:
	qm = *(*int32)(unsafe.Add(a, uint32(b)))
	if qm != 1 {
		goto bc
	}
	qn = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if qn != 19635216 {
		goto T
	}
	qo = Fn4594(m, b)
	a = m.M
	if qo != 0 {
		goto T
	}
	qp = Fn4594(m, c6)
	a = m.M
	if qp == 0 {
		goto T
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+3836)))
	ib = ia + 4
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	c7 = b + -8
	*(*int32)(unsafe.Add(a, uint32(ic))) = c7
	id = b + -4
	qq = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ic | qq&3
	ie = h9 + 3824
	qr = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = qr + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ia
	*(*int32)(unsafe.Add(a, uint32(ib))) = c7
T:
	qs = Fn2691(m, b, c6)
	a = m.M
	c8 = qs
	goto a9
bc:
	Fn4503(m, 16937459, 3121)
	a = m.M
	c8 = -1
	goto a9
a2:
	aY = 0
	aZ = bb
	goto a5
aY:
	if b9+-1 < 0 {
		goto dY
	}
	d2 = b9<<2 + -4
	bm = b9
dZ:
	bn = bm + -1
	ak = *(*int32)(unsafe.Add(a, uint32(H+28)))
	sv = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	kW = *(*int32)(unsafe.Add(a, uint32(sv+d2)))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(kW+60))))
	if sw&32 == 0 {
		goto d0
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(kW+28)))
	sx = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(sx+87))))
	if sy&2 != 0 {
		goto d1
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	bp = -1
z:
	if bp < 0 {
		f = U
		g = 0
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
d0:
	if 0 < bn {
		d2 = d2 + -4
		bm = bn
		goto dZ
	}
dY:
	d6 = *(*int32)(unsafe.Add(a, uint32(H+40)))
	if uint32(d6+-3) < 4 {
		goto d2
	}
	if d6 != 0 {
		k7 = d6
		goto bd
	}
d2:
	d7 = 0
	sC = m.G0
	B = sC - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d7
	bq = Fn1784(m, 5)
	a = m.M
	if bq == d7 {
		ca = d7
		goto U
	}
	sD = Fn1939(m, D, B+4, B+12, B+8)
	a = m.M
	if sD == 0 {
		goto d3
	}
d4:
	sE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	sF = Fn1790(m, sE)
	a = m.M
	switch sF + 1 {
	case 0:
		goto d5
	default:
	case 2:
		goto d6
	}
V:
	sN = Fn1939(m, D, B+4, B+12, B+8)
	a = m.M
	if sN != 0 {
		goto d4
	}
d3:
	al = 1
j:
	k5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k5 {
		ca = al
		goto U
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k6
	if k6 != 0 {
		ca = al
		goto U
	}
	Fn2323(m, bq)
	a = m.M
	ca = al
U:
	m.G0 = B + 16
	if ca != 0 {
		goto d7
	}
	f = U
	g = 0
	h = V
	i = D
	j = I
	k = v
	l = W
	n = X
	goto a
d8:
	H = bP
	kU = qt
	kV = qu
	U = s
	V = P
	D = E
	I = t
	v = C
	W = F
	X = G
	b9 = kT
	goto aY
dH:
	im = bP
	goto dI
v:
	Q = bR
	goto dJ
a0:
	is = *(*int32)(unsafe.Add(a, _consts[7]))
	it = *(*int32)(unsafe.Add(a, uint32(is+3836)))
	iu = it + 4
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	de = x + -8
	*(*int32)(unsafe.Add(a, uint32(iv))) = de
	iw = x + -4
	qE = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iv | qE&3
	ix = is + 3824
	qF = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = qF + 1
	*(*int32)(unsafe.Add(a, uint32(de))) = it
	*(*int32)(unsafe.Add(a, uint32(iu))) = de
	bR = x
	goto v
w:
	u = bS
	goto dK
a1:
	iC = *(*int32)(unsafe.Add(a, _consts[7]))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+3836)))
	iE = iD + 4
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	df = y + -8
	*(*int32)(unsafe.Add(a, uint32(iF))) = df
	iG = y + -4
	qH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iF | qH&3
	iH = iC + 3824
	qI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = qI + 1
	*(*int32)(unsafe.Add(a, uint32(df))) = iD
	*(*int32)(unsafe.Add(a, uint32(iE))) = df
	bS = y
	goto w
x:
	aa = bT
	goto dL
a3:
	iM = *(*int32)(unsafe.Add(a, _consts[7]))
	iN = *(*int32)(unsafe.Add(a, uint32(iM+3836)))
	iO = iN + 4
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	dh = z + -8
	*(*int32)(unsafe.Add(a, uint32(iP))) = dh
	iQ = z + -4
	qK = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iP | qK&3
	iR = iM + 3824
	qL = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = qL + 1
	*(*int32)(unsafe.Add(a, uint32(dh))) = iN
	*(*int32)(unsafe.Add(a, uint32(iO))) = dh
	bT = z
	goto x
y:
	ab = bU
	goto dM
a4:
	iW = *(*int32)(unsafe.Add(a, _consts[7]))
	iX = *(*int32)(unsafe.Add(a, uint32(iW+3836)))
	iY = iX + 4
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	dj = A + -8
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dj
	i0 = A + -4
	qN = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = iZ | qN&3
	i1 = iW + 3824
	qO = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = qO + 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iX
	*(*int32)(unsafe.Add(a, uint32(iY))) = dj
	bU = A
	goto y
dN:
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i2 {
		goto be
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i3
	if i3 != 0 {
		goto be
	}
	Fn2323(m, Q)
	a = m.M
be:
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i4 {
		goto bf
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i5
	if i5 != 0 {
		goto bf
	}
	Fn2323(m, aa)
	a = m.M
bf:
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i6 {
		goto bg
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i7
	if i7 != 0 {
		goto bg
	}
	Fn2323(m, ab)
	a = m.M
bg:
	if dc == 0 {
		goto bh
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = i8
	bc = aT + 12
	qQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	qR = Fn1938(m, qQ, s+68, s+76, s+72, i8)
	a = m.M
	if qR == 0 {
		goto W
	}
	dk = 0
	bV = aT + 28
	ac = ab
	ax = dk
	ad = dk
	ae = dk
d9:
	qS = *(*int32)(unsafe.Add(a, uint32(s)+72))
	qT = m.G0
	bW = qT - 16
	m.G0 = bW
	aU = Fn1789(m, qS, bW+12)
	a = m.M
	qU = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if qU == 0 {
		goto ea
	}
	qV = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, qV, 16876685)
	a = m.M
ea:
	m.G0 = bW + 16
	if aU != -1 {
		goto eb
	}
	i9 = 0
	qW = *(*int32)(unsafe.Add(a, _consts[3]))
	ja = *(*int32)(unsafe.Add(a, uint32(qW+88)))
	if ja == i9 {
		jb = i9
		goto ec
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ja+4)))
	jb = qX
ec:
	if jb == 0 {
		aD = ac
		ah = ax
		ai = ad
		aj = ae
		goto e
	}
b:
	d1 = 0
	kL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kL {
		f = s
		g = d1
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kM
	if kM != 0 {
		f = s
		g = d1
		h = P
		i = E
		j = t
		k = C
		l = F
		n = G
		goto a
	}
	Fn2323(m, u)
	a = m.M
	f = s
	g = d1
	h = P
	i = E
	j = t
	k = C
	l = F
	n = G
	goto a
bh:
	b8 = Fn557(m, C, u, 112, 60, 16980072)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kN {
		goto bi
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kO
	if kO != 0 {
		goto bi
	}
	Fn2323(m, u)
	a = m.M
bi:
	if b8 != 0 {
		goto ed
	}
	f = s
	g = 0
	h = P
	i = E
	j = t
	k = C
	l = F
	n = G
	goto a
W:
	st = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	su = st | 32
	*(*uint16)(unsafe.Add(a, uint32(da))) = uint16(su)
	goto bh
ee:
	if ah == 0 {
		goto ef
	}
	sn = *(*int32)(unsafe.Add(a, uint32(bc)))
	bj = Fn3310(m, 16941146)
	a = m.M
	if bj != 0 {
		goto eg
	}
	kE = -1
eh:
	if kE < 0 {
		goto b
	}
ef:
	if ai == 0 {
		goto ei
	}
	sp = *(*int32)(unsafe.Add(a, uint32(bc)))
	bk = Fn3310(m, 16940798)
	a = m.M
	if bk != 0 {
		goto ej
	}
	kH = -1
ek:
	if kH < 0 {
		goto b
	}
ei:
	if aj == 0 {
		goto W
	}
	sr = *(*int32)(unsafe.Add(a, uint32(bc)))
	bl = Fn3310(m, 16941230)
	a = m.M
	if bl != 0 {
		goto el
	}
	kK = -1
em:
	if -1 < kK {
		goto W
	}
	goto b
e:
	sl = *(*int32)(unsafe.Add(a, uint32(bc)))
	sm = Fn1938(m, sl, s+68, s+76, s+72, 0)
	a = m.M
	if sm != 0 {
		ac = aD
		ax = ah
		ad = ai
		ae = aj
		goto d9
	}
	goto ee
eb:
	if aU&4 != 0 {
		aD = ac
		ah = ax
		ai = ad
		aj = ae
		goto e
	}
	dl = int32(uint32(aU)>>12) & 15
	if aU&2048 != 0 {
		goto en
	}
	if dl != 5 {
		goto eo
	}
en:
	dm = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jc = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if jc == 19634640 {
		goto ep
	}
	qY = Fn2866(m, jc, 19634640)
	a = m.M
	if qY == 0 {
		goto eq
	}
ep:
	qZ = Fn2691(m, t, dm)
	a = m.M
	do = qZ
bj:
	if do < 0 {
		goto b
	}
eo:
	dp = bP + 12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+76))
	q8 = m.G0
	ay = q8 - 16
	m.G0 = ay
	dr = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	if dr == 19614240 {
		goto X
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dr+84)))
	if q9&536870912 != 0 {
		goto X
	}
	ra = Fn2866(m, dr, 19614240)
	a = m.M
	if ra != 0 {
		goto X
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	af = 0
k:
	m.G0 = ay + 16
	if af != 0 {
		goto er
	}
	ju = 0
	ri = *(*int32)(unsafe.Add(a, _consts[3]))
	jv = *(*int32)(unsafe.Add(a, uint32(ri+88)))
	if jv == ju {
		jw = ju
		goto es
	}
	rj = *(*int32)(unsafe.Add(a, uint32(jv+4)))
	jw = rj
es:
	if jw != 0 {
		goto b
	}
er:
	if dl != 4 {
		aX = dl
		ag = ac
		R = ax
		S = ad
		T = ae
		goto l
	}
	jx = 4
	rk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if rk != 1 {
		aX = jx
		ag = ac
		R = ax
		S = ad
		T = ae
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jy = 16941146
	ds = 0
	jz = *(*int32)(unsafe.Add(a, uint32(bY+16)))
	if jz&64 == ds {
		dt = ds
		goto bk
	}
	rl = Fn9540(m, jy)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	if rl != jA {
		dt = ds
		goto bk
	}
	if jz&32 == 0 {
		goto et
	}
	jB = bY + 20
eu:
	rn = Fn9530(m, jB, jy, jA)
	a = m.M
	dt = base.B2i32(rn == 0)
bk:
	if dt != 0 {
		goto bl
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jC = 16940798
	du = 0
	jD = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	if jD&64 == du {
		dv = du
		goto bm
	}
	ro = Fn9540(m, jC)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	if ro != jE {
		dv = du
		goto bm
	}
	if jD&32 == 0 {
		goto ev
	}
	jF = bZ + 20
ew:
	rq = Fn9530(m, jF, jC, jE)
	a = m.M
	dv = base.B2i32(rq == 0)
bm:
	if dv != 0 {
		goto bl
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jG = 16941230
	dw = 0
	jH = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	if jH&64 == dw {
		dx = dw
		goto bn
	}
	rr = Fn9540(m, jG)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	if rr != jI {
		dx = dw
		goto bn
	}
	if jH&32 == 0 {
		goto ex
	}
	jJ = b0 + 20
ey:
	rt = Fn9530(m, jJ, jG, jI)
	a = m.M
	dx = base.B2i32(rt == 0)
bn:
	if dx == 0 {
		aX = jx
		ag = ac
		R = ax
		S = ad
		T = ae
		goto l
	}
bl:
	jK = *(*int32)(unsafe.Add(a, uint32(bV)))
	ru = *(*int32)(unsafe.Add(a, uint32(jK+8)))
	if ru < 1 {
		dC = ac
		goto Y
	}
	rv = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jL = 0
	jM = jK
	dy = jL
	jN = ac
	jO = jL
ez:
	dz = 12
	rw = *(*int32)(unsafe.Add(a, uint32(jM+dz)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw+dy)))
	jP = 0
	ry = m.G0
	be = ry - 16
	m.G0 = be
	rz = *(*int32)(unsafe.Add(a, uint32(rx+dz)))
	rA = Fn1954(m, rz, rv, be+dz)
	a = m.M
	if rA < jP {
		goto bo
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if jQ == 0 {
		jU = jP
		goto bp
	}
	jR = Fn1790(m, jQ)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(be)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jS {
		goto bq
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jT
	if jT != 0 {
		goto bq
	}
	Fn2323(m, dA)
	a = m.M
bq:
	if -1 < jR {
		jU = jR
		goto bp
	}
	rB = Fn4469(m)
	a = m.M
	if rB != 0 {
		goto bo
	}
	rC = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, rC, 16868393)
	a = m.M
bo:
	bf = -1
eA:
	m.G0 = be + 16
	rD = base.B2i32(bf != 4)
	if bf != 4 {
		goto eB
	}
	dB = 1
eC:
	jV = -1
	if jV < bf {
		goto eD
	}
	aW = jV
eE:
	if bf < 0 {
		goto br
	}
	if rD == 0 {
		goto br
	}
	jW = jO + 1
	jX = *(*int32)(unsafe.Add(a, uint32(bV)))
	rE = *(*int32)(unsafe.Add(a, uint32(jX+8)))
	if rE <= jW {
		dC = aW
		goto Y
	}
	jM = jX
	dy = dy + 4
	jN = aW
	jO = jW
	goto ez
eq:
	jd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if jd == 19635216 {
		goto eF
	}
	q0 = Fn2866(m, jd, 19635216)
	a = m.M
	if q0 == 0 {
		goto bs
	}
eF:
	q1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if q1 != 1 {
		goto bs
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if q2 != 19635216 {
		goto Z
	}
	q3 = Fn4594(m, t)
	a = m.M
	if q3 != 0 {
		goto Z
	}
	q4 = Fn4594(m, dm)
	a = m.M
	if q4 == 0 {
		goto Z
	}
	je = *(*int32)(unsafe.Add(a, _consts[7]))
	jf = *(*int32)(unsafe.Add(a, uint32(je+3836)))
	jg = jf + 4
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	dn = t + -8
	*(*int32)(unsafe.Add(a, uint32(jh))) = dn
	ji = t + -4
	q5 = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jh | q5&3
	jj = je + 3824
	q6 = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = q6 + 1
	*(*int32)(unsafe.Add(a, uint32(dn))) = jf
	*(*int32)(unsafe.Add(a, uint32(jg))) = dn
Z:
	q7 = Fn2691(m, t, dm)
	a = m.M
	do = q7
	goto bj
bs:
	Fn4503(m, 16937459, 3121)
	a = m.M
	do = -1
	goto bj
X:
	rb = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if rb != 19646544 {
		goto eG
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	if jk != -1 {
		jt = jk
		goto bt
	}
eG:
	jl = Fn2347(m, bd)
	a = m.M
	if jl != -1 {
		jt = jl
		goto bt
	}
	bX = 0
	aV = Fn4477(m)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	jm = *(*int32)(unsafe.Add(a, _consts[16]))
	if rc == jm {
		goto eH
	}
	Fn4456(m, aV)
	a = m.M
	af = bX
	goto k
bt:
	rg = Fn1934(m, dq, bd, jt, ay+12)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	af = rh
	goto k
eH:
	jn = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	if jn != 19614240 {
		goto eI
	}
	jp = 17017318
	jq = jm
eJ:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bd
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aV
	rf = Fn4454(m, jq, jp, ay)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jr {
		af = bX
		goto k
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = js
	if js != 0 {
		af = bX
		goto k
	}
	Fn2323(m, aV)
	a = m.M
	af = bX
	goto k
eI:
	rd = Fn2866(m, jn, 19614240)
	a = m.M
	if rd != 0 {
		goto eK
	}
	jo = 17017359
eL:
	re = *(*int32)(unsafe.Add(a, _consts[16]))
	jp = jo
	jq = re
	goto eJ
eK:
	jo = 17017318
	goto eL
l:
	if af != 0 {
		goto eM
	}
	az = Fn1784(m, aU&4091)
	a = m.M
	if az == 0 {
		goto b
	}
	kb = *(*int32)(unsafe.Add(a, uint32(dp)))
	dH = *(*int32)(unsafe.Add(a, uint32(s)+76))
	dI = *(*int32)(unsafe.Add(a, uint32(kb+4)))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(dI+87))))
	if rO&32 != 0 {
		goto eN
	}
	if dI == 19614240 {
		goto eO
	}
	rP = Fn2866(m, dI, 19614240)
	a = m.M
	if rP == 0 {
		goto eP
	}
eO:
	rQ = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, rQ, 16789825)
	a = m.M
	dJ = -1
bu:
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		dL = dK
		goto bv
	}
	b4 = dK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b4
	if b4 != 0 {
		dL = b4
		goto bv
	}
	Fn2323(m, az)
	a = m.M
	dL = b4
bv:
	if dJ < 0 {
		goto b
	}
	aA = Fn1784(m, aX)
	a = m.M
	if aA == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)+76))
	dN = *(*int32)(unsafe.Add(a, uint32(E+4)))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(dN+87))))
	if rS&32 != 0 {
		goto eQ
	}
	if dN == 19614240 {
		goto eR
	}
	rT = Fn2866(m, dN, 19614240)
	a = m.M
	if rT == 0 {
		goto eS
	}
eR:
	rU = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, rU, 16789825)
	a = m.M
	dO = -1
bw:
	kg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kg {
		goto bx
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kh
	if kh != 0 {
		goto bx
	}
	Fn2323(m, aA)
	a = m.M
bx:
	if -1 < dO {
		aD = dL
		ah = R
		ai = S
		aj = T
		goto e
	}
	goto b
et:
	rm = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	jB = rm
	goto eu
ev:
	rp = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	jF = rp
	goto ew
ex:
	rs = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	jJ = rs
	goto ey
by:
	j0 = 3
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+76))
	j1 = 16941146
	dE = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	if j2&64 == dE {
		dF = dE
		goto bz
	}
	rI = Fn9540(m, j1)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	if rI != j3 {
		dF = dE
		goto bz
	}
	if j2&32 == 0 {
		goto eT
	}
	j4 = b1 + 20
eU:
	rK = Fn9530(m, j4, j1, j3)
	a = m.M
	dF = base.B2i32(rK == 0)
bz:
	if dF == 0 {
		goto eV
	}
	aX = j0
	ag = dD
	R = 1
	S = ad
	T = ae
	goto l
Y:
	rF = *(*int32)(unsafe.Add(a, uint32(s)+76))
	jY = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if jY == 19634640 {
		goto bA
	}
	rG = Fn2866(m, jY, 19634640)
	a = m.M
	if rG != 0 {
		goto bA
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	jZ = -1
eW:
	if jZ < 0 {
		goto b
	}
	dD = dC
	goto by
br:
	if aW < 0 {
		goto b
	}
	if dB != 0 {
		dD = aW
		goto by
	}
	dC = aW
	goto Y
bp:
	bf = int32(uint32(jU)>>12) & 15
	goto eA
eB:
	dB = jN
	goto eC
eD:
	aW = dB
	goto eE
bA:
	rH = Fn2689(m, u, rF)
	a = m.M
	jZ = rH
	goto eW
eV:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+76))
	j5 = 16941230
	dG = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(b2+16)))
	if j6&64 == dG {
		b3 = dG
		goto bB
	}
	rL = Fn9540(m, j5)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	if rL != j7 {
		b3 = dG
		goto bB
	}
	if j6&32 == 0 {
		goto eX
	}
	j8 = b2 + 20
eY:
	rN = Fn9530(m, j8, j5, j7)
	a = m.M
	b3 = base.B2i32(rN == 0)
bB:
	if b3 != 0 {
		goto eZ
	}
	j9 = 1
e0:
	if b3 != 0 {
		goto e1
	}
	ka = ae
e2:
	aX = j0
	ag = dD
	R = ax
	S = j9
	T = ka
	goto l
eT:
	rJ = *(*int32)(unsafe.Add(a, uint32(b1+28)))
	j4 = rJ
	goto eU
eX:
	rM = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	j8 = rM
	goto eY
eZ:
	j9 = ad
	goto e0
e1:
	ka = 1
	goto e2
eM:
	rW = m.G0
	b5 = rW - 16
	m.G0 = b5
	bg = Fn1789(m, af, b5+12)
	a = m.M
	rX = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if rX == 0 {
		goto e3
	}
	rY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, rY, 16876685)
	a = m.M
e3:
	m.G0 = b5 + 16
	if bg != -1 {
		goto e4
	}
	ki = 0
	rZ = *(*int32)(unsafe.Add(a, _consts[3]))
	kj = *(*int32)(unsafe.Add(a, uint32(rZ+88)))
	if kj == ki {
		kk = ki
		goto e5
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(kj+4)))
	kk = r0
e5:
	if kk != 0 {
		goto b
	}
e4:
	if aX != 4 {
		aC = ag
		goto A
	}
	if bg&16 != 0 {
		aC = ag
		goto A
	}
	if aU&16 == 0 {
		aC = ag
		goto A
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if r1 == 1 {
		aC = ag
		goto A
	}
	aB = Fn1784(m, bg|16)
	a = m.M
	if aB == 0 {
		goto b
	}
	kl = *(*int32)(unsafe.Add(a, uint32(dp)))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+76))
	dQ = *(*int32)(unsafe.Add(a, uint32(kl+4)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+87))))
	if r2&32 != 0 {
		goto e6
	}
	if dQ == 19614240 {
		goto e7
	}
	r3 = Fn2866(m, dQ, 19614240)
	a = m.M
	if r3 == 0 {
		goto e8
	}
e7:
	r4 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, r4, 16789825)
	a = m.M
	dR = -1
bC:
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dS {
		dT = dS
		goto bD
	}
	b6 = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6
	if b6 != 0 {
		dT = b6
		goto bD
	}
	Fn2323(m, aB)
	a = m.M
	dT = b6
bD:
	if dR < 0 {
		goto b
	}
	aC = dT
A:
	if bg&134 == 0 {
		aD = aC
		ah = R
		ai = S
		aj = T
		goto e
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if r6 == 1 {
		aD = aC
		ah = R
		ai = S
		aj = T
		goto e
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bV)))
	r7 = *(*int32)(unsafe.Add(a, uint32(ko+8)))
	if r7 < 1 {
		d0 = aC
		goto aa
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(s)+76))
	kp = 0
	dU = kp
	kq = ko
	kr = bg
	b7 = kp
e9:
	dV = 12
	r9 = *(*int32)(unsafe.Add(a, uint32(kq+dV)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9+dU)))
	ks = 0
	sb = m.G0
	bh = sb - 16
	m.G0 = bh
	sc = *(*int32)(unsafe.Add(a, uint32(sa+dV)))
	sd = Fn1954(m, sc, r8, bh+dV)
	a = m.M
	if sd < ks {
		goto bE
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if kt == 0 {
		kx = ks
		goto bF
	}
	ku = Fn1790(m, kt)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < kv {
		goto bG
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = kw
	if kw != 0 {
		goto bG
	}
	Fn2323(m, dW)
	a = m.M
bG:
	if -1 < ku {
		kx = ku
		goto bF
	}
	se = Fn4469(m)
	a = m.M
	if se != 0 {
		goto bE
	}
	sf = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, sf, 16868393)
	a = m.M
bE:
	bi = -1
fa:
	m.G0 = bh + 16
	sg = base.B2i32(bi != 4)
	if bi != 4 {
		goto fb
	}
	dX = 1
fc:
	ky = -1
	if ky < bi {
		goto fd
	}
	dY = ky
fe:
	if bi < 0 {
		goto bH
	}
	if sg == 0 {
		goto bH
	}
	dZ = b7 + 1
	kz = *(*int32)(unsafe.Add(a, uint32(bV)))
	sh = *(*int32)(unsafe.Add(a, uint32(kz+8)))
	if sh <= dZ {
		d0 = dZ
		goto aa
	}
	dU = dU + 4
	kq = kz
	kr = dY
	b7 = dZ
	goto e9
eN:
	kc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kc {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = kc + 1
ff:
	kd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kd {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = kd + 1
fg:
	rR = Fn1946(m, kb, dH, az)
	a = m.M
	dJ = rR
	goto bu
eP:
	Fn4503(m, 16937485, 2799)
	a = m.M
	dJ = -1
	goto bu
eQ:
	ke = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ke {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ke + 1
fh:
	kf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kf {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kf + 1
fi:
	rV = Fn1946(m, E, dM, aA)
	a = m.M
	dO = rV
	goto bw
eS:
	Fn4503(m, 16937485, 2799)
	a = m.M
	dO = -1
	goto bw
e6:
	km = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < km {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = km + 1
fj:
	kn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kn {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = kn + 1
fk:
	r5 = Fn1946(m, kl, dP, aB)
	a = m.M
	dR = r5
	goto bC
e8:
	Fn4503(m, 16937485, 2799)
	a = m.M
	dR = -1
	goto bC
aa:
	si = *(*int32)(unsafe.Add(a, uint32(s)+76))
	kA = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if kA == 19634640 {
		goto bI
	}
	sj = Fn2866(m, kA, 19634640)
	a = m.M
	if sj != 0 {
		goto bI
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	kB = -1
fl:
	if kB < 0 {
		goto b
	}
	aD = d0
	ah = R
	ai = S
	aj = T
	goto e
bH:
	if dY < 0 {
		goto b
	}
	if dX != 0 {
		aD = b7
		ah = R
		ai = S
		aj = T
		goto e
	}
	d0 = b7
	goto aa
bF:
	bi = int32(uint32(kx)>>12) & 15
	goto fa
fb:
	dX = kr
	goto fc
fd:
	dY = dX
	goto fe
bI:
	sk = Fn2689(m, u, si)
	a = m.M
	kB = sk
	goto fl
eg:
	so = Fn1969(m, sn, bj)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kC {
		goto bJ
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kD
	if kD != 0 {
		goto bJ
	}
	Fn2323(m, bj)
	a = m.M
bJ:
	kE = so
	goto eh
ej:
	sq = Fn1969(m, sp, bk)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kF {
		goto bK
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kG
	if kG != 0 {
		goto bK
	}
	Fn2323(m, bk)
	a = m.M
bK:
	kH = sq
	goto ek
el:
	ss = Fn1969(m, sr, bl)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kI {
		goto bL
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kJ
	if kJ != 0 {
		goto bL
	}
	Fn2323(m, bl)
	a = m.M
bL:
	kK = ss
	goto em
ed:
	kP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kP {
		goto bM
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kQ
	if kQ != 0 {
		goto bM
	}
	Fn2323(m, b8)
	a = m.M
bM:
	kR = c9 + 1
	kS = *(*int32)(unsafe.Add(a, uint32(qw)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS+8)))
	if kR < kT {
		ik = kS
		c9 = kR
		goto dF
	}
	goto d8
d1:
	if ak != d3 {
		goto fm
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	bo = Fn1703(m, ak, 0, sz)
	a = m.M
	if bo != 0 {
		goto fn
	}
	bp = -1
	goto z
ab:
	bp = d5
	goto z
fm:
	if d3 != 0 {
		goto fo
	}
	sA = Fn1708(m, ak, bn, bm, 0)
	a = m.M
	bp = sA
	goto z
fn:
	d4 = Fn1708(m, ak, bn, bm, bo)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kX {
		d5 = d4
		goto ab
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kY
	if kY != 0 {
		d5 = d4
		goto ab
	}
	Fn2323(m, bo)
	a = m.M
	bp = d4
	goto z
fo:
	sB = Fn1708(m, ak, bn, bm, d3)
	a = m.M
	d5 = sB
	goto ab
bd:
	if k7 == 1 {
		goto fp
	}
	sP = *(*int32)(unsafe.Add(a, uint32(H+12)))
	lk = sP
fq:
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(H+60))))
	ll = int32(uint32(sX)>>7) & 1
	lm = lk
fr:
	d8 = 0
	sY = Fn5566(m, lm, D, kU, v, I, ll)
	a = m.M
	if sY == d8 {
		f = U
		g = d8
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	cb = Fn557(m, kV, v, 112, 60, 16980072)
	a = m.M
	if cb == 0 {
		f = U
		g = d8
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	d9 = 1
	ln = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ln {
		f = U
		g = d9
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = lo
	if lo != 0 {
		f = U
		g = d9
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	Fn2323(m, cb)
	a = m.M
	f = U
	g = d9
	h = V
	i = D
	j = I
	k = v
	l = W
	n = X
	goto a
d7:
	sO = *(*int32)(unsafe.Add(a, uint32(H+40)))
	k7 = sO
	goto bd
d6:
	kZ = 0
	sH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k0 = Fn2687(m, v, sH)
	a = m.M
	if k0 < kZ {
		al = kZ
		goto j
	}
	if k0 != 0 {
		goto fs
	}
	k1 = 0
	sI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k2 = Fn2687(m, I, sI)
	a = m.M
	if k2 < k1 {
		al = k1
		goto j
	}
	if k2 == 0 {
		goto V
	}
fs:
	k3 = 0
	sJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	sK = Fn1964(m, D, sJ, bq)
	a = m.M
	if sK < k3 {
		al = k3
		goto j
	}
	k4 = 0
	sL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	sM = Fn2688(m, v, sL)
	a = m.M
	if sM < k4 {
		al = k4
		goto j
	}
	goto V
d5:
	sG = Fn4469(m)
	a = m.M
	if sG == 0 {
		goto V
	}
	al = 0
	goto j
fp:
	k8 = 0
	k9 = Fn2688(m, v, 19699560)
	a = m.M
	if k9 < k8 {
		br = k8
		goto B
	}
	if k9 == 0 {
		goto ft
	}
	la = H + 60
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(la))))
	sR = sQ | 8
	*(*uint16)(unsafe.Add(a, uint32(la))) = uint16(sR)
ft:
	lb = 0
	lc = Fn2688(m, v, 19699668)
	a = m.M
	if lc < lb {
		br = lb
		goto B
	}
	if lc == 0 {
		goto fu
	}
	ld = H + 60
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(ld))))
	sT = sS | 16
	*(*uint16)(unsafe.Add(a, uint32(ld))) = uint16(sT)
fu:
	le = 0
	lf = Fn2688(m, v, 19699776)
	a = m.M
	if lf < le {
		br = le
		goto B
	}
	lg = 1
	if lf == 0 {
		br = lg
		goto B
	}
	lh = H + 60
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	sV = sU | 1024
	*(*uint16)(unsafe.Add(a, uint32(lh))) = uint16(sV)
	br = lg
B:
	if br == 0 {
		f = U
		g = 0
		h = V
		i = D
		j = I
		k = v
		l = W
		n = X
		goto a
	}
	li = 1
	lj = *(*int32)(unsafe.Add(a, uint32(H+12)))
	sW = *(*int32)(unsafe.Add(a, uint32(H+40)))
	if sW == li {
		ll = li
		lm = lj
		goto fr
	}
	lk = lj
	goto fq
}
func Fn9578(m *base.Module, l0 int32) int32 {
	a := m.M
	var eQ, at, bQ, bR, bS, bT, bU, bV, eR, bW, aL, k, bX, bY, bZ, b0 int32
	var b1, eS, eT, b2, A, P, o, b3, au, av, b4, b5, ac, b6, aw, aM int32
	var b7, eU, B, b8, b9, ad, ca, ae, aN, cb, aO, aP, cc, aQ, cd, ax int32
	var ce, eV, aR, eW, eX, aS, aT, eY, aU, u, g, cf, cg, ay, eZ, az int32
	var e0, ch, ci, af, aA, cj, ck, cl, cm, cn, C, ag, aV, ah, co, cp int32
	var cq, p, e1, D, cr, cs, ai, ct, cu, cv, cw, cx, E, aW, aX, aY int32
	var cy, e2, aZ, a0, a1, a2, a3, cz, a4, a5, a6, a7, a8, cA, cB, e3 int32
	var a9, ba, cC, cD, cE, aj, ak, cF, e4, aB, e5, cG, e6, bb, bc, bd int32
	var j, h, e7, al, aC, cH, cI, cJ, cK, cL, F, am, be, an, cM, cN int32
	var d, ao, Q, aD, cO, cP, e8, cQ, cR, cS, e9, bf, cT, cU, fa, fb int32
	var fc, fd, bg, cV, bh, cW, cX, cY, cZ, z, fe, c0, c1, c2, ff, fg int32
	var R, c3, fh, c4, S, fi, c5, c6, x, fj, c7, c8, c9, da, db, dc int32
	var aE, G, dd, de, df, T, fk, fl, U, H, fm, dg, V, dh, di, dj int32
	var bi, aF, dk, dl, fn, fo, fp, dm, dn, do, W, bj, dp, l, f, fq int32
	var fr, bk, fs, ft, c, X, dq, dr, ds, fu, dt, fv, fw, n, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, fx, fy, fz, dD, dE, fA, fB, dF, dG int32
	var fC, fD, I, bl, dH, fE, aG, dI, fF, aH, fG, dJ, dK, dL, dM, dN int32
	var dO, v, fH, fI, bm, dP, fJ, y, bn, dQ, dR, dS, fK, bo, dT, dU int32
	var Y, bp, dV, dW, dX, fL, bq, J, fM, dY, dZ, d0, br, bs, bt, bu int32
	var d1, fN, bv, d2, d3, fO, fP, d4, d5, bw, i, b, aI, fQ, fR, fS int32
	var d6, fT, fU, fV, aJ, ap, d7, K, bx, fW, fX, aq, d8, d9, ea, eb int32
	var ec, L, ar, by, as, ed, ee, q, ef, eg, fY, fZ, f0, f1, bz, bA int32
	var eh, f2, r, ei, ej, bB, ek, el, em, f3, bC, en, eo, Z, bD, ep int32
	var eq, er, f4, bE, N, f5, es, et, eu, s, ev, ew, f6, ex, f7, bF int32
	var bG, aa, ey, ez, f8, e, bH, eA, eB, eC, f9, bI, eD, eE, ab, bJ int32
	var eF, eG, ga, O, bK, gb, eH, eI, eJ, t, eK, eL, gc, gd, bL, bM int32
	var eM, eN, ge, bN, bO, eO, aK, eP, gf, bP, gg, w int32
	var gh, gi int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eR, eS, eW, e0, e5, e9, fa, fo, fq, fx, fA, fN, fR, fU, fW, fZ
	_ = gg
	eQ = m.G0
	at = eQ - 16
	m.G0 = at
	bQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if bQ != 0 {
		A = bQ
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, _consts[47]))
	if bR != 0 {
		bV = bR
		goto M
	}
	bS = 0
	bT = 65536
	*(*int32)(unsafe.Add(a, _consts[48])) = bT
	*(*int64)(unsafe.Add(a, _consts[49])) = -1
	*(*int32)(unsafe.Add(a, _consts[50])) = bT
	bU = (at+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[47])) = bU
	*(*int32)(unsafe.Add(a, _consts[51])) = bS
	*(*int32)(unsafe.Add(a, _consts[52])) = bS
	bV = bU
M:
	eR = 0
	bW = 19954320
	*(*int32)(unsafe.Add(a, _consts[53])) = bW
	*(*int32)(unsafe.Add(a, _consts[54])) = bW
	*(*int32)(unsafe.Add(a, _consts[55])) = bV
	*(*int32)(unsafe.Add(a, _consts[56])) = -1
	aL = 21988720
	*(*int32)(unsafe.Add(a, _consts[57])) = aL
	*(*int32)(unsafe.Add(a, _consts[58])) = aL
	*(*int32)(unsafe.Add(a, _consts[59])) = aL
	k = -256
N:
	bX = k + 19954120
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))) = bX
	bY = k + 19954112
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61]))) = bY
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62]))) = bY
	bZ = k + 19954128
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64]))) = bX
	b0 = k + 19954136
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65]))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67]))) = b0
	b1 = k + 32
	if b1 != 0 {
		k = b1
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 56
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = eT
	b2 = 19954328
	*(*int32)(unsafe.Add(a, _consts[46])) = b2
	*(*int32)(unsafe.Add(a, _consts[71])) = 21988656
	*(*int32)(unsafe.Add(a, _consts[72])) = 21988657
	A = b2
L:
	if 236 < uint32(l0) {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(l0) < 11 {
		goto P
	}
	o = (l0 + 19) & 496
Q:
	b3 = 3
	au = int32(uint32(o) >> (uint(b3) % 32))
	av = int32(uint32(P) >> (uint(au) % 32))
	if av&b3 == 0 {
		goto R
	}
	b4 = 1
	b5 = av&b4 | au ^ b4
	ac = b5 << 3
	b6 = ac + 19953856
	aw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	aM = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if b6 != aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = P & base.I32_rotl(int32(-2), b5)
T:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ac | 3
	b7 = aw + ac
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = eU | 1
	w = aw + 8
a:
	m.G0 = at + 16
	return w
l:
	if af == 0 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eL = eK << 2
	gc = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[61])))
	if g != gc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[61]))) = t
	if t != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = aS & base.I32_rotl(int32(-2), eK)
h:
	if 15 < uint32(u) {
		goto V
	}
	eM = u | o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eM | 3
	eN = g + eM
	ge = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = ge | 1
W:
	w = g + 8
	goto a
m:
	if al == 0 {
		aa = D
		goto i
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ew = ev << 2
	f6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[61])))
	if h != f6 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[61]))) = s
	if s != 0 {
		goto p
	}
	ex = D & base.I32_rotl(int32(-2), ev)
	*(*int32)(unsafe.Add(a, _consts[75])) = ex
	aa = ex
i:
	if 15 < uint32(j) {
		goto Y
	}
	ey = j | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ey | 3
	ez = h + ey
	f8 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = f8 | 1
j:
	w = h + 8
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	fP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fP + l
	d4 = -8
	d5 = 15
	bw = f + (d4-f)&d5
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = d | 3
	i = bl + (d4-bl)&d5
	b = bw + d
	aI = i - b
	fQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if i != fQ {
		goto aa
	}
	fR = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	fS = *(*int32)(unsafe.Add(a, _consts[71]))
	d6 = fS + aI
	*(*int32)(unsafe.Add(a, _consts[71])) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6 | 1
g:
	w = bw + 8
	goto a
d:
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = 48
	w = fO
	goto a
e:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[59]))
	bk = fr + l
	*(*int32)(unsafe.Add(a, _consts[59])) = bk
	fs = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(bk) <= uint32(fs) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = bk
ab:
	ft = 0
	c = *(*int32)(unsafe.Add(a, _consts[46]))
	if c == ft {
		goto ac
	}
	X = 19954264
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(X)))
	dr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if f == dq+dr {
		goto ae
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if ds != 0 {
		X = ds
		goto ad
	}
n:
	fD = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(fD) <= uint32(f) {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = f
af:
	I = 19954264
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if bl == f+l {
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if dH != 0 {
		I = dH
		goto ag
	}
ai:
	aG = 19954264
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(c) < uint32(dI) {
		goto ak
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = dI + fF
	if uint32(c) < uint32(aH) {
		goto al
	}
ak:
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aG = fG
	goto aj
q:
	if 2147483646 < uint32(z) {
		goto d
	}
	if z != 0 {
		goto am
	}
	W = base.MemorySize(m) * 65536
r:
	bj = base.MemorySize(m) * 65536
	if W == -1 {
		goto d
	}
	if bj == -1 {
		goto d
	}
	if uint32(bj) <= uint32(W) {
		goto d
	}
	dp = bj - W
	if uint32(dp) <= uint32(d+56) {
		goto d
	}
	l = dp
	f = W
	goto e
b:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = fp | 4
	goto q
an:
	if T != -1 {
		l = G
		f = T
		goto e
	}
	goto b
ao:
	s = 0
	goto m
ap:
	t = 0
	goto l
c:
	ao = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(ao) < uint32(d) {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, _consts[78]))
	aD = ao - d
	if uint32(aD) < 16 {
		goto ar
	}
	cO = Q + d
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aD | 1
	*(*int32)(unsafe.Add(a, uint32(Q+ao))) = aD
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d | 3
	cR = aD
	cS = cO
as:
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = cR
	*(*int32)(unsafe.Add(a, _consts[78])) = cS
	w = Q + 8
	goto a
O:
	if 4294967231 < uint32(l0) {
		d = -1
		goto c
	}
	cq = l0 + 19
	p = cq & -16
	e1 = 0
	D = *(*int32)(unsafe.Add(a, _consts[75]))
	if D == e1 {
		d = p
		goto c
	}
	if 16777196 < uint32(l0) {
		ai = 31
		goto at
	}
	cr = base.I32_clz(int32(uint32(cq) >> 8))
	cs = 1
	ai = int32(uint32(p)>>(uint(38-cr)%32))&cs - cr<<(uint(cs)%32) + 62
at:
	ct = 0 - p
	cu = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[61])))
	if cu != 0 {
		goto au
	}
	cv = 0
	a5 = cv
	a6 = ct
	a7 = cv
av:
	if a5|a7 != 0 {
		a9 = a5
		ba = a7
		goto aw
	}
	a8 = 0
	cA = int32(2) << (uint(ai) % 32)
	cB = int32(int64(cA)|int64(a8-cA)) & D
	if cB == a8 {
		d = p
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cB)<<2)+uint32(_consts[61])))
	a9 = e3
	ba = a8
aw:
	if a9 == 0 {
		j = a6
		h = ba
		goto ax
	}
	cC = a9
	cD = a6
	cE = ba
ay:
	aj = cC
	ak = cD
	cF = cE
az:
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aB = e4&-8 - p
	e5 = base.B2i32(uint32(aB) < uint32(ak))
	cG = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if cG != 0 {
		bb = cG
		goto aA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bb = e6
aA:
	if uint32(aB) < uint32(ak) {
		goto aB
	}
	bc = ak
aC:
	if uint32(aB) < uint32(ak) {
		goto aD
	}
	bd = cF
aE:
	if bb != 0 {
		aj = bb
		ak = bc
		cF = bd
		goto az
	}
	j = bc
	h = bd
ax:
	if h == 0 {
		d = p
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(e7-p) <= uint32(j) {
		d = p
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aC == h {
		goto aF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cH
	s = aC
	goto m
R:
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(o) <= uint32(B) {
		d = o
		goto c
	}
	if av == 0 {
		goto aG
	}
	b8 = int32(2) << (uint(au) % 32)
	b9 = base.I32_ctz(av << (uint(au) % 32) & int32(int64(b8)|int64(0-b8)))
	ad = b9 << 3
	ca = ad + 19953856
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[74])))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if ca != aN {
		goto aH
	}
	cb = P & base.I32_rotl(int32(-2), b9)
	*(*int32)(unsafe.Add(a, _consts[73])) = cb
	aO = cb
aI:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = o | 3
	aP = ad - o
	*(*int32)(unsafe.Add(a, uint32(ae+ad))) = aP
	cc = ae + o
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aP | 1
	if B == 0 {
		goto aJ
	}
	aQ = B & -8
	cd = aQ + 19953856
	ax = *(*int32)(unsafe.Add(a, _consts[78]))
	ce = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if aO&ce != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = int32(int64(aO) | int64(ce))
	aR = cd
aL:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[74]))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aR
aJ:
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = cc
	*(*int32)(unsafe.Add(a, _consts[77])) = aP
	w = ae + 8
	goto a
P:
	o = 16
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74]))) = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = b6
	goto T
aG:
	eX = 0
	aS = *(*int32)(unsafe.Add(a, _consts[75]))
	if aS == eX {
		d = o
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aS)<<2)+uint32(_consts[61])))
	eY = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = aT
	u = eY&-8 - o
	g = aT
aM:
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if cf != 0 {
		ay = cf
		goto aN
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if cg == 0 {
		goto aO
	}
	ay = cg
aN:
	eZ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = eZ&-8 - o
	e0 = base.B2i32(uint32(az) < uint32(u))
	if uint32(az) < uint32(u) {
		goto aP
	}
	ch = u
aQ:
	if uint32(az) < uint32(u) {
		goto aR
	}
	ci = g
aS:
	aU = ay
	u = ch
	g = ci
	goto aM
aH:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[74]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ca
	aO = P
	goto aI
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[74])))
	aR = eV
	goto aL
aO:
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA == g {
		goto aT
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cj
	t = aA
	goto l
aP:
	ch = az
	goto aQ
aR:
	ci = ay
	goto aS
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ck == 0 {
		goto aU
	}
	cm = ck
	cn = g + 20
aV:
	ag = cm
	ah = cn
	C = ag
	aV = ah
s:
	co = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if co != 0 {
		ag = co
		ah = C + 20
		C = ag
		aV = ah
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cp != 0 {
		ag = cp
		ah = C + 16
		C = ag
		aV = ah
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	t = C
	goto l
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cl == 0 {
		goto ap
	}
	cm = cl
	cn = g + 16
	goto aV
au:
	cw = 0
	if ai == 31 {
		goto aW
	}
	cx = 25 - int32(uint32(ai)>>1)
aX:
	E = cu
	aW = cw
	aX = ct
	aY = p << (uint(cx) % 32)
	cy = 0
aY:
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = e2&-8 - p
	if uint32(aX) <= uint32(aZ) {
		a0 = aX
		a1 = cy
		goto t
	}
	if aZ != 0 {
		a0 = aZ
		a1 = E
		goto t
	}
	cC = E
	cD = 0
	cE = E
	goto ay
aW:
	cx = cw
	goto aX
aZ:
	a5 = a4
	a6 = a0
	a7 = a1
	goto av
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(E+int32(uint32(aY)>>29)&4)+16))
	if a2 == a3 {
		goto a0
	}
	cz = a2
a1:
	if a2 != 0 {
		goto a2
	}
	a4 = aW
a3:
	if a3 != 0 {
		E = a3
		aW = a4
		aX = a0
		aY = aY << 1
		cy = a1
		goto aY
	}
	goto aZ
a0:
	cz = aW
	goto a1
a2:
	a4 = cz
	goto a3
aB:
	bc = aB
	goto aC
aD:
	bd = aj
	goto aE
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cI == 0 {
		goto a4
	}
	cK = cI
	cL = h + 20
a5:
	am = cK
	an = cL
	F = am
	be = an
u:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cM != 0 {
		am = cM
		an = F + 20
		F = am
		be = an
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cN != 0 {
		am = cN
		an = F + 16
		F = am
		be = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	s = F
	goto m
a4:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cJ == 0 {
		goto ao
	}
	cK = cJ
	cL = h + 16
	goto a5
aq:
	bf = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(bf) <= uint32(d) {
		goto a6
	}
	cT = A + d
	cU = bf - d
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cU | 1
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = cT
	*(*int32)(unsafe.Add(a, _consts[71])) = cU
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d | 3
	w = A + 8
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao | 3
	cP = Q + ao
	e8 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = e8 | 1
	cQ = 0
	cR = cQ
	cS = cQ
	goto as
a6:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[47]))
	if fc == fb {
		goto a7
	}
	fd = *(*int32)(unsafe.Add(a, _consts[48]))
	bh = fd
a8:
	cW = 0
	cX = d + 71
	cY = bh + cX
	cZ = cW - bh
	z = cY & cZ
	if uint32(d) < uint32(z) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 48
	w = cW
	goto a
a7:
	bg = 65536
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bg
	*(*int64)(unsafe.Add(a, _consts[49])) = -1
	*(*int32)(unsafe.Add(a, _consts[50])) = bg
	*(*int32)(unsafe.Add(a, _consts[47])) = (at+12)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[51])) = cV
	*(*int32)(unsafe.Add(a, _consts[52])) = cV
	bh = bg
	goto a8
a9:
	fe = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[79]))
	if c0 == fe {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[59]))
	c2 = c1 + z
	if uint32(c2) <= uint32(c1) {
		goto ba
	}
	if uint32(c2) <= uint32(c0) {
		goto v
	}
ba:
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = 48
	w = ff
	goto a
v:
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if fg&4 != 0 {
		goto q
	}
	if A == 0 {
		goto bb
	}
	R = 19954264
bc:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(A) < uint32(c3) {
		goto bd
	}
	fh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(A) < uint32(c3+fh) {
		goto be
	}
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c4 != 0 {
		R = c4
		goto bc
	}
bb:
	S = base.MemorySize(m) * 65536
	if S == -1 {
		goto b
	}
	fi = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[50]))
	c6 = c5 + -1
	if c6&S == fi {
		x = z
		goto bf
	}
	x = z - S + (c6+S)&(0-c5)
bf:
	if uint32(x) <= uint32(d) {
		goto b
	}
	if 2147483646 < uint32(x) {
		goto b
	}
	fj = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[79]))
	if c7 == fj {
		goto bg
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[59]))
	c9 = c8 + x
	if uint32(c9) <= uint32(c8) {
		goto b
	}
	if uint32(c7) < uint32(c9) {
		goto b
	}
bg:
	if x != 0 {
		goto bh
	}
	aE = base.MemorySize(m) * 65536
w:
	if aE != S {
		U = aE
		H = x
		goto x
	}
	l = x
	f = S
	goto e
x:
	if uint32(d+72) <= uint32(H) {
		goto y
	}
	if U == -1 {
		goto y
	}
	fm = 0
	dg = *(*int32)(unsafe.Add(a, _consts[48]))
	V = (cX - H + dg) & (fm - dg)
	if uint32(V) <= 2147483646 {
		goto bi
	}
	l = H
	f = U
	goto e
be:
	G = (cY - bf) & cZ
	if 2147483646 < uint32(G) {
		goto b
	}
	if G != 0 {
		goto bj
	}
	T = base.MemorySize(m) * 65536
z:
	fk = *(*int32)(unsafe.Add(a, uint32(R)))
	fl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if T == fk+fl {
		goto an
	}
	U = T
	H = G
	goto x
bh:
	da = 65536
	db = base.I32_div_u_s(x, da)
	if x-db*da != 0 {
		goto A
	}
	if x <= -1 {
		goto A
	}
	dc = base.MemoryGrow(m, db)
	a = m.M
	if dc != -1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 48
	aE = -1
	goto w
A:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	aE = dc * 65536
	goto w
bj:
	dd = 65536
	de = base.I32_div_u_s(G, dd)
	if G-de*dd != 0 {
		goto B
	}
	if G <= -1 {
		goto B
	}
	df = base.MemoryGrow(m, de)
	a = m.M
	if df != -1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 48
	T = -1
	goto z
B:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	T = df * 65536
	goto z
y:
	if U != -1 {
		l = H
		f = U
		goto e
	}
	goto b
bi:
	if V != 0 {
		goto bm
	}
	bi = base.MemorySize(m) * 65536
C:
	if bi != -1 {
		l = V + H
		f = U
		goto e
	}
	aF = 0 - H
	if aF != 0 {
		goto bn
	}
D:
	goto b
bm:
	dh = 65536
	di = base.I32_div_u_s(V, dh)
	if V-di*dh != 0 {
		goto E
	}
	if V <= -1 {
		goto E
	}
	dj = base.MemoryGrow(m, di)
	a = m.M
	if dj != -1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 48
	bi = -1
	goto C
E:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	bi = dj * 65536
	goto C
bn:
	dk = 65536
	dl = base.I32_div_u_s(aF, dk)
	if aF-dl*dk != 0 {
		goto F
	}
	if aF <= -1 {
		goto F
	}
	fn = base.MemoryGrow(m, dl)
	a = m.M
	if fn != -1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 48
	goto D
F:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	goto D
am:
	dm = 65536
	dn = base.I32_div_u_s(z, dm)
	if z-dn*dm != 0 {
		goto G
	}
	if z <= -1 {
		goto G
	}
	do = base.MemoryGrow(m, dn)
	a = m.M
	if do != -1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 48
	W = -1
	goto r
G:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	W = do * 65536
	goto r
k:
	d1 = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(d1) <= uint32(d) {
		goto d
	}
	fN = 0
	bv = *(*int32)(unsafe.Add(a, _consts[46]))
	d2 = bv + d
	d3 = d1 - d
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d3 | 1
	*(*int32)(unsafe.Add(a, _consts[71])) = d3
	*(*int32)(unsafe.Add(a, _consts[46])) = d2
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = d | 3
	w = bv + 8
	goto a
ae:
	if uint32(f) <= uint32(c) {
		goto n
	}
	if uint32(c) < uint32(dq) {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if fz&8 != 0 {
		goto n
	}
	dD = (-8 - c) & 15
	dE = c + dD
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[71]))
	dF = fB + l
	dG = dF - dD
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dG | 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dr + l
	fC = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = fC
	*(*int32)(unsafe.Add(a, _consts[71])) = dG
	*(*int32)(unsafe.Add(a, _consts[46])) = dE
	*(*int32)(unsafe.Add(a, uint32(c+dF)+4)) = 56
	goto k
ac:
	fu = 0
	dt = *(*int32)(unsafe.Add(a, _consts[54]))
	if dt == fu {
		goto br
	}
	if uint32(dt) <= uint32(f) {
		goto bs
	}
br:
	*(*int32)(unsafe.Add(a, _consts[54])) = f
bs:
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = l
	*(*int32)(unsafe.Add(a, _consts[53])) = f
	*(*int32)(unsafe.Add(a, _consts[56])) = -1
	fw = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[55])) = fw
	*(*int32)(unsafe.Add(a, _consts[80])) = fv
	n = -256
bt:
	du = n + 19954120
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60]))) = du
	dv = n + 19954112
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61]))) = dv
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62]))) = dv
	dw = n + 19954128
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64]))) = du
	dx = n + 19954136
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65]))) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))) = dx
	dy = n + 32
	if dy != 0 {
		n = dy
		goto bt
	}
	dz = (-8 - f) & 15
	dA = f + dz
	dB = l + -56
	dC = dB - dz
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dC | 1
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = fy
	*(*int32)(unsafe.Add(a, _consts[71])) = dC
	*(*int32)(unsafe.Add(a, _consts[46])) = dA
	*(*int32)(unsafe.Add(a, uint32(f+dB)+4)) = 56
	goto k
ah:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if fE&8 == 0 {
		goto Z
	}
	goto ai
al:
	dJ = 15
	dK = (-8 - f) & dJ
	dL = f + dK
	dM = l + -56
	dN = dM - dK
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dN | 1
	*(*int32)(unsafe.Add(a, uint32(f+dM)+4)) = 56
	dO = aH + (55-aH)&dJ + -63
	if uint32(dO) < uint32(c+16) {
		goto bu
	}
	v = dO
bv:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 35
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = fI
	*(*int32)(unsafe.Add(a, _consts[71])) = dN
	*(*int32)(unsafe.Add(a, _consts[46])) = dL
	gh = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gi
	*(*int32)(unsafe.Add(a, _consts[81])) = v + 8
	*(*int32)(unsafe.Add(a, _consts[57])) = l
	*(*int32)(unsafe.Add(a, _consts[53])) = f
	*(*int32)(unsafe.Add(a, _consts[80])) = fH
	bm = v + 36
bw:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 7
	dP = bm + 4
	if uint32(dP) < uint32(aH) {
		bm = dP
		goto bw
	}
	if v == c {
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fJ & -2
	y = v - c
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y | 1
	if 255 < uint32(y) {
		goto bx
	}
	bn = y & 248
	dQ = bn + 19953856
	dR = *(*int32)(unsafe.Add(a, _consts[73]))
	dS = int32(1) << (uint(int32(uint32(y)>>3)) % 32)
	if dR&dS != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = int32(int64(dR) | int64(dS))
	bo = dQ
bz:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[74]))) = c
	br = bo
	bs = dQ
	bt = 12
	bu = 8
H:
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = br
	*(*int32)(unsafe.Add(a, uint32(c+bt))) = bs
	goto k
bu:
	v = c
	goto bv
bx:
	if 16777215 < uint32(y) {
		Y = 31
		goto bA
	}
	dT = base.I32_clz(int32(uint32(y) >> 8))
	dU = 1
	Y = int32(uint32(y)>>(uint(38-dT)%32))&dU | dT<<(uint(dU)%32) ^ 62
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bp = Y << 2
	dV = *(*int32)(unsafe.Add(a, _consts[75]))
	dW = int32(1) << (uint(Y) % 32)
	if dV&dW != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61]))) = c
	*(*int32)(unsafe.Add(a, _consts[75])) = int32(int64(dV) | int64(dW))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bp + 19954120
bC:
	br = c
	bs = c
	bt = 8
	bu = 12
	goto H
by:
	fK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[74])))
	bo = fK
	goto bz
bD:
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0
	br = J
	bs = 0
	bt = 24
	bu = 12
	goto H
bB:
	if Y == 31 {
		goto bE
	}
	dX = 25 - int32(uint32(Y)>>1)
bF:
	fL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
	bq = y << (uint(dX) % 32)
	J = fL
bG:
	fM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fM&-8 == y {
		goto bD
	}
	dY = J + int32(uint32(bq)>>29)&4
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if dZ != 0 {
		bq = bq << 1
		J = dZ
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dY+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	goto bC
bE:
	dX = 0
	goto bF
aa:
	fT = *(*int32)(unsafe.Add(a, _consts[78]))
	if i == fT {
		fU = 0
		*(*int32)(unsafe.Add(a, _consts[78])) = b
		fV = *(*int32)(unsafe.Add(a, _consts[77]))
		aJ = fV + aI
		*(*int32)(unsafe.Add(a, _consts[77])) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ | 1
		*(*int32)(unsafe.Add(a, uint32(b+aJ))) = aJ
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&3 != 1 {
		r = aI
		ei = ap
		ej = i
		goto bH
	}
	d7 = ap & -8
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 255 < uint32(ap) {
		goto bI
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != bx {
		goto bJ
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = fX & base.I32_rotl(int32(-2), int32(uint32(ap)>>3))
f:
	eh = i + d7
	f2 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	r = d7 + aI
	ei = f2
	ej = eh
bH:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ei & -2
	*(*int32)(unsafe.Add(a, uint32(b+r))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r | 1
	if 255 < uint32(r) {
		goto bK
	}
	bB = r & 248
	ek = bB + 19953856
	el = *(*int32)(unsafe.Add(a, _consts[73]))
	em = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if el&em != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = int32(int64(el) | int64(em))
	bC = ek
bM:
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	goto g
bI:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if K == i {
		goto bN
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d8
	q = K
I:
	if aq == 0 {
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eg = ef << 2
	fY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[61])))
	if i != fY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[61]))) = q
	if q != 0 {
		goto J
	}
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = f0 & base.I32_rotl(int32(-2), ef)
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = K
	goto f
bN:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if d9 == 0 {
		goto bP
	}
	eb = d9
	ec = i + 20
bQ:
	ar = eb
	as = ec
	L = ar
	by = as
K:
	ed = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ed != 0 {
		ar = ed
		as = L + 20
		L = ar
		by = as
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ee != 0 {
		ar = ee
		as = L + 16
		L = ar
		by = as
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	q = L
	goto I
bR:
	q = 0
	goto I
bP:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ea == 0 {
		goto bR
	}
	eb = ea
	ec = i + 16
	goto bQ
J:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aq
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bz == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = q
bS:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bA == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = q
	goto f
bO:
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if f1 != i {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = q
bU:
	if q == 0 {
		goto f
	}
	goto J
bT:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = q
	goto bU
bK:
	if 16777215 < uint32(r) {
		Z = 31
		goto bV
	}
	en = base.I32_clz(int32(uint32(r) >> 8))
	eo = 1
	Z = int32(uint32(r)>>(uint(38-en)%32))&eo | en<<(uint(eo)%32) ^ 62
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bD = Z << 2
	ep = *(*int32)(unsafe.Add(a, _consts[75]))
	eq = int32(1) << (uint(Z) % 32)
	if ep&eq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[61]))) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = int32(int64(ep) | int64(eq))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD + 19954120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto g
bL:
	f3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74])))
	bC = f3
	goto bM
bW:
	if Z == 31 {
		goto bX
	}
	er = 25 - int32(uint32(Z)>>1)
bY:
	f4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[61])))
	bE = r << (uint(er) % 32)
	N = f4
bZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if f5&-8 == r {
		goto b0
	}
	es = N + int32(uint32(bE)>>29)&4
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	if et != 0 {
		bE = bE << 1
		N = et
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(es+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto g
bX:
	er = 0
	goto bY
b0:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = al
	bF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bF == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = s
b1:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bG == 0 {
		aa = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = s
	aa = D
	goto i
X:
	f7 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if f7 != h {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = s
b3:
	if s == 0 {
		aa = D
		goto i
	}
	goto p
b2:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = s
	goto b3
Y:
	e = h + p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(e+j))) = j
	if 255 < uint32(j) {
		goto b4
	}
	bH = j & 248
	eA = bH + 19953856
	eB = *(*int32)(unsafe.Add(a, _consts[73]))
	eC = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if eB&eC != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = int32(int64(eB) | int64(eC))
	bI = eA
b6:
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[74]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI
	goto j
b4:
	if 16777215 < uint32(j) {
		ab = 31
		goto b7
	}
	eD = base.I32_clz(int32(uint32(j) >> 8))
	eE = 1
	ab = int32(uint32(j)>>(uint(38-eD)%32))&eE | eD<<(uint(eE)%32) ^ 62
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bJ = ab << 2
	eF = int32(1) << (uint(ab) % 32)
	if aa&eF != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, _consts[75])) = int32(int64(aa) | int64(eF))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bJ + 19954120
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	goto j
b5:
	f9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[74])))
	bI = f9
	goto b6
b8:
	if ab == 31 {
		goto b9
	}
	eG = 25 - int32(uint32(ab)>>1)
ca:
	ga = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[61])))
	O = ga
	bK = j << (uint(eG) % 32)
cb:
	gb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if gb&-8 == j {
		goto cc
	}
	eH = O + int32(uint32(bK)>>29)&4
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	if eI != 0 {
		O = eI
		bK = bK << 1
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eH+16))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	goto j
b9:
	eG = 0
	goto ca
cc:
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eJ
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = af
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bL == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = t
cd:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = t
	goto h
U:
	gd = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if gd != g {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = t
cf:
	if t == 0 {
		goto h
	}
	goto o
ce:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = t
	goto cf
V:
	bN = g + o
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = u | 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o | 3
	*(*int32)(unsafe.Add(a, uint32(bN+u))) = u
	if B == 0 {
		goto cg
	}
	bO = B & -8
	eO = bO + 19953856
	aK = *(*int32)(unsafe.Add(a, _consts[78]))
	eP = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if eP&P != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = int32(int64(eP) | int64(P))
	bP = eO
ci:
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[74]))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = eO
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bP
cg:
	gg = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bN
	*(*int32)(unsafe.Add(a, _consts[77])) = u
	goto W
ch:
	gf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[74])))
	bP = gf
	goto ci
}
