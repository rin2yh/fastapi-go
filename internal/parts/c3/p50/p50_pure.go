//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p49"
	"unsafe"
)

func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var du, h3, b, h4, cv, cw, dv, h5, h6, Q, bv, h7, h8, h9, bw, dw int32
	var f, dx, ia, ib, ic, id, bx, ie, ig, ih, dy, dz, dA, dB, dC, cx int32
	var by, ii, cy, dD, ij, ik, dE, il, im, dF, dG, in, io, dH, dI, dJ int32
	var dK, dL, c, ip, iq, ir, is, it, iu, iv, iw, ix, iy, dM, dN, dO int32
	var iz, iA, A, dP, dQ, cz, dR, dS, iB, iC, B, dT, cA, dU, dV, dW int32
	var dX, dY, iD, iE, cB, dZ, cC, d0, d1, d2, cD, cE, bz, d3, d4, d5 int32
	var d6, R, d7, iF, cF, iG, aK, d8, d9, iH, iI, iJ, ea, E, iK, iL int32
	var cG, cH, eb, ec, ed, ee, an, aL, ef, eg, eh, ao, ei, ej, ek, el int32
	var y, em, en, iM, iN, i, d, C, eo, ep, cI, eq, er, iO, iP, iQ int32
	var bA, es, et, eu, ev, iR, iS, iT, ew, ex, o, bB, cJ, ey, ez, iU int32
	var bC, ap, aM, F, G, cK, H, eA, iV, j, eB, eC, eD, eE, eF, iW int32
	var iX, k, eG, eH, bD, cL, eI, iY, iZ, eJ, eK, bE, eL, i0, cM, bF int32
	var eM, i1, eN, cN, eO, eP, aN, i2, i3, i4, i5, cO, eQ, eR, i6, i7 int32
	var i8, bG, eS, bH, eT, cP, eU, eV, eW, cQ, eX, aO, aP, aQ, eY, eZ int32
	var r, e0, e1, i9, ja, bI, aq, e2, jb, ar, jc, aR, e3, jd, je, e4 int32
	var e5, e6, e7, e8, e9, e, h, p, fa, fb, fc, fd, fe, ff, bJ, jf int32
	var jg, fg, bK, fh, fi, z, l, fj, jh, fk, ji, jj, jk, jl, aS, cR int32
	var fl, fm, jm, fn, jn, jo, jp, jq, jr, fo, js, fp, jt, aT, fq, ju int32
	var fr, bL, fs, ft, n, fu, jv, fv, jw, jx, jy, jz, aU, cS, fw, fx int32
	var jA, fy, jB, jC, jD, jE, jF, fz, jG, fA, jH, aV, fB, jI, fC, aW int32
	var fD, fE, fF, fG, fH, jJ, jK, jL, jM, jN, bM, jO, jP, N, jQ, fI int32
	var jR, fJ, jS, jT, u, fK, fL, jU, fM, jV, fN, jW, jX, fO, jY, jZ int32
	var j0, j1, fP, fQ, cT, O, fR, fS, j2, fT, j3, fU, j4, j5, v, fV int32
	var fW, j6, fX, j7, fY, j8, j9, fZ, ka, kb, kc, kd, cU, f0, bN, f1 int32
	var f2, f3, f4, g, ke, aX, kf, kg, cV, kh, ki, kj, kk, f5, I, kl int32
	var km, kn, ko, kp, cW, f6, f7, f8, f9, ga, gb, gc, kq, kr, ks, kt int32
	var ku, as, kv, kw, w, kx, aY, ky, kz, cX, kA, kB, kC, J, kD, kE int32
	var kF, kG, kH, cY, gd, ge, gf, kI, aZ, gg, gh, gi, gj, gk, kJ, kK int32
	var kL, kM, kN, kO, kP, x, kQ, a0, kR, kS, cZ, kT, kU, kV, K, kW int32
	var kX, kY, kZ, k0, c0, gl, gm, gn, k1, a1, gp, gq, gr, gs, k2, k3 int32
	var at, gt, gu, gv, bO, gw, gx, gy, gz, q, gA, gB, k4, k5, S, gC int32
	var gD, c1, gE, gF, k6, k7, au, gG, gH, gI, k8, gJ, gK, gL, gM, a2 int32
	var gN, k9, la, a3, c2, a4, a5, a6, gO, gP, gQ, lb, lc, D, gR, gS int32
	var gT, gU, gV, ld, le, c3, gW, c4, gX, gY, gZ, bP, g0, g1, g2, g3 int32
	var c5, c6, av, c7, c8, c9, T, U, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, bQ, da, db, dc, dd, de, df, dg, dh, hd, he, lf, lg, lh, li int32
	var lj, bR, di, dj, dk, dl, dm, dn, hf, hg, hh, hi, hj, hk, hl, hm int32
	var do, dp, dq, dr, ds, hn, ho, hp, hq, hr, hs, s, t, ht, hu, hv int32
	var hw, L, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, hx, aw, ax, ay, az int32
	var V, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, hy, hz, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, hA, hB, bl, bm, W int32
	var bn, bo, ch, X, Y, Z, bp, bq, br, bs, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, dt, ci, cj, ck, cl, cm, cn, co, cp, cq, hL, hM, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, aj, ak, al, cr, cs, ct, hZ, h0, P, am, cu, h1 int32
	var h2, bt, bu int32
	var lk int64
	_, _, _, _, _, _, _, _, _ = h9, ih, iT, i5, i8, jN, ku, kN, lj
	du = 0
	h3 = m.G0
	b = h3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	h4 = m.G1
	lk = *(*int64)(unsafe.Add(a, uint32(h4)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lk
	if l3 == du {
		goto ab
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto c
	}
	if cv == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx + 28400
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx + 89434
	ie = m.G13
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, bx+88888, b+112)
	a = m.M
c:
	dB = m.G1
	Fn2215(m, dB+28373, 224, dB+741)
	a = m.M
	bt = b
	bu = 0
j:
	m.G0 = bt + 176
	return bu
k:
	cu = *(*int32)(unsafe.Add(a, uint32(P)+164))
	if cu == 0 {
		bt = P
		bu = am
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < h1 {
		bt = P
		bu = am
		goto j
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = h2
	if h2 != 0 {
		bt = P
		bu = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bt = P
	bu = am
	goto j
ad:
	hZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hZ {
		P = cs
		am = ct
		goto k
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = h0
	if h0 != 0 {
		P = cs
		am = ct
		goto k
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	P = cs
	am = ct
	goto k
d:
	if aj == 0 {
		P = ak
		am = al
		goto k
	}
	cr = aj
	cs = ak
	ct = al
	goto ad
l:
	if ai == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hN {
		goto B
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hO
	if hO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hP {
		goto C
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hQ
	if hQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if ab == 0 {
		goto D
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hR {
		goto D
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hS
	if hS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hT {
		goto E
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hU
	if hU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	if ag == 0 {
		goto F
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hV {
		goto F
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hW
	if hW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	if ae == 0 {
		aj = aa
		ak = ac
		al = af
		goto d
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hX {
		aj = aa
		ak = ac
		al = af
		goto d
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hY
	if hY != 0 {
		aj = aa
		ak = ac
		al = af
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aj = aa
	ak = ac
	al = af
	goto d
ae:
	hL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hL {
		aa = ci
		ab = cj
		ac = b
		ad = ck
		ae = cl
		af = cm
		ag = cn
		ah = co
		ai = cp
		goto l
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hM
	if hM != 0 {
		aa = ci
		ab = cj
		ac = b
		ad = ck
		ae = cl
		af = cm
		ag = cn
		ah = co
		ai = cp
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aa = ci
	ab = cj
	ac = b
	ad = ck
	ae = cl
	af = cm
	ag = cn
	ah = co
	ai = cp
	goto l
m:
	if Y == 0 {
		goto G
	}
	hC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hC {
		goto G
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hD
	if hD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if Z == 0 {
		goto H
	}
	hE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hE {
		goto H
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hF
	if hF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hG {
		goto I
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hH
	if hH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	if X == 0 {
		goto J
	}
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		goto J
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	hK = m.G1
	Fn2215(m, hK+28373, ch, hK+741)
	a = m.M
	dt = 0
	if bs == dt {
		aa = bl
		ab = bm
		ac = b
		ad = bn
		ae = bo
		af = dt
		ag = bp
		ah = bq
		ai = br
		goto l
	}
	ci = bl
	cj = bm
	ck = bn
	cl = bo
	cm = dt
	cn = bp
	co = bq
	cp = br
	cq = bs
	goto ae
K:
	hA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hA {
		bl = a7
		bm = a8
		W = a9
		bn = ba
		bo = bb
		ch = bc
		X = be
		Y = bf
		Z = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		goto m
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hB
	if hB != 0 {
		bl = a7
		bm = a8
		W = a9
		bn = ba
		bo = bb
		ch = bc
		X = be
		Y = bf
		Z = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		goto m
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	bl = a7
	bm = a8
	W = a9
	bn = ba
	bo = bb
	ch = bc
	X = be
	Y = bf
	Z = bg
	bp = bh
	bq = bi
	br = bj
	bs = bk
	goto m
g:
	hy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hy {
		goto af
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hz
	if hz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	if aC == 0 {
		bl = aw
		bm = ax
		W = ay
		bn = az
		bo = aA
		ch = aB
		X = aD
		Y = aE
		Z = aF
		bp = aG
		bq = aH
		br = aI
		bs = aJ
		goto m
	}
	a7 = aw
	a8 = ax
	a9 = ay
	ba = az
	bb = aA
	bc = aB
	bd = aC
	be = aD
	bf = aE
	bg = aF
	bh = aG
	bi = aH
	bj = aI
	bk = aJ
	goto K
n:
	hx = 0
	aw = b4
	ax = b5
	ay = hx
	az = b6
	V = b7
	aA = b8
	aB = b9
	aC = ca
	aD = hx
	aE = cb
	aF = cc
	aG = cd
	aH = ce
	aI = cf
	aJ = cg
	goto g
o:
	b4 = bS
	b5 = bT
	b6 = bU
	b7 = bV
	b8 = bW
	b9 = bX
	ca = bY
	cb = bZ
	cc = 0
	cd = b0
	ce = b1
	cf = b2
	cg = b3
	goto n
ag:
	L = 0
	bS = hu
	bT = L
	bU = L
	bV = hv
	bW = L
	bX = hw
	bY = L
	bZ = L
	b0 = L
	b1 = L
	b2 = L
	b3 = L
	goto o
a:
	ht = m.G1
	Fn2215(m, ht+28373, t, ht+741)
	a = m.M
	aj = s
	ak = b
	al = 0
	goto d
ah:
	if dC != 0 {
		goto ba
	}
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx != 0 {
		goto bb
	}
	s = f
	t = 227
	goto a
bc:
	dA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= dA {
		dC = dA
		goto ah
	}
	s = f
	t = 226
	goto a
bd:
	if Q == 0 {
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
L:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dx + 1
be:
	ia = m.G11
	if f == ia {
		goto ai
	}
	ib = m.G12
	if f == ib {
		goto ai
	}
	ic = m.G5
	if f != ic {
		goto bc
	}
ai:
	id = m.G11
	dC = base.B2i32(f == id)
	goto ah
ab:
	if l2 != 1 {
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw
	f = bw
	goto L
ac:
	h5 = m.G1
	h6 = Fn2322(m, l3, l1+l2<<2, b+168, b+164, l2, cv, h5+28400)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if h6 < 0 {
		goto bd
	}
	if l2 != 0 {
		f = Q
		goto L
	}
	if Q != 0 {
		f = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv + 28400
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv + 89434
	h7 = m.G13
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, bv+88888, b+144)
	a = m.M
	goto c
a8:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dv {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dv + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	goto ac
ba:
	il = *(*int32)(unsafe.Add(a, uint32(f)+4))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il)+87)))
	if im&8 == 0 {
		c = f
		goto aj
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dF + 1
bh:
	dG = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = in
	io = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	dH = m.Env.PyObject_VectorcallMethod(m, io, b+168, int32(-2147483646), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	if dH != 0 {
		goto bi
	}
	s = f
	t = 231
	goto a
bb:
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if by == 0 {
		hu = f
		hv = cx
		hw = 227
		goto ag
	}
	ii = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[3])))
	dD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dD {
		dE = cy
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dD + 1
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[3])))
	dE = ik
bj:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = cx
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = dE
	aj = f
	ak = b
	al = by
	goto d
aj:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[4])))
	if iq == 0 {
		goto al
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+87)))
	if is&16 != 0 {
		goto al
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[5])))
	iv = m.G50
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	Fn2252(m, iw, iu, 0)
	a = m.M
	s = c
	t = 234
	goto a
bi:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto am
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	c = dH
	goto aj
al:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[6])))
	dM = m.Env.PySequence_Contains(m, c, iy)
	a = m.M
	if !(0 <= dM) {
		s = c
		t = 237
		goto a
	}
	if dM != 0 {
		goto bk
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bl:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	A = m.Env.PyObject_VectorcallMethod(m, iA, b+168, int32(-2147483647), dO)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	cz = 238
	if A == 0 {
		s = c
		t = cz
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dR + 1
bm:
	dS = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = A
	B = m.Env.PyObject_VectorcallMethod(m, iC, b+168, int32(-2147483646), int32(0))
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dT {
		goto M
	}
	cA = dT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		dV = cA
		goto bn
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto M
	}
	dV = dU
bn:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	if B == 0 {
		s = c
		t = cz
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dX + 1
bo:
	dY = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	cB = m.Env.PyObject_VectorcallMethod(m, iE, b+168, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dZ {
		goto N
	}
	cC = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		d1 = cC
		goto bp
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d0 {
		goto N
	}
	d1 = d0
bp:
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if cB == 0 {
		s = c
		t = cz
		goto a
	}
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD != 0 {
		goto bq
	}
	cE = 0
	d4 = cE
	d5 = cE
	d6 = cE
br:
	R = 0
	a7 = c
	a8 = R
	a9 = d4
	ba = R
	bb = R
	bc = 238
	bd = cB
	be = 0
	bf = d5
	bg = d6
	bh = R
	bi = R
	bj = R
	bk = R
	goto K
bk:
	d7 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[11])))
	cF = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[12])))
	iG = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iF, cF, iG)
	a = m.M
	if aK == 0 {
		goto bs
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d8 {
		E = aK
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8 + 1
	E = aK
ao:
	iK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iL = m.G28
	if iK == iL {
		goto bt
	}
	an = 0
	aL = E
	ef = b + 172
	eg = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	eh = 0
	ao = Fn2205(m, aL, ef, eg, eh)
	a = m.M
	if an == eh {
		goto O
	}
	ei = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ei {
		goto O
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ej
	if ej != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	ek = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ek {
		goto ap
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = el
	if el != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ap:
	if ao != 0 {
		goto bv
	}
	s = c
	t = 240
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = cB
	cr = c
	cs = b
	ct = bz
	goto ad
bq:
	bz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bz != 0 {
		goto bw
	}
	d3 = 0
	d4 = d3
	d5 = cD
	d6 = d3
	goto br
bs:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto aq
	}
	iH = m.G15
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, d9, iI)
	a = m.M
	if iJ != 0 {
		goto bx
	}
	s = c
	t = 240
	goto a
aq:
	ea = Fn2218(m, cF)
	a = m.M
	if ea != 0 {
		E = ea
		goto ao
	}
	s = c
	t = 240
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bt:
	cG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < eb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = eb + 1
by:
	ec = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ec {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ec + 1
bz:
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto ar
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	an = cH
	aL = cG
	ef = b + 168
	eg = 2
	goto bu
bv:
	y = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	if y == 0 {
		hu = c
		hv = ao
		hw = 240
		goto ag
	}
	em = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < em {
		goto as
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = en
	if en != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	iM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+112))
	i = m.T0[iN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if i == 0 {
		goto bA
	}
	d = m.Env.PySequence_List(m, y)
	a = m.M
	if d == 0 {
		C = 0
		a7 = c
		a8 = C
		a9 = C
		ba = C
		bb = C
		bc = 240
		bd = i
		be = C
		bf = y
		bg = C
		bh = C
		bi = C
		bj = C
		bk = C
		goto K
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto at
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto bB
	}
	bB = 0
	do = bB
	dp = bB
	dq = bB
	dr = bB
	ds = 241
au:
	hn = m.G1
	Fn2215(m, hn+28373, ds, hn+741)
	a = m.M
	ho = do
	hp = dp
	hq = dq
	hr = 0
	hs = dr
bC:
	ci = c
	cj = ho
	ck = hp
	cl = hq
	cm = hr
	cn = hs
	co = o
	cp = d
	cq = i
	goto ae
bA:
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto av
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	cI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(cI)+88))
	if eq == 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if er == 0 {
		goto e
	}
	iO = m.G37
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = Fn2241(m, er, iP)
	a = m.M
	if iQ != 0 {
		goto bD
	}
	s = c
	t = 240
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev + 18628
	iR = m.G38
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, ev+37992, b)
	a = m.M
	s = c
	t = 240
	goto a
bD:
	bA = *(*int32)(unsafe.Add(a, uint32(cI)+88))
	es = 0
	*(*int32)(unsafe.Add(a, uint32(cI)+88)) = es
	if bA == es {
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < et {
		goto e
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eu
	if eu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto e
bB:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		ez = cJ
		goto bE
	}
	ey = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ey
	ez = ey
bE:
	iU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= iU {
		goto bF
	}
	bC = 0
	a3 = bC
	c2 = ez
	a4 = bC
	a5 = bC
	a6 = bC
bG:
	if 1073741823 < c2 {
		goto aw
	}
	gO = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gO
	if gO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gP + 1
bH:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gQ
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	D = m.Env.PyObject_VectorcallMethod(m, lc, b+168, int32(-2147483647), gQ)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gR {
		goto ax
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gS
	if gS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	gT = 257
	if D == 0 {
		do = a3
		dp = a4
		dq = a5
		dr = a6
		ds = gT
		goto au
	}
	gU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gU + 1
bI:
	gV = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	c3 = m.Env.PyObject_VectorcallMethod(m, le, b+168, int32(-2147483646), int32(0))
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gW {
		goto P
	}
	c4 = gW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	if c4 != 0 {
		gY = c4
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gX {
		goto P
	}
	gY = gX
bJ:
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gZ
	if gZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if c3 == 0 {
		do = a3
		dp = a4
		dq = a5
		dr = a6
		ds = gT
		goto au
	}
	bP = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bP != 0 {
		goto bK
	}
	g0 = 0
	bS = c
	bT = a3
	bU = a4
	bV = c3
	bW = a5
	bX = 257
	bY = g0
	bZ = g0
	b0 = a6
	b1 = o
	b2 = d
	b3 = i
	goto o
ay:
	hm = 0
	aw = c
	ax = j
	ay = hf
	az = hg
	V = d
	aA = hh
	aB = hi
	aC = hj
	aD = hm
	aE = hk
	aF = hm
	aG = hl
	aH = o
	aI = d
	aJ = i
	goto g
Q:
	hf = di
	hg = dj
	hh = dk
	hi = dl
	hj = dm
	hk = 0
	hl = dn
	goto ay
p:
	di = k
	dj = F
	dk = G
	dl = bD
	dm = bR
	dn = H
	goto Q
R:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		goto az
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	lf = Fn2337(m)
	a = m.M
	if lf != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	lg = m.G1
	lh = m.G38
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, lg+37992, b+96)
	a = m.M
bL:
	b4 = c
	b5 = j
	b6 = F
	b7 = d
	b8 = G
	b9 = bD
	ca = aq
	cb = dh
	cc = 0
	cd = H
	ce = o
	cf = d
	cg = i
	goto n
S:
	bS = c
	bT = j
	bU = da
	bV = d
	bW = db
	bX = dc
	bY = dd
	bZ = 0
	b0 = de
	b1 = o
	b2 = d
	b3 = i
	goto o
q:
	da = e
	db = h
	dc = bQ
	dd = z
	de = p
	goto S
aA:
	hc = 0
	aw = c
	ax = j
	ay = g7
	az = e
	V = d
	aA = g8
	aB = g9
	aC = ha
	aD = hc
	aE = hc
	aF = hb
	aG = p
	aH = o
	aI = d
	aJ = i
	goto g
aB:
	g7 = g5
	g8 = h
	g9 = bK
	ha = 0
	hb = g6
	goto aA
aC:
	di = g4
	dj = e
	dk = h
	dl = bM
	dm = z
	dn = p
	goto Q
b:
	b4 = c
	b5 = j
	b6 = e
	b7 = d
	b8 = h
	b9 = bM
	ca = T
	cb = 0
	cc = U
	cd = p
	ce = o
	cf = d
	cg = i
	goto n
T:
	bS = c
	bT = j
	bU = e
	bV = d
	bW = c7
	bX = c8
	bY = c9
	bZ = bJ
	b0 = p
	b1 = o
	b2 = d
	b3 = i
	goto o
f:
	c7 = g
	c8 = av
	c9 = 0
	goto T
U:
	hf = c5
	hg = e
	hh = g
	hi = c6
	hj = 0
	hk = bJ
	hl = p
	goto ay
aD:
	di = g2
	dj = e
	dk = g
	dl = as
	dm = g3
	dn = p
	goto Q
bF:
	ap = 0
	aM = ap
	F = ap
	G = ap
	cK = ap
	H = ap
	eA = ap
bM:
	iV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(iV+cK)))
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eB {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eB + 1
bN:
	if aM == 0 {
		goto V
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
V:
	eE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eE {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eE + 1
bO:
	eF = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	k = m.Env.PyObject_VectorcallMethod(m, iX, b+168, int32(-2147483646), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	bD = 243
	cL = 0
	if k != 0 {
		goto bP
	}
	da = F
	db = G
	dc = bD
	dd = cL
	de = H
	goto S
bQ:
	la = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = j
	c2 = la
	a4 = e
	a5 = a2
	a6 = p
	goto bG
bP:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = m.G21
	if eI == iY {
		goto bR
	}
	iZ = m.G20
	if eI != iZ {
		goto bS
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eJ != 3 {
		aN = eJ
		goto aF
	}
	eK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eL {
		cM = eK
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eL + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cM = i0
bT:
	bF = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eM {
		eN = cM
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eM + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eN = i1
bU:
	cN = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if eO <= 1073741823 {
		eV = bE
		eW = eO
		cQ = cN
		eX = bF
		goto aG
	}
	aO = bE
	aP = cN
	aQ = bF
aH:
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		e = aO
		h = aP
		p = aQ
		goto r
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	if eZ == 0 {
		e6 = k
		e7 = aO
		e8 = aP
		e9 = aQ
		goto aI
	}
	e = aO
	h = aP
	p = aQ
r:
	if F == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	if H == 0 {
		goto X
	}
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto X
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	if G == 0 {
		goto Y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	bJ = 0
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[15])))
	fg = m.Env.PySequence_Contains(m, e, jg)
	a = m.M
	if bJ <= fg {
		goto bV
	}
	fi = 248
bW:
	c7 = h
	c8 = fi
	c9 = 0
	goto T
aI:
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	e = e7
	h = e8
	p = e9
	goto r
bS:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == 0 {
		bR = cL
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ja)+112))
	aq = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aq != 0 {
		goto bX
	}
	e2 = 0
	df = e2
	dg = i9 + 18628
	dh = e2
	goto R
aG:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eW + 1
	aO = eV
	aP = cQ
	aQ = eX
	goto aH
bY:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eS {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eS + 1
bZ:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eT {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT + 1
b0:
	cP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741824 <= eU {
		aO = bG
		aP = cP
		aQ = bH
		goto aH
	}
	eV = bG
	eW = eU
	cQ = cP
	eX = bH
	goto aG
aF:
	if aN < 4 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	i2 = m.G1
	i3 = m.G38
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, i2+88972, b+64)
	a = m.M
	bR = cL
	goto p
bR:
	eP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eP == 3 {
		goto bY
	}
	aN = eP
	goto aF
b1:
	cO = 0
	if aN < cO {
		bR = cO
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	eQ = m.G1
	if aN == 1 {
		goto b2
	}
	eR = 18628
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eQ + eR
	i6 = m.G38
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, eQ+37992, b+80)
	a = m.M
	bR = cO
	goto p
b2:
	eR = 89434
	goto b3
bX:
	jb = m.G1
	ar = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ar == 0 {
		df = 1
		dg = jb + 89434
		dh = 0
		goto R
	}
	jc = m.G1
	aR = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aR == 0 {
		df = 2
		dg = jc + 18628
		dh = ar
		goto R
	}
	e3 = 0
	jd = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	je = Fn2335(m, jd, 3)
	a = m.M
	if !(e3 <= je) {
		aw = c
		ax = j
		ay = e3
		az = F
		V = d
		aA = G
		aB = bD
		aC = aq
		aD = r
		aE = ar
		aF = aR
		aG = H
		aH = o
		aI = d
		aJ = i
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e4 {
		e = aq
		h = aR
		p = ar
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e5
	if e5 != 0 {
		e = aq
		h = aR
		p = ar
		goto r
	}
	e6 = r
	e7 = aq
	e8 = aR
	e9 = ar
	goto aI
s:
	gN = eA + 1
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gN < k9 {
		aM = j
		F = e
		G = a2
		cK = cK + 4
		H = p
		eA = gN
		goto bM
	}
	goto bQ
b4:
	if 2 <= fh {
		goto b5
	}
	g = h
h:
	ke = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[16])))
	kf = m.G5
	if aX != kf {
		goto b6
	}
	kg = m.G5
	if e != kg {
		goto t
	}
Z:
	ga = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+56))
	if gb == 0 {
		goto b7
	}
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if gc != 0 {
		goto b8
	}
b7:
	kq = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kq
	kr = m.G1
	ks = m.G13
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, kr+52105, b+16)
	a = m.M
	av = 254
	goto f
bV:
	if fg == 1 {
		a2 = h
		goto s
	}
	bK = 250
	fh = m.Env.PyObject_Size(m, h)
	a = m.M
	if fh != -1 {
		goto b4
	}
	fi = bK
	goto bW
b5:
	z = 0
	l = Fn2328(m, h, z, z)
	a = m.M
	if l == z {
		bQ = bK
		goto q
	}
	fj = 1
	jh = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[17])))
	if l == fk {
		bL = fj
		goto aa
	}
	ji = m.G5
	if l == ji {
		goto aK
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jk = m.G10
	if jj != jk {
		goto b9
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jl != 1 {
		goto aK
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cR = aS & 32
	fl = int32(uint32(aS)>>2) & 7
	if fl == 1 {
		goto ca
	}
	if fl != 2 {
		goto cb
	}
	if cR == 0 {
		goto cc
	}
	if aS&64 != 0 {
		goto cd
	}
	fm = 28
ce:
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(l+fm))))
	aT = jm
u:
	if aT == 34 {
		bL = fj
		goto aa
	}
aK:
	bL = 0
aa:
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto aL
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	if bL != 0 {
		goto cf
	}
	g = h
	goto h
b9:
	fq = 0
	ju = m.Env.PyObject_RichCompare(m, l, fk, int32(2))
	a = m.M
	fr = Fn2338(m, ju)
	a = m.M
	if fr < fq {
		g5 = l
		g6 = fq
		goto aB
	}
	bL = fr
	goto aa
cb:
	if cR == 0 {
		goto cg
	}
	if aS&64 != 0 {
		goto ch
	}
	fo = 28
ci:
	fp = l + fo
cj:
	jt = *(*int32)(unsafe.Add(a, uint32(fp)))
	aT = jt
	goto u
cc:
	jq = *(*int32)(unsafe.Add(a, uint32(l)+28))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(jq))))
	aT = jr
	goto u
ca:
	if cR == 0 {
		goto ck
	}
	if aS&64 != 0 {
		goto cl
	}
	fn = 28
cm:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l+fn))))
	aT = jn
	goto u
cd:
	fm = 20
	goto ce
ck:
	jo = *(*int32)(unsafe.Add(a, uint32(l)+28))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	aT = jp
	goto u
cl:
	fn = 20
	goto cm
cg:
	js = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fp = js
	goto cj
ch:
	fo = 20
	goto ci
cf:
	n = Fn2328(m, h, -1, 1)
	a = m.M
	if n == 0 {
		bQ = bK
		goto q
	}
	fu = 1
	jv = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[17])))
	if n == fv {
		aW = fu
		goto v
	}
	jw = m.G5
	if n != jw {
		goto cn
	}
	aW = 0
v:
	fD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fD {
		goto aM
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fE
	if fE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	if aW != 0 {
		goto co
	}
	g = h
	goto h
cn:
	jx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jy = m.G10
	if jx != jy {
		goto cp
	}
	jz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jz != 1 {
		goto cq
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cS = aU & 32
	fw = int32(uint32(aU)>>2) & 7
	if fw == 1 {
		goto cr
	}
	if fw != 2 {
		goto cs
	}
	if cS == 0 {
		goto ct
	}
	if aU&64 != 0 {
		goto cu
	}
	fx = 28
cv:
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(n+fx))))
	aV = jA
