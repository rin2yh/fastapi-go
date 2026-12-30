//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p58"
	"unsafe"
)

func Fn3288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx + 33064
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx + 102944
	ie = m.G15
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, bx+102398, b+112)
	a = m.M
c:
	dB = m.G1
	Fn3161(m, dB+33037, 224, dB+811)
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
	Fn3161(m, hK+33037, ch, hK+811)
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
	Fn3161(m, ht+33037, t, ht+811)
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
	ia = m.G23
	if f == ia {
		goto ai
	}
	ib = m.G24
	if f == ib {
		goto ai
	}
	ic = m.G5
	if f != ic {
		goto bc
	}
ai:
	id = m.G23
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
	h6 = Fn3268(m, l3, l1+l2<<2, b+168, b+164, l2, cv, h5+33064)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv + 33064
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv + 102944
	h7 = m.G15
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, bv+102398, b+144)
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
	iv = m.G44
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	Fn3198(m, iw, iu, 0)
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
	ao = Fn3151(m, aL, ef, eg, eh)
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
	iH = m.G17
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
	ea = Fn3164(m, cF)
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
	Fn3161(m, hn+33037, ds, hn+811)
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
	iO = m.G30
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = Fn3187(m, er, iP)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev + 21592
	iR = m.G35
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, ev+44210, b)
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
	lf = Fn3283(m)
	a = m.M
	if lf != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	lg = m.G1
	lh = m.G35
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, lg+44210, b+96)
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
	iY = m.G29
	if eI == iY {
		goto bR
	}
	iZ = m.G12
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
	dg = i9 + 21592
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
	i3 = m.G35
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, i2+102482, b+64)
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
	eR = 21592
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eQ + eR
	i6 = m.G35
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, eQ+44210, b+80)
	a = m.M
	bR = cO
	goto p
b2:
	eR = 102944
	goto b3
bX:
	jb = m.G1
	ar = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ar == 0 {
		df = 1
		dg = jb + 102944
		dh = 0
		goto R
	}
	jc = m.G1
	aR = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aR == 0 {
		df = 2
		dg = jc + 21592
		dh = ar
		goto R
	}
	e3 = 0
	jd = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	je = Fn3281(m, jd, 3)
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
	ks = m.G15
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, kr+60018, b+16)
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
	l = Fn3274(m, h, z, z)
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
	jk = m.G11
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
	fr = Fn3284(m, ju)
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
	n = Fn3274(m, h, -1, 1)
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
	jy = m.G11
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
	fC = Fn3284(m, jI)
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
	jL = m.G15
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, jK+60018, b+48)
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
	jX = m.Env.Py_EnterRecursiveCall(m, jW+10679)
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
	m.Env.PyErr_SetString(m, j1, jZ+42561)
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
	j9 = m.Env.Py_EnterRecursiveCall(m, j8+10679)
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
	m.Env.PyErr_SetString(m, kd, kb+42561)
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
	kl = m.G23
	if I == kl {
		goto aV
	}
	km = m.G24
	if I == km {
		goto aV
	}
	kn = m.G5
	if I != kn {
		goto cN
	}
aV:
	ko = m.G23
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
	kh = m.G22
	if cV == kh {
		goto t
	}
	ki = m.G25
	if cV != ki {
		goto cP
	}
	if e == aX {
		goto Z
	}
	goto t
cP:
	kj = m.G11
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
	kL = m.G15
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, kK+60018, b+32)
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
	kD = m.G23
	if J == kD {
		goto aZ
	}
	kE = m.G24
	if J == kE {
		goto aZ
	}
	kF = m.G5
	if J != kF {
		goto cU
	}
aZ:
	kG = m.G23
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
	kA = m.G22
	if cX == kA {
		goto x
	}
	kB = m.G25
	if cX != kB {
		goto cW
	}
	if w != aY {
		goto x
	}
	aZ = 1
	goto y
cW:
	kC = m.G11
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
	bO = Fn3274(m, at, -1, 1)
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
	kW = m.G23
	if K == kW {
		goto a4
	}
	kX = m.G24
	if K == kX {
		goto a4
	}
	kY = m.G5
	if K != kY {
		goto c0
	}
a4:
	kZ = m.G23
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
	kT = m.G22
	if cZ == kT {
		goto z
	}
	kU = m.G25
	if cZ != kU {
		goto c2
	}
	if x != a0 {
		goto z
	}
	a1 = 1
	goto A
c2:
	kV = m.G11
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
func Fn3920(m *base.Module, l0 int32) int32 {
	a := m.M
	var f3, k, f4, by, f5, f6, f7, bz, bA, aD, aO, bB, bC, bD, bE, bF int32
	var bG, aP, f8, f9, ga, gb, aQ, bH, aR, bI, gc, bJ, aS, gd, bK, ge int32
	var bL, bM, bN, bO, bP, bQ, bR, aT, q, ac, bS, bT, aU, gf, gg, U int32
	var aE, L, gh, gi, bU, bV, gj, bW, bX, aV, ad, gk, gl, aW, aF, aX int32
	var aY, aG, aH, aZ, a0, aI, a1, gm, gn, bY, bZ, aJ, gp, aK, b0, b1 int32
	var gq, b2, b3, a2, aL, b4, b5, b6, a3, a4, b7, b8, b9, ca, cb, a5 int32
	var cc, gr, gs, gt, cd, r, gu, ce, t, gv, cf, gw, cg, gx, ch, gy int32
	var ci, gz, cj, gA, ck, gB, cl, gC, cm, gD, cn, ae, co, cp, cq, cr int32
	var gE, gF, cs, gG, gH, gI, ct, gJ, af, ag, cu, cv, cw, cx, cy, gK int32
	var cz, gL, gM, gN, gO, a6, gP, gQ, gR, gS, a7, gT, gU, cA, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, a8, g3, g4, g5, cB, V, W, cC, cD, g6 int32
	var g7, g8, cE, cF, aM, g9, ha, X, cG, hb, hc, hd, cH, cI, cJ, he int32
	var hf, N, cK, hg, cL, Y, cM, hh, hi, hj, cN, cO, cP, cQ, cR, hk int32
	var hl, O, cS, hm, cT, Z, cU, hn, ho, hp, cV, cW, cX, cY, ah, hq int32
	var hr, hs, ht, w, hu, hv, a9, cZ, ba, c0, hw, hx, hy, c1, c2, c3 int32
	var hz, hA, b, s, j, c4, c5, hB, hC, hD, c6, c7, hE, hF, hG, c8 int32
	var hH, c9, hI, da, db, hJ, hK, hL, dc, dd, hM, hN, hO, de, df, hP int32
	var hQ, hR, dg, dh, hS, hT, hU, di, dj, hV, hW, hX, dk, dl, hY, hZ int32
	var h0, h1, h2, h3, dm, h4, h5, dn, do, dp, dq, p, i, dr, ds, h6 int32
	var h7, h8, dt, du, h9, ia, ib, dv, dw, ic, id, ie, dx, dy, ig, ih int32
	var ii, dz, dA, ij, ik, il, dB, dC, im, in, io, dD, dE, ip, iq, ir int32
	var dF, dG, is, it, iu, dH, dI, iv, iw, ix, dJ, dK, iy, iz, iA, dL int32
	var dM, iB, iC, iD, dN, dO, iE, iF, iG, dP, iH, iI, iJ, iK, bb, ai int32
	var iL, iM, iN, iO, u, iP, aj, iQ, iR, iS, dQ, iT, iU, dR, dS, dT int32
	var dU, dV, bc, ak, iV, iW, iX, iY, x, iZ, i0, i1, i2, dW, i3, i4 int32
	var dX, dY, dZ, d0, d1, bd, al, i5, i6, i7, i8, y, i9, ja, jb, jc int32
	var d2, jd, je, d3, d4, d5, d6, d7, be, am, jf, jg, jh, ji, z, jj int32
	var jk, jl, jm, d8, jn, jo, d9, ea, eb, ec, ed, bf, an, jp, jq, jr int32
	var js, v, jt, ju, bg, ee, jv, jw, jx, ef, jy, jz, eg, eh, ei, ej int32
	var ek, bh, ao, jA, jB, jC, jD, A, jE, jF, jG, jH, el, jI, jJ, em int32
	var en, eo, ep, eq, bi, ap, jK, jL, jM, jN, B, jO, jP, jQ, jR, er int32
	var jS, jT, es, et, eu, ev, ew, bj, aq, jU, jV, jW, jX, C, jY, jZ int32
	var j0, j1, ex, j2, j3, ey, ez, eA, eB, eC, bk, ar, j4, j5, j6, j7 int32
	var D, j8, j9, ka, kb, eD, kc, kd, eE, eF, eG, eH, eI, bl, as, ke int32
	var kf, kg, kh, E, ki, kj, kk, kl, eJ, km, kn, eK, eL, eM, eN, eO int32
	var bm, at, ko, kp, kq, kr, F, ks, kt, ku, kv, eP, kw, kx, eQ, eR int32
	var eS, eT, eU, bn, au, ky, kz, kA, kB, G, kC, kD, kE, kF, eV, kG int32
	var kH, eW, eX, eY, eZ, e0, bo, av, kI, kJ, kK, kL, H, kM, kN, kO int32
	var kP, e1, kQ, kR, e2, e3, e4, e5, e6, bp, aw, kS, kT, kU, kV, I int32
	var kW, kX, kY, kZ, e7, k0, k1, e8, e9, fa, fb, fc, bq, ax, k2, k3 int32
	var k4, k5, J, k6, k7, k8, k9, fd, la, lb, fe, ff, fg, fh, fi, fj int32
	var lc, ld, P, le, fk, fl, lf, lg, lh, fm, fn, fo, fp, fq, ay, li int32
	var lj, lk, ll, Q, lm, fr, ln, lo, lp, fs, ft, fu, lq, lr, az, aa int32
	var fv, fw, br, fx, ls, lt, lu, fy, fz, lv, lw, K, lx, fA, ly, fB int32
	var lz, lA, R, fC, fD, fE, fF, lB, lC, lD, fG, fH, ab, fI, fJ, lE int32
	var lF, lG, fK, fL, bs, bt, l, n, o, d, c, e, f, fM, fN, aA int32
	var aB, aC, fO, fP, S, T, fQ, fR, fS, lH, lI, lJ, bu, bv, fT, fU int32
	var fV, fW, fX, g, h, lK, fY, lL, lM, bw, fZ, aN, lN, f0, f1, lO int32
	var lP, lQ, lR, lS, lT, f2, bx int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gc, hu, iP, iZ, i9, jj, jt, jE, jO, jY, j8, ki, ks, kC, kM, kW
	_, _, _ = k6, le, lm
	f3 = m.G0
	k = f3 - 256
	m.G0 = k
	f4 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[28])))
	if by == 0 {
		goto Y
	}
	if by != l0 {
		goto Z
	}
	bx = 0
j:
	m.G0 = k + 256
	return bx
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bz {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bz + 1
aa:
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[28]))) = l0
	aD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[29]))) = aD
	aO = 0
	if aD != 0 {
		goto ab
	}
	g = aO
	h = 1
b:
	lK = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[28])))
	if fY == 0 {
		goto ac
	}
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[29])))
	if g^1|base.B2i32(lM == 0) != 0 {
		aN = fY
		goto ad
	}
	bw = m.G1
	Fn3936(m, bw+67521, h, bw+2554)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[28])))
	if fZ == 0 {
		goto e
	}
	aN = fZ
ad:
	lN = m.G1
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[28]))) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f0 {
		goto e
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f1
	if f1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
e:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[28])))
	if lT != 0 {
		goto ae
	}
	f2 = -1
af:
	bx = f2
	goto j
Z:
	f5 = m.G1
	f6 = m.G6
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+102067)
	a = m.M
	bx = -1
	goto j
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bB + 1
ag:
	bC = m.G1
	bD = m.Env.PyImport_AddModuleRef(m, bC+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[30]))) = bD
	if bD == 0 {
		g = aO
		h = 1
		goto b
	}
	bE = m.G1
	bF = m.Env.PyImport_AddModuleRef(m, bE+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[31]))) = bF
	if bF == 0 {
		g = aO
		h = 1
		goto b
	}
	bG = 0
	aP = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[28])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
	ga = m.Env.PyObject_SetAttrString(m, f8, aP+82552, f9)
	a = m.M
	if !(bG <= ga) {
		g = bG
		h = 1
		goto b
	}
	gb = m.G7
	aQ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if aQ&-65536 == 51314688 {
		goto ah
	}
	bH = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aQ)>>(uint(bH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aR + 67526
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aR + 45249
	bI = k + 48
	gc = m.Env.PyOS_snprintf(m, bI, int32(200), aR+66868, k+bH)
	a = m.M
	bJ = 1
	aS = 0
	gd = m.Env.PyErr_WarnEx(m, aS, bI, bJ)
	a = m.M
	if gd < aS {
		g = aS
		h = bJ
		goto b
	}
ah:
	bK = 0
	ge = m.G1
	bL = m.Env.PyTuple_New(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[32]))) = bL
	if bL == 0 {
		g = bK
		h = 1
		goto b
	}
	bM = 0
	bN = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, bN+102944, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33]))) = bO
	if bO == 0 {
		g = bM
		h = 1
		goto b
	}
	bP = 0
	bQ = m.G1
	bR = m.Env.PyUnicode_FromStringAndSize(m, bQ+102944, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[34]))) = bR
	if bR == 0 {
		g = bP
		h = 1
		goto b
	}
	aT = 0
	q = m.Env.PyBytes_FromStringAndSize(m, aT, int32(3174))
	a = m.M
	if q == aT {
		g = aT
		h = 1
		goto b
	}
	ac = q + 16
	bS = 0
	bT = bS
	aU = bS
ai:
	gf = m.G1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+351376+aU))))
	U = bT
	aE = gg | 65280
	L = aU + 1
aj:
	if aE&1 == 0 {
		goto ak
	}
	gh = m.G1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh+351376+L))))
	*(*uint8)(unsafe.Add(a, uint32(ac+U))) = uint8(gi)
	bU = 1
	aG = U + bU
	aH = L + bU
al:
	if 3174 <= uint32(aG) {
		goto am
	}
	if aE&512 == 0 {
		bT = aG
		aU = aH
		goto ai
	}
	U = aG
	aE = int32(uint32(aE) >> 1)
	L = aH
	goto aj
am:
	if aH != 2292 {
		goto an
	}
	aZ = 0
	a0 = aZ
	aI = aZ
	a1 = aZ
ao:
	gm = m.G1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm+350608+aI))))
	bY = gn & 63
	bZ = 0
	aJ = m.Env.PyUnicode_DecodeUTF8(m, ac+a0, bY, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aJ
	if aJ == bZ {
		aK = aJ
		goto k
	}
	if uint32(a1) < 38 {
		aK = aJ
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aK = gp
k:
	if aK != 0 {
		goto ap
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	fX = 1
aq:
	g = 0
	h = fX
	goto b
ak:
	bV = L + 2
	gj = m.G1
	bW = gj + 351376 + L
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	aV = bX & 255
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bW+1))))
	if bX <= -1 {
		goto ar
	}
	aW = bV
	aF = ad
	aX = aV
m:
	aY = aF + 3
	if aY == 0 {
		goto as
	}
	base.MemoryCopy(m, ac+U, ac+(U-(aX+aF))+-3, aY)
as:
	aG = aY + U
	aH = aW
	goto al
ar:
	if !(base.I32_extend8_s(ad) < 0) {
		aW = bV
		aF = ad & 31
		aX = ad<<2&384 + aV
		goto m
	}
	gk = m.G1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+351376+L+2))))
	aW = L + 3
	aF = gl
	aX = ad<<7&16256 + aV
	goto m
n:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = fV
	h = fW
	goto b
an:
	lH = m.G1
	lI = m.G6
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+66037)
	a = m.M
	bu = 1
	bv = 0
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		g = bv
		h = bu
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fU
	if fU != 0 {
		g = bv
		h = bu
		goto b
	}
	fV = bv
	fW = bu
	goto n
at:
	a2 = b2
	aL = -76
au:
	b4 = m.G1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+351296+aL+76))))
	b6 = m.Env.PyBytes_FromStringAndSize(m, ac+a2, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4+897508+aL+940))) = b6
	if b6 != 0 {
		goto av
	}
	a3 = 1
	a4 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		g = a4
		h = a3
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 == 0 {
		fV = a4
		fW = a3
		goto n
	}
	g = a4
	h = a3
	goto b
ap:
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(gq+897508+aI+184))) = aK
	b2 = a0 + bY
	b3 = a1 + 1
	if b3 != 170 {
		a0 = b2
		aI = aI + 4
		a1 = b3
		goto ao
	}
	goto at
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	a5 = 184
ax:
	cc = 1
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr+897508+a5)))
	gt = m.Env.PyObject_Hash(m, gs)
	a = m.M
	if gt == -1 {
		fX = cc
		goto aq
	}
	cd = a5 + 4
	if cd != 940 {
		a5 = cd
		goto ax
	}
	r = 0
	gu = m.G1
	ce = m.Env.PyLong_FromLong(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[35]))) = ce
	if ce == r {
		g = r
		h = cc
		goto b
	}
	t = 1
	gv = m.G1
	cf = m.Env.PyLong_FromLong(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[36]))) = cf
	if cf == 0 {
		g = r
		h = t
		goto b
	}
	gw = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[37]))) = cg
	if cg == 0 {
		g = r
		h = t
		goto b
	}
	gx = m.G1
	ch = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[38]))) = ch
	if ch == 0 {
		g = r
		h = t
		goto b
	}
	gy = m.G1
	ci = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[39]))) = ci
	if ci == 0 {
		g = r
		h = t
		goto b
	}
	gz = m.G1
	cj = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[40]))) = cj
	if cj == 0 {
		g = r
		h = t
		goto b
	}
	gA = m.G1
	ck = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[41]))) = ck
	if ck == 0 {
		g = r
		h = t
		goto b
	}
	gB = m.G1
	cl = m.Env.PyLong_FromLong(m, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[42]))) = cl
	if cl == 0 {
		g = r
		h = t
		goto b
	}
	gC = m.G1
	cm = m.Env.PyLong_FromLong(m, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[43]))) = cm
	if cm == 0 {
		g = r
		h = t
		goto b
	}
	gD = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = gD
	cn = 1
	ae = m.Env.PyTuple_Pack(m, cn, k)
	a = m.M
	if ae == 0 {
		goto ay
	}
	co = m.G1
	cp = Fn3921(m, 0, co+729904, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[44]))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		cs = cp
		goto az
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aA:
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[44])))
	cs = gF
az:
	if cs != 0 {
		goto p
	}
ay:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto p
	}
	g = cn
	h = 1
	goto b
av:
	b9 = aL + 4
	if b9 != 0 {
		a2 = a2 + b5
		aL = b9
		goto au
	}
	goto aw
p:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH != 0 {
		goto d
	}
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI != 0 {
		goto d
	}
	ct = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ct == 0 {
		goto f
	}
	gJ = m.G1
	af = m.Env.PyUnicode_FromStringAndSize(m, gJ+92420, int32(9))
	a = m.M
	if af == 0 {
		goto f
	}
	ag = m.Env.PyObject_GetItem(m, ct, af)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if ag == 0 {
		goto f
	}
	cw = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if cw == -1 {
		goto f
	}
	gK = m.G1
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[45]))) = cw
aB:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[46])))
	if gO == 0 {
		goto aC
	}
	a6 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[28])))
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[47])))
	gR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[48])))
	gS = m.Env.PyObject_SetAttr(m, gP, gQ, gR)
	a = m.M
	if gS < 0 {
		goto d
	}
aC:
	a7 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a7 == 0 {
		goto d
	}
	gT = m.G1
	gU = m.Env.PyDict_GetItemString(m, a7, gT+67526)
	a = m.M
	if gU != 0 {
		goto aD
	}
	cA = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[28])))
	gW = m.Env.PyDict_SetItemString(m, a7, cA+67526, gV)
	a = m.M
	if gW < 0 {
		goto d
	}
aD:
	gX = Fn3922(m)
	a = m.M
	if gX < 0 {
		goto d
	}
	gY = Fn3923(m)
	a = m.M
	if gY < 0 {
		goto d
	}
	gZ = Fn3924(m)
	a = m.M
	if gZ < 0 {
		goto d
	}
	g0 = Fn3925(m)
	a = m.M
	if g0 < 0 {
		goto d
	}
	g1 = Fn3926(m)
	a = m.M
	if g1 < 0 {
		goto d
	}
	g2 = Fn3927(m)
	a = m.M
	if g2 < 0 {
		goto d
	}
	a8 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = g5
	cB = 3
	V = 1
	W = Fn3928(m, k+48, cB)
	a = m.M
	if W == 0 {
		g = V
		h = cB
		goto b
	}
	cC = 0
	cD = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[29])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[52])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, W)
	a = m.M
	if cC <= g8 {
		goto aE
	}
	l = 3
	n = W
	o = cC
c:
	d = l
	c = n
	e = o
	f = 0
a:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto s
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	if fN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e == 0 {
		S = d
		T = f
		goto g
	}
	aA = d
	aB = e
	aC = f
t:
	fO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fO {
		S = aA
		T = aC
		goto g
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fP
	if fP != 0 {
		S = aA
		T = aC
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	S = aA
	T = aC
g:
	if T == 0 {
		g = V
		h = S
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fQ {
		g = V
		h = S
		goto b
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fR
	if fR != 0 {
		g = V
		h = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = V
	h = S
	goto b
d:
	fS = 1
	g = fS
	h = fS
	goto b
f:
	cz = 1
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[45]))) = cz
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto aB
	}
	g = cz
	h = 1
	goto b
aE:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	aM = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[53])))
	X = Fn3929(m, ha, aM, aM)
	a = m.M
	if X == 0 {
		g = V
		h = 5
		goto b
	}
	cG = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[29])))
	hc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[53])))
	hd = m.Env.PyDict_SetItem(m, hb, hc, X)
	a = m.M
	if !(0 <= hd) {
		l = 5
		n = X
		o = aM
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	cJ = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[55])))
	N = Fn3929(m, hf, k+48, 1)
	a = m.M
	if N == 0 {
		g = 1
		h = 6
		goto b
	}
	cK = 6
	hg = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[54])))
	Y = Fn3930(m, N, cL)
	a = m.M
	if Y == 0 {
		l = cK
		n = N
		o = aM
		goto c
	}
	cM = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[29])))
	hj = m.Env.PyDict_SetItem(m, hi, cL, Y)
	a = m.M
	if !(cM <= hj) {
		d = cK
		c = N
		e = Y
		f = cM
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	cR = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[57])))
	O = Fn3929(m, hl, k+48, 1)
	a = m.M
	if O == 0 {
		g = 1
		h = 7
		goto b
	}
	cS = 7
	hm = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[56])))
	Z = Fn3930(m, O, cT)
	a = m.M
	if Z == 0 {
		bs = cS
		bt = O
		goto h
	}
	cU = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[29])))
	hp = m.Env.PyDict_SetItem(m, ho, cT, Z)
	a = m.M
	if hp < cU {
		d = cS
		c = O
		e = Z
		f = cU
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	ah = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	hr = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[58])))
	hs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[29])))
	ht = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59])))
	w = Fn3931(m, ah+729632, hq, 0, hr, hs, ht)
	a = m.M
	if w != 0 {
		goto aF
	}
	g = 1
	h = 9
	goto b
h:
	l = bs
	n = bt
	o = 0
	goto c
aF:
	hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	hv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = a9
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cZ + 1
aG:
	ba = 0
	c0 = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[29])))
	hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[51])))
	hy = m.Env.PyDict_SetItem(m, hw, hx, w)
	a = m.M
	if !(ba <= hy) {
		l = 9
		n = w
		o = ba
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	c3 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[49])))
	hA = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[58])))
	b = Fn3932(m, hz, hA)
	a = m.M
	if b == 0 {
		g = 1
		h = 38
		goto b
	}
	s = 40
	j = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if j == 0 {
		l = s
		n = b
		o = ba
		goto c
	}
	c4 = 0
	c5 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[61])))
	hC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[53])))
	hD = m.Env.PyDict_SetItem(m, j, hB, hC)
	a = m.M
	if !(c4 <= hD) {
		d = s
		c = b
		e = j
		f = c4
		goto a
	}
	c6 = 0
	c7 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[62])))
	hF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[53])))
	hG = m.Env.PyDict_SetItem(m, j, hE, hF)
	a = m.M
	if !(c6 <= hG) {
		d = s
		c = b
		e = j
		f = c6
		goto a
	}
	c8 = 0
	hH = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[63])))
	hI = m.Env.PyDict_SetItem(m, j, c9, c9)
	a = m.M
	if !(c8 <= hI) {
		d = s
		c = b
		e = j
		f = c8
		goto a
	}
	da = 0
	db = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[64])))
	hK = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[53])))
	hL = m.Env.PyDict_SetItem(m, j, hJ, hK)
	a = m.M
	if !(da <= hL) {
		d = s
		c = b
		e = j
		f = da
		goto a
	}
	dc = 0
	dd = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[65])))
	hN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[53])))
	hO = m.Env.PyDict_SetItem(m, j, hM, hN)
	a = m.M
	if !(dc <= hO) {
		d = s
		c = b
		e = j
		f = dc
		goto a
	}
	de = 0
	df = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[66])))
	hQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[67])))
	hR = m.Env.PyDict_SetItem(m, j, hP, hQ)
	a = m.M
	if !(de <= hR) {
		d = s
		c = b
		e = j
		f = de
		goto a
	}
	dg = 0
	dh = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[68])))
	hT = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[53])))
	hU = m.Env.PyDict_SetItem(m, j, hS, hT)
	a = m.M
	if !(dg <= hU) {
		d = s
		c = b
		e = j
		f = dg
		goto a
	}
	di = 0
	dj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[69])))
	hW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[53])))
	hX = m.Env.PyDict_SetItem(m, j, hV, hW)
	a = m.M
	if !(di <= hX) {
		d = s
		c = b
		e = j
		f = di
		goto a
	}
	dk = 0
	dl = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[70])))
	hZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[53])))
	h0 = m.Env.PyDict_SetItem(m, j, hY, hZ)
	a = m.M
	if !(dk <= h0) {
		d = s
		c = b
		e = j
		f = dk
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h2 = m.G9
	h3 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[71])))
	if h1 != h2 {
		goto aH
	}
	h4 = m.Env.PyDict_SetItem(m, b, dm, j)
	a = m.M
	dn = h4
aI:
	do = 0
	if do <= dn {
		goto aJ
	}
	d = 39
	c = b
	e = j
	f = do
	goto a
aH:
	h5 = m.Env.PyObject_SetItem(m, b, dm, j)
	a = m.M
	dn = h5
	goto aI
aJ:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto B
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	p = 51
	i = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if i == 0 {
		bs = p
		bt = b
		goto h
	}
	dr = 0
	ds = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[72])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[41])))
	h8 = m.Env.PyDict_SetItem(m, i, h6, h7)
	a = m.M
	if h8 < dr {
		d = p
		c = b
		e = i
		f = dr
		goto a
	}
	dt = 0
	du = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[73])))
	ia = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[41])))
	ib = m.Env.PyDict_SetItem(m, i, h9, ia)
	a = m.M
	if ib < dt {
		d = p
		c = b
		e = i
		f = dt
		goto a
	}
	dv = 0
	dw = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[74])))
	id = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[41])))
	ie = m.Env.PyDict_SetItem(m, i, ic, id)
	a = m.M
	if ie < dv {
		d = p
		c = b
		e = i
		f = dv
		goto a
	}
	dx = 0
	dy = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[75])))
	ih = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[40])))
	ii = m.Env.PyDict_SetItem(m, i, ig, ih)
	a = m.M
	if ii < dx {
		d = p
		c = b
		e = i
		f = dx
		goto a
	}
	dz = 0
	dA = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[76])))
	ik = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[39])))
	il = m.Env.PyDict_SetItem(m, i, ij, ik)
	a = m.M
	if il < dz {
		d = p
		c = b
		e = i
		f = dz
		goto a
	}
	dB = 0
	dC = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[77])))
	in = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[41])))
	io = m.Env.PyDict_SetItem(m, i, im, in)
	a = m.M
	if io < dB {
		d = p
		c = b
		e = i
		f = dB
		goto a
	}
	dD = 0
	dE = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[78])))
	iq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[41])))
	ir = m.Env.PyDict_SetItem(m, i, ip, iq)
	a = m.M
	if ir < dD {
		d = p
		c = b
		e = i
		f = dD
		goto a
	}
	dF = 0
	dG = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[79])))
	it = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[41])))
	iu = m.Env.PyDict_SetItem(m, i, is, it)
	a = m.M
	if iu < dF {
		d = p
		c = b
		e = i
		f = dF
		goto a
	}
	dH = 0
	dI = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[80])))
	iw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[42])))
	ix = m.Env.PyDict_SetItem(m, i, iv, iw)
	a = m.M
	if ix < dH {
		d = p
		c = b
		e = i
		f = dH
		goto a
	}
	dJ = 0
	dK = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[81])))
	iz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[43])))
	iA = m.Env.PyDict_SetItem(m, i, iy, iz)
	a = m.M
	if iA < dJ {
		d = p
		c = b
		e = i
		f = dJ
		goto a
	}
	dL = 0
	dM = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[82])))
	iC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[42])))
	iD = m.Env.PyDict_SetItem(m, i, iB, iC)
	a = m.M
	if iD < dL {
		d = p
		c = b
		e = i
		f = dL
		goto a
	}
	dN = 0
	dO = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[83])))
	iF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[84])))
	iG = m.Env.PyDict_SetItem(m, i, iE, iF)
	a = m.M
	if iG < dN {
		d = p
		c = b
		e = i
		f = dN
		goto a
	}
	dP = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[85])))
	iJ = m.G5
	iK = m.Env.PyDict_SetItem(m, i, iI, iJ)
	a = m.M
	if iK < dP {
		d = p
		c = b
		e = i
		f = dP
		goto a
	}
	bb = 0
	ai = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[86])))
	iM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	iN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[29])))
	iO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	u = Fn3931(m, ai+729648, iL, bb, iM, iN, iO)
	a = m.M
	if u == bb {
		d = p
		c = b
		e = i
		f = bb
		goto a
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	if aj == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G9
	iS = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[88])))
	if iQ != iR {
		goto aK
	}
	iT = m.Env.PyDict_SetItem(m, b, dQ, u)
	a = m.M
	dR = iT
aL:
	dS = 0
	if dS <= dR {
		goto aM
	}
	d = p
	c = b
	e = dS
	f = u
	goto a
aK:
	iU = m.Env.PyObject_SetItem(m, b, dQ, u)
	a = m.M
	dR = iU
	goto aL
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	dV = 70
	bc = 0
	ak = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[89])))
	iW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	iX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[29])))
	iY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	x = Fn3931(m, ak+729664, iV, bc, iW, iX, iY)
	a = m.M
	if x == bc {
		l = dV
		n = b
		o = bc
		goto c
	}
	iZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i1 = m.G9
	i2 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[50])))
	if i0 != i1 {
		goto aN
	}
	i3 = m.Env.PyDict_SetItem(m, b, dW, x)
	a = m.M
	dX = i3
aO:
	dY = 0
	if dX < dY {
		d = dV
		c = b
		e = dY
		f = x
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	d1 = 73
	bd = 0
	al = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[91])))
	i6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[58])))
	i7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[29])))
	i8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[92])))
	y = Fn3931(m, al+729680, i5, bd, i6, i7, i8)
	a = m.M
	if y == bd {
		l = d1
		n = b
		o = bd
		goto c
	}
	i9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jb = m.G9
	jc = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[93])))
	if ja != jb {
		goto aP
	}
	jd = m.Env.PyDict_SetItem(m, b, d2, y)
	a = m.M
	d3 = jd
aQ:
	d4 = 0
	if d3 < d4 {
		d = d1
		c = b
		e = d4
		f = y
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	d7 = 93
	be = 0
	am = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[94])))
	jg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[58])))
	jh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[29])))
	ji = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[95])))
	z = Fn3931(m, am+729696, jf, be, jg, jh, ji)
	a = m.M
	if z == be {
		l = d7
		n = b
		o = be
		goto c
	}
	jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = m.G9
	jm = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[96])))
	if jk != jl {
		goto aR
	}
	jn = m.Env.PyDict_SetItem(m, b, d8, z)
	a = m.M
	d9 = jn
aS:
	ea = 0
	if d9 < ea {
		d = d7
		c = b
		e = ea
		f = z
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	ed = 113
	bf = 0
	an = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	jq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[58])))
	jr = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[29])))
	js = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[98])))
	v = Fn3931(m, an+729712, jp, bf, jq, jr, js)
	a = m.M
	if v == bf {
		l = ed
		n = b
		o = bf
		goto c
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	ju = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bg
	ee = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ee {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ee + 1
aT:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jw = m.G9
	jx = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[100])))
	if jv != jw {
		goto aU
	}
	jy = m.Env.PyDict_SetItem(m, b, ef, v)
	a = m.M
	eg = jy
aV:
	eh = 0
	if eg < eh {
		d = ed
		c = b
		e = eh
		f = v
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	ek = 128
	bh = 0
	ao = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[101])))
	jB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[58])))
	jC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[29])))
	jD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[102])))
	A = Fn3931(m, ao+729728, jA, bh, jB, jC, jD)
	a = m.M
	if A == bh {
		l = ek
		n = b
		o = bh
		goto c
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jG = m.G9
	jH = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[103])))
	if jF != jG {
		goto aW
	}
	jI = m.Env.PyDict_SetItem(m, b, el, A)
	a = m.M
	em = jI
aX:
	en = 0
	if em < en {
		d = ek
		c = b
		e = en
		f = A
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	eq = 131
	bi = 0
	ap = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[104])))
	jL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[58])))
	jM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[29])))
	jN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[105])))
	B = Fn3931(m, ap+729744, jK, bi, jL, jM, jN)
	a = m.M
	if B == bi {
		l = eq
		n = b
		o = bi
		goto c
	}
	jO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jQ = m.G9
	jR = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[106])))
	if jP != jQ {
		goto aY
	}
	jS = m.Env.PyDict_SetItem(m, b, er, B)
	a = m.M
	es = jS
aZ:
	et = 0
	if es < et {
		d = eq
		c = b
		e = et
		f = B
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto I
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	ew = 134
	bj = 0
	aq = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[107])))
	jV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	jW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[29])))
	jX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[108])))
	C = Fn3931(m, aq+729760, jU, bj, jV, jW, jX)
	a = m.M
	if C == bj {
		l = ew
		n = b
		o = bj
		goto c
	}
	jY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j0 = m.G9
	j1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[109])))
	if jZ != j0 {
		goto a0
	}
	j2 = m.Env.PyDict_SetItem(m, b, ex, C)
	a = m.M
	ey = j2
a1:
	ez = 0
	if ey < ez {
		d = ew
		c = b
		e = ez
		f = C
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	eC = 140
	bk = 0
	ar = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[110])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[111])))
	D = Fn3931(m, ar+729776, j4, bk, j5, j6, j7)
	a = m.M
	if D == bk {
		l = eC
		n = b
		o = bk
		goto c
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ka = m.G9
	kb = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[112])))
	if j9 != ka {
		goto a2
	}
	kc = m.Env.PyDict_SetItem(m, b, eD, D)
	a = m.M
	eE = kc
a3:
	eF = 0
	if eE < eF {
		d = eC
		c = b
		e = eF
		f = D
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	eI = 146
	bl = 0
	as = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[113])))
	kf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	kg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[29])))
	kh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	E = Fn3931(m, as+729792, ke, bl, kf, kg, kh)
	a = m.M
	if E == bl {
		l = eI
		n = b
		o = bl
		goto c
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kk = m.G9
	kl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[115])))
	if kj != kk {
		goto a4
	}
	km = m.Env.PyDict_SetItem(m, b, eJ, E)
	a = m.M
	eK = km
a5:
	eL = 0
	if eK < eL {
		d = eI
		c = b
		e = eL
		f = E
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto L
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	eO = 153
	bm = 0
	at = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[116])))
	kp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	kq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[29])))
	kr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[117])))
	F = Fn3931(m, at+729808, ko, bm, kp, kq, kr)
	a = m.M
	if F == bm {
		l = eO
		n = b
		o = bm
		goto c
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ku = m.G9
	kv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[118])))
	if kt != ku {
		goto a6
	}
	kw = m.Env.PyDict_SetItem(m, b, eP, F)
	a = m.M
	eQ = kw
a7:
	eR = 0
	if eQ < eR {
		d = eO
		c = b
		e = eR
		f = F
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto M
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	eU = 156
	bn = 0
	au = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[119])))
	kz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[58])))
	kA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[29])))
	kB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120])))
	G = Fn3931(m, au+729824, ky, bn, kz, kA, kB)
	a = m.M
	if G == bn {
		l = eU
		n = b
		o = bn
		goto c
	}
	kC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kE = m.G9
	kF = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[121])))
	if kD != kE {
		goto a8
	}
	kG = m.Env.PyDict_SetItem(m, b, eV, G)
	a = m.M
	eW = kG
a9:
	eX = 0
	if eW < eX {
		d = eU
		c = b
		e = eX
		f = G
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eY {
		goto N
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eZ
	if eZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	e0 = 174
	bo = 0
	av = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[122])))
	kJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[58])))
	kK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[29])))
	kL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[123])))
	H = Fn3931(m, av+729840, kI, bo, kJ, kK, kL)
	a = m.M
	if H == bo {
		l = e0
		n = b
		o = bo
		goto c
	}
	kM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kO = m.G9
	kP = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[124])))
	if kN != kO {
		goto ba
	}
	kQ = m.Env.PyDict_SetItem(m, b, e1, H)
	a = m.M
	e2 = kQ
bb:
	e3 = 0
	if e2 < e3 {
		d = e0
		c = b
		e = e3
		f = H
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto O
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	e6 = 183
	bp = 0
	aw = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[125])))
	kT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[58])))
	kU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[29])))
	kV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	I = Fn3931(m, aw+729856, kS, bp, kT, kU, kV)
	a = m.M
	if I == bp {
		l = e6
		n = b
		o = bp
		goto c
	}
	kW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kY = m.G9
	kZ = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[127])))
	if kX != kY {
		goto bc
	}
	k0 = m.Env.PyDict_SetItem(m, b, e7, I)
	a = m.M
	e8 = k0
bd:
	e9 = 0
	if e8 < e9 {
		d = e6
		c = b
		e = e9
		f = I
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto P
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	fc = 206
	bq = 0
	ax = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[128])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
	k4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[29])))
	k5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[129])))
	J = Fn3931(m, ax+729872, k2, bq, k3, k4, k5)
	a = m.M
	if J == bq {
		l = fc
		n = b
		o = bq
		goto c
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k8 = m.G9
	k9 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[130])))
	if k7 != k8 {
		goto be
	}
	la = m.Env.PyDict_SetItem(m, b, fd, J)
	a = m.M
	fe = la
bf:
	ff = 0
	if fe < ff {
		d = fc
		c = b
		e = ff
		f = J
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto Q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fi = 38
	fj = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[49])))
	ld = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[32])))
	P = Fn3933(m, lc, ld, b)
	a = m.M
	if P == 0 {
		bs = fi
		bt = b
		goto h
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fk = 0
	fl = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[29])))
	lg = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[49])))
	lh = m.Env.PyDict_SetItem(m, lf, lg, P)
	a = m.M
	if lh < fk {
		d = fi
		c = b
		e = fk
		f = P
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		goto R
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	fo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fo {
		goto S
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	if fp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
S:
	fq = 0
	ay = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	lj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[58])))
	lk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[29])))
	ll = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[132])))
	Q = Fn3931(m, ay+729888, li, fq, lj, lk, ll)
	a = m.M
	if Q != 0 {
		goto bg
	}
	g = 1
	h = 220
	goto b
aN:
	i4 = m.Env.PyObject_SetItem(m, b, dW, x)
	a = m.M
	dX = i4
	goto aO
aP:
	je = m.Env.PyObject_SetItem(m, b, d2, y)
	a = m.M
	d3 = je
	goto aQ
aR:
	jo = m.Env.PyObject_SetItem(m, b, d8, z)
	a = m.M
	d9 = jo
	goto aS
aU:
	jz = m.Env.PyObject_SetItem(m, b, ef, v)
	a = m.M
	eg = jz
	goto aV
aW:
	jJ = m.Env.PyObject_SetItem(m, b, el, A)
	a = m.M
	em = jJ
	goto aX
aY:
	jT = m.Env.PyObject_SetItem(m, b, er, B)
	a = m.M
	es = jT
	goto aZ
a0:
	j3 = m.Env.PyObject_SetItem(m, b, ex, C)
	a = m.M
	ey = j3
	goto a1
a2:
	kd = m.Env.PyObject_SetItem(m, b, eD, D)
	a = m.M
	eE = kd
	goto a3
a4:
	kn = m.Env.PyObject_SetItem(m, b, eJ, E)
	a = m.M
	eK = kn
	goto a5
a6:
	kx = m.Env.PyObject_SetItem(m, b, eP, F)
	a = m.M
	eQ = kx
	goto a7
a8:
	kH = m.Env.PyObject_SetItem(m, b, eV, G)
	a = m.M
	eW = kH
	goto a9
ba:
	kR = m.Env.PyObject_SetItem(m, b, e1, H)
	a = m.M
	e2 = kR
	goto bb
bc:
	k1 = m.Env.PyObject_SetItem(m, b, e7, I)
	a = m.M
	e8 = k1
	goto bd
be:
	lb = m.Env.PyObject_SetItem(m, b, fd, J)
	a = m.M
	fe = lb
	goto bf
bg:
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fr = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[29])))
	lo = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[131])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, Q)
	a = m.M
	if !(0 <= lp) {
		l = 220
		n = Q
		o = fq
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fs {
		goto T
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ft
	if ft != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	fu = 229
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[49])))
	az = Fn3934(m, lr)
	a = m.M
	if az == 0 {
		g = 1
		h = fu
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 0
	aa = Fn3935(m, az, k+52, -2147483648)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto U
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
U:
	if aa == 0 {
		g = 1
		h = fu
		goto b
	}
	br = 0
	fx = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[29])))
	lt = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[133])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, aa)
	a = m.M
	if !(br <= lu) {
		l = 229
		n = aa
		o = br
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[133])))
	K = Fn3934(m, lw)
	a = m.M
	if K == 0 {
		g = 1
		h = 230
		goto b
	}
	lx = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[50])))
	ly = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fB == 0 {
		goto bh
	}
	lz = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, K, fA)
	a = m.M
	R = lz
bi:
	if R != 0 {
		goto bj
	}
	l = 230
	n = K
	o = br
	goto c
bh:
	lA = m.Env.PyObject_GetAttr(m, K, fA)
	a = m.M
	R = lA
	goto bi
bj:
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	fE = 0
	fF = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[29])))
	lC = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[50])))
	lD = m.Env.PyDict_SetItem(m, lB, lC, R)
	a = m.M
	if !(fE <= lD) {
		aA = 230
		aB = R
		aC = fE
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto d
	}
	fI = 0
	fJ = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[29])))
	lF = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[134])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, ab)
	a = m.M
	if !(fI <= lG) {
		aA = 1
		aB = ab
		aC = fI
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto e
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
ac:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO != 0 {
		goto e
	}
	lP = m.G1
	lQ = m.G3
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	m.Env.PyErr_SetString(m, lR, lP+67521)
	a = m.M
	goto e
ae:
	f2 = 0
	goto af
}
func Fn4356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kq = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 78734
	he = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	cg = T + 4913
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
	ci = T + 21592
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, T+102398, c)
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
	Fn4278(m, cr+73322, 17, cr+752)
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[138])))
	e = Fn4266(m, S, hj)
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
	Fn4278(m, gv+73322, aU, gv+752)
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
	hc = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[139])))
	S = Fn4265(m, hd, c+64, 1)
	a = m.M
	if S != 0 {
		goto aI
	}
	cf = m.G1
	Fn4278(m, cf+73322, 19, cf+752)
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
	gR = Fn4357(m, l3, l1+l2<<2, c+64, c+96, l2, a5, gQ+78734)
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
	gW = m.G24
	bM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < bM {
		goto aS
	}
	gX = m.G24
	*(*int32)(unsafe.Add(a, uint32(gX))) = bM + 1
aS:
	bN = m.G24
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bN
	bd = bN
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bO != 0 {
		be = bO
		goto aT
	}
	gY = m.G24
	bP = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < bP {
		goto aU
	}
	gZ = m.G24
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bP + 1
aU:
	bQ = m.G24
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av + 78734
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = av + 5666
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av + 102944
	g1 = m.G15
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, av+102398, c+32)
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
	g8 = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < b8 {
		goto a6
	}
	g9 = m.G24
	*(*int32)(unsafe.Add(a, uint32(g9))) = b8 + 1
a6:
	b9 = m.G24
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
	ha = m.G24
	ca = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < ca {
		goto a7
	}
	hb = m.G24
	*(*int32)(unsafe.Add(a, uint32(hb))) = ca + 1
a7:
	cb = m.G24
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
	cg = T + 5666
	goto aD
aE:
	ch = 1
	goto aF
aG:
	ci = T + 102944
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
	hm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[140])))
	bn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[172])))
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
	cF = Fn4270(m, aa, cD, cE)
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
	cM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[143])))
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
	Fn4278(m, gm+73322, C, gm+752)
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
	ho = m.G17
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cx, hp)
	a = m.M
	if hq == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cy = Fn4287(m, bn)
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
	db = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[145])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[140])))
	bq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[141])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[142])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[144])))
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
	hE = m.G17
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
	cX = Fn4287(m, bq)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[143])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[144])))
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
	h4 = m.G23
	if p == h4 {
		goto ad
	}
	h5 = m.G24
	if p == h5 {
		goto ad
	}
	h6 = m.G5
	if p != h6 {
		goto bD
	}