w:
	if aV == 34 {
		aW = fu
		goto v
	}
cq:
	aW = 0
	goto v
cp:
	fB = 0
	jI = m.Env.PyObject_RichCompare(m, n, fv, int32(2))
	a = m.M
	fC = Fn2338(m, jI)
	a = m.M
	if fC < fB {
		g5 = n
		g6 = fB
		goto aB
	}
	aW = fC
	goto v
cs:
	if cS == 0 {
		goto cw
	}
	if aU&64 != 0 {
		goto cx
	}
	fz = 28
cy:
	fA = n + fz
cz:
	jH = *(*int32)(unsafe.Add(a, uint32(fA)))
	aV = jH
	goto w
ct:
	jE = *(*int32)(unsafe.Add(a, uint32(n)+28))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(jE))))
	aV = jF
	goto w
cr:
	if cS == 0 {
		goto cA
	}
	if aU&64 != 0 {
		goto cB
	}
	fy = 28
cC:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(n+fy))))
	aV = jB
	goto w
cu:
	fx = 20
	goto cv
cA:
	jC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	aV = jD
	goto w
cB:
	fy = 20
	goto cC
cw:
	jG = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fA = jG
	goto cz
cx:
	fz = 20
	goto cy
co:
	fF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+56))
	if fG == 0 {
		goto cD
	}
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	if fH != 0 {
		goto cE
	}
cD:
	jJ = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jJ
	jK = m.G1
	jL = m.G13
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, jK+52105, b+48)
	a = m.M
	bQ = 251
	goto q
cE:
	bM = 251
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[18])))
	N = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, h, jP)
	a = m.M
	if N == 0 {
		bQ = bM
		goto q
	}
	jQ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[19])))
	jR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fJ == 0 {
		goto cF
	}
	jS = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, N, fI)
	a = m.M
	u = jS
cG:
	if u == 0 {
		g4 = N
		goto aC
	}
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	jU = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[20])))
	jV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jV)+64))
	if fN == 0 {
		goto cH
	}
	jW = m.G1
	jX = m.Env.Py_EnterRecursiveCall(m, jW+9520)
	a = m.M
	if jX != 0 {
		T = z
		U = u
		goto b
	}
	fO = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, u, fM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fO != 0 {
		O = fO
		goto aO
	}
	jY = m.Env.PyErr_Occurred(m)
	a = m.M
	if jY != 0 {
		T = z
		U = u
		goto b
	}
	jZ = m.G1
	j0 = m.G16
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	m.Env.PyErr_SetString(m, j1, jZ+36487)
	a = m.M
	T = z
	U = u
	goto b
cF:
	jT = m.Env.PyObject_GetAttr(m, N, fI)
	a = m.M
	u = jT
	goto cG
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fR {
		goto aP
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fS
	if fS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	j2 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[19])))
	j3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if fU == 0 {
		goto cI
	}
	j4 = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, O, fT)
	a = m.M
	v = j4
cJ:
	if v == 0 {
		g4 = O
		goto aC
	}
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto aQ
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	j6 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[21])))
	j7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(j7)+64))
	if fY == 0 {
		goto cK
	}
	j8 = m.G1
	j9 = m.Env.Py_EnterRecursiveCall(m, j8+9520)
	a = m.M
	if j9 != 0 {
		T = z
		U = v
		goto b
	}
	fZ = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, v, fX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fZ != 0 {
		bN = fZ
		goto aR
	}
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka != 0 {
		T = z
		U = v
		goto b
	}
	kb = m.G1
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+36487)
	a = m.M
	T = z
	U = v
	goto b
cH:
	fP = 0
	fQ = m.Env.PyObject_Call(m, u, fM, fP)
	a = m.M
	if fQ != 0 {
		O = fQ
		goto aO
	}
	cT = 0
	aw = c
	ax = j
	ay = cT
	az = e
	V = d
	aA = h
	aB = bM
	aC = cT
	aD = fP
	aE = cT
	aF = u
	aG = p
	aH = o
	aI = d
	aJ = i
	goto g
cI:
	j5 = m.Env.PyObject_GetAttr(m, O, fT)
	a = m.M
	v = j5
	goto cJ
aR:
	f1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f1 {
		goto aS
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f2
	if f2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	f3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f3 {
		g = bN
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f4
	if f4 != 0 {
		g = bN
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = bN
	goto h
cK:
	cU = 0
	f0 = m.Env.PyObject_Call(m, v, fX, cU)
	a = m.M
	if f0 == cU {
		T = cU
		U = v
		goto b
	}
	bN = f0
	goto aR
i:
	gA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gA {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gA + 1
cL:
	gB = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	S = m.Env.PyObject_VectorcallMethod(m, k5, b+168, int32(-2147483646), int32(0))
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gC {
		goto aT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gD
	if gD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aT:
	c1 = 256
	if S != 0 {
		goto cM
	}
	c7 = q
	c8 = c1
	c9 = 0
	goto T
aU:
	if f9 != 0 {
		goto Z
	}
	q = g
	goto i
t:
	f5 = 254
	I = m.Env.PyObject_RichCompare(m, e, aX, int32(2))
	a = m.M
	if I == 0 {
		av = f5
		goto f
	}
	kl = m.G11
	if I == kl {
		goto aV
	}
	km = m.G12
	if I == km {
		goto aV
	}
	kn = m.G5
	if I != kn {
		goto cN
	}
aV:
	ko = m.G11
	cW = base.B2i32(I == ko)
cO:
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f6 {
		goto aW
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f7
	if f7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aW:
	f8 = 0
	if f8 <= cW {
		f9 = cW
		goto aU
	}
	da = e
	db = g
	dc = f5
	dd = f8
	de = p
	goto S
b6:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kh = m.G27
	if cV == kh {
		goto t
	}
	ki = m.G26
	if cV != ki {
		goto cP
	}
	if e == aX {
		goto Z
	}
	goto t
cP:
	kj = m.G10
	if cV != kj {
		goto t
	}
	if e == aX {
		goto Z
	}
	kk = m.Env.PyUnicode_Equal(m, e, aX)
	a = m.M
	f9 = base.B2i32(kk != 0)
	goto aU
cN:
	kp = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cW = kp
	goto cO
b8:
	as = 254
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[22])))
	w = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, g, kw)
	a = m.M
	if w == 0 {
		av = as
		goto f
	}
	kx = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[23])))
	ky = m.G5
	if aY != ky {
		goto cQ
	}
	kz = m.G5
	if w != kz {
		goto x
	}
	aZ = 1
y:
	gg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gg {
		goto aX
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gh
	if gh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	if aZ != 0 {
		goto aY
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+56))
	if gj == 0 {
		goto cR
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk != 0 {
		goto cS
	}
cR:
	kJ = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kJ
	kK = m.G1
	kL = m.G13
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, kK+52105, b+32)
	a = m.M
	av = as
	goto f
cT:
	kI = m.Env.PyUnicode_Equal(m, w, aY)
	a = m.M
	aZ = base.B2i32(kI != 0)
	goto y
x:
	J = m.Env.PyObject_RichCompare(m, w, aY, int32(2))
	a = m.M
	if J == 0 {
		c5 = w
		c6 = as
		goto U
	}
	kD = m.G11
	if J == kD {
		goto aZ
	}
	kE = m.G12
	if J == kE {
		goto aZ
	}
	kF = m.G5
	if J != kF {
		goto cU
	}
aZ:
	kG = m.G11
	cY = base.B2i32(J == kG)
cV:
	gd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gd {
		goto a0
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ge
	if ge != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a0:
	gf = 0
	if gf <= cY {
		aZ = cY
		goto y
	}
	g2 = w
	g3 = gf
	goto aD
cQ:
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kA = m.G27
	if cX == kA {
		goto x
	}
	kB = m.G26
	if cX != kB {
		goto cW
	}
	if w != aY {
		goto x
	}
	aZ = 1
	goto y
cW:
	kC = m.G10
	if cX != kC {
		goto x
	}
	if w != aY {
		goto cT
	}
	aZ = 1
	goto y
cU:
	kH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cY = kH
	goto cV
aY:
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gr + 1
cX:
	gs = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	at = m.Env.PyObject_VectorcallMethod(m, k3, b+168, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		goto a1
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a1:
	gv = 255
	if at == 0 {
		av = gv
		goto f
	}
	bO = Fn2328(m, at, -1, 1)
	a = m.M
	if bO == 0 {
		c5 = at
		c6 = gv
		goto U
	}
	gw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gw {
		goto a2
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gx
	if gx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a2:
	gy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gy {
		q = bO
		goto i
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gz
	if gz != 0 {
		q = bO
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = bO
	goto i
cS:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[26])))
	x = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, g, kP)
	a = m.M
	if x == 0 {
		av = as
		goto f
	}
	kQ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[27])))
	kR = m.G5
	if a0 != kR {
		goto cY
	}
	kS = m.G5
	if x != kS {
		goto z
	}
	a1 = 1
A:
	gp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gp {
		goto a3
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gq
	if gq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	if a1 != 0 {
		goto aY
	}
	q = g
	goto i
cZ:
	k1 = m.Env.PyUnicode_Equal(m, x, a0)
	a = m.M
	a1 = base.B2i32(k1 != 0)
	goto A
z:
	K = m.Env.PyObject_RichCompare(m, x, a0, int32(2))
	a = m.M
	if K == 0 {
		c5 = x
		c6 = as
		goto U
	}
	kW = m.G11
	if K == kW {
		goto a4
	}
	kX = m.G12
	if K == kX {
		goto a4
	}
	kY = m.G5
	if K != kY {
		goto c0
	}
a4:
	kZ = m.G11
	c0 = base.B2i32(K == kZ)
c1:
	gl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gl {
		goto a5
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gm
	if gm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a5:
	gn = 0
	if c0 < gn {
		g2 = x
		g3 = gn
		goto aD
	}
	a1 = c0
	goto A
cY:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kT = m.G27
	if cZ == kT {
		goto z
	}
	kU = m.G26
	if cZ != kU {
		goto c2
	}
	if x != a0 {
		goto z
	}
	a1 = 1
	goto A
c2:
	kV = m.G10
	if cZ != kV {
		goto z
	}
	if x != a0 {
		goto cZ
	}
	a1 = 1
	goto A
c0:
	k0 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	c0 = k0
	goto c1
cM:
	gE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gE + 1
c3:
	gF = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	au = m.Env.PyObject_VectorcallMethod(m, k7, b+168, int32(-2147483646), int32(0))
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gG {
		goto a6
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gH
	if gH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	if au == 0 {
		b4 = c
		b5 = j
		b6 = e
		b7 = d
		b8 = q
		b9 = c1
		ca = 0
		cb = bJ
		cc = S
		cd = p
		ce = o
		cf = d
		cg = i
		goto n
	}
	gI = 0
	k8 = m.Env.PyDict_SetItem(m, o, au, S)
	a = m.M
	if !(gI <= k8) {
		g7 = au
		g8 = q
		g9 = c1
		ha = gI
		hb = S
		goto aA
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gJ {
		goto a7
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gK
	if gK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a7:
	gL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gL {
		a2 = q
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gM
	if gM != 0 {
		a2 = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	a2 = q
	goto s
bK:
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = c3
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = g1 + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = o
	ho = a3
	hp = a4
	hq = a5
	hr = bP
	hs = a6
	goto bC
}
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var he, b, cA, hf, bg, cB, bS, cC, bT, cD, hg, hh, bU, cE, bV, cF int32
	var bh, hi, hj, hk, hl, hm, cG, bW, bX, cH, hn, cI, cJ, bY, ap, aq int32
	var ho, hp, hq, hr, cK, V, hs, ht, hu, e, cL, hv, cM, cN, bi, bZ int32
	var hw, hx, hy, cO, cP, hz, hA, v, cQ, cR, cS, hB, hC, c, cT, b0 int32
	var cU, cV, cW, hD, cX, hE, cY, hF, hG, J, q, cZ, hH, b1, hI, aJ int32
	var c0, c1, hJ, hK, hL, c2, W, x, b2, c3, c4, c5, c6, hM, hN, hO int32
	var hP, c7, c8, bj, c9, da, db, dc, hQ, b3, hR, aK, dd, de, hS, hT int32
	var hU, df, C, hV, dg, hW, dh, hX, hY, i, di, dj, hZ, dk, h0, dl int32
	var h1, h2, y, b4, dm, h3, b5, h4, aL, dn, do, h5, h6, h7, dp, D int32
	var h8, dq, h9, dr, ia, ib, K, ds, dt, du, dv, ic, b6, id, aM, dw int32
	var dx, ie, ig, ih, dy, E, ii, dz, ij, dA, ik, il, ar, dB, dC, im int32
	var in, b7, b8, dD, dE, dF, dG, aN, as, dH, dI, dJ, r, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, io, dU, ip, dV, iq, ir, j, dW, is int32
	var it, dX, b9, iu, dY, dZ, iv, iw, ix, iy, iz, iA, iB, iC, d0, d1 int32
	var iD, s, d2, d3, d4, iE, d5, iF, d6, iG, iH, d7, d8, d9, ea, X int32
	var iI, ca, Y, iJ, eb, cb, ec, cc, ed, iK, Z, aa, ab, iL, ee, iM int32
	var ef, iN, iO, f, eg, at, eh, iP, ei, ej, iQ, bk, ek, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, cd, ez, eA, eB, ce int32
	var iR, L, F, iS, eC, iT, iU, iV, iW, iX, eD, cf, eE, eF, cg, eG int32
	var iY, eH, ch, eI, iZ, aO, eJ, i0, ci, eK, eL, bl, eM, eN, d, i1 int32
	var eO, i2, eP, i3, i4, N, eQ, i5, cj, i6, aP, eR, eS, i7, i8, i9 int32
	var eT, ac, z, eU, eV, eW, eX, ja, jb, jc, jd, eY, eZ, e0, e1, e2 int32
	var e3, je, ck, jf, aQ, e4, e5, jg, jh, ji, e6, G, jj, e7, jk, e8 int32
	var jl, jm, g, e9, fa, fb, jn, fc, jo, fd, jp, jq, w, cl, cm, fe int32
	var jr, cn, js, aR, ff, fg, jt, ju, jv, fh, H, jw, fi, jx, fj, jy int32
	var jz, O, fk, fl, fm, fn, fo, jA, co, jB, aS, fp, fq, jC, jD, jE int32
	var fr, I, jF, fs, jG, ft, jH, jI, au, fu, fv, jJ, jK, cp, cq, fw int32
	var fx, fy, fz, av, aT, fA, fB, fC, A, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, jL, fP, jM, fQ, jN, jO, k, fR, jP, jQ, fS int32
	var cr, jR, fT, fU, jS, jT, jU, jV, jW, jX, jY, jZ, fV, fW, j0, t int32
	var fX, fY, j1, fZ, j2, f0, j3, j4, f1, f2, cs, f3, f4, aw, j5, ct int32
	var ad, j6, f5, cu, f6, cv, f7, j7, bm, bn, bo, j8, f8, j9, f9, ka int32
	var kb, u, ga, ax, gb, kc, gc, gd, kd, bp, ge, gf, gg, gh, gi, gj int32
	var gk, gl, cw, ke, kf, kg, bq, gm, gn, gp, br, gq, gr, gs, bs, bt int32
	var bu, bv, bw, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, bx, by, bz, bA, bB, bC, gH, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var gI, gJ, a2, a3, a4, a5, a6, a7, a8, ay, az, aA, aB, aC, aD, aE int32
	var gK, gL, a9, ba, ae, bb, bc, af, gM, gN, gO, gP, cx, P, Q, R int32
	var S, T, gQ, gR, aF, aG, aH, aI, bD, bE, bF, bG, bH, bI, bJ, gS int32
	var gT, ag, ah, ai, aj, ak, al, gU, gV, h, l, n, o, p, gW, kh int32
	var cy, bK, cz, bL, bM, gX, am, an, ao, gY, gZ, g0, U, B, bN, g1 int32
	var g2, bO, g3, g4, bd, bP, ki, kj, kk, bQ, g5, g6, bR, g7, g8, g9 int32
	var be, bf int32
	var kl, km, kn, ha, hb, ko, kp, hc, hd int64
	var kq, kr float64
	_, _ = hk, kk
	he = m.G0
	b = he - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cA = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hf
	kl = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kl
	if l3 == 0 {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg < 0 {
		goto i
	}
	if bg == 0 {
		goto J
	}
	cB = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto K
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 26650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh + 18628
	hi = m.G13
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, bh+88888, b)
	a = m.M
j:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bR == 0 {
		goto q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < g7 {
		goto q
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g8
	if g8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	g9 = m.G1
	Fn3185(m, g9+26513, 517, g9+1049)
	a = m.M
	be = 0
	bf = b
k:
	m.G0 = bf + 80
	return be
i:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bQ == 0 {
		goto j
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g5 {
		goto j
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g6
	if g6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP + 26650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP + 18628
	ki = m.G13
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, bP+88888, b+32)
	a = m.M
	goto i
a1:
	bd = ap + 2
	goto c
a2:
	bd = ap + 3
	goto c
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 0 {
		goto a3
	}
	hs = m.G1
	ht = m.G6
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+36336)
	a = m.M
L:
	g0 = m.G1
	Fn3185(m, g0+26513, 518, g0+1049)
	a = m.M
	U = 0
	B = b
m:
	bN = *(*int32)(unsafe.Add(a, uint32(B)+56))
	if bN == 0 {
		goto r
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g1 {
		goto r
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g2
	if g2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if bO == 0 {
		be = U
		bf = B
		goto k
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g3 {
		be = U
		bf = B
		goto k
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g4
	if g4 != 0 {
		be = U
		bf = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	be = U
	bf = B
	goto k
M:
	cG = (2 - l2) & 3
	if cG == 0 {
		bY = l2
		goto a4
	}
	bW = l2
	bX = b + 56 + l2<<2
	cH = cG
a5:
	hn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hn == 0 {
		bd = bW
		goto c
	}
	cI = bW + 1
	cJ = cH + -1
	if cJ != 0 {
		bW = cI
		bX = bX + 4
		cH = cJ
		goto a5
	}
	bY = cI
a4:
	if uint32(l2+1) < 3 {
		goto l
	}
	ap = bY
	aq = b + 56 + bY<<2
a6:
	ho = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ho == 0 {
		bd = ap
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if hp != 0 {
		goto a7
	}
	bd = ap + 1
	goto c
aY:
	hl = m.G1
	hm = Fn3225(m, l3, cB, b+64, b+56, l2, bg, hl+26650)
	a = m.M
	if hm < 0 {
		goto i
	}
	goto M
J:
	if l2 != 2 {
		goto a0
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cE + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cF {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cF + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	goto l
K:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cD {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cD + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	hg = m.G1
	hh = Fn3225(m, l3, cB, b+64, b+56, l2, bg, hg+26650)
	a = m.M
	if hh < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto M
aZ:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cC + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	goto K
a7:
	hq = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if hq == 0 {
		goto a1
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if hr == 0 {
		goto a2
	}
	cK = ap + 4
	if cK != 2 {
		ap = cK
		aq = aq + 16
		goto a6
	}
	goto l
a3:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cL + 1
bc:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cM = b + 68
	cN = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[30])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[31])))
	if bZ != hw {
		goto bd
	}
	cO = 24
be:
	cP = *(*int32)(unsafe.Add(a, uint32(bi+cO)))
	if cP == 0 {
		goto N
	}
	hz = m.T0[cP].(func(*base.Module, int32, int32, int32, int32) int32)(m, bi, cM, -2147483646, 0)
	a = m.M
	v = hz
bf:
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto O
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	if v == 0 {
		goto L
	}
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cS + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hv
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = m.Env.PyObject_VectorcallMethod(m, hC, b+64, int32(-2147483646), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto s
	}
	b0 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		cV = b0
		goto bh
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU
bh:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if c == 0 {
		goto L
	}
	hD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[33])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cY == 0 {
		goto bi
	}
	hF = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	J = hF
bj:
	q = 0
	if J != 0 {
		goto bk
	}
	h = c
	l = q
	n = b
	o = 519
	p = 0
a:
	gW = m.G1
	Fn3185(m, gW+26513, o, gW+1049)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = h
	bK = l
	cz = kh
	bL = n
	bM = p
bl:
	if 1073741823 < cz {
		am = bK
		an = bL
		ao = bM
		goto t
	}
	gX = cz + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gX
	if gX != 0 {
		am = bK
		an = bL
		ao = bM
		goto t
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	am = bK
	an = bL
	ao = bM
t:
	if ao == 0 {
		U = am
		B = an
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		U = am
		B = an
		goto m
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		U = am
		B = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = am
	B = an
	goto m
N:
	hA = m.Env.PyObject_VectorcallDict(m, bi, cM, int32(-2147483646), int32(0))
	a = m.M
	v = hA
	goto bf
bd:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if hx&8 == 0 {
		goto N
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	cO = hy
	goto be
bi:
	hG = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	J = hG
	goto bj
bk:
	cZ = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[34])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35])))
	hI = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hH, b1, hI)
	a = m.M
	if aJ == 0 {
		goto bm
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c0 {
		W = aJ
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c0 + 1
	W = aJ
P:
	x = Fn3265(m, J, W)
	a = m.M
	if x != 0 {
		goto bn
	}
	b2 = 0
	bx = b2
	by = J
	bz = b2
	bA = b2
	bB = 519
	bC = W
u:
	gH = 0
	aU = bx
	aV = by
	aW = gH
	aX = bz
	aY = bA
	aZ = bB
	a0 = gH
	a1 = bC
Q:
	gI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gI {
		a2 = aU
		a3 = aW
		a4 = aX
		a5 = aY
		a6 = aZ
		a7 = a0
		a8 = a1
		goto v
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gJ
	if gJ != 0 {
		a2 = aU
		a3 = aW
		a4 = aX
		a5 = aY
		a6 = aZ
		a7 = a0
		a8 = a1
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	a2 = aU
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	a8 = a1
v:
	if a3 == 0 {
		a9 = a2
		ba = a4
		ae = a5
		bb = a6
		bc = a7
		af = a8
		goto w
	}
	ay = a2
	az = a3
	aA = a4
	aB = a5
	aC = a6
	aD = a7
	aE = a8
x:
	gK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gK {
		a9 = ay
		ba = aA
		ae = aB
		bb = aC
		bc = aD
		af = aE
		goto w
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gL
	if gL != 0 {
		a9 = ay
		ba = aA
		ae = aB
		bb = aC
		bc = aD
		af = aE
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a9 = ay
	ba = aA
	ae = aB
	bb = aC
	bc = aD
	af = aE
w:
	if af == 0 {
		goto y
	}
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gM {
		goto y
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gN
	if gN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gO {
		goto z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gP
	if gP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	cx = 0
	if a9 == cx {
		aF = cx
		aG = ba
		aH = bb
		aI = bc
		goto n
	}
	P = a9
	Q = cx
	R = ba
	S = bb
	T = bc
d:
	gQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gQ {
		aF = Q
		aG = R
		aH = S
		aI = T
		goto n
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gR
	if gR != 0 {
		aF = Q
		aG = R
		aH = S
		aI = T
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aF = Q
	aG = R
	aH = S
	aI = T
n:
	if aG == 0 {
		ag = c
		ah = q
		ai = aF
		aj = b
		ak = aH
		al = aI
		goto A
	}
	bD = c
	bE = q
	bF = aF
	bG = b
	bH = aG
	bI = aH
	bJ = aI
bo:
	gS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gS {
		ag = bD
		ah = bE
		ai = bF
		aj = bG
		ak = bI
		al = bJ
		goto A
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gT
	if gT != 0 {
		ag = bD
		ah = bE
		ai = bF
		aj = bG
		ak = bI
		al = bJ
		goto A
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	ag = bD
	ah = bE
	ai = bF
	aj = bG
	ak = bI
	al = bJ
A:
	if ai == 0 {
		h = ag
		l = ah
		n = aj
		o = ak
		p = al
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		h = ag
		l = ah
		n = aj
		o = ak
		p = al
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		h = ag
		l = ah
		n = aj
		o = ak
		p = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = ag
	l = ah
	n = aj
	o = ak
	p = al
	goto a
R:
	bx = gC
	by = gD
	bz = gE
	bA = gF
	bB = gG
	bC = 0
	goto u
S:
	gC = gy
	gD = gz
	gE = gA
	gF = 0
	gG = gB
	goto R
T:
	gx = 0
	gy = gx
	gz = gv
	gA = gx
	gB = gw
	goto S
U:
	gv = J
	gw = 519
	goto T
bm:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bp
	}
	hJ = m.G15
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, c1, hK)
	a = m.M
	if hL == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c2 = Fn3191(m, b1)
	a = m.M
	if c2 == 0 {
		goto U
	}
	W = c2
	goto P
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c3 {
		goto V
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c4
	if c4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c5 {
		goto W
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c6
	if c6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	hM = m.G11
	if x == hM {
		goto X
	}
	hN = m.G12
	if x == hN {
		goto X
	}
	hO = m.G5
	if x != hO {
		goto bq
	}
X:
	hP = m.G11
	c9 = base.B2i32(x == hP)
br:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if c9 != 0 {
		goto bs
	}
	d = 0
e:
	i1 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[33])))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if eP == 0 {
		goto bt
	}
	i3 = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	N = i3
bu:
	if N != 0 {
		goto bv
	}
	h = c
	l = q
	n = b
	o = 529
	p = d
	goto a
bq:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if c7 <= c8 {
		c9 = c8
		goto br
	}
	bj = 0
	a2 = bj
	a3 = x
	a4 = bj
	a5 = bj
	a6 = 519
	a7 = c7
	a8 = bj
	goto v
B:
	h = c
	l = q
	n = b
	o = 520
	p = 0
	goto a
Z:
	gy = i
	gz = y
	gA = 0
	gB = 520
	goto S
aa:
	gC = i
	gD = y
	gE = K
	gF = 0
	gG = 521
	goto R
ab:
	gu = 0
	P = N
	Q = gu
	R = gu
	S = 529
	T = d
	goto d
o:
	gt = 0
	ay = bs
	az = bt
	aA = bu
	aB = gt
	aC = bv
	aD = bw
	aE = gt
	goto x
ac:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e1 {
		goto ad
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e2
	if e2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	if e0 != 0 {
		goto bw
	}
	br = d
ae:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if gq <= 1073741823 {
		goto bx
	}
	am = c
	an = b
	ao = br
	goto t
af:
	Fn3236(m, X, aa, Z, ab)
	a = m.M
	h = c
	l = q
	n = b
	o = 524
	p = r
	goto a
bs:
	dc = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[34])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[36])))
	hR = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, b3, hR)
	a = m.M
	if aK == 0 {
		goto by
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dd {
		C = aK
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dd + 1
	C = aK
ag:
	hV = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[37])))
	hW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dh == 0 {
		goto bz
	}
	hX = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, C, dg)
	a = m.M
	i = hX
bA:
	if i != 0 {
		goto bB
	}
	gv = C
	gw = 520
	goto T
by:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bC
	}
	hS = m.G15
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, de, hT)
	a = m.M
	if hU == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	df = Fn3191(m, b3)
	a = m.M
	if df == 0 {
		goto B
	}
	C = df
	goto ag
bz:
	hY = m.Env.PyObject_GetAttr(m, C, dg)
	a = m.M
	i = hY
	goto bA
bB:
	di = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < di {
		goto ah
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dj
	if dj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	hZ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[38])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dl == 0 {
		goto bD
	}
	h1 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, c, dk)
	a = m.M
	y = h1
bE:
	if y != 0 {
		goto bF
	}
	b4 = 0
	P = i
	Q = b4
	R = b4
	S = 520
	T = b4
	goto d
bD:
	h2 = m.Env.PyObject_GetAttr(m, c, dk)
	a = m.M
	y = h2
	goto bE
bF:
	dm = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[34])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[36])))
	h4 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, h3, b5, h4)
	a = m.M
	if aL == 0 {
		goto bG
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dn {
		D = aL
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dn + 1
	D = aL
ai:
	h8 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[39])))
	h9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if dr == 0 {
		goto bH
	}
	ia = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, D, dq)
	a = m.M
	K = ia
bI:
	ds = 0
	if K != 0 {
		goto bJ
	}
	bx = i
	by = y
	bz = 0
	bA = D
	bB = 520
	bC = ds
	goto u
bG:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bK
	}
	h5 = m.G15
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_GivenExceptionMatches(m, do, h6)
	a = m.M
	if h7 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dp = Fn3191(m, b5)
	a = m.M
	if dp == 0 {
		goto Z
	}
	D = dp
	goto ai
bH:
	ib = m.Env.PyObject_GetAttr(m, D, dq)
	a = m.M
	K = ib
	goto bI
bJ:
	dt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	dv = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[34])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[36])))
	id = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b6, id)
	a = m.M
	if aM == 0 {
		goto bL
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		E = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dw + 1
	E = aM
ak:
	ii = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[40])))
	ij = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dA == 0 {
		goto bM
	}
	ik = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, E, dz)
	a = m.M
	ar = ik