ad:
	h7 = m.G23
	dh = base.B2i32(p == h7)
bE:
	h8 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[146])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[148])))
	dr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[149])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[147])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[150])))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[151])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[145])))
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
	it = m.G23
	if n == it {
		goto af
	}
	iu = m.G24
	if n == iu {
		goto af
	}
	iv = m.G5
	if n != iv {
		goto bT
	}
af:
	iw = m.G23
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
	dG = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[151])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[152])))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[153])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[173])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[151])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[154])))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iL)+76))
	if dX == 0 {
		goto b4
	}
	iM = m.G24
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
	iO = m.G24
	iP = m.Env.PyObject_SetAttr(m, b, dW, iO)
	a = m.M
	dY = iP
	goto b5
b6:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[155])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[156])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[157])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[158])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[159])))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[160])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[161])))
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[162])))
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
	G = Fn4270(m, F, aH, aI)
	a = m.M
	Fn4257(m, ae)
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
	ev = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[163])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[164])))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[165])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[166])))
	eJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[167])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[147])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[168])))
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
	I = Fn4270(m, H, aJ, aK)
	a = m.M
	Fn4257(m, ah)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[169])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[170])))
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
	jt = m.G23
	if j == jt {
		goto am
	}
	ju = m.G24
	if j == ju {
		goto am
	}
	jv = m.G5
	if j != jv {
		goto cL
	}
am:
	jw = m.G23
	fc = base.B2i32(j == jw)
cM:
	if fc != 0 {
		goto cN
	}
	jx = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[147])))
	fd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fd {
		aL = bv
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd + 1
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[147])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[174])))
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
	jA = m.G23
	if j != jA {
		i = j
		goto d
	}
	jB = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[171])))
	fg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fg {
		aM = bw
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fg + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[171])))
	aM = jD
cS:
	jE = m.G23
	fh = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < fh {
		i = aM
		goto d
	}
	jF = m.G23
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
	jK = m.G23
	if i == jK {
		goto ao
	}
	jL = m.G24
	if i == jL {
		goto ao
	}
	jM = m.G5
	if i != jM {
		goto cT
	}
ao:
	jN = m.G23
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
	Fn4278(m, gl+73322, gi, gl+752)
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
	K = Fn4270(m, J, aN, aO)
	a = m.M
	Fn4257(m, ak)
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
	fy = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[175])))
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
	fE = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[151])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[176])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[151])))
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
	fO = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[151])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[177])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[178])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[151])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[179])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[151])))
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
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, hQ, b, c, cA, cB, d, cC, cD, hR, bL, bM, cE, cF, cG, hS int32
	var hT, F, cH, cI, cJ, cK, cL, cM, cN, cO, bc, cP, o, aN, hU, bd int32
	var hV, cQ, cR, be, hW, hX, hY, cS, cT, hZ, h0, cU, h1, h2, bf, cV int32
	var cW, cX, cY, cZ, c0, e, h3, c1, R, h4, h5, h6, c2, c3, c4, c5 int32
	var bg, bN, h7, h8, h9, c6, c7, ia, ib, G, c8, c9, bO, ic, da, id int32
	var db, ie, ig, H, dc, dd, de, ih, bP, ii, aO, df, dg, ij, ik, il int32
	var dh, bQ, di, dj, af, im, in, io, dk, dl, dm, bh, bR, ip, iq, ir int32
	var dn, do, is, it, I, dp, dq, dr, ds, iu, dt, iv, du, iw, ix, s int32
	var dv, dw, dx, dy, iy, bS, iz, aP, dz, dA, iA, iB, iC, dB, z, dC int32
	var dD, iD, iE, dE, aw, dF, dG, bT, iF, iG, bU, bV, dH, dI, dJ, dK int32
	var ag, dL, ax, dM, iH, iI, ah, dN, iJ, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, bW, dX, dY, dZ, aQ, iK, iL, iM, bi, bX, d0, d1, d2, d3 int32
	var aR, d4, d5, d6, bj, bk, d7, d8, bY, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ai, iN, iO, iP, ei, ej, ek, bl, bZ, iQ, iR, iS, el, em int32
	var iT, iU, J, en, eo, ep, iV, eq, iW, er, iX, iY, t, es, et, eu int32
	var A, iZ, ev, b0, b1, i0, i1, ew, i2, i3, i4, i5, ex, bm, ey, ez int32
	var eA, eB, eC, eD, aS, aT, aU, aV, eE, S, i6, i7, bn, b2, eF, eG int32
	var eH, eI, aj, eJ, aW, eK, i8, i9, ak, eL, ay, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, az, ja, jb, jc, aA, aX, eV, eW, b3, b4, eX, eY int32
	var T, al, bo, bp, bq, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, b5, fb, p, jd, fc, je, fd, jf, jg, u, fe, ff, jh, ji, fg int32
	var fh, fi, br, jj, fj, w, b6, fk, fl, fm, x, y, jk, jl, fn, aB int32
	var jm, b7, fo, b8, fp, b9, fq, jn, ca, cb, fr, fs, jo, jp, jq, ft int32
	var fu, fv, fw, fx, fy, fz, jr, fA, js, fB, jt, ju, fC, fD, fE, fF int32
	var q, fG, fH, jv, fI, jw, fJ, jx, jy, r, bs, aY, jz, fK, jA, jB int32
	var jC, fL, jD, jE, fM, jF, fN, fO, fP, fQ, am, cc, fR, jG, jH, cd int32
	var ce, fS, fT, jI, bt, bu, aZ, cf, cg, K, fU, fV, fW, fX, ch, B int32
	var C, jJ, D, fY, fZ, f0, E, f1, f2, jK, jL, f3, ci, f4, f5, jM int32
	var f6, jN, f7, jO, jP, f8, f9, ga, gb, gc, gd, ge, a0, jQ, jR, gf int32
	var cj, a1, jS, gg, gh, gi, gj, bv, bw, gk, gl, an, gm, ck, gn, gp int32
	var gq, gr, bx, by, bz, g, gs, jT, jU, gt, gu, cl, gv, jV, gw, cm int32
	var gx, gy, a2, jW, jX, jY, jZ, cn, gz, gA, j0, j1, j2, co, gB, cp int32
	var gC, gD, gE, v, gF, gG, j3, cq, cr, gH, gI, j4, j5, gJ, gK, gL int32
	var L, gM, gN, gO, N, gP, gQ, j6, j7, gR, gS, bA, j8, j9, gT, cs int32
	var gU, O, ka, ct, kb, kc, gV, gW, gX, gY, gZ, g0, kd, g1, g2, ke int32
	var kf, kg, U, V, a3, a4, a5, a6, g3, g4, a7, ao, a8, g5, g6, g7 int32
	var aC, aD, aE, aF, aG, g8, g9, ha, hb, hc, hd, he, W, X, Y, Z int32
	var hf, hg, hh, ap, aq, ar, as, hi, bB, cu, cv, cw, cx, cy, hj, hk int32
	var hl, cz, bC, bD, bE, bF, bG, hm, hn, aa, ab, ac, ad, ho, hp, f int32
	var h, i, j, k, l, n, bH, hq, hr, hs, at, aH, aI, P, Q, aJ int32
	var aK, bI, ht, hu, hv, hw, hx, hy, hz, aL, a9, ba, bb, aM, hA, hB int32
	var bJ, hC, hD, hE, hF, hG, hH, hI, hJ, hK, bK, kh, ki, kj, hL, hM int32
	var hN, hO, hP, au, av int32
	var kk int64
	_, _, _, _, _, _ = hY, jC, jZ, j2, kg, kj
	ae = 0
	hQ = m.G0
	b = hQ - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == ae {
		au = b
		av = ae
		goto g
	}
	cA = 1
	if cA < l2 {
		goto a5
	}
	cB = cA
a6:
	d = m.Env.PyTuple_FromArray(m, l1+4, cB+-1)
	a = m.M
	if d != 0 {
		goto a7
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		au = b
		av = ae
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD == 0 {
		hI = b
		hJ = ae
		hK = c
		goto O
	}
	au = b
	av = ae
g:
	m.G0 = au + 144
	return av
b:
	hL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hL {
		goto P
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hM
	if hM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hN {
		goto Q
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hO
	if hO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	hP = m.G1
	Fn5790(m, hP+73794, 407, hP+1713)
	a = m.M
	au = b
	av = ae
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK + 102944
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, bK+102398, b+96)
	a = m.M
	goto b
O:
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
	au = hI
	av = hJ
	goto g
a7:
	hR = m.G1
	kk = *(*int64)(unsafe.Add(a, uint32(hR)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kk
	if l3 == 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto b
	}
	if bL == 0 {
		goto S
	}
	if l2 == 0 {
		goto a8
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cE + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
a8:
	cF = 1
	if l2 < cF {
		goto ba
	}
	cG = cF
bb:
	hS = m.G1
	hT = Fn5908(m, l3, l1+l2<<2, b+120, c, b+116, cG, bL, hS+78734, 1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hT < 0 {
		goto bc
	}
	if 0 < l2 {
		o = F
		goto r
	}
	cH = (1 - l2) & 7
	if cH == 0 {
		cM = l2
		goto bd
	}
	cI = l2
	cJ = cH
be:
	if F == 0 {
		goto R
	}
	cK = cI + 1
	cL = cJ + -1
	if cL != 0 {
		cI = cK
		cJ = cL
		goto be
	}
	cM = cK
bd:
	if uint32(l2+6) < 7 {
		o = F
		goto r
	}
	cN = cM + -1
bf:
	if F == 0 {
		goto R
	}
	cO = cN + 8
	if cO != 0 {
		cN = cO
		goto bf
	}
	o = F
r:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	hU = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[181])))
	if hV == aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	cQ = 412
	if bd != -1 {
		goto bg
	}
	cR = 0
	f = b
	h = c
	i = d
	j = aN
	k = cR
	l = cQ
	n = cR
a:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if bH == 0 {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hq {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hr
	if hr != 0 {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	at = f
	aH = h
	aI = i
	P = j
	Q = k
	aJ = l
	aK = n
h:
	bI = *(*int32)(unsafe.Add(a, uint32(at)+132))
	if bI == 0 {
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ht {
		goto s
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hu
	if hu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
s:
	if P == 0 {
		goto t
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hv {
		goto t
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hw
	if hw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	if Q == 0 {
		goto u
	}
	hx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hx {
		goto u
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hy
	if hy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	hz = m.G1
	Fn5790(m, hz+73794, aJ, hz+1713)
	a = m.M
	aL = at
	a9 = 0
	ba = aH
	bb = aI
	aM = aK
U:
	if aM == 0 {
		goto v
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hA {
		goto v
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hB
	if hB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)+116))
	if bJ == 0 {
		goto w
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hC {
		goto w
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hD
	if hD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
w:
	hE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hE {
		goto V
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hF
	if hF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
V:
	hG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hG {
		au = aL
		av = a9
		goto g
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hH
	if hH != 0 {
		au = aL
		av = a9
		goto g
	}
	hI = aL
	hJ = a9
	hK = ba
	goto O
a5:
	cB = l2
	goto a6
W:
	at = b
	aH = c
	aI = d
	P = hs
	Q = 0
	aJ = 417
	aK = e
	goto h
x:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(h3)+84))
	if c1&268435456 == 0 {
		goto bh
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	if R != 0 {
		goto bi
	}
	h4 = m.G1
	h5 = m.G6
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	m.Env.PyErr_SetString(m, h6, h4+42410)
	a = m.M
	c2 = 0
	at = b
	aH = c
	aI = d
	P = c2
	Q = c2
	aJ = 417
	aK = e
	goto h
X:
	c0 = 0
	f = b
	h = c
	i = d
	j = c0
	k = cY
	l = cZ
	n = c0
	goto a
T:
	if bd == 0 {
		goto bj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cV {
		e = bf
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cV + 1
	e = bf
	goto x
bg:
	if bd < 2 {
		goto T
	}
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[182])))
	cU = 0
	h1 = m.G44
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	Fn5824(m, h2, h0, cU)
	a = m.M
	cY = cU
	cZ = cQ
	goto X
bc:
	if F == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 102944
	hW = m.G15
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, be+102398, b)
	a = m.M
	goto b
S:
	if l2 < 1 {
		goto bk
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	o = bc
	goto r
ba:
	cG = l2
	goto bb
bj:
	cW = 0
	cX = m.Env.PyList_New(m, cW)
	a = m.M
	if cX != 0 {
		e = cX
		goto x
	}
	cY = cW
	cZ = 414
	goto X
i:
	if aa == 0 {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ho {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hp
	if hp != 0 {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = b
	h = c
	i = d
	j = ab
	k = ac
	l = ad
	n = e
	goto a
Y:
	hm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hm {
		aa = bC
		ab = bE
		ac = bF
		ad = bG
		goto i
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hn
	if hn != 0 {
		aa = bC
		ab = bE
		ac = bF
		ad = bG
		goto i
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aa = bC
	ab = bE
	ac = bF
	ad = bG
	goto i
Z:
	cz = 0
	bC = cz
	bD = hl
	bE = cz
	bF = cz
	bG = 417
	goto Y
aa:
	hj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	if cv == 0 {
		aa = cu
		ab = cw
		ac = cx
		ad = cy
		goto i
	}
	bC = cu
	bD = cv
	bE = cw
	bF = cx
	bG = cy
	goto Y
c:
	hi = 0
	bB = ap
	cu = hi
	cv = hi
	cw = aq
	cx = ar
	cy = as
	goto aa
ac:
	hh = 0
	ap = hf
	aq = hh
	ar = hh
	as = hg
	goto c
d:
	if W == 0 {
		f = b
		h = c
		i = d
		j = X
		k = Y
		l = Z
		n = e
		goto a
	}
	ap = W
	aq = X
	ar = Y
	as = Z
	goto c
ad:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	W = ha
	X = hc
	Y = hd
	Z = he
	goto d
j:
	g8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g8 {
		W = aC
		X = aE
		Y = aF
		Z = aG
		goto d
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g9
	if g9 != 0 {
		W = aC
		X = aE
		Y = aF
		Z = aG
		goto d
	}
	ha = aC
	hb = aD
	hc = aE
	hd = aF
	he = aG
	goto ad
e:
	fb = 0
	p = m.Env.PyList_New(m, fb)
	a = m.M
	if p != 0 {
		goto bm
	}
	f = b
	h = c
	i = d
	j = 0
	k = fb
	l = 422
	n = e
	goto a
y:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto e
ae:
	i6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i7 = m.G28
	if i6 == i7 {
		goto bn
	}
	aj = 0
	eJ = b + 124
	aW = S
	eK = -2147483647
bo:
	i8 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	i9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[183])))
	if ak == 0 {
		eT = aj
		goto bp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eL + 1
bq:
	ay = m.Env.PyObject_Vectorcall(m, aW, eJ, eK, ak)
	a = m.M
	if aj == 0 {
		goto z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eM {
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eN
	if eN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	eO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eO {
		goto af
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eP
	if eP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eQ {
		goto ag
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eR
	if eR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	if ay != 0 {
		goto br
	}
	eT = eS
bp:
	eU = 0
	aa = eT
	ab = eU
	ac = eU
	ad = 417
	goto i
bh:
	if c1&134217728 == 0 {
		goto bs
	}
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 0 {
		goto bt
	}
	im = m.G1
	in = m.G6
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetString(m, io, im+42410)
	a = m.M
	ef = dj
bu:
	f = b
	h = c
	i = d
	j = 0
	k = ef
	l = 419
	n = e
	goto a
bi:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c3 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c4 = b + 124
	c5 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[184])))
	bN = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[185])))
	if bN != h7 {
		goto bw
	}
	c6 = 24
bx:
	c7 = *(*int32)(unsafe.Add(a, uint32(bg+c6)))
	if c7 == 0 {
		goto ah
	}
	ia = m.T0[c7].(func(*base.Module, int32, int32, int32, int32) int32)(m, bg, c4, -2147483646, 0)
	a = m.M
	G = ia
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	if G == bO {
		hs = bO
		goto W
	}
	ic = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[186])))
	id = *(*int32)(unsafe.Add(a, uint32(G)+4))
	db = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if db == 0 {
		goto bz
	}
	ie = m.T0[db].(func(*base.Module, int32, int32) int32)(m, G, da)
	a = m.M
	H = ie
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	if H == 0 {
		hl = G
		goto Z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	de = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[187])))
	bP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[188])))
	ii = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bP, ii)
	a = m.M
	if aO == 0 {
		goto bB
	}
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	S = aO
	goto ae
ah:
	ib = m.Env.PyObject_VectorcallDict(m, bg, c4, int32(-2147483646), int32(0))
	a = m.M
	G = ib
	goto by
bw:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+85)))
	if h8&8 == 0 {
		goto ah
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	c6 = h9
	goto bx
bz:
	ig = m.Env.PyObject_GetAttr(m, G, da)
	a = m.M
	H = ig
	goto bA
bB:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ak
	}
	ij = m.G17
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dg, ik)
	a = m.M
	if il != 0 {
		goto bD
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = dh
bE:
	f = b
	h = c
	i = d
	j = 0
	k = di
	l = 417
	n = e
	goto a
ak:
	bQ = Fn5793(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	if bQ != 0 {
		S = bQ
		goto ae
	}
	di = 0
	goto bE
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
al:
	eE = 0
	ap = s
	aq = eE
	ar = eE
	as = 419
	goto c
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 0 {
		goto bF
	}
	iN = m.G1
	iO = m.G6
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.Env.PyErr_SetString(m, iP, iN+42410)
	a = m.M
	f = b
	h = c
	i = d
	j = aN
	k = 0
	l = 421
	n = e
	goto a
bG:
	eg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eg {
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eh
	if eh == 0 {
		b5 = bj
		goto y
	}
	goto e
bt:
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dk + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dl = b + 124
	dm = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[184])))
	bR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[185])))
	if bR != ip {
		goto bI
	}
	dn = 24
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(bh+dn)))
	if do == 0 {
		goto am
	}
	is = m.T0[do].(func(*base.Module, int32, int32, int32, int32) int32)(m, bh, dl, -2147483646, 0)
	a = m.M
	I = is
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	dr = 0
	ds = 419
	if I != 0 {
		goto bL
	}
	f = b
	h = c
	i = d
	j = 0
	k = dr
	l = ds
	n = e
	goto a
am:
	it = m.Env.PyObject_VectorcallDict(m, bh, dl, int32(-2147483646), int32(0))
	a = m.M
	I = it
	goto bK
bI:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+85)))
	if iq&8 == 0 {
		goto am
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	dn = ir
	goto bJ
bL:
	iu = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[186])))
	iv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if du == 0 {
		goto bM
	}
	iw = m.T0[du].(func(*base.Module, int32, int32) int32)(m, I, dt)
	a = m.M
	s = iw
bN:
	if s != 0 {
		goto bO
	}
	f = b
	h = c
	i = d
	j = 0
	k = dr
	l = ds
	n = e
	goto a
bM:
	ix = m.Env.PyObject_GetAttr(m, I, dt)
	a = m.M
	s = ix
	goto bN