bN:
	if ar != 0 {
		goto bO
	}
	bx = i
	by = y
	bz = K
	bA = E
	bB = 521
	bC = ds
	goto u
bL:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bP
	}
	ie = m.G15
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dx, ig)
	a = m.M
	if ih == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dy = Fn3191(m, b6)
	a = m.M
	if dy == 0 {
		goto aa
	}
	E = dy
	goto ak
bM:
	il = m.Env.PyObject_GetAttr(m, E, dz)
	a = m.M
	ar = il
	goto bN
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	im = *(*int32)(unsafe.Add(a, uint32(i)+4))
	in = m.G28
	if im == in {
		goto bQ
	}
	aN = i
	as = 0
	dH = -2147483645
	dI = b + 64 | 4
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	dJ = 0
	r = Fn3178(m, aN, dI, dH, dJ)
	a = m.M
	if as == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dM {
		goto am
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dN
	if dN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dQ {
		goto ao
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dR
	if dR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ap:
	if r == 0 {
		goto B
	}
	io = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[41])))
	ip = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dV == 0 {
		goto bS
	}
	iq = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, e, dU)
	a = m.M
	j = iq
bT:
	if j != 0 {
		goto bU
	}
	h = c
	l = q
	n = b
	o = 522
	p = r
	goto a
bQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dD + 1
bV:
	dE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dE {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dE + 1
bW:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	aN = b7
	as = b8
	dH = 4
	dI = b + 64
	goto bR
bS:
	ir = m.Env.PyObject_GetAttr(m, e, dU)
	a = m.M
	j = ir
	goto bT
bU:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	is = m.G26
	it = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[42])))
	if dW != is {
		goto bX
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b9&1 == 0 {
		goto bY
	}
	iu = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = iu
f:
	if s != 0 {
		goto bZ
	}
	d2 = 0
	bs = d2
	bt = j
	bu = d2
	bv = 522
	bw = r
	goto o
b0:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dY != 0 {
		goto b1
	}
	d1 = d0
b2:
	iD = m.Env.PyLong_FromLong(m, d1+-1)
	a = m.M
	s = iD
	goto f
bX:
	iA = m.G27
	if dW != iA {
		goto b3
	}
	kq = *(*float64)(unsafe.Add(a, uint32(j)+8))
	iB = m.Env.PyFloat_FromDouble(m, base.F64_add(kq, float64(-1)))
	a = m.M
	s = iB
	goto f
bY:
	dY = b9 & 2
	dZ = int32(uint32(b9) >> 3)
	if dZ == 1 {
		goto b0
	}
	if dZ != 2 {
		goto b4
	}
	km = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	kn = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	ha = km<<30 | kn
	if dY != 0 {
		goto b5
	}
	hb = ha
b6:
	iv = m.Env.PyLong_FromLongLong(m, hb+-1)
	a = m.M
	s = iv
	goto f
b4:
	iw = m.G26
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+48))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	iz = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, j, dX)
	a = m.M
	s = iz
	goto f
b5:
	hb = 0 - ha
	goto b6
b3:
	iC = m.Env.PyNumber_InPlaceSubtract(m, j, dX)
	a = m.M
	s = iC
	goto f
b1:
	d1 = 0 - d0
	goto b2
bZ:
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		goto ar
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d4
	if d4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	iE = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[41])))
	iF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iF)+76))
	if d6 == 0 {
		goto b7
	}
	iG = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, e, d5, s)
	a = m.M
	d7 = iG
b8:
	d8 = 0
	if d8 <= d7 {
		goto b9
	}
	P = s
	Q = d8
	R = 0
	S = 522
	T = r
	goto d
b7:
	iH = m.Env.PyObject_SetAttr(m, e, d5, s)
	a = m.M
	d7 = iH
	goto b8
b9:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ca = iI
ca:
	Y = *(*int32)(unsafe.Add(a, uint32(ca)))
	if Y == 0 {
		goto cb
	}
	iJ = m.G5
	if Y != iJ {
		goto cc
	}
cb:
	eb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if eb != 0 {
		ca = eb
		goto ca
	}
	cb = 0
	Z = cb
	aa = cb
	ab = cb
cd:
	iL = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[43])))
	iM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if ef == 0 {
		goto ce
	}
	iN = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, e, ee)
	a = m.M
	f = iN
cf:
	if f == 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eg + 1
cg:
	at = m.Env.PyList_New(m, int32(1))
	a = m.M
	if at == 0 {
		goto ch
	}
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eh + 1
ci:
	iP = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(iP))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	iQ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bk = m.Env.PyObject_VectorcallMethod(m, iQ, b+64, int32(-2147483644), int32(0))
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		goto at
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	em = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < em {
		goto au
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = en
	if en != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto av
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	if bk == 0 {
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eq {
		goto aw
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = er
	if er != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aw:
	if aa == 0 {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < es {
		goto D
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	if Z == 0 {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eu {
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if ab == 0 {
		d = r
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ew {
		d = r
		goto e
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ex
	if ex != 0 {
		d = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = r
	goto e
cc:
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ec {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ec + 1
cj:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ed {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ed + 1
ck:
	iK = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	aa = cc
	ab = iK
	goto cd
ce:
	iO = m.Env.PyObject_GetAttr(m, e, ee)
	a = m.M
	f = iO
	goto cf
b:
	ce = *(*int32)(unsafe.Add(a, uint32(X)+88))
	iR = m.G54
	if ce == 0 {
		goto af
	}
	L = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	F = *(*int32)(unsafe.Add(a, uint32(iR)))
	if L != F {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = 0
	bl = ce
cm:
	eM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eM {
		goto F
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
F:
	Fn3236(m, X, aa, Z, ab)
	a = m.M
	d = r
	goto e
ch:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto b
	}
	cd = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		eA = cd
		goto cn
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ez {
		goto b
	}
	eA = ez
cn:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
cl:
	iS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iS)+84))
	if eC&67108864 == 0 {
		goto co
	}
	iT = Fn3226(m, L, F)
	a = m.M
	ci = iT
ax:
	if ci == 0 {
		goto af
	}
	eK = *(*int32)(unsafe.Add(a, uint32(X)+88))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = eL
	if eK == eL {
		goto F
	}
	bl = eK
	goto cm
co:
	iU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < iV {
		goto p
	}
	if -1 < eC {
		goto p
	}
	iW = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if iW&1073741824 == 0 {
		goto p
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if iX&64 == 0 {
		goto p
	}
	eD = 1
	if L == F {
		aO = eD
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if cf == 0 {
		goto cp
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if eF < 1 {
		aO = eE
		goto g
	}
	cg = cf + 16
	eG = eF
cq:
	iY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if iY == F {
		goto cr
	}
	eH = eG + -1
	if eH == 0 {
		aO = eE
		goto g
	}
	cg = cg + 4
	eG = eH
	goto cq
p:
	i0 = m.Env.PyErr_GivenExceptionMatches(m, L, F)
	a = m.M
	ci = i0
	goto ax
ay:
	ci = eJ
	goto ax
g:
	eJ = aO
	goto ay
cp:
	ch = L
cs:
	if ch == 0 {
		goto ct
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if eI != F {
		ch = eI
		goto cs
	}
	aO = eD
	goto g
cr:
	eJ = 1
	goto ay
ct:
	iZ = m.G18
	aO = base.B2i32(F == iZ)
	goto g
bt:
	i4 = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	N = i4
	goto bu
bv:
	eQ = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[34])))
	cj = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[46])))
	i6 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, i5, cj, i6)
	a = m.M
	if aP == 0 {
		goto cu
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eR {
		ac = aP
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eR + 1
	ac = aP
az:
	z = Fn3265(m, N, ac)
	a = m.M
	if z != 0 {
		goto cv
	}
	P = N
	Q = ac
	R = 0
	S = 529
	T = d
	goto d
cu:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto cw
	}
	i7 = m.G15
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, eS, i8)
	a = m.M
	if i9 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eT = Fn3191(m, cj)
	a = m.M
	if eT == 0 {
		goto ab
	}
	ac = eT
	goto az
cv:
	eU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eU {
		goto aA
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eV
	if eV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	eW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eW {
		goto aB
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eX
	if eX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aB:
	ja = m.G11
	if z == ja {
		goto aC
	}
	jb = m.G12
	if z == jb {
		goto aC
	}
	jc = m.G5
	if z != jc {
		goto cx
	}
aC:
	jd = m.G11
	e0 = base.B2i32(z == jd)
	goto ac
cx:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eY <= eZ {
		e0 = eZ
		goto ac
	}
	aF = eY
	aG = z
	aH = 529
	aI = d
	goto n
aD:
	gs = 0
	ay = w
	az = g
	aA = gs
	aB = gs
	aC = 531
	aD = d
	aE = O
	goto x
cy:
	Fn3236(m, aw, bn, bm, bo)
	a = m.M
	h = c
	l = q
	n = b
	o = 534
	p = A
	goto a
bw:
	e3 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[34])))
	ck = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[36])))
	jf = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, je, ck, jf)
	a = m.M
	if aQ == 0 {
		goto cz
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		G = aQ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e4 + 1
	G = aQ
aE:
	jj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[37])))
	jk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e8 == 0 {
		goto cA
	}
	jl = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, G, e7)
	a = m.M
	g = jl
cB:
	if g != 0 {
		goto cC
	}
	e9 = 0
	P = G
	Q = e9
	R = e9
	S = 530
	T = d
	goto d
cz:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto aF
	}
	jg = m.G15
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_GivenExceptionMatches(m, e5, jh)
	a = m.M
	if ji != 0 {
		goto cD
	}
	h = c
	l = q
	n = b
	o = 530
	p = d
	goto a
aF:
	e6 = Fn3191(m, ck)
	a = m.M
	if e6 != 0 {
		G = e6
		goto aE
	}
	h = c
	l = q
	n = b
	o = 530
	p = d
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cA:
	jm = m.Env.PyObject_GetAttr(m, G, e7)
	a = m.M
	g = jm
	goto cB
cC:
	fa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fa {
		goto aG
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fb
	if fb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	jn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[38])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fd == 0 {
		goto cE
	}
	jp = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, c, fc)
	a = m.M
	w = jp
cF:
	cl = 530
	cm = 0
	if w != 0 {
		goto cG
	}
	bs = 0
	bt = g
	bu = cm
	bv = cl
	bw = d
	goto o
cE:
	jq = m.Env.PyObject_GetAttr(m, c, fc)
	a = m.M
	w = jq
	goto cF
cG:
	fe = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[34])))
	cn = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[36])))
	js = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jr, cn, js)
	a = m.M
	if aR == 0 {
		goto cH
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ff {
		H = aR
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ff + 1
	H = aR
aH:
	jw = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[47])))
	jx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if fj == 0 {
		goto cI
	}
	jy = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, H, fi)
	a = m.M
	O = jy
cJ:
	fk = 0
	if O != 0 {
		goto cK
	}
	fl = 0
	aU = w
	aV = H
	aW = g
	aX = fk
	aY = fl
	aZ = 530
	a0 = d
	a1 = fl
	goto Q
cH:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto cL
	}
	jt = m.G15
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, fg, ju)
	a = m.M
	if jv == 0 {
		bs = w
		bt = g
		bu = cm
		bv = cl
		bw = d
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	fh = Fn3191(m, cn)
	a = m.M
	if fh == 0 {
		bs = w
		bt = g
		bu = cm
		bv = cl
		bw = d
		goto o
	}
	H = fh
	goto aH
cI:
	jz = m.Env.PyObject_GetAttr(m, H, fi)
	a = m.M
	O = jz
	goto cJ
cK:
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto aI
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aI:
	fo = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[34])))
	co = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[36])))
	jB = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jA, co, jB)
	a = m.M
	if aS == 0 {
		goto cM
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fp {
		I = aS
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fp + 1
	I = aS
aJ:
	jF = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[40])))
	jG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if ft == 0 {
		goto cN
	}
	jH = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, I, fs)
	a = m.M
	au = jH
cO:
	if au != 0 {
		goto cP
	}
	aU = w
	aV = I
	aW = g
	aX = fk
	aY = 0
	aZ = 531
	a0 = d
	a1 = O
	goto Q
cM:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto cQ
	}
	jC = m.G15
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, fq, jD)
	a = m.M
	if jE == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	fr = Fn3191(m, co)
	a = m.M
	if fr == 0 {
		goto aD
	}
	I = fr
	goto aJ
cN:
	jI = m.Env.PyObject_GetAttr(m, I, fs)
	a = m.M
	au = jI
	goto cO
cP:
	fu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aK:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jK = m.G28
	if jJ == jK {
		goto cR
	}
	av = 0
	aT = g
	fA = b + 64 | 4
	fB = -2147483645
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	fC = 0
	A = Fn3178(m, aT, fA, fB, fC)
	a = m.M
	if av == fC {
		goto G
	}
	fD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fD {
		goto G
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fE
	if fE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
G:
	fF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aL:
	fH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fH {
		goto aM
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fI
	if fI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	fJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	fL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fL {
		goto aO
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fM
	if fM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aO:
	if A != 0 {
		goto cT
	}
	h = c
	l = q
	n = b
	o = 530
	p = d
	goto a
cR:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fw {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fw + 1
cU:
	fx = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fx {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fx + 1
cV:
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fy {
		goto aP
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fz
	if fz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	av = cq
	aT = cp
	fA = b + 64
	fB = 4
	goto cS
cT:
	if d == 0 {
		goto H
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fN {
		goto H
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fO
	if fO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	jL = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[41])))
	jM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if fQ == 0 {
		goto cW
	}
	jN = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, e, fP)
	a = m.M
	k = jN
cX:
	if k != 0 {
		goto cY
	}
	h = c
	l = q
	n = b
	o = 532
	p = A
	goto a
cW:
	jO = m.Env.PyObject_GetAttr(m, e, fP)
	a = m.M
	k = jO
	goto cX
cY:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jP = m.G26
	jQ = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[42])))
	if fR != jP {
		goto cZ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cr&1 == 0 {
		goto c0
	}
	jR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	t = jR
h:
	if t != 0 {
		goto c1
	}
	bD = c
	bE = q
	bF = 0
	bG = b
	bH = k
	bI = 532
	bJ = A
	goto bo
c2:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fT != 0 {
		goto c3
	}
	fW = fV
c4:
	j0 = m.Env.PyLong_FromLong(m, fW+-1)
	a = m.M
	t = j0
	goto h
cZ:
	jX = m.G27
	if fR != jX {
		goto c5
	}
	kr = *(*float64)(unsafe.Add(a, uint32(k)+8))
	jY = m.Env.PyFloat_FromDouble(m, base.F64_add(kr, float64(-1)))
	a = m.M
	t = jY
	goto h
c0:
	fT = cr & 2
	fU = int32(uint32(cr) >> 3)
	if fU == 1 {
		goto c2
	}
	if fU != 2 {
		goto c6
	}
	ko = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	kp = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	hc = ko<<30 | kp
	if fT != 0 {
		goto c7
	}
	hd = hc
c8:
	jS = m.Env.PyLong_FromLongLong(m, hd+-1)
	a = m.M
	t = jS
	goto h
c6:
	jT = m.G26
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+48))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	jW = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, k, fS)
	a = m.M
	t = jW
	goto h
c7:
	hd = 0 - hc
	goto c8
c5:
	jZ = m.Env.PyNumber_InPlaceSubtract(m, k, fS)
	a = m.M
	t = jZ
	goto h
c3:
	fW = 0 - fV
	goto c4
c1:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aQ:
	j1 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[41])))
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(j2)+76))
	if f0 == 0 {
		goto c9
	}
	j3 = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, e, fZ, t)
	a = m.M
	f1 = j3
da:
	f2 = 0
	if f2 <= f1 {
		goto db
	}
	cs = 0
	ay = cs
	az = t
	aA = f2
	aB = cs
	aC = 532
	aD = A
	aE = cs
	goto x
c9:
	j4 = m.Env.PyObject_SetAttr(m, e, fZ, t)
	a = m.M
	f1 = j4
	goto da
db:
	f3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f3 {
		goto aR
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f4
	if f4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	ct = j5
dc:
	ad = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ad == 0 {
		goto dd
	}
	j6 = m.G5
	if ad != j6 {
		goto de
	}
dd:
	f5 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if f5 != 0 {
		ct = f5
		goto dc
	}
	cu = 0
	bm = cu
	bn = cu
	bo = cu
df:
	j8 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[43])))
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if f9 == 0 {
		goto dg
	}
	ka = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, e, f8)
	a = m.M
	u = ka
dh:
	if u == 0 {
		goto aS
	}
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ga + 1
di:
	ax = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ax == 0 {
		cw = u
		goto aT
	}
	gb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gb {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gb + 1
dj:
	kc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(kc))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	kd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bp = m.Env.PyObject_VectorcallMethod(m, kd, b+64, int32(-2147483644), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto aU
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aU:
	gg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gg {
		goto aV
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gh
	if gh != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	gi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gi {
		goto aW
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gj
	if gj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aW:
	if bp == 0 {
		goto aS
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aX:
	Fn3166(m, bn)
	a = m.M
	Fn3166(m, bm)
	a = m.M
	Fn3166(m, bo)
	a = m.M
	br = A
	goto ae
de:
	f6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f6 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = f6 + 1
dk:
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < f7 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = f7 + 1
dl:
	j7 = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	bm = ad
	bn = cv
	bo = j7
	goto df
dg:
	kb = m.Env.PyObject_GetAttr(m, e, f8)
	a = m.M
	u = kb
	goto dh
aT:
	Fn3166(m, cw)
	a = m.M
	Fn3166(m, cw)
	a = m.M
	ke = m.G54
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = Fn3227(m, aw, kf)
	a = m.M
	if kg == 0 {
		goto cy
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = gm
	if bq == gm {
		goto I
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gn {
		goto I
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gp
	if gp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
I:
	Fn3236(m, aw, bn, bm, bo)
	a = m.M
	br = A
	goto ae
aS:
	cw = 0
	goto aT
bx:
	gr = gq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	cy = c
	bK = c
	cz = gr
	bL = b
	bM = br
	goto bl
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, gP, c, a4, a5, a6, bA, a7, bB, a8, bC, a9, bD, ba, bE, gQ int32
	var gR, bF, gS, bG, gT, bH, bb, bI, gU, bJ, gV, bK, bc, bL, gW, bM int32
	var gX, bN, bd, bO, gY, bP, gZ, bQ, be, g0, av, g1, g2, g3, aw, bR int32
	var bS, R, ax, bT, bU, ay, bV, bW, bX, az, bY, bZ, b0, b1, aA, b2 int32
	var bf, bg, bh, bi, bj, b3, g4, b4, g5, b5, bk, g6, b6, g7, b7, bl int32
	var g8, b8, g9, b9, bm, ha, ca, hb, cb, p, j, k, X, b, cc, cd int32
	var ce, hc, hd, S, cf, T, he, cg, ch, ci, hf, hg, hh, aB, cj, ck int32
	var aC, cl, cm, aD, cn, co, aE, cp, cq, cr, cs, hi, hj, e, Y, ct int32
	var cu, hk, hl, cv, hm, bn, hn, Z, cw, cx, ho, hp, hq, cy, r, hr int32
	var hs, bo, bp, cz, cA, cB, cC, aa, U, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, d, ht, hu, cM, hv, cN, hw, hx, cO, cP, hy, cQ, hz, cR int32
	var hA, hB, cS, cT, cU, hC, bq, hD, ab, cV, cW, hE, hF, hG, hH, hI int32
	var cX, s, hJ, cY, hK, cZ, hL, hM, x, hN, c0, c1, hO, c2, hP, c3 int32
	var hQ, hR, c4, hS, c5, c6, hT, c7, hU, c8, hV, hW, hX, hY, c9, da int32
	var hZ, h0, db, h1, dc, h2, h3, dd, de, h4, h5, h6, h7, df, dg, dh int32
	var h8, aF, h9, di, ia, ib, ic, id, dj, dk, ie, dl, ig, dm, ih, ii int32
	var dn, do, dp, dq, dr, ij, ds, ik, il, dt, du, dv, dw, dx, im, dy int32
	var in, io, dz, aG, ip, dA, iq, dB, ir, is, n, it, iu, iv, iw, dC int32
	var dD, dE, dF, ix, dG, iy, dH, iz, iA, D, iB, iC, E, dI, dJ, iD int32
	var dK, iE, dL, iF, iG, dM, dN, dO, dP, dQ, dR, dS, iH, dT, iI, iJ int32
	var dU, dV, iK, dW, iL, dX, iM, iN, iO, iP, dY, dZ, d0, d1, d2, iQ int32
	var d3, iR, iS, d4, d5, d6, d7, d8, iT, d9, iU, iV, ea, eb, ec, ed int32
	var ee, iW, ef, iX, iY, eg, eh, ei, ej, ek, iZ, el, i0, i1, em, en int32
	var eo, i2, i3, ac, ad, ep, eq, br, bs, er, es, aH, F, ae, aI, G int32
	var et, eu, i4, ev, i5, ew, i6, i7, ex, ey, ez, eA, eB, eC, eD, i8 int32
	var eE, i9, ja, eF, eG, eH, eI, eJ, jb, eK, jc, jd, eL, eM, eN, eO int32
	var eP, je, eQ, jf, jg, eR, eS, eT, jh, ji, af, ag, eU, eV, bt, bu int32
	var eW, eX, aJ, H, ah, aK, I, eY, eZ, jj, e0, jk, e1, jl, jm, e2 int32
	var e3, e4, e5, jn, e6, jo, e7, jp, jq, jr, js, e8, e9, jt, ju, jv int32
	var jw, fa, fb, fc, jx, bv, fd, jy, jz, aL, fe, ff, jA, jB, bw, fg int32
	var jC, jD, aM, jE, fh, jF, fi, fj, i, jG, fk, jH, fl, jI, jJ, fm int32
	var fn, jK, jL, jM, jN, fo, fp, fq, fr, jO, jP, ai, aj, fs, ft, bx int32
	var by, fu, fv, aN, J, ak, aO, K, fw, fx, jQ, fy, jR, fz, jS, jT int32
	var fA, fB, fC, fD, jU, fE, jV, fF, jW, jX, L, jY, jZ, N, fG, fH int32
	var j0, fI, j1, fJ, j2, j3, fK, fL, fM, fN, j4, fO, j5, fP, j6, j7 int32
	var l, fQ, j8, fR, j9, ka, kb, fS, al, fT, kc, fU, kd, ke, kf, y int32
	var fV, fW, fX, fY, fZ, f0, kg, f1, kh, f2, ki, kj, o, f3, f4, kk int32
	var kl, O, f5, bz, f6, f7, f8, km, f9, kn, ga, ko, kp, gb, gc, gd int32
	var am, ge, gf, gg, gh, gi, aP, gj, gk, gl, f, g, h, z, A, B int32
	var C, gm, gn, gp, gq, q, t, u, v, w, gr, gs, aQ, aR, aS, aT int32
	var an, ao, ap, aq, gt, gu, aU, ar, as, gv, aV, P, aW, aX, aY, gw int32
	var gx, gy, gz, V, W, at, gA, gB, gC, gD, aZ, gE, gF, a0, gG, gH int32
	var a1, gI, gJ, a2, gK, gL, a3, gM, gN, au int32
	var gO, kq, kr, ks int64
	_, _, _ = g3, he, hh
	Q = 0
	gP = m.G0
	c = gP - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Q
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = gO
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gO
	a4 = m.G1
	kq = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ks
	if l3 == Q {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto i
	}
	if a5 == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 68419
	he = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	cg = T + 4318
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cg
	if l2 < 1 {
		goto aE
	}
	ch = 5
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ch
	if l2 < 1 {
		goto aG
	}
	ci = T + 18628
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	hf = m.G13
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, T+88888, c)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aB == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aC == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aD == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aE == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	cr = m.G1
	Fn3332(m, cr+63653, 17, cr+682)
	a = m.M
	au = 0
f:
	m.G0 = c + 128
	return au
n:
	gA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gA {
		goto K
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gB
	if gB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	if W == 0 {
		goto o
	}
	gC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gC {
		goto o
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gD
	if gD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aZ == 0 {
		goto p
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gE {
		goto p
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gF
	if gF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if a0 == 0 {
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gG {
		goto q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gH
	if gH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if a1 == 0 {
		goto r
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gI {
		goto r
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gJ
	if gJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if a2 == 0 {
		goto s
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gK {
		goto s
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gL
	if gL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a3 == 0 {
		au = V
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gM {
		au = V
		goto f
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gN
	if gN != 0 {
		au = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	au = V
	goto f
aI:
	cs = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[51])))
	e = Fn3320(m, S, hj)
	a = m.M
	if e != 0 {
		goto aJ
	}
	q = S
	t = 19
	u = j
	v = k
	w = cs
b:
	gr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gr {
		goto L
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gs
	if gs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aQ = t
	aR = u
	aS = v
	aT = w
M:
	if aT == 0 {
		aU = aQ
		ar = aR
		as = aS
		goto t
	}
	an = aQ
	ao = aR
	ap = aS
	aq = aT
N:
	gt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gt {
		aU = an
		ar = ao
		as = ap
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gu
	if gu != 0 {
		aU = an
		ar = ao
		as = ap
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aU = an
	ar = ao
	as = ap
t:
	gv = m.G1
	Fn3332(m, gv+63653, aU, gv+682)
	a = m.M
	aV = 0
	if e == aV {
		V = aV
		W = ar
		at = as
		goto n
	}
	P = aV
	aW = ar
	aX = aV
	aY = as
u:
	gw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gw {
		goto O
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gx
	if gx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if P == 0 {
		goto v
	}
	gy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gy {
		goto v
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gz
	if gz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	V = aX
	W = aW
	at = aY
	goto n
g:
	b = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cc + 1
aK:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cd + 1
aL:
	ce = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[52])))
	S = Fn3319(m, hd, c+64, 1)
	a = m.M
	if S != 0 {
		goto aI
	}
	cf = m.G1
	Fn3332(m, cf+63653, 19, cf+682)
	a = m.M
	V = 0
	W = j
	at = k
	goto n
E:
	R = 0
	switch l2 + -1 {
	case 0:
		bf = R
		bg = Q
		bh = R
		bi = R
		goto P
	case 1:
		bZ = Q
		b0 = R
		b1 = R
		goto Q
	case 2:
		bW = Q
		bX = R
		goto R
	case 3:
		bU = Q
		goto S
	case 4:
		goto aM
	default:
		goto aB
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aw == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS
	if bS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto e
F:
	gQ = m.G1
	gR = Fn3411(m, l3, l1+l2<<2, c+64, c+96, l2, a5, gQ+68419)
	a = m.M
	if gR < 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bF != 0 {
		bb = bF
		goto aN
	}
	gS = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < bG {
		goto aO
	}
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(gT))) = bG + 1
aO:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bH
	bb = bH
aN:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bI != 0 {
		bc = bI
		goto aP
	}
	gU = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < bJ {
		goto aQ
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = bJ + 1
aQ:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bK
	bc = bK
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bL != 0 {
		bd = bL
		goto aR
	}
	gW = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < bM {
		goto aS
	}
	gX = m.G12
	*(*int32)(unsafe.Add(a, uint32(gX))) = bM + 1
aS:
	bN = m.G12
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bN
	bd = bN
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bO != 0 {
		be = bO
		goto aT
	}
	gY = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < bP {
		goto aU
	}
	gZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bP + 1
aU:
	bQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bQ
	be = bQ
aT:
	if l2 != 0 {
		p = bd
		j = be
		k = bb
		X = bc
		goto g
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if g0 != 0 {
		p = bd
		j = be
		k = bb
		X = bc
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av + 68419
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = av + 5029
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av + 89434
	g1 = m.G13
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, av+88888, c+32)
	a = m.M
	goto i
G:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bE + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ba
	goto F
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a9
	goto G
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bC + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a8
	goto H
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bB + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a7
	goto I
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bA {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bA + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a6
	goto J
P:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b3 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bj
	if bh != 0 {
		bk = bh
		goto a1
	}
	g4 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < b4 {
		goto a2
	}
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = b4 + 1
a2:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b5
	bk = b5
a1:
	if bi != 0 {
		bl = bi
		goto a3
	}
	g6 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < b6 {
		goto a4
	}
	g7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g7))) = b6 + 1
a4:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b7
	bl = b7
a3:
	if bf != 0 {
		bm = bf
		goto a5
	}
	g8 = m.G12
	b8 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < b8 {
		goto a6
	}
	g9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(g9))) = b8 + 1
a6:
	b9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = b9
	bm = b9
a5:
	if bg != 0 {
		p = bm
		j = bg
		k = bk
		X = bl
		goto g
	}
	ha = m.G12
	ca = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < ca {
		goto a7
	}
	hb = m.G12
	*(*int32)(unsafe.Add(a, uint32(hb))) = ca + 1
a7:
	cb = m.G12
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cb
	p = bm
	j = cb
	k = bk
	X = bl
	goto g
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aA
	bf = b0
	bg = bZ
	bh = aA
	bi = b1
	goto P
R:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = az
	bZ = bW
	b0 = bX
	b1 = az
	goto Q
S:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bV + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ay
	bW = bU
	bX = ay
	goto R
aM:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bT + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ax
	bU = ax
	goto S
aC:
	cg = T + 5029
	goto aD
aE:
	ch = 1
	goto aF
aG:
	ci = T + 89434
	goto aH
aJ:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
	if Y == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	hk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+87)))
	if hl&16 == 0 {
		d = k
		goto bc
	}
	cv = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[53])))
	bn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[85])))
	hn = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bn, hn)
	a = m.M
	if Z == 0 {
		goto bd
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		r = Z
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
	r = Z
U:
	hr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hs = m.G28
	if hr == hs {
		goto be
	}
	aa = r
	U = 0
	cD = c + 68
	cE = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	cF = Fn3324(m, aa, cD, cE)
	a = m.M
	if U == 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		goto V
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	if cF == 0 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto W
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	d = cF
bc:
	ht = m.G5
	if d == ht {
		goto bg
	}
	hu = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[56])))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if cN == 0 {
		goto bh
	}
	hw = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, b, cM, d)
	a = m.M
	cO = hw
bi:
	cP = 0
	if cP <= cO {
		goto bj
	}
	f = cP
	g = d
	h = 24
a:
	z = f
	A = j
	B = g
	C = h
c:
	gm = m.G1
	Fn3332(m, gm+63653, C, gm+682)
	a = m.M
	gn = z
	gp = A
	gq = B
bk:
	P = gn
	aW = gp
	aX = 0
	aY = gq
	goto u
y:
	f = 0
	g = k
	h = 22
	goto a
bd:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bl
	}
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cx, hp)
	a = m.M
	if hq == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cy = Fn3341(m, bn)
	a = m.M
	if cy == 0 {
		goto y
	}
	r = cy
	goto U
be:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cz {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cz + 1
bm:
	cA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cA {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cA + 1
bn:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	aa = bo
	U = bp
	cD = c + 64
	cE = 2
	goto bf
Y:
	h0 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[58])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(h1)+76))
	if dc == 0 {
		goto bo
	}
	h2 = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, b, db, p)
	a = m.M
	dd = h2
bp:
	de = 0
	if de <= dd {
		goto bq
	}
	f = de
	g = d
	h = 29
	goto a
bg:
	cU = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[53])))
	bq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[54])))
	hD = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bq, hD)
	a = m.M
	if ab == 0 {
		goto br
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		s = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV + 1
	s = ab
Z:
	hJ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[55])))
	hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if cZ == 0 {
		goto bs
	}
	hL = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, s, cY)
	a = m.M
	x = hL
bt:
	hN = m.G5
	if x != 0 {
		goto bu
	}
	q = s
	t = 27
	u = j
	v = hN
	w = cs
	goto b
bh:
	hx = m.Env.PyObject_SetAttr(m, b, cM, d)
	a = m.M
	cO = hx
	goto bi
bj:
	hy = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[57])))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if cR == 0 {
		goto bv
	}
	hA = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, b, cQ, X)
	a = m.M
	cS = hA
bw:
	cT = 0
	if cT <= cS {
		goto Y
	}
	f = cT
	g = d
	h = 25
	goto a
bv:
	hB = m.Env.PyObject_SetAttr(m, b, cQ, X)
	a = m.M
	cS = hB
	goto bw
br:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto aa
	}
	hE = m.G15
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.G5
	hH = m.Env.PyErr_GivenExceptionMatches(m, cW, hF)
	a = m.M
	if hH != 0 {
		goto bx
	}
	f = 0
	g = hG
	h = 27
	goto a
aa:
	hI = m.G5
	cX = Fn3341(m, bq)
	a = m.M
	if cX != 0 {
		s = cX
		goto Z
	}
	f = 0
	g = hI
	h = 27
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bs:
	hM = m.Env.PyObject_GetAttr(m, s, cY)
	a = m.M
	x = hM
	goto bt
bu:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	hO = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[56])))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hP)+76))
	if c3 == 0 {
		goto by
	}
	hQ = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, b, c2, x)
	a = m.M
	c4 = hQ
bz:
	hS = m.G5
	if 0 <= c4 {
		goto bA
	}
	an = 27
	ao = j
	ap = hS
	aq = x
	goto N
by:
	hR = m.Env.PyObject_SetAttr(m, b, c2, x)
	a = m.M
	c4 = hR
	goto bz
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	hT = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[57])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if c8 == 0 {
		goto bB
	}
	hV = m.G5
	hW = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, b, c7, hV)
	a = m.M
	c9 = hW
bC:
	da = 0
	hZ = m.G5
	if da <= c9 {
		goto Y
	}
	f = da
	g = hZ
	h = 28
	goto a
bB:
	hX = m.G5
	hY = m.Env.PyObject_SetAttr(m, b, c7, hX)
	a = m.M
	c9 = hY
	goto bC
bo:
	h3 = m.Env.PyObject_SetAttr(m, b, db, p)
	a = m.M
	dd = h3
	goto bp
bq:
	h4 = m.G11
	if p == h4 {
		goto ad
	}
	h5 = m.G12
	if p == h5 {
		goto ad
	}
	h6 = m.G5
	if p != h6 {
		goto bD
	}
ad:
	h7 = m.G11
	dh = base.B2i32(p == h7)
bE:
	h8 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[59])))
	if dh == 0 {
		goto bF
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(h9)+76))
	if di == 0 {
		goto bG
	}
	ia = m.G5
	ib = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, b, aF, ia)
	a = m.M
	dj = ib
bH:
	dk = 0
	if dk <= dj {
		goto ae
	}
	f = dk
	g = d
	h = 31
	goto a
bD:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if df <= dg {
		dh = dg
		goto bE
	}
	f = df
	g = d
	h = 30
	goto a
ae:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[61])))
	dr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[62])))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if ds == 0 {
		goto bI
	}
	ik = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, b, dr, dq)
	a = m.M
	dt = ik
bJ:
	du = 0
	if du <= dt {
		goto bK
	}
	f = du
	g = d
	h = 34
	goto a
bF:
	ie = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[60])))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ig)+76))
	if dm == 0 {
		goto bL
	}
	ih = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, b, aF, dl)
	a = m.M
	dn = ih
bM:
	do = 0
	if do <= dn {
		goto ae
	}
	f = do
	g = d
	h = 33
	goto a
bG:
	ic = m.G5
	id = m.Env.PyObject_SetAttr(m, b, aF, ic)
	a = m.M
	dj = id
	goto bH
bL:
	ii = m.Env.PyObject_SetAttr(m, b, aF, dl)
	a = m.M
	dn = ii
	goto bM
bI:
	il = m.Env.PyObject_SetAttr(m, b, dr, dq)
	a = m.M
	dt = il
	goto bJ
bK:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[63])))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[64])))
	im = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(im)+76))
	if dy == 0 {
		goto bN
	}
	in = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, b, dx, dw)
	a = m.M
	dz = in
bO:
	aG = 0
	if aG <= dz {
		goto bP
	}
	f = aG
	g = d
	h = 35
	goto a
bN:
	io = m.Env.PyObject_SetAttr(m, b, dx, dw)
	a = m.M
	dz = io
	goto bO
bP:
	ip = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[58])))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if dB == 0 {
		goto bQ
	}
	ir = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, b, dA)
	a = m.M
	n = ir
bR:
	if n != 0 {
		goto bS
	}
	f = aG
	g = d
	h = 37
	goto a
bQ:
	is = m.Env.PyObject_GetAttr(m, b, dA)
	a = m.M
	n = is
	goto bR
bS:
	it = m.G11
	if n == it {
		goto af
	}
	iu = m.G12
	if n == iu {
		goto af
	}
	iv = m.G5
	if n != iv {
		goto bT
	}
af:
	iw = m.G11
	dD = base.B2i32(n == iw)
bU:
	dE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dE {
		goto ag
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dF
	if dF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	if dD == 0 {
		goto h
	}
	ix = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[64])))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dH == 0 {
		goto bV
	}
	iz = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, b, dG)
	a = m.M
	D = iz
bW:
	if D != 0 {
		goto bX
	}
	f = aG
	g = d
	h = 38
	goto a
bT:
	dC = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dC {
		dD = dC
		goto bU
	}
	aQ = 37
	aR = j
	aS = d
	aT = n
	goto M
h:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[65])))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[66])))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iH)+76))
	if dT == 0 {
		goto bY
	}
	iI = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, b, dS, dR)
	a = m.M
	dU = iI
bZ:
	dV = 0
	if dV <= dU {
		goto b0
	}
	f = dV
	g = d
	h = 40
	goto a
bV:
	iA = m.Env.PyObject_GetAttr(m, b, dG)
	a = m.M
	D = iA
	goto bW
bX:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[86])))
	E = m.Env.PyNumber_InPlaceAdd(m, D, iC)
	a = m.M
	if E == 0 {
		an = 38
		ao = j
		ap = d
		aq = D
		goto N
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	iD = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[64])))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iE)+76))
	if dL == 0 {
		goto b1
	}
	iF = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, b, dK, E)
	a = m.M
	dM = iF
b2:
	dN = 0
	if dN <= dM {
		goto b3
	}
	q = E
	t = 38
	u = j
	v = d
	w = dN
	goto b
b1:
	iG = m.Env.PyObject_SetAttr(m, b, dK, E)
	a = m.M
	dM = iG
	goto b2
b3:
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto h
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
bY:
	iJ = m.Env.PyObject_SetAttr(m, b, dS, dR)
	a = m.M
	dU = iJ
	goto bZ
b0:
	iK = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[67])))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iL)+76))
	if dX == 0 {
		goto b4
	}
	iM = m.G12
	iN = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, b, dW, iM)
	a = m.M
	dY = iN
b5:
	dZ = 0
	if dZ <= dY {
		goto b6
	}
	f = dZ
	g = d
	h = 41
	goto a
b4:
	iO = m.G12
	iP = m.Env.PyObject_SetAttr(m, b, dW, iO)
	a = m.M
	dY = iP
	goto b5
b6:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[68])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[69])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iQ)+76))
	if d3 == 0 {
		goto b7
	}
	iR = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, b, d2, d1)
	a = m.M
	d4 = iR
b8:
	d5 = 0
	if d5 <= d4 {
		goto b9
	}
	f = d5
	g = d
	h = 42
	goto a
b7:
	iS = m.Env.PyObject_SetAttr(m, b, d2, d1)
	a = m.M
	d4 = iS
	goto b8
b9:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[70])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[71])))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iT)+76))
	if d9 == 0 {
		goto ca
	}
	iU = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, b, d8, d7)
	a = m.M
	ea = iU
cb:
	eb = 0
	if eb <= ea {
		goto cc
	}
	f = eb
	g = d
	h = 43
	goto a
ca:
	iV = m.Env.PyObject_SetAttr(m, b, d8, d7)
	a = m.M
	ea = iV
	goto cb
cc:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[72])))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[73])))
	iW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iW)+76))
	if ef == 0 {
		goto cd
	}
	iX = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, b, ee, ed)
	a = m.M
	eg = iX
ce:
	eh = 0
	if eh <= eg {
		goto cf
	}
	f = eh
	g = d
	h = 44
	goto a
cd:
	iY = m.Env.PyObject_SetAttr(m, b, ee, ed)
	a = m.M
	eg = iY
	goto ce
cf:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[74])))
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[75])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	el = *(*int32)(unsafe.Add(a, uint32(iZ)+76))
	if el == 0 {
		goto cg
	}
	i0 = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, b, ek, ej)
	a = m.M
	em = i0
ch:
	en = 0
	if en <= em {
		goto ci
	}
	f = en
	g = d
	h = 45
	goto a
cg:
	i1 = m.Env.PyObject_SetAttr(m, b, ek, ej)
	a = m.M
	em = i1
	goto ch
ci:
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eo + 1
cj:
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i3 = m.G28
	if i2 == i3 {
		goto ck
	}
	aH = c + 68
	F = e
	ae = 0
	aI = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ae
	G = Fn3324(m, F, aH, aI)
	a = m.M
	Fn3311(m, ae)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < et {
		goto ai
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	if eu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	if G != 0 {
		goto cl
	}
	f = 0
	g = d
	h = 46
	goto a
ck:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ep {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ep + 1
cm:
	eq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eq {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eq + 1
cn:
	br = 1
	bs = c + 64
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		aH = bs
		F = ac
		ae = ad
		aI = br
		goto z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = es
	if es != 0 {
		aH = bs
		F = ac
		ae = ad
		aI = br
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aH = bs
	F = ac
	ae = ad
	aI = br
	goto z
cl:
	i4 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[76])))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(i5)+76))
	if ew == 0 {
		goto co
	}
	i6 = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, b, ev, G)
	a = m.M
	ex = i6
cp:
	ey = 0
	if ey <= ex {
		goto cq
	}
	q = G
	t = 46
	u = j
	v = d
	w = ey
	goto b
co:
	i7 = m.Env.PyObject_SetAttr(m, b, ev, G)
	a = m.M
	ex = i7
	goto cp
cq:
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ez {
		goto aj
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eA
	if eA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[77])))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[78])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(i8)+76))
	if eE == 0 {
		goto cr
	}
	i9 = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, b, eD, eC)
	a = m.M
	eF = i9
cs:
	eG = 0
	if eG <= eF {
		goto ct
	}
	f = eG
	g = d
	h = 47
	goto a
cr:
	ja = m.Env.PyObject_SetAttr(m, b, eD, eC)
	a = m.M
	eF = ja
	goto cs
ct:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[79])))
	eJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[80])))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jb)+76))
	if eK == 0 {
		goto cu
	}
	jc = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, b, eJ, eI)
	a = m.M
	eL = jc
cv:
	eM = 0
	if eM <= eL {
		goto cw
	}
	f = eM
	g = d
	h = 48
	goto a
cu:
	jd = m.Env.PyObject_SetAttr(m, b, eJ, eI)
	a = m.M
	eL = jd
	goto cv
cw:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[60])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[81])))
	je = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(je)+76))
	if eQ == 0 {
		goto cx
	}
	jf = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, b, eP, eO)
	a = m.M
	eR = jf
cy:
	eS = 0
	if eS <= eR {
		goto cz
	}
	f = eS
	g = d
	h = 49
	goto a
cx:
	jg = m.Env.PyObject_SetAttr(m, b, eP, eO)
	a = m.M
	eR = jg
	goto cy
cz:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
cA:
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ji = m.G28
	if jh == ji {
		goto cB
	}
	aJ = c + 68
	H = e
	ah = 0
	aK = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	I = Fn3324(m, H, aJ, aK)
	a = m.M
	Fn3311(m, ah)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto ak
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	if I != 0 {
		goto cC
	}
	f = 0
	g = d
	h = 50
	goto a
cB:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eU {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eU + 1
cD:
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eV + 1
cE:
	bt = 1
	bu = c + 64
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		aJ = bu
		H = af
		ah = ag
		aK = bt
		goto A
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		aJ = bu
		H = af
		ah = ag
		aK = bt
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = bu
	H = af
	ah = ag
	aK = bt
	goto A
cC:
	jj = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[82])))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jk)+76))
	if e1 == 0 {
		goto cF
	}
	jl = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, b, e0, I)
	a = m.M
	e2 = jl
cG:
	e3 = 0
	if e3 <= e2 {
		goto cH
	}
	q = I
	t = 50
	u = j
	v = d
	w = e3
	goto b
cF:
	jm = m.Env.PyObject_SetAttr(m, b, e0, I)
	a = m.M
	e2 = jm
	goto cG
cH:
	e4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e4 {
		goto al
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e5
	if e5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	jn = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[83])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jo)+76))
	if e7 == 0 {
		goto cI
	}
	jp = m.G5
	jq = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, b, e6, jp)
	a = m.M
	e8 = jq
cJ:
	e9 = 0
	if e9 <= e8 {
		goto cK
	}
	f = e9
	g = d
	h = 51
	goto a
cI:
	jr = m.G5
	js = m.Env.PyObject_SetAttr(m, b, e6, jr)
	a = m.M
	e8 = js
	goto cJ
cK:
	jt = m.G11
	if j == jt {
		goto am
	}
	ju = m.G12
	if j == ju {
		goto am
	}
	jv = m.G5
	if j != jv {
		goto cL
	}
am:
	jw = m.G11
	fc = base.B2i32(j == jw)
cM:
	if fc != 0 {
		goto cN
	}
	jx = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[60])))
	fd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fd {
		aL = bv
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd + 1
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[60])))
	aL = jz
cO:
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		i = aL
		goto d
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff == 0 {
		fj = aL
		goto an
	}
	i = aL
d:
	jG = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[87])))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jH)+76))
	if fl == 0 {
		goto cP
	}
	jI = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, b, fk, i)
	a = m.M
	fm = jI
cQ:
	fn = 0
	if fn <= fm {
		goto cR
	}
	z = fn
	A = i
	B = d
	C = 56
	goto c
cL:
	fa = 0
	fb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fa <= fb {
		fc = fb
		goto cM
	}
	f = fa
	g = d
	h = 52
	goto a
an:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = fj
	goto d
cN:
	jA = m.G11
	if j != jA {
		i = j
		goto d
	}
	jB = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[84])))
	fg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fg {
		aM = bw
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fg + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[84])))
	aM = jD
cS:
	jE = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < fh {
		i = aM
		goto d
	}
	jF = m.G11
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = fi
	if fi != 0 {
		i = aM
		goto d
	}
	fj = aM
	goto an
cP:
	jJ = m.Env.PyObject_SetAttr(m, b, fk, i)
	a = m.M
	fm = jJ
	goto cQ
cR:
	jK = m.G11
	if i == jK {
		goto ao
	}
	jL = m.G12
	if i == jL {
		goto ao
	}
	jM = m.G5
	if i != jM {
		goto cT
	}
ao:
	jN = m.G11
	fq = base.B2i32(i == jN)
cU:
	if fq != 0 {
		goto cV
	}
	am = 0
B:
	ge = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < gf {
		P = am
		aW = i
		aX = ge
		aY = d
		goto u
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = gf + 1
	P = am
	aW = i
	aX = gg
	aY = d
	goto u
cT:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fo <= fp {
		fq = fp
		goto cU
	}
	z = fo
	A = i
	B = d
	C = 57
	goto c
ap:
	gj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gj {
		goto aq
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gk
	if gk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aq:
	gl = m.G1
	Fn3332(m, gl+63653, gi, gl+682)
	a = m.M
	gn = gh
	gp = i
	gq = d
	goto bk
ar:
	z = 0
	A = i
	B = d
	C = 63
	goto c
cV:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fr + 1
cW:
	jO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jP = m.G28
	if jO == jP {
		goto cX
	}
	aN = c + 68
	J = e
	ak = 0
	aO = -2147483648
C:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ak
	K = Fn3324(m, J, aN, aO)
	a = m.M
	Fn3311(m, ak)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	if K != 0 {
		goto cY
	}
	z = 0
	A = i
	B = d
	C = 59
	goto c
cX:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fs {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs + 1
cZ:
	ft = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ft {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ft + 1
c0:
	bx = 1
	by = c + 64
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		aN = by
		J = ai
		ak = aj
		aO = bx
		goto C
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		aN = by
		J = ai
		ak = aj
		aO = bx
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aN = by
	J = ai
	ak = aj
	aO = bx
	goto C
cY:
	jQ = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[88])))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if fz == 0 {
		goto c1
	}
	jS = m.T0[fz].(func(*base.Module, int32, int32, int32) int32)(m, b, fy, K)
	a = m.M
	fA = jS
c2:
	fB = 0
	if fB <= fA {
		goto c3
	}
	q = K
	t = 59
	u = i
	v = d
	w = fB
	goto b
c1:
	jT = m.Env.PyObject_SetAttr(m, b, fy, K)
	a = m.M
	fA = jT
	goto c2
c3:
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fC {
		goto at
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fD
	if fD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	jU = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[64])))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if fF == 0 {
		goto c4
	}
	jW = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, b, fE)
	a = m.M
	L = jW
c5:
	if L != 0 {
		goto c6
	}
	z = 0
	A = i
	B = d
	C = 61
	goto c
c4:
	jX = m.Env.PyObject_GetAttr(m, b, fE)
	a = m.M
	L = jX
	goto c5
c6:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[89])))
	N = m.Env.PyNumber_InPlaceAdd(m, L, jZ)
	a = m.M
	if N == 0 {
		q = L
		t = 61
		u = i
		v = d
		w = 0
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto au
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	j0 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[64])))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(j1)+76))
	if fJ == 0 {
		goto c7
	}
	j2 = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, b, fI, N)
	a = m.M
	fK = j2
c8:
	fL = 0
	if fL <= fK {
		goto c9
	}
	gh = fL
	gi = 61
	aP = N
	goto ap
c7:
	j3 = m.Env.PyObject_SetAttr(m, b, fI, N)
	a = m.M
	fK = j3
	goto c8
c9:
	fM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fM {
		goto av
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fN
	if fN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	j4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[64])))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fP == 0 {
		goto da
	}
	j6 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, b, fO)
	a = m.M
	l = j6
db:
	if l == 0 {
		goto ar
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fQ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fQ + 1
dc:
	j8 = m.G9
	fR = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < fR {
		goto dd
	}
	j9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(j9))) = fR + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[90])))
	fS = m.G9
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fS
	al = m.Env.PyObject_VectorcallMethod(m, kb, c+64, int32(-2147483646), int32(0))
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < fT {
		goto aw
	}
	kc = m.G9
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = fU
	if fU != 0 {
		goto aw
	}
	kd = m.G9
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
aw:
	if al != 0 {
		goto de
	}
	q = l
	t = 63
	u = i
	v = d
	w = l
	goto b
da:
	j7 = m.Env.PyObject_GetAttr(m, b, fO)
	a = m.M
	l = j7
	goto db
de:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = al
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	y = m.Env.PyObject_VectorcallMethod(m, kf, c+64, int32(-2147483646), int32(0))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	fX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fX {
		goto ay
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ay:
	fZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fZ {
		goto az
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f0
	if f0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	if y == 0 {
		goto ar
	}
	kg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[64])))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if f2 == 0 {
		goto df
	}
	ki = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, b, f1)
	a = m.M
	o = ki
dg:
	f3 = 64
	if o == 0 {
		z = y
		A = i
		B = d
		C = f3
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f4 + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = y
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	O = m.Env.PyObject_VectorcallMethod(m, kl, c+64, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f5 {
		goto D
	}
	bz = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		f7 = bz
		goto di
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f6 {
		goto D
	}
	f7 = f6
di:
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if O == 0 {
		z = y
		A = i
		B = d
		C = f3
		goto c
	}
	km = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[64])))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kn)+76))
	if ga == 0 {
		goto dj
	}
	ko = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, b, f9, O)
	a = m.M
	gb = ko
dk:
	if 0 <= gb {
		goto dl
	}
	gh = y
	gi = 64
	aP = O
	goto ap
df:
	kj = m.Env.PyObject_GetAttr(m, b, f1)
	a = m.M
	o = kj
	goto dg
dj:
	kp = m.Env.PyObject_SetAttr(m, b, f9, O)
	a = m.M
	gb = kp
	goto dk
dl:
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gc {
		am = y
		goto B
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gd
	if gd != 0 {
		am = y
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	am = y
	goto B
L:
	aQ = t
	aR = u
	aS = v
	aT = w
	goto M
}
func Fn3999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, hq, hr, hs, ht, hu, cL, cM int64
	var hv, b, aV, hw, bR, bS, cN, bT, cO, bU, cP, hx, hy, cQ, hz, aW int32
	var cR, bV, cS, hA, cT, hB, cU, bW, cV, hC, cW, hD, cX, bX, cY, hE int32
	var cZ, hF, c0, bY, c1, hG, c2, hH, c3, bZ, hI, aX, hJ, hK, hL, aY int32
	var c4, c5, b0, aZ, c6, c7, a0, c8, b1, b2, b3, c9, hM, a1, da, db int32
	var hN, dc, hO, dd, de, hP, ag, hQ, df, hR, dg, hS, a2, v, q, d int32
	var b4, b5, W, dh, di, ah, ai, hT, dj, dk, dl, hU, hV, hW, a3, dm int32
	var dn, a4, do, dp, a5, dq, dr, a6, ds, dt, a7, du, dv, dw, dx, w int32
	var dy, hX, hY, hZ, dz, h0, h1, h2, b6, h3, h4, h5, x, h6, h7, h8 int32
	var h9, ia, b7, dA, dB, dC, dD, dE, dF, dG, ib, dH, a8, ic, id, ie int32
	var dI, G, dJ, ig, ih, ii, dK, ax, a9, dL, dM, ij, ik, ay, dN, dO int32
	var ba, dP, dQ, il, im, H, in, io, t, dR, dS, ip, iq, dT, az, b8 int32
	var dU, ir, is, bb, dV, dW, b9, c, it, iu, iv, iw, ix, dX, dY, dZ int32
	var d0, iy, iz, d1, aj, iA, iB, bc, iC, iD, g, d2, iE, ca, d3, iF int32
	var iG, d4, iH, iI, d5, iJ, d6, d7, d8, d9, iK, iL, ea, cb, eb, ec int32
	var iM, iN, ed, cc, ee, ef, eg, iO, cd, iP, aA, eh, ei, iQ, iR, iS int32
	var ej, y, iT, iU, ce, cf, ek, el, em, en, ak, aB, eo, ep, iV, e int32
	var eq, er, es, et, cg, iW, eu, iX, ev, iY, iZ, r, ew, i0, i1, al int32
	var ch, ex, ey, ez, i2, i3, i4, i5, i6, i7, i8, i9, eA, eB, ja, am int32
	var I, eC, eD, jb, eE, jc, eF, jd, je, eG, eH, eI, eJ, jf, jg, ci int32
	var eK, jh, ji, bd, jj, eL, jk, eM, jl, u, X, jm, jn, eN, eO, jo int32
	var cj, jp, aC, eP, eQ, jq, jr, js, eR, z, jt, eS, ju, eT, jv, jw int32
	var ck, eU, eV, eW, eX, f, jx, eY, eZ, jy, jz, jA, e0, jB, e1, cl int32
	var cm, jC, jD, jE, jF, aD, jG, be, e2, jH, e3, jI, jJ, bf, bg, e4 int32
	var jK, jL, e5, e6, jM, jN, jO, jP, J, jQ, e7, jR, e8, jS, jT, A int32
	var e9, fa, jU, jV, cn, co, fb, fc, fd, fe, cp, ff, fg, aE, fh, fi int32
	var fj, fk, fl, fm, fn, jW, jX, K, jY, fo, jZ, fp, j0, j1, B, fq int32
	var fr, j2, j3, cq, cr, fs, ft, fu, fv, aF, fw, fx, cs, fy, fz, fA int32
	var j4, j5, ct, j6, j7, j8, j9, L, ka, fB, kb, fC, kc, kd, C, fD int32
	var fE, ke, kf, cu, cv, fF, fG, fH, fI, cw, fJ, fK, aG, fL, fM, fN int32
	var s, fO, kg, kh, fP, ki, kj, kk, N, kl, fQ, km, fR, kn, ko, D int32
	var fS, fT, kp, kq, cx, cy, fU, fV, fW, fX, cz, aH, fY, fZ, an, f0 int32
	var f1, kr, f2, f3, f4, ks, kt, ku, O, kv, f5, kw, f6, kx, ky, E int32
	var kz, f7, f8, kA, kB, cA, cB, f9, ga, gb, gc, aI, cC, gd, ge, F int32
	var gf, gg, kC, kD, gh, kE, gi, kF, kG, gj, kH, gk, kI, kJ, gl, gm int32
	var gn, gp, bh, gq, gr, gs, gt, gu, gv, gw, gx, cD, cE, cF, cG, cH int32
	var cI, cJ, gy, gz, gA, cK, h, i, j, k, l, n, o, p, gB, P int32
	var gC, bi, bj, bk, bl, bm, bn, bo, bp, gD, gE, gF, aJ, gG, gH, bq int32
	var br, bs, bt, bu, bv, aK, bw, bx, by, bz, gI, gJ, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var Y, Z, aa, ab, ao, ac, ad, ae, gV, aL, ap, aq, ar, as, at, au int32
	var Q, av, aw, gW, gX, aM, aN, aO, aP, aQ, aR, aS, aT, gY, gZ, g0 int32
	var g1, R, S, T, af, U, V, bJ, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, bK, he, hf, bL, hg, hh, bM, hi, hj, bN, hk, hl int32
	var bO, hm, hn, bP, ho, hp, aU int32
	var kK, kL float64
	_, _, _ = hL, hT, hW
	bQ = 0
	hv = m.G0
	b = hv - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	aV = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hw
	hq = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hs
	if l3 == 0 {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto l
	}
	if bR == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 50875
	hT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aY
	}
	dj = ai + 4318
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	if l2 < 1 {
		goto a0
	}
	dk = 3
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	if l2 < 1 {
		goto a2
	}
	dl = ai + 18628
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	hU = m.G13
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, ai+88888, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	dw = m.G1
	Fn3895(m, dw+50861, 308, dw+820)
	a = m.M
	aU = 0
i:
	m.G0 = b + 144
	return aU
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bJ == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if R == 0 {
		goto t
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g6 {
		goto t
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g7
	if g7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g8 {
		goto u
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g9
	if g9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	ha = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ha {
		goto v
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hb
	if hb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	hc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
w:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bL == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
x:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bM == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hk {
		goto z
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hl
	if hl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bO == 0 {
		goto A
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
A:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bP == 0 {
		aU = S
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ho {
		aU = S
		goto i
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hp
	if hp != 0 {
		aU = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aU = S
	goto i
P:
	if aP == 0 {
		goto B
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto B
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
B:
	if aT == 0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g1
	if g1 != 0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	R = aM
	S = aN
	T = aO
	af = aQ
	U = aR
	V = aS
	goto e
c:
	gW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gW {
		goto Q
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX
	if gX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	aM = ap
	aN = aw
	aO = aq
	aP = ar
	aQ = as
	aR = at
	aS = au
	aT = av
	goto P
d:
	gV = m.G1
	Fn3895(m, gV+50861, ao, gV+820)
	a = m.M
	aL = 0
	if ad == aL {
		aM = Y
		aN = aL
		aO = Z
		aP = aa
		aQ = ab
		aR = aL
		aS = ac
		aT = ae
		goto P
	}
	ap = Y
	aq = Z
	ar = aa
	as = ab
	at = aL
	au = ac
	Q = ad
	av = ae
	aw = aL
	goto c
R:
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
	Y = gN
	Z = gO
	aa = gP
	ab = gQ
	ao = gR
	ac = gS
	ad = gT
	ae = gU
	goto d
S:
	gK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gK {
		Y = bB
		Z = bC
		aa = bD
		ab = bE
		ao = bF
		ac = bG
		ad = bH
		ae = bI
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gL
	if gL != 0 {
		Y = bB
		Z = bC
		aa = bD
		ab = bE
		ao = bF
		ac = bG
		ad = bH
		ae = bI
		goto d
	}
	gM = bA
	gN = bB
	gO = bC
	gP = bD
	gQ = bE
	gR = bF
	gS = bG
	gT = bH
	gU = bI
	goto R
C:
	gI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gI {
		goto T
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gJ
	if gJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if br == 0 {
		Y = bs
		Z = bt
		aa = bu
		ab = bv
		ao = bw
		ac = bx
		ad = by
		ae = bz
		goto d
	}
	bA = br
	bB = bs
	bC = bt
	bD = bu
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bz
	goto S
U:
	bq = 0
	br = gG
	bs = gH
	bt = q
	bu = bq
	bv = d
	aK = ah
	bw = 317
	bx = bq
	by = bq
	bz = bq
	goto C
f:
	gG = w
	gH = aJ
	goto U
V:
	gD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gD {
		Y = 0
		Z = bk
		aa = bl
		ab = d
		ao = bm
		ac = bn
		ad = bo
		ae = bp
		goto d
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gE
	gF = 0
	if gE != 0 {
		Y = gF
		Z = bk
		aa = bl
		ab = d
		ao = bm
		ac = bn
		ad = bo
		ae = bp
		goto d
	}
	gM = bj
	gN = gF
	gO = bk
	gP = bl
	gQ = d
	gR = bm
	gS = bn
	gT = bo
	gU = bp
	goto R
b:
	gC = m.G1
	Fn3895(m, gC+50861, P, gC+820)
	a = m.M
	bi = 0
	R = bi
	S = bi
	T = q
	af = d
	U = bi
	V = bi
	goto e
a4:
	dx = 0
	w = m.Env.PySet_New(m, dx)
	a = m.M
	if w != 0 {
		goto a5
	}
	gG = dx
	gH = 0
	goto U
D:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + 1
a6:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
a7:
	ah = m.Env.PySet_New(m, v)
	a = m.M
	if ah != 0 {
		goto a4
	}
	P = 317
	goto b
K:
	b0 = 0
	switch l2 + -1 {
	case 0:
		b1 = b0
		b2 = b0
		goto W
	case 1:
		c7 = b0
		goto X
	case 2:
		goto a8
	default:
		goto aX
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c4 {
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c5
	if c5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto h
L:
	hx = m.G1
	hy = Fn3974(m, l3, l1+l2<<2, b+64, b+96, l2, bR, hx+50875)
	a = m.M
	if hy < 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cQ != 0 {
		bV = cQ
		goto a9
	}
	hz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[97])))
	cR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cR + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	bV = aW
a9:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cS != 0 {
		bW = cS
		goto bb
	}
	hA = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < cT {
		goto bc
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = cT + 1
bc:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	bW = cU
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cV != 0 {
		bX = cV
		goto bd
	}
	hC = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < cW {
		goto be
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = cW + 1
be:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	bX = cX
bd:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		bY = cY
		goto bf
	}
	hE = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cZ {
		goto bg
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cZ + 1
bg:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	bY = c0
bf:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c1 != 0 {
		bZ = c1
		goto bh
	}
	hG = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < c2 {
		goto bi
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = c2 + 1
bi:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	bZ = c3
bh:
	if l2 != 0 {
		v = bV
		q = bW
		d = bX
		b4 = bY
		b5 = bZ
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hI != 0 {
		v = bV
		q = bW
		d = bX
		b4 = bY
		b5 = bZ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 50875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 89434
	hJ = m.G13
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, aX+88888, b+32)
	a = m.M
	goto l
M:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	goto L
N:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	goto M
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	goto N
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c9 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	if b1 != 0 {
		db = b1
		goto bn
	}
	hM = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[97])))
	da = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = da + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	db = a1
bn:
	if b2 != 0 {
		de = b2
		goto bp
	}
	hN = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < dc {
		goto bq
	}
	hO = m.G5
	*(*int32)(unsafe.Add(a, uint32(hO))) = dc + 1
bq:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = dd
bp:
	hP = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(hP)))
	if ag < 1073741824 {
		goto br
	}
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hQ
bs:
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hR
Y:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	v = db
	q = de
	d = a2
	b4 = a2
	b5 = a2
	goto D
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c8 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c8 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	b1 = a0
	b2 = c7
	goto W
a8:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c6 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	c7 = aZ
	goto X
bv:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = ag + 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	if 1073741821 < ag {
		goto Y
	}
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(hS))) = ag + 3
	goto Y
br:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df
	if ag != 1073741823 {
		goto bv
	}
	goto bs
aY:
	dj = ai + 5029
	goto aZ
a0:
	dk = 1
	goto a1
a2:
	dl = ai + 89434
	goto a3
a5:
	dy = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[97])))
	hZ = m.Env.PySet_Add(m, w, hY)
	a = m.M
	if hZ < dy {
		aJ = dy
		goto f
	}
	dz = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[98])))
	h2 = m.Env.PySet_Add(m, w, h1)
	a = m.M
	if h2 < dz {
		aJ = dz
		goto f
	}
	b6 = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[99])))
	h5 = m.Env.PySet_Add(m, w, h4)
	a = m.M
	if h5 < b6 {
		aJ = b6
		goto f
	}
	x = m.Env.PyObject_RichCompare(m, ah, w, int32(1))
	a = m.M
	if x == 0 {
		aJ = b6
		goto f
	}
	h6 = m.G11
	if x == h6 {
		goto Z
	}
	h7 = m.G12
	if x == h7 {
		goto Z
	}
	h8 = m.G5
	if x != h8 {
		goto bw
	}
Z:
	h9 = m.G11
	b7 = base.B2i32(x == h9)
bx:
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto aa
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	dC = 0
	if b7 < dC {
		aJ = dC
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dD {
		goto ab
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dE
	if dE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto ac
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if b7 != 0 {
		goto by
	}
	ib = m.G1
	dH = 318
	a8 = m.Env.PyObject_Repr(m, v)
	a = m.M
	if a8 == 0 {
		P = dH
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[100])))
	id = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ie = m.G10
	if id == ie {
		G = a8
		goto bz
	}
	dI = Fn3992(m, a8, ic)
	a = m.M
	if dI == 0 {
		P = dH
		goto b
	}
	G = dI
bz:
	dJ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ii = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ax = Fn3993(m, b+64, 3, ii+36, dK<<25>>31+int32(uint32(dK)>>2)&7)
	a = m.M
	if ax != 0 {
		goto bA
	}
	a9 = 0
	bj = G
	bk = q
	bl = a9
	bm = 318
	bn = a9
	bo = a9
	bp = a9
	goto V
bw:
	ia = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	b7 = ia
	goto bx
by:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[98])))
	H = m.Env.PySequence_Contains(m, v, im)
	a = m.M
	if 0 <= H {
		goto bB
	}
	P = 319
	goto b
bA:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	ij = m.G38
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	ay = Fn3901(m, ik, b+136, -2147483647)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto ae
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	ba = 318
	if ay == 0 {
		P = ba
		goto b
	}
	Fn3994(m, ay, 0)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dP {
		P = ba
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		P = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	P = ba
	goto b
bB:
	in = m.G12
	io = m.G11
	if H == 1 {
		goto bC
	}
	t = in
bD:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dR + 1
bE:
	dS = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[97])))
	dT = m.Env.PySequence_Contains(m, v, iq)
	a = m.M
	if dS <= dT {
		goto bF
	}
	az = 0
	h = az
	i = 320
	j = q
	k = az
	l = d
	n = az
	o = az
	p = az
a:
	gB = m.G1
	Fn3895(m, gB+50861, i, gB+820)
	a = m.M
	ap = h
	aq = j
	ar = k
	as = l
	at = n
	au = o
	Q = t
	av = p
	aw = dS
	goto c
bC:
	t = io
	goto bD
bF:
	if dT != 1 {
		goto bG
	}
	b8 = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dU < 1073741824 {
		dW = dU
		b9 = b8
		goto af
	}
	c = b8
ag:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[103])))
	if iu == 0 {
		goto E
	}
	iv = m.G11
	if c == iv {
		goto bH
	}
	iw = m.G12
	if c != iw {
		goto bI
	}
bH:
	ix = m.G11
	dZ = base.B2i32(c == ix)
bJ:
	if H == 1 {
		goto E
	}
	if dZ != 0 {
		goto E
	}
	d0 = 0
	iy = m.G50
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	Fn3994(m, iz, d0)
	a = m.M
	d1 = d0
bK:
	gz = 321
	gA = d1
bL:
	cK = 0
	h = cK
	i = gz
	j = q
	k = c
	l = d
	n = gA
	o = cK
	p = cK
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dW + 1
	c = b9
	goto ag
bG:
	ir = m.G11
	is = m.G12
	if H == 1 {
		goto bM
	}
	bb = ir
bN:
	dV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dV {
		c = bb
		goto ag
	}
	dW = dV
	b9 = bb
	goto af
bM:
	bb = is
	goto bN
E:
	aj = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[99])))
	bc = m.Env.PySequence_Contains(m, v, iB)
	a = m.M
	if aj <= bc {
		goto bO
	}
	gz = 322
	gA = aj
	goto bL
bI:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dY < dX {
		d1 = dX
		goto bK
	}
	dZ = dY
	goto bJ
bO:
	iC = m.G12
	iD = m.G11
	if bc == 1 {
		goto bP
	}
	g = iC
bQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d2 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d2 + 1
bR:
	iE = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[104])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d3 {
		d4 = ca
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3 + 1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[104])))
	d4 = iG
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	iH = m.G12
	iI = m.G11
	d5 = base.B2i32(c == iI) | base.B2i32(c == iH)
	if d5 != 1 {
		goto bT
	}
	iJ = m.G11
	d9 = base.B2i32(c == iJ)
bU:
	if d9 == 0 {
		goto j
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[97])))
	ea = Fn3989(m, b+140, iL)
	a = m.M
	if ea != 0 {
		goto bV
	}
	cI = 325
	cJ = aj
ah:
	gy = 0
	h = gy
	i = cI
	j = q
	k = c
	l = d
	n = cJ
	o = gy
	p = g
	goto a
bP:
	g = iD
	goto bQ
bT:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d6 <= d7 {
		d9 = d7
		goto bU
	}
	d8 = 0
	h = d6
	i = 324
	j = q
	k = c
	l = d
	n = d8
	o = d8
	p = g
	goto a
j:
	if H != 1 {
		goto k
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[98])))
	ed = Fn3989(m, b+140, iN)
	a = m.M
	if ed != 0 {
		goto bW
	}
	cI = 327
	cJ = aj
	goto ah
bV:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto j
k:
	eg = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[105])))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[106])))
	iP = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cd, iP)
	a = m.M
	if aA == 0 {
		goto bX
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		y = aA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh + 1
	y = aA
ai:
	iT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iU = m.G28
	if iT == iU {
		goto bY
	}
	ak = 0
	aB = y
	eo = b + 68
	ep = -2147483646
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	iV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iV
	e = Fn3901(m, aB, eo, ep)
	a = m.M
	if ak == 0 {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < es {
		goto aj
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = et
	if et != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	cg = 0
	if e == cg {
		cH = cg
		goto G
	}
	iW = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[107])))
	iX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ev == 0 {
		goto b0
	}
	iY = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, W, eu)
	a = m.M
	r = iY
b1:
	if r != 0 {
		goto b2
	}
	h = 0
	i = 329
	j = q
	k = c
	l = d
	n = cg
	o = e
	p = g
	goto a
bW:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ee {
		goto k
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ef
	if ef != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto k
G:
	cI = 328
	cJ = cH
	goto ah
bX:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto b3
	}
	iQ = m.G15
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ei, iR)
	a = m.M
	if iS == 0 {
		cH = aj
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	ej = Fn3919(m, cd)
	a = m.M
	if ej == 0 {
		cH = aj
		goto G
	}
	y = ej
	goto ai
bY:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
b4:
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < el {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = el + 1
b5:
	em = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	ak = cf
	aB = ce
	eo = b + 64
	ep = 3
	goto bZ
b0:
	iZ = m.Env.PyObject_GetAttr(m, W, eu)
	a = m.M
	r = iZ
	goto b1
b2:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i0 = m.G26
	i1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[108])))
	if ew != i0 {
		goto b6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ch&1 == 0 {
		goto b7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		I = al
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
	I = al
al:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	jb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[107])))
	jc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if eF == 0 {
		goto b8
	}
	jd = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, W, eE, I)
	a = m.M
	eG = jd
b9:
	eH = 0
	if eH <= eG {
		goto ca
	}
	cD = eH
	cE = q
	cF = I
	cG = 329
an:
	br = cD
	bs = 0
	bt = cE
	bu = c
	bv = d
	aK = cF
	bw = cG
	bx = e
	by = t
	bz = g
	goto C
g:
	if am != 0 {
		I = am
		goto al
	}
	bA = r
	bB = 0
	bC = q
	bD = c
	bE = d
	bF = 329
	bG = e
	bH = t
	bI = g
	goto S
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ey != 0 {
		goto cc
	}
	eB = eA
cd:
	ja = m.Env.PyLong_FromLong(m, eB+1)
	a = m.M
	am = ja
	goto g
b6:
	i7 = m.G27
	if ew != i7 {
		goto ce
	}
	kK = *(*float64)(unsafe.Add(a, uint32(r)+8))
	i8 = m.Env.PyFloat_FromDouble(m, base.F64_add(kK, float64(1)))
	a = m.M
	am = i8
	goto g
b7:
	ey = ch & 2
	ez = int32(uint32(ch) >> 3)
	if ez == 1 {
		goto cb
	}
	if ez != 2 {
		goto cf
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	cL = ht<<30 | hu
	if ey != 0 {
		goto cg
	}
	cM = cL
ch:
	i2 = m.Env.PyLong_FromLongLong(m, cM+1)
	a = m.M
	am = i2
	goto g
cf:
	i3 = m.G26
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+48))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, r, al)
	a = m.M
	am = i6
	goto g
cg:
	cM = 0 - cL
	goto ch
ce:
	i9 = m.Env.PyNumber_InPlaceAdd(m, r, al)
	a = m.M
	am = i9
	goto g
cc:
	eB = 0 - eA
	goto cd
b8:
	je = m.Env.PyObject_SetAttr(m, W, eE, I)
	a = m.M
	eG = je
	goto b9
ca:
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	jf = m.G5
	if q != jf {
		u = q
		goto H
	}
	jg = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[109])))
	eK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eK {
		bd = ci
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eK + 1
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[109])))
	bd = ji
ci:
	jj = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < eL {
		u = bd
		goto H
	}
	jk = m.G5
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = eM
	if eM != 0 {
		u = bd
		goto H
	}
	jl = m.G5
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
	u = bd
H:
	X = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[110])))
	eN = Fn4000(m, u, jn)
	a = m.M
	if !(X <= eN) {
		h = 0
		i = 332
		j = u
		k = c
		l = d
		n = X
		o = e
		p = g
		goto a
	}
	if eN == 0 {
		f = u
		goto ap
	}
	eO = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[105])))
	cj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[111])))
	jp = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cj, jp)
	a = m.M
	if aC == 0 {
		goto cj
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eP {
		z = aC
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eP + 1
	z = aC
aq:
	jt = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[112])))
	ju = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eT == 0 {
		goto ck
	}
	jv = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, z, eS)
	a = m.M
	ck = jv
cl:
	if ck != 0 {
		goto cm
	}
	cD = 0
	cE = u
	cF = z
	cG = 333
	goto an
ar:
	h = 0
	i = 333
	j = u
	k = c
	l = d
	n = X
	o = e
	p = g
	goto a
ap:
	jx = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[110])))
	if f == eY {
		goto cn
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jy = m.G26
	if eZ != jy {
		goto co
	}
	jz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = jz & 1
as:
	if cl == 0 {
		goto cp
	}
cn:
	if bc == 1 {
		goto cq
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jD
	jE = m.G38
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	aD = Fn3901(m, jF, b+68, -2147483647)
	a = m.M
	jG = m.G12
	if aD == cm {
		bf = cm
		bg = jG
		goto I
	}
	be = 0
	Fn3994(m, aD, be)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	jH = m.G12
	if 1073741823 < e2 {
		bf = be
		bg = jH
		goto I
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e3
	jI = m.G12
	if e3 != 0 {
		bf = be
		bg = jI
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	jJ = m.G12
	bf = be
	bg = jJ
I:
	h = 0
	i = 336
	j = f
	k = c
	l = d
	n = bf
	o = e
	p = bg
	goto a
cj:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto cr
	}
	jq = m.G15
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eQ, jr)
	a = m.M
	if js == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	eR = Fn3919(m, cj)
	a = m.M
	if eR == 0 {
		goto ar
	}
	z = eR
	goto aq
ck:
	jw = m.Env.PyObject_GetAttr(m, z, eS)
	a = m.M
	ck = jw
	goto cl
cm:
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eU {
		goto at
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto au
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	f = ck
	goto ap
av:
	ap = 0
	aq = f
	ar = c
	as = d
	at = 0
	au = e
	Q = t
	av = gx
	aw = e
	goto c
cp:
	if d5 != 0 {
		goto cs
	}
	e5 = 0
	e6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if e5 <= e6 {
		goto ct
	}
	h = e5
	i = 338
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
co:
	jA = m.G27
	if eZ == jA {
		kL = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cl = base.F64_eq(kL, float64(0))
		goto as
	}
	e0 = 0
	jB = m.Env.PyObject_RichCompare(m, f, eY, int32(2))
	a = m.M
	e1 = Fn3984(m, jB)
	a = m.M
	if e0 <= e1 {
		cl = e1
		goto as
	}
	h = e0
	i = 334
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
cq:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	jK = m.G11
	if 1073741823 < e4 {
		gx = jK
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e4 + 1
	jL = m.G11
	gx = jL
	goto av
aw:
	h = 0
	i = 341
	j = f
	k = c
	l = d
	n = gw
	o = e
	p = g
	goto a
ax:
	gs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ay:
	gu = m.G1
	Fn3895(m, gu+50861, gr, gu+820)
	a = m.M
	gv = 0
	ap = gq
	aq = f
	ar = c
	as = d
	at = gv
	au = e
	Q = t
	av = g
	aw = gv
	goto c
az:
	h = 0
	i = 344
	j = f
	k = c
	l = d
	n = gp
	o = e
	p = g
	goto a
J:
	if bc != 1 {
		goto cu
	}
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	kg = m.G11
	if 1073741823 < fO {
		fP = kg
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fO + 1
	kh = m.G11
	fP = kh
cv:
	ap = s
	aq = f
	ar = c
	as = d
	at = 0
	au = e
	Q = t
	av = fP
	aw = s
	goto c
aA:
	if fn == 0 {
		goto cw
	}
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[111])))
	K = Fn3898(m, jX)
	a = m.M
	if K == 0 {
		gw = X
		goto aw
	}
	jY = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[114])))
	jZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fp == 0 {
		goto cx
	}
	j0 = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, K, fo)
	a = m.M
	B = j0
cy:
	if B != 0 {
		goto cz
	}
	cD = 0
	cE = f
	cF = K
	cG = 341
	goto an
aB:
	h = 0
	i = 339
	j = f
	k = c
	l = d
	n = fm
	o = e
	p = g
	goto a
aC:
	fk = 0
	fl = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fk <= fl {
		fn = fl
		goto aA
	}
	h = fk
	i = 340
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
aD:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[111])))
	J = Fn3898(m, jP)
	a = m.M
	if J == 0 {
		fm = X
		goto aB
	}
	jQ = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[115])))
	jR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if e8 == 0 {
		goto cA
	}
	jS = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, J, e7)
	a = m.M
	A = jS
cB:
	if A != 0 {
		goto cC
	}
	bh = J
	gq = 0
	gr = 339
	goto ax
ct:
	if H != 1 {
		goto aC
	}
	if e6 == 0 {
		goto aC
	}
	goto aD
cs:
	if H != 1 {
		goto cD
	}
	jM = m.G11
	if c == jM {
		goto aD
	}
cD:
	jN = m.G11
	fn = base.B2i32(c == jN)
	goto aA
cA:
	jT = m.Env.PyObject_GetAttr(m, J, e7)
	a = m.M
	A = jT
	goto cB
cC:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	jU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jV = m.G28
	if jU == jV {
		goto cE
	}
	cp = 0
	ff = b + 64 | 4
	fg = -2147483645
	aE = A
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	fh = Fn3901(m, aE, ff, fg)
	a = m.M
	Fn3881(m, cp)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	if fh != 0 {
		s = fh
		goto J
	}
	fm = 0
	goto aB
cE:
	cn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	co = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fb {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fb + 1
cG:
	fc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fd {
		goto aG
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	cp = co
	ff = b + 64
	fg = 4
	aE = cn
	goto cF
cw:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[103])))
	if j5 == 0 {
		goto aH
	}
	if H == 1 {
		goto aH
	}
	ct = 0
	j6 = m.G50
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	Fn3994(m, j7, ct)
	a = m.M
	h = ct
	i = 343
	j = f
	k = c
	l = d
	n = ct
	o = e
	p = g
	goto a
cx:
	j1 = m.Env.PyObject_GetAttr(m, K, fo)
	a = m.M
	B = j1
	goto cy
cz:
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	j2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j3 = m.G28
	if j2 == j3 {
		goto cI
	}
	aF = B
	fw = b + 68
	fx = -2147483646
	cs = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	fy = Fn3901(m, aF, fw, fx)
	a = m.M
	Fn3881(m, cs)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	if fy != 0 {
		s = fy
		goto J
	}
	gw = 0
	goto aw
cI:
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fs + 1
cK:
	ft = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ft {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ft + 1
cL:
	fu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	aF = cq
	fw = b + 64
	fx = 3
	cs = cr
	goto cJ
aH:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[111])))
	L = Fn3898(m, j9)
	a = m.M
	if L == 0 {
		gp = X
		goto az
	}
	ka = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[116])))
	kb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if fC == 0 {
		goto cM
	}
	kc = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, L, fB)
	a = m.M
	C = kc
cN:
	if C != 0 {
		goto cO
	}
	bj = L
	bk = f
	bl = c
	bm = 344
	bn = e
	bo = t
	bp = g
	goto V
cM:
	kd = m.Env.PyObject_GetAttr(m, L, fB)
	a = m.M
	C = kd
	goto cN
cO:
	fD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fD {
		goto aL
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fE
	if fE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ke = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kf = m.G28
	if ke == kf {
		goto cP
	}
	cw = 0
	fJ = b + 68
	fK = -2147483646
	aG = C
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
	fL = Fn3901(m, aG, fJ, fK)
	a = m.M
	Fn3881(m, cw)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	if fL != 0 {
		s = fL
		goto J
	}
	gp = 0
	goto az
cP:
	cu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fF {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fF + 1
cR:
	fG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fG + 1
cS:
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	cw = cv
	fJ = b + 64
	fK = 3
	aG = cu
	goto cQ
cu:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[111])))
	kk = m.G12
	N = Fn3898(m, kj)
	a = m.M
	if N == 0 {
		h = s
		i = 347
		j = f
		k = c
		l = d
		n = X
		o = e
		p = kk
		goto a
	}
	kl = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[117])))
	km = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if fR == 0 {
		goto cT
	}
	kn = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, N, fQ)
	a = m.M
	D = kn
cU:
	if D != 0 {
		goto cV
	}
	bh = N
	gq = s
	gr = 347
	goto ax
cT:
	ko = m.Env.PyObject_GetAttr(m, N, fQ)
	a = m.M
	D = ko
	goto cU
cV:
	fS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fS {
		goto aO
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fT
	if fT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aO:
	kp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kq = m.G28
	if kp == kq {
		goto cW
	}
	cz = 0
	aH = D
	fY = b + 68
	fZ = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	an = Fn3901(m, aH, fY, fZ)
	a = m.M
	Fn3881(m, cz)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f0 {
		goto aP
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f1
	if f1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	kr = m.G12
	f2 = 0
	if an != 0 {
		goto cY
	}
	h = s
	i = 347
	j = f
	k = c
	l = d
	n = f2
	o = e
	p = kr
	goto a
cW:
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fU {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fU + 1
cZ:
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fV + 1
c0:
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	cz = cy
	aH = cx
	fY = b + 64
	fZ = 2
	goto cX
cY:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f3 {
		goto aR
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f4
	if f4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aR:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[111])))
	ku = m.G12
	O = Fn3898(m, kt)
	a = m.M
	if O == 0 {
		gm = f2
		gn = ku
		goto aS
	}
	kv = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[118])))
	kw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if f6 == 0 {
		goto c1
	}
	kx = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, O, f5)
	a = m.M
	E = kx
c2:
	kz = m.G12
	if E != 0 {
		goto c3
	}
	br = 0
	bs = s
	bt = f
	bu = c
	bv = an
	aK = O
	bw = 348
	bx = e
	by = t
	bz = kz
	goto C
aS:
	h = s
	i = 348
	j = f
	k = c
	l = an
	n = gm
	o = e
	p = gn
	goto a
c1:
	ky = m.Env.PyObject_GetAttr(m, O, f5)
	a = m.M
	E = ky
	goto c2
c3:
	f7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f7 {
		goto aT
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	kA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kB = m.G28
	if kA == kB {
		goto c4
	}
	aI = E
	cC = 0
	gd = b + 64 | 4
	ge = -2147483644
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	F = Fn3901(m, aI, gd, ge)
	a = m.M
	Fn3881(m, cC)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	kC = m.G12
	if F != 0 {
		goto c6
	}
	gm = 0
	gn = kC
	goto aS
c4:
	cA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f9 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f9 + 1
c7:
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga + 1
c8:
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gb {
		goto aV
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gc
	if gc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	aI = cA
	cC = cB
	gd = b + 64
	ge = 5
	goto c5
c6:
	kD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[119])))
	kE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kE)+76))
	if gi == 0 {
		goto c9
	}
	kF = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, F, gh, v)
	a = m.M
	gj = kF
da:
	kH = m.G12
	if 0 <= gj {
		goto db
	}
	h = s
	i = 349
	j = f
	k = c
	l = an
	n = F
	o = e
	p = kH
	goto a
c9:
	kG = m.Env.PyObject_SetAttr(m, F, gh, v)
	a = m.M
	gj = kG
	goto da