bO:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dx
	dy = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[187])))
	bS = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[188])))
	iz = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bS, iz)
	a = m.M
	if aP == dx {
		goto bP
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dz {
		z = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dz + 1
	z = aP
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dC + 1
bQ:
	dD = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	dE = 0
	aw = m.Env.PyObject_VectorcallMethod(m, iE, b+120, int32(-2147483646), dE)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	bT = 419
	if aw == 0 {
		ap = s
		aq = z
		ar = dE
		as = bT
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iG = m.G28
	if iF == iG {
		goto bR
	}
	ag = 0
	dL = b + 124
	ax = z
	dM = -2147483647
bS:
	iH = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	iI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[183])))
	if ah == 0 {
		dX = aw
		dY = ag
		dZ = ax
		goto bT
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dN {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dN + 1
bU:
	iJ = m.Env.PyObject_Vectorcall(m, ax, dL, dM, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iJ
	if ag == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dO {
		goto A
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP
	if dP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	dS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto at
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dW != 0 {
		goto bV
	}
	bW = 0
	dX = bW
	dY = bW
	dZ = bW
bT:
	bB = s
	cu = dX
	cv = dY
	cw = dZ
	cx = 0
	cy = bT
	goto aa
bP:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bW
	}
	iA = m.G17
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dA, iB)
	a = m.M
	if iC == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dB = Fn5793(m, bS)
	a = m.M
	if dB == 0 {
		goto al
	}
	z = dB
	goto ap
bR:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dH {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dH + 1
bX:
	dI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dI {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dI + 1
bY:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto au
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dK
	if dK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	ag = bV
	dL = b + 120
	ax = bU
	dM = 2
	goto bS
bV:
	aQ = m.Env.PyDict_Copy(m, c)
	a = m.M
	if aQ == 0 {
		hf = s
		hg = bT
		goto ac
	}
	iK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iL = m.G28
	if iK == iL {
		goto bZ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aR = s
	d4 = iM
	d5 = b + 124
	d6 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	bj = m.Env.PyObject_VectorcallDict(m, aR, d5, d6, aQ)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bk == 0 {
		goto B
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d7 {
		goto B
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d8
	if d8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d9 {
		goto av
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ea
	if ea != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ed {
		goto ax
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee
	if ee != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	if bj != 0 {
		goto bG
	}
	ef = 0
	goto bu
bZ:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d0 + 1
b1:
	d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d1 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d1 + 1
b2:
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto ay
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d3
	if d3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	aR = bX
	d4 = bi
	d5 = b + 120
	d6 = 2
	goto b0
bF:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ei {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ei + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ej = b + 124
	ek = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[184])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[185])))
	if bZ != iQ {
		goto b4
	}
	el = 24
b5:
	em = *(*int32)(unsafe.Add(a, uint32(bl+el)))
	if em == 0 {
		goto az
	}
	iT = m.T0[em].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, ej, -2147483646, 0)
	a = m.M
	J = iT
b6:
	en = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aA:
	if J != 0 {
		goto b7
	}
	ep = 0
	f = b
	h = c
	i = d
	j = ep
	k = ep
	l = 421
	n = e
	goto a
az:
	iU = m.Env.PyObject_VectorcallDict(m, bl, ej, int32(-2147483646), int32(0))
	a = m.M
	J = iU
	goto b6
b4:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if iR&8 == 0 {
		goto az
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	el = iS
	goto b5
b7:
	iV = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[186])))
	iW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if er == 0 {
		goto b8
	}
	iX = m.T0[er].(func(*base.Module, int32, int32) int32)(m, J, eq)
	a = m.M
	t = iX
b9:
	if t != 0 {
		goto ca
	}
	es = 0
	aS = es
	aT = J
	aU = es
	aV = 421
k:
	aC = aS
	aD = aT
	aE = aU
	aF = 0
	aG = aV
	goto j
b8:
	iY = m.Env.PyObject_GetAttr(m, J, eq)
	a = m.M
	t = iY
	goto b9
ca:
	et = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	A = m.Env.PyDict_Copy(m, c)
	a = m.M
	if A == 0 {
		f = b
		h = c
		i = d
		j = t
		k = 0
		l = 421
		n = e
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+64))
	if ev == 0 {
		goto cb
	}
	b0 = 421
	b1 = 0
	i0 = m.G1
	i1 = m.Env.Py_EnterRecursiveCall(m, i0+10679)
	a = m.M
	if i1 != 0 {
		aS = b1
		aT = A
		aU = t
		aV = b0
		goto k
	}
	ew = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, t, d, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ew != 0 {
		bm = ew
		goto aC
	}
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 != 0 {
		aS = b1
		aT = A
		aU = t
		aV = b0
		goto k
	}
	i3 = m.G1
	i4 = m.G16
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+42561)
	a = m.M
	aS = b1
	aT = A
	aU = t
	aV = b0
	goto k
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eC {
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eD
	if eD != 0 {
		goto e
	}
	b5 = bm
	goto y
cb:
	ex = m.Env.PyObject_Call(m, t, d, A)
	a = m.M
	if ex != 0 {
		bm = ex
		goto aC
	}
	aS = 0
	aT = A
	aU = t
	aV = 421
	goto k
bn:
	bn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eF {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eF + 1
cc:
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eG + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	aj = b2
	eJ = b + 120
	aW = bn
	eK = 2
	goto bo
br:
	az = m.Env.PyDict_Copy(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	if az == 0 {
		hl = ay
		goto Z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jb = m.G28
	if ja == jb {
		goto ce
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	T = 0
	al = jc
	bo = b + 124
	bp = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	bq = m.Env.PyObject_VectorcallDict(m, al, bo, bp, az)
	a = m.M
	if T == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aH:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	if bq == e8 {
		hs = e5
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e9 {
		goto e
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fa
	if fa != 0 {
		goto e
	}
	b5 = bq
	goto y
ce:
	aA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eV {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eV + 1
cf:
	eW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eW {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	b3 = 2
	b4 = b + 120
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eX {
		T = aX
		al = aA
		bo = b4
		bp = b3
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eY
	if eY != 0 {
		T = aX
		al = aA
		bo = b4
		bp = b3
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	T = aX
	al = aA
	bo = b4
	bp = b3
	goto C
bm:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[191])))
	je = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto ch
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, o, fc)
	a = m.M
	u = jf
ci:
	fe = 422
	if u == 0 {
		hf = p
		hg = fe
		goto ac
	}
	ff = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jh = m.G12
	if ff == jh {
		goto cj
	}
	ji = m.G29
	if ff != ji {
		goto ck
	}
cj:
	fg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fg {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fg + 1
cl:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	w = u
	b6 = fh
cm:
	fk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fk {
		goto aJ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fl
	if fl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	fm = 0
	x = fm
	y = fm
cn:
	if b6 != 0 {
		goto co
	}
	jk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jl = m.G12
	fn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jk != jl {
		goto cp
	}
	if fn <= aB {
		goto l
	}
	jm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(jm+aB<<2)))
	fo = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fo < 1073741824 {
		b9 = b7
		fq = fo
		goto aK
	}
	ca = aB
	cb = b7
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca + 1
	g = cb
cq:
	gs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jT = m.G29
	if gs == jT {
		goto cr
	}
	jU = m.G12
	if gs != jU {
		goto cs
	}
	gt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gt != 2 {
		a2 = gt
		goto aM
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gv {
		gw = gu
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gv + 1
	jV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gw = jV
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gx {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
aN:
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto m
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gE
	if gE == 0 {
		gL = g
		goto aO
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto E
	}
	gM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gM {
		goto E
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gN
	if gN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gO
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == gO {
		goto F
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto F
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gQ
	if gQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j7 = m.G11
	if j6 != j7 {
		goto cv
	}
	gR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gR {
		bA = L
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gR + 1
	bA = L
aP:
	j8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j9 = m.G11
	if j8 != j9 {
		goto cw
	}
	gT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gT {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gT + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	gU = N
cy:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	if O == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = gU
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ka <= ct {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ct + 1
	kb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+ct<<2))) = O
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	x = N
	y = L
	goto cn
ch:
	jg = m.Env.PyObject_GetAttr(m, o, fc)
	a = m.M
	u = jg
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = -1
	fi = 0
	br = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if br == 0 {
		aC = p
		aD = u
		aE = 0
		aF = fi
		aG = 422
		goto j
	}
	jj = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jj)+112))
	if fj != 0 {
		w = br
		b6 = fj
		goto cm
	}
	aC = p
	aD = u
	aE = br
	aF = fi
	aG = 422
	goto j
n:
	if ao == 0 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g5 {
		goto G
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g6
	if g6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	g7 = 422
	if a7 == 0 {
		W = p
		X = w
		Y = a8
		Z = g7
		goto d
	}
	aC = p
	aD = a7
	aE = w
	aF = a8
	aG = g7
	goto j
H:
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g3 {
		a7 = a3
		ao = a4
		a8 = a6
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g4
	if g4 != 0 {
		a7 = a3
		ao = a4
		a8 = a6
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a7 = a3
	ao = a4
	a8 = a6
	goto n
f:
	if y == 0 {
		a7 = U
		ao = x
		a8 = V
		goto n
	}
	a3 = U
	a4 = x
	a5 = y
	a6 = V
	goto H
aR:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gZ {
		goto aS
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g0
	if g0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	kd = Fn5917(m)
	a = m.M
	if kd != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	g1 = m.G1
	if cr != 0 {
		goto cC
	}
	g2 = 21592
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1 + g2
	ke = m.G35
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, g1+44210, b+64)
	a = m.M
cB:
	U = 0
	V = 0
	goto f
cE:
	gX = 0
	a3 = gX
	a4 = N
	a5 = L
	a6 = gX
	goto H
l:
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fu {
		goto aT
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fv
	if fv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	if y == 0 {
		goto I
	}
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto I
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fx
	if fx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if x == 0 {
		goto J
	}
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fy {
		goto J
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fz
	if fz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	jr = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[191])))
	js = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(js)+76))
	if fB == 0 {
		goto cF
	}
	jt = m.T0[fB].(func(*base.Module, int32, int32, int32) int32)(m, o, fA, p)
	a = m.M
	fC = jt
cG:
	fD = 0
	if fC < fD {
		bx = p
		by = fD
		bz = fe
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fE {
		goto aU
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fF
	if fF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aU:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto cH
	}
	fG = 0
	f = b
	h = c
	i = d
	j = fG
	k = fG
	l = 423
	n = e
	goto a
co:
	fr = m.T0[b6].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if fr != 0 {
		g = fr
		goto cq
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto l
	}
	jo = m.G30
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = Fn5825(m, fs, jp)
	a = m.M
	if jq != 0 {
		goto cI
	}
	ft = 0
	U = ft
	V = ft
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(b9))) = fq + 1
	jn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ca = jn
	cb = b9
	goto aL
cp:
	if fn <= aB {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w+16+aB<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fp {
		ca = aB
		cb = b8
		goto aL
	}
	b9 = b8
	fq = fp
	goto aK
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cF:
	ju = m.Env.PyObject_SetAttr(m, o, fA, p)
	a = m.M
	fC = ju
	goto cG
o:
	ap = bx
	aq = 0
	ar = by
	as = bz
	goto c
cH:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fH
	jv = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[192])))
	jw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fJ == fH {
		goto cJ
	}
	jx = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, o, fI)
	a = m.M
	r = jx
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	bs = 0
	aY = 423
	if r == bs {
		bx = q
		by = bs
		bz = aY
		goto o
	}
	jz = m.G5
	if r != jz {
		goto cL
	}
	fK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK + 16104
	jA = m.G4
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, fK+102649, b+80)
	a = m.M
	ap = q
	aq = 0
	ar = bs
	as = aY
	goto c
cJ:
	jy = m.Env.PyObject_GetAttr(m, o, fI)
	a = m.M
	r = jy
	goto cK
cL:
	fL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jD = m.G9
	jE = m.G1
	if fL == jD {
		goto cM
	}
	fM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[193])))
	jF = m.G33
	if fL != jF {
		goto cN
	}
cM:
	fN = m.Env.PyDict_Size(m, r)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	if fO <= 1073741823 {
		goto cO
	}
	aZ = r
	cf = 1
	cg = fN
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	if aZ == 0 {
		bx = q
		by = bs
		bz = aY
		goto o
	}
	K = aZ
	fU = cf
	fV = cg
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		goto aW
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aW:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	B = ch
	C = ch
K:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	jJ = Fn5947(m, K, fV, b+140, b+136, b+132, fU)
	a = m.M
	switch jJ + 1 {
	case 0:
		goto cQ
	case 1:
		goto cR
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto L
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fY {
		goto L
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fZ
	if fZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f0
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == f0 {
		goto M
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f1 {
		goto M
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f2
	if f2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jL = m.G11
	if jK != jL {
		goto cS
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f3 + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	a0 = D
cU:
	jQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jR = m.G11
	if jQ != jR {
		goto cV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	a1 = E
cX:
	jS = m.Env.PyDict_SetItem(m, q, a0, a1)
	a = m.M
	if jS != 0 {
		goto N
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gg {
		goto aX
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gh
	if gh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gi {
		B = E
		C = D
		goto K
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gj
	if gj != 0 {
		B = E
		C = D
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	B = E
	C = D
	goto K
aY:
	K = am
	fU = fQ
	fV = 0
	goto cP
cN:
	if fM == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	fQ = 0
	am = m.Env.PyObject_VectorcallMethod(m, fM, b+120, int32(-2147483647), fQ)
	a = m.M
	if am != 0 {
		goto cZ
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cc
	ap = q
	aq = cc
	ar = cc
	as = aY
	goto c
cO:
	fP = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = fO + fP
	aZ = r
	cf = fP
	cg = fN
	goto aV
p:
	aZ = bt
	cf = 0
	cg = bu
	goto aV
cY:
	jI = m.Env.PyObject_GetIter(m, r)
	a = m.M
	bt = jI
	bu = 0
	goto p
cZ:
	fR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jG = m.G29
	if fR == jG {
		goto aY
	}
	jH = m.G12
	if fR == jH {
		goto aY
	}
	cd = m.Env.PyObject_GetIter(m, am)
	a = m.M
	ce = 0
	fS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fS {
		bt = cd
		bu = ce
		goto p
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fT
	if fT != 0 {
		bt = cd
		bu = ce
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bt = cd
	bu = ce
	goto p
q:
	gm = 423
	ck = 0
	if an == ck {
		W = q
		X = K
		Y = ck
		Z = gm
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gn {
		W = q
		X = K
		Y = ck
		Z = gm
		goto d
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gp
	gq = 423
	gr = 0
	if gp != 0 {
		W = q
		X = K
		Y = gr
		Z = gq
		goto d
	}
	ha = q
	hb = an
	hc = K
	hd = gr
	he = gq
	goto ad
aZ:
	gk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gk {
		an = bv
		goto q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gl
	if gl != 0 {
		an = bv
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	an = bv
	goto q
N:
	bv = E
	bw = D
	goto aZ
cQ:
	if C == 0 {
		an = B
		goto q
	}
	bv = B
	bw = C
	goto aZ
cR:
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	Fn5765(m, C)
	a = m.M
	Fn5765(m, B)
	a = m.M
	jM = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[192])))
	jN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(jN)+76))
	if f7 == 0 {
		goto c0
	}
	jO = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, o, f6, q)
	a = m.M
	f8 = jO
c1:
	f9 = 0
	if f8 < f9 {
		bx = q
		by = f9
		bz = aY
		goto o
	}
	ga = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ga {
		goto a1
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gb
	if gb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a1:
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		aL = b
		a9 = gc
		ba = c
		bb = d
		aM = e
		goto U
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	aL = b
	a9 = ge
	ba = c
	bb = d
	aM = e
	goto U
cS:
	ci = m.Env.PyObject_Str(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if ci != 0 {
		a0 = ci
		goto cU
	}
	goto N
c0:
	jP = m.Env.PyObject_SetAttr(m, o, f6, q)
	a = m.M
	f8 = jP
	goto c1
cV:
	cj = m.Env.PyObject_Str(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	if cj == 0 {
		goto N
	}
	a1 = cj
	goto cX
aO:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	goto m
cs:
	v = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if v != 0 {
		goto c2
	}
	U = g
	V = 0
	goto f
c3:
	co = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	gB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gB {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gB + 1
c4:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	gC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gC + 1
	goto aN
aM:
	if a2 < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jW = m.G1
	jX = m.G35
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_Format(m, jY, jW+102482, b+32)
	a = m.M
	U = g
	V = 0
	goto f
cr:
	gy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gy == 2 {
		goto c3
	}
	a2 = gy
	goto aM
c5:
	cn = 0
	if a2 < cn {
		U = g
		V = cn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	gz = m.G1
	if a2 == 1 {
		goto c6
	}
	gA = 21592
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz + gA
	j0 = m.G35
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_Format(m, j1, gz+44210, b+48)
	a = m.M
	U = g
	V = cn
	goto f
c6:
	gA = 102944
	goto c7
c2:
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gF {
		goto a2
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gG
	if gG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(j3)+112))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	if cr == 0 {
		gY = 0
		goto aR
	}
	gH = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gH
	if gH == 0 {
		gY = 1
		goto aR
	}
	gI = 0
	j4 = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	j5 = Fn5914(m, j4, 2)
	a = m.M
	if j5 < gI {
		U = gI
		V = v
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto m
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	if gK != 0 {
		goto m
	}
	gL = v
	goto aO
a3:
	goto cE
cv:
	gS = m.Env.PyObject_Str(m, L)
	a = m.M
	if gS == 0 {
		goto a3
	}
	bA = gS
	goto aP
cz:
	kc = m.Env.PyList_Append(m, p, O)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gV {
		goto a4
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gW
	if gW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	if kc != 0 {
		goto a3
	}
	goto cA
aQ:
	a3 = bA
	a4 = N
	a5 = L
	a6 = 0
	goto H
cw:
	cs = m.Env.PyObject_Str(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	if cs == 0 {
		goto aQ
	}
	gU = cs
	goto cy
cC:
	g2 = 102944
	goto cD
}
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gs, b, S, gt, aE, bd, be, cg, bf, ch, bg, ci, bh, cj, bi, ck int32
	var bj, cl, bk, cm, bl, cn, bm, co, bn, cp, gu, gv, gw, gx, bo, cq int32
	var gy, gz, bp, cr, gA, gB, bq, cs, gC, gD, ct, gE, gF, gG, gH, cu int32
	var gI, gJ, gK, gL, cv, gM, gN, gO, gP, br, cw, cx, gQ, aF, cy, aG int32
	var gR, bs, gS, bt, cz, bu, cA, bv, cB, bw, cC, bx, cD, by, cE, bz int32
	var cF, bA, cG, bB, cH, bC, cI, gT, gU, bD, cJ, gV, gW, bE, cK, gX int32
	var gY, bF, cL, gZ, g0, cM, g1, g2, g3, g4, cN, g5, g6, g7, g8, cO int32
	var g9, ha, hb, hc, bG, cP, cQ, hd, aH, cR, ag, he, cS, cT, hf, hg int32
	var hh, B, T, cU, cV, u, e, bH, cW, c, K, cX, cY, cZ, hi, hj int32
	var c0, c1, hk, bI, hl, ah, c2, c3, hm, hn, ho, c4, ai, c5, c6, I int32
	var hp, c7, hq, c8, c9, hr, bJ, hs, aj, da, db, ht, hu, hv, hw, hx int32
	var dc, C, hy, dd, hz, de, hA, hB, J, aI, df, hC, hD, bK, bL, dg int32
	var dh, di, dj, ak, U, dk, dl, dm, dn, do, dp, dq, hE, hF, dr, hG int32
	var ds, hH, V, dt, hI, hJ, aJ, al, hK, hL, i, du, O, hM, hN, bM int32
	var bN, hO, hP, f, dv, dw, dx, hQ, dy, dz, dA, am, dB, bO, hR, dC int32
	var bP, aK, dD, hS, hT, hU, hV, g, j, hW, hX, hY, dE, hZ, dF, h0 int32
	var bQ, bR, dG, h1, h2, dH, dI, h3, h4, h5, h6, h7, h8, h9, dJ, dK int32
	var ia, ib, W, dL, ic, id, ie, dM, dN, d, bS, dO, ig, ih, ii, dP int32
	var ij, ik, il, im, dQ, dR, dS, in, io, ip, k, bT, iq, ir, X, dT int32
	var is, it, iu, dU, dV, iv, iw, dW, dX, P, dY, ix, iy, iz, dZ, d0 int32
	var iA, aL, iB, aM, iC, iD, iE, iF, iG, iH, iI, iJ, iK, bU, Q, d1 int32
	var d2, d3, iL, iM, iN, aN, d4, d5, d6, aO, d7, bV, iO, iP, iQ, d8 int32
	var d9, iR, iS, iT, y, ea, eb, ec, ed, ee, ef, iU, bW, iV, an, eg int32
	var eh, iW, iX, iY, ei, L, Y, Z, ej, ek, el, em, h, en, eo, ep int32
	var iZ, eq, er, i0, i1, i2, i3, es, et, i4, i5, aa, eu, i6, i7, i8 int32
	var ev, ew, i9, ex, ey, ez, ja, jb, jc, jd, eA, je, eB, jf, jg, eC int32
	var jh, eD, ji, eE, jj, jk, eF, jl, eG, jm, eH, jn, jo, eI, v, eJ int32
	var jp, jq, eK, eL, eM, bX, eN, aP, jr, eO, t, bY, aQ, w, N, js int32
	var jt, eP, ju, bZ, eQ, b0, eR, b1, eS, b2, eT, eU, jv, jw, jx, eV int32
	var eW, eX, eY, jy, eZ, jz, e0, jA, jB, e1, e2, b3, e3, e4, jC, e5 int32
	var jD, e6, jE, jF, e7, jG, e8, jH, e9, jI, jJ, fa, jK, fb, jL, fc int32
	var jM, jN, fd, jO, fe, jP, ff, jQ, jR, fg, jS, fh, jT, fi, jU, jV int32
	var fj, jW, fk, jX, fl, jY, jZ, fm, j0, fn, j1, fo, j2, j3, fp, j4 int32
	var fq, j5, fr, j6, j7, fs, ft, fu, fv, fw, aR, z, b4, fx, fy, fz int32
	var fA, j8, j9, R, fB, fC, ka, b5, kb, kc, fD, fE, ao, ap, b6, fF int32
	var fG, aq, ar, as, fH, fI, x, at, au, av, aw, D, E, A, F, G int32
	var H, fJ, fK, aS, aT, aU, aV, aW, fL, fM, ax, ay, az, aA, aX, aY int32
	var aZ, a0, fN, fO, a1, a2, a3, l, n, o, p, q, r, s, fP, b7 int32
	var a4, a5, a6, a7, fQ, fR, fS, fT, fU, fV, fW, fX, fY, b8, ab, b9 int32
	var ac, ad, ca, cb, aB, ae, af, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, cc, gb, aC, cd, a8, gc, gd, ge, gf, gg, ce, a9, gh int32
	var gi, gj, gk, ba, kd, ke, kf, bb, cf, bc, gl, gm, gn, gp, gq, gr int32
	var aD, kg, kh, ki, kj, kk int64
	_, _, _ = he, hh, kf
	gs = m.G0
	b = gs - 160
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	S = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gt
	kg = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kk
	if l3 == 0 {
		goto F
	}
	aE = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < aE {
		bb = aE
		goto o
	}
	if bd == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 21592
	he = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cS = ag + 4913
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 2 {
		goto a0
	}
	cT = 10
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, ag+102398, b)
	a = m.M
	bb = 0
o:
	cf = bb
a2:
	bc = *(*int32)(unsafe.Add(a, uint32(b+112+cf)))
	if bc == 0 {
		goto p
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gl {
		goto p
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gm
	if gm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
p:
	gn = cf + 4
	if gn != 40 {
		cf = gn
		goto a2
	}
	gp = m.G1
	Fn6563(m, gp+77455, 16, gp+1239)
	a = m.M
	gq = b
	gr = 0
a3:
	m.G0 = gq + 160
	return gr
Q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba + 21592
	kd = m.G15
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, ba+102398, b+32)
	a = m.M
	bb = aE
	goto o
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cX + 1
a4:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
a5:
	cZ = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[200])))
	c0 = m.Env.PySequence_Contains(m, K, hj)
	a = m.M
	if cZ <= c0 {
		goto a6
	}
	cc = 28
R:
	gb = m.G1
	Fn6563(m, gb+77455, cc, gb+1239)
	a = m.M
	aC = e
	cd = b
	a8 = K
	gc = cZ
a7:
	gd = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gd {
		goto S
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ge
	if ge != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
S:
	if aC == 0 {
		goto q
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gf {
		goto q
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gg
	if gg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	ce = 0
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(cd+112+ce)))
	if a9 == 0 {
		goto r
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gh {
		goto r
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gi
	if gi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	gj = ce + 4
	if gj != 40 {
		ce = gj
		goto a8
	}
	gq = cd
	gr = gc
	goto a3
F:
	switch l2 + -2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto a9
	default:
		goto aX
	}
G:
	gu = m.G1
	gv = Fn6663(m, l3, l1+l2<<2, b+64, b+112, l2, bd, gu+78734)
	a = m.M
	if gv < 0 {
		bb = aE
		goto o
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gw != 0 {
		goto ba
	}
	gx = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[201])))
	cq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
ba:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gy != 0 {
		goto bc
	}
	gz = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[202])))
	cr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cr {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cr + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
bc:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gA != 0 {
		goto be
	}
	gB = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[201])))
	cs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cs {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cs + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
be:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gC != 0 {
		goto bg
	}
	gD = m.G24
	ct = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ct {
		goto bh
	}
	gE = m.G24
	*(*int32)(unsafe.Add(a, uint32(gE))) = ct + 1
bh:
	gF = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gF
bg:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gG != 0 {
		goto bi
	}
	gH = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < cu {
		goto bj
	}
	gI = m.G5
	*(*int32)(unsafe.Add(a, uint32(gI))) = cu + 1
bj:
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gJ
bi:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gK != 0 {
		goto bk
	}
	gL = m.G24
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bl
	}
	gM = m.G24
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bl:
	gN = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gN
bk:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gO != 0 {
		goto bm
	}
	gP = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[201])))
	cw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cw + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cx != 0 {
		aG = cx
		goto bo
	}
	gQ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[203])))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	aG = aF
bo:
	if 1 < uint32(l2) {
		B = aG
		goto e
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gR == 0 {
		gk = l2
		goto Q
	}
	bs = l2 + 1
	if bs == 2 {
		B = aG
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b+112+bs<<2)))
	if gS == 0 {
		gk = bs
		goto Q
	}
	B = aG
	goto e
H:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	goto G
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < co {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = co + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	goto H
J:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cn + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	goto I
K:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cm {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cm + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	goto J
L:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cl {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cl + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	goto K
M:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ck {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ck + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	goto L
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cj + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	goto M
O:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ci {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ci + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	goto N
P:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ch {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ch + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	goto O
aW:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cg {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cg + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	goto P
T:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cH + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cI + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	gT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gT != 0 {
		goto bC
	}
	gU = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[201])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cJ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cJ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
bC:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gV != 0 {
		goto bE
	}
	gW = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[202])))
	cK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cK + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
bE:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gX != 0 {
		goto bG
	}
	gY = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[201])))
	cL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cL + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
bG:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gZ != 0 {
		goto bI
	}
	g0 = m.G24
	cM = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < cM {
		goto bJ
	}
	g1 = m.G24
	*(*int32)(unsafe.Add(a, uint32(g1))) = cM + 1
bJ:
	g2 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g2
bI:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g3 != 0 {
		goto bK
	}
	g4 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < cN {
		goto bL
	}
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = cN + 1
bL:
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g6
bK:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g7 != 0 {
		goto bM
	}
	g8 = m.G24
	cO = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < cO {
		goto bN
	}
	g9 = m.G24
	*(*int32)(unsafe.Add(a, uint32(g9))) = cO + 1
bN:
	ha = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ha
bM:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hb != 0 {
		goto bO
	}
	hc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[201])))
	cP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cP + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
bO:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cQ != 0 {
		B = cQ
		goto e
	}
	hd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[203])))
	cR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cR + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	B = aH
	goto e
U:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cG {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cG + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	goto T
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cF + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	goto U
W:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cE {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cE + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	goto V
X:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cD {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cD + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	goto W
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cC + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	goto X
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	goto Y
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cA {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cA + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	goto Z
a9:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cz {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cz + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	goto aa
aY:
	cS = ag + 5666
	goto aZ
a0:
	cT = 2
	goto a1
a6:
	if c0 == 1 {
		goto bZ
	}
	I = K
s:
	hp = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < c7 {
		goto b0
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = c7 + 1
b0:
	c8 = m.G5
	if cV == c8 {
		V = c8
		goto b1
	}
	c9 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[204])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[205])))
	hs = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bJ, hs)
	a = m.M
	if aj == 0 {
		goto b2
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		C = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = da + 1
	C = aj
ab:
	hy = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[206])))
	hz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if de == 0 {
		goto b3
	}
	hA = m.T0[de].(func(*base.Module, int32, int32) int32)(m, C, dd)
	a = m.M
	J = hA
b4:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if J == 0 {
		goto b5
	}
	if 1073741823 < aI {
		goto ac
	}
	df = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	hC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hD = m.G28
	if hC == hD {
		goto b6
	}
	ak = J
	U = 0
	dk = b + 68
	dl = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	dm = Fn6561(m, ak, dk, dl)
	a = m.M
	if U == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto ad
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	hE = m.G5
	if dm == 0 {
		b7 = hE
		goto u
	}
	hF = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < dr {
		goto ae
	}
	hG = m.G5
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = ds
	if ds != 0 {
		goto ae
	}
	hH = m.G5
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
ae:
	V = dm
b1:
	dt = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[200])))
	aJ = m.Env.PySequence_Contains(m, bH, hJ)
	a = m.M
	if dt <= aJ {
		goto b8
	}
	al = 0
	l = e
	n = al
	o = al
	p = al
	q = al
	r = 35
	s = al
a:
	fP = m.G1
	Fn6563(m, fP+77455, r, fP+1239)
	a = m.M
	b8 = l
	ab = n
	b9 = b
	ac = o
	ad = p
	ca = dt
	cb = I
	aB = V
	ae = q
	af = s
af:
	fZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fZ {
		goto ag
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = f0
	if f0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ag:
	if ae == 0 {
		goto v
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto v
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if af == 0 {
		goto w
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f3 {
		goto w
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f4
	if f4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if ab == 0 {
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f5 {
		goto x
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f6
	if f6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	if ad == 0 {
		goto y
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto y
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f9 {
		goto z
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ga
	if ga != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	aC = b8
	cd = b9
	a8 = cb
	gc = ca
	goto a7
bZ:
	c1 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[204])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[207])))
	hl = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bI, hl)
	a = m.M
	if ah == 0 {
		goto b9
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c2 {
		ai = ah
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2 + 1
	ai = ah
ah:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		I = ai
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		I = ai
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	I = ai
	goto s
b9:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	hm = m.G17
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, c3, hn)
	a = m.M
	if ho != 0 {
		goto ca
	}
	cc = 29
	goto R
ai:
	c4 = Fn6604(m, bI)
	a = m.M
	if c4 != 0 {
		ai = c4
		goto ah
	}
	cc = 29
	goto R
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aj:
	fY = m.G1
	Fn6563(m, fY+77455, fR, fY+1239)
	a = m.M
	b8 = fQ
	ab = fS
	b9 = b
	ac = fT
	ad = fU
	ca = 0
	cb = I
	aB = fV
	ae = fW
	af = fX
	goto af
h:
	a7 = 0
	fQ = e
	fR = a4
	fS = a7
	fT = a5
	fU = a7
	fV = a6
	fW = a7
	fX = a7
	goto aj
u:
	a4 = 33
	a5 = 0
	a6 = b7
	goto h
ak:
	if dH == 0 {
		goto al
	}
	dI = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[208])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[209])))
	h5 = m.Env.PyDict_SetItem(m, j, h3, h4)
	a = m.M
	if 0 <= h5 {
		goto al
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 43
	s = f
	goto a
b5:
	h0 = m.G5
	bQ = 0
	bR = 33
	if 1073741823 < aI {
		a4 = bR
		a5 = bQ
		a6 = h0
		goto h
	}
	dG = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	h1 = m.G5
	if dG != 0 {
		a4 = bR
		a5 = bQ
		a6 = h1
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h2 = m.G5
	a4 = bR
	a5 = bQ
	a6 = h2
	goto h
b2:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto cb
	}
	ht = m.G17
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.G5
	hw = m.Env.PyErr_GivenExceptionMatches(m, db, hu)
	a = m.M
	if hw == 0 {
		b7 = hv
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	hx = m.G5
	dc = Fn6604(m, bJ)
	a = m.M
	if dc == 0 {
		b7 = hx
		goto u
	}
	C = dc
	goto ab
b3:
	hB = m.Env.PyObject_GetAttr(m, C, dd)
	a = m.M
	J = hB
	goto b4
b6:
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dg + 1
cc:
	dh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dh + 1
cd:
	di = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < di {
		goto am
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dj
	if dj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	ak = bK
	U = bL
	dk = b + 64
	dl = 2
	goto b7
b8:
	hK = m.G24
	hL = m.G23
	if aJ == 1 {
		goto ce
	}
	i = hK
cf:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = du + 1
cg:
	O = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[200])))
	bM = m.Env.PySequence_Contains(m, e, hN)
	a = m.M
	if O <= bM {
		goto ch
	}
	bN = 0
	l = e
	n = bN
	o = O
	p = bN
	q = i
	r = 36
	s = bN
	goto a
ce:
	i = hL
	goto cf
ch:
	hO = m.G24
	hP = m.G23
	if bM == 1 {
		goto ci
	}
	f = hO
cj:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dv + 1
ck:
	if aJ == 1 {
		goto cl
	}
	dw = m.G23
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx < 1073741824 {
		am = dw
		dB = dx
		goto an
	}
	hQ = m.G24
	dy = m.G23
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz != 0 {
		g = dy
		j = dz
		goto A
	}
	l = e
	n = dy
	o = O
	p = 0
	q = hQ
	r = 39
	s = f
	goto a
ci:
	f = hP
	goto cj
A:
	hW = m.G5
	hX = m.G24
	hY = m.G23
	dE = base.B2i32(u == hY) | (base.B2i32(u == hX) | base.B2i32(u == hW))
	if dE != 1 {
		goto cm
	}
	hZ = m.G23
	dH = base.B2i32(u == hZ)
	goto ak
ao:
	dD = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[210])))
	hT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[200])))
	hU = m.Env.PyDict_SetItem(m, aK, hS, hT)
	a = m.M
	hV = m.G23
	if 0 <= hU {
		g = bP
		j = aK
		goto A
	}
	l = e
	n = bP
	o = 0
	p = aK
	q = hV
	r = 41
	s = f
	goto a
cn:
	if aJ != 1 {
		g = am
		j = bO
		goto A
	}
	bP = am
	aK = bO
	goto ao
co:
	hR = m.G23
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC != 0 {
		bP = u
		aK = dC
		goto ao
	}
	l = e
	n = u
	o = O
	p = 0
	q = hR
	r = 39
	s = f
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO != 0 {
		goto cn
	}
	l = e
	n = am
	o = O
	p = 0
	q = i
	r = 39
	s = f
	goto a
cl:
	dA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dA {
		goto co
	}
	am = u
	dB = dA
	goto an
cm:
	dF = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dF {
		dH = dF
		goto ak
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 42
	s = f
	goto a
al:
	h6 = m.G23
	if T == h6 {
		goto ap
	}
	h7 = m.G24
	if T == h7 {
		goto ap
	}
	h8 = m.G5
	if T != h8 {
		goto cp
	}
ap:
	h9 = m.G23
	dK = base.B2i32(T == h9)
cq:
	if dK == 0 {
		goto i
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[211])))
	W = m.Env.PyUnicode_Join(m, ib, T)
	a = m.M
	if W != 0 {
		goto cr
	}
	l = e
	n = g
	o = O
	p = j
	q = i
	r = 45
	s = f
	goto a
cp:
	dJ = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto cq
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 44
	s = f
	goto a
j:
	l = a1
	n = g
	o = a3
	p = j
	q = i
	r = a2
	s = f
	goto a
aq:
	fN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fN {
		a1 = aX
		a2 = aZ
		a3 = a0
		goto j
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO
	if fO != 0 {
		a1 = aX
		a2 = aZ
		a3 = a0
		goto j
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	a1 = aX
	a2 = aZ
	a3 = a0
	goto j
k:
	if ay == 0 {
		a1 = ax
		a2 = az
		a3 = aA
		goto j
	}
	aX = ax
	aY = ay
	aZ = az
	a0 = aA
	goto aq
ar:
	fL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fL {
		ax = aS
		ay = aT
		az = aV
		aA = aW
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fM
	if fM != 0 {
		ax = aS
		ay = aT
		az = aV
		aA = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ax = aS
	ay = aT
	az = aV
	aA = aW
	goto k
c:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto as
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	if F == 0 {
		ax = D
		ay = E
		az = G
		aA = H
		goto k
	}
	aS = D
	aT = E
	aU = F
	aV = G
	aW = H
	goto ar
f:
	D = e
	E = at
	A = au
	F = 0
	G = av
	H = aw
	goto c
i:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto cs
	}
	l = e
	n = g
	o = O
	p = j
	q = i
	r = 48
	s = f
	goto a
cr:
	dL = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[212])))
	ie = m.Env.PyDict_SetItem(m, j, id, W)
	a = m.M
	if !(dL <= ie) {
		at = 0
		au = W
		av = 45
		aw = dL
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dN
	if dN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto i
cs:
	bS = 0
	dO = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[213])))
	ih = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[214])))
	ii = m.Env.PyDict_SetItem(m, d, ig, ih)
	a = m.M
	if !(bS <= ii) {
		dP = 0
		D = e
		E = bS
		A = d
		F = dP
		G = 48
		H = dP
		goto c
	}
	ij = m.G23
	if g == ij {
		goto at
	}
	ik = m.G24
	if g == ik {
		goto at
	}
	il = m.G5
	if g != il {
		goto ct
	}
at:
	im = m.G23
	dR = base.B2i32(g == im)
cu:
	if dR != 0 {
		goto au
	}
	dS = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[210])))
	io = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[200])))
	ip = m.Env.PyDict_SetItem(m, d, in, io)
	a = m.M
	if 0 <= ip {
		goto au
	}
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 51
	s = f
	goto a
ct:
	dQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= dQ {
		dR = dQ
		goto cu
	}
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 50
	s = f
	goto a
au:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = e
		n = g
		o = d
		p = j
		q = i
		r = 54
		s = f
		goto a
	}
	bT = 54
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[211])))
	X = m.Env.PyUnicode_Join(m, ir, I)
	a = m.M
	if X == 0 {
		at = bS
		au = k
		av = bT
		aw = d
		goto f
	}
	dT = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[215])))
	iu = m.Env.PyDict_SetItem(m, k, it, X)
	a = m.M
	if !(dT <= iu) {
		D = e
		E = X
		A = k
		F = dT
		G = bT
		H = d
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	iv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iw = m.G11
	if iv != iw {
		goto cv
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		P = B
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dW + 1
	P = B
aw:
	dY = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[216])))
	iz = m.Env.PyDict_SetItem(m, k, iy, P)
	a = m.M
	if dY <= iz {
		goto cw
	}
	D = e
	E = P
	A = k
	F = dY
	G = bT
	H = d
	goto c
cv:
	dX = m.Env.PyObject_Str(m, B)
	a = m.M
	if dX != 0 {
		P = dX
		goto aw
	}
	at = 0
	au = k
	av = 55
	aw = d
	goto f
cw:
	dZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dZ {
		goto ax
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d0
	if d0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	iA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[217])))
	if aL == 0 {
		goto cx
	}
	iB = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[218])))
	switch aM + -128 {
	case 0:
		goto cy
	case 1:
		bU = aM
		goto B
	case 2:
		goto cz
	default:
	}
	if aM != 8 {
		bU = aM
		goto B
	}
	iC = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	y = iC
d:
	ea = 0
	if y != 0 {
		goto cA
	}
	D = e
	E = 0
	A = k
	F = ea
	G = 52
	H = d
	goto c
cy:
	iT = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, d, b+156, 1)
	a = m.M
	y = iT
	goto d
ay:
	at = 0
	au = k
	av = 52
	aw = d
	goto f
C:
	d6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d7 = b + 68
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[220])))
	if bV != iO {
		goto cB
	}
	d8 = 24
cC:
	d9 = *(*int32)(unsafe.Add(a, uint32(aO+d8)))
	if d9 == 0 {
		goto az
	}
	iR = m.T0[d9].(func(*base.Module, int32, int32, int32, int32) int32)(m, aO, d7, -2147483646, 0)
	a = m.M
	y = iR
	goto d
B:
	if bU&1 == 0 {
		goto C
	}
	Q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if Q == 0 {
		goto ay
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d1 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[217])))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[218]))))
	if iL&2 == 0 {
		goto cE
	}
	iM = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, 0)
	a = m.M
	aN = iM
cF:
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		y = aN
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		y = aN
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = aN
	goto d
cx:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[219])))
	if iF != 0 {
		goto C
	}
	iG = Fn6664(m)
	a = m.M
	if iG < 0 {
		goto ay
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[217])))
	if iI == 0 {
		goto C
	}
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[218])))
	bU = iK
	goto B
cz:
	iD = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b+156, 1, 0)
	a = m.M
	y = iD
	goto d
cE:
	iN = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	aN = iN
	goto cF
az:
	iS = m.Env.PyObject_VectorcallDict(m, aO, d7, int32(-2147483646), int32(0))
	a = m.M
	y = iS
	goto d
cB:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+85)))
	if iP&8 == 0 {
		goto az
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	d8 = iQ
	goto cC
cA:
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eb {
		goto aA
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ec
	if ec != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aB:
	ef = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[204])))
	bW = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[221])))
	iV = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bW, iV)
	a = m.M
	if an == 0 {
		goto cG
	}
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		L = an
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eg + 1
	L = an
aC:
	Y = m.Env.PySet_New(m, e)
	a = m.M
	if Y != 0 {
		goto cH
	}
	aX = e
	aY = L
	aZ = 58
	a0 = d
	goto aq
aD:
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 58
	s = f
	goto a
cG:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto cI
	}
	iW = m.G17
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, eh, iX)
	a = m.M
	if iY == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	ei = Fn6604(m, bW)
	a = m.M
	if ei == 0 {
		goto aD
	}
	L = ei
	goto aC
cH:
	Z = m.Env.PyNumber_Or(m, L, Y)
	a = m.M
	if Z == 0 {
		D = e
		E = L
		A = Y
		F = ea
		G = 58
		H = d
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto aE
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aE:
	el = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	h = m.Env.PySequence_List(m, Z)
	a = m.M
	if h == 0 {
		aS = e
		aT = 0
		aU = Z
		aV = 58
		aW = d
		goto ar
	}
	en = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < en {
		goto aG
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eo
	if eo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	ep = 0
	iZ = m.Env.PyList_Sort(m, h)
	a = m.M
	if !(ep <= iZ) {
		at = ep
		au = h
		av = 58
		aw = d
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eq {
		goto aH
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	if er != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	i0 = m.G23
	if h == i0 {
		goto aI
	}
	i1 = m.G24
	if h == i1 {
		goto aI
	}
	i2 = m.G5
	if h != i2 {
		goto cJ
	}
aI:
	i3 = m.G23
	et = base.B2i32(h == i3)
cK:
	if bM == 1 {
		goto g
	}
	if et == 0 {
		goto g
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[211])))
	aa = m.Env.PyUnicode_Join(m, i5, h)
	a = m.M
	if aa != 0 {
		goto cL
	}
	x = 60
b:
	l = h
	n = g
	o = d
	p = j
	q = i
	r = x
	s = f
	goto a
cJ:
	es = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= es {
		et = es
		goto cK
	}
	x = 59
	goto b
g:
	if dE == 0 {
		goto cM
	}
	i9 = m.G23
	ey = base.B2i32(u == i9)
cN:
	if ey == 0 {
		goto aJ
	}
	ez = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[208])))
	jb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[209])))
	jc = m.Env.PyDict_SetItem(m, d, ja, jb)
	a = m.M
	if 0 <= jc {
		goto aJ
	}
	x = 62
	goto b
cL:
	eu = 0
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[222])))
	i8 = m.Env.PyDict_SetItem(m, d, i7, aa)
	a = m.M
	if !(eu <= i8) {
		D = h
		E = eu
		A = aa
		F = 0
		G = 60
		H = d
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
cM:
	ex = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= ex {
		ey = ex
		goto cN
	}
	x = 61
	goto b
aJ:
	jd = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[223])))
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(je)+76))
	if eB == 0 {
		goto cO
	}
	jf = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, cW)
	a = m.M
	eC = jf
cP:
	if 0 <= eC {
		goto cQ
	}
	x = 64
	goto b
cO:
	jg = m.Env.PyObject_SetAttr(m, c, eA, cW)
	a = m.M
	eC = jg
	goto cP
cQ:
	jh = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[224])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ji)+76))
	if eE == 0 {
		goto cR
	}
	jj = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, c, eD, bH)
	a = m.M
	eF = jj
cS:
	if 0 <= eF {
		goto cT
	}
	x = 65
	goto b
cR:
	jk = m.Env.PyObject_SetAttr(m, c, eD, bH)
	a = m.M
	eF = jk
	goto cS
cT:
	jl = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[225])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jm)+76))
	if eH == 0 {
		goto cU
	}
	jn = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, I)
	a = m.M
	eI = jn
cV:
	if 0 <= eI {
		goto cW
	}
	x = 66
	goto b
cU:
	jo = m.Env.PyObject_SetAttr(m, c, eG, I)
	a = m.M
	eI = jo
	goto cV
cW:
	v = m.Env.PyList_New(m, int32(0))
	a = m.M
	if v == 0 {
		x = 67
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jp = m.G12
	if eJ == jp {
		goto cX
	}
	jq = m.G29
	if eJ != jq {
		goto cY
	}
cX:
	eK = 0
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		t = h
		bY = eK
		aQ = eK
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eL + 1
	eM = 0
	t = h
	bY = eM
	aQ = eM
aK:
	w = 0
	N = bY
aL:
	if aQ != 0 {
		goto cZ
	}
	js = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jt = m.G12
	eP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if js != jt {
		goto c0
	}
	if eP <= N {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(ju+N<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if eQ < 1073741824 {
		b1 = bZ
		eS = eQ
		goto aM
	}
	b2 = bZ
aN:
	z = b2
	b4 = N + 1
c1:
	if w == 0 {
		goto D
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fx {
		goto D
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fy
	if fy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fz + 1
c2:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	R = m.Env.PyObject_VectorcallMethod(m, j9, b+64, int32(-2147483647), fA)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fB {
		goto aO
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fC
	if fC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	if R != 0 {
		goto c3
	}
	ao = z
	ap = 0
aP:
	b6 = 67
	fF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fF {
		aq = ap
		ar = t
		as = b6
		goto m
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fG
	if fG != 0 {
		aq = ap
		ar = t
		as = b6
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aq = ap
	ar = t
	as = b6
m:
	D = h
	E = aq
	A = v
	F = ar
	G = as
	H = d
	goto c
aQ:
	D = h
	E = fH
	A = v
	F = 0
	G = fI
	H = d
	goto c
cY:
	bX = 0
	eN = 67
	aP = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aP == bX {
		fH = bX
		fI = eN
		goto aQ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jr)+112))
	if eO == 0 {
		aq = bX
		ar = aP
		as = eN
		goto m
	}
	t = aP
	bY = -1
	aQ = eO
	goto aK
aR:
	ao = z
	ap = R
	goto aP
n:
	fQ = h
	fR = aR
	fS = g
	fT = d
	fU = j
	fV = V
	fW = i
	fX = f
	goto aj
aS:
	b8 = h
	ab = g
	b9 = b
	ac = d
	ad = j
	ca = fw
	cb = I
	aB = V
	ae = i
	af = f
	goto af
c4:
	aq = b3
	ar = t
	as = 67
	goto m
c5:
	e3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e3 {
		goto aT
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e4
	if e4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	jC = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[227])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jD)+76))
	if e6 == 0 {
		goto c6
	}
	jE = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, c, e5, i)
	a = m.M
	e7 = jE
c7:
	if 0 <= e7 {
		goto c8
	}
	x = 68
	goto b
c9:
	b3 = 0
	if w == b3 {
		goto c4
	}
	ao = w
	ap = b3
	goto aP
l:
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto aU
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	if w == 0 {
		goto E
	}
	eX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eX {
		goto E
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eY
	if eY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	jy = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[228])))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jz)+76))
	if e0 == 0 {
		goto da
	}
	jA = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, v)
	a = m.M
	e1 = jA
db:
	e2 = 0
	if e2 <= e1 {
		goto c5
	}
	fH = e2
	fI = 67
	goto aQ
cZ:
	eT = m.T0[aQ].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if eT != 0 {
		z = eT
		b4 = N
		goto c1
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto l
	}
	jv = m.G30
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = Fn6595(m, eU, jw)
	a = m.M
	if jx == 0 {
		goto c9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aM:
	*(*int32)(unsafe.Add(a, uint32(b1))) = eS + 1
	b2 = b1
	goto aN
c0:
	if eP <= N {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t+16+N<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eR {
		b2 = b0
		goto aN
	}
	b1 = b0
	eS = eR
	goto aM
da:
	jB = m.Env.PyObject_SetAttr(m, c, eZ, v)
	a = m.M
	e1 = jB
	goto db
c6:
	jF = m.Env.PyObject_SetAttr(m, c, e5, i)
	a = m.M
	e7 = jF
	goto c7
c8:
	jG = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[229])))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jH)+76))
	if e9 == 0 {
		goto dc
	}
	jI = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, c, e8, f)
	a = m.M
	fa = jI