db:
	gk = *(*int32)(unsafe.Add(a, uint32(F)))
	kI = m.G12
	if 1073741823 < gk {
		gl = kI
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gk + 1
	kJ = m.G12
	gl = kJ
dc:
	ap = s
	aq = f
	ar = c
	as = an
	at = F
	au = e
	Q = t
	av = gl
	aw = F
	goto c
}
func Fn6294(m *base.Module) int32 {
	a := m.M
	var bA, b, as, c, B, bB, bC, bD, bE, ao, bF, bG, at, C, bH, bI int32
	var bJ, bK, bL, bM, bN, au, N, bO, bP, ap, bQ, bR, av, O, bS, bT int32
	var bU, bV, bW, bX, aw, D, bY, bZ, b0, b1, b2, b3, b4, ax, o, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, ay, v, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, az, E, cp, cq, cr, cs, ct, cu, cv, aA, F int32
	var cw, cx, cy, cz, cA, cB, cC, aB, G, cD, cE, cF, cG, cH, cI, cJ int32
	var aC, ag, cK, cL, cM, cN, aD, P, cO, cP, cQ, cR, cS, aE, ah, cT int32
	var cU, cV, cW, aF, ai, cX, cY, cZ, c0, aG, V, c1, c2, c3, c4, c5 int32
	var aH, w, c6, c7, c8, c9, da, db, dc, dd, de, aI, p, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, aJ, H, dq, dr, ds, dt, du, dv int32
	var dw, aK, e, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, aL, I, dN, dO, dP, dQ, dR, dS, dT, aM, Q, dU, dV int32
	var aN, dW, dX, dY, aO, W, dZ, aP, d0, d1, d2, aQ, aj, d3, d4, d5 int32
	var d6, aR, x, d7, d8, d9, ea, eb, ec, ed, ee, ef, aS, d, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, aT, X, eB, eC, eD, eE, eF, aU, R, eG, eH, eI, eJ int32
	var eK, eL, aV, f, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, aW, q, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var aX, s, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aY, Y, fm, fn int32
	var fo, fp, fq, aZ, y, fr, fs, ft, fu, fv, fw, fx, fy, a0, l, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, a1, r, fL, fM, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, a2, t, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, a3, Z, f5, f6, f7, f8, f9, a4, ak, ga, gb, gc, gd int32
	var a5, h, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, a6 int32
	var al, gs, gt, gu, gv, a7, g, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, a8, i, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, a9, aa, gW, gX, gY, gZ, g0, ba, S, g1, g2, g3, g4 int32
	var g5, g6, bb, J, g7, g8, g9, ha, hb, hc, hd, bc, am, he, hf, hg int32
	var hh, bd, j, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, be int32
	var n, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, bf, ab, hG int32
	var hH, hI, hJ, hK, bg, T, hL, hM, hN, hO, hP, hQ, bh, ac, hR, hS int32
	var hT, hU, hV, bi, U, hW, hX, bj, hY, hZ, h0, bk, ad, h1, h2, h3 int32
	var h4, h5, bl, ae, h6, h7, h8, h9, ia, bm, k, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, bn, K, ip, iq, ir, is, it, iu int32
	var iv, bo, af, iw, ix, iy, iz, iA, bp, z, iB, iC, iD, iE, iF, iG int32
	var iH, iI, bq, L, iJ, br, iK, iL, iM, iN, iO, bs, u, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, iY, bt, A, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, bu, bv, bw, aq, bx, ar, by, bz, an int32
	var i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb int64
	bA = m.G0
	b = bA - 560
	m.G0 = b
	as = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		an = as
		goto b
	}
	B = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bE
	ao = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ao
	i7 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i7
	bF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	at = Fn6329(m, b+472, b+480, bF, ao, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bK
	i8 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i8
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	au = Fn6329(m, b+464, b+480, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132]))) = au
	if au == 0 {
		goto a
	}
	N = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bP
	i9 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i9
	ap = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ap
	ja = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ja
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127])))
	av = Fn6329(m, b+456, b+480, bQ, ap, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134]))) = av
	if av == 0 {
		goto a
	}
	O = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bU
	jb = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jb
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[126])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[131])))
	aw = Fn6329(m, b+448, b+480, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[136]))) = aw
	if aw == 0 {
		goto a
	}
	D = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = b1
	jc = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jc
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[126])))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[139])))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	ax = Fn6329(m, b+440, b+480, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[141]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	jd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jd
	ay = Fn6329(m, b+432, b+480, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cl
	je = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = je
	cm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	az = Fn6329(m, b+424, b+480, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151]))) = az
	if az == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cs
	jf = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jf
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[139])))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	aA = Fn6329(m, b+416, b+480, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153]))) = aA
	if aA == 0 {
		goto a
	}
	F = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cz
	jg = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jg
	cA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[126])))
	cB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[139])))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	aB = Fn6329(m, b+408, b+480, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155]))) = aB
	if aB == 0 {
		goto a
	}
	G = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cG
	jh = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jh
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[126])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[139])))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	aC = Fn6329(m, b+400, b+480, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157]))) = aC
	if aC == 0 {
		goto a
	}
	ag = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cK
	ji = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ji
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[159])))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[160])))
	aD = Fn6329(m, b+392, b+480, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[161]))) = aD
	if aD == 0 {
		goto a
	}
	P = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cO
	jj = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = jj
	cP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cP
	jk = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jk
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[126])))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[165])))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[166])))
	aE = Fn6329(m, b+384, b+480, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[167]))) = aE
	if aE == 0 {
		goto a
	}
	ah = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cT
	jl = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jl
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[126])))
	cV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[169])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[170])))
	aF = Fn6329(m, b+376, b+480, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[171]))) = aF
	if aF == 0 {
		goto a
	}
	ai = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cX
	jm = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jm
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[159])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[160])))
	aG = Fn6329(m, b+368, b+480, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[173]))) = aG
	if aG == 0 {
		goto a
	}
	V = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c2
	jn = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jn
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[126])))
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[165])))
	c5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[176])))
	aH = Fn6329(m, b+360, b+480, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = db
	jo = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jo
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[126])))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[179])))
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	aI = Fn6329(m, b+352, b+480, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181]))) = aI
	if aI == 0 {
		goto a
	}
	p = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	jp = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jp
	aJ = Fn6329(m, b+344, b+480, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187]))) = aJ
	if aJ == 0 {
		goto a
	}
	H = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dt
	jq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jq
	du = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	dv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	aK = Fn6329(m, b+336, b+480, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189]))) = aK
	if aK == 0 {
		goto a
	}
	e = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dJ
	jr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jr
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	aL = Fn6329(m, b+328, b+480, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198]))) = aL
	if aL == 0 {
		goto a
	}
	I = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dQ
	js = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = js
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204])))
	aM = Fn6329(m, b+320, b+480, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[205]))) = aM
	if aM == 0 {
		goto a
	}
	Q = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dV
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aN
	jt = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jt
	dW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126])))
	dX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[210])))
	aO = Fn6329(m, b+312, b+480, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[211]))) = aO
	if aO == 0 {
		goto a
	}
	W = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dZ
	aP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aP
	ju = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ju
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[126])))
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[213])))
	d2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[214])))
	aQ = Fn6329(m, b+304, b+480, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[215]))) = aQ
	if aQ == 0 {
		goto a
	}
	aj = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d3
	jv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jv
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[126])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[218])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[219])))
	aR = Fn6329(m, b+296, b+480, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[220]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ec
	jw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jw
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[227])))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[228])))
	aS = Fn6329(m, b+288, b+480, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[229]))) = aS
	if aS == 0 {
		goto a
	}
	d = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = el
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = em
	jx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = jx
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	jy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jy
	aT = Fn6329(m, b+280, b+480, eA, ez, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249]))) = aT
	if aT == 0 {
		goto a
	}
	X = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eC
	jz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jz
	eD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[126])))
	eE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[251])))
	eF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[252])))
	aU = Fn6329(m, b+272, b+480, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[253]))) = aU
	if aU == 0 {
		goto a
	}
	R = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eI
	jA = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jA
	eJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[126])))
	eK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[255])))
	eL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[256])))
	aV = Fn6329(m, b+264, b+480, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[257]))) = aV
	if aV == 0 {
		goto a
	}
	f = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eY
	jB = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jB
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	aW = Fn6329(m, b+256, b+480, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269]))) = aW
	if aW == 0 {
		goto a
	}
	q = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e5
	jC = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jC
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	fa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	fb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[126])))
	jD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jD
	aX = Fn6329(m, b+248, b+480, fb, fa, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[273]))) = aX
	if aX == 0 {
		goto a
	}
	s = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	fl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[277])))
	jE = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jE
	aY = Fn6329(m, b+240, b+480, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279]))) = aY
	if aY == 0 {
		goto a
	}
	Y = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fn
	jF = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jF
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[126])))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[282])))
	fq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[283])))
	aZ = Fn6329(m, b+232, b+480, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[284]))) = aZ
	if aZ == 0 {
		goto a
	}
	y = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fv
	jG = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jG
	fw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[287])))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[288])))
	a0 = Fn6329(m, b+224, b+480, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[289]))) = a0
	if a0 == 0 {
		goto a
	}
	l = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fH
	jH = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jH
	fI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	fK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	a1 = Fn6329(m, b+216, b+480, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292]))) = a1
	if a1 == 0 {
		goto a
	}
	r = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fO
	jI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jI
	fP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[293])))
	fT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[251])))
	fU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	jJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jJ
	a2 = Fn6329(m, b+208, b+480, fU, fT, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[295]))) = a2
	if a2 == 0 {
		goto a
	}
	t = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[255])))
	f4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[277])))
	jK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jK
	a3 = Fn6329(m, b+200, b+480, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297]))) = a3
	if a3 == 0 {
		goto a
	}
	Z = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f6
	jL = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jL
	f7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[282])))
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[299])))
	a4 = Fn6329(m, b+192, b+480, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[300]))) = a4
	if a4 == 0 {
		goto a
	}
	ak = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ga
	jM = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jM
	gb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[126])))
	gc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[287])))
	gd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[302])))
	a5 = Fn6329(m, b+184, b+480, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[303]))) = a5
	if a5 == 0 {
		goto a
	}
	h = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gn
	jN = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jN
	gp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	a6 = Fn6329(m, b+176, b+480, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307]))) = a6
	if a6 == 0 {
		goto a
	}
	al = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gs
	jO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jO
	gt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[126])))
	gu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[304])))
	gv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[309])))
	a7 = Fn6329(m, b+168, b+480, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[310]))) = a7
	if a7 == 0 {
		goto a
	}
	g = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gA
	jP = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = jP
	gB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gF
	jQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jQ
	gG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	gH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	a8 = Fn6329(m, b+160, b+480, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316]))) = a8
	if a8 == 0 {
		goto a
	}
	i = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gS
	jR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jR
	gT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	gU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	gV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322])))
	a9 = Fn6329(m, b+152, b+480, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[323]))) = a9
	if a9 == 0 {
		goto a
	}
	aa = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gX
	jS = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jS
	gY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[126])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[282])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[325])))
	ba = Fn6329(m, b+144, b+480, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[326]))) = ba
	if ba == 0 {
		goto a
	}
	S = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g3
	jT = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jT
	g4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126])))
	g5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[287])))
	g6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[328])))
	bb = Fn6329(m, b+136, b+480, g4, g5, g6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[329]))) = bb
	if bb == 0 {
		goto a
	}
	J = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ha
	jU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jU
	hb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	hc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[203])))
	hd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[332])))
	bc = Fn6329(m, b+128, b+480, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[333]))) = bc
	if bc == 0 {
		goto a
	}
	am = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = he
	jV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jV
	hf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[126])))
	hg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[304])))
	hh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[335])))
	bd = Fn6329(m, b+120, b+480, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[336]))) = bd
	if bd == 0 {
		goto a
	}
	j = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hm
	jW = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = jW
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hq
	jX = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jX
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[339])))
	be = Fn6329(m, b+112, b+480, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[340]))) = be
	if be == 0 {
		goto a
	}
	n = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hC
	jY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jY
	hD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	hE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	hF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[342])))
	bf = Fn6329(m, b+104, b+480, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[343]))) = bf
	if bf == 0 {
		goto a
	}
	ab = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hH
	jZ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jZ
	hI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[126])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[282])))
	hK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[345])))
	bg = Fn6329(m, b+96, b+480, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[346]))) = bg
	if bg == 0 {
		goto a
	}
	T = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hN
	j0 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j0
	hO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[126])))
	hP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[287])))
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[328])))
	bh = Fn6329(m, b+88, b+480, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[348]))) = bh
	if bh == 0 {
		goto a
	}
	ac = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hS
	j1 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j1
	hT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[126])))
	hU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[203])))
	hV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[351])))
	bi = Fn6329(m, b+80, b+480, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[352]))) = bi
	if bi == 0 {
		goto a
	}
	U = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hX
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bj
	j2 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j2
	hY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[126])))
	hZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[356])))
	h0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[357])))
	bk = Fn6329(m, b+72, b+480, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[358]))) = bk
	if bk == 0 {
		goto a
	}
	ad = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = h2
	j3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j3
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[126])))
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[203])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[361])))
	bl = Fn6329(m, b+64, b+480, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[362]))) = bl
	if bl == 0 {
		goto a
	}
	ae = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = h7
	j4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j4
	h8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145])))
	ia = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[364])))
	bm = Fn6329(m, b+56, b+480, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[365]))) = bm
	if bm == 0 {
		goto a
	}
	k = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = il
	j5 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j5
	im = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	in = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	io = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[369])))
	bn = Fn6329(m, b+48, b+480, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[370]))) = bn
	if bn == 0 {
		goto a
	}
	K = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = is
	j6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j6
	it = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126])))
	iu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[255])))
	iv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[372])))
	bo = Fn6329(m, b+40, b+480, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[373]))) = bo
	if bo == 0 {
		goto a
	}
	af = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ix
	j7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j7
	iy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[126])))
	iz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[282])))
	iA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[375])))
	bp = Fn6329(m, b+32, b+480, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[376]))) = bp
	if bp == 0 {
		goto a
	}
	z = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iF
	j8 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j8
	iG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
	iH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[378])))
	iI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[379])))
	bq = Fn6329(m, b+24, b+480, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[380]))) = bq
	if bq == 0 {
		goto a
	}
	L = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iJ
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = br
	iK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iM
	j9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j9
	iN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	iO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[382])))
	bs = Fn6329(m, b+16, b+480, iN, br, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[383]))) = bs
	if bs == 0 {
		goto a
	}
	u = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126])))
	iX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[384])))
	iY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[385])))
	ka = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ka
	bt = Fn6329(m, b+8, b+480, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[387]))) = bt
	if bt == 0 {
		goto a
	}
	A = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i3
	kb = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b))) = kb
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	i5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[389])))
	i6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[390])))
	bu = Fn6329(m, b, b+480, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[391]))) = bu
	if bu == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		an = 0
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	aq = 0
	if bw == aq {
		bz = aq
		goto c
	}
	an = aq
b:
	m.G0 = b + 560
	return an
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = bz
	goto b
a:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		an = as
		goto b
	}
	ar = -1
	by = bx + ar
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		an = ar
		goto b
	}
	bz = ar
	goto c
}
func Fn6826(m *base.Module, l0 int32) int32 {
	a := m.M
	var dz, d, dA, bM, dB, dC, dD, bN, bO, J, U, bP, bQ, bR, bS, bT int32
	var bU, V, dE, dF, dG, dH, W, bV, X, bW, dI, bX, Y, dJ, bY, dK int32
	var bZ, b0, b1, b2, b3, b4, b5, Z, j, C, b6, b7, aa, dL, dM, u int32
	var K, q, dN, dO, b8, b9, dP, ca, cb, ab, D, dQ, dR, ac, L, ad int32
	var ae, N, O, af, P, ag, ah, dS, dT, cc, cd, Q, dU, R, ce, cf int32
	var dV, cg, ch, dW, ci, cj, dX, ck, cl, cm, ai, r, s, dY, dZ, d0 int32
	var cn, d1, co, d2, cp, d3, cq, d4, cr, d5, cs, d6, aj, ak, d7, d8 int32
	var ct, cu, d9, ea, cv, E, cw, cx, cy, cz, eb, ec, cA, ed, ee, ef int32
	var eg, al, eh, ei, ej, ek, am, el, em, cB, en, eo, l, an, ep, eq int32
	var v, er, es, et, cC, w, ao, cD, eu, ev, ew, cE, cF, cG, ex, ey int32
	var t, cH, ez, cI, x, eA, eB, eC, cJ, cK, cL, cM, e, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, y, cN, cO, ff, fg, fh, cP, cQ, ap, fi, fj, fk, fl int32
	var aq, fm, fn, fo, fp, ar, fq, fr, fs, ft, as, fu, fv, fw, fx, at int32
	var fy, fz, fA, fB, au, fC, fD, fE, fF, av, fG, fH, fI, fJ, aw, fK int32
	var fL, fM, fN, ax, fO, fP, fQ, fR, ay, fS, fT, fU, fV, az, fW, fX int32
	var fY, fZ, aA, f0, f1, f2, f3, aB, f4, f5, f6, f7, aC, f8, f9, ga int32
	var gb, aD, gc, gd, ge, gf, aE, gg, gh, gi, gj, aF, gk, gl, gm, gn int32
	var aG, gp, gq, gr, gs, aH, gt, gu, gv, gw, aI, gx, gy, gz, gA, aJ int32
	var gB, gC, gD, gE, aK, gF, gG, gH, gI, aL, gJ, gK, gL, gM, aM, gN int32
	var gO, gP, gQ, aN, gR, gS, gT, gU, aO, gV, gW, gX, gY, aP, gZ, g0 int32
	var g1, g2, aQ, g3, g4, g5, g6, aR, g7, g8, g9, ha, aS, hb, hc, hd int32
	var he, aT, hf, hg, hh, hi, aU, hj, hk, hl, hm, aV, hn, ho, hp, hq int32
	var aW, hr, hs, ht, hu, aX, hv, hw, hx, hy, aY, hz, hA, hB, hC, aZ int32
	var hD, hE, hF, hG, a0, hH, hI, hJ, hK, a1, hL, hM, hN, hO, a2, hP int32
	var hQ, hR, hS, a3, hT, hU, hV, hW, a4, hX, hY, hZ, h0, a5, h1, h2 int32
	var h3, h4, a6, h5, h6, h7, h8, a7, h9, ia, ib, ic, a8, id, ie, ig int32
	var ih, a9, ii, ij, ik, il, ba, im, in, io, ip, bb, iq, ir, is, it int32
	var bc, iu, iv, iw, ix, bd, iy, iz, iA, iB, be, iC, iD, iE, iF, bf int32
	var iG, iH, iI, iJ, bg, iK, iL, iM, iN, bh, iO, iP, iQ, iR, bi, iS int32
	var iT, iU, iV, bj, iW, iX, iY, iZ, bk, i0, i1, i2, i3, bl, i4, i5 int32
	var i6, i7, bm, i8, i9, ja, jb, bn, jc, jd, je, jf, bo, jg, jh, ji int32
	var jj, bp, jk, jl, jm, jn, bq, jo, jp, jq, jr, br, js, jt, ju, jv int32
	var bs, jw, jx, jy, jz, bt, jA, jB, jC, jD, bu, jE, jF, jG, jH, bv int32
	var jI, jJ, jK, jL, bw, jM, jN, jO, jP, bx, jQ, jR, jS, jT, by, jU int32
	var jV, jW, jX, bz, jY, jZ, j0, j1, bA, j2, j3, j4, j5, bB, j6, j7 int32
	var j8, j9, bC, ka, kb, kc, kd, bD, ke, kf, kg, kh, bE, ki, kj, kk int32
	var kl, i, cR, S, cS, km, kn, ko, cT, cU, kp, kq, kr, cV, cW, ks int32
	var kt, ku, cX, cY, kv, kw, kx, cZ, c0, ky, kz, kA, c1, c2, k, c3 int32
	var bF, c4, kB, kC, kD, c5, kE, kF, kG, F, kH, kI, kJ, kK, o, kL int32
	var G, c6, kM, kN, kO, c7, c8, n, c9, da, kP, kQ, kR, H, kS, kT int32
	var kU, kV, p, kW, I, db, dc, kX, kY, kZ, dd, de, z, df, dg, k0 int32
	var k1, k2, dh, di, f, g, h, dj, dk, A, B, dl, dm, dn, bG, bH int32
	var do, dp, k3, k4, k5, bI, bJ, dq, dr, ds, dt, b, c, k6, du, k7 int32
	var k8, bK, dv, T, k9, dw, dx, la, lb, lc, ld, le, lf, dy, bL int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var lw, lx, ly, lz int64
	_, _, _ = dI, kL, kW
	dz = m.G0
	d = dz - 368
	m.G0 = d
	dA = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[392])))
	if bM == 0 {
		goto x
	}
	if bM != l0 {
		goto y
	}
	bL = 0
h:
	m.G0 = d + 368
	return bL
x:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN + 1
z:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[392]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[393]))) = J
	U = 0
	if J != 0 {
		goto A
	}
	b = U
	c = 1
a:
	k6 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[392])))
	if du == 0 {
		goto B
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[393])))
	if b^1|base.B2i32(k8 == 0) != 0 {
		T = du
		goto C
	}
	bK = m.G1
	Fn6835(m, bK+10492, c, bK+899)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[392])))
	if dv == 0 {
		goto c
	}
	T = dv
C:
	k9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[392]))) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dx
	if dx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[392])))
	if lf != 0 {
		goto D
	}
	dy = -1
E:
	bL = dy
	goto h
y:
	dB = m.G1
	dC = m.G6
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+84429)
	a = m.M
	bL = -1
	goto h
A:
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bP + 1
F:
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[394]))) = bR
	if bR == 0 {
		b = U
		c = 1
		goto a
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[395]))) = bT
	if bT == 0 {
		b = U
		c = 1
		goto a
	}
	bU = 0
	V = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[392])))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[394])))
	dG = m.Env.PyObject_SetAttrString(m, dE, V+71284, dF)
	a = m.M
	if !(bU <= dG) {
		b = bU
		c = 1
		goto a
	}
	dH = m.G7
	W = *(*int32)(unsafe.Add(a, uint32(dH)))
	if W&-65536 == 51314688 {
		goto G
	}
	bV = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(W) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(W)>>(uint(bV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X + 10497
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X + 38923
	bW = d + 48
	dI = m.Env.PyOS_snprintf(m, bW, int32(200), X+58098, d+bV)
	a = m.M
	bX = 1
	Y = 0
	dJ = m.Env.PyErr_WarnEx(m, Y, bW, bX)
	a = m.M
	if dJ < Y {
		b = Y
		c = bX
		goto a
	}
G:
	bY = 0
	dK = m.G1
	bZ = m.Env.PyTuple_New(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[396]))) = bZ
	if bZ == 0 {
		b = bY
		c = 1
		goto a
	}
	b0 = 0
	b1 = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, b1+89434, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[397]))) = b2
	if b2 == 0 {
		b = b0
		c = 1
		goto a
	}
	b3 = 0
	b4 = m.G1
	b5 = m.Env.PyUnicode_FromStringAndSize(m, b4+89434, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[398]))) = b5
	if b5 == 0 {
		b = b3
		c = 1
		goto a
	}
	Z = 0
	j = m.Env.PyBytes_FromStringAndSize(m, Z, int32(2577))
	a = m.M
	if j == Z {
		b = Z
		c = 1
		goto a
	}
	C = j + 16
	b6 = 0
	b7 = b6
	aa = b6
H:
	dL = m.G1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+407504+aa))))
	u = b7
	K = dM | 65280
	q = aa + 1
I:
	if K&1 == 0 {
		goto J
	}
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+407504+q))))
	*(*uint8)(unsafe.Add(a, uint32(C+u))) = uint8(dO)
	b8 = 1
	N = u + b8
	O = q + b8
K:
	if 2577 <= uint32(N) {
		goto L
	}
	if K&512 == 0 {
		b7 = N
		aa = O
		goto H
	}
	u = N
	K = int32(uint32(K) >> 1)
	q = O
	goto I
L:
	if O != 1767 {
		goto M
	}
	af = 0
	P = af
	ag = af
	ah = af
N:
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+407008+P))))
	cc = dT & 63
	cd = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, C+ah, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Q
	if Q == cd {
		R = Q
		goto i
	}
	if uint32(ag) < 8 {
		R = Q
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = dU
i:
	if R != 0 {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	b = 0
	c = 1
	goto a
J:
	b9 = q + 2
	dP = m.G1
	ca = dP + 407504 + q
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	ab = cb & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ca+1))))
	if cb <= -1 {
		goto P
	}
	ac = b9
	L = D
	ad = ab
k:
	ae = L + 3
	if ae == 0 {
		goto Q
	}
	base.MemoryCopy(m, C+u, C+(u-(ad+L))+-3, ae)
Q:
	N = ae + u
	O = ac
	goto K
P:
	if !(base.I32_extend8_s(D) < 0) {
		ac = b9
		L = D & 31
		ad = D<<2&384 + ab
		goto k
	}
	dQ = m.G1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+407504+q+2))))
	ac = q + 3
	L = dR
	ad = D<<7&16256 + ab
	goto k
l:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = ds
	c = dt
	goto a
M:
	k3 = m.G1
	k4 = m.G6
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	m.Env.PyErr_SetString(m, k5, k3+57320)
	a = m.M
	bI = 0
	bJ = 1
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		b = bI
		c = bJ
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		b = bI
		c = bJ
		goto a
	}
	ds = bI
	dt = bJ
	goto l
R:
	dW = m.G1
	ci = C + cg
	cj = m.Env.PyBytes_FromStringAndSize(m, ci, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[399]))) = cj
	if cj == 0 {
		goto m
	}
	dX = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, ci+28, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[400]))) = ck
	if ck == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ai = 96
S:
	r = 0
	s = 1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+810660+ai)))
	d0 = m.Env.PyObject_Hash(m, dZ)
	a = m.M
	if d0 == -1 {
		b = r
		c = s
		goto a
	}
	cn = ai + 4
	if cn != 600 {
		ai = cn
		goto S
	}
	d1 = m.G1
	co = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[401]))) = co
	if co == 0 {
		b = r
		c = s
		goto a
	}
	d2 = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[402]))) = cp
	if cp == 0 {
		b = r
		c = s
		goto a
	}
	d3 = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[403]))) = cq
	if cq == 0 {
		b = r
		c = s
		goto a
	}
	d4 = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[404]))) = cr
	if cr == 0 {
		b = r
		c = s
		goto a
	}
	d5 = m.G1
	cs = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[405]))) = cs
	if cs == 0 {
		b = r
		c = s
		goto a
	}
	d6 = m.G1
	aj = d6 + 811280
	ak = -148
T:
	d7 = m.G1
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(d7+409280+ak+148))))
	ct = m.Env.PyLong_FromLong(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct == 0 {
		b = r
		c = s
		goto a
	}
	cu = ak + 2
	if cu != 0 {
		aj = aj + 4
		ak = cu
		goto T
	}
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 != 0 {
		goto d
	}
	ea = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	cv = 1
	E = m.Env.PyTuple_Pack(m, cv, d)
	a = m.M
	if E == 0 {
		goto U
	}
	cw = m.G1
	cx = Fn6827(m, 0, cw+697648, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[406]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		cA = cx
		goto V
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[406])))
	cA = ec
V:
	if cA != 0 {
		goto o
	}
U:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto o
	}
	b = 1
	c = cv
	goto a
O:
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dV+810660+P+96))) = R
	cg = ah + cc
	ch = ag + 1
	if ch != 124 {
		P = P + 4
		ag = ch
		ah = cg
		goto N
	}
	goto R
m:
	bG = 0
	bH = 1
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		b = bG
		c = bH
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp == 0 {
		ds = bG
		dt = bH
		goto l
	}
	b = bG
	c = bH
	goto a
d:
	dn = 1
	b = dn
	c = dn
	goto a
o:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto d
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[407])))
	if eg == 0 {
		goto X
	}
	al = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[392])))
	ei = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[408])))
	ej = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[409])))
	ek = m.Env.PyObject_SetAttr(m, eh, ei, ej)
	a = m.M
	if ek < 0 {
		goto d
	}
X:
	am = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if am == 0 {
		goto d
	}
	el = m.G1
	em = m.Env.PyDict_GetItemString(m, am, el+10497)
	a = m.M
	if em != 0 {
		goto Y
	}
	cB = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[392])))
	eo = m.Env.PyDict_SetItemString(m, am, cB+10497, en)
	a = m.M
	if eo < 0 {
		goto d
	}
Y:
	l = m.G1
	an = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[410]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[411]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[412]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[413]))) = l + 811240
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[414]))) = l + 811212
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[415]))) = l + 811200
	ep = Fn6828(m)
	a = m.M
	if ep < 0 {
		goto d
	}
	eq = Fn6829(m)
	a = m.M
	if eq < 0 {
		goto d
	}
	v = 1
	er = Fn6830(m)
	a = m.M
	if !(0 <= er) {
		b = v
		c = 1
		goto a
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[416])))
	cC = 0
	w = Fn6831(m, et, cC, cC)
	a = m.M
	if w == 0 {
		b = v
		c = 11
		goto a
	}
	ao = 0
	cD = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[393])))
	ev = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[416])))
	ew = m.Env.PyDict_SetItem(m, eu, ev, w)
	a = m.M
	if ao <= ew {
		goto Z
	}
	f = w
	g = ao
	h = 11
b:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto p
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		b = v
		c = h
		goto a
	}
	A = g
	B = h
e:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		b = v
		c = B
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		b = v
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = v
	c = B
	goto a
Z:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	cG = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[418])))
	t = Fn6831(m, ey, d+48, 1)
	a = m.M
	if t == 0 {
		b = 1
		c = 13
		goto a
	}
	cH = 13
	ez = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[417])))
	x = Fn6832(m, t, cI)
	a = m.M
	if x == 0 {
		f = t
		g = ao
		h = cH
		goto b
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[393])))
	eC = m.Env.PyDict_SetItem(m, eB, cI, x)
	a = m.M
	if !(0 <= eC) {
		f = t
		g = x
		h = cH
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	e = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eD
	lg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = lm
	eE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eF
	ln = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(d)+164)) = lt
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = eH
	lu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = lv
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = eI
	lw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = lz
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = fe
	y = Fn6833(m, d+48, 78)
	a = m.M
	if y == 0 {
		b = 1
		c = 15
		goto a
	}
	cN = 0
	cO = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[393])))
	fg = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[477])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, y)
	a = m.M
	if !(cN <= fh) {
		f = y
		g = cN
		h = 15
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ap = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[393])))
	fj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[419])))
	fk = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[402])))
	fl = m.Env.PyDict_SetItem(m, fi, fj, fk)
	a = m.M
	if !(0 <= fl) {
		b = 1
		c = 96
		goto a
	}
	aq = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[393])))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[420])))
	fo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[403])))
	fp = m.Env.PyDict_SetItem(m, fm, fn, fo)
	a = m.M
	if !(0 <= fp) {
		b = 1
		c = 97
		goto a
	}
	ar = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[393])))
	fr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[478])))
	fs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[404])))
	ft = m.Env.PyDict_SetItem(m, fq, fr, fs)
	a = m.M
	if !(0 <= ft) {
		b = 1
		c = 98
		goto a
	}
	as = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[393])))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[421])))
	fw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[405])))
	fx = m.Env.PyDict_SetItem(m, fu, fv, fw)
	a = m.M
	if !(0 <= fx) {
		b = 1
		c = 99
		goto a
	}
	at = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[393])))
	fz = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[479])))
	fA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[480])))
	fB = m.Env.PyDict_SetItem(m, fy, fz, fA)
	a = m.M
	if !(0 <= fB) {
		b = 1
		c = 100
		goto a
	}
	au = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[393])))
	fD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[422])))
	fE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[481])))
	fF = m.Env.PyDict_SetItem(m, fC, fD, fE)
	a = m.M
	if !(0 <= fF) {
		b = 1
		c = 101
		goto a
	}
	av = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[393])))
	fH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[482])))
	fI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[483])))
	fJ = m.Env.PyDict_SetItem(m, fG, fH, fI)
	a = m.M
	if !(0 <= fJ) {
		b = 1
		c = 102
		goto a
	}
	aw = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[393])))
	fL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[423])))
	fM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[484])))
	fN = m.Env.PyDict_SetItem(m, fK, fL, fM)
	a = m.M
	if !(0 <= fN) {
		b = 1
		c = 103
		goto a
	}
	ax = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[393])))
	fP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[485])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[486])))
	fR = m.Env.PyDict_SetItem(m, fO, fP, fQ)
	a = m.M
	if !(0 <= fR) {
		b = 1
		c = 104
		goto a
	}
	ay = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[393])))
	fT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[424])))
	fU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[487])))
	fV = m.Env.PyDict_SetItem(m, fS, fT, fU)
	a = m.M
	if !(0 <= fV) {
		b = 1
		c = 105
		goto a
	}
	az = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[393])))
	fX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[488])))
	fY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[489])))
	fZ = m.Env.PyDict_SetItem(m, fW, fX, fY)
	a = m.M
	if !(0 <= fZ) {
		b = 1
		c = 106
		goto a
	}
	aA = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[393])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[425])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[490])))
	f3 = m.Env.PyDict_SetItem(m, f0, f1, f2)
	a = m.M
	if !(0 <= f3) {
		b = 1
		c = 107
		goto a
	}
	aB = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[393])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[491])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[492])))
	f7 = m.Env.PyDict_SetItem(m, f4, f5, f6)
	a = m.M
	if !(0 <= f7) {
		b = 1
		c = 108
		goto a
	}
	aC = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[393])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[426])))
	ga = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[493])))
	gb = m.Env.PyDict_SetItem(m, f8, f9, ga)
	a = m.M
	if !(0 <= gb) {
		b = 1
		c = 109
		goto a
	}
	aD = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[393])))
	gd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[494])))
	ge = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[495])))
	gf = m.Env.PyDict_SetItem(m, gc, gd, ge)
	a = m.M
	if !(0 <= gf) {
		b = 1
		c = 110
		goto a
	}
	aE = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[393])))
	gh = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[427])))
	gi = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[496])))
	gj = m.Env.PyDict_SetItem(m, gg, gh, gi)
	a = m.M
	if !(0 <= gj) {
		b = 1
		c = 111
		goto a
	}
	aF = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[393])))
	gl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[428])))
	gm = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[497])))
	gn = m.Env.PyDict_SetItem(m, gk, gl, gm)
	a = m.M
	if !(0 <= gn) {
		b = 1
		c = 112
		goto a
	}
	aG = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[393])))
	gq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[429])))
	gr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[498])))
	gs = m.Env.PyDict_SetItem(m, gp, gq, gr)
	a = m.M
	if !(0 <= gs) {
		b = 1
		c = 113
		goto a
	}
	aH = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[393])))
	gu = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[499])))
	gv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[500])))
	gw = m.Env.PyDict_SetItem(m, gt, gu, gv)
	a = m.M
	if !(0 <= gw) {
		b = 1
		c = 114
		goto a
	}
	aI = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[393])))
	gy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[430])))
	gz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[501])))
	gA = m.Env.PyDict_SetItem(m, gx, gy, gz)
	a = m.M
	if !(0 <= gA) {
		b = 1
		c = 115
		goto a
	}
	aJ = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[393])))
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[502])))
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[503])))
	gE = m.Env.PyDict_SetItem(m, gB, gC, gD)
	a = m.M
	if !(0 <= gE) {
		b = 1
		c = 116
		goto a
	}
	aK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[393])))
	gG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[431])))
	gH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[504])))
	gI = m.Env.PyDict_SetItem(m, gF, gG, gH)
	a = m.M
	if !(0 <= gI) {
		b = 1
		c = 117
		goto a
	}
	aL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[393])))
	gK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[505])))
	gL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[506])))
	gM = m.Env.PyDict_SetItem(m, gJ, gK, gL)
	a = m.M
	if !(0 <= gM) {
		b = 1
		c = 118
		goto a
	}
	aM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[393])))
	gO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[432])))
	gP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[507])))
	gQ = m.Env.PyDict_SetItem(m, gN, gO, gP)
	a = m.M
	if !(0 <= gQ) {
		b = 1
		c = 119
		goto a
	}
	aN = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[393])))
	gS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[508])))
	gT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[509])))
	gU = m.Env.PyDict_SetItem(m, gR, gS, gT)
	a = m.M
	if !(0 <= gU) {
		b = 1
		c = 120
		goto a
	}
	aO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[393])))
	gW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[433])))
	gX = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[510])))
	gY = m.Env.PyDict_SetItem(m, gV, gW, gX)
	a = m.M
	if !(0 <= gY) {
		b = 1
		c = 121
		goto a
	}
	aP = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[393])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[511])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[512])))
	g2 = m.Env.PyDict_SetItem(m, gZ, g0, g1)
	a = m.M
	if !(0 <= g2) {
		b = 1
		c = 122
		goto a
	}
	aQ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[393])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[434])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[513])))
	g6 = m.Env.PyDict_SetItem(m, g3, g4, g5)
	a = m.M
	if !(0 <= g6) {
		b = 1
		c = 123
		goto a
	}
	aR = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[393])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[514])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[515])))
	ha = m.Env.PyDict_SetItem(m, g7, g8, g9)
	a = m.M
	if !(0 <= ha) {
		b = 1
		c = 124
		goto a
	}
	aS = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[393])))
	hc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[435])))
	hd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[516])))
	he = m.Env.PyDict_SetItem(m, hb, hc, hd)
	a = m.M
	if !(0 <= he) {
		b = 1
		c = 125
		goto a
	}
	aT = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[393])))
	hg = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[517])))
	hh = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[518])))
	hi = m.Env.PyDict_SetItem(m, hf, hg, hh)
	a = m.M
	if !(0 <= hi) {
		b = 1
		c = 126
		goto a
	}
	aU = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[393])))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[436])))
	hl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[519])))
	hm = m.Env.PyDict_SetItem(m, hj, hk, hl)
	a = m.M
	if !(0 <= hm) {
		b = 1
		c = 127
		goto a
	}
	aV = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[393])))
	ho = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[437])))
	hp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[520])))
	hq = m.Env.PyDict_SetItem(m, hn, ho, hp)
	a = m.M
	if !(0 <= hq) {
		b = 1
		c = 128
		goto a
	}
	aW = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[393])))
	hs = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[438])))
	ht = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[521])))
	hu = m.Env.PyDict_SetItem(m, hr, hs, ht)
	a = m.M
	if !(0 <= hu) {
		b = 1
		c = 129
		goto a
	}
	aX = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[393])))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[522])))
	hx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[523])))
	hy = m.Env.PyDict_SetItem(m, hv, hw, hx)
	a = m.M
	if !(0 <= hy) {
		b = 1
		c = 130
		goto a
	}
	aY = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[393])))
	hA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[439])))
	hB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[524])))
	hC = m.Env.PyDict_SetItem(m, hz, hA, hB)
	a = m.M
	if !(0 <= hC) {
		b = 1
		c = 131
		goto a
	}
	aZ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[393])))
	hE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[525])))
	hF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[526])))
	hG = m.Env.PyDict_SetItem(m, hD, hE, hF)
	a = m.M
	if !(0 <= hG) {
		b = 1
		c = 132
		goto a
	}
	a0 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[393])))
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[440])))
	hJ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[527])))
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if !(0 <= hK) {
		b = 1
		c = 133
		goto a
	}
	a1 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[393])))
	hM = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[441])))
	hN = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[528])))
	hO = m.Env.PyDict_SetItem(m, hL, hM, hN)
	a = m.M
	if !(0 <= hO) {
		b = 1
		c = 134
		goto a
	}
	a2 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[393])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[529])))
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[530])))
	hS = m.Env.PyDict_SetItem(m, hP, hQ, hR)
	a = m.M
	if !(0 <= hS) {
		b = 1
		c = 135
		goto a
	}
	a3 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[393])))
	hU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[442])))
	hV = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[531])))
	hW = m.Env.PyDict_SetItem(m, hT, hU, hV)
	a = m.M
	if !(0 <= hW) {
		b = 1
		c = 136
		goto a
	}
	a4 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[393])))
	hY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[532])))
	hZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[533])))
	h0 = m.Env.PyDict_SetItem(m, hX, hY, hZ)
	a = m.M
	if !(0 <= h0) {
		b = 1
		c = 137
		goto a
	}
	a5 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[393])))
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[443])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[534])))
	h4 = m.Env.PyDict_SetItem(m, h1, h2, h3)
	a = m.M
	if !(0 <= h4) {
		b = 1
		c = 138
		goto a
	}
	a6 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[393])))
	h6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[535])))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[536])))
	h8 = m.Env.PyDict_SetItem(m, h5, h6, h7)
	a = m.M
	if !(0 <= h8) {
		b = 1
		c = 139
		goto a
	}
	a7 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[393])))
	ia = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[444])))
	ib = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[537])))
	ic = m.Env.PyDict_SetItem(m, h9, ia, ib)
	a = m.M
	if !(0 <= ic) {
		b = 1
		c = 140
		goto a
	}
	a8 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[393])))
	ie = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[538])))
	ig = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[539])))
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if !(0 <= ih) {
		b = 1
		c = 141
		goto a
	}
	a9 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[393])))
	ij = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[445])))
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[540])))
	il = m.Env.PyDict_SetItem(m, ii, ij, ik)
	a = m.M
	if !(0 <= il) {
		b = 1
		c = 142
		goto a
	}
	ba = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[393])))
	in = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[446])))
	io = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[541])))
	ip = m.Env.PyDict_SetItem(m, im, in, io)
	a = m.M
	if !(0 <= ip) {
		b = 1
		c = 143
		goto a
	}
	bb = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[393])))
	ir = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[447])))
	is = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[542])))
	it = m.Env.PyDict_SetItem(m, iq, ir, is)
	a = m.M
	if !(0 <= it) {
		b = 1
		c = 144
		goto a
	}
	bc = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[393])))
	iv = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[448])))
	iw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[543])))
	ix = m.Env.PyDict_SetItem(m, iu, iv, iw)
	a = m.M
	if !(0 <= ix) {
		b = 1
		c = 145
		goto a
	}
	bd = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[393])))
	iz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[449])))
	iA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[544])))
	iB = m.Env.PyDict_SetItem(m, iy, iz, iA)
	a = m.M
	if !(0 <= iB) {
		b = 1
		c = 146
		goto a
	}
	be = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[393])))
	iD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[450])))
	iE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[545])))
	iF = m.Env.PyDict_SetItem(m, iC, iD, iE)
	a = m.M
	if !(0 <= iF) {
		b = 1
		c = 147
		goto a
	}
	bf = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[393])))
	iH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[451])))
	iI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[546])))
	iJ = m.Env.PyDict_SetItem(m, iG, iH, iI)
	a = m.M
	if !(0 <= iJ) {
		b = 1
		c = 148
		goto a
	}
	bg = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[393])))
	iL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[452])))
	iM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[547])))
	iN = m.Env.PyDict_SetItem(m, iK, iL, iM)
	a = m.M
	if !(0 <= iN) {
		b = 1
		c = 149
		goto a
	}
	bh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[393])))
	iP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[453])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[548])))
	iR = m.Env.PyDict_SetItem(m, iO, iP, iQ)
	a = m.M
	if !(0 <= iR) {
		b = 1
		c = 150
		goto a
	}
	bi = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[393])))
	iT = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[454])))
	iU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[549])))
	iV = m.Env.PyDict_SetItem(m, iS, iT, iU)
	a = m.M
	if !(0 <= iV) {
		b = 1
		c = 151
		goto a
	}
	bj = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[393])))
	iX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[455])))
	iY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[550])))
	iZ = m.Env.PyDict_SetItem(m, iW, iX, iY)
	a = m.M
	if !(0 <= iZ) {
		b = 1
		c = 152
		goto a
	}
	bk = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[393])))
	i1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[456])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[551])))
	i3 = m.Env.PyDict_SetItem(m, i0, i1, i2)
	a = m.M
	if !(0 <= i3) {
		b = 1
		c = 153
		goto a
	}
	bl = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[393])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[457])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[552])))
	i7 = m.Env.PyDict_SetItem(m, i4, i5, i6)
	a = m.M
	if !(0 <= i7) {
		b = 1
		c = 154
		goto a
	}
	bm = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[393])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[458])))
	ja = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[553])))
	jb = m.Env.PyDict_SetItem(m, i8, i9, ja)
	a = m.M
	if !(0 <= jb) {
		b = 1
		c = 155
		goto a
	}
	bn = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[393])))
	jd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[459])))
	je = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[554])))
	jf = m.Env.PyDict_SetItem(m, jc, jd, je)
	a = m.M
	if !(0 <= jf) {
		b = 1
		c = 156
		goto a
	}
	bo = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[393])))
	jh = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[460])))
	ji = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[555])))
	jj = m.Env.PyDict_SetItem(m, jg, jh, ji)
	a = m.M
	if !(0 <= jj) {
		b = 1
		c = 157
		goto a
	}
	bp = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[393])))
	jl = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[461])))
	jm = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[556])))
	jn = m.Env.PyDict_SetItem(m, jk, jl, jm)
	a = m.M
	if !(0 <= jn) {
		b = 1
		c = 158
		goto a
	}
	bq = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[393])))
	jp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[462])))
	jq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[557])))
	jr = m.Env.PyDict_SetItem(m, jo, jp, jq)
	a = m.M
	if !(0 <= jr) {
		b = 1
		c = 166
		goto a
	}
	br = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[393])))
	jt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[463])))
	ju = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[558])))
	jv = m.Env.PyDict_SetItem(m, js, jt, ju)
	a = m.M
	if !(0 <= jv) {
		b = 1
		c = 167
		goto a
	}
	bs = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[393])))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[464])))
	jy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[559])))
	jz = m.Env.PyDict_SetItem(m, jw, jx, jy)
	a = m.M
	if !(0 <= jz) {
		b = 1
		c = 168
		goto a
	}
	bt = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[393])))
	jB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[465])))
	jC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[560])))
	jD = m.Env.PyDict_SetItem(m, jA, jB, jC)
	a = m.M
	if !(0 <= jD) {
		b = 1
		c = 169
		goto a
	}
	bu = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[393])))
	jF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[466])))
	jG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[561])))
	jH = m.Env.PyDict_SetItem(m, jE, jF, jG)
	a = m.M
	if !(0 <= jH) {
		b = 1
		c = 170
		goto a
	}
	bv = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[393])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[467])))
	jK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[562])))
	jL = m.Env.PyDict_SetItem(m, jI, jJ, jK)
	a = m.M
	if !(0 <= jL) {
		b = 1
		c = 171
		goto a
	}
	bw = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[393])))
	jN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[468])))
	jO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[563])))
	jP = m.Env.PyDict_SetItem(m, jM, jN, jO)
	a = m.M
	if !(0 <= jP) {
		b = 1
		c = 172
		goto a
	}
	bx = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[393])))
	jR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[469])))
	jS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[564])))
	jT = m.Env.PyDict_SetItem(m, jQ, jR, jS)
	a = m.M
	if !(0 <= jT) {
		b = 1
		c = 173
		goto a
	}
	by = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[393])))
	jV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[470])))
	jW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[565])))
	jX = m.Env.PyDict_SetItem(m, jU, jV, jW)
	a = m.M
	if !(0 <= jX) {
		b = 1
		c = 174
		goto a
	}
	bz = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[393])))
	jZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[471])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[566])))
	j1 = m.Env.PyDict_SetItem(m, jY, jZ, j0)
	a = m.M
	if !(0 <= j1) {
		b = 1
		c = 175
		goto a
	}
	bA = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[393])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[472])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[567])))
	j5 = m.Env.PyDict_SetItem(m, j2, j3, j4)
	a = m.M
	if !(0 <= j5) {
		b = 1
		c = 176
		goto a
	}
	bB = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[393])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[473])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[568])))
	j9 = m.Env.PyDict_SetItem(m, j6, j7, j8)
	a = m.M
	if !(0 <= j9) {
		b = 1
		c = 177
		goto a
	}
	bC = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[393])))
	kb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[474])))
	kc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[569])))
	kd = m.Env.PyDict_SetItem(m, ka, kb, kc)
	a = m.M
	if !(0 <= kd) {
		b = 1
		c = 178
		goto a
	}
	bD = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[393])))
	kf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[475])))
	kg = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[570])))
	kh = m.Env.PyDict_SetItem(m, ke, kf, kg)
	a = m.M
	if !(0 <= kh) {
		b = 1
		c = 179
		goto a
	}
	bE = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[393])))
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[476])))
	kk = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[571])))
	kl = m.Env.PyDict_SetItem(m, ki, kj, kk)
	a = m.M
	if !(0 <= kl) {
		b = 1
		c = 180
		goto a
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		b = 1
		c = 183
		goto a
	}
	cR = 0
	S = 183
	cS = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[572])))
	kn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[526])))
	ko = m.Env.PyDict_SetItem(m, i, km, kn)
	a = m.M
	if ko < cR {
		f = i
		g = cR
		h = S
		goto b
	}
	cT = 0
	cU = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[573])))
	kq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[527])))
	kr = m.Env.PyDict_SetItem(m, i, kp, kq)
	a = m.M
	if kr < cT {
		f = i
		g = cT
		h = S
		goto b
	}
	cV = 0
	cW = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[574])))
	kt = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[530])))
	ku = m.Env.PyDict_SetItem(m, i, ks, kt)
	a = m.M
	if ku < cV {
		f = i
		g = cV
		h = S
		goto b
	}
	cX = 0
	cY = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[575])))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[536])))
	kx = m.Env.PyDict_SetItem(m, i, kv, kw)
	a = m.M
	if kx < cX {
		f = i
		g = cX
		h = S
		goto b
	}
	cZ = 0
	c0 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[393])))
	kz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[576])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, i)
	a = m.M
	if !(cZ <= kA) {
		f = i
		g = cZ
		h = 182
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		b = 1
		c = 190
		goto a
	}
	c3 = 0
	bF = 190
	c4 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[577])))
	kC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[578])))
	kD = m.Env.PyDict_SetItem(m, k, kB, kC)
	a = m.M
	if kD < c3 {
		f = k
		g = c3
		h = bF
		goto b
	}
	c5 = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[579])))
	kF = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[580])))
	kG = m.Env.PyDict_SetItem(m, k, kE, kF)
	a = m.M
	if !(0 <= kG) {
		f = k
		g = 0
		h = bF
		goto b
	}
	F = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[581])))
	kI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[582])))
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[393])))
	kK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[583])))
	o = Fn6834(m, F+697616, kH, kI, kJ, kK)
	a = m.M
	if o == 0 {
		f = k
		g = 0
		h = bF
		goto b
	}
	kL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	if G == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	c6 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[393])))
	kN = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[581])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, o)
	a = m.M
	if !(0 <= kO) {
		A = o
		B = 190
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 210
		goto a
	}
	c9 = 210
	da = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[579])))
	kQ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[584])))
	kR = m.Env.PyDict_SetItem(m, n, kP, kQ)
	a = m.M
	if kR < 0 {
		A = n
		B = c9
		goto e
	}
	H = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[585])))
	kT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[582])))
	kU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[393])))
	kV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[586])))
	p = Fn6834(m, H+697632, kS, kT, kU, kV)
	a = m.M
	if p == 0 {
		A = n
		B = c9
		goto e
	}
	kW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = n
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	if I == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	db = 0
	dc = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[393])))
	kY = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[585])))
	kZ = m.Env.PyDict_SetItem(m, kX, kY, p)
	a = m.M
	if !(db <= kZ) {
		f = p
		g = db
		h = 210
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto d
	}
	df = 0
	dg = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[393])))
	k1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[587])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, z)
	a = m.M
	if !(df <= k2) {
		f = z
		g = df
		h = 1
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
B:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto c
	}
	lb = m.G1
	lc = m.G3
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	m.Env.PyErr_SetString(m, ld, lb+10492)
	a = m.M
	goto c
D:
	dy = 0
	goto E
}
func Fn9756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f8, b, an, f9, aP, aQ, bp, aR, bq, aS, br, aT, bs, aU, bt, aV int32
	var bu, ga, gb, bv, gc, bw, gd, bx, N, by, ge, bz, gf, bA, O, gg int32
	var aW, gh, aX, gi, aY, gj, aZ, ao, bB, bC, ap, bD, a0, a1, a2, bE int32
	var a3, bF, a4, bG, a5, bH, gk, bI, gl, bJ, a6, gm, bK, gn, bL, ac int32
	var gp, bM, bN, gq, gr, gs, s, i, d, bO, h, c, aq, gt, bP, gu int32
	var bQ, gv, gw, bR, bS, gx, bT, gy, bU, gz, gA, bV, bW, gB, bX, gC int32
	var bY, gD, gE, bZ, a7, gF, b0, gG, b1, gH, gI, t, gJ, b2, gK, b3 int32
	var gL, gM, b4, b5, b6, b7, gN, b8, gO, b9, gP, gQ, u, gR, ca, gS int32
	var cb, gT, gU, cc, cd, ce, cf, gV, cg, gW, ch, gX, gY, v, gZ, ci int32
	var g0, cj, g1, g2, ck, cl, cm, cn, co, g3, a8, g4, ad, cp, cq, g5 int32
	var g6, g7, cr, l, g8, cs, g9, ct, ha, hb, P, hc, hd, a9, ba, cu int32
	var cv, cw, cx, Q, cy, cz, ae, E, cA, cB, cC, cD, cE, cF, he, cG int32
	var hf, cH, hg, hh, cI, cJ, cK, cL, hi, cM, hj, cN, hk, hl, hm, hn int32
	var cO, cP, cQ, cR, cS, ho, cT, hp, hq, cU, cV, cW, cX, cY, hr, cZ int32
	var hs, ht, c0, c1, hu, c2, hv, c3, hw, hx, hy, hz, c4, c5, hA, c6 int32
	var hB, c7, hC, hD, c8, bb, hE, c9, hF, da, hG, hH, w, hI, db, hJ int32
	var dc, hK, hL, dd, de, df, dg, bc, hM, hN, hO, hP, dh, hQ, di, hR int32
	var hS, x, hT, dj, hU, dk, hV, hW, dl, dm, dn, do, dp, hX, hY, y int32
	var hZ, h0, bd, be, dq, dr, ds, dt, af, bf, du, dv, h1, h2, F, dw int32
	var dx, h3, dy, h4, dz, h5, h6, dA, dB, dC, dD, h7, dE, h8, dF, h9 int32
	var ia, ib, ic, dG, dH, id, dI, ie, dJ, ig, ih, ii, ij, dK, dL, R int32
	var dM, bg, ik, il, n, dN, dO, dP, im, in, io, ip, dQ, dR, dS, dT int32
	var dU, bh, iq, ir, G, dV, dW, dX, is, dY, it, dZ, iu, iv, d0, d1 int32
	var d2, iw, d3, ix, d4, iy, iz, z, d5, iA, d6, iB, d7, iC, iD, d8 int32
	var d9, ea, iE, eb, iF, ec, iG, iH, A, ed, iI, ee, iJ, ef, iK, iL int32
	var eg, eh, ei, iM, ej, iN, ek, iO, iP, B, el, iQ, em, iR, en, iS int32
	var iT, eo, ep, eq, iU, er, iV, es, iW, iX, C, et, iY, eu, iZ, ev int32
	var i0, i1, ew, ex, ey, i2, ez, i3, eA, i4, i5, i6, i7, eB, eC, j int32
	var k, i8, i9, ja, ar, eD, eE, eF, jb, jc, jd, je, jf, jg, jh, bi int32
	var ji, jj, jk, eG, jl, eH, jm, jn, jo, jp, eI, eJ, jq, jr, js, jt int32
	var eK, eL, eM, eN, ju, eO, jv, eP, jw, jx, D, eQ, eR, jy, jz, S int32
	var eS, o, eT, eU, eV, eW, jA, jB, jC, jD, eX, eY, eZ, e0, jE, as int32
	var jF, e1, jG, jH, H, jI, jJ, T, e2, e3, jK, jL, at, e4, e5, jM int32
	var e6, jN, jO, I, jP, jQ, U, e7, e8, jR, jS, au, e9, fa, fb, fc int32
	var q, fd, bj, jT, jU, ag, fe, ff, fg, jV, fh, jW, fi, jX, jY, r int32
	var jZ, bk, j0, fj, j1, j2, j3, j4, V, fk, fl, j5, j6, ah, fm, fn int32
	var av, bl, fo, fp, W, fq, fr, fs, bm, bn, ft, fu, fv, aw, X, fw int32
	var fx, p, fy, J, K, L, fz, ai, aj, Y, ak, al, fA, fB, ax, ay int32
	var az, aA, fC, fD, e, f, g, fE, Z, aa, ab, fF, fG, fH, fI, aB int32
	var fJ, fK, aC, fL, fM, aD, fN, fO, aE, fP, fQ, aF, fR, fS, aG, fT int32
	var fU, aH, aI, j7, j8, j9, aJ, fV, fW, aK, fX, fY, aL, fZ, f0, aM int32
	var f1, f2, aN, f3, f4, aO, f5, f6, f7, am int32
	var bo, ka, kb, kc int64
	_, _, _ = gp, gs, j9
	f8 = m.G0
	b = f8 - 144
	m.G0 = b
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	an = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f9
	ka = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kc
	if l3 == 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto m
	}
	if aP == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 18628
	gp = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aB
	}
	bM = ac + 4318
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 4 {
		goto aD
	}
	bN = 6
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	gq = m.G13
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, ac+88888, b)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	f7 = m.G1
	Fn9467(m, f7+67357, 978, f7+2593)
	a = m.M
	am = 0