dd:
	if 0 <= fa {
		goto de
	}
	x = 69
	goto b
dc:
	jJ = m.Env.PyObject_SetAttr(m, c, e8, f)
	a = m.M
	fa = jJ
	goto dd
de:
	jK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[230])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if fc == 0 {
		goto df
	}
	jM = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, c, fb, u)
	a = m.M
	fd = jM
dg:
	if 0 <= fd {
		goto dh
	}
	x = 70
	goto b
df:
	jN = m.Env.PyObject_SetAttr(m, c, fb, u)
	a = m.M
	fd = jN
	goto dg
dh:
	jO = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[231])))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jP)+76))
	if ff == 0 {
		goto di
	}
	jQ = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, g)
	a = m.M
	fg = jQ
dj:
	if 0 <= fg {
		goto dk
	}
	x = 71
	goto b
di:
	jR = m.Env.PyObject_SetAttr(m, c, fe, g)
	a = m.M
	fg = jR
	goto dj
dk:
	jS = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[232])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jT)+76))
	if fi == 0 {
		goto dl
	}
	jU = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, fh, V)
	a = m.M
	fj = jU
dm:
	if 0 <= fj {
		goto dn
	}
	aR = 72
	goto n
dl:
	jV = m.Env.PyObject_SetAttr(m, c, fh, V)
	a = m.M
	fj = jV
	goto dm
dn:
	jW = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[233])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jX)+76))
	if fl == 0 {
		goto do
	}
	jY = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, c, fk, cU)
	a = m.M
	fm = jY
dp:
	if 0 <= fm {
		goto dq
	}
	aR = 73
	goto n
do:
	jZ = m.Env.PyObject_SetAttr(m, c, fk, cU)
	a = m.M
	fm = jZ
	goto dp
dq:
	j0 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[234])))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(j1)+76))
	if fo == 0 {
		goto dr
	}
	j2 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, j)
	a = m.M
	fp = j2
ds:
	if 0 <= fp {
		goto dt
	}
	aR = 74
	goto n
dr:
	j3 = m.Env.PyObject_SetAttr(m, c, fn, j)
	a = m.M
	fp = j3
	goto ds
dt:
	j4 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[235])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if fr == 0 {
		goto du
	}
	j6 = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, c, fq, d)
	a = m.M
	fs = j6
dv:
	if 0 <= fs {
		goto dw
	}
	aR = 75
	goto n
du:
	j7 = m.Env.PyObject_SetAttr(m, c, fq, d)
	a = m.M
	fs = j7
	goto dv
dw:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		fw = ft
		goto aS
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	fw = fv
	goto aS
c3:
	ka = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if !(ka <= b5) {
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = b5 + 1
		kb = *(*int32)(unsafe.Add(a, uint32(v)+12))
		*(*int32)(unsafe.Add(a, uint32(kb+b5<<2))) = R
		w = z
		N = b4
		goto aL
	}
	kc = m.Env.PyList_Append(m, v, R)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fD {
		goto aV
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fE
	if fE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	if kc == 0 {
		w = z
		N = b4
		goto aL
	}
	goto aR
	goto aR
}
func Fn6691(m *base.Module, l0 int32) int32 {
	a := m.M
	var fB, i, fC, bC, fD, fE, fF, bD, bE, aG, aY, bF, bG, bH, bI, bJ int32
	var bK, aZ, fG, fH, fI, fJ, a0, bL, a1, bM, fK, bN, a2, fL, bO, fM int32
	var bP, bQ, bR, bS, bT, bU, bV, a3, n, al, bW, bX, a4, fN, fO, Q int32
	var aH, I, fP, fQ, bY, bZ, fR, b0, b1, a5, am, fS, fT, a6, aI, a7 int32
	var a8, aJ, aK, a9, aL, ba, bb, fU, fV, b2, b3, aM, fW, aN, b4, b5 int32
	var fX, b6, b7, fY, w, b8, fZ, b9, f0, ca, f1, cb, f2, cc, f3, cd int32
	var f4, ce, f5, cf, f6, cg, f7, ch, ci, cj, bc, ck, f8, f9, ga, cl int32
	var F, gb, cm, R, gc, cn, gd, co, ge, cp, gf, cq, gg, cr, gh, gi int32
	var cs, an, ct, cu, cv, cw, gj, gk, bd, gl, gm, gn, cx, cy, cz, cA int32
	var cB, cC, cD, gp, gq, gr, be, gs, cE, gt, gu, gv, bf, gw, gx, gy int32
	var gz, bg, gA, gB, cF, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, G int32
	var bh, gM, gN, S, cG, gO, gP, gQ, cH, cI, bi, gR, gS, T, cJ, gT int32
	var gU, gV, cK, cL, bj, gW, gX, U, cM, gY, gZ, g0, cN, cO, aO, g1 int32
	var g2, V, cP, g3, g4, g5, cQ, cR, cS, g6, g7, J, cT, g8, cU, W int32
	var cV, g9, ha, hb, cW, cX, cY, cZ, c0, hc, hd, K, c1, he, c2, X int32
	var c3, hf, hg, hh, c4, c5, c6, c7, c8, hi, hj, L, c9, hk, da, Y int32
	var db, hl, hm, hn, dc, dd, de, df, aP, ho, hp, hq, hr, q, bk, dg int32
	var dh, Z, di, aa, dj, hs, ht, hu, dk, dl, ab, dm, hv, hw, hx, dn int32
	var do, ac, dp, hy, hz, hA, dq, dr, ds, dt, ad, hB, hC, hD, hE, hF int32
	var ae, ao, hG, hH, hI, hJ, bl, du, af, hK, hL, hM, dv, dw, dx, dy int32
	var dz, bm, hN, hO, hP, hQ, bn, hR, hS, hT, hU, bo, hV, hW, hX, hY int32
	var bp, hZ, h0, h1, h2, bq, h3, h4, h5, h6, br, h7, h8, h9, ia, bs int32
	var ib, ic, id, b, N, k, dA, dB, ie, ig, ih, dC, dD, ii, ij, ik int32
	var dE, dF, il, im, in, dG, dH, io, ip, iq, aQ, ap, ir, is, it, iu int32
	var x, iv, iw, bt, dI, aq, ix, iy, iz, dJ, iA, iB, dK, dL, dM, dN int32
	var O, l, dO, dP, iC, iD, iE, dQ, dR, iF, iG, iH, dS, dT, iI, iJ int32
	var iK, dU, dV, iL, iM, iN, bu, ar, iO, iP, iQ, iR, z, iS, as, iT int32
	var iU, iV, dW, iW, iX, dX, dY, dZ, d0, H, j, d1, d2, iY, iZ, i0 int32
	var d3, d4, i1, i2, i3, d5, d6, i4, i5, i6, d7, d8, i7, i8, i9, d9 int32
	var ea, ja, jb, jc, aR, at, jd, je, jf, jg, A, jh, au, ji, jj, jk int32
	var eb, jl, jm, ec, ed, ee, ef, ag, r, eg, eh, jn, jo, jp, ei, ej int32
	var jq, jr, js, ek, el, jt, ju, jv, aS, av, jw, jx, jy, jz, B, jA int32
	var aw, jB, jC, jD, em, jE, jF, en, eo, ep, eq, ah, s, er, es, jG int32
	var jH, jI, et, eu, jJ, jK, jL, ev, ew, jM, jN, jO, aT, ax, jP, jQ int32
	var jR, jS, y, jT, jU, bv, ex, ay, jV, jW, jX, ey, jY, jZ, ez, eA int32
	var eB, eC, az, v, eD, eE, j0, j1, j2, eF, eG, j3, j4, j5, aU, aA int32
	var j6, j7, j8, j9, C, ka, aB, kb, kc, kd, eH, ke, kf, eI, eJ, eK int32
	var eL, ai, t, eM, eN, kg, kh, ki, eO, eP, kj, kk, kl, eQ, eR, km int32
	var kn, ko, aV, aC, kp, kq, kr, ks, D, kt, aD, ku, kv, kw, eS, kx int32
	var ky, eT, eU, eV, eW, aj, u, eX, eY, kz, kA, kB, eZ, e0, kC, kD int32
	var kE, e1, e2, kF, kG, kH, aW, aE, kI, kJ, kK, kL, E, kM, aF, kN int32
	var kO, kP, e3, kQ, kR, e4, e5, e6, e7, e8, e9, kS, kT, P, kU, fa int32
	var fb, kV, kW, kX, fc, fd, fe, ff, ak, fg, fh, kY, kZ, k0, fi, fj int32
	var o, p, fk, c, f, d, e, fl, fm, fn, fo, fp, fq, fr, bw, bx int32
	var fs, ft, k1, k2, k3, by, bz, fu, fv, g, h, k4, fw, k5, k6, bA int32
	var fx, aX, k7, fy, fz, k8, k9, la, lb, lc, ld, fA, bB int32
	var le, lf int64
	_, _, _, _, _, _, _, _, _, _ = fK, iv, iS, jh, jA, jT, ka, kt, kM, kU
	fB = m.G0
	i = fB - 256
	m.G0 = i
	fC = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[236])))
	if bC == 0 {
		goto X
	}
	if bC != l0 {
		goto Y
	}
	bB = 0
p:
	m.G0 = i + 256
	return bB
X:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bD {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD + 1
Z:
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[236]))) = l0
	aG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[237]))) = aG
	aY = 0
	if aG != 0 {
		goto aa
	}
	g = aY
	h = 1
b:
	k4 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[236])))
	if fw == 0 {
		goto ab
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[237])))
	if g^1|base.B2i32(k6 == 0) != 0 {
		aX = fw
		goto ac
	}
	bA = m.G1
	Fn6706(m, bA+14326, h, bA+1201)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[236])))
	if fx == 0 {
		goto f
	}
	aX = fx
ac:
	k7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[236]))) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fz
	if fz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
f:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[236])))
	if ld != 0 {
		goto ad
	}
	fA = -1
ae:
	bB = fA
	goto p
Y:
	fD = m.G1
	fE = m.G6
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	m.Env.PyErr_SetString(m, fF, fD+98041)
	a = m.M
	bB = -1
	goto p
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bF + 1
af:
	bG = m.G1
	bH = m.Env.PyImport_AddModuleRef(m, bG+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[238]))) = bH
	if bH == 0 {
		g = aY
		h = 1
		goto b
	}
	bI = m.G1
	bJ = m.Env.PyImport_AddModuleRef(m, bI+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[239]))) = bJ
	if bJ == 0 {
		g = aY
		h = 1
		goto b
	}
	bK = 0
	aZ = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[236])))
	fH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[238])))
	fI = m.Env.PyObject_SetAttrString(m, fG, aZ+82552, fH)
	a = m.M
	if !(bK <= fI) {
		g = bK
		h = 1
		goto b
	}
	fJ = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if a0&-65536 == 51314688 {
		goto ag
	}
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(a0)>>(uint(bL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a1 + 14331
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a1 + 45249
	bM = i + 48
	fK = m.Env.PyOS_snprintf(m, bM, int32(200), a1+66868, i+bL)
	a = m.M
	bN = 1
	a2 = 0
	fL = m.Env.PyErr_WarnEx(m, a2, bM, bN)
	a = m.M
	if fL < a2 {
		g = a2
		h = bN
		goto b
	}
ag:
	bO = 0
	fM = m.G1
	bP = m.Env.PyTuple_New(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[240]))) = bP
	if bP == 0 {
		g = bO
		h = 1
		goto b
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, bR+102944, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[241]))) = bS
	if bS == 0 {
		g = bQ
		h = 1
		goto b
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+102944, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[242]))) = bV
	if bV == 0 {
		g = bT
		h = 1
		goto b
	}
	a3 = 0
	n = m.Env.PyBytes_FromStringAndSize(m, a3, int32(5014))
	a = m.M
	if n == a3 {
		g = a3
		h = 1
		goto b
	}
	al = n + 16
	bW = 0
	bX = bW
	a4 = bW
ah:
	fN = m.G1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN+447104+a4))))
	Q = bX
	aH = fO | 65280
	I = a4 + 1
ai:
	if aH&1 == 0 {
		goto aj
	}
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+447104+I))))
	*(*uint8)(unsafe.Add(a, uint32(al+Q))) = uint8(fQ)
	bY = 1
	aJ = Q + bY
	aK = I + bY
ak:
	if 5014 <= uint32(aJ) {
		goto al
	}
	if aH&512 == 0 {
		bX = aJ
		a4 = aK
		goto ah
	}
	Q = aJ
	aH = int32(uint32(aH) >> 1)
	I = aK
	goto ai
al:
	if aK != 2992 {
		goto am
	}
	a9 = 0
	aL = a9
	ba = a9
	bb = a9
an:
	fU = m.G1
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(fU+446464+aL))))
	b2 = fV & 1023
	b3 = 0
	aM = m.Env.PyUnicode_DecodeUTF8(m, al+ba, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = aM
	if aM == b3 {
		aN = aM
		goto q
	}
	if uint32(bb) < 25 {
		aN = aM
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aN = fW
q:
	if aN != 0 {
		goto ao
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	g = 0
	h = 1
	goto b
aj:
	bZ = I + 2
	fR = m.G1
	b0 = fR + 447104 + I
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	a5 = b1 & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	if b1 <= -1 {
		goto ap
	}
	a6 = bZ
	aI = am
	a7 = a5
s:
	a8 = aI + 3
	if a8 == 0 {
		goto aq
	}
	base.MemoryCopy(m, al+Q, al+(Q-(a7+aI))+-3, a8)
aq:
	aJ = a8 + Q
	aK = a6
	goto ak
ap:
	if !(base.I32_extend8_s(am) < 0) {
		a6 = bZ
		aI = am & 31
		a7 = am<<2&384 + a5
		goto s
	}
	fS = m.G1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS+447104+I+2))))
	a6 = I + 3
	aI = fT
	a7 = am<<7&16256 + a5
	goto s
am:
	k1 = m.G1
	k2 = m.G6
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	m.Env.PyErr_SetString(m, k3, k1+66037)
	a = m.M
	by = 1
	bz = 0
	fu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fu {
		g = bz
		h = by
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fv
	if fv != 0 {
		g = bz
		h = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = bz
	h = by
	goto b
ar:
	fY = m.G1
	w = al + b6
	b8 = m.Env.PyBytes_FromStringAndSize(m, w, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[243]))) = b8
	if b8 == 0 {
		goto e
	}
	fZ = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, w+39, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[244]))) = b9
	if b9 == 0 {
		goto e
	}
	f0 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, w+41, int32(185))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[245]))) = ca
	if ca == 0 {
		goto e
	}
	f1 = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, w+226, int32(85))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[246]))) = cb
	if cb == 0 {
		goto e
	}
	f2 = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, w+311, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[247]))) = cc
	if cc == 0 {
		goto e
	}
	f3 = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, w+335, int32(83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[248]))) = cd
	if cd == 0 {
		goto e
	}
	f4 = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, w+418, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[249]))) = ce
	if ce == 0 {
		goto e
	}
	f5 = m.G1
	cf = m.Env.PyBytes_FromStringAndSize(m, w+453, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[250]))) = cf
	if cf == 0 {
		goto e
	}
	f6 = m.G1
	cg = m.Env.PyBytes_FromStringAndSize(m, w+554, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[251]))) = cg
	if cg == 0 {
		goto e
	}
	f7 = m.G1
	ch = m.Env.PyBytes_FromStringAndSize(m, w+566, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[252]))) = ch
	if ch == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto t
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bc = 188
as:
	ck = 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+920100+bc)))
	ga = m.Env.PyObject_Hash(m, f9)
	a = m.M
	if ga == -1 {
		goto at
	}
	cl = bc + 4
	if cl == 860 {
		goto au
	}
	bc = cl
	goto as
ao:
	fX = m.G1
	*(*int32)(unsafe.Add(a, uint32(fX+920100+aL+188))) = aN
	b6 = ba + b2
	b7 = bb + 1
	if b7 != 158 {
		aL = aL + 4
		ba = b6
		bb = b7
		goto an
	}
	goto ar
e:
	bw = 1
	bx = 0
	fs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fs {
		g = bx
		h = bw
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ft
	if ft != 0 {
		g = bx
		h = bw
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = bx
	h = bw
	goto b
au:
	F = 0
	gb = m.G1
	cm = m.Env.PyLong_FromLong(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[253]))) = cm
	if cm == F {
		g = F
		h = ck
		goto b
	}
	R = 1
	gc = m.G1
	cn = m.Env.PyLong_FromLong(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[254]))) = cn
	if cn == 0 {
		g = F
		h = R
		goto b
	}
	gd = m.G1
	co = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[255]))) = co
	if co == 0 {
		g = F
		h = R
		goto b
	}
	ge = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[256]))) = cp
	if cp == 0 {
		g = F
		h = R
		goto b
	}
	gf = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[257]))) = cq
	if cq == 0 {
		g = F
		h = R
		goto b
	}
	gg = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[258]))) = cr
	if cr == 0 {
		g = F
		h = R
		goto b
	}
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto c
	}
	gi = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = gi
	cs = 1
	an = m.Env.PyTuple_Pack(m, cs, i)
	a = m.M
	if an == 0 {
		goto av
	}
	ct = m.G1
	cu = Fn6692(m, 0, ct+770192, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[259]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cv {
		bd = cu
		goto aw
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cw
	if cw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ax:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[259])))
	bd = gk
aw:
	if bd != 0 {
		cx = bd
		goto u
	}
av:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto ay
	}
	g = cs
	h = 1
	goto b
at:
	g = 0
	h = ck
	goto b
c:
	fr = 1
	g = fr
	h = fr
	goto b
u:
	cy = m.G1
	cz = 0
	cA = Fn6692(m, cx, cy+770280, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[260]))) = cA
	if cA == cz {
		goto az
	}
	cB = m.G1
	cC = 0
	cD = Fn6692(m, cC, cB+770300, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[261]))) = cD
	if cD != 0 {
		goto aA
	}
az:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp != 0 {
		goto c
	}
aA:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto c
	}
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr != 0 {
		goto c
	}
	be = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[259])))
	cE = Fn6692(m, gs, be+770864, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[262]))) = cE
	if cE != 0 {
		goto aB
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt != 0 {
		goto c
	}
aB:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[263])))
	if gv == 0 {
		goto aC
	}
	bf = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[236])))
	gx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[264])))
	gy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[265])))
	gz = m.Env.PyObject_SetAttr(m, gw, gx, gy)
	a = m.M
	if gz < 0 {
		goto c
	}
aC:
	bg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bg == 0 {
		goto c
	}
	gA = m.G1
	gB = m.Env.PyDict_GetItemString(m, bg, gA+14331)
	a = m.M
	if gB != 0 {
		goto aD
	}
	cF = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[236])))
	gD = m.Env.PyDict_SetItemString(m, bg, cF+14331, gC)
	a = m.M
	if gD < 0 {
		goto c
	}
aD:
	gE = Fn6693(m)
	a = m.M
	if gE < 0 {
		goto c
	}
	gF = Fn6694(m)
	a = m.M
	if gF < 0 {
		goto c
	}
	gG = Fn6695(m)
	a = m.M
	if gG < 0 {
		goto c
	}
	gH = Fn6696(m)
	a = m.M
	if gH < 0 {
		goto c
	}
	gI = Fn6697(m)
	a = m.M
	if gI < 0 {
		goto c
	}
	gJ = Fn6698(m)
	a = m.M
	if gJ < 0 {
		goto c
	}
	gK = Fn6699(m)
	a = m.M
	if gK < 0 {
		goto c
	}
	gL = Fn6700(m)
	a = m.M
	if gL < 0 {
		goto c
	}
	G = 1
	bh = 0
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[266])))
	S = Fn6701(m, gN, bh, bh)
	a = m.M
	if S != 0 {
		goto aE
	}
	g = G
	h = 3
	goto b
ay:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[259])))
	cx = gn
	goto u
aE:
	cG = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[237])))
	gP = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[266])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, S)
	a = m.M
	if 0 <= gQ {
		goto aF
	}
	c = 3
	f = S
	d = 0
	e = bh
a:
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		goto v
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if d == 0 {
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto g
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		g = G
		h = c
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fp {
		g = G
		h = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	if fq != 0 {
		g = G
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	h = c
	goto b
aF:
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	bi = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[267])))
	T = Fn6701(m, gS, bi, bi)
	a = m.M
	if T == 0 {
		g = G
		h = 4
		goto b
	}
	cJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[237])))
	gU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[267])))
	gV = m.Env.PyDict_SetItem(m, gT, gU, T)
	a = m.M
	if !(0 <= gV) {
		c = 4
		f = T
		d = 0
		e = bi
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	bj = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[268])))
	U = Fn6701(m, gX, bj, bj)
	a = m.M
	if U == 0 {
		g = G
		h = 5
		goto b
	}
	cM = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[237])))
	gZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[268])))
	g0 = m.Env.PyDict_SetItem(m, gY, gZ, U)
	a = m.M
	if !(0 <= g0) {
		c = 5
		f = U
		d = 0
		e = bj
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cN {
		goto y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cO
	if cO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	aO = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[269])))
	V = Fn6701(m, g2, aO, aO)
	a = m.M
	if V == 0 {
		g = G
		h = 6
		goto b
	}
	cP = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[237])))
	g4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[269])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, V)
	a = m.M
	if !(0 <= g5) {
		c = 6
		f = V
		d = 0
		e = aO
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	cS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[271])))
	J = Fn6701(m, g7, i+48, 1)
	a = m.M
	if J == 0 {
		g = 1
		h = 8
		goto b
	}
	cT = 8
	g8 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[270])))
	W = Fn6702(m, J, cU)
	a = m.M
	if W == 0 {
		c = cT
		f = J
		d = 0
		e = aO
		goto a
	}
	cV = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[237])))
	hb = m.Env.PyDict_SetItem(m, ha, cU, W)
	a = m.M
	if hb < cV {
		c = cT
		f = J
		d = W
		e = cV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	c0 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[273])))
	K = Fn6701(m, hd, i+48, 1)
	a = m.M
	if K == 0 {
		g = 1
		h = 9
		goto b
	}
	c1 = 9
	he = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[272])))
	X = Fn6702(m, K, c2)
	a = m.M
	if X == 0 {
		o = c1
		p = K
		goto d
	}
	c3 = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[237])))
	hh = m.Env.PyDict_SetItem(m, hg, c2, X)
	a = m.M
	if hh < c3 {
		c = c1
		f = K
		d = X
		e = c3
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	c8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[275])))
	L = Fn6701(m, hj, i+48, 1)
	a = m.M
	if L != 0 {
		goto aG
	}
	g = 1
	h = 10
	goto b