i:
	m.G0 = b + 144
	return am
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ == 0 {
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fV {
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fW
	if fW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 18628
	j7 = m.G13
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, aI+88888, b+32)
	a = m.M
	goto m
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	gt = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[592])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gu)+76))
	if bQ == aq {
		goto aF
	}
	gv = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, h)
	a = m.M
	bR = gv
aG:
	bS = 0
	if bS <= bR {
		goto aH
	}
	p = 980
c:
	fy = 0
	e = fy
	f = fy
	g = p
a:
	fE = m.G1
	Fn9467(m, fE+67357, g, fE+2593)
	a = m.M
	Z = e
	aa = f
	ab = bS
K:
	if Z == 0 {
		goto s
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fF {
		goto s
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fG
	if fG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fH {
		goto t
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fI
	if fI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto u
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fJ {
		goto u
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fK
	if fK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto v
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fL {
		goto v
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fM
	if fM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto w
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fN {
		goto w
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fO
	if fO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto x
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		goto x
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fR {
		goto y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fS
	if fS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		am = ab
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fT {
		am = ab
		goto i
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	if fU != 0 {
		am = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	am = ab
	goto i
D:
	aZ = 0
	switch l2 + -4 {
	case 0:
		a0 = aZ
		a1 = aZ
		goto L
	case 1:
		bC = aZ
		goto M
	case 2:
		goto aI
	default:
		goto aA
	}
E:
	ga = m.G1
	gb = Fn9620(m, l3, l1+l2<<2, b+64, b+96, l2, aP, ga+68419)
	a = m.M
	if gb < 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bv != 0 {
		N = bv
		goto aJ
	}
	gc = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < bw {
		goto aK
	}
	gd = m.G5
	*(*int32)(unsafe.Add(a, uint32(gd))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	N = bx
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		O = by
		goto aL
	}
	ge = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bz {
		goto aM
	}
	gf = m.G12
	*(*int32)(unsafe.Add(a, uint32(gf))) = bz + 1
aM:
	bA = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	O = bA
aL:
	if 3 < uint32(l2) {
		s = O
		i = N
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gg != 0 {
		goto aN
	}
	aH = l2
	goto j
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bu {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bu + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	goto E
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bt + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	goto F
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	goto G
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < br {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = br + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	goto H
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	goto I
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	goto J
aN:
	aW = l2 + 1
	if aW == 4 {
		s = O
		i = N
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b+96+aW<<2)))
	if gh == 0 {
		aH = aW
		goto j
	}
	aX = l2 + 2
	if aX == 4 {
		s = O
		i = N
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+96+aX<<2)))
	if gi == 0 {
		aH = aX
		goto j
	}
	aY = l2 + 3
	if aY == 4 {
		s = O
		i = N
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+96+aY<<2)))
	if gj == 0 {
		aH = aY
		goto j
	}
	s = O
	i = N
	goto d
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	if a1 != 0 {
		a6 = a1
		goto aY
	}
	gk = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < bI {
		goto aZ
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = bI + 1
aZ:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	a6 = bJ
aY:
	if a0 != 0 {
		s = a0
		i = a6
		goto d
	}
	gm = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < bK {
		goto a0
	}
	gn = m.G12
	*(*int32)(unsafe.Add(a, uint32(gn))) = bK + 1
a0:
	bL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	s = bL
	i = a6
	goto d
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	a0 = bC
	a1 = ap
	goto L
aI:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	bC = ao
	goto M
aB:
	bM = ac + 5029
	goto aC
aD:
	bN = 4
	goto aE
aF:
	gw = m.Env.PyObject_SetAttr(m, c, bP, h)
	a = m.M
	bR = gw
	goto aG
N:
	fC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fC {
		e = ax
		f = ay
		g = az
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fD
	if fD != 0 {
		e = ax
		f = ay
		g = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = ax
	f = ay
	g = az
	goto a
k:
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	if al == 0 {
		e = ai
		f = aj
		g = ak
		goto a
	}
	ax = ai
	ay = aj
	az = ak
	aA = al
	goto N
e:
	fz = 0
	ai = fz
	aj = fz
	Y = J
	ak = K
	al = L
	goto k
aH:
	gx = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[593])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(gy)+76))
	if bU == 0 {
		goto a3
	}
	gz = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, i)
	a = m.M
	bV = gz
a4:
	bW = 0
	if bW <= bV {
		goto a5
	}
	e = bW
	f = 0
	g = 981
	goto a
a3:
	gA = m.Env.PyObject_SetAttr(m, c, bT, i)
	a = m.M
	bV = gA
	goto a4
a5:
	gB = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[594])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gC)+76))
	if bY == 0 {
		goto a6
	}
	gD = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, c, bX, s)
	a = m.M
	bZ = gD
a7:
	a7 = 0
	if a7 <= bZ {
		goto a8
	}
	e = a7
	f = 0
	g = 982
	goto a
a6:
	gE = m.Env.PyObject_SetAttr(m, c, bX, s)
	a = m.M
	bZ = gE
	goto a7
a8:
	gF = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[595])))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if b1 == 0 {
		goto a9
	}
	gH = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	t = gH
ba:
	if t != 0 {
		goto bb
	}
	e = a7
	f = 0
	g = 984
	goto a
a9:
	gI = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	t = gI
	goto ba
bb:
	gJ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[596])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(gK)+76))
	if b3 == 0 {
		goto bc
	}
	gL = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, t)
	a = m.M
	b4 = gL
bd:
	b5 = 0
	if b5 <= b4 {
		goto be
	}
	J = t
	K = 984
	L = b5
	goto e
bc:
	gM = m.Env.PyObject_SetAttr(m, c, b2, t)
	a = m.M
	b4 = gM
	goto bd
be:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	gN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[597])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if b9 == 0 {
		goto bf
	}
	gP = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	u = gP
bg:
	if u != 0 {
		goto bh
	}
	p = 985
	goto c
bf:
	gQ = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	u = gQ
	goto bg
bh:
	gR = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[598])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cb == 0 {
		goto bi
	}
	gT = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, u)
	a = m.M
	cc = gT
bj:
	cd = 0
	if cd <= cc {
		goto bk
	}
	J = u
	K = 985
	L = cd
	goto e
bi:
	gU = m.Env.PyObject_SetAttr(m, c, ca, u)
	a = m.M
	cc = gU
	goto bj
bk:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	gV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[599])))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if ch == 0 {
		goto bl
	}
	gX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	v = gX
bm:
	if v != 0 {
		goto bn
	}
	p = 986
	goto c
bl:
	gY = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	v = gY
	goto bm
bn:
	gZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[600])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if cj == 0 {
		goto bo
	}
	g1 = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, c, ci, v)
	a = m.M
	ck = g1
bp:
	cl = 0
	if cl <= ck {
		goto bq
	}
	J = v
	K = 986
	L = cl
	goto e
bo:
	g2 = m.Env.PyObject_SetAttr(m, c, ci, v)
	a = m.M
	ck = g2
	goto bp
bq:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	co = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[601])))
	a8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[602])))
	g4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, g3, a8, g4)
	a = m.M
	if ad == 0 {
		goto br
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		l = ad
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp + 1
	l = ad
S:
	g8 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[596])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if ct == 0 {
		goto bs
	}
	ha = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	P = ha
bt:
	if P != 0 {
		goto bu
	}
	aw = 988
	X = l
z:
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto T
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	e = 0
	f = 0
	g = aw
	goto a
A:
	p = 988
	goto c
br:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bv
	}
	g5 = m.G15
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, cq, g6)
	a = m.M
	if g7 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cr = Fn9486(m, a8)
	a = m.M
	if cr == 0 {
		goto A
	}
	l = cr
	goto S
bs:
	hb = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	P = hb
	goto bt
bu:
	hc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hd = m.G28
	if hc == hd {
		goto bw
	}
	Q = 0
	cy = b + 68
	cz = -2147483647
	ae = l
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	E = Fn9476(m, ae, cy, cz)
	a = m.M
	if Q == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	if E == 0 {
		goto A
	}
	he = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[603])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(hf)+76))
	if cH == 0 {
		goto by
	}
	hg = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, cG, E)
	a = m.M
	cI = hg
bz:
	cJ = 0
	if cJ <= cI {
		goto bA
	}
	J = E
	K = 988
	L = cJ
	goto e
bw:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu + 1
bB:
	cv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cv {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cv + 1
bC:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	Q = ba
	cy = b + 64
	cz = 2
	ae = a9
	goto bx
by:
	hh = m.Env.PyObject_SetAttr(m, c, cG, E)
	a = m.M
	cI = hh
	goto bz
bA:
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	hi = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[604])))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hj)+76))
	if cN == 0 {
		goto bD
	}
	hk = m.G12
	hl = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c, cM, hk)
	a = m.M
	cO = hl
bE:
	cP = 0
	if cP <= cO {
		goto bF
	}
	e = cP
	f = 0
	g = 990
	goto a
bD:
	hm = m.G12
	hn = m.Env.PyObject_SetAttr(m, c, cM, hm)
	a = m.M
	cO = hn
	goto bE
bF:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[605])))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[606])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if cT == 0 {
		goto bG
	}
	hp = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, cR)
	a = m.M
	cU = hp
bH:
	cV = 0
	if cV <= cU {
		goto bI
	}
	e = cV
	f = 0
	g = 991
	goto a
bG:
	hq = m.Env.PyObject_SetAttr(m, c, cS, cR)
	a = m.M
	cU = hq
	goto bH
bI:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[607])))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[608])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if cZ == 0 {
		goto bJ
	}
	hs = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, c, cY, cX)
	a = m.M
	c0 = hs
bK:
	c1 = 0
	if c1 <= c0 {
		goto bL
	}
	e = c1
	f = 0
	g = 992
	goto a
bJ:
	ht = m.Env.PyObject_SetAttr(m, c, cY, cX)
	a = m.M
	c0 = ht
	goto bK
bL:
	hu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[609])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if c3 == 0 {
		goto bM
	}
	hw = m.G5
	hx = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, hw)
	a = m.M
	c4 = hx
bN:
	c5 = 0
	if c5 <= c4 {
		goto bO
	}
	e = c5
	f = 0
	g = 994
	goto a
bM:
	hy = m.G5
	hz = m.Env.PyObject_SetAttr(m, c, c2, hy)
	a = m.M
	c4 = hz
	goto bN
bO:
	hA = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[610])))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hB)+76))
	if c7 == 0 {
		goto bP
	}
	hC = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c, c6, bO)
	a = m.M
	c8 = hC
bQ:
	bb = 0
	if bb <= c8 {
		goto bR
	}
	e = bb
	f = 0
	g = 996
	goto a
bP:
	hD = m.Env.PyObject_SetAttr(m, c, c6, bO)
	a = m.M
	c8 = hD
	goto bQ
bR:
	hE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[611])))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if da == 0 {
		goto bS
	}
	hG = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c9)
	a = m.M
	w = hG
bT:
	if w != 0 {
		goto bU
	}
	e = bb
	f = 0
	g = 997
	goto a
bS:
	hH = m.Env.PyObject_GetAttr(m, d, c9)
	a = m.M
	w = hH
	goto bT
bU:
	hI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[612])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+76))
	if dc == 0 {
		goto bV
	}
	hK = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, w)
	a = m.M
	dd = hK
bW:
	de = 0
	if de <= dd {
		goto bX
	}
	J = w
	K = 997
	L = de
	goto e
bV:
	hL = m.Env.PyObject_SetAttr(m, c, db, w)
	a = m.M
	dd = hL
	goto bW
bX:
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto Y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	bc = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[613])))
	hO = m.Env.PyObject_HasAttrWithError(m, d, hN)
	a = m.M
	switch hO + 1 {
	case 0:
		e = bc
		f = bc
		g = 999
		goto a
	case 1:
		goto bY
	default:
	}
	hP = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[613])))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if di == 0 {
		goto bZ
	}
	hR = m.T0[di].(func(*base.Module, int32, int32) int32)(m, d, dh)
	a = m.M
	x = hR
b0:
	if x != 0 {
		goto b1
	}
	e = bc
	f = 0
	g = 1000
	goto a
l:
	id = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[614])))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ie)+76))
	if dJ == 0 {
		goto b2
	}
	ig = m.G12
	ih = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, c, dI, ig)
	a = m.M
	dK = ih
b3:
	dL = 0
	if dL <= dK {
		goto b4
	}
	e = dL
	f = 0
	g = 1005
	goto a
bY:
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[615])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h8)+76))
	if dF == 0 {
		goto b5
	}
	h9 = m.G5
	ia = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, h9)
	a = m.M
	dG = ia
b6:
	dH = 0
	if dH <= dG {
		goto l
	}
	e = dH
	f = 0
	g = 1003
	goto a
bZ:
	hS = m.Env.PyObject_GetAttr(m, d, dh)
	a = m.M
	x = hS
	goto b0
b1:
	hT = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[615])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if dk == 0 {
		goto b7
	}
	hV = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, x)
	a = m.M
	dl = hV
b8:
	dm = 0
	if dm <= dl {
		goto b9
	}
	J = x
	K = 1000
	L = dm
	goto e
b7:
	hW = m.Env.PyObject_SetAttr(m, c, dj, x)
	a = m.M
	dl = hW
	goto b8
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto Z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	dp = 1001
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[616])))
	y = Fn9465(m, hY)
	a = m.M
	if y == 0 {
		p = dp
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h0 = m.G28
	if hZ == h0 {
		goto ca
	}
	af = y
	bf = 0
	du = b + 68
	dv = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	F = Fn9476(m, af, du, dv)
	a = m.M
	Fn9445(m, bf)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	if F == 0 {
		p = dp
		goto c
	}
	h3 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[617])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(h4)+76))
	if dz == 0 {
		goto cc
	}
	h5 = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, F)
	a = m.M
	dA = h5
cd:
	dB = 0
	if dB <= dA {
		goto ce
	}
	J = F
	K = 1001
	L = dB
	goto e
ca:
	bd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	be = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dq {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dq + 1
cf:
	dr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dr + 1
cg:
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	af = bd
	bf = be
	du = b + 64
	dv = 2
	goto cb
cc:
	h6 = m.Env.PyObject_SetAttr(m, c, dy, F)
	a = m.M
	dA = h6
	goto cd
ce:
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dC {
		goto l
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dD
	if dD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto l
b5:
	ib = m.G5
	ic = m.Env.PyObject_SetAttr(m, c, dE, ib)
	a = m.M
	dG = ic
	goto b6
b2:
	ii = m.G12
	ij = m.Env.PyObject_SetAttr(m, c, dI, ii)
	a = m.M
	dK = ij
	goto b3
b4:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, R, b+140, b+136, b+132)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dM + 1
ch:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = m.Env.PyObject_VectorcallMethod(m, il, b+64, int32(-2147483647), bg)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	dP = 1007
	if n == 0 {
		j = bg
		k = dP
		goto b
	}
	im = m.G11
	if n == im {
		goto ad
	}
	in = m.G12
	if n == in {
		goto ad
	}
	io = m.G5
	if n != io {
		goto ci
	}
ad:
	ip = m.G11
	dR = base.B2i32(n == ip)
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto ae
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	if dR == 0 {
		goto af
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dU + 1
ck:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	G = m.Env.PyObject_VectorcallMethod(m, ir, b+64, int32(-2147483647), bh)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	dX = 1008
	if G == 0 {
		j = bh
		k = dX
		goto b
	}
	is = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[620])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(it)+76))
	if dZ == 0 {
		goto cl
	}
	iu = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, G)
	a = m.M
	d0 = iu
cm:
	if 0 <= d0 {
		goto cn
	}
	j = G
	k = dX
b:
	Fn9445(m, j)
	a = m.M
	i8 = m.G4
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = Fn9466(m, R, i9)
	a = m.M
	if ja == 0 {
		goto co
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+88))
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = eD
	if ar == eD {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn9469(m, R, jb, jc, jd)
	a = m.M
cp:
	jk = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[621])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jl)+76))
	if eH == 0 {
		goto cq
	}
	jm = m.G5
	jn = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, jm)
	a = m.M
	eI = jn
cr:
	eJ = 0
	if eJ <= eI {
		goto cs
	}
	e = eJ
	f = 0
	g = 1017
	goto a
af:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9445(m, jh)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	ji = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9445(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	jj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn9445(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	goto cp
ci:
	dQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dQ {
		dR = dQ
		goto cj
	}
	j = n
	k = dP
	goto b
cl:
	iv = m.Env.PyObject_SetAttr(m, c, dY, G)
	a = m.M
	d0 = iv
	goto cm
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	iw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[597])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if d4 == 0 {
		goto ct
	}
	iy = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, d, d3)
	a = m.M
	z = iy
cu:
	d5 = 1009
	if z != 0 {
		goto cv
	}
	j = 0
	k = d5
	goto b
ct:
	iz = m.Env.PyObject_GetAttr(m, d, d3)
	a = m.M
	z = iz
	goto cu
cv:
	iA = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[622])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if d7 == 0 {
		goto cw
	}
	iC = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, c, d6, z)
	a = m.M
	d8 = iC
cx:
	if d8 < 0 {
		j = z
		k = d5
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d9 {
		goto ai
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	if ea != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	iE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[599])))
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if ec == 0 {
		goto cy
	}
	iG = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, d, eb)
	a = m.M
	A = iG
cz:
	ed = 1010
	if A != 0 {
		goto cA
	}
	j = 0
	k = ed
	goto b
cw:
	iD = m.Env.PyObject_SetAttr(m, c, d6, z)
	a = m.M
	d8 = iD
	goto cx
cy:
	iH = m.Env.PyObject_GetAttr(m, d, eb)
	a = m.M
	A = iH
	goto cz
cA:
	iI = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[623])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if ef == 0 {
		goto cB
	}
	iK = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, A)
	a = m.M
	eg = iK
cC:
	if eg < 0 {
		j = A
		k = ed
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aj
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	iM = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[617])))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if ek == 0 {
		goto cD
	}
	iO = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, c, ej)
	a = m.M
	B = iO
cE:
	el = 1011
	if B != 0 {
		goto cF
	}
	j = 0
	k = el
	goto b
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ee, A)
	a = m.M
	eg = iL
	goto cC
cD:
	iP = m.Env.PyObject_GetAttr(m, c, ej)
	a = m.M
	B = iP
	goto cE
cF:
	iQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[624])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if en == 0 {
		goto cG
	}
	iS = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, c, em, B)
	a = m.M
	eo = iS
cH:
	if eo < 0 {
		j = B
		k = el
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto ak
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	iU = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[615])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if es == 0 {
		goto cI
	}
	iW = m.T0[es].(func(*base.Module, int32, int32) int32)(m, c, er)
	a = m.M
	C = iW
cJ:
	et = 1012
	if C != 0 {
		goto cK
	}
	j = 0
	k = et
	goto b
cG:
	iT = m.Env.PyObject_SetAttr(m, c, em, B)
	a = m.M
	eo = iT
	goto cH
cI:
	iX = m.Env.PyObject_GetAttr(m, c, er)
	a = m.M
	C = iX
	goto cJ
cK:
	iY = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[625])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+76))
	if ev == 0 {
		goto cL
	}
	i0 = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, c, eu, C)
	a = m.M
	ew = i0
cM:
	if ew < 0 {
		j = C
		k = et
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ex {
		goto al
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ey
	if ey != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	i2 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[614])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(i3)+76))
	if eA == 0 {
		goto cN
	}
	i4 = m.G11
	i5 = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, c, ez, i4)
	a = m.M
	eB = i5
cO:
	eC = 0
	if eC <= eB {
		goto af
	}
	j = eC
	k = 1013
	goto b
cL:
	i1 = m.Env.PyObject_SetAttr(m, c, eu, C)
	a = m.M
	ew = i1
	goto cM
cN:
	i6 = m.G11
	i7 = m.Env.PyObject_SetAttr(m, c, ez, i6)
	a = m.M
	eB = i7
	goto cO
co:
	je = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn9469(m, R, je, jf, jg)
	a = m.M
	p = k
	goto c
cq:
	jo = m.G5
	jp = m.Env.PyObject_SetAttr(m, c, eG, jo)
	a = m.M
	eI = jp
	goto cr
cs:
	jq = m.G11
	if i == jq {
		goto am
	}
	jr = m.G12
	if i == jr {
		goto am
	}
	js = m.G5
	if i != js {
		goto cP
	}
am:
	jt = m.G11
	eM = base.B2i32(i == jt)
cQ:
	if eM != 0 {
		goto cR
	}
	eN = 0
	bm = eN
	bn = eN
cS:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		Z = bm
		aa = bn
		ab = ft
		goto K
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	Z = bm
	aa = bn
	ab = fv
	goto K
cP:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if eK <= eL {
		eM = eL
		goto cQ
	}
	e = eK
	f = 0
	g = 1018
	goto a
cR:
	ju = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[626])))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if eP == 0 {
		goto cT
	}
	jw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, d, eO)
	a = m.M
	D = jw
cU:
	if D != 0 {
		goto cV
	}
	p = 1019
	goto c
cT:
	jx = m.Env.PyObject_GetAttr(m, d, eO)
	a = m.M
	D = jx
	goto cU
cV:
	eQ = 1019
	eR = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[627])))
	S = Fn9465(m, jz)
	a = m.M
	if S == 0 {
		eS = 0
		ai = eS
		aj = eR
		Y = D
		ak = eQ
		al = eS
		goto k
	}
	o = Fn9710(m, D, S)
	a = m.M
	if o == 0 {
		ai = 0
		aj = eR
		Y = D
		ak = eQ
		al = S
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eT {
		goto an
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eU
	if eU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eV {
		goto ao
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eW
	if eW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	jA = m.G11
	if o == jA {
		goto ap
	}
	jB = m.G12
	if o == jB {
		goto ap
	}
	jC = m.G5
	if o != jC {
		goto cW
	}
ap:
	jD = m.G11
	eY = base.B2i32(o == jD)
cX:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto aq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	jE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eY == 0 {
		goto cY
	}
	jF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[628])))
	if as == 0 {
		goto cZ
	}
	jG = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, e1)
	a = m.M
	H = jG
c0:
	if H != 0 {
		goto c1
	}
	p = 1021
	goto c
cW:
	eX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= eX {
		eY = eX
		goto cX
	}
	aw = 1019
	X = o
	goto z
ar:
	fs = 0
	ax = fs
	ay = fs
	az = fq
	aA = fr
	goto N
f:
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
c2:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483647), bj)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto as
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if ag != 0 {
		goto c3
	}
	e = q
	f = bj
	g = 1025
	goto a
at:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	q = fb
	goto f
cY:
	jM = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[613])))
	if as == 0 {
		goto c4
	}
	jN = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, e6)
	a = m.M
	I = jN
c5:
	if I != 0 {
		goto c6
	}
	p = 1024
	goto c
cZ:
	jH = m.Env.PyObject_GetAttr(m, d, e1)
	a = m.M
	H = jH
	goto c0
c1:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[630])))
	T = Fn9704(m, H, jJ, 8, 0)
	a = m.M
	if T == 0 {
		aw = 1021
		X = H
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		goto au
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[631])))
	at = Fn9705(m, T, jL, 255)
	a = m.M
	if at == 0 {
		fq = 1021
		fr = T
		goto ar
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e4 {
		q = at
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e5
	if e5 == 0 {
		fb = at
		fc = T
		goto at
	}
	q = at
	goto f
c4:
	jO = m.Env.PyObject_GetAttr(m, d, e6)
	a = m.M
	I = jO
	goto c5
c6:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[632])))
	U = Fn9704(m, I, jQ, 24, 0)
	a = m.M
	if U == 0 {
		aw = 1024
		X = I
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto av
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[631])))
	au = Fn9705(m, U, jS, 255)
	a = m.M
	if au == 0 {
		fq = 1024
		fr = U
		goto ar
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		q = au
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		q = au
		goto f
	}
	fb = au
	fc = U
	goto at
c3:
	fg = Fn9675(m, ag, q)
	a = m.M
	if 0 <= fg {
		goto c7
	}
	W = 1026
g:
	e = q
	f = ag
	g = W
	goto a
c7:
	if fg == 0 {
		bm = q
		bn = ag
		goto cS
	}
	jV = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[633])))
	jW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if fi == 0 {
		goto c8
	}
	jX = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, d, fh)
	a = m.M
	r = jX
c9:
	if r != 0 {
		goto da
	}
	W = 1027
	goto g
c8:
	jY = m.Env.PyObject_GetAttr(m, d, fh)
	a = m.M
	r = jY
	goto c9
da:
	jZ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[634])))
	j0 = m.G5
	if bk == j0 {
		goto db
	}
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	j2 = m.G10
	if fj == j2 {
		goto aw
	}
	if j1&268435456 == 0 {
		goto aw
	}
db:
	j3 = m.Env.PyNumber_Remainder(m, bk, r)
	a = m.M
	V = j3
dc:
	if V != 0 {
		goto dd
	}
	ai = q
	aj = ag
	Y = r
	ak = 1027
	al = 0
	goto k
aw:
	j4 = m.Env.PyUnicode_Format(m, bk, r)
	a = m.M
	V = j4
	goto dc
dd:
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto ax
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	ah = Fn9476(m, j6, b+68, -2147483647)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fm {
		goto ay
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fn
	if fn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	av = 1027
	if ah == 0 {
		W = av
		goto g
	}
	bl = 0
	Fn9517(m, ah, bl, bl, bl)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		W = av
		goto g
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		W = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	W = av
	goto g
}
func Fn9804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, J, ax, p, K, y, L, z, N, ay, az, A, O, B, P int32
	var q, aA, aB, aC, aD, aE, Q, C, D, R, aF, S, T, E, f, g int32
	var aG, aH, aI, aJ, U, aK, V, r, F, aL, W, aM, aN, c, X, Y int32
	var aO, aP, Z, h, aa, G, ab, ac, ad, aQ, aR, H, aS, ae, aT, aU int32
	var aV, aW, i, aX, aY, aZ, j, af, ag, a0, s, I, ah, a1, ai, a2 int32
	var a3, d, e, aj, ak, k, l, al, am, t, an, ao, u, ap, aq, n int32
	var v, a4, a5, a6, w, ar, as, x, at, au, av, o int32
	var a7 int64
	_, _ = aC, a6
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a7 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 30670
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+88888, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	av = m.G1
	Fn9467(m, av+30654, 1676, av+2593)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 30670
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+88888, b+32)
	a = m.M
	goto c
s:
	n = f + 2
	goto b
t:
	n = f + 3
	goto b
f:
	aK = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[637])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if W == 0 {
		goto u
	}
	aM = m.T0[W].(func(*base.Module, int32, int32) int32)(m, F, V)
	a = m.M
	c = aM
v:
	X = 1678
	if c != 0 {
		goto w
	}
	d = 0
	e = X
a:
	aj = m.G1
	Fn9467(m, aj+30654, e, aj+2593)
	a = m.M
	k = 0
	l = d
x:
	if l == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = k
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		o = k
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = k
	goto e
m:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto y
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
z:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto z
	}
	E = S
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG == 0 {
		n = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aH != 0 {
		goto B
	}
	n = f + 1
	goto b
p:
	aD = m.G1
	aE = Fn9620(m, l3, K, b+56, b+72, l2, p, aD+30670)
	a = m.M
	if aE < 0 {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	ay = m.G1
	az = Fn9620(m, l3, K, b+56, b+72, l2, p, ay+30670)
	a = m.M
	if az < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
B:
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aI == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aJ == 0 {
		goto t
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto A
	}
	goto f
u:
	aN = m.Env.PyObject_GetAttr(m, F, V)
	a = m.M
	c = aN
	goto v
G:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
H:
	k = h
	l = h
	goto x
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = 0
	h = m.Env.PyObject_VectorcallMethod(m, aP, b+56, int32(-2147483646), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto j
	}
	G = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ac = G
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		d = Z
		e = X
		goto a
	}
	aQ = m.G5
	if h != aQ {
		goto G
	}
	aR = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[639])))
	aS = m.G5
	if H == aS {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	aU = m.G10
	if ae == aU {
		goto n
	}
	if aT&268435456 == 0 {
		goto n
	}
K:
	aV = m.Env.PyNumber_Remainder(m, H, r)
	a = m.M
	i = aV
L:
	aX = m.G5
	if i != 0 {
		goto M
	}
	d = aX
	e = 1681
	goto a
n:
	aW = m.Env.PyUnicode_Format(m, H, r)
	a = m.M
	i = aW
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aY = m.G46
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	j = Fn9476(m, aZ, b+60, -2147483647)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a0 = m.G5
	s = 1680
	if j == 0 {
		d = a0
		e = s
		goto a
	}
	I = 0
	Fn9517(m, j, I, I, I)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = m.G5
	if 1073741823 < ah {
		d = a1
		e = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	a2 = m.G5
	if ai != 0 {
		d = a2
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a3 = m.G5
	d = a3
	e = s
	goto a
}