d:
	fk = 0
	c = o
	f = p
	d = fk
	e = fk
	goto a
aG:
	c9 = 10
	hk = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[274])))
	Y = Fn6702(m, L, da)
	a = m.M
	if Y == 0 {
		o = c9
		p = L
		goto d
	}
	db = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[237])))
	hn = m.Env.PyDict_SetItem(m, hm, da, Y)
	a = m.M
	if hn < db {
		c = c9
		f = L
		d = Y
		e = db
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto F
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	aP = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[279])))
	q = Fn6701(m, hr, i+48, 3)
	a = m.M
	if q == 0 {
		g = 1
		h = 11
		goto b
	}
	bk = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[278])))
	dh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[277])))
	Z = 11
	di = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[276])))
	aa = Fn6702(m, q, di)
	a = m.M
	if aa == 0 {
		o = Z
		p = q
		goto d
	}
	dj = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[237])))
	hu = m.Env.PyDict_SetItem(m, ht, di, aa)
	a = m.M
	if hu < dj {
		c = Z
		f = q
		d = aa
		e = dj
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dk {
		goto G
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dl
	if dl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	ab = Fn6702(m, q, dh)
	a = m.M
	if ab == 0 {
		o = Z
		p = q
		goto d
	}
	dm = 0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[237])))
	hx = m.Env.PyDict_SetItem(m, hw, dh, ab)
	a = m.M
	if hx < dm {
		c = Z
		f = q
		d = ab
		e = dm
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	ac = Fn6702(m, q, dg)
	a = m.M
	if ac == 0 {
		o = Z
		p = q
		goto d
	}
	dp = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[237])))
	hA = m.Env.PyDict_SetItem(m, hz, dg, ac)
	a = m.M
	if hA < dp {
		c = Z
		f = q
		d = ac
		e = dp
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	ad = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hE
	le = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = le
	hF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[285])))
	ae = Fn6701(m, hF, i+48, 6)
	a = m.M
	if ae == 0 {
		g = 1
		h = 12
		goto b
	}
	ao = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hJ
	lf = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = lf
	bl = 0
aH:
	du = *(*int32)(unsafe.Add(a, uint32(i+48+bl)))
	af = Fn6702(m, ae, du)
	a = m.M
	if af == 0 {
		goto K
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[237])))
	hM = m.Env.PyDict_SetItem(m, hL, du, af)
	a = m.M
	if hM < 0 {
		goto K
	}
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto L
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	dx = bl + 4
	if dx != 24 {
		bl = dx
		goto aH
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto M
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	bm = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[237])))
	hO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[286])))
	hP = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[287])))
	hQ = m.Env.PyDict_SetItem(m, hN, hO, hP)
	a = m.M
	if 0 <= hQ {
		goto aI
	}
	g = 1
	h = 14
	goto b
K:
	c = 12
	f = ae
	d = af
	e = 0
	goto a
aI:
	bn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[237])))
	hS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[288])))
	hT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[289])))
	hU = m.Env.PyDict_SetItem(m, hR, hS, hT)
	a = m.M
	if !(0 <= hU) {
		g = 1
		h = 68
		goto b
	}
	bo = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[237])))
	hW = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[290])))
	hX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[291])))
	hY = m.Env.PyDict_SetItem(m, hV, hW, hX)
	a = m.M
	if !(0 <= hY) {
		g = 1
		h = 85
		goto b
	}
	bp = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[237])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[292])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[293])))
	h2 = m.Env.PyDict_SetItem(m, hZ, h0, h1)
	a = m.M
	if !(0 <= h2) {
		g = 1
		h = 105
		goto b
	}
	bq = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[237])))
	h4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[294])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[295])))
	h6 = m.Env.PyDict_SetItem(m, h3, h4, h5)
	a = m.M
	if !(0 <= h6) {
		g = 1
		h = 116
		goto b
	}
	br = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[237])))
	h8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[296])))
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[297])))
	ia = m.Env.PyDict_SetItem(m, h7, h8, h9)
	a = m.M
	if !(0 <= ia) {
		g = 1
		h = 121
		goto b
	}
	bs = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[298])))
	ic = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[299])))
	id = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[300])))
	b = Fn6703(m, ib, ic, id)
	a = m.M
	if b == 0 {
		g = 1
		h = 127
		goto b
	}
	N = 139
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		o = N
		p = b
		goto d
	}
	dA = 0
	dB = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[301])))
	ig = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[280])))
	ih = m.Env.PyDict_SetItem(m, k, ie, ig)
	a = m.M
	if ih < dA {
		c = N
		f = b
		d = k
		e = dA
		goto a
	}
	dC = 0
	dD = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[302])))
	ij = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[303])))
	ik = m.Env.PyDict_SetItem(m, k, ii, ij)
	a = m.M
	if ik < dC {
		c = N
		f = b
		d = k
		e = dC
		goto a
	}
	dE = 0
	dF = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[304])))
	im = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[305])))
	in = m.Env.PyDict_SetItem(m, k, il, im)
	a = m.M
	if in < dE {
		c = N
		f = b
		d = k
		e = dE
		goto a
	}
	dG = 0
	dH = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[306])))
	ip = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[307])))
	iq = m.Env.PyDict_SetItem(m, k, io, ip)
	a = m.M
	if iq < dG {
		c = N
		f = b
		d = k
		e = dG
		goto a
	}
	aQ = 0
	ap = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[308])))
	is = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[299])))
	it = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[237])))
	iu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[309])))
	x = Fn6704(m, ap+770064, aQ, ir, aQ, is, it, iu)
	a = m.M
	if x == aQ {
		c = N
		f = b
		d = k
		e = aQ
		goto a
	}
	iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	iw = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bt
	dI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dI + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = k
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
	if aq == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iy = m.G9
	iz = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[311])))
	if ix != iy {
		goto aK
	}
	iA = m.Env.PyDict_SetItem(m, b, dJ, x)
	a = m.M
	dK = iA
aL:
	dL = 0
	if dL <= dK {
		goto aM
	}
	c = N
	f = b
	d = dL
	e = x
	goto a
aK:
	iB = m.Env.PyObject_SetItem(m, b, dJ, x)
	a = m.M
	dK = iB
	goto aL
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dM {
		goto N
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dN
	if dN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	O = 149
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		o = O
		p = b
		goto d
	}
	dO = 0
	dP = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[312])))
	iD = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[284])))
	iE = m.Env.PyDict_SetItem(m, l, iC, iD)
	a = m.M
	if iE < dO {
		c = O
		f = b
		d = dO
		e = l
		goto a
	}
	dQ = 0
	dR = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[313])))
	iG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[283])))
	iH = m.Env.PyDict_SetItem(m, l, iF, iG)
	a = m.M
	if iH < dQ {
		c = O
		f = b
		d = dQ
		e = l
		goto a
	}
	dS = 0
	dT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[314])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[315])))
	iK = m.Env.PyDict_SetItem(m, l, iI, iJ)
	a = m.M
	if iK < dS {
		c = O
		f = b
		d = dS
		e = l
		goto a
	}
	dU = 0
	dV = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[306])))
	iM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[307])))
	iN = m.Env.PyDict_SetItem(m, l, iL, iM)
	a = m.M
	if iN < dU {
		c = O
		f = b
		d = dU
		e = l
		goto a
	}
	bu = 0
	ar = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[316])))
	iP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[299])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[237])))
	iR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[317])))
	z = Fn6704(m, ar+770080, 8, iO, bu, iP, iQ, iR)
	a = m.M
	if z == bu {
		c = O
		f = b
		d = bu
		e = l
		goto a
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = l
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	if as == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iU = m.G9
	iV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[318])))
	if iT != iU {
		goto aN
	}
	iW = m.Env.PyDict_SetItem(m, b, dW, z)
	a = m.M
	dX = iW
aO:
	dY = 0
	if dY <= dX {
		goto aP
	}
	c = O
	f = b
	d = z
	e = dY
	goto a
aN:
	iX = m.Env.PyObject_SetItem(m, b, dW, z)
	a = m.M
	dX = iX
	goto aO
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dZ {
		goto O
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	H = 188
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		o = H
		p = b
		goto d
	}
	d1 = 0
	d2 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[319])))
	iZ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[320])))
	i0 = m.Env.PyDict_SetItem(m, j, iY, iZ)
	a = m.M
	if i0 < d1 {
		c = H
		f = b
		d = j
		e = d1
		goto a
	}
	d3 = 0
	d4 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[321])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[322])))
	i3 = m.Env.PyDict_SetItem(m, j, i1, i2)
	a = m.M
	if i3 < d3 {
		c = H
		f = b
		d = j
		e = d3
		goto a
	}
	d5 = 0
	d6 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[323])))
	i5 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[320])))
	i6 = m.Env.PyDict_SetItem(m, j, i4, i5)
	a = m.M
	if i6 < d5 {
		c = H
		f = b
		d = j
		e = d5
		goto a
	}
	d7 = 0
	d8 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[324])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[320])))
	i9 = m.Env.PyDict_SetItem(m, j, i7, i8)
	a = m.M
	if i9 < d7 {
		c = H
		f = b
		d = j
		e = d7
		goto a
	}
	d9 = 0
	ea = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[306])))
	jb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[322])))
	jc = m.Env.PyDict_SetItem(m, j, ja, jb)
	a = m.M
	if jc < d9 {
		c = H
		f = b
		d = j
		e = d9
		goto a
	}
	aR = 0
	at = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[325])))
	je = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[299])))
	jf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[237])))
	jg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[326])))
	A = Fn6704(m, at+770096, aR, jd, aR, je, jf, jg)
	a = m.M
	if A == aR {
		c = H
		f = b
		d = j
		e = aR
		goto a
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = j
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	if au == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jj = m.G9
	jk = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[327])))
	if ji != jj {
		goto aQ
	}
	jl = m.Env.PyDict_SetItem(m, b, eb, A)
	a = m.M
	ec = jl
aR:
	ed = 0
	if ed <= ec {
		goto aS
	}
	c = H
	f = b
	d = ed
	e = A
	goto a
aQ:
	jm = m.Env.PyObject_SetItem(m, b, eb, A)
	a = m.M
	ec = jm
	goto aR
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto P
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	if ef != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	ag = 199
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		o = ag
		p = b
		goto d
	}
	eg = 0
	eh = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[328])))
	jo = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[329])))
	jp = m.Env.PyDict_SetItem(m, r, jn, jo)
	a = m.M
	if jp < eg {
		c = ag
		f = b
		d = eg
		e = r
		goto a
	}
	ei = 0
	ej = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[330])))
	jr = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[305])))
	js = m.Env.PyDict_SetItem(m, r, jq, jr)
	a = m.M
	if js < ei {
		c = ag
		f = b
		d = ei
		e = r
		goto a
	}
	ek = 0
	el = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[306])))
	ju = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[322])))
	jv = m.Env.PyDict_SetItem(m, r, jt, ju)
	a = m.M
	if jv < ek {
		c = ag
		f = b
		d = ek
		e = r
		goto a
	}
	aS = 0
	av = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[331])))
	jx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[299])))
	jy = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[237])))
	jz = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[332])))
	B = Fn6704(m, av+770112, aS, jw, aS, jx, jy, jz)
	a = m.M
	if B == aS {
		c = ag
		f = b
		d = aS
		e = r
		goto a
	}
	jA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = r
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	if aw == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jC = m.G9
	jD = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[333])))
	if jB != jC {
		goto aT
	}
	jE = m.Env.PyDict_SetItem(m, b, em, B)
	a = m.M
	en = jE
aU:
	eo = 0
	if eo <= en {
		goto aV
	}
	c = ag
	f = b
	d = B
	e = eo
	goto a
aT:
	jF = m.Env.PyObject_SetItem(m, b, em, B)
	a = m.M
	en = jF
	goto aU
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ah = 224
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		o = ah
		p = b
		goto d
	}
	er = 0
	es = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[334])))
	jH = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[335])))
	jI = m.Env.PyDict_SetItem(m, s, jG, jH)
	a = m.M
	if jI < er {
		c = ah
		f = b
		d = s
		e = er
		goto a
	}
	et = 0
	eu = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[336])))
	jK = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[320])))
	jL = m.Env.PyDict_SetItem(m, s, jJ, jK)
	a = m.M
	if jL < et {
		c = ah
		f = b
		d = s
		e = et
		goto a
	}
	ev = 0
	ew = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[306])))
	jN = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[322])))
	jO = m.Env.PyDict_SetItem(m, s, jM, jN)
	a = m.M
	if jO < ev {
		c = ah
		f = b
		d = s
		e = ev
		goto a
	}
	aT = 0
	ax = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[337])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[299])))
	jR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[237])))
	jS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[338])))
	y = Fn6704(m, ax+770128, aT, jP, aT, jQ, jR, jS)
	a = m.M
	if y == aT {
		c = ah
		f = b
		d = s
		e = aT
		goto a
	}
	jT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	jU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = bv
	ex = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ex {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ex + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	if ay == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jW = m.G9
	jX = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[340])))
	if jV != jW {
		goto aX
	}
	jY = m.Env.PyDict_SetItem(m, b, ey, y)
	a = m.M
	ez = jY
aY:
	eA = 0
	if eA <= ez {
		goto aZ
	}
	c = ah
	f = b
	d = eA
	e = y
	goto a
aX:
	jZ = m.Env.PyObject_SetItem(m, b, ey, y)
	a = m.M
	ez = jZ
	goto aY
aZ:
	eB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eB {
		goto R
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eC
	if eC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	az = 246
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		o = az
		p = b
		goto d
	}
	eD = 0
	eE = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[334])))
	j1 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[335])))
	j2 = m.Env.PyDict_SetItem(m, v, j0, j1)
	a = m.M
	if j2 < eD {
		c = az
		f = b
		d = eD
		e = v
		goto a
	}
	eF = 0
	eG = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[306])))
	j4 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[322])))
	j5 = m.Env.PyDict_SetItem(m, v, j3, j4)
	a = m.M
	if j5 < eF {
		c = az
		f = b
		d = eF
		e = v
		goto a
	}
	aU = 0
	aA = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[341])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[299])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[237])))
	j9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[342])))
	C = Fn6704(m, aA+770144, aU, j6, aU, j7, j8, j9)
	a = m.M
	if C == aU {
		c = az
		f = b
		d = aU
		e = v
		goto a
	}
	ka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = v
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	if aB == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G9
	kd = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[343])))
	if kb != kc {
		goto a0
	}
	ke = m.Env.PyDict_SetItem(m, b, eH, C)
	a = m.M
	eI = ke
a1:
	eJ = 0
	if eJ <= eI {
		goto a2
	}
	c = az
	f = b
	d = C
	e = eJ
	goto a
a0:
	kf = m.Env.PyObject_SetItem(m, b, eH, C)
	a = m.M
	eI = kf
	goto a1
a2:
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	ai = 249
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		o = ai
		p = b
		goto d
	}
	eM = 0
	eN = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[344])))
	kh = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[274])))
	ki = m.Env.PyDict_SetItem(m, t, kg, kh)
	a = m.M
	if ki < eM {
		c = ai
		f = b
		d = t
		e = eM
		goto a
	}
	eO = 0
	eP = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[334])))
	kk = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[335])))
	kl = m.Env.PyDict_SetItem(m, t, kj, kk)
	a = m.M
	if kl < eO {
		c = ai
		f = b
		d = t
		e = eO
		goto a
	}
	eQ = 0
	eR = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[306])))
	kn = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[278])))
	ko = m.Env.PyDict_SetItem(m, t, km, kn)
	a = m.M
	if ko < eQ {
		c = ai
		f = b
		d = t
		e = eQ
		goto a
	}
	aV = 0
	aC = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[345])))
	kq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[299])))
	kr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[237])))
	ks = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[346])))
	D = Fn6704(m, aC+770160, aV, kp, aV, kq, kr, ks)
	a = m.M
	if D == aV {
		c = ai
		f = b
		d = t
		e = aV
		goto a
	}
	kt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = t
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
	if aD == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kv = m.G9
	kw = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[347])))
	if ku != kv {
		goto a3
	}
	kx = m.Env.PyDict_SetItem(m, b, eS, D)
	a = m.M
	eT = kx
a4:
	eU = 0
	if eU <= eT {
		goto a5
	}
	c = ai
	f = b
	d = eU
	e = D
	goto a
a3:
	ky = m.Env.PyObject_SetItem(m, b, eS, D)
	a = m.M
	eT = ky
	goto a4
a5:
	eV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	aj = 258
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		o = aj
		p = b
		goto d
	}
	eX = 0
	eY = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[344])))
	kA = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[274])))
	kB = m.Env.PyDict_SetItem(m, u, kz, kA)
	a = m.M
	if kB < eX {
		c = aj
		f = b
		d = eX
		e = u
		goto a
	}
	eZ = 0
	e0 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[334])))
	kD = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[335])))
	kE = m.Env.PyDict_SetItem(m, u, kC, kD)
	a = m.M
	if kE < eZ {
		c = aj
		f = b
		d = eZ
		e = u
		goto a
	}
	e1 = 0
	e2 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[306])))
	kG = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[278])))
	kH = m.Env.PyDict_SetItem(m, u, kF, kG)
	a = m.M
	if kH < e1 {
		c = aj
		f = b
		d = e1
		e = u
		goto a
	}
	aW = 0
	aE = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[348])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[299])))
	kK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[237])))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[349])))
	E = Fn6704(m, aE+770176, aW, kI, aW, kJ, kK, kL)
	a = m.M
	if E == aW {
		c = aj
		f = b
		d = aW
		e = u
		goto a
	}
	kM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF + 1
	if aF == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kO = m.G9
	kP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[350])))
	if kN != kO {
		goto a6
	}
	kQ = m.Env.PyDict_SetItem(m, b, e3, E)
	a = m.M
	e4 = kQ
a7:
	e5 = 0
	if e5 <= e4 {
		goto a8
	}
	c = aj
	f = b
	d = E
	e = e5
	goto a
a6:
	kR = m.Env.PyObject_SetItem(m, b, e3, E)
	a = m.M
	e4 = kR
	goto a7
a8:
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	e8 = 127
	e9 = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[298])))
	kT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[240])))
	P = Fn6705(m, kS, kT, b)
	a = m.M
	if P == 0 {
		o = e8
		p = b
		goto d
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fa = 0
	fb = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[237])))
	kW = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[298])))
	kX = m.Env.PyDict_SetItem(m, kV, kW, P)
	a = m.M
	if kX < fa {
		c = e8
		f = b
		d = P
		e = fa
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fc {
		goto V
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fd
	if fd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fe {
		goto W
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ff
	if ff != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		goto c
	}
	fg = 0
	fh = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[237])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[351])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, ak)
	a = m.M
	if !(fg <= k0) {
		c = 1
		f = ak
		d = 0
		e = fg
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fi {
		goto f
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fj
	if fj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
ab:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 != 0 {
		goto f
	}
	k9 = m.G1
	la = m.G3
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	m.Env.PyErr_SetString(m, lb, k9+14326)
	a = m.M
	goto f
ad:
	fA = 0
	goto ae
}
func Fn10531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, d, e, f, n, o, p, q, r, s, t, u, g, h int32
	var i, v int32
	var w, x, j, k int64
	var y float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G25
	if c != l {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto e
	}
	i = h
f:
	v = m.Env.PyLong_FromLong(m, i+1)
	a = m.M
	return v
a:
	return g
b:
	s = m.G22
	if c != s {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyFloat_FromDouble(m, base.F64_add(y, float64(1)))
	a = m.M
	return t
c:
	e = b & 2
	f = int32(uint32(b) >> 3)
	if f == 1 {
		goto d
	}
	if f != 2 {
		goto h
	}
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	j = w<<30 | x
	if e != 0 {
		goto i
	}
	k = j
j:
	n = m.Env.PyLong_FromLongLong(m, k+1)
	a = m.M
	return n
h:
	o = m.G25
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return r
i:
	k = 0 - j
	goto j
g:
	u = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	g = u
	goto a
e:
	i = 0 - h
	goto f
}
func Fn11612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, gG, b, bj, bk, bl, b7, bm, b8, bn, b9, bo, ca, bp, cb, gH int32
	var gI, cc, gJ, cd, gK, ce, al, cf, gL, cg, gM, ch, am, gN, bq, gO int32
	var br, gP, aG, ci, cj, aH, ck, bs, bt, bu, cl, bv, cm, bw, cn, gQ int32
	var co, gR, cp, bx, gS, cq, gT, cr, an, gU, cs, ct, gV, gW, gX, x int32
	var y, U, d, h, cu, by, cv, bz, gY, gZ, cw, g0, g1, cx, ao, cy int32
	var cz, cA, cB, cC, e, cD, g2, bA, g3, ap, cE, cF, g4, g5, g6, aI int32
	var bB, bC, aq, cG, cH, cI, cJ, cK, cL, g7, bD, g8, ar, cM, cN, g9 int32
	var ha, hb, cO, bE, z, hc, hd, aJ, bF, cP, cQ, cR, cS, as, V, cT int32
	var cU, p, cV, cW, cX, cY, bG, cZ, c0, he, hf, bH, c1, bI, c2, c3 int32
	var c4, at, au, c5, c, hg, c6, hh, c7, hi, hj, l, c8, hk, hl, hm int32
	var hn, c9, da, db, dc, dd, bJ, ho, hp, hq, hr, W, aK, X, de, df int32
	var hs, dg, ht, dh, hu, hv, n, hw, hx, hy, hz, di, dj, dk, dl, dm int32
	var bK, dn, hA, hB, hC, hD, Y, aL, Z, do, dp, hE, hF, dq, hG, dr int32
	var hH, hI, ds, dt, hJ, hK, du, hL, dv, hM, hN, dw, dx, dy, B, hO int32
	var dz, hP, dA, hQ, hR, dB, dC, dD, dE, hS, dF, hT, dG, hU, hV, q int32
	var hW, dH, dI, C, hX, dJ, dK, hY, hZ, dL, f, dM, h0, dN, dO, D int32
	var dP, dQ, dR, aM, h1, E, dS, h2, aN, aO, dT, dU, dV, dW, av, aa int32
	var dX, dY, dZ, aP, d0, d1, d2, d3, d4, d5, d6, d7, d8, aQ, h3, bL int32
	var F, h4, d9, bM, ea, bN, eb, h5, G, i, j, ec, ed, h6, A, ee int32
	var h7, h8, u, ef, eg, eh, ei, bO, h9, ej, ek, H, ia, el, em, ib int32
	var ic, en, id, ie, bP, bQ, eo, ep, r, s, k, ig, eq, er, I, es int32
	var et, eu, aR, ih, J, ev, ii, aS, bR, ew, ex, ey, ez, aw, ab, eA int32
	var eB, eC, g, eD, eE, eF, eG, eH, eI, eJ, aT, ij, bS, K, ik, eK int32
	var bT, eL, bU, eM, il, aU, aV, aW, eN, im, in, aX, eO, eP, eQ, eR int32
	var eS, bV, io, ip, aY, eT, eU, eV, eW, eX, bW, bX, bY, ax, v, eY int32
	var eZ, e0, e1, iq, ir, is, it, iu, bZ, e2, e3, iv, b0, iw, ix, b1 int32
	var e4, e5, L, ac, N, aZ, e6, e7, e8, a0, e9, fa, fb, fc, fd, a1 int32
	var fe, ff, fg, w, ad, ae, af, iy, fh, iz, iA, iB, fi, iC, iD, iE int32
	var iF, o, fj, fk, fl, fm, iG, iH, iI, iJ, iK, b2, fn, fo, iL, a2 int32
	var a3, fp, a4, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, a5, fF, fG, fH, fI, fJ, fK, fL, b3, fM, fN, fO, fP, fQ int32
	var fR, iM, fS, iN, fT, iO, iP, iQ, fU, iR, iS, iT, iU, ag, fV, fW int32
	var fX, fY, fZ, f0, O, f1, f2, f3, f4, f5, P, ah, b4, b5, ay, az int32
	var aA, aB, aC, a6, f6, f7, Q, R, S, t, T, a7, f8, f9, ga, gb int32
	var gc, ai, aj, ak, aD, gd, ge, gf, gg, gh, gi, a8, gj, gk, a9, gl int32
	var gm, ba, gn, gp, bb, gq, gr, bc, gs, gt, b6, bd, iV, iW, iX, be int32
	var gu, gv, bf, gw, gx, bg, gy, gz, bh, gA, gB, bi, gC, gD, gE, aE int32
	var gF, iY, iZ, i0 int64
	_, _, _ = gU, gX, iX
	aF = 0
	gG = m.G0
	b = gG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gF
	bj = m.G1
	iY = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i0
	if l3 == aF {
		goto ab
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto l
	}
	if bk == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 21708
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21592
	gU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a3
	}
	cs = an + 4913
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 3 {
		goto a5
	}
	ct = 5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, an+102398, b)
	a = m.M
g:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == 0 {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gw {
		goto m
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gx
	if gx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto n
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gy {
		goto n
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gz
	if gz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gA {
		goto o
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gB
	if gB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto p
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gC {
		goto p
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gD
	if gD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
p:
	gE = m.G1
	Fn11252(m, gE+21692, 2033, gE+2891)
	a = m.M
	aE = 0
h:
	m.G0 = b + 128
	return aE
l:
	be = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if be == 0 {
		goto g
	}
	gu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gu {
		goto g
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gv
	if gv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 21708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 21592
	iV = m.G15
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, bd+102398, b+32)
	a = m.M
	goto l
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		bz = by
		goto a7
	}
	cv = by + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	bz = cv
a7:
	gY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+87)))
	if gZ&16 != 0 {
		goto a8
	}
	e = h
r:
	cD = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[355])))
	bA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[356])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bA, g3)
	a = m.M
	if ap == 0 {
		goto a9
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	aq = ap
bb:
	cG = m.Env.PyObject_IsInstance(m, U, aq)
	a = m.M
	if cG != -1 {
		goto bc
	}
	at = 0
	au = 2042
i:
	c5 = 0
	ay = e
	az = c5
	aA = c5
	aB = at
	aC = au
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto s
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f6 {
		goto s
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f7
	if f7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	Q = az
	R = aA
	S = ay
	t = aB
	T = aC
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto t
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f8 {
		goto t
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f9
	if f9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	ga = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ga {
		goto u
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gb
	if gb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	gc = m.G1
	Fn11252(m, gc+21692, T, gc+2891)
	a = m.M
	ai = 0
	aj = Q
	ak = R
	aD = S
ah:
	if aj == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if ak == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	gh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gh {
		goto ai
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gi
	if gi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto x
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gj {
		goto x
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gk
	if gk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gl {
		goto y
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gm
	if gm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gn {
		goto z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gp
	if gp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gq {
		goto A
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gr
	if gr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		aE = ai
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gs {
		aE = ai
		goto h
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gt
	if gt != 0 {
		aE = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aE = ai
	goto h
ab:
	switch l2 + -3 {
	case 0:
		bs = aF
		bt = 0
		goto aj
	case 1:
		cj = aF
		goto ak
	case 2:
		goto bd
	default:
		goto a2
	}
ac:
	gH = m.G1
	gI = Fn11405(m, l3, l1+l2<<2, b+64, b+96, l2, bk, gH+21708)
	a = m.M
	if gI < 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cc != 0 {
		al = cc
		goto be
	}
	gJ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cd {
		goto bf
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = cd + 1
bf:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	al = ce
be:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cf != 0 {
		am = cf
		goto bg
	}
	gL = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cg {
		goto bh
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cg + 1
bh:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	am = ch
bg:
	if 2 < uint32(l2) {
		x = am
		y = al
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gN != 0 {
		goto bi
	}
	b6 = l2
	goto q
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	goto ac
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	goto ad
af:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b9 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	goto ae
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b8 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b8 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	goto af
a1:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b7 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b7 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	goto ag
bi:
	bq = l2 + 1
	if bq == 3 {
		x = am
		y = al
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b+96+bq<<2)))
	if gO == 0 {
		b6 = bq
		goto q
	}
	br = l2 + 2
	if br == 3 {
		x = am
		y = al
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b+96+br<<2)))
	if gP == 0 {
		b6 = br
		goto q
	}
	x = am
	y = al
	goto c
aj:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cl + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cm + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cn {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cn + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bt != 0 {
		bx = bt
		goto br
	}
	gQ = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < co {
		goto bs
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = co + 1
bs:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	bx = cp
br:
	if bs != 0 {
		x = bs
		y = bx
		goto c
	}
	gS = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < cq {
		goto bt
	}
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(gT))) = cq + 1
bt:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	x = cr
	y = bx
	goto c
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ck {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ck + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	bs = cj
	bt = aH
	goto aj
bd:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ci {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ci + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	cj = aG
	goto ak
a3:
	cs = an + 5666
	goto a4
a5:
	ct = 3
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	if 1073741823 < bz {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
bw:
	cw = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cx = 0
	ao = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ao == 0 {
		cA = 0
		ay = h
		az = cA
		aA = cA
		aB = cx
		aC = 2041
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		e = ao
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		e = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ao
	goto r
a9:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto am
	}
	g4 = m.G17
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, cF, g5)
	a = m.M
	if g6 != 0 {
		goto bx
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	Q = aI
	R = aI
	S = e
	t = aI
	T = 2042
	goto d
am:
	bB = Fn11271(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bB != 0 {
		aq = bB
		goto bb
	}
	bC = 0
	Q = bC
	R = bC
	S = e
	t = bC
	T = 2042
	goto d
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
B:
	hg = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[359])))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if c7 == 0 {
		goto by
	}
	hi = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, d, c6)
	a = m.M
	l = hi
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	c8 = 0
	if l != 0 {
		goto bA
	}
	Q = c
	R = 0
	S = e
	t = c8
	T = 2047
	goto d
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto an
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
an:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	if cG == cJ {
		goto bB
	}
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cK {
		c = U
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cK + 1
	c = U
	goto B
bB:
	cL = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[355])))
	bD = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[356])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bD, g8)
	a = m.M
	if ar == 0 {
		goto bC
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	z = ar
bE:
	hc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hd = m.G28
	if hc == hd {
		goto bF
	}
	as = z
	V = 0
	cT = b + 68
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	p = Fn11261(m, as, cT, cU)
	a = m.M
	if V == 0 {
		goto C
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	cZ = 2045
	if p == bG {
		at = bG
		au = cZ
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c0 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bH = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c1 < 1073741824 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
D:
	if bH != 0 {
		c = bH
		goto B
	}
	at = 0
	au = cZ
	goto i
bC:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto ap
	}
	g9 = m.G17
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, cN, ha)
	a = m.M
	if hb != 0 {
		goto bJ
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	at = cO
	au = 2045
	goto i
ap:
	bE = Fn11271(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	if bE != 0 {
		z = bE
		goto bE
	}
	at = 0
	au = 2045
	goto i
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bF:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cP + 1
bK:
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cQ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cQ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	as = aJ
	V = bF
	cT = b + 64
	cU = 2
	goto bG
bI:
	bI = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c3 = bI
bN:
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto D
bM:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto D
	}
	c3 = c2
	goto bN
by:
	hj = m.Env.PyObject_GetAttr(m, d, c6)
	a = m.M
	l = hj
	goto bz
bA:
	hk = m.G23
	if l == hk {
		goto ar
	}
	hl = m.G24
	if l == hl {
		goto ar
	}
	hm = m.G5
	if l != hm {
		goto bO
	}
ar:
	hn = m.G23
	db = base.B2i32(l == hn)
bP:
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto as
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dd
	if dd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if db != 0 {
		goto bQ
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp
	hq = m.G35
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	W = Fn11261(m, hr, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	aK = 2048
	if W == bJ {
		b4 = bJ
		b5 = aK
		goto at
	}
	X = 0
	Fn11302(m, W, X, X, X)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		P = X
		ah = aK
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		P = X
		ah = aK
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	P = X
	ah = aK
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	b4 = P
	b5 = ah
at:
	Q = c
	R = 0
	S = e
	t = b4
	T = b5
	goto d
au:
	f5 = 0
	Q = c
	R = f5
	S = e
	t = f5
	T = f4
	goto d
e:
	f1 = m.G5
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < f2 {
		ai = f1
		aj = c
		ak = O
		aD = e
		goto ah
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = f2 + 1
	ai = f3
	aj = c
	ak = O
	aD = e
	goto ah
av:
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	O = fZ
	goto e
k:
	if i == 0 {
		goto E
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto E
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto F
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	iM = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[362])))
	iN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(iN)+64))
	if fT != 0 {
		goto bR
	}
	iO = m.Env.PyObject_Call(m, f, fS, int32(0))
	a = m.M
	ag = iO
aw:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if ag != 0 {
		goto bS
	}
	ay = e
	az = c
	aA = g
	aB = 0
	aC = 2062
	goto j
bT:
	Fn11230(m, bW)
	a = m.M
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	Fn11230(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b3
	Fn11230(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	Fn11254(m, aT, aV, aU, aW)
	a = m.M
	goto k
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aZ == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e6 {
		goto I
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7
	if e7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e8
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a0 == e8 {
		goto J
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto J
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fb
	if ac == fb {
		goto K
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto K
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a1 == 0 {
		goto L
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fe {
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ff
	if ff != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	fg = m.G1
	Fn11252(m, fg+21692, 2063, fg+2891)
	a = m.M
	Fn11253(m, aQ, b+116, b+124, b+120)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if af == 0 {
		a3 = w
		goto M
	}
	iy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iy)+64))
	if fh != 0 {
		goto bU
	}
	iz = m.Env.PyObject_Call(m, f, af, int32(0))
	a = m.M
	o = iz
ay:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fj {
		goto az
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fk
	if fk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	fl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aA:
	if o == 0 {
		a3 = w
		goto M
	}
	iG = m.G23
	if o == iG {
		goto aB
	}
	iH = m.G24
	if o == iH {
		goto aB
	}
	iI = m.G5
	if o != iI {
		goto bV
	}
aB:
	iJ = m.G23
	b2 = base.B2i32(o == iJ)
bW:
	fn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	if b2 < 0 {
		a3 = w
		goto M
	}
	if b2 != 0 {
		goto bX
	}
	iL = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11293(m, iL, w, ad, ae)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = a2
M:
	fp = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = G
	if a4 == 0 {
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fq {
		goto N
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fr
	if fr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto O
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	fu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fu {
		goto P
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fv
	if fv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	ay = e
	az = c
	aA = N
	aB = a3
	aC = 2062
	goto j
b:
	ac = L
	N = 0
	goto H
Q:
	ig = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[363])))
	I = m.Env.X_PyType_Lookup(m, eq, er)
	a = m.M
	if I == 0 {
		goto bY
	}
	es = *(*int32)(unsafe.Add(a, uint32(I)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+136))
	if et != 0 {
		goto bZ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eu {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eu + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = I
	ev = es
b1:
	ii = m.G28
	if ev == ii {
		goto b2
	}
	aw = J
	ab = 0
	eA = b + 68
	eB = -2147483648
b3:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	g = Fn11261(m, aw, eA, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if ab == eC {
		goto R
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto R
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eH
	if g == eH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto aE
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bS = ij
b4:
	K = *(*int32)(unsafe.Add(a, uint32(bS)))
	if K == 0 {
		goto b5
	}
	ik = m.G5
	if K != ik {
		goto b6
	}
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if eK != 0 {
		bS = eK
		goto b4
	}
	bT = 0
	aU = bT
	aV = bT
	aW = bT
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eN {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eN + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aX = m.Env.PyObject_VectorcallMethod(m, in, b+64, int32(-2147483646), int32(0))
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eQ
	if aX == eQ {
		goto b9
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aG:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	Fn11230(m, aV)
	a = m.M
	Fn11230(m, aU)
	a = m.M
	Fn11230(m, aW)
	a = m.M
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[362])))
	aY = Fn11303(m, k, ip, bV)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eT {
		goto aH
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eU
	if eU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	if aY == 0 {
		ac = bV
		N = g
		goto H
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eV {
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eW
	if eW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto k
a:
	ay = e
	az = c
	aA = 0
	aB = r
	aC = s
	goto j
bO:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if c9 <= da {
		db = da
		goto bP
	}
	r = c9
	s = 2047
	goto a
bQ:
	hs = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[365])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dh == 0 {
		goto ca
	}
	hu = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, d, dg)
	a = m.M
	n = hu
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto cc
	}
	Q = c
	R = 0
	S = e
	t = c8
	T = 2050
	goto d
ca:
	hv = m.Env.PyObject_GetAttr(m, d, dg)
	a = m.M
	n = hv
	goto cb
cc:
	hw = m.G23
	if n == hw {
		goto aI
	}
	hx = m.G24
	if n == hx {
		goto aI
	}
	hy = m.G5
	if n != hy {
		goto cd
	}
aI:
	hz = m.G23
	dk = base.B2i32(n == hz)
ce:
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto aJ
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if dk == bK {
		goto cf
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hB
	hC = m.G35
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	Y = Fn11261(m, hD, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	aL = 2051
	if Y == dn {
		b4 = bK
		b5 = aL
		goto at
	}
	Z = 0
	Fn11302(m, Y, Z, Z, Z)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < do {
		P = Z
		ah = aL
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dp
	if dp != 0 {
		P = Z
		ah = aL
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = Z
	ah = aL
	goto f
cd:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if di <= dj {
		dk = dj
		goto ce
	}
	r = di
	s = 2050
	goto a
cf:
	hE = m.G5
	if y == hE {
		goto cg
	}
	hF = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[367])))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hG)+76))
	if dr == 0 {
		goto ch
	}
	hH = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, c, dq, y)
	a = m.M
	ds = hH
ci:
	dt = 0
	if !(dt <= ds) {
		r = dt
		s = 2056
		goto a
	}
cg:
	hJ = m.G5
	if x == hJ {
		goto aK
	}
	hK = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[368])))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hL)+76))
	if dv == 0 {
		goto cj
	}
	hM = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, x)
	a = m.M
	dw = hM
ck:
	dx = 0
	if dx <= dw {
		goto aK
	}
	r = dx
	s = 2059
	goto a
ch:
	hI = m.Env.PyObject_SetAttr(m, c, dq, y)
	a = m.M
	ds = hI
	goto ci
aK:
	dy = m.Env.PyObject_Size(m, e)
	a = m.M
	if dy != -1 {
		goto cl
	}
	r = 0
	s = 2061
	goto a
cj:
	hN = m.Env.PyObject_SetAttr(m, c, du, x)
	a = m.M
	dw = hN
	goto ck
cl:
	B = m.Env.PyLong_FromSsize_t(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		f4 = 2061
		goto au
	}
	hO = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[369])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hP)+76))
	if dA == 0 {
		goto cm
	}
	hQ = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, B)
	a = m.M
	dB = hQ
cn:
	dC = 0
	if dC <= dB {
		goto co
	}
	r = dC
	s = 2061
	goto a
cm:
	hR = m.Env.PyObject_SetAttr(m, c, dz, B)
	a = m.M
	dB = hR
	goto cn
co:
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto aL
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	hS = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[370])))
	hT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dG == 0 {
		goto cp
	}
	hU = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	q = hU
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != 0 {
		goto cr
	}
	f4 = 2062
	goto au
cp:
	hV = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	q = hV
	goto cq
cr:
	hW = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[371])))
	C = m.Env.X_PyType_Lookup(m, dH, dI)
	a = m.M
	if C == 0 {
		goto cs
	}
	hX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hX)+136))
	if dJ != 0 {
		goto ct
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		f = C
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dK + 1
	f = C
aM:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	h0 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[363])))
	D = m.Env.X_PyType_Lookup(m, dN, dO)
	a = m.M
	if D == dM {
		goto cu
	}
	dP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+136))
	if dQ != 0 {
		goto cv
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dR + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	E = D
	dS = dP
cx:
	h2 = m.G28
	if dS == h2 {
		goto cy
	}
	av = E
	aa = 0
	dX = b + 68
	dY = -2147483648
cz:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	aP = Fn11261(m, av, dX, dY)
	a = m.M
	if aa == dZ {
		goto T
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto aN
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aN:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	if aP == d4 {
		goto U
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto aO
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aO:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		goto aP
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	bL = h3
cA:
	F = *(*int32)(unsafe.Add(a, uint32(bL)))
	if F == 0 {
		goto cB
	}
	h4 = m.G5
	if F != h4 {
		goto cC
	}
cB:
	d9 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if d9 != 0 {
		bL = d9
		goto cA
	}
	bM = 0
	G = bM
	i = bM
	j = bM
cD:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ec + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ed = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h6
	A = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	if A == 0 {
		L = d
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ee + 1
cF:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[374])))
	u = m.Env.PyObject_VectorcallMethod(m, h8, b+64, int32(-2147483646), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		goto aQ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aR
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aR:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	if u == bO {
		L = bO
		goto b
	}
	h9 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[371])))
	H = m.Env.X_PyType_Lookup(m, ej, ek)
	a = m.M
	if H == 0 {
		goto cG
	}
	ia = *(*int32)(unsafe.Add(a, uint32(H)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ia)+136))
	if el != 0 {
		goto cH
	}
	em = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < em {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = em + 1
	k = H
	goto Q
aS:
	r = 0
	s = 2062
	goto a
ct:
	dL = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, C, q, dH)
	a = m.M
	if dL != 0 {
		f = dL
		goto aM
	}
	goto aS
cs:
	hY = m.G4
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	m.Env.PyErr_SetObject(m, hZ, dI)
	a = m.M
	goto aS
U:
	bP = 2062
	bQ = 0
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		r = bQ
		s = bP
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		r = bQ
		s = bP
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = bQ
	s = bP
	goto a
cu:
	id = m.G4
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	m.Env.PyErr_SetObject(m, ie, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto U
cv:
	aM = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, D, q, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	if aM == 0 {
		goto U
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	E = aM
	dS = h1
	goto cx
cy:
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dT {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dT + 1
cI:
	dU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dU {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dU + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto aT
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	av = aO
	aa = aN
	dX = b + 64
	dY = 1
	goto cz
cC:
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ea + 1
cK:
	bN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eb {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eb + 1
cL:
	h5 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = bN
	j = h5
	goto cD
cH:
	en = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, H, u, ej)
	a = m.M
	if en != 0 {
		k = en
		goto Q
	}
	L = 0
	goto b
cG:
	ib = m.G4
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetObject(m, ic, ek)
	a = m.M
	L = 0
	goto b
S:
	b1 = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e4 {
		L = b1
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e5
	if e5 != 0 {
		L = b1
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = b1
	goto b
bY:
	iw = m.G4
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetObject(m, ix, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto S
bZ:
	aR = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, I, u, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	if aR == 0 {
		goto S
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	J = aR
	ev = ih
	goto b1
b2:
	aS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ew {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ew + 1
cM:
	ex = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ex {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ex + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto aU
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	aw = aS
	ab = bR
	eA = b + 64
	eB = 1
	goto b3
b6:
	eL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eL + 1
cO:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eM {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eM + 1
cP:
	il = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	aU = K
	aV = bU
	aW = il
	goto b7
b9:
	eX = m.G1
	Fn11252(m, eX+21692, 2064, eX+2891)
	a = m.M
	Fn11253(m, aT, b+120, b+124, b+116)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	ax = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ax == 0 {
		goto V
	}
	v = Fn11303(m, k, ax, 0)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		goto aV
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	if eZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	e0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e0 {
		goto aW
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e1
	if e1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aW:
	if v == 0 {
		goto V
	}
	iq = m.G23
	if v == iq {
		goto aX
	}
	ir = m.G24
	if v == ir {
		goto aX
	}
	is = m.G5
	if v != is {
		goto cQ
	}
aX:
	it = m.G23
	bZ = base.B2i32(v == it)
cR:
	e2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e2 {
		goto aY
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e3
	if e3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	if bZ < 0 {
		goto V
	}
	if bZ != 0 {
		goto bT
	}
	iv = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11293(m, iv, bW, bX, bY)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b0
V:
	Fn11254(m, aT, aV, aU, aW)
	a = m.M
	ac = 0
	N = g
	goto H
cQ:
	iu = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bZ = iu
	goto cR
bX:
	if w == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fy
	if ad == fy {
		goto X
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		goto X
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fB
	if ae == fB {
		goto Y
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fC {
		goto Y
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fD
	if fD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	fE = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = G
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fF
	if a5 == fF {
		goto Z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fG {
		goto Z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fH
	if fH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	fI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fI {
		goto aa
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fJ
	if fJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if j == 0 {
		O = N
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		O = N
		goto e
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL == 0 {
		fZ = N
		f0 = j
		goto av
	}
	O = N
	goto e
bU:
	iA = m.G1
	iB = m.Env.Py_EnterRecursiveCall(m, iA+10679)
	a = m.M
	if iB != 0 {
		goto aZ
	}
	fi = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, f, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fi != 0 {
		o = fi
		goto ay
	}
	iC = m.Env.PyErr_Occurred(m)
	a = m.M
	if iC != 0 {
		goto aZ
	}
	iD = m.G1
	iE = m.G16
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	m.Env.PyErr_SetString(m, iF, iD+42561)
	a = m.M
aZ:
	o = 0
	goto ay
bV:
	iK = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	b2 = iK
	goto bW
bR:
	iP = m.G1
	iQ = m.Env.Py_EnterRecursiveCall(m, iP+10679)
	a = m.M
	if iQ != 0 {
		goto a0
	}
	fU = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, f, fS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fU != 0 {
		ag = fU
		goto aw
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR != 0 {
		goto a0
	}
	iS = m.G1
	iT = m.G16
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetString(m, iU, iS+42561)
	a = m.M
a0:
	ag = 0
	goto aw
bS:
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fX {
		O = g
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY
	if fY != 0 {
		O = g
		goto e
	}
	fZ = g
	f0 = ag
	goto av
}
