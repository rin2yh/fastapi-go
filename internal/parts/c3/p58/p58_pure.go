//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p57"
	"unsafe"
)

func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f9, b, ce, ga, aN, cf, bv, cg, bw, ch, bx, gb, gc, by, ci, bz int32
	var cj, aO, gd, ge, gf, bA, gg, gh, ck, bB, bC, cl, gi, cm, cn, bD int32
	var Y, Z, gj, gk, gl, gm, co, gn, bE, aa, aP, gp, gq, gr, p, cp int32
	var ab, cq, Q, ac, bF, d, cr, cs, gs, gt, ct, cu, cv, gu, gv, gw int32
	var gx, c, gy, cw, cx, gz, gA, gB, gC, cy, cz, gD, cA, gE, gF, gG int32
	var gH, gI, cB, cC, cD, gJ, cE, gK, cF, gL, cG, cH, cI, gM, cJ, cK int32
	var cL, e, cM, gN, gO, gP, cN, gQ, gR, gS, cO, gT, cP, gU, gV, q int32
	var gW, gX, gY, gZ, g0, cQ, cR, g1, g2, g3, aQ, bG, g4, cS, g5, cT int32
	var g6, g7, g8, cU, g9, bH, ha, al, cV, cW, hb, hc, hd, he, hf, cX int32
	var C, hg, hh, am, an, cY, cZ, bI, bJ, c0, c1, J, R, aR, aS, bK int32
	var s, c2, c3, c4, c5, c6, hi, c7, hj, hk, c8, aT, c9, bL, da, db int32
	var dc, hl, hm, dd, hn, bM, ho, ao, de, df, hp, hq, hr, hs, ht, dg int32
	var D, hu, hv, ap, aq, dh, di, bN, bO, dj, dk, K, S, aU, aV, bP int32
	var t, dl, dm, dn, do, dp, dq, dr, hw, hx, bQ, ds, bR, dt, du, dv int32
	var dw, hy, dx, hz, dy, hA, hB, bS, l, dz, dA, hC, hD, aW, dB, dC int32
	var hE, hF, hG, dD, L, hH, dE, hI, dF, hJ, hK, E, hL, dG, dH, hM int32
	var hN, ar, as, dI, dJ, bT, bU, dK, dL, T, at, aX, aY, dM, au, dN int32
	var dO, aZ, dP, bV, dQ, dR, dS, dT, hO, dU, hP, dV, hQ, hR, hS, dW int32
	var hT, bW, hU, av, dX, dY, hV, hW, hX, hY, hZ, dZ, a0, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, F, h0, h1, aw, ax, d8, d9, bX, bY, ea, eb int32
	var N, U, a1, a2, bZ, u, ec, ed, ee, ef, eg, h2, eh, h3, h4, v int32
	var ei, b0, ej, ek, el, h5, em, en, h6, h7, h8, h9, ia, b1, eo, ep int32
	var ib, ic, eq, er, es, id, ie, et, ig, eu, ih, w, b2, n, ii, ev int32
	var ew, ex, ij, ik, il, im, in, io, ip, a3, ey, ez, iq, eA, ir, eB int32
	var is, it, r, iu, iv, iw, ix, iy, eC, ad, ae, af, ag, ah, ai, eD int32
	var eE, eF, eG, iz, iA, iB, iC, O, iD, eH, iE, eI, iF, iG, G, eJ int32
	var eK, iH, iI, ay, az, eL, eM, b3, b4, eN, eO, V, aA, a4, a5, eP int32
	var aB, eQ, eR, a6, iJ, b5, eS, iK, eT, iL, iM, o, iN, iO, b6, eU int32
	var iP, iQ, a7, eV, eW, eX, eY, iR, iS, x, eZ, e0, e1, e2, iT, iU int32
	var b7, e3, b8, e4, e5, e6, e7, iV, e8, e9, iW, iX, y, fa, fb, fc int32
	var fd, iY, iZ, a8, fe, b9, ff, fg, fh, fi, i0, fj, i1, i2, a9, ba int32
	var fk, fl, ca, fm, fn, fo, fp, i3, fq, i4, i5, i6, P, i7, fr, i8 int32
	var fs, i9, ja, H, bb, bc, bd, ft, jb, fu, jc, jd, fv, fw, je, jf int32
	var aC, aD, fx, fy, cb, cc, fz, fA, be, W, aE, bf, fB, aF, fC, fD int32
	var bg, jg, bh, cd, aj, fE, fF, fG, fH, fI, z, A, B, I, X, fJ int32
	var ak, fK, fL, fM, bi, bj, bk, bl, bm, bn, bo, fN, fO, f, g, h int32
	var i, j, k, fP, aG, aH, aI, bp, aJ, aK, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, bq, f0, f1, br, f2, f3, aL, bs, jh, ji, jj, bt int32
	var f4, f5, bu, f6, f7, f8, aM int32
	var jk int64
	_, _, _, _, _ = gf, gH, gP, in, jj
	f9 = m.G0
	b = f9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ce = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ga
	jk = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jk
	if l3 == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto e
	}
	if aN == 0 {
		goto L
	}
	cf = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto M
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 4911
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO + 20997
	gd = m.G15
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, aO+99579, b+48)
	a = m.M
f:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bu == 0 {
		goto k
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f6 {
		goto k
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f7
	if f7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
k:
	f8 = m.G1
	Fn265(m, f8+4883, 341, f8+1573)
	a = m.M
	aM = 0
g:
	m.G0 = b + 128
	return aM
e:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bt == 0 {
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f4 {
		goto f
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f5
	if f5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs + 4911
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs + 20997
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bs+99579, b+80)
	a = m.M
	goto e
aH:
	aL = Y + 2
	goto c
aI:
	aL = Y + 3
	goto c
h:
	gn = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < aP {
		goto N
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = aP + 1
	if aP == 1073741823 {
		goto N
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = aP + 2
N:
	gr = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[2])))
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cp + 1
aJ:
	ab = b + 108
	cq = 0
	Q = cq
	ac = cq
	bF = 16
aK:
	d = *(*int32)(unsafe.Add(a, uint32(p+bF)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
aL:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = m.G14
	if cs == gs {
		goto aM
	}
	gt = m.G5
	if d != gt {
		goto aN
	}
aM:
	if ac == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto l
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	cv = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gu = m.G11
	if cv == gu {
		goto aO
	}
	gv = m.G33
	if cv != gv {
		goto aP
	}
aO:
	gw = Fn431(m, bE, d)
	a = m.M
	c = gw
aQ:
	gy = m.G5
	if c != 0 {
		goto aR
	}
	ad = d
	ae = Q
	af = 345
	ag = gy
	ah = p
	ai = 0
i:
	eD = m.G5
	if ah == 0 {
		f = ad
		g = ae
		h = eD
		i = af
		j = ag
		k = ai
		goto a
	}
	bi = ad
	bj = ae
	bk = eD
	bl = af
	bm = ag
	bn = ah
	bo = ai
aS:
	fN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fN {
		f = bi
		g = bj
		h = bk
		i = bl
		j = bm
		k = bo
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fO
	if fO != 0 {
		f = bi
		g = bj
		h = bk
		i = bl
		j = bm
		k = bo
		goto a
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	f = bi
	g = bj
	h = bk
	i = bl
	j = bm
	k = bo
a:
	fP = m.G1
	Fn265(m, fP+4883, i, fP+1573)
	a = m.M
	aG = f
	aH = 0
	aI = g
	bp = h
	aJ = j
	aK = k
aT:
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto O
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
O:
	if aJ == 0 {
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fS {
		goto m
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fT
	if fT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	if aG == 0 {
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fU {
		goto n
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fV
	if fV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	if aI == 0 {
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fW {
		goto o
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fX
	if fX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	if aK == 0 {
		goto p
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fY {
		goto p
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fZ
	if fZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == 0 {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f0 {
		goto q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f1
	if f1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br == 0 {
		aM = aH
		goto g
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f2 {
		aM = aH
		goto g
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f3
	if f3 != 0 {
		aM = aH
		goto g
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = aH
	goto g
P:
	ck = (2 - l2) & 3
	if ck == 0 {
		bD = l2
		goto aU
	}
	bB = l2
	bC = b + 120 + l2<<2
	cl = ck
aV:
	gi = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gi == 0 {
		aL = bB
		goto c
	}
	cm = bB + 1
	cn = cl + -1
	if cn != 0 {
		bB = cm
		bC = bC + 4
		cl = cn
		goto aV
	}
	bD = cm
aU:
	if uint32(l2+1) < 3 {
		goto h
	}
	Y = bD
	Z = b + 120 + bD<<2
aW:
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gj == 0 {
		aL = Y
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if gk != 0 {
		goto aX
	}
	aL = Y + 1
	goto c
aE:
	bA = 0
	gg = m.G1
	gh = Fn393(m, l3, cf, b+104, bA, b+120, l2, aN, gg+4911, bA)
	a = m.M
	if gh < bA {
		goto e
	}
	goto P
L:
	if l2 != 2 {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ci + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cj + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	goto h
M:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ch + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = 0
	gb = m.G1
	gc = Fn393(m, l3, cf, b+104, bx, b+120, l2, aN, gb+4911, bx)
	a = m.M
	if gc < bx {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto P
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cg + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto M
aX:
	gl = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if gl == 0 {
		goto aH
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if gm == 0 {
		goto aI
	}
	co = Y + 4
	if co != 2 {
		Y = co
		Z = Z + 16
		goto aW
	}
	goto h
b:
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fJ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fJ + 1
a2:
	ak = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ak != 0 {
		goto a3
	}
	bi = d
	bj = z
	bk = A
	bl = 381
	bm = B
	bn = I
	bo = X
	goto aS
a4:
	aj = 0
	Fn300(m, aF, aj, aj, aj)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aF)))
	fF = m.G5
	if fE <= 1073741823 {
		goto a5
	}
	f = d
	g = fF
	h = fF
	i = bg
	j = e
	k = aj
	goto a
r:
	f = d
	g = bh
	h = bh
	i = cd
	j = e
	k = 0
	goto a
a6:
	fv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fv {
		goto Q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fw
	if fw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	je = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jf = m.G23
	if je == jf {
		goto a7
	}
	be = -2147483648
	W = H
	aE = 0
	bf = ab
s:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = Fn261(m, W, bf, be, fB)
	a = m.M
	Fn235(m, aE)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fC {
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fD
	if fD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	bg = 352
	jg = m.G5
	if aF != 0 {
		goto a4
	}
	bh = jg
	cd = bg
	goto r
S:
	ft = *(*int32)(unsafe.Add(a, uint32(bb)))
	jb = m.G5
	if 1073741823 < ft {
		f = d
		g = c
		h = jb
		i = bc
		j = e
		k = bd
		goto a
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fu
	jc = m.G5
	if fu != 0 {
		f = d
		g = c
		h = jc
		i = bc
		j = e
		k = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	jd = m.G5
	f = d
	g = c
	h = jd
	i = bc
	j = e
	k = bd
	goto a
T:
	fo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fp
	if fp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	i3 = m.G10
	fq = m.G5
	if fn != 0 {
		goto a8
	}
	z = fq
	A = fq
	B = e
	I = i3
	X = 0
	goto b
V:
	f = d
	g = c
	h = fm
	i = 355
	j = e
	k = 0
	goto a
W:
	f = d
	g = c
	h = ca
	i = 357
	j = e
	k = ca
	goto a
X:
	fl = m.G5
	f = d
	g = c
	h = fl
	i = fk
	j = e
	k = fl
	goto a
j:
	iN = m.G10
	if b2 != 0 {
		goto a9
	}
	z = c
	A = o
	B = e
	I = iN
	X = n
	goto b
Y:
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	iz = m.G5
	if eE == 0 {
		o = iz
		goto j
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[3])))
	iC = m.G5
	O = Fn252(m, iB)
	a = m.M
	if O != 0 {
		goto ba
	}
	f = d
	g = c
	h = iC
	i = 372
	j = e
	k = n
	goto a
t:
	ii = m.G5
	if w == ii {
		goto bb
	}
	ev = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+56))
	if ew == 0 {
		goto bc
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if ex != 0 {
		goto bd
	}
bc:
	ij = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ij
	ik = m.G1
	il = m.G15
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ik+58385, b+16)
	a = m.M
	f = d
	g = c
	h = w
	i = 370
	j = e
	k = n
	goto a
u:
	h0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h1 = m.G23
	if h0 == h1 {
		goto be
	}
	N = 0
	U = F
	a1 = -2147483648
	a2 = ab
v:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	u = Fn261(m, U, a2, a1, bZ)
	a = m.M
	if N == bZ {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ee = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ee {
		goto aa
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ef
	if ef != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	eg = 364
	h2 = m.G5
	if u == 0 {
		f = d
		g = c
		h = h2
		i = eg
		j = e
		k = l
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eh {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eh + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	v = m.Env.PyObject_VectorcallMethod(m, h4, b+104, int32(-2147483646), int32(0))
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ei {
		goto x
	}
	b0 = ei + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		ek = b0
		goto bg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ej {
		goto x
	}
	ek = ej
bg:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	h5 = m.G5
	if v == 0 {
		f = d
		g = c
		h = h5
		i = eg
		j = e
		k = l
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		goto ab
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = en
	if en != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[5])))
	if h7 == 0 {
		goto ac
	}
	h8 = m.G5
	if v != h8 {
		goto ac
	}
	h9 = m.G37
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	b1 = 0
	Fn300(m, ia, b1, b1, b1)
	a = m.M
	fk = 365
	goto X
ad:
	d6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d6 {
		goto ae
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d7
	if d7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ae:
	ad = d1
	ae = d0
	af = d2
	ag = d3
	ah = d4
	ai = d5
	goto i
d:
	if c != 0 {
		goto bh
	}
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 5023
	gN = m.G39
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, cM+7102, b)
	a = m.M
	cN = 0
	gQ = m.G5
	f = d
	g = cN
	h = gQ
	i = 350
	j = e
	k = cN
	goto a
af:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = cL
	goto d
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	gM = m.G5
	if 1073741823 < cI {
		e = gM
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	cK = m.G5
	if cJ != 0 {
		e = cK
		goto d
	}
	cL = cK
	goto af
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cD + 1
bk:
	gJ = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cE {
		goto ag
	}
	gK = m.G5
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = cF
	if cF != 0 {
		goto ag
	}
	gL = m.G5
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		e = d
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH == 0 {
		cL = d
		goto af
	}
	e = d
	goto d
ah:
	if cB != 0 {
		goto bj
	}
	cC = bF + 4
	if cC == 28 {
		goto bi
	}
	Q = c
	ac = d
	bF = cC
	goto aK
aN:
	cA = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	gF = m.G15
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, cA+20768, b+32)
	a = m.M
	gI = m.G5
	a0 = d
	d0 = Q
	d1 = ac
	d2 = 344
	d3 = gI
	d4 = p
	d5 = 0
	goto ad
aP:
	gx = m.Env.PyObject_GetItem(m, bE, d)
	a = m.M
	c = gx
	goto aQ
aR:
	if Q == 0 {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	gz = m.G9
	if c == gz {
		goto ai
	}
	gA = m.G10
	if c == gA {
		goto ai
	}
	gB = m.G5
	if c != gB {
		goto bl
	}
ai:
	gC = m.G9
	cB = base.B2i32(c == gC)
	goto ah
bl:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	gD = m.G5
	if cy <= cz {
		cB = cz
		goto ah
	}
	ad = d
	ae = c
	af = 346
	ag = gD
	ah = p
	ai = cy
	goto i
bh:
	gR = m.G5
	if c != gR {
		goto bm
	}
	gS = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[6])))
	gT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cP == 0 {
		goto bn
	}
	gU = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, aa, cO)
	a = m.M
	q = gU
bo:
	gW = m.G5
	if q != 0 {
		goto bp
	}
	bh = gW
	cd = 351
	goto r
bm:
	g2 = m.G5
	g3 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[7])))
	if e != g2 {
		goto bq
	}
	bG = m.G5
	g4 = m.G10
	if aQ == bG {
		goto z
	}
	z = c
	A = bG
	B = bG
	I = g4
	X = 0
	goto b
bn:
	gV = m.Env.PyObject_GetAttr(m, aa, cO)
	a = m.M
	q = gV
	goto bo
bp:
	gX = m.G9
	if q == gX {
		goto aj
	}
	gY = m.G10
	if q == gY {
		goto aj
	}
	gZ = m.G5
	if q != gZ {
		goto br
	}
aj:
	g0 = m.G9
	fn = base.B2i32(q == g0)
	goto T
br:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	g1 = m.G5
	if cQ <= cR {
		fn = cR
		goto T
	}
	ad = d
	ae = g1
	af = 351
	ag = e
	ah = q
	ai = cQ
	goto i
z:
	cU = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[8])))
	bH = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[9])))
	ha = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bH, ha)
	a = m.M
	if al == 0 {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cV {
		C = al
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cV + 1
	C = al
ak:
	hg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hh = m.G23
	if hg == hh {
		goto bt
	}
	J = 0
	R = C
	aR = -2147483648
	aS = ab
A:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	s = Fn261(m, R, aS, aR, bK)
	a = m.M
	if J == bK {
		goto B
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	c4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	c6 = 355
	hi = m.G5
	if s != 0 {
		goto bu
	}
	f = d
	g = c
	h = hi
	i = c6
	j = e
	k = 0
	goto a
bq:
	cS = m.G5
	g5 = m.G10
	cT = 0
	if aQ == cS {
		z = c
		A = cS
		B = e
		I = g5
		X = cT
		goto b
	}
	if e == aQ {
		goto z
	}
	g6 = m.G10
	g7 = m.G5
	g8 = m.Env.PyUnicode_Equal(m, e, aQ)
	a = m.M
	if g8 == 0 {
		z = c
		A = g7
		B = e
		I = g6
		X = cT
		goto b
	}
	goto z
bs:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bv
	}
	hb = m.G18
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.G5
	he = m.Env.PyErr_GivenExceptionMatches(m, cW, hc)
	a = m.M
	if he == 0 {
		fm = hd
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	hf = m.G5
	cX = Fn268(m, bH)
	a = m.M
	if cX == 0 {
		fm = hf
		goto V
	}
	C = cX
	goto ak
bt:
	am = *(*int32)(unsafe.Add(a, uint32(C)+8))
	an = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cY {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cY + 1
bw:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ + 1
bx:
	bI = 1
	bJ = b + 104
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		J = an
		R = am
		aR = bI
		aS = bJ
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		J = an
		R = am
		aR = bI
		aS = bJ
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	J = an
	R = am
	aR = bI
	aS = bJ
	goto A
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c7 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	c8 = 0
	aT = m.Env.PyObject_VectorcallMethod(m, hk, b+104, int32(-2147483646), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto C
	}
	bL = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		db = bL
		goto bz
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto C
	}
	db = da
bz:
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dc
	if dc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	hl = m.G5
	if aT == 0 {
		f = d
		g = c
		h = hl
		i = c6
		j = e
		k = c8
		goto a
	}
	hm = m.G5
	if aT == hm {
		goto bA
	}
	bS = 0
	l = aT
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dz + 1
bC:
	dA = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aW = m.Env.PyObject_VectorcallMethod(m, hD, b+104, int32(-2147483646), int32(0))
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	hE = m.G5
	if aW == 0 {
		f = d
		g = c
		h = hE
		i = 362
		j = e
		k = l
		goto a
	}
	hO = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < dU {
		goto an
	}
	hP = m.G5
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = dV
	if dV != 0 {
		goto an
	}
	hQ = m.G5
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
an:
	hR = m.G5
	if aT != hR {
		goto bD
	}
	w = aW
	b2 = bS
	n = l
	goto t
bE:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[3])))
	dD = m.G5
	L = Fn252(m, hG)
	a = m.M
	if L != 0 {
		goto bF
	}
	f = d
	g = c
	h = dD
	i = 359
	j = e
	k = dD
	goto a
bA:
	dd = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[8])))
	bM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[12])))
	ho = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bM, ho)
	a = m.M
	if ao == 0 {
		goto bG
	}
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		D = ao
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = de + 1
	D = ao
ao:
	hu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hv = m.G23
	if hu == hv {
		goto bH
	}
	K = 0
	S = D
	aU = -2147483648
	aV = ab
D:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	t = Fn261(m, S, aV, aU, bP)
	a = m.M
	if K == bP {
		goto E
	}
	dl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto ap
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	dp = 357
	dq = m.G5
	if t != 0 {
		goto bI
	}
	f = d
	g = c
	h = dq
	i = dp
	j = e
	k = dq
	goto a
bG:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bJ
	}
	hp = m.G18
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.G5
	hs = m.Env.PyErr_GivenExceptionMatches(m, df, hq)
	a = m.M
	if hs == 0 {
		ca = hr
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ht = m.G5
	dg = Fn268(m, bM)
	a = m.M
	if dg == 0 {
		ca = ht
		goto W
	}
	D = dg
	goto ao
bH:
	ap = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dh + 1
bK:
	di = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < di {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = di + 1
bL:
	bN = 1
	bO = b + 104
	dj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dj {
		K = aq
		S = ap
		aU = bN
		aV = bO
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dk
	if dk != 0 {
		K = aq
		S = ap
		aU = bN
		aV = bO
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	K = aq
	S = ap
	aU = bN
	aV = bO
	goto D
bI:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dr + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	bQ = m.Env.PyObject_VectorcallMethod(m, hx, b+104, int32(-2147483646), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto F
	}
	bR = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		du = bR
		goto bN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto F
	}
	du = dt
bN:
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	dw = m.G5
	if bQ == 0 {
		f = d
		g = c
		h = dw
		i = dp
		j = e
		k = dw
		goto a
	}
	hy = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < dx {
		goto aq
	}
	hz = m.G5
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = dy
	if dy != 0 {
		goto aq
	}
	hA = m.G5
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
aq:
	hB = m.G5
	if bQ == hB {
		goto bE
	}
	bS = 1
	l = bQ
	goto bB
bF:
	hH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[13])))
	hI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dF == 0 {
		goto bO
	}
	hJ = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, L, dE)
	a = m.M
	E = hJ
bP:
	hL = m.G5
	if E != 0 {
		goto bQ
	}
	a0 = L
	d0 = c
	d1 = d
	d2 = 359
	d3 = e
	d4 = 0
	d5 = hL
	goto ad
bO:
	hK = m.Env.PyObject_GetAttr(m, L, dE)
	a = m.M
	E = hK
	goto bP
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto ar
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	hM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hN = m.G23
	if hM == hN {
		goto bR
	}
	T = E
	at = 0
	aX = -2147483648
	aY = ab
G:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = Fn261(m, T, aY, aX, dM)
	a = m.M
	Fn235(m, at)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	aZ = 359
	dP = m.G5
	if au != 0 {
		goto bS
	}
	f = d
	g = c
	h = dP
	i = aZ
	j = e
	k = dP
	goto a
bR:
	ar = *(*int32)(unsafe.Add(a, uint32(E)+8))
	as = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ + 1
bU:
	bT = 1
	bU = b + 104
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		T = ar
		at = as
		aX = bT
		aY = bU
		goto G
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		T = ar
		at = as
		aX = bT
		aY = bU
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	T = ar
	at = as
	aX = bT
	aY = bU
	goto G
bS:
	bV = 0
	Fn300(m, au, bV, bV, bV)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(au)))
	dR = m.G5
	if !(dQ <= 1073741823) {
		f = d
		g = c
		h = dR
		i = aZ
		j = e
		k = dR
		goto a
	}
	dS = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	dT = m.G5
	if dS != 0 {
		f = d
		g = c
		h = dT
		i = aZ
		j = e
		k = dT
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	fk = aZ
	goto X
bD:
	hS = m.G5
	if aW != hS {
		w = aW
		b2 = bS
		n = l
		goto t
	}
	dW = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[8])))
	bW = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[12])))
	hU = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bW, hU)
	a = m.M
	if av == 0 {
		goto bV
	}
	dX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dX {
		F = av
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dX + 1
	F = av
	goto u
bV:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto at
	}
	hV = m.G18
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.G5
	hY = m.Env.PyErr_GivenExceptionMatches(m, dY, hW)
	a = m.M
	if hY != 0 {
		goto bW
	}
	f = d
	g = c
	h = hX
	i = 364
	j = e
	k = l
	goto a
at:
	hZ = m.G5
	dZ = Fn268(m, bW)
	a = m.M
	if dZ != 0 {
		F = dZ
		goto u
	}
	f = d
	g = c
	h = hZ
	i = 364
	j = e
	k = l
	goto a
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
be:
	aw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d8 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d8 + 1
bX:
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9 + 1
bY:
	bX = 1
	bY = b + 104
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		N = ax
		U = aw
		a1 = bX
		a2 = bY
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eb
	if eb != 0 {
		N = ax
		U = aw
		a1 = bX
		a2 = bY
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	N = ax
	U = aw
	a1 = bX
	a2 = bY
	goto v
ac:
	eo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eo + 1
bZ:
	ep = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	eq = m.Env.PyObject_VectorcallMethod(m, ic, b+104, int32(-2147483646), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	id = m.G5
	if eq == 0 {
		f = d
		g = c
		h = id
		i = 366
		j = e
		k = v
		goto a
	}
	ie = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < et {
		goto av
	}
	ig = m.G5
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = eu
	if eu != 0 {
		goto av
	}
	ih = m.G5
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
av:
	w = eq
	b2 = 1
	n = v
	goto t
bb:
	iq = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[14])))
	ir = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if eB == 0 {
		goto b0
	}
	is = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, aa, eA)
	a = m.M
	r = is
b1:
	iu = m.G5
	if r != 0 {
		goto b2
	}
	f = d
	g = c
	h = iu
	i = 371
	j = e
	k = n
	goto a
bd:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[15])))
	a3 = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, w, ip)
	a = m.M
	if a3 == 0 {
		f = d
		g = c
		h = w
		i = 370
		j = e
		k = n
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ey {
		o = a3
		goto j
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ez
	if ez != 0 {
		o = a3
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = a3
	goto j
b0:
	it = m.Env.PyObject_GetAttr(m, aa, eA)
	a = m.M
	r = it
	goto b1
b2:
	iv = m.G9
	if r == iv {
		goto aw
	}
	iw = m.G10
	if r == iw {
		goto aw
	}
	ix = m.G5
	if r != ix {
		goto b3
	}
aw:
	iy = m.G9
	eE = base.B2i32(r == iy)
	goto Y
b3:
	eC = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= eC {
		eE = eC
		goto Y
	}
	ad = d
	ae = c
	af = 371
	ag = e
	ah = r
	ai = n
	goto i
ba:
	iD = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[16])))
	iE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if eI == 0 {
		goto b4
	}
	iF = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, O, eH)
	a = m.M
	G = iF
b5:
	if G != 0 {
		goto b6
	}
	bb = O
	bc = 372
	bd = n
	goto S
b4:
	iG = m.Env.PyObject_GetAttr(m, O, eH)
	a = m.M
	G = iG
	goto b5
b6:
	eJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eJ {
		goto ax
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eK
	if eK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ax:
	iH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iI = m.G23
	if iH == iI {
		goto b7
	}
	V = G
	aA = 0
	a4 = -2147483648
	a5 = ab
H:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = Fn261(m, V, a5, a4, eP)
	a = m.M
	Fn235(m, aA)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eQ {
		goto ay
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eR
	if eR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	a6 = 372
	iJ = m.G5
	if aB == 0 {
		f = d
		g = c
		h = iJ
		i = a6
		j = e
		k = n
		goto a
	}
	b5 = 0
	Fn300(m, aB, b5, b5, b5)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(aB)))
	iK = m.G5
	if 1073741823 < eS {
		f = d
		g = c
		h = iK
		i = a6
		j = e
		k = n
		goto a
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eT
	iL = m.G5
	if eT != 0 {
		f = d
		g = c
		h = iL
		i = a6
		j = e
		k = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	iM = m.G5
	f = d
	g = c
	h = iM
	i = a6
	j = e
	k = n
	goto a
b7:
	ay = *(*int32)(unsafe.Add(a, uint32(G)+8))
	az = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eL {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eL + 1
b8:
	eM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eM + 1
b9:
	b3 = 1
	b4 = b + 104
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		V = ay
		aA = az
		a4 = b3
		a5 = b4
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		V = ay
		aA = az
		a4 = b3
		a5 = b4
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	V = ay
	aA = az
	a4 = b3
	a5 = b4
	goto H
a9:
	iO = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[17])))
	eU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eU {
		a7 = b6
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eU + 1
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[17])))
	a7 = iQ
ca:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto az
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
cb:
	eY = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	x = m.Env.PyObject_VectorcallMethod(m, iS, b+104, int32(-2147483646), int32(0))
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if x == 0 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e1 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e1 + 1
cc:
	e2 = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	b7 = m.Env.PyObject_VectorcallMethod(m, iU, b+104, int32(-2147483646), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		goto I
	}
	b8 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		e5 = b8
		goto cd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		goto I
	}
	e5 = e4
cd:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if b7 == 0 {
		goto aB
	}
	Fn235(m, c)
	a = m.M
	e7 = m.G5
	iV = m.G9
	if o == e7 {
		a9 = e7
		ba = iV
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e8 + 1
ce:
	e9 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	y = m.Env.PyObject_VectorcallMethod(m, iX, b+104, int32(-2147483646), int32(0))
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	if y == 0 {
		goto aD
	}
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fc {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fc + 1
cf:
	fd = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	a8 = m.Env.PyObject_VectorcallMethod(m, iZ, b+104, int32(-2147483646), int32(0))
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto K
	}
	b9 = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		fg = b9
		goto cg
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto K
	}
	fg = ff
cg:
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if a8 == 0 {
		goto aD
	}
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	i0 = m.G9
	if 1073741823 < fi {
		a9 = a8
		ba = i0
		goto J
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fj
	i1 = m.G9
	if fj != 0 {
		a9 = a8
		ba = i1
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i2 = m.G9
	a9 = a8
	ba = i2
J:
	z = b7
	A = a9
	B = a7
	I = ba
	X = n
	goto b
aB:
	f = d
	g = c
	h = o
	i = 377
	j = a7
	k = n
	goto a
aD:
	f = d
	g = b7
	h = o
	i = 379
	j = a7
	k = n
	goto a
a8:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[3])))
	i6 = m.G5
	P = Fn252(m, i5)
	a = m.M
	if P == 0 {
		bh = i6
		cd = 352
		goto r
	}
	i7 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[13])))
	i8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fs == 0 {
		goto ch
	}
	i9 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, P, fr)
	a = m.M
	H = i9
ci:
	if H != 0 {
		goto a6
	}
	bb = P
	bc = 352
	bd = 0
	goto S
ch:
	ja = m.Env.PyObject_GetAttr(m, P, fr)
	a = m.M
	H = ja
	goto ci
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fx {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fx + 1
cj:
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fy {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fy + 1
ck:
	cb = 1
	cc = b + 104
	fz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fz {
		be = cb
		W = aC
		aE = aD
		bf = cc
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fA
	if fA != 0 {
		be = cb
		W = aC
		aE = aD
		bf = cc
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	be = cb
	W = aC
	aE = aD
	bf = cc
	goto s
a5:
	fG = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fG
	fH = m.G5
	if fG != 0 {
		f = d
		g = fH
		h = fH
		i = bg
		j = e
		k = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	fI = m.G5
	f = d
	g = fI
	h = fI
	i = bg
	j = e
	k = aj
	goto a
a3:
	fK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fK {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fK + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = z
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fL {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fL + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = A
	fM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fM {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fM + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = B
	aG = d
	aH = ak
	aI = z
	bp = A
	aJ = B
	aK = X
	goto aT
}
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, da, b, a4, aH, aI, a5, aJ, a6, aK, a7, db, a8, dc, a9, dd int32
	var ae, ba, aL, bb, de, af, bc, aM, df, ag, dg, dh, di, ah, bd, be int32
	var ai, bf, bg, aj, bh, aN, aO, aP, bi, dj, ak, bj, aQ, dk, al, bk int32
	var am, an, dl, bl, aR, dm, bm, dn, z, do, bn, bo, bp, dp, dq, dr int32
	var ao, bq, br, ap, bs, bt, bu, ds, c, aq, aS, ar, A, r, g, f int32
	var bv, dt, du, G, H, bw, bx, aT, aU, by, bz, s, w, as, at, bA int32
	var d, bB, bC, bD, bE, bF, bG, bH, dv, dw, I, J, bI, bJ, aV, aW int32
	var bK, bL, x, au, t, av, bM, n, bN, bO, bP, bQ, bR, dx, dy, dz int32
	var dA, aX, dB, dC, dD, dE, e, bS, bT, bU, bV, bW, bX, bY, dF, aY int32
	var dG, K, bZ, b0, dH, dI, dJ, b1, u, b2, dK, dL, dM, dN, aZ, dO int32
	var dP, dQ, dR, y, B, b3, b4, b5, b6, o, b7, b8, b9, ca, p, cb int32
	var dS, dT, dU, dV, a0, dW, dX, dY, dZ, v, cc, cd, ce, cf, cg, d0 int32
	var a1, d1, L, ch, ci, d2, d3, d4, cj, q, d5, d6, a2, a3, ck, cl int32
	var cm, cn, co, N, C, cp, D, cq, cr, cs, ct, E, cu, cv, cw, cx int32
	var cy, F, cz, cA, cB, cC, cD, cE, aw, ax, ay, az, cF, cG, aA, O int32
	var aB, aC, aD, cH, cI, P, Q, R, S, T, cJ, cK, cL, cM, cN, cO int32
	var cP, h, i, j, k, l, cQ, U, V, W, X, Y, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, aE, c1, c2, aF, c3, c4, aG, c5, c6, Z int32
	var d7, d8 int64
	var d9, c7, aa, ea, c8, ab, eb, c9, ac float64
	_, _, _ = di, do, dr
	ad = 0
	da = m.G0
	b = da - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a4 = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	if l3 == ad {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto h
	}
	if aH == 0 {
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
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 49010
	do = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bn = z + 4790
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 1 {
		goto ak
	}
	bo = 3
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	if l2 < 1 {
		goto am
	}
	bp = z + 20997
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, z+99579, b)
	a = m.M
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	bu = m.G1
	Fn3334(m, bu+48996, 536, bu+2103)
	a = m.M
	Z = 0
c:
	m.G0 = b + 96
	return Z
H:
	if c != 0 {
		goto ao
	}
	aq = 0
	h = aq
	i = aq
	j = 547
	k = aq
	l = aq
a:
	cQ = m.G1
	Fn3334(m, cQ+48996, j, cQ+2103)
	a = m.M
	U = h
	V = i
	W = 0
	X = k
	Y = l
ap:
	if c == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if U == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if Y == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		Z = W
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c5 {
		Z = W
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c6
	if c6 != 0 {
		Z = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	Z = W
	goto c
aq:
	ds = m.Env.PyObject_GetAttr(m, aR, bl)
	a = m.M
	c = ds
	goto H
d:
	dl = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[24])))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dm = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bm == 0 {
		goto aq
	}
	dn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aR, bl)
	a = m.M
	c = dn
	goto H
D:
	switch l2 + -1 {
	case 0:
		aN = ad
		aO = 0
		goto I
	case 1:
		bg = ad
		goto J
	case 2:
		goto ar
	default:
		goto ah
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
E:
	db = m.G1
	a8 = 0
	dc = Fn3419(m, l3, l1+l2<<2, b+64, b+80, l2, aH, db+49010, a8)
	a = m.M
	if dc < a8 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 != 0 {
		aL = a9
		goto as
	}
	dd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[25])))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	aL = ae
as:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bb != 0 {
		aM = bb
		goto au
	}
	de = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[26])))
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bc + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	aM = af
au:
	if l2 != 0 {
		am = aM
		an = aL
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if df != 0 {
		am = aM
		an = aL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 49010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 100125
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ag+99579, b+32)
	a = m.M
	goto h
F:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a7 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	goto E
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto F
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	goto G
I:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	if aO != 0 {
		aQ = aO
		goto aA
	}
	dj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[25])))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	aQ = ak
aA:
	if aN != 0 {
		am = aN
		an = aQ
		goto d
	}
	dk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	am = al
	an = aQ
	goto d
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	aN = bg
	aO = aj
	goto I
ar:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	bg = ai
	goto J
ai:
	bn = z + 5543
	goto aj
ak:
	bo = 1
	goto al
am:
	bp = z + 100125
	goto an
ao:
	aS = b + 68
	ar = 0
	A = ar
	r = ar
	g = ar
	f = ar
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G23
	if dt == du {
		goto aH
	}
	s = 0
	w = c
	as = -2147483648
	at = aS
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	d = Fn3320(m, w, at, as)
	a = m.M
	if s == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	if d != 0 {
		goto aI
	}
	h = A
	i = r
	j = 549
	k = g
	l = f
	goto a
L:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	h = d
	i = cM
	j = cN
	k = cO
	l = cP
	goto a
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		h = d
		i = Q
		j = R
		k = S
		l = T
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	if cK != 0 {
		h = d
		i = Q
		j = R
		k = S
		l = T
		goto a
	}
	cL = P
	cM = Q
	cN = R
	cO = S
	cP = T
	goto L
u:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto M
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if aA == 0 {
		h = d
		i = aB
		j = aC
		k = aD
		l = f
		goto a
	}
	P = aA
	Q = aB
	R = aC
	S = aD
	T = f
	goto t
N:
	P = u
	Q = e
	R = 551
	S = g
	T = f
	goto t
O:
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		h = d
		i = e
		j = ax
		k = ay
		l = az
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cG
	if cG != 0 {
		h = d
		i = e
		j = ax
		k = ay
		l = az
		goto a
	}
	cL = aw
	cM = e
	cN = ax
	cO = ay
	cP = az
	goto L
P:
	aA = bS
	O = p
	aB = e
	aC = 552
	aD = o
	goto u
Q:
	h = d
	i = e
	j = cE
	k = o
	l = v
	goto a
v:
	cE = 553
	goto Q
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	U = d
	V = e
	W = cz
	X = o
	Y = v
	goto ap
S:
	P = cA
	Q = e
	R = cB
	S = o
	T = v
	goto t
aK:
	F = Fn3460(m, o, am, 0)
	a = m.M
	if F != 0 {
		goto aL
	}
	cE = 555
	goto Q
aH:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
aM:
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
aN:
	aT = 1
	aU = b + 64
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		s = H
		w = G
		as = aT
		at = aU
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		s = H
		w = G
		as = aT
		at = aU
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = H
	w = G
	as = aT
	at = aU
	goto r
aI:
	if A == 0 {
		goto w
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto w
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aO:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = m.G23
	if dv == dw {
		goto aP
	}
	x = c
	au = -2147483648
	t = 0
	av = aS
x:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn3320(m, x, av, au)
	a = m.M
	if t == bM {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	if n != 0 {
		goto aQ
	}
	h = d
	i = r
	j = 550
	k = g
	l = f
	goto a
aP:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bI + 1
aR:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ + 1
aS:
	aV = 1
	aW = b + 64
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		x = I
		au = aV
		t = J
		av = aW
		goto x
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		x = I
		au = aV
		t = J
		av = aW
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = I
	au = aV
	t = J
	av = aW
	goto x
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dx = m.G34
	dy = m.G1
	if bR != dx {
		goto aT
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	aa = d9
e:
	dE = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), aa))
	a = m.M
	e = dE
aU:
	bS = 0
	if e != 0 {
		goto aV
	}
	bT = bS
aW:
	aA = bT
	O = n
	aB = r
	aC = 550
	aD = g
	goto u
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	if r == 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bY = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[27])))
	aY = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[28])))
	dG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aY, dG)
	a = m.M
	if K == 0 {
		goto aX
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		u = K
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ + 1
	u = K
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G34
	dL = m.G1
	if b2 != dK {
		goto aY
	}
	ea = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ab = ea
f:
	dR = m.Env.PyFloat_FromDouble(m, base.F64_add(ab, float64(-0.5)))
	a = m.M
	y = dR
aZ:
	if y == 0 {
		goto N
	}
	B = Fn3460(m, u, y, 0)
	a = m.M
	if B != 0 {
		goto a0
	}
	aA = u
	O = y
	aB = e
	aC = 551
	aD = g
	goto u
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[26])))
	dA = m.G12
	if bR != dA {
		goto a1
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aX&1 == 0 {
		goto a2
	}
	aa = float64(0)
	goto e
a3:
	aa = float64(-1)
	goto e
a1:
	dD = m.Env.PyNumber_Subtract(m, dz, n)
	a = m.M
	e = dD
	goto aU
a2:
	if !(15 < uint32(aX)) {
		dB = *(*int32)(unsafe.Add(a, uint32(n)+12))
		aa = base.F64_convert_i32_s(dB * (1 - aX&2))
		goto e
	}
	c7 = m.Env.PyLong_AsDouble(m, n)
	a = m.M
	if base.F64_ne(c7, float64(-1)) != 0 {
		aa = c7
		goto e
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto a3
	}
	bT = 0
	goto aW
aX:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto W
	}
	dH = m.G18
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, b0, dI)
	a = m.M
	if dJ != 0 {
		goto a4
	}
	h = d
	i = e
	j = 551
	k = g
	l = f
	goto a
W:
	b1 = Fn3337(m, aY)
	a = m.M
	if b1 != 0 {
		u = b1
		goto V
	}
	h = d
	i = e
	j = 551
	k = g
	l = f
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aY:
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[29])))
	dN = m.G12
	if b2 != dN {
		goto a5
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ&1 == 0 {
		goto a6
	}
	ab = float64(0)
	goto f
a7:
	ab = float64(-1)
	goto f
a5:
	dQ = m.Env.PyNumber_Subtract(m, d, dM)
	a = m.M
	y = dQ
	goto aZ
a6:
	if !(15 < uint32(aZ)) {
		dO = *(*int32)(unsafe.Add(a, uint32(d)+12))
		ab = base.F64_convert_i32_s(dO * (1 - aZ&2))
		goto f
	}
	c8 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(c8, float64(-1)) != 0 {
		ab = c8
		goto f
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto a7
	}
	goto N
a0:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto X
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	o = m.Env.PyNumber_TrueDivide(m, B, e)
	a = m.M
	if o == 0 {
		aw = B
		ax = 551
		ay = g
		az = f
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		goto Z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b8
	if b8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	if g == 0 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	p = Fn3460(m, o, o, 0)
	a = m.M
	if p == 0 {
		h = d
		i = e
		j = 552
		k = o
		l = f
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G34
	dT = m.G1
	if cb != dS {
		goto a8
	}
	eb = *(*float64)(unsafe.Add(a, uint32(p)+8))
	ac = eb
g:
	dZ = m.Env.PyFloat_FromDouble(m, base.F64_mul(ac, float64(0.25)))
	a = m.M
	v = dZ
a9:
	if v == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	if f == 0 {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cg = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[27])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[30])))
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d0, a1, d1)
	a = m.M
	if L == 0 {
		goto ba
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		q = L
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ch + 1
	q = L
ab:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d6 = m.G23
	if d5 == d6 {
		goto bb
	}
	co = -2147483647
	N = q
	C = 0
	cp = aS
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = Fn3320(m, N, cp, co)
	a = m.M
	if C == 0 {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	if D == 0 {
		goto v
	}
	E = m.Env.PyNumber_Negative(m, D)
	a = m.M
	if E != 0 {
		goto bd
	}
	aw = D
	ax = 553
	ay = o
	az = v
	goto O
a8:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[31])))
	dV = m.G12
	if cb != dV {
		goto be
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a0&1 == 0 {
		goto bf
	}
	ac = float64(0)
	goto g
bg:
	ac = float64(-1)
	goto g
be:
	dY = m.Env.PyNumber_TrueDivide(m, p, dU)
	a = m.M
	v = dY
	goto a9
bf:
	if !(15 < uint32(a0)) {
		dW = *(*int32)(unsafe.Add(a, uint32(p)+12))
		ac = base.F64_convert_i32_s(dW * (1 - a0&2))
		goto g
	}
	c9 = m.Env.PyLong_AsDouble(m, p)
	a = m.M
	if base.F64_ne(c9, float64(-1)) != 0 {
		ac = c9
		goto g
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bg
	}
	goto P
ba:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bh
	}
	d2 = m.G18
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, ci, d3)
	a = m.M
	if d4 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cj = Fn3337(m, a1)
	a = m.M
	if cj == 0 {
		goto v
	}
	q = cj
	goto ab
bb:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ck {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ck + 1
bi:
	cl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cl + 1
bj:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	co = 2
	N = a2
	C = a3
	cp = b + 64
	goto bc
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cw = Fn3510(m, v, E)
	a = m.M
	if !(0 <= cw) {
		cA = E
		cB = 553
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	if cw == 0 {
		A = d
		r = e
		g = o
		f = v
		goto aF
	}
	goto aK
aL:
	cz = Fn3431(m, an, F, 0)
	a = m.M
	if cz != 0 {
		goto aJ
	}
	cA = F
	cB = 555
	goto S
}
func Fn3865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fJ, b, a2, fK, a3, a4, bR, a5, bS, a6, bT, a7, bU, fL, fM, bV int32
	var fN, bW, fO, bX, ae, fP, a8, fQ, a9, fR, aw, bY, ba, bb, bZ, bc int32
	var b0, bd, b1, fS, b2, fT, b3, af, fU, b4, b5, fV, fW, fX, J, ax int32
	var be, d, b6, ay, fY, bf, K, fZ, b7, bg, b8, bh, b9, f0, X, v int32
	var w, f1, ca, f2, cb, f3, f4, k, cc, f5, f6, l, cd, ce, cf, cg int32
	var ch, ci, cj, f7, f8, f9, ga, c, ck, cl, cm, cn, bi, co, cp, cq int32
	var cr, cs, ct, gb, cu, gc, cv, gd, cw, cx, cy, cz, cA, bj, cB, ge int32
	var az, L, C, gf, cC, gg, gh, gi, gj, gk, bk, cD, bl, cE, gl, cF int32
	var bm, cG, gm, gn, bn, bo, ag, gp, gq, gr, bp, q, gs, x, aA, cH int32
	var aB, cI, bq, cJ, gt, gu, gv, gw, gx, gy, gz, br, gA, gB, cK, cL int32
	var cM, cN, gC, gD, cO, gE, bs, cP, gF, gG, bt, gH, D, cQ, bu, cR int32
	var cS, bv, cT, gI, bw, gJ, ah, cU, cV, gK, gL, gM, cW, bx, cX, ai int32
	var h, by, cY, cZ, gN, gO, gP, gQ, c0, c1, c2, N, c3, gR, c4, gS int32
	var c5, gT, gU, n, aj, bz, r, c6, c7, gV, bA, gW, ak, c8, c9, gX int32
	var gY, gZ, da, bB, al, i, bC, db, dc, g0, g1, g2, g3, dd, de, df int32
	var O, dg, g4, dh, g5, di, g6, g7, o, am, bD, t, dj, E, dk, dl int32
	var dm, dn, do, bE, g8, bF, P, g9, dp, bG, dq, bH, dr, ha, Y, y int32
	var z, hb, ds, hc, dt, hd, he, j, du, hf, dv, hg, dw, hh, hi, Q int32
	var hj, hk, an, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, A, hl, dO, hm, dP, hn, ho, R, dQ, dR, dS, dT int32
	var dU, hp, F, dV, hq, hr, u, dW, dX, dY, dZ, d0, d1, hs, d2, ht int32
	var d3, hu, hv, S, bI, hw, d4, hx, d5, hy, hz, T, hA, d6, d7, d8 int32
	var d9, Z, ea, eb, aa, aC, ec, ed, ee, ef, eg, aD, eh, ei, aE, ej int32
	var ek, el, aF, em, en, eo, U, hB, hC, hD, ep, hE, eq, er, es, aG int32
	var bJ, hF, hG, hH, et, eu, hI, hJ, s, aH, ev, ew, ex, ey, ez, eA int32
	var hK, hL, ao, eB, bK, eC, eD, eE, eF, eG, eH, eI, ab, aI, aJ, hM int32
	var hN, aK, eJ, eK, eL, eM, eN, eO, bL, V, eP, aL, eQ, eR, eS, eT int32
	var eU, eV, G, bM, eW, eX, bN, hO, hP, eY, eZ, e0, hQ, ac, e1, hR int32
	var e2, e3, B, e4, aM, e5, e6, e7, e8, e9, fa, fb, e, f, g, fc int32
	var ap, aq, ar, as, fd, fe, W, ad, at, aN, ff, fg, aO, fh, fi, aP int32
	var fj, fk, aQ, fl, fm, fn, hS, bO, aR, bP, aS, fo, H, p, I, fp int32
	var fq, aT, fr, fs, aU, ft, fu, aV, fv, fw, aW, fx, fy, bQ, aX, hT int32
	var hU, hV, aY, fz, fA, aZ, fB, fC, a0, fD, fE, a1, fF, fG, fH, au int32
	var av int32
	var fI, hW, hX int64
	_, _, _, _ = fU, fX, hN, hV
	fJ = m.G0
	b = fJ - 144
	m.G0 = b
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fI
	a2 = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK
	hW = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hX
	if l3 == 0 {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto n
	}
	if a3 == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 3042
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 20997
	fU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aX
	}
	b4 = af + 4790
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	if l2 < 3 {
		goto aZ
	}
	b5 = 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, af+99579, b)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == 0 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fB {
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC
	if fC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == 0 {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		goto p
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	fH = m.G1
	Fn3764(m, fH+2979, 361, fH+1116)
	a = m.M
	au = 0
	av = b
i:
	m.G0 = av + 144
	return au
n:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fz {
		goto h
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fA
	if fA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 3042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 20997
	hT = m.G15
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, aX+99579, b+32)
	a = m.M
	goto n
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bf = fY
a1:
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	if K == 0 {
		goto a2
	}
	fZ = m.G5
	if K != fZ {
		goto a3
	}
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if b7 != 0 {
		bf = b7
		goto a1
	}
	bg = 0
	X = bg
	v = bg
	w = bg
a4:
	f1 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[35])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cb == 0 {
		goto a5
	}
	f3 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, d, ca)
	a = m.M
	k = f3
a6:
	if k != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
j:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	ge = m.G38
	az = 363
	if cB == bj {
		B = az
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ge)))
	if L == C {
		goto s
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if cC&67108864 == 0 {
		goto a8
	}
	gg = Fn3805(m, L, C)
	a = m.M
	bn = gg
ae:
	if bn == 0 {
		B = az
		goto b
	}
s:
	bo = m.G1
	Fn3764(m, bo+2979, 363, bo+1116)
	a = m.M
	Fn3807(m, ay, b+132, b+136, b+140)
	a = m.M
	ag = m.Env.PyObject_Repr(m, be)
	a = m.M
	if ag != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
t:
	B = 365
b:
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = X
	if aM == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	e9 = 0
	if w == e9 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	e = 0
	f = e9
	g = B
a:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fc == 0 {
		W = e
		ad = f
		at = g
		goto k
	}
	ap = fc
	aq = e
	ar = f
	as = g
af:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		W = aq
		ad = ar
		at = as
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		W = aq
		ad = ar
		at = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = aq
	ad = ar
	at = as
k:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aP == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ == 0 {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fl {
		goto A
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fm
	if fm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	fn = m.G1
	Fn3764(m, fn+2979, at, fn+1116)
	a = m.M
	if W != 0 {
		goto ba
	}
	H = 0
	p = b
	I = ad
l:
	if I == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if aT == 0 {
		goto C
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto C
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fs
	if fs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if aU == 0 {
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ft {
		goto D
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fu
	if fu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if aV == 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto E
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if aW == 0 {
		au = H
		av = p
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fx {
		au = H
		av = p
		goto i
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fy
	if fy != 0 {
		au = H
		av = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	au = H
	av = p
	goto i
Z:
	switch l2 + -3 {
	case 0:
		ba = 0
		goto ag
	case 1:
		goto bb
	default:
		goto aW
	}
aa:
	fL = m.G1
	fM = Fn3804(m, l3, l1+l2<<2, b+64, b+96, l2, a3, fL+3042)
	a = m.M
	if fM < 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bV != 0 {
		ae = bV
		goto bc
	}
	fN = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < bW {
		goto bd
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = bW + 1
bd:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	ae = bX
bc:
	if 2 < uint32(l2) {
		J = ae
		goto f
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fP != 0 {
		goto be
	}
	bQ = l2
	goto r
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	goto aa
ac:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	goto ab
ad:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	goto ac
aV:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	goto ad
be:
	a8 = l2 + 1
	if a8 == 3 {
		J = ae
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+96+a8<<2)))
	if fQ == 0 {
		bQ = a8
		goto r
	}
	a9 = l2 + 2
	if a9 == 3 {
		J = ae
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b+96+a9<<2)))
	if fR == 0 {
		bQ = a9
		goto r
	}
	J = ae
	goto f
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bZ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b0 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	if ba != 0 {
		J = ba
		goto f
	}
	fS = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < b2 {
		goto bm
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = b2 + 1
bm:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3
	J = b3
	goto f
bb:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ba = aw
	goto ag
aX:
	b4 = af + 5543
	goto aY
aZ:
	b5 = 3
	goto a0
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b8 + 1
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b9 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b9 + 1
bp:
	f0 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	X = K
	v = bh
	w = f0
	goto a4
a5:
	f4 = m.Env.PyObject_GetAttr(m, d, ca)
	a = m.M
	k = f4
	goto a6
ah:
	if 1073741823 < bP {
		H = aR
		p = b
		I = aS
		goto l
	}
	fo = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fo
	if fo != 0 {
		H = aR
		p = b
		I = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	H = aR
	p = b
	I = aS
	goto l
g:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ai:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	hO = m.G38
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	eY = Fn3757(m, hP, b+68, -2147483647, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		ac = eY
		goto bq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
br:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ac = hQ
bq:
	e1 = 365
	if ac == 0 {
		B = e1
		goto b
	}
	hR = m.G5
	Fn3808(m, ac, hR)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aj
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	B = e1
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto bs
	}
	W = c
	ad = 0
	at = 368
	goto k
bt:
	gH = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	D = gH
	goto ak
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, f6, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto al
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	if l == cf {
		goto am
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ci == 0 {
		goto an
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 0 {
		goto an
	}
	f7 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, l)
	a = m.M
	c = f7
ao:
	if c == 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto ap
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto aq
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	if v == bi {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	gb = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[37])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cv == 0 {
		goto bt
	}
	gd = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	D = gd
	goto ak
am:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto ar
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	if l == cy {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
an:
	if ch == 0 {
		goto bv
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if f8 != 0 {
		f9 = Fn3829(m, k, l)
		a = m.M
		c = f9
		goto ao
	}
bv:
	ga = Fn3830(m, k, l)
	a = m.M
	c = ga
	goto ao
a8:
	gh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if -1 < gi {
		goto m
	}
	if -1 < cC {
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gj&1073741824 == 0 {
		goto m
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gk&64 == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bk == 0 {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if cD < 1 {
		B = az
		goto b
	}
	bl = bk + 16
	cE = cD
bx:
	gl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gl == C {
		goto s
	}
	cF = cE + -1
	if cF == 0 {
		B = az
		goto b
	}
	bl = bl + 4
	cE = cF
	goto bx
m:
	gn = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bn = gn
	goto ae
bw:
	bm = L
by:
	if bm == 0 {
		goto bz
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if cG != C {
		bm = cG
		goto by
	}
	goto s
bz:
	gm = m.G21
	bn = base.B2i32(C == gm)
	goto ae
a9:
	gp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[38])))
	gq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gr = m.G14
	if gq != gr {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	q = ag
bB:
	gs = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[39])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aA != 0 {
		goto bC
	}
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if cH < 1073741824 {
		bq = x
		cJ = cH
		goto as
	}
	G = x
	goto g
bA:
	bp = Fn3866(m, ag, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	if bp == 0 {
		goto t
	}
	q = bp
	goto bB
bD:
	if aA <= aB^2147483647 {
		goto bE
	}
	gt = m.G1
	gu = m.G24
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+11009)
	a = m.M
	goto t
as:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
	G = bq
	goto g
bC:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aB != 0 {
		goto bD
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= cI {
		G = q
		goto g
	}
	bq = q
	cJ = cI
	goto as
bE:
	if q == x {
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	if gw != 1 {
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if gx != -1 {
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gz = m.G14
	if gy != gz {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if br&3 != 0 {
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gB = m.G14
	if gA != gB {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cL = 2
	cM = 7
	if uint32(int32(uint32(br)>>(uint(cL)%32))&cM) < uint32(int32(uint32(cK)>>(uint(cL)%32))&cM) {
		goto c
	}
	if br&64 == 0 {
		goto bF
	}
	if cK&64 == 0 {
		goto c
	}
bF:
	cN = 365
	gC = m.Env.PyUnicode_Resize(m, b+124, aB+aA)
	a = m.M
	if gC != 0 {
		B = cN
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cO = 0
	gE = m.Env.PyUnicode_CopyCharacters(m, gD, aA, x, cO, aB)
	a = m.M
	if gE < cO {
		B = cN
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cP {
		G = bs
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cP + 1
	gF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bt = gF
bG:
	if bt != 0 {
		G = bt
		goto g
	}
	goto t
c:
	gG = m.Env.PyUnicode_Concat(m, q, x)
	a = m.M
	bt = gG
	goto bG
bs:
	cQ = 0
	bu = Fn3848(m, ax, D)
	a = m.M
	if !(cQ <= bu) {
		ap = D
		aq = c
		ar = cQ
		as = 368
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto at
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	if bu == bv {
		A = bv
		goto au
	}
	cT = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[40])))
	bw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[41])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bw, gJ)
	a = m.M
	if ah == 0 {
		goto bH
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = ah
bJ:
	h = Fn3844(m, ax, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	by = 369
	if h != 0 {
		goto bK
	}
	e = c
	f = 0
	g = by
	goto a
I:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ee
	if aa == ee {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aD == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aE == 0 {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
M:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == el {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	eo = m.G1
	Fn3764(m, eo+2979, 372, eo+1116)
	a = m.M
	Fn3807(m, bE, b+128, b+140, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto bL
	}
	hB = m.G1
	hC = m.G6
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	m.Env.PyErr_SetString(m, hD, hB+41105)
	a = m.M
	V = 374
O:
	eP = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = Y
	if aL == 0 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eQ {
		goto P
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eR
	if eR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if y == 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	if z != 0 {
		goto bM
	}
	e = c
	f = E
	g = V
	goto a
au:
	hl = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[42])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dP == 0 {
		goto bN
	}
	hn = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	R = hn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	dQ = 377
	if R == 0 {
		e = c
		f = A
		g = dQ
		goto a
	}
	dR = Fn3848(m, J, R)
	a = m.M
	if dR < 0 {
		e = c
		f = A
		g = dQ
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if dR|bu != 0 {
		goto bP
	}
	Z = c
bQ:
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ea <= 1073741823 {
		goto bR
	}
	H = Z
	p = b
	I = A
	goto l
bH:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto aw
	}
	gK = m.G18
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cV, gL)
	a = m.M
	if gM != 0 {
		goto bS
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = cW
bT:
	e = c
	f = cX
	g = 369
	goto a
aw:
	bx = Fn3770(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	if bx != 0 {
		ai = bx
		goto bJ
	}
	cX = 0
	goto bT
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto ax
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gN = m.G9
	if h == gN {
		goto ay
	}
	gO = m.G10
	if h == gO {
		goto ay
	}
	gP = m.G5
	if h != gP {
		goto bU
	}
ay:
	gQ = m.G9
	c2 = base.B2i32(h == gQ)
bV:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if c2 == 0 {
		goto bW
	}
	if 1073741823 < N {
		goto az
	}
	c3 = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	gR = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[43])))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if c5 == 0 {
		goto bX
	}
	gT = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	n = gT
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n != 0 {
		goto bZ
	}
	e = c
	f = 0
	g = by
	goto a
bU:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if c1 < c0 {
		e = c
		f = c0
		g = by
		goto a
	}
	c2 = c1
	goto bV
d:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[40])))
	bA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[44])))
	gW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bA, gW)
	a = m.M
	if ak == c6 {
		goto b0
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	al = ak
b2:
	i = Fn3844(m, ax, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	bC = 370
	if i != 0 {
		goto b3
	}
	e = c
	f = 0
	g = bC
	goto a
aA:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	r = bz
	goto d
bZ:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	r = n
	goto d
bW:
	if N < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	r = h
	goto d
bX:
	gU = m.Env.PyObject_GetAttr(m, d, c4)
	a = m.M
	n = gU
	goto bY
b5:
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	if N == 1073741823 {
		r = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N == 0 {
		bz = h
		goto aA
	}
	r = h
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if aj == 1073741823 {
		r = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		r = n
		goto d
	}
	bz = n
	goto aA
b0:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aB
	}
	gX = m.G18
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, c9, gY)
	a = m.M
	if gZ != 0 {
		goto b6
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	e = c
	f = da
	g = 370
	goto a
aB:
	bB = Fn3770(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	if bB != 0 {
		al = bB
		goto b2
	}
	e = c
	f = 0
	g = 370
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
b3:
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto aC
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	g0 = m.G9
	if i == g0 {
		goto aD
	}
	g1 = m.G10
	if i == g1 {
		goto aD
	}
	g2 = m.G5
	if i != g2 {
		goto b7
	}
aD:
	g3 = m.G9
	df = base.B2i32(i == g3)
b8:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if df == 0 {
		goto b9
	}
	if 1073741823 < O {
		goto aE
	}
	dg = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	g4 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[45])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if di == 0 {
		goto ca
	}
	g6 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, d, dh)
	a = m.M
	o = g6
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	if o != 0 {
		goto cc
	}
	e = c
	f = 0
	g = bC
	goto a
b7:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if de < dd {
		e = c
		f = dd
		g = bC
		goto a
	}
	df = de
	goto b8
e:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dj
	E = Fn3843(m, r, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	if E != 0 {
		goto cd
	}
	ap = r
	aq = c
	ar = dj
	as = 370
	goto af
aF:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	t = bD
	goto e
cc:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am < 1073741824 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	t = o
	goto e
b9:
	if O < 1073741824 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	t = i
	goto e
ca:
	g7 = m.Env.PyObject_GetAttr(m, d, dh)
	a = m.M
	o = g7
	goto cb
cf:
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	if O == 1073741823 {
		t = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		bD = i
		goto aF
	}
	t = i
	goto e
ce:
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	if am == 1073741823 {
		t = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		t = o
		goto e
	}
	bD = o
	goto aF
cd:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto aG
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto aH
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	bF = g8
cg:
	P = *(*int32)(unsafe.Add(a, uint32(bF)))
	if P == 0 {
		goto ch
	}
	g9 = m.G5
	if P != g9 {
		goto ci
	}
ch:
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if dp != 0 {
		bF = dp
		goto cg
	}
	bG = 0
	Y = bG
	y = bG
	z = bG
cj:
	hb = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[46])))
	hc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dt == 0 {
		goto ck
	}
	hd = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	j = hd
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	if j != 0 {
		goto cm
	}
	aa = 0
	goto I
ci:
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dq + 1
cn:
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dr {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dr + 1
co:
	ha = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Y = P
	y = bH
	z = ha
	goto cj
ck:
	he = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	j = he
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = du + 1
cp:
	hf = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[47])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if dw == 0 {
		goto cq
	}
	hh = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	Q = hh
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q != 0 {
		goto cs
	}
	aa = j
	goto I
cq:
	hi = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	Q = hi
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto aI
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto aJ
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto aK
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dE
	if an == dE {
		aa = dB
		goto I
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	if y == dH {
		goto R
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto R
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if Y == 0 {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	if z == 0 {
		goto T
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto T
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	A = E
	goto au
bN:
	ho = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	R = ho
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hp = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	if F == 0 {
		goto cu
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dV + 1
cv:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[50])))
	u = m.Env.PyObject_VectorcallMethod(m, hr, b+64, int32(-2147483647), F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto aM
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if u != 0 {
		goto cw
	}
cu:
	e = c
	f = A
	g = 381
	goto a
cw:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	hs = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[35])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if d3 == 0 {
		goto cx
	}
	hu = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, d2)
	a = m.M
	S = hu
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	bI = 382
	if S != 0 {
		goto cz
	}
	e = u
	f = A
	g = bI
	goto a
cx:
	hv = m.Env.PyObject_GetAttr(m, d, d2)
	a = m.M
	S = hv
	goto cy
cz:
	hw = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[47])))
	hx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if d5 == 0 {
		goto cA
	}
	hy = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, u, d4)
	a = m.M
	T = hy
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	if T != 0 {
		goto cC
	}
	e = u
	f = A
	g = bI
	goto a
cA:
	hz = m.Env.PyObject_GetAttr(m, u, d4)
	a = m.M
	T = hz
	goto cB
cC:
	hA = m.Env.PyObject_SetItem(m, S, T, u)
	a = m.M
	if !(0 <= hA) {
		e = u
		f = A
		g = bI
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aP
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto aQ
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Z = u
	goto bQ
bR:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	bO = Z
	aR = Z
	bP = eb
	aS = A
	goto ah
bL:
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		eq = 0
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ep + 1
	hE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eq = hE
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eq
	er = b + 68
	es = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[51])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[52])))
	if bJ != hF {
		goto cE
	}
	et = 24
cF:
	eu = *(*int32)(unsafe.Add(a, uint32(aG+et)))
	if eu == 0 {
		goto aR
	}
	hI = m.T0[eu].(func(*base.Module, int32, int32, int32, int32) int32)(m, aG, er, -2147483646, 0)
	a = m.M
	s = hI
cG:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto U
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto U
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	ez = 374
	if s == 0 {
		V = ez
		goto O
	}
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eA + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ao = m.Env.PyObject_VectorcallMethod(m, hL, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto V
	}
	bK = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		eD = bK
		goto cI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC
cI:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eE
	if eE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if ao == 0 {
		V = ez
		goto O
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto aT
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ == eH {
		goto aU
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if hM == ab {
		goto aU
	}
	hN = m.Env.PyException_SetTraceback(m, aJ, ab)
	a = m.M
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	*(*int32)(unsafe.Add(a, uint32(eI)+88)) = aJ
	if aK == 0 {
		goto W
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto W
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
W:
	if aI == 0 {
		goto X
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		goto X
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	if ab == 0 {
		goto Y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eN {
		goto Y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eO
	if eO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	V = 375
	goto O
aR:
	hJ = m.Env.PyObject_VectorcallDict(m, aG, er, int32(-2147483646), int32(0))
	a = m.M
	s = hJ
	goto cG
cE:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+85)))
	if hG&8 == 0 {
		goto aR
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	et = hH
	goto cF
bM:
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(eU <= 1073741823) {
		e = c
		f = E
		g = V
		goto a
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		e = c
		f = E
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = c
	f = E
	g = V
	goto a
ba:
	hS = *(*int32)(unsafe.Add(a, uint32(W)))
	bO = W
	aR = 0
	bP = hS
	aS = ad
	goto ah
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ij, b, dZ, ik, cL, cM, d0, cN, d1, il, im, d2, in, d3, io, d4 int32
	var cO, ip, bX, iq, ir, is, bY, d5, d6, bZ, d7, cP, cQ, d8, it, d9 int32
	var iu, ea, e, F, eb, iv, iw, cR, ec, ix, iy, b0, iz, ed, ee, ef int32
	var a2, iA, eg, eh, ei, iB, iC, iD, b1, ej, ek, el, iE, iF, em, iG int32
	var cS, en, iH, iI, b2, eo, ep, eq, iJ, cT, iK, a9, er, es, iL, iM int32
	var iN, et, G, iO, eu, iP, ev, iQ, iR, C, H, ew, ex, ey, iS, iT int32
	var b3, iU, iV, iW, iX, iY, iZ, U, V, i0, i1, cU, cV, ez, eA, eB int32
	var eC, a3, ba, eD, eE, eF, D, eG, eH, eI, eJ, eK, eL, eM, i2, i3 int32
	var b4, i4, i5, i6, i7, i8, i9, Y, A, eN, eO, eP, eQ, cW, cX, d int32
	var ja, eR, jb, eS, jc, jd, Z, cY, W, eT, eU, c, eV, eW, aa, je int32
	var cZ, ab, jf, eX, c0, eY, c1, eZ, jg, ac, t, u, jh, e0, ji, e1 int32
	var jj, jk, n, e2, bb, jl, jm, g, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, jn, ff, jo, fg, jp, fh, c2, fi, fj, fk, bc, jq int32
	var ad, X, jr, fl, js, jt, ju, jv, jw, c3, fm, fn, c4, jx, fo, c5 int32
	var fp, jy, jz, c6, jA, b5, fq, b6, fr, fs, ft, fu, b7, fv, fw, fx int32
	var fy, fz, fA, fB, fC, b8, fD, fE, fF, fG, fH, fI, fJ, fK, x, jB int32
	var h, fL, fM, jC, jD, fN, fO, fP, b9, jE, fQ, bd, c7, i, ca, cb int32
	var E, v, w, s, j, jF, jG, fR, jH, c8, fS, c9, fT, da, fU, db int32
	var fV, fW, jI, jJ, jK, fX, fY, fZ, o, be, f0, jL, jM, f1, f2, cc int32
	var f3, jN, f4, dc, f5, f6, bf, jO, jP, jQ, jR, dd, f7, f8, f9, jS int32
	var jT, jU, cd, ga, de, gb, gc, gd, df, bg, bh, ge, gf, y, gg, gh int32
	var jV, dg, ae, bi, gi, jW, jX, gj, gk, gl, gm, gn, l, k, gp, gq int32
	var gr, gs, gt, jY, jZ, f, gu, gv, dh, gw, gx, j0, j1, j2, j3, gy int32
	var gz, gA, j4, di, j5, bj, gB, gC, j6, j7, j8, gD, af, gE, p, gF int32
	var gG, gH, j9, ka, kb, kc, gI, gJ, gK, ag, gL, gM, kd, dj, ke, bk int32
	var gN, gO, gP, kf, kg, kh, dk, ki, a4, ah, dl, r, gQ, kj, dm, kk int32
	var bl, gR, gS, kl, km, kn, gT, ai, q, gU, gV, ko, kp, kq, kr, gW int32
	var gX, aj, gY, gZ, ks, dn, kt, bm, g0, g1, g2, ku, kv, kw, do, kx int32
	var a5, ak, dp, z, al, g3, g4, g5, g6, g7, g8, ky, g9, kz, ha, kA int32
	var kB, am, hb, dq, hc, hd, B, he, hf, hg, ce, hh, kC, kD, hi, hj int32
	var dr, ds, hk, hl, hm, hn, ho, dt, hp, hq, hr, kE, hs, ht, kF, kG int32
	var kH, hu, hv, hw, hx, hy, hz, du, dv, hA, dw, dx, dy, dz, dA, bn int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a6, hB, hC int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, hD, hE, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, hF, hG, I, J, K, L, N, O, P, Q, R, S int32
	var T, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, hH, hI, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, hV, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bA, bB, bC, bD, bE, bF, bG, cF, bH, bI, hW, dY, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, hX, hY, aV, aW, cG, cH, aX, aY, aZ, cI int32
	var a0, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, a7, a8, ib int32
	var bT, a1, bU, ic, id, cJ, ie, ig, cK, ih, ii, bV, bW int32
	var kI int64
	var kJ, kK, kL, kM float64
	_, _, _, _, _, _ = is, iA, iD, jR, jU, kH
	ij = m.G0
	b = ij - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dZ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ik
	kI = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == 0 {
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL < 0 {
		goto x
	}
	if cL == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 10256
	iA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a5
	}
	eg = a2 + 4790
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	if l2 < 1 {
		goto a7
	}
	eh = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	if l2 < 1 {
		goto a9
	}
	ei = a2 + 20997
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ei
	iB = m.G15
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, a2+99579, b)
	a = m.M
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 == 0 {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ej {
		goto y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ek
	if ek != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
y:
	el = m.G1
	Fn3764(m, el+10135, 435, el+1116)
	a = m.M
	bV = 0
	bW = b
j:
	m.G0 = bW + 128
	return bV
ae:
	if bU == 0 {
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ic {
		goto z
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = id
	if id != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)+104))
	if cJ == 0 {
		goto A
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ie {
		goto A
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ig
	if ig != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
A:
	cK = *(*int32)(unsafe.Add(a, uint32(a1)+108))
	if cK == 0 {
		bV = bT
		bW = a1
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ih {
		bV = bT
		bW = a1
		goto j
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ii
	if ii != 0 {
		bV = bT
		bW = a1
		goto j
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	bV = bT
	bW = a1
	goto j
e:
	ib = m.G1
	Fn3764(m, ib+10135, a7, ib+1116)
	a = m.M
	bT = 0
	a1 = b
	bU = a8
	goto ae
k:
	if a0 == 0 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hZ {
		goto B
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h0
	if h0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
B:
	if aV == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
C:
	if aW == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h3 {
		goto D
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h4
	if h4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
D:
	if aX == 0 {
		goto E
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto E
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < h7 {
		goto F
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h8
	if h8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h9 {
		goto G
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ia
	if ia != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	bT = cG
	a1 = cH
	bU = cI
	goto ae
H:
	hX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hX {
		aV = bJ
		aW = bK
		cG = bL
		cH = bM
		aX = bN
		aY = bO
		aZ = bP
		cI = bQ
		a0 = bS
		goto k
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hY
	if hY != 0 {
		aV = bJ
		aW = bK
		cG = bL
		cH = bM
		aX = bN
		aY = bO
		aZ = bP
		cI = bQ
		a0 = bS
		goto k
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	aV = bJ
	aW = bK
	cG = bL
	cH = bM
	aX = bN
	aY = bO
	aZ = bP
	cI = bQ
	a0 = bS
	goto k
l:
	hW = m.G1
	Fn3764(m, hW+10135, cF, hW+1116)
	a = m.M
	dY = 0
	if bH == dY {
		aV = bA
		aW = bB
		cG = dY
		cH = bC
		aX = bD
		aY = bE
		aZ = bF
		cI = bG
		a0 = bI
		goto k
	}
	bJ = bA
	bK = bB
	bL = dY
	bM = bC
	bN = bD
	bO = bE
	bP = bF
	bQ = bG
	bR = bH
	bS = bI
	goto H
I:
	bA = dT
	bB = dU
	bC = dO
	bD = dV
	bE = dW
	bF = dX
	bG = dP
	cF = dQ
	bH = dR
	bI = dS
	goto l
af:
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	dO = hL
	dP = hM
	dQ = hN
	dR = hO
	dS = hP
	dT = hQ
	dU = hR
	dV = hS
	dW = hT
	dX = hU
	goto I
m:
	if aU == 0 {
		dO = aK
		dP = aL
		dQ = aM
		dR = aN
		dS = aO
		dT = aP
		dU = aQ
		dV = aR
		dW = aS
		dX = aT
		goto I
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hJ {
		dO = aK
		dP = aL
		dQ = aM
		dR = aN
		dS = aO
		dT = aP
		dU = aQ
		dV = aR
		dW = aS
		dX = aT
		goto I
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hK
	if hK != 0 {
		bA = aP
		bB = aQ
		bC = aK
		bD = aR
		bE = aS
		bF = aT
		bG = aL
		cF = aM
		bH = aN
		bI = aO
		goto l
	}
	hL = aK
	hM = aL
	hN = aM
	hO = aN
	hP = aO
	hQ = aP
	hR = aQ
	hS = aR
	hT = aS
	hU = aT
	hV = aU
	goto af
g:
	hH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hH {
		aK = b
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aE
		aQ = aF
		aR = aG
		aS = aH
		aT = aI
		aU = aJ
		goto m
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hI
	if hI != 0 {
		aK = b
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aE
		aQ = aF
		aR = aG
		aS = aH
		aT = aI
		aU = aJ
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aK = b
	aL = aA
	aM = aB
	aN = aC
	aO = aD
	aP = aE
	aQ = aF
	aR = aG
	aS = aH
	aT = aI
	aU = aJ
	goto m
a:
	if I == 0 {
		aK = b
		aL = J
		aM = K
		aN = L
		aO = N
		aP = O
		aQ = P
		aR = Q
		aS = R
		aT = S
		aU = T
		goto m
	}
	az = I
	aA = J
	aB = K
	aC = L
	aD = N
	aE = O
	aF = P
	aG = Q
	aH = R
	aI = S
	aJ = T
	goto g
h:
	hF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hF {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = ay
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hG
	if hG != 0 {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	I = ao
	J = ap
	K = aq
	L = ar
	N = as
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	T = ay
	goto a
n:
	if bo == 0 {
		I = bp
		J = bq
		K = br
		L = bs
		N = bt
		O = bu
		P = bv
		Q = bw
		R = bx
		S = by
		T = bz
		goto a
	}
	an = bo
	ao = bp
	ap = bq
	aq = br
	ar = bs
	as = bt
	at = bu
	au = bv
	av = bw
	aw = bx
	ax = by
	ay = bz
	goto h
ag:
	hD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hD {
		bo = cs
		bp = ct
		bq = cu
		br = cv
		bs = cw
		bt = cx
		bu = cy
		bv = cz
		bw = cA
		bx = cB
		by = cC
		bz = cD
		goto n
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hE
	if hE != 0 {
		bo = cs
		bp = ct
		bq = cu
		br = cv
		bs = cw
		bt = cx
		bu = cy
		bv = cz
		bw = cA
		bx = cB
		by = cC
		bz = cD
		goto n
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	bo = cs
	bp = ct
	bq = cu
	br = cv
	bs = cw
	bt = cx
	bu = cy
	bv = cz
	bw = cA
	bx = cB
	by = cC
	bz = cD
	goto n
ah:
	if dN == 0 {
		bo = dB
		bp = dC
		bq = dD
		br = dE
		bs = dF
		bt = dG
		bu = dH
		bv = dI
		bw = dJ
		bx = dK
		by = dL
		bz = dM
		goto n
	}
	cs = dB
	ct = dC
	cu = dD
	cv = dE
	cw = dF
	cx = dG
	cy = dH
	cz = dI
	cA = dJ
	cB = dK
	cC = dL
	cD = dM
	cE = dN
	goto ag
o:
	hB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hB {
		goto ai
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hC
	if hC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	dB = cg
	dC = ci
	dD = ch
	dE = ck
	dF = cl
	dG = cm
	dH = cf
	dI = cn
	dJ = co
	dK = cp
	dL = cq
	dM = cr
	dN = cj
	goto ah
b:
	ja = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[35])))
	jb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eS == 0 {
		goto bb
	}
	jc = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, F, eR)
	a = m.M
	Z = jc
bc:
	if Z != 0 {
		goto bd
	}
	a7 = 448
	a8 = d
	goto e
J:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	d = cX
	goto b
be:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[56])))
	em = Fn3868(m, e, iF)
	a = m.M
	if 0 <= em {
		goto bf
	}
	a7 = 438
	a8 = e
	goto e
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eb + 1
bg:
	iv = m.G5
	if e != iv {
		goto be
	}
	iw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[57])))
	ec = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ec {
		b0 = cR
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ec + 1
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[57])))
	b0 = iy
bh:
	iz = m.G5
	ed = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ed {
		d = b0
		goto b
	}
	ee = m.G5
	ef = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	if ef == 0 {
		cW = ee
		cX = b0
		goto J
	}
	d = b0
	goto b
ab:
	switch l2 + -1 {
	case 0:
		cP = 0
		goto aj
	case 1:
		goto bi
	default:
		goto a4
	}
x:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bY == 0 {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d5 {
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = d6
	if d6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto i
ac:
	il = m.G1
	im = Fn3804(m, l3, l1+l2<<2, b+112, b+104, l2, cL, il+10256)
	a = m.M
	if im < 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d2 != 0 {
		cO = d2
		goto bj
	}
	in = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < d3 {
		goto bk
	}
	io = m.G5
	*(*int32)(unsafe.Add(a, uint32(io))) = d3 + 1
bk:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	cO = d4
bj:
	if l2 != 0 {
		e = cO
		goto p
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ip != 0 {
		e = cO
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX + 10256
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX + 100125
	iq = m.G15
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, bX+99579, b+80)
	a = m.M
	goto x
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	goto ac
a3:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	goto ad
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < d8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = d8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	if cP != 0 {
		e = cP
		goto p
	}
	it = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < d9 {
		goto bo
	}
	iu = m.G5
	*(*int32)(unsafe.Add(a, uint32(iu))) = d9 + 1
bo:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ea
	e = ea
	goto p
bi:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d7 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	cP = bZ
	goto aj
a5:
	eg = a2 + 5543
	goto a6
a7:
	eh = 1
	goto a8
a9:
	ei = a2 + 100125
	goto ba
bf:
	if em == 0 {
		goto bq
	}
	iG = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[56])))
	en = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < en {
		b2 = cS
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = en + 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[56])))
	b2 = iI
br:
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		d = b2
		goto b
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep == 0 {
		cW = e
		cX = b2
		goto J
	}
	d = b2
	goto b
bq:
	eq = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[40])))
	cT = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[58])))
	iK = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cT, iK)
	a = m.M
	if a9 == 0 {
		goto bs
	}
	er = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < er {
		G = a9
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = er + 1
	G = a9
ak:
	iO = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[59])))
	iP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if ev == 0 {
		goto bt
	}
	iQ = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, G, eu)
	a = m.M
	C = iQ
bu:
	if C != 0 {
		goto bv
	}
	H = 0
	an = G
	ao = H
	ap = e
	aq = 443
	ar = H
	as = H
	at = H
	au = H
	av = H
	aw = H
	ax = H
	ay = H
	goto h
bs:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto al
	}
	iL = m.G18
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, es, iM)
	a = m.M
	if iN != 0 {
		goto bw
	}
	a7 = 443
	a8 = e
	goto e
al:
	et = Fn3770(m, cT)
	a = m.M
	if et != 0 {
		G = et
		goto ak
	}
	a7 = 443
	a8 = e
	goto e
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bt:
	iR = m.Env.PyObject_GetAttr(m, G, eu)
	a = m.M
	C = iR
	goto bu
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iS = m.G34
	iT = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[60])))
	if ey != iS {
		goto bx
	}
	iU = m.G5
	if b3 == iU {
		goto by
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(b3)+8))
	kK = *(*float64)(unsafe.Add(a, uint32(e)+8))
	iV = m.Env.PyFloat_FromDouble(m, base.F64_mul(kJ, kK))
	a = m.M
	U = iV
K:
	if U != 0 {
		goto bz
	}
	V = 0
	az = C
	aA = e
	aB = 443
	aC = V
	aD = V
	aE = V
	aF = V
	aG = V
	aH = V
	aI = V
	aJ = V
	goto g
bx:
	iX = m.G12
	if ey != iX {
		goto bA
	}
	iY = Fn3870(m, e, b3)
	a = m.M
	U = iY
	goto K
by:
	iW = Fn3869(m, e)
	a = m.M
	U = iW
	goto K
bA:
	iZ = m.Env.PyNumber_Multiply(m, e, b3)
	a = m.M
	U = iZ
	goto K
bz:
	i0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i1 = m.G23
	if i0 == i1 {
		goto bB
	}
	a3 = 0
	ba = C
	eD = b + 116
	eE = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	eF = 0
	D = Fn3757(m, ba, eD, eE, eF)
	a = m.M
	if a3 == eF {
		goto L
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto an
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	eK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eK {
		goto ao
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eL
	if eL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	if D != 0 {
		goto bD
	}
	a7 = 443
	a8 = e
	goto e
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ez {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ez + 1
bE:
	eA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eA + 1
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	a3 = cV
	ba = cU
	eD = b + 112
	eE = 2
	goto bC
bD:
	eM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i2 = m.G34
	i3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[61])))
	if eM != i2 {
		goto bG
	}
	i4 = m.G5
	if b4 == i4 {
		goto bH
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	kM = *(*float64)(unsafe.Add(a, uint32(D)+8))
	i5 = m.Env.PyFloat_FromDouble(m, base.F64_mul(kL, kM))
	a = m.M
	Y = i5
M:
	if Y != 0 {
		goto bI
	}
	A = 0
	cf = A
	cg = A
	ch = e
	ci = A
	cj = A
	ck = 443
	cl = A
	cm = A
	cn = A
	co = A
	cp = A
	cq = A
	cr = A
	a6 = D
	goto o
bG:
	i7 = m.G12
	if eM != i7 {
		goto bJ
	}
	i8 = Fn3870(m, D, b4)
	a = m.M
	Y = i8
	goto M
bH:
	i6 = Fn3869(m, D)
	a = m.M
	Y = i6
	goto M
bJ:
	i9 = m.Env.PyNumber_Multiply(m, D, b4)
	a = m.M
	Y = i9
	goto M
bI:
	eN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		d = Y
		goto b
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		d = Y
		goto b
	}
	cW = e
	cX = Y
	goto J
bb:
	jd = m.Env.PyObject_GetAttr(m, F, eR)
	a = m.M
	Z = jd
	goto bc
bd:
	cY = m.Env.PyObject_Size(m, Z)
	a = m.M
	if cY == -1 {
		W = 0
		az = Z
		aA = d
		aB = 448
		aC = W
		aD = W
		aE = W
		aF = W
		aG = W
		aH = W
		aI = W
		aJ = W
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eT {
		goto ar
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eU
	if eU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		a7 = 450
		a8 = d
		goto e
	}
	eV = 1
	if uint32(eV) < uint32(cY) {
		goto bK
	}
	eW = eV
bL:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cZ = je
bM:
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ab == 0 {
		goto bN
	}
	jf = m.G5
	if ab != jf {
		goto bO
	}
bN:
	eX = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if eX != 0 {
		cZ = eX
		goto bM
	}
	c0 = 0
	ac = c0
	t = c0
	u = c0
bP:
	jh = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[46])))
	ji = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e1 == 0 {
		goto bQ
	}
	jj = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, F, e0)
	a = m.M
	n = jj
bR:
	if n == 0 {
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e2 + 1
bS:
	bb = m.Env.PyLong_FromSsize_t(m, eW)
	a = m.M
	if bb == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	g = m.Env.PyObject_VectorcallMethod(m, jm, b+112, int32(-2147483645), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	e5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e5 {
		goto at
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e6
	if e6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
at:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e7 {
		goto au
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	if e8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if g == 0 {
		goto f
	}
	if t == 0 {
		goto N
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e9 {
		goto N
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if ac == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	if u == 0 {
		goto P
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fd {
		goto P
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fe
	if fe != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	jn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[35])))
	jo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fg == 0 {
		goto bU
	}
	jp = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, F, ff)
	a = m.M
	h = jp
bV:
	fL = 0
	if h != 0 {
		goto bW
	}
	dw = 0
	dx = fL
	dy = 456
	dz = g
av:
	dA = 0
	bA = dw
	bB = dx
	bC = b
	bD = dA
	bE = dA
	bF = dA
	bG = d
	cF = dy
	bH = c
	bI = dz
	goto l
bK:
	eW = cY
	goto bL
bO:
	eY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY + 1
bX:
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eZ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eZ + 1
bY:
	jg = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	t = c1
	u = jg
	goto bP
bQ:
	jk = m.Env.PyObject_GetAttr(m, F, e0)
	a = m.M
	n = jk
	goto bR
q:
	bn = 0
	bJ = bn
	bK = bn
	bL = c
	bM = b
	bN = bn
	bO = bn
	bP = bn
	bQ = d
	bR = c
	bS = fz
	goto H
aw:
	hA = 0
	dw = hA
	dx = hA
	dy = 452
	dz = fH
	goto av
bU:
	jB = m.Env.PyObject_GetAttr(m, F, ff)
	a = m.M
	h = jB
	goto bV
f:
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	jq = m.G60
	if bc == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	X = *(*int32)(unsafe.Add(a, uint32(jq)))
	if ad != X {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = 0
	b6 = bc
b0:
	fr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fr {
		goto Q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fs
	if fs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b1:
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ac
	if b7 == 0 {
		goto R
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fv {
		goto R
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fw
	if fw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	fx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fx {
		goto S
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	if fy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	fz = 0
	if u == fz {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto q
bT:
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto f
	}
	c2 = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		fj = c2
		goto b2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		goto f
	}
	fj = fi
b2:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
r:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = ac
	if b8 == 0 {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
T:
	if t == 0 {
		goto U
	}
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fF {
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	if fG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	fH = 0
	if u == fH {
		goto aw
	}
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fI {
		goto aw
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fJ
	fK = 452
	x = 0
	if fJ != 0 {
		bA = x
		bB = x
		bC = b
		bD = x
		bE = x
		bF = x
		bG = d
		cF = fK
		bH = c
		bI = x
		goto l
	}
	hL = b
	hM = d
	hN = fK
	hO = c
	hP = x
	hQ = x
	hR = x
	hS = x
	hT = x
	hU = x
	hV = u
	goto af
bZ:
	jr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jr)+84))
	if fl&67108864 == 0 {
		goto b3
	}
	js = Fn3805(m, ad, X)
	a = m.M
	c6 = js
ax:
	if c6 == 0 {
		goto r
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b5 = jA
ay:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = fq
	if b5 == fq {
		goto Q
	}
	b6 = b5
	goto b0
b3:
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+84))
	if -1 < ju {
		goto s
	}
	if -1 < fl {
		goto s
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jv&1073741824 == 0 {
		goto s
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if jw&64 == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if c3 == 0 {
		goto b4
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if fm < 1 {
		goto r
	}
	fn = fm
	c4 = c3 + 16
b5:
	jx = *(*int32)(unsafe.Add(a, uint32(c4)))
	if jx == X {
		b5 = bc
		goto ay
	}
	fo = fn + -1
	if fo == 0 {
		goto r
	}
	fn = fo
	c4 = c4 + 4
	goto b5
s:
	jz = m.Env.PyErr_GivenExceptionMatches(m, ad, X)
	a = m.M
	c6 = jz
	goto ax
b4:
	c5 = ad
b6:
	if c5 == 0 {
		goto b7
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c5)+128))
	if fp != X {
		c5 = fp
		goto b6
	}
	b5 = bc
	goto ay
b7:
	jy = m.G21
	c6 = base.B2i32(X == jy)
	goto ax
bW:
	fM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jC = m.G31
	if fM == jC {
		goto b8
	}
	jD = m.G32
	if fM != jD {
		goto b9
	}
b8:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		c7 = fN
		i = g
		ca = fN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fO + 1
	fP = 0
	c7 = fP
	i = g
	ca = fP
az:
	cb = 0
	E = c7
	v = cb
	w = cb
	s = cb
	j = cb
t:
	if ca != 0 {
		goto ca
	}
	jF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jG = m.G31
	fR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jF != jG {
		goto cb
	}
	if fR <= E {
		goto u
	}
	jH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(jH+E<<2)))
	fS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if fS < 1073741824 {
		da = c8
		fU = fS
		goto aA
	}
	db = c8
aB:
	o = db
	be = E + 1
cc:
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jL = m.G32
	if f0 == jL {
		goto cd
	}
	jM = m.G31
	if f0 != jM {
		goto ce
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f1 != 2 {
		bf = f1
		goto aC
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < f3 {
		f4 = f2
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = f3 + 1
	jN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f4 = jN
cf:
	dc = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if f5 <= 1073741823 {
		gc = f5
		gd = cc
		df = dc
		goto aD
	}
	bg = cc
	bh = dc
aE:
	ge = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ge {
		l = bg
		k = bh
		goto v
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gf
	if gf == 0 {
		gl = o
		gm = bg
		gn = bh
		goto aF
	}
	l = bg
	k = bh
v:
	if v == 0 {
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gt {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gt + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	f = m.Env.PyObject_VectorcallMethod(m, jZ, b+112, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gu {
		goto aG
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gv
	if gv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aG:
	dh = 0
	if f != 0 {
		goto ch
	}
	I = i
	J = d
	K = 458
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = s
	S = j
	T = dh
	goto a
b9:
	b9 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if b9 == 0 {
		dw = h
		dx = fL
		dy = 457
		dz = g
		goto av
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	if fQ != 0 {
		c7 = -1
		i = b9
		ca = fQ
		goto az
	}
	bd = 0
	az = b9
	aA = d
	aB = 457
	aC = c
	aD = g
	aE = h
	aF = bd
	aG = bd
	aH = bd
	aI = bd
	aJ = bd
	goto g
X:
	an = o
	ao = i
	ap = d
	aq = du
	ar = c
	as = g
	at = h
	au = v
	av = w
	aw = s
	ax = j
	ay = dv
	goto h
aH:
	dB = hu
	dC = i
	dD = d
	dE = hv
	dF = c
	dG = g
	dH = h
	dI = hw
	dJ = hx
	dK = hy
	dL = j
	dM = 0
	dN = hz
	goto ah
aI:
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		goto aJ
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aJ:
	kE = Fn3839(m)
	a = m.M
	if kE != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hp
	hs = m.G1
	if ae != 0 {
		goto cj
	}
	ht = 20997
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hs + ht
	kF = m.G26
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, hs+42843, b+64)
	a = m.M
ci:
	hu = 0
	hv = 457
	hw = v
	hx = w
	hy = s
	hz = ae
	goto aH
Y:
	I = i
	J = d
	K = 460
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = j
	T = dt
	goto a
w:
	an = r
	ao = i
	ap = d
	aq = 461
	ar = c
	as = g
	at = h
	au = l
	av = k
	aw = f
	ax = j
	ay = 0
	goto h
aK:
	cs = hk
	ct = i
	cu = d
	cv = hl
	cw = c
	cx = g
	cy = h
	cz = l
	cA = k
	cB = f
	cC = hm
	cD = hn
	cE = ho
	goto ag
cl:
	I = i
	J = d
	K = dr
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = al
	T = ds
	goto a
u:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aL:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fZ + 1
cm:
	bJ = h
	bK = v
	bL = c
	bM = b
	bN = w
	bO = s
	bP = j
	bQ = d
	bR = c
	bS = g
	goto H
ca:
	fV = m.T0[ca].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if fV != 0 {
		o = fV
		be = E
		goto cc
	}
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto u
	}
	jI = m.G27
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = Fn3817(m, fW, jJ)
	a = m.M
	if jK != 0 {
		goto cn
	}
	az = i
	aA = d
	aB = 457
	aC = c
	aD = g
	aE = h
	aF = v
	aG = w
	aH = s
	aI = j
	aJ = 0
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(da))) = fU + 1
	db = da
	goto aB
cb:
	if fR <= E {
		goto u
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i+16+E<<2)))
	fT = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fT {
		db = c9
		goto aB
	}
	da = c9
	fU = fT
	goto aA
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aF:
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	l = gm
	k = gn
	goto v
co:
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto aM
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gh
	if gh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	jV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(jV)+112))
	ae = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ae != 0 {
		goto cp
	}
	hp = 0
	goto aI
aN:
	du = 457
	dv = 0
	goto X
ce:
	y = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if y != 0 {
		goto co
	}
	goto aN
aD:
	*(*int32)(unsafe.Add(a, uint32(df))) = gc + 1
	bg = gd
	bh = df
	goto aE
cq:
	cd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ga {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ga + 1
cr:
	de = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741824 <= gb {
		bg = cd
		bh = de
		goto aE
	}
	gc = gb
	gd = cd
	df = de
	goto aD
aC:
	if bf < 3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jO = m.G1
	jP = m.G26
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+99663, b+32)
	a = m.M
	goto aN
cd:
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f6 == 2 {
		goto cq
	}
	bf = f6
	goto aC
cs:
	dd = 0
	f7 = 457
	if bf < dd {
		du = f7
		dv = dd
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	f8 = m.G1
	if bf == 1 {
		goto ct
	}
	f9 = 20997
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f8 + f9
	jS = m.G26
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, f8+42843, b+48)
	a = m.M
	du = f7
	dv = dd
	goto X
ct:
	f9 = 100125
	goto cu
cp:
	bi = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bi == 0 {
		hp = 1
		goto aI
	}
	gi = 0
	jW = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	jX = Fn3841(m, jW, 2)
	a = m.M
	if !(gi <= jX) {
		cf = h
		cg = gi
		ch = d
		ci = i
		cj = ae
		ck = 457
		cl = c
		cm = g
		cn = v
		co = w
		cp = s
		cq = j
		cr = y
		a6 = bi
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gj {
		l = ae
		k = bi
		goto v
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gk
	if gk != 0 {
		l = ae
		k = bi
		goto v
	}
	gl = y
	gm = ae
	gn = bi
	goto aF
ch:
	if s == 0 {
		goto Z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gw {
		goto Z
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gx
	if gx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	j0 = m.G9
	if f == j0 {
		goto aO
	}
	j1 = m.G10
	if f == j1 {
		goto aO
	}
	j2 = m.G5
	if f != j2 {
		goto cv
	}
aO:
	j3 = m.G9
	gz = base.B2i32(f == j3)
cw:
	if gz == 0 {
		E = be
		v = l
		w = k
		s = f
		goto t
	}
	gA = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[40])))
	di = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[64])))
	j5 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j4, di, j5)
	a = m.M
	if bj == 0 {
		goto cx
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gB {
		af = bj
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gB + 1
	af = bj
aP:
	gE = 0
	p = Fn3844(m, k, af)
	a = m.M
	if p != 0 {
		goto cy
	}
	gF = 0
	cf = h
	cg = gF
	ch = d
	ci = i
	cj = gF
	ck = 460
	cl = c
	cm = g
	cn = l
	co = k
	cp = f
	cq = j
	cr = gE
	a6 = af
	goto o
cv:
	gy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gy {
		gz = gy
		goto cw
	}
	I = i
	J = d
	K = 459
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = j
	T = 0
	goto a
cx:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto cz
	}
	j6 = m.G18
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, gC, j7)
	a = m.M
	if j8 == 0 {
		dt = dh
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	gD = Fn3770(m, di)
	a = m.M
	if gD == 0 {
		dt = dh
		goto Y
	}
	af = gD
	goto aP
cy:
	gG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gG {
		goto aQ
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	j9 = m.G9
	if p == j9 {
		goto aR
	}
	ka = m.G10
	if p == ka {
		goto aR
	}
	kb = m.G5
	if p != kb {
		goto cA
	}
aR:
	kc = m.G9
	gK = base.B2i32(p == kc)
cB:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if gK == 0 {
		goto cC
	}
	if 1073741823 < ag {
		goto aS
	}
	gL = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gL
	if gL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	gM = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[40])))
	dj = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[44])))
	ke = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kd, dj, ke)
	a = m.M
	if bk == 0 {
		goto cD
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		r = bk
		goto c
	}
	gO = gN + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gO
	a4 = gO
	ah = bk
cE:
	if 1073741823 < a4 {
		r = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
	if a4 == 1073741823 {
		r = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	if a4 != 0 {
		r = ah
		goto c
	}
	dl = ah
cF:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	r = dl
c:
	gQ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[40])))
	dm = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[65])))
	kk = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, kj, dm, kk)
	a = m.M
	if bl == 0 {
		goto cG
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gR {
		ai = bl
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gR + 1
	ai = bl
aT:
	q = Fn3844(m, k, ai)
	a = m.M
	if q != 0 {
		goto cH
	}
	cf = h
	cg = r
	ch = d
	ci = i
	cj = 0
	ck = 461
	cl = c
	cm = g
	cn = l
	co = k
	cp = f
	cq = j
	cr = gE
	a6 = ai
	goto o
cA:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cB
	}
	hu = gI
	hv = 460
	hw = l
	hx = k
	hy = f
	hz = p
	goto aH
aU:
	dt = 0
	goto Y
cC:
	if 1073741823 < ag {
		r = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	if ag == 1073741823 {
		r = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		r = p
		goto c
	}
	dl = p
	goto cF
cD:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto cI
	}
	kf = m.G18
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, gP, kg)
	a = m.M
	if kh == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	dk = Fn3770(m, dj)
	a = m.M
	if dk == 0 {
		goto aU
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dk)))
	a4 = ki
	ah = dk
	goto cE
cG:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto cJ
	}
	kl = m.G18
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, gS, km)
	a = m.M
	if kn == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	gT = Fn3770(m, dm)
	a = m.M
	if gT == 0 {
		goto w
	}
	ai = gT
	goto aT
cH:
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		goto aV
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	ko = m.G9
	if q == ko {
		goto aW
	}
	kp = m.G10
	if q == kp {
		goto aW
	}
	kq = m.G5
	if q != kq {
		goto cK
	}
aW:
	kr = m.G9
	gX = base.B2i32(q == kr)
cL:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if gX == 0 {
		goto cM
	}
	if 1073741823 < aj {
		goto aX
	}
	gY = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gY
	if gY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aX:
	gZ = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[40])))
	dn = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[41])))
	kt = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ks, dn, kt)
	a = m.M
	if bm == 0 {
		goto cN
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g0 {
		z = bm
		goto d
	}
	g1 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g1
	a5 = g1
	ak = bm
cO:
	if 1073741823 < a5 {
		z = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
	if a5 == 1073741823 {
		z = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	if a5 != 0 {
		z = ak
		goto d
	}
	dp = ak
cP:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	z = dp
d:
	al = Fn3843(m, r, z)
	a = m.M
	if al != 0 {
		goto cQ
	}
	hk = r
	hl = 461
	hm = j
	hn = 0
	ho = z
	goto aK
cK:
	gW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gW {
		gX = gW
		goto cL
	}
	an = r
	ao = i
	ap = d
	aq = 461
	ar = c
	as = g
	at = h
	au = l
	av = k
	aw = f
	ax = j
	ay = q
	goto h
cM:
	if 1073741823 < aj {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	if aj == 1073741823 {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		z = q
		goto d
	}
	dp = q
	goto cP
cN:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto cR
	}
	ku = m.G18
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, g2, kv)
	a = m.M
	if kw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	do = Fn3770(m, dn)
	a = m.M
	if do == 0 {
		goto w
	}
	kx = *(*int32)(unsafe.Add(a, uint32(do)))
	a5 = kx
	ak = do
	goto cO
cQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		goto aY
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aY:
	g5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g5 {
		goto aZ
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g6
	if g6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	if j == 0 {
		goto aa
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g7 {
		goto aa
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g8
	if g8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	ky = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[37])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if ha == 0 {
		goto cS
	}
	kA = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, f, g9)
	a = m.M
	am = kA
cT:
	hb = 462
	if am != 0 {
		goto cU
	}
	dr = hb
	ds = 0
a0:
	goto cl
cS:
	kB = m.Env.PyObject_GetAttr(m, f, g9)
	a = m.M
	am = kB
	goto cT
cU:
	dq = Fn3844(m, al, am)
	a = m.M
	if dq == 0 {
		dr = hb
		ds = am
		goto a0
	}
	hc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hc {
		goto a1
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hd
	if hd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		he = 0
		hk = he
		hl = 462
		hm = al
		hn = he
		ho = dq
		goto aK
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hf + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	hg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hg <= ce {
		goto a2
	}
	if ce <= hg>>1 {
		goto a2
	}
	hh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hh {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hh + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce + 1
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kC+ce<<2))) = B
cX:
	hi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hi {
		E = be
		v = l
		w = k
		s = f
		j = al
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hj
	if hj != 0 {
		E = be
		v = l
		w = k
		s = f
		j = al
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = be
	v = l
	w = k
	s = f
	j = al
	goto t
a2:
	kD = m.Env.PyList_Append(m, c, B)
	a = m.M
	if kD != -1 {
		goto cX
	}
	dr = 462
	ds = B
	goto a0
cj:
	ht = 100125
	goto ck
}
func Fn7182(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn7181(m, l0, l1, 0)
	return a
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, fN, b, ag, a9, ba, bN, bb, bO, bc, bP, bd, bQ, be, bR, bf int32
	var bS, bg, bT, bh, bU, bi, bV, fO, fP, fQ, fR, bj, bW, fS, fT, bX int32
	var fU, fV, fW, fX, bY, fY, fZ, f0, f1, bZ, f2, f3, f4, f5, b0, f6 int32
	var f7, f8, f9, b1, ga, gb, b2, gc, av, b3, aw, gd, bk, ge, bl, b4 int32
	var bm, b5, bn, b6, bo, b7, bp, b8, bq, b9, br, ca, bs, cb, bt, cc int32
	var gf, gg, bu, cd, gh, gi, ce, gj, gk, gl, gm, cf, gn, gp, gq, gr int32
	var cg, gs, gt, gu, gv, ch, gw, gx, gy, gz, ci, gA, gB, cj, gC, ax int32
	var ck, ah, gD, cl, cm, gE, gF, gG, f, ay, q, cn, gH, co, ai, c int32
	var E, cp, gI, cq, gJ, cr, gK, gL, cs, ct, gM, cu, gN, cv, gO, gP int32
	var cw, cx, gQ, cy, gR, cz, gS, gT, cA, az, gU, cB, gV, bv, gW, aj int32
	var cC, cD, gX, gY, gZ, g0, g1, cE, r, g2, g3, g4, g5, cF, g6, cG int32
	var cH, cI, cJ, bw, K, g7, g8, bx, by, cK, cL, cM, cN, cO, L, ak int32
	var cP, N, cQ, cR, cS, cT, cU, cV, g9, ha, bz, g, cW, cX, hb, hc int32
	var hd, he, cY, hf, cZ, F, c0, hg, bA, c1, hh, hi, O, hj, c2, hk int32
	var c3, hl, d, hm, c4, hn, c5, ho, hp, c6, c7, hq, c8, hr, c9, hs int32
	var ht, da, db, dc, hu, hv, bB, aA, dd, de, df, dg, hw, dh, hx, di int32
	var hy, hz, y, hA, dj, hB, dk, hC, hD, i, bC, dl, dm, hE, dn, hF int32
	var do, bD, hG, hH, dp, hI, hJ, hK, hL, dq, aB, dr, ds, dt, du, hM int32
	var dv, hN, dw, hO, hP, P, dx, dy, hQ, dz, dA, hR, bE, hS, al, dB int32
	var dC, hT, hU, hV, dD, s, hW, dE, hX, dF, hY, hZ, Q, dG, h0, h1 int32
	var bF, bG, dH, dI, dJ, dK, dL, R, dM, am, e, dN, dO, dP, dQ, dR int32
	var dS, dT, h2, dU, h3, dV, h4, h5, G, aC, dW, dX, dY, S, h6, dZ int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, aD, ij, d0, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, aE, o, iv, d1, iw, d2, ix int32
	var iy, h, bH, iz, d3, d4, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, aF, iL, bI, d5, d6, A, d7, iM, iN, d8, iO, iP, d9, ea, eb int32
	var ec, ed, aG, ee, ef, eg, eh, t, bJ, iQ, ei, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, aH, z, i2, i3, ej, i4, i5, ek, el, em int32
	var en, eo, aI, ep, eq, er, es, et, eu, u, i6, ev, i7, ew, i8, i9 int32
	var p, ex, ey, ez, ja, jb, aJ, eA, bK, eB, eC, eD, eE, eF, H, I int32
	var jc, eG, jd, eH, je, jf, eI, jg, eJ, jh, ji, aK, eK, eL, eM, eN int32
	var eO, eP, eQ, B, C, D, eR, eS, bL, T, U, J, V, W, eT, eU int32
	var X, Y, Z, aa, ab, eV, eW, an, ao, ap, aq, aL, aM, aN, aO, eX int32
	var eY, eZ, e0, e1, e2, ar, as, at, e3, v, w, x, j, k, l, n int32
	var e4, ac, ad, ae, af, e5, e6, e7, e8, e9, fa, aP, fb, fc, aQ, fd int32
	var fe, aR, ff, fg, aS, fh, fi, aT, fj, fk, aU, fl, fm, aV, fn, fo int32
	var aW, fp, fq, aX, fr, fs, ft, aY, jj, jk, jl, aZ, fu, fv, a0, fw int32
	var fx, a1, fy, fz, a2, fA, fB, a3, fC, fD, a4, fE, fF, a5, fG, fH int32
	var a6, fI, fJ, a7, fK, fL, fM, au int32
	var a8, jm, jn, jo, jp, jq int64
	_, _, _ = gD, gG, jl
	bM = 0
	fN = m.G0
	b = fN - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	ag = m.G1
	jm = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jq
	if l3 == bM {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto n
	}
	if a9 == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 20997
	gD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aV
	}
	cl = ah + 4790
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	if l2 < 2 {
		goto aX
	}
	cm = 9
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	gE = m.G15
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, ah+99579, b)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fw {
		goto o
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx
	if fx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == 0 {
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto p
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a2 == 0 {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a3 == 0 {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a4 == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fE {
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fF
	if fF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a7 == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
v:
	fM = m.G1
	Fn7374(m, fM+74954, 327, fM+1651)
	a = m.M
	au = 0
j:
	m.G0 = b + 160
	return au
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 20997
	jj = m.G15
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, aY+99579, b+32)
	a = m.M
	goto n
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	co = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cp + 1
aZ:
	gI = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[73])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if cr == 0 {
		goto a0
	}
	gK = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, c, cq, ai)
	a = m.M
	cs = gK
a1:
	ct = 0
	if ct <= cs {
		goto a2
	}
	v = 0
	w = E
	x = 338
b:
	j = v
	k = 0
	l = w
	n = x
a:
	e4 = m.G1
	Fn7374(m, e4+74954, n, e4+1651)
	a = m.M
	ac = j
	ad = k
	ae = l
	af = ct
W:
	if ad == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aP == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto A
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fe
	if fe != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR == 0 {
		goto B
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ff {
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fg
	if fg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aS == 0 {
		goto C
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fh {
		goto C
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fi
	if fi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aT == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto E
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fl {
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fm
	if fm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aV == 0 {
		goto F
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fn {
		goto F
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fo
	if fo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == 0 {
		goto G
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fp {
		goto G
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fq
	if fq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aX == 0 {
		au = af
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fr {
		au = af
		goto j
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fs
	if fs != 0 {
		au = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	au = af
	goto j
L:
	switch l2 + -2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto a3
	default:
		goto aU
	}
M:
	fO = m.G1
	fP = Fn7584(m, l3, l1+l2<<2, b+64, b+112, l2, a9, fO+76841)
	a = m.M
	if fP < 0 {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fQ != 0 {
		goto a4
	}
	fR = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[71])))
	bW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
a4:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if fS != 0 {
		goto a6
	}
	fT = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < bX {
		goto a7
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = bX + 1
a7:
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
a6:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fW != 0 {
		goto a8
	}
	fX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < bY {
		goto a9
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = bY + 1
a9:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fZ
a8:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if f0 != 0 {
		goto ba
	}
	f1 = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < bZ {
		goto bb
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = bZ + 1
bb:
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f3
ba:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f4 != 0 {
		goto bc
	}
	f5 = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < b0 {
		goto bd
	}
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f6))) = b0 + 1
bd:
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f7
bc:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if f8 != 0 {
		goto be
	}
	f9 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < b1 {
		goto bf
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = b1 + 1
bf:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gb
be:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		aw = b2
		goto bg
	}
	gc = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[72])))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	aw = av
bg:
	if 1 < uint32(l2) {
		f = aw
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gd == 0 {
		ft = l2
		goto V
	}
	bk = l2 + 1
	if bk == 2 {
		f = aw
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b+112+bk<<2)))
	if ge == 0 {
		ft = bk
		goto V
	}
	f = aw
	goto d
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	goto M
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bU + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	goto N
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bT {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bT + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	goto O
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bS + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	goto P
R:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bR + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	goto Q
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	goto R
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bP {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bP + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	goto S
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	goto T
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bN {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bN + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	goto U
X:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cb {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cb + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cc {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cc + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	gf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gf != 0 {
		goto bt
	}
	gg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[71])))
	cd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cd {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cd + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
bt:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gh != 0 {
		goto bv
	}
	gi = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ce {
		goto bw
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = ce + 1
bw:
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gk
bv:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gl != 0 {
		goto bx
	}
	gm = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < cf {
		goto by
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = cf + 1
by:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gp
bx:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gq != 0 {
		goto bz
	}
	gr = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < cg {
		goto bA
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = cg + 1
bA:
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gt
bz:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gu != 0 {
		goto bB
	}
	gv = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ch {
		goto bC
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = ch + 1
bC:
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gx
bB:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gy != 0 {
		goto bD
	}
	gz = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < ci {
		goto bE
	}
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA))) = ci + 1
bE:
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gB
bD:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cj != 0 {
		f = cj
		goto d
	}
	gC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[72])))
	ck = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ck {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	f = ax
	goto d
Y:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ca {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ca + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	goto X
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b9 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	goto Y
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b8 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b8 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	goto Z
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b7 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b7 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	goto aa
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b6 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b6 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	goto ab
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b5 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	goto ac
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b4 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bl
	goto ad
aV:
	cl = ah + 5543
	goto aW
aX:
	cm = 2
	goto aY
a0:
	gL = m.Env.PyObject_SetAttr(m, c, cq, ai)
	a = m.M
	cs = gL
	goto a1
a2:
	gM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[74])))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gN)+76))
	if cv == 0 {
		goto bN
	}
	gO = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, co)
	a = m.M
	cw = gO
bO:
	cx = 0
	if cx <= cw {
		goto bP
	}
	v = cx
	w = E
	x = 339
	goto b
bN:
	gP = m.Env.PyObject_SetAttr(m, c, cu, co)
	a = m.M
	cw = gP
	goto bO
bP:
	gQ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[75])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gR)+76))
	if cz == 0 {
		goto bQ
	}
	gS = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, c, cy, q)
	a = m.M
	cA = gS
bR:
	az = 0
	if az <= cA {
		goto bS
	}
	j = 0
	k = az
	l = E
	n = 340
	goto a
bQ:
	gT = m.Env.PyObject_SetAttr(m, c, cy, q)
	a = m.M
	cA = gT
	goto bR
bS:
	gU = m.G5
	if E != gU {
		d = E
		goto ae
	}
	cB = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[82])))
	bv = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[87])))
	gW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bv, gW)
	a = m.M
	if aj == 0 {
		goto bT
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cC {
		r = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC + 1
	r = aj
af:
	g2 = m.G9
	if q == g2 {
		goto ag
	}
	g3 = m.G10
	if q == g3 {
		goto ag
	}
	g4 = m.G5
	if q != g4 {
		goto bU
	}
ag:
	g5 = m.G9
	cG = base.B2i32(q == g5)
bV:
	if cG == 0 {
		goto bW
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if cH < 1073741824 {
		cJ = cH
		bw = q
		goto ah
	}
	K = q
ai:
	g7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g8 = m.G23
	if g7 == g8 {
		goto bX
	}
	cO = b + 68
	L = 0
	ak = r
	cP = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	N = Fn7365(m, ak, cO, cP)
	a = m.M
	if L == 0 {
		goto H
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto H
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto aj
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	g9 = m.G5
	if N != 0 {
		goto bZ
	}
	v = 0
	w = g9
	x = 342
	goto b
al:
	j = 0
	k = az
	l = e3
	n = 342
	goto a
e:
	j = 0
	k = ar
	l = as
	n = at
	goto a
am:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	ar = eZ
	as = e0
	at = e1
	goto e
an:
	eX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eX {
		ar = aL
		as = aM
		at = aN
		goto e
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eY
	if eY != 0 {
		ar = aL
		as = aM
		at = aN
		goto e
	}
	eZ = aL
	e0 = aM
	e1 = aN
	e2 = aO
	goto am
k:
	if aq == 0 {
		ar = an
		as = ao
		at = ap
		goto e
	}
	aL = an
	aM = ao
	aN = ap
	aO = aq
	goto an
l:
	eV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eV {
		an = X
		ao = Y
		ap = Z
		aq = aa
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eW
	if eW != 0 {
		an = X
		ao = Y
		ap = Z
		aq = aa
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	an = X
	ao = Y
	ap = Z
	aq = aa
	goto k
f:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eT {
		goto ao
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eU
	if eU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ao:
	if W == 0 {
		an = T
		ao = d
		ap = U
		aq = V
		goto k
	}
	X = T
	Y = d
	Z = U
	aa = V
	ab = W
	goto l
c:
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		ar = az
		as = B
		at = C
		goto e
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	bL = 0
	if eS != 0 {
		j = bL
		k = bL
		l = B
		n = C
		goto a
	}
	eZ = bL
	e0 = B
	e1 = C
	e2 = D
	goto am
ae:
	hm = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[76])))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)+76))
	if c5 == 0 {
		goto b0
	}
	ho = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, c, c4, d)
	a = m.M
	c6 = ho
b1:
	c7 = 0
	if c7 <= c6 {
		goto b2
	}
	v = c7
	w = d
	x = 343
	goto b
bT:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto b3
	}
	gX = m.G18
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.G5
	g0 = m.Env.PyErr_GivenExceptionMatches(m, cD, gY)
	a = m.M
	if g0 == 0 {
		e3 = gZ
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	g1 = m.G5
	cE = Fn7381(m, bv)
	a = m.M
	if cE == 0 {
		e3 = g1
		goto al
	}
	r = cE
	goto af
bU:
	cF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	g6 = m.G5
	if 0 <= cF {
		cG = cF
		goto bV
	}
	B = g6
	C = 342
	D = r
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cJ + 1
	K = bw
	goto ai
bW:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		K = ai
		goto ai
	}
	cJ = cI
	bw = ai
	goto ah
bX:
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cK {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cK + 1
b4:
	cL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cL + 1
b5:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	cO = b + 64
	L = by
	ak = bx
	cP = 2
	goto bY
bZ:
	ha = m.G5
	bz = 0
	g = Fn7592(m, N, bz, bz)
	a = m.M
	if g == 0 {
		X = 0
		Y = ha
		Z = 342
		aa = bz
		ab = N
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	hb = m.G9
	if g == hb {
		goto ar
	}
	hc = m.G10
	if g == hc {
		goto ar
	}
	hd = m.G5
	if g != hd {
		goto b6
	}
ar:
	he = m.G9
	cZ = base.B2i32(g == he)
b7:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if cZ != 0 {
		goto b8
	}
	if 1073741823 < F {
		goto as
	}
	c0 = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	hg = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[88])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c1 {
		O = bA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c1 + 1
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[88])))
	O = hi
g:
	hj = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < c2 {
		goto at
	}
	hk = m.G5
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = c3
	if c3 != 0 {
		goto at
	}
	hl = m.G5
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
at:
	d = O
	goto ae
b6:
	cY = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	hf = m.G5
	if 0 <= cY {
		cZ = cY
		goto b7
	}
	B = hf
	C = 342
	D = g
	goto c
b8:
	if 1073741823 < F {
		O = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	if F == 1073741823 {
		O = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		O = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	O = g
	goto g
b0:
	hp = m.Env.PyObject_SetAttr(m, c, c4, d)
	a = m.M
	c6 = hp
	goto b1
b2:
	hq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[77])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if c9 == 0 {
		goto b9
	}
	hs = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, c, c8, cn)
	a = m.M
	da = hs
ca:
	db = 0
	if db <= da {
		goto cb
	}
	v = db
	w = d
	x = 344
	goto b
b9:
	ht = m.Env.PyObject_SetAttr(m, c, c8, cn)
	a = m.M
	da = ht
	goto ca
cb:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gH
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bB = 0
	aA = m.Env.PyObject_VectorcallMethod(m, hv, b+64, int32(-2147483646), bB)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto au
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if aA == 0 {
		v = bB
		w = d
		x = 345
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < df {
		goto av
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dg
	if dg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	hw = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[79])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if di == 0 {
		goto cd
	}
	hy = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	y = hy
ce:
	if y != 0 {
		goto cf
	}
	v = bB
	w = d
	x = 346
	goto b
cd:
	hz = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	y = hz
	goto ce
cf:
	hA = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[80])))
	hB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if dk == 0 {
		goto cg
	}
	hC = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, y, dj)
	a = m.M
	i = hC
ch:
	if i != 0 {
		goto ci
	}
	bC = 0
	T = bC
	U = 346
	J = y
	V = bC
	W = bC
	goto f
cg:
	hD = m.Env.PyObject_GetAttr(m, y, dj)
	a = m.M
	i = hD
	goto ch
ci:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		goto aw
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	hE = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[81])))
	hF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if do == 0 {
		goto cj
	}
	bD = 346
	hG = m.G1
	hH = m.Env.Py_EnterRecursiveCall(m, hG+10430)
	a = m.M
	if hH != 0 {
		B = d
		C = bD
		D = i
		goto c
	}
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, i, dn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dp != 0 {
		aB = dp
		goto ax
	}
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI != 0 {
		B = d
		C = bD
		D = i
		goto c
	}
	hJ = m.G1
	hK = m.G19
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	m.Env.PyErr_SetString(m, hL, hJ+41256)
	a = m.M
	B = d
	C = bD
	D = i
	goto c
ax:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto ay
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	dt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dt {
		goto az
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = du
	if du != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	hM = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[75])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dw == 0 {
		goto ck
	}
	hO = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	P = hO
cl:
	if P != 0 {
		goto cm
	}
	v = 0
	w = d
	x = 347
	goto b
cj:
	dq = m.Env.PyObject_Call(m, i, dn, int32(0))
	a = m.M
	if dq != 0 {
		aB = dq
		goto ax
	}
	B = d
	C = 346
	D = i
	goto c
ck:
	hP = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	P = hP
	goto cl
cm:
	dx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dx {
		goto aA
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dy
	if dy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	hQ = m.G5
	if P != hQ {
		goto cn
	}
	dz = 0
	H = dz
	I = dz
I:
	jc = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[89])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jd)+76))
	if eH == 0 {
		goto co
	}
	je = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, ay)
	a = m.M
	eI = je
cp:
	if 0 <= eI {
		goto cq
	}
	j = H
	k = I
	l = d
	n = 354
	goto a
aB:
	v = 0
	w = d
	x = 348
	goto b
cn:
	dA = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[82])))
	bE = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[83])))
	hS = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bE, hS)
	a = m.M
	if al == 0 {
		goto cr
	}
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		s = al
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dB + 1
	s = al
aC:
	hW = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[75])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dF == 0 {
		goto cs
	}
	hY = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	Q = hY
ct:
	if Q != 0 {
		goto cu
	}
	dG = 0
	X = dG
	Y = d
	Z = 348
	aa = dG
	ab = s
	goto l
cr:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto cv
	}
	hT = m.G18
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dC, hU)
	a = m.M
	if hV == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dD = Fn7381(m, bE)
	a = m.M
	if dD == 0 {
		goto aB
	}
	s = dD
	goto aC
cs:
	hZ = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	Q = hZ
	goto ct
cu:
	h0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h1 = m.G23
	if h0 == h1 {
		goto cw
	}
	dL = b + 68
	R = 0
	dM = -2147483647
	am = s
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	e = Fn7365(m, am, dL, dM)
	a = m.M
	if R == 0 {
		goto J
	}
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto J
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	dP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dP {
		goto aD
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dQ
	if dQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		goto aE
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	dT = 0
	if e != 0 {
		goto cy
	}
	v = dT
	w = d
	x = 348
	goto b
cw:
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dH {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dH + 1
cz:
	dI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dI {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dI + 1
cA:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto aF
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	dL = b + 64
	R = bG
	dM = 2
	am = bF
	goto cx
cy:
	h2 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[75])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dV == 0 {
		goto cB
	}
	h4 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	G = h4
cC:
	if G != 0 {
		goto cD
	}
	j = dT
	k = e
	l = d
	n = 349
	goto a
cB:
	h5 = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	G = h5
	goto cC
cD:
	aC = 0
	dW = Fn7643(m, e, G)
	a = m.M
	if !(aC <= dW) {
		T = e
		U = 349
		J = G
		V = aC
		W = 0
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto aG
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dW == 0 {
		goto cE
	}
	h6 = m.G14
	if S != h6 {
		goto cF
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dZ {
		t = f
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ + 1
	t = f
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = m.G14
	if bJ != iQ {
		goto cG
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ei {
		z = e
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 1
	z = e
aI:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	ej = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	i4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+16))
	el = 25
	em = 31
	en = 2
	eo = 7
	aI = Fn7641(m, b+64, 3, i4+i5+19, ek<<(uint(el)%32)>>(uint(em)%32)+int32(uint32(ek)>>(uint(en)%32))&eo|(ej<<(uint(el)%32)>>(uint(em)%32)+int32(uint32(ej)>>(uint(en)%32))&eo))
	a = m.M
	if aI != 0 {
		goto cH
	}
	T = e
	U = 350
	J = t
	V = aC
	W = z
	goto f
h:
	i6 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[79])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ew == 0 {
		goto cI
	}
	i8 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	p = i8
cJ:
	ex = 353
	if p == 0 {
		j = u
		k = e
		l = d
		n = ex
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ey {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ey + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	ez = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	aJ = m.Env.PyObject_VectorcallMethod(m, jb, b+148, int32(-2147483645), int32(0))
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto K
	}
	bK = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		eC = bK
		goto cL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB
cL:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	if eD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if aJ == 0 {
		j = u
		k = e
		l = d
		n = ex
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eE {
		H = u
		I = e
		goto I
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eF
	if eF != 0 {
		H = u
		I = e
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	H = u
	I = e
	goto I
aJ:
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	u = et
	goto h
cE:
	ij = m.G14
	if S != ij {
		goto cM
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		o = f
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d0 + 1
	o = f
aK:
	iv = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[75])))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if d2 == 0 {
		goto cN
	}
	ix = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, c, d1)
	a = m.M
	h = ix
cO:
	if h != 0 {
		goto cP
	}
	aL = e
	aM = d
	aN = 352
	aO = o
	goto an
cF:
	h7 = m.G12
	if S != h7 {
		goto cQ
	}
	h8 = m.G12
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+44))
	ia = m.T0[h9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aD = ia
aL:
	if aD != 0 {
		t = aD
		goto aH
	}
	j = 0
	k = e
	l = d
	n = 350
	goto a
cQ:
	ib = m.G34
	if S == ib {
		ic = m.G34
		id = *(*int32)(unsafe.Add(a, uint32(ic)+44))
		ie = m.T0[id].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aD = ie
		goto aL
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[84])))
	ii = m.Env.PyObject_Format(m, f, ih)
	a = m.M
	aD = ii
	goto aL
cM:
	ik = m.G12
	if S != ik {
		goto cR
	}
	il = m.G12
	im = *(*int32)(unsafe.Add(a, uint32(il)+44))
	in = m.T0[im].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aE = in
aM:
	if aE != 0 {
		o = aE
		goto aK
	}
	j = 0
	k = e
	l = d
	n = 352
	goto a
cR:
	io = m.G34
	if S == io {
		ip = m.G34
		iq = *(*int32)(unsafe.Add(a, uint32(ip)+44))
		ir = m.T0[iq].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aE = ir
		goto aM
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[84])))
	iu = m.Env.PyObject_Format(m, f, it)
	a = m.M
	aE = iu
	goto aM
cN:
	iy = m.Env.PyObject_GetAttr(m, c, d1)
	a = m.M
	h = iy
	goto cO
cP:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iz = m.G14
	if bH != iz {
		goto cS
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d3 {
		A = h
		goto cT
	}
	d4 = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = d4
	bI = d4
	d5 = h
cU:
	if 1073741823 < bI {
		goto aN
	}
	d6 = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d6
	if d6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	A = d5
cT:
	d7 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	iO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ea = 25
	eb = 31
	ec = 2
	ed = 7
	aG = Fn7641(m, b+64, 4, iO+iP+13, d9<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d9)>>(uint(ec)%32))&ed|(d8<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d8)>>(uint(ec)%32))&ed))
	a = m.M
	if aG != 0 {
		goto cV
	}
	T = e
	U = 352
	J = A
	V = o
	W = 0
	goto f
cS:
	iA = m.G12
	if bH != iA {
		goto cW
	}
	iB = m.G12
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
	iD = m.T0[iC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aF = iD
aO:
	if aF != 0 {
		goto cX
	}
	X = e
	Y = d
	Z = 352
	aa = o
	ab = h
	goto l
cW:
	iE = m.G34
	if bH == iE {
		iF = m.G34
		iG = *(*int32)(unsafe.Add(a, uint32(iF)+44))
		iH = m.T0[iG].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aF = iH
		goto aO
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[84])))
	iK = m.Env.PyObject_Format(m, h, iJ)
	a = m.M
	aF = iK
	goto aO
cX:
	iL = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = iL
	d5 = aF
	goto cU
cV:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aP
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		u = aG
		goto h
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		u = aG
		goto h
	}
	et = aG
	eu = A
	goto aJ
cG:
	iR = m.G12
	if bJ != iR {
		goto cY
	}
	iS = m.G12
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aH = iU
aQ:
	if aH != 0 {
		z = aH
		goto aI
	}
	T = e
	U = 350
	J = t
	V = aC
	W = 0
	goto f
cY:
	iV = m.G34
	if bJ == iV {
		iW = m.G34
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aH = iY
		goto aQ
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[84])))
	i1 = m.Env.PyObject_Format(m, e, i0)
	a = m.M
	aH = i1
	goto aQ
cH:
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ep {
		goto aR
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eq
	if eq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		u = aI
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		u = aI
		goto h
	}
	et = aI
	eu = z
	goto aJ
cI:
	i9 = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	p = i9
	goto cJ
co:
	jf = m.Env.PyObject_SetAttr(m, c, eG, ay)
	a = m.M
	eI = jf
	goto cp
cq:
	jg = m.G5
	if ay == jg {
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, ji, b+148, int32(-2147483646), int32(0))
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eK {
		goto aS
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	if eL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	if aK != 0 {
		goto c0
	}
	j = H
	k = I
	l = d
	n = 356
	goto a
m:
	eO = m.G5
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < eP {
		ac = H
		ad = I
		ae = d
		af = eO
		goto W
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eP + 1
	ac = H
	ad = I
	ae = d
	af = eQ
	goto W
c0:
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto m
}
func Fn7712(m *base.Module) int32 {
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
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bE
	ao = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ao
	i7 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i7
	bF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100])))
	at = Fn7747(m, b+472, b+480, bF, ao, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bK
	i8 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i8
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	au = Fn7747(m, b+464, b+480, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105]))) = au
	if au == 0 {
		goto a
	}
	N = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bP
	i9 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i9
	ap = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ap
	ja = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ja
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	av = Fn7747(m, b+456, b+480, bQ, ap, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[107]))) = av
	if av == 0 {
		goto a
	}
	O = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bU
	jb = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jb
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104])))
	aw = Fn7747(m, b+448, b+480, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[109]))) = aw
	if aw == 0 {
		goto a
	}
	D = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = b1
	jc = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jc
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	ax = Fn7747(m, b+440, b+480, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	jd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jd
	ay = Fn7747(m, b+432, b+480, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cl
	je = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = je
	cm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[112])))
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	az = Fn7747(m, b+424, b+480, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124]))) = az
	if az == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cs
	jf = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jf
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[113])))
	aA = Fn7747(m, b+416, b+480, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126]))) = aA
	if aA == 0 {
		goto a
	}
	F = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cz
	jg = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jg
	cA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	cB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113])))
	aB = Fn7747(m, b+408, b+480, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128]))) = aB
	if aB == 0 {
		goto a
	}
	G = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cG
	jh = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jh
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[112])))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[113])))
	aC = Fn7747(m, b+400, b+480, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[130]))) = aC
	if aC == 0 {
		goto a
	}
	ag = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cK
	ji = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ji
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[132])))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[133])))
	aD = Fn7747(m, b+392, b+480, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[134]))) = aD
	if aD == 0 {
		goto a
	}
	P = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cO
	jj = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = jj
	cP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cP
	jk = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jk
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[138])))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139])))
	aE = Fn7747(m, b+384, b+480, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140]))) = aE
	if aE == 0 {
		goto a
	}
	ah = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cT
	jl = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jl
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	cV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[142])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[143])))
	aF = Fn7747(m, b+376, b+480, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[144]))) = aF
	if aF == 0 {
		goto a
	}
	ai = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cX
	jm = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jm
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
	aG = Fn7747(m, b+368, b+480, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[146]))) = aG
	if aG == 0 {
		goto a
	}
	V = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c2
	jn = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jn
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	c5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	aH = Fn7747(m, b+360, b+480, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = db
	jo = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jo
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153])))
	aI = Fn7747(m, b+352, b+480, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154]))) = aI
	if aI == 0 {
		goto a
	}
	p = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	jp = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jp
	aJ = Fn7747(m, b+344, b+480, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160]))) = aJ
	if aJ == 0 {
		goto a
	}
	H = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dt
	jq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jq
	du = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	dv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[119])))
	aK = Fn7747(m, b+336, b+480, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[162]))) = aK
	if aK == 0 {
		goto a
	}
	e = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dJ
	jr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jr
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	aL = Fn7747(m, b+328, b+480, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = aL
	if aL == 0 {
		goto a
	}
	I = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dQ
	js = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = js
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[176])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	aM = Fn7747(m, b+320, b+480, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[178]))) = aM
	if aM == 0 {
		goto a
	}
	Q = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dV
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aN
	jt = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jt
	dW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	dX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[182])))
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	aO = Fn7747(m, b+312, b+480, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[184]))) = aO
	if aO == 0 {
		goto a
	}
	W = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dZ
	aP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aP
	ju = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ju
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[186])))
	d2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[187])))
	aQ = Fn7747(m, b+304, b+480, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[188]))) = aQ
	if aQ == 0 {
		goto a
	}
	aj = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d3
	jv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jv
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[99])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[191])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[192])))
	aR = Fn7747(m, b+296, b+480, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[193]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ec
	jw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jw
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	aS = Fn7747(m, b+288, b+480, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202]))) = aS
	if aS == 0 {
		goto a
	}
	d = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = el
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = em
	jx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = jx
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	jy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jy
	aT = Fn7747(m, b+280, b+480, eA, ez, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222]))) = aT
	if aT == 0 {
		goto a
	}
	X = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eC
	jz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jz
	eD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	eE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[224])))
	eF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[225])))
	aU = Fn7747(m, b+272, b+480, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[226]))) = aU
	if aU == 0 {
		goto a
	}
	R = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eI
	jA = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jA
	eJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	eK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[228])))
	eL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[229])))
	aV = Fn7747(m, b+264, b+480, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[230]))) = aV
	if aV == 0 {
		goto a
	}
	f = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eY
	jB = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jB
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	aW = Fn7747(m, b+256, b+480, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242]))) = aW
	if aW == 0 {
		goto a
	}
	q = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e5
	jC = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jC
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	fa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	fb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	jD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jD
	aX = Fn7747(m, b+248, b+480, fb, fa, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246]))) = aX
	if aX == 0 {
		goto a
	}
	s = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
	fl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[250])))
	jE = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jE
	aY = Fn7747(m, b+240, b+480, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[252]))) = aY
	if aY == 0 {
		goto a
	}
	Y = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fn
	jF = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jF
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[255])))
	fq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[256])))
	aZ = Fn7747(m, b+232, b+480, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[257]))) = aZ
	if aZ == 0 {
		goto a
	}
	y = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fv
	jG = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jG
	fw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261])))
	a0 = Fn7747(m, b+224, b+480, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[262]))) = a0
	if a0 == 0 {
		goto a
	}
	l = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fH
	jH = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jH
	fI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	fK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	a1 = Fn7747(m, b+216, b+480, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265]))) = a1
	if a1 == 0 {
		goto a
	}
	r = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fO
	jI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jI
	fP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266])))
	fT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	fU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	jJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jJ
	a2 = Fn7747(m, b+208, b+480, fU, fT, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[268]))) = a2
	if a2 == 0 {
		goto a
	}
	t = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[228])))
	f4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[250])))
	jK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jK
	a3 = Fn7747(m, b+200, b+480, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[270]))) = a3
	if a3 == 0 {
		goto a
	}
	Z = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f6
	jL = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jL
	f7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[255])))
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[272])))
	a4 = Fn7747(m, b+192, b+480, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273]))) = a4
	if a4 == 0 {
		goto a
	}
	ak = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ga
	jM = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jM
	gb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	gc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[260])))
	gd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[275])))
	a5 = Fn7747(m, b+184, b+480, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[276]))) = a5
	if a5 == 0 {
		goto a
	}
	h = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gn
	jN = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jN
	gp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	a6 = Fn7747(m, b+176, b+480, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280]))) = a6
	if a6 == 0 {
		goto a
	}
	al = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gs
	jO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jO
	gt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[99])))
	gu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[277])))
	gv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[282])))
	a7 = Fn7747(m, b+168, b+480, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[283]))) = a7
	if a7 == 0 {
		goto a
	}
	g = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gA
	jP = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = jP
	gB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gF
	jQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jQ
	gG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	gH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	a8 = Fn7747(m, b+160, b+480, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289]))) = a8
	if a8 == 0 {
		goto a
	}
	i = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gS
	jR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jR
	gT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	gU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	gV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	a9 = Fn7747(m, b+152, b+480, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296]))) = a9
	if a9 == 0 {
		goto a
	}
	aa = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gX
	jS = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jS
	gY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[255])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[298])))
	ba = Fn7747(m, b+144, b+480, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[299]))) = ba
	if ba == 0 {
		goto a
	}
	S = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g3
	jT = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jT
	g4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	g5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[260])))
	g6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[301])))
	bb = Fn7747(m, b+136, b+480, g4, g5, g6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[302]))) = bb
	if bb == 0 {
		goto a
	}
	J = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ha
	jU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jU
	hb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	hc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[176])))
	hd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[305])))
	bc = Fn7747(m, b+128, b+480, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[306]))) = bc
	if bc == 0 {
		goto a
	}
	am = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = he
	jV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jV
	hf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	hg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[277])))
	hh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[308])))
	bd = Fn7747(m, b+120, b+480, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[309]))) = bd
	if bd == 0 {
		goto a
	}
	j = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hm
	jW = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = jW
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hq
	jX = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jX
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[312])))
	be = Fn7747(m, b+112, b+480, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[313]))) = be
	if be == 0 {
		goto a
	}
	n = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hC
	jY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jY
	hD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	hE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	hF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[315])))
	bf = Fn7747(m, b+104, b+480, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[316]))) = bf
	if bf == 0 {
		goto a
	}
	ab = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hH
	jZ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jZ
	hI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[255])))
	hK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[318])))
	bg = Fn7747(m, b+96, b+480, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[319]))) = bg
	if bg == 0 {
		goto a
	}
	T = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hN
	j0 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j0
	hO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	hP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[260])))
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[301])))
	bh = Fn7747(m, b+88, b+480, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[321]))) = bh
	if bh == 0 {
		goto a
	}
	ac = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hS
	j1 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j1
	hT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	hU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[176])))
	hV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[324])))
	bi = Fn7747(m, b+80, b+480, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[325]))) = bi
	if bi == 0 {
		goto a
	}
	U = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hX
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bj
	j2 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j2
	hY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	hZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[329])))
	h0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[330])))
	bk = Fn7747(m, b+72, b+480, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[331]))) = bk
	if bk == 0 {
		goto a
	}
	ad = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = h2
	j3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j3
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[176])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[334])))
	bl = Fn7747(m, b+64, b+480, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[335]))) = bl
	if bl == 0 {
		goto a
	}
	ae = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = h7
	j4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j4
	h8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[99])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[118])))
	ia = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[337])))
	bm = Fn7747(m, b+56, b+480, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[338]))) = bm
	if bm == 0 {
		goto a
	}
	k = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = il
	j5 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j5
	im = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	in = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	io = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[342])))
	bn = Fn7747(m, b+48, b+480, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[343]))) = bn
	if bn == 0 {
		goto a
	}
	K = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = is
	j6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j6
	it = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	iu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[228])))
	iv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[345])))
	bo = Fn7747(m, b+40, b+480, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[346]))) = bo
	if bo == 0 {
		goto a
	}
	af = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ix
	j7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j7
	iy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99])))
	iz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[255])))
	iA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[348])))
	bp = Fn7747(m, b+32, b+480, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[349]))) = bp
	if bp == 0 {
		goto a
	}
	z = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iF
	j8 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j8
	iG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	iH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[351])))
	iI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[352])))
	bq = Fn7747(m, b+24, b+480, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[353]))) = bq
	if bq == 0 {
		goto a
	}
	L = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iJ
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = br
	iK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iM
	j9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j9
	iN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	iO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[355])))
	bs = Fn7747(m, b+16, b+480, iN, br, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[356]))) = bs
	if bs == 0 {
		goto a
	}
	u = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	iX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[357])))
	iY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[358])))
	ka = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ka
	bt = Fn7747(m, b+8, b+480, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[360]))) = bt
	if bt == 0 {
		goto a
	}
	A = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i3
	kb = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b))) = kb
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	i5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[362])))
	i6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[363])))
	bu = Fn7747(m, b, b+480, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[364]))) = bu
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
func Fn9531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, bp, fR, aV, aW, bq, aX, br, aY, fS, fT, bs, fU, bt, fV int32
	var bu, aZ, fW, ak, fX, fY, fZ, al, bv, bw, am, bx, a0, a1, by, f0 int32
	var bz, f1, bA, w, c, V, bB, f2, f3, bC, f4, bD, f5, G, f6, bE int32
	var bF, bG, f7, f8, f9, an, bH, bI, bJ, ga, H, gb, gc, bK, gd, bL int32
	var ge, v, gf, bM, gg, bN, gh, gi, q, gj, bO, bP, x, gk, bQ, bR int32
	var bS, e, gl, bT, bU, y, bV, bW, bX, ao, gm, z, bY, gn, ap, a2 int32
	var bZ, b0, b1, b2, W, I, b3, b4, b5, X, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, Y, gp, a3, A, gq, cf, a4, cg, a5, ch, gr, aq, i int32
	var j, ci, a6, gs, gt, Z, cj, ck, cl, cm, gu, cn, gv, co, gw, gx int32
	var d, gy, cp, gz, cq, gA, gB, f, cr, gC, gD, J, a7, cs, ct, cu int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, cv, cw, gM, B, gN, gO, a8, cx int32
	var cy, gP, gQ, K, cz, cA, cB, gR, cC, gS, cD, gT, gU, cE, gV, cF int32
	var cG, cH, gW, gX, L, a9, cI, cJ, cK, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, cL, cM, g6, C, aa, g7, cN, g8, cO, g9, ha, D, cP, cQ, cR int32
	var cS, cT, ar, cU, hb, hc, ab, cV, cW, cX, cY, hd, he, ac, cZ, c0 int32
	var c1, c2, c3, c4, hf, c5, hg, c6, hh, hi, h, c7, hj, hk, c8, ba int32
	var hl, c9, da, hm, hn, ho, hp, hq, hr, hs, ht, db, dc, hu, k, dd int32
	var de, df, hv, dg, hw, dh, hx, hy, di, dj, dk, dl, dm, hz, hA, ad int32
	var dn, do, dp, dq, dr, as, ds, dt, du, dv, dw, dx, dy, hB, dz, hC int32
	var dA, hD, hE, hF, dB, hG, hH, hI, hJ, N, dC, dD, dE, dF, bb, hK int32
	var ae, dG, O, at, dH, dI, dJ, au, dK, dL, dM, av, dN, dO, dP, r int32
	var bc, hL, dQ, dR, dS, bd, dT, af, dU, be, dV, bf, s, t, hM, dW int32
	var hN, dX, hO, hP, g, bg, dY, hQ, hR, dZ, bh, hS, d0, d1, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, d2, d3, h1, l, d4, d5, d6, h2, d7, h3 int32
	var d8, h4, h5, d9, ea, eb, ec, ed, bi, h6, h7, ag, ee, ef, eg, eh int32
	var ei, aw, ej, ek, el, em, en, eo, ep, P, ax, ay, h8, h9, az, eq int32
	var er, es, et, eu, ev, bj, aA, aB, ew, aC, ex, ey, ez, eA, eB, eC int32
	var aD, eD, eE, eF, aE, eG, eH, eI, aF, eJ, eK, bk, bl, ah, bm, eL int32
	var eM, u, aG, eN, eO, n, E, aH, eP, eQ, eR, Q, R, S, T, ia int32
	var eS, ib, ic, id, eT, ie, ig, ih, ii, p, eU, eV, eW, eX, ij, ik int32
	var il, im, in, bn, eY, eZ, io, bo, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, aI, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aJ, fk, fl int32
	var fm, fn, fo, fp, o, aK, fq, fr, ai, fs, ft, fu, aL, fv, fw, aM int32
	var fx, fy, fz, aN, aO, aP, aQ, aR, aS, fA, fB, F, U, fC, fD, aT int32
	var fE, fF, aU, fG, fH, aj int32
	var ip, iq, ir, fI, fJ, is, it, fK, fL, iu, iv, fM, fN, iw, ix, fO int64
	var fP int64
	var iy, iz, iA, iB float64
	_, _, _, _ = fZ, f6, f9, h9
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bp = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	ip = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ip
	if l3 == 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto o
	}
	if aV == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 9042
	f6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aY
	}
	bE = G + 4790
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	if l2 < 1 {
		goto a0
	}
	bF = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	if l2 < 1 {
		goto a2
	}
	bG = G + 20997
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	f7 = m.G15
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, G+99579, b)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	bJ = m.G1
	Fn9343(m, bJ+8999, 714, bJ+2269)
	a = m.M
	aj = 0
j:
	m.G0 = b + 112
	return aj
k:
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == 0 {
		goto q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fE {
		goto q
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fF
	if fF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aU == 0 {
		aj = F
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fG {
		aj = F
		goto j
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fH
	if fH != 0 {
		aj = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aj = F
	goto j
ag:
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fA {
		F = aQ
		U = aR
		goto k
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fB
	if fB != 0 {
		F = aQ
		U = aR
		goto k
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	F = aQ
	U = aR
	goto k
r:
	if aP == 0 {
		F = aN
		U = aO
		goto k
	}
	aQ = aN
	aR = aO
	aS = aP
	goto ag
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
t:
	fz = m.G1
	Fn9343(m, fz+8999, fu, fz+2269)
	a = m.M
	aN = 0
	aO = fs
	aP = ft
	goto r
l:
	gf = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[367])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if bN == 0 {
		goto a4
	}
	gh = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	q = gh
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q != 0 {
		goto a6
	}
	ai = 0
m:
	fs = v
	ft = ai
	fu = 725
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	gb = m.G5
	if H != 0 {
		goto a7
	}
	fs = gb
	ft = 0
	fu = 724
	goto ah
a8:
	ga = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	H = ga
	goto ai
n:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bB + 1
a9:
	f2 = m.G5
	if w != f2 {
		v = w
		goto l
	}
	f3 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[368])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if bD == 0 {
		goto a8
	}
	f5 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	H = f5
	goto ai
ac:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto aj
	case 1:
		goto ba
	default:
		goto aX
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto i
ad:
	aY = 0
	fS = m.G1
	fT = Fn9435(m, l3, l1+l2<<2, b+72, aY, b+64, l2, aV, fS+9042, aY)
	a = m.M
	if fT < aY {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs != 0 {
		aZ = bs
		goto bb
	}
	fU = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < bt {
		goto bc
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = bt + 1
bc:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	aZ = bu
bb:
	if l2 != 0 {
		w = aZ
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fW != 0 {
		w = aZ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 9042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 100125
	fX = m.G15
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, ak+99579, b+32)
	a = m.M
	goto o
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < br {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = br + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	goto ad
aW:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	goto ae
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = by + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	if a0 != 0 {
		w = a0
		goto n
	}
	f0 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < bz {
		goto bg
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = bz + 1
bg:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	w = bA
	goto n
ba:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bx + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a0 = am
	goto aj
aY:
	bE = G + 5543
	goto aZ
a0:
	bF = 1
	goto a1
a2:
	bG = G + 100125
	goto a3
a7:
	gc = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < bK {
		v = H
		goto l
	}
	gd = m.G5
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = bL
	if bL != 0 {
		v = H
		goto l
	}
	ge = m.G5
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	v = H
	goto l
a4:
	gi = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	q = gi
	goto a5
a6:
	gj = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[369])))
	x = m.Env.X_PyType_Lookup(m, bO, bP)
	a = m.M
	if x == 0 {
		goto bi
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gk)+136))
	if bQ != 0 {
		goto bj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bR {
		e = x
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + 1
	e = x
ak:
	gl = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[370])))
	y = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if y == 0 {
		goto bk
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+136))
	if bW != 0 {
		goto bl
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bX + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = y
	bY = bV
bn:
	gn = m.G23
	if bY == gn {
		goto bo
	}
	W = z
	I = 0
	b3 = b + 76
	b4 = -2147483648
bp:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	X = Fn9355(m, W, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	if I == b5 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto al
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if X == ca {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto an
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a3 = gp
bq:
	A = *(*int32)(unsafe.Add(a, uint32(a3)))
	if A == 0 {
		goto br
	}
	gq = m.G5
	if A != gq {
		goto bs
	}
br:
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if cf != 0 {
		a3 = cf
		goto bq
	}
	a4 = 0
	aq = a4
	i = a4
	j = a4
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bu:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, gt, b+72, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ao
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Z != 0 {
		goto bv
	}
	n = a6
	E = 726
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	eR = m.G1
	Fn9343(m, eR+8999, E, eR+2269)
	a = m.M
	Fn9344(m, Y, b+108, b+104, b+100)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto x
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ia)+64))
	if eS != 0 {
		goto bw
	}
	ib = m.Env.PyObject_Call(m, e, T, int32(0))
	a = m.M
	p = ib
ap:
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto aq
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto ar
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	if p == 0 {
		goto x
	}
	ij = m.G9
	if p == ij {
		goto as
	}
	ik = m.G10
	if p == ik {
		goto as
	}
	il = m.G5
	if p != il {
		goto bx
	}
as:
	im = m.G9
	bn = base.B2i32(p == im)
by:
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto at
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eZ
	if eZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	if bn < 0 {
		goto x
	}
	if bn != 0 {
		goto bz
	}
	io = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, io, Q, R, S)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
x:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aq
	if aJ == 0 {
		goto y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fk {
		goto y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fl
	if fl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fm {
		goto z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fn
	if fn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		o = n
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		o = n
		goto a
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
	if fp != 0 {
		o = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = n
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK == 0 {
		ai = o
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fq {
		ai = o
		goto m
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fr
	if fr != 0 {
		ai = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ai = o
	goto m
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == 0 {
		n = d
		E = u
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eN {
		n = d
		E = u
		goto b
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eO
	if eO != 0 {
		n = d
		E = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	n = d
	E = u
	goto b
A:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	u = bm
	goto c
av:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto aw
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[372])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cD == cB {
		goto bA
	}
	gT = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, c, cC, K)
	a = m.M
	cE = gT
bB:
	if -1 < cE {
		goto bC
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = gV
	bl = 728
bD:
	if bk == 0 {
		u = bl
		goto c
	}
	ah = bk
	bm = bl
	goto A
ax:
	o = 0
	goto a
bi:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, bP)
	a = m.M
	goto ax
bj:
	bS = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, x, q, bO)
	a = m.M
	if bS == 0 {
		goto ax
	}
	e = bS
	goto ak
v:
	a8 = 0
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		o = a8
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		o = a8
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = a8
	goto a
bk:
	gN = m.G4
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetObject(m, gO, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto v
bl:
	ao = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, y, q, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	if ao == 0 {
		goto v
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	z = ao
	bY = gm
	goto bn
bo:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bZ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bZ + 1
bE:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b0 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto ay
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	W = ap
	I = a2
	b3 = b + 72
	b4 = 1
	goto bp
bs:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cg + 1
bG:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ch {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ch + 1
bH:
	gr = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aq = A
	i = a5
	j = gr
	goto bt
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto az
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
az:
	gu = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[372])))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if co == 0 {
		goto bI
	}
	gw = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	d = gw
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto bK
	}
	u = 727
	goto c
bI:
	gx = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	d = gx
	goto bJ
bK:
	gy = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[372])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cq == 0 {
		goto bL
	}
	gA = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	f = gA
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	if f != 0 {
		goto bN
	}
	u = 728
	goto c
bL:
	gB = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	f = gB
	goto bM
bN:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gC = m.G12
	gD = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[373])))
	if cr != gC {
		goto bO
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7&1 == 0 {
		goto bP
	}
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cs + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = J
	goto av
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if B != 0 {
		K = B
		goto av
	}
	ah = f
	bm = 728
	goto A
bR:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ct != 0 {
		goto bS
	}
	cw = cv
bT:
	gM = m.Env.PyLong_FromLong(m, cw+1)
	a = m.M
	B = gM
	goto d
bO:
	gJ = m.G34
	if cr != gJ {
		goto bU
	}
	iy = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gK = m.Env.PyFloat_FromDouble(m, base.F64_add(iy, float64(1)))
	a = m.M
	B = gK
	goto d
bP:
	ct = a7 & 2
	cu = int32(uint32(a7) >> 3)
	if cu == 1 {
		goto bR
	}
	if cu != 2 {
		goto bV
	}
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fI = iq<<30 | ir
	if ct != 0 {
		goto bW
	}
	fJ = fI
bX:
	gE = m.Env.PyLong_FromLongLong(m, fJ+1)
	a = m.M
	B = gE
	goto d
bV:
	gF = m.G12
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+48))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	B = gI
	goto d
bW:
	fJ = 0 - fI
	goto bX
bU:
	gL = m.Env.PyNumber_InPlaceAdd(m, f, J)
	a = m.M
	B = gL
	goto d
bS:
	cw = 0 - cv
	goto bT
bA:
	gU = m.Env.PyObject_SetAttr(m, c, cC, K)
	a = m.M
	cE = gU
	goto bB
bC:
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto aA
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gW = m.G12
	gX = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[373])))
	if cH != gW {
		goto bY
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto bZ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cI + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	aa = L
b1:
	g7 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[374])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cO == 0 {
		goto b2
	}
	g9 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	D = g9
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto b4
	}
	ae = 0
	dG = 730
b5:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if ae == at {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dH {
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI
	if dI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dJ
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == dM {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		goto D
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dO
	if dO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	dP = *(*int32)(unsafe.Add(a, uint32(O)+92))
	r = *(*int32)(unsafe.Add(a, uint32(dP)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(dP))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	if r == bc {
		goto b6
	}
	hL = m.G5
	if r != hL {
		goto b7
	}
b6:
	dQ = 0
	if r == dQ {
		goto E
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dV = 0
	bf = dQ
	s = dV
	t = dV
b8:
	Fn9344(m, O, b+96, b+92, b+88)
	a = m.M
	hM = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[372])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dX == 0 {
		goto b9
	}
	hO = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	g = hO
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	bg = 738
	if g != 0 {
		goto cb
	}
	aA = 0
	aB = bg
F:
	ew = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bf
	if aC == 0 {
		goto G
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		goto G
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey
	if ey != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	if eA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eF
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == eF {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
K:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eI
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == eI {
		goto L
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eJ {
		goto L
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eK
	if eK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bk = aA
	bl = aB
	goto bD
M:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ae = hK
	dG = bb
	goto b5
aB:
	bb = 730
	goto M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		goto aB
	}
	aa = C
	goto b1
cc:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cJ != 0 {
		goto cd
	}
	cM = cL
ce:
	g6 = m.Env.PyLong_FromLong(m, cM+1)
	a = m.M
	C = g6
	goto e
bY:
	g3 = m.G34
	if cH != g3 {
		goto cf
	}
	iz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	g4 = m.Env.PyFloat_FromDouble(m, base.F64_add(iz, float64(1)))
	a = m.M
	C = g4
	goto e
bZ:
	cJ = a9 & 2
	cK = int32(uint32(a9) >> 3)
	if cK == 1 {
		goto cc
	}
	if cK != 2 {
		goto cg
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	fK = is<<30 | it
	if cJ != 0 {
		goto ch
	}
	fL = fK
ci:
	gY = m.Env.PyLong_FromLongLong(m, fL+1)
	a = m.M
	C = gY
	goto e
cg:
	gZ = m.G12
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	C = g2
	goto e
ch:
	fL = 0 - fK
	goto ci
cf:
	g5 = m.Env.PyNumber_Add(m, d, L)
	a = m.M
	C = g5
	goto e
cd:
	cM = 0 - cL
	goto ce
b2:
	ha = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	D = ha
	goto b3
b4:
	cP = Fn9461(m, aa, D)
	a = m.M
	if cP < 0 {
		goto aB
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto aC
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto aD
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cT
	if cT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP == 0 {
		goto cj
	}
	if 1073741823 < ar {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
ck:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cU
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, hc, b+72, int32(-2147483647), cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto aE
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ab != 0 {
		goto cl
	}
	bb = 732
	goto M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
cm:
	hf = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[372])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if c6 == 0 {
		goto cn
	}
	hh = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	h = hh
co:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto cp
	}
	n = d
	E = 738
	goto b
aF:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto f
cj:
	if 1073741823 < ar {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, he, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto aG
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ac != 0 {
		goto cr
	}
	bb = 735
	goto M
cl:
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY == 0 {
		c3 = ab
		goto aF
	}
	goto f
cr:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto f
	}
	c3 = ac
	goto aF
cn:
	hi = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	h = hi
	goto co
cp:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hj = m.G12
	hk = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[373])))
	if c7 != hj {
		goto cs
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba&1 == 0 {
		goto ct
	}
	hl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	k = hl
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto cu
	}
	u = 738
	goto c
cv:
	db = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c9 != 0 {
		goto cw
	}
	dc = db
cx:
	hu = m.Env.PyLong_FromLong(m, dc+-1)
	a = m.M
	k = hu
	goto g
cs:
	hr = m.G34
	if c7 != hr {
		goto cy
	}
	iA = *(*float64)(unsafe.Add(a, uint32(h)+8))
	hs = m.Env.PyFloat_FromDouble(m, base.F64_add(iA, float64(-1)))
	a = m.M
	k = hs
	goto g
ct:
	c9 = ba & 2
	da = int32(uint32(ba) >> 3)
	if da == 1 {
		goto cv
	}
	if da != 2 {
		goto cz
	}
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fM = iu<<30 | iv
	if c9 != 0 {
		goto cA
	}
	fN = fM
cB:
	hm = m.Env.PyLong_FromLongLong(m, fN+-1)
	a = m.M
	k = hm
	goto g
cz:
	hn = m.G12
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	hq = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, h, c8)
	a = m.M
	k = hq
	goto g
cA:
	fN = 0 - fM
	goto cB
cy:
	ht = m.Env.PyNumber_InPlaceSubtract(m, h, c8)
	a = m.M
	k = ht
	goto g
cw:
	dc = 0 - db
	goto cx
cu:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto aH
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	hv = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[372])))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hw)+76))
	if dh == df {
		goto cC
	}
	hx = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, k)
	a = m.M
	di = hx
cD:
	if 0 <= di {
		goto cE
	}
	ah = k
	bm = 738
	goto A
cC:
	hy = m.Env.PyObject_SetAttr(m, c, dg, k)
	a = m.M
	di = hy
	goto cD
cE:
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dl + 1
cF:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, hA, b+72, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto aJ
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ad == 0 {
		n = d
		E = 740
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto aK
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aq
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	if as == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	hB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[378])))
	hC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hC)+64))
	if dA != 0 {
		goto cG
	}
	hD = m.Env.PyObject_Call(m, e, dz, int32(0))
	a = m.M
	N = hD
aL:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto aM
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if N == 0 {
		o = d
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dE {
		goto aN
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dF
	if dF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	aQ = d
	aR = v
	aS = d
	goto ag
cG:
	hE = m.G1
	hF = m.Env.Py_EnterRecursiveCall(m, hE+10430)
	a = m.M
	if hF != 0 {
		goto aO
	}
	dB = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, e, dz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dB != 0 {
		N = dB
		goto aL
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG != 0 {
		goto aO
	}
	hH = m.G1
	hI = m.G19
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+41256)
	a = m.M
aO:
	N = 0
	goto aL
b7:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dT {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dT + 1
cH:
	af = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if af != 0 {
		goto cI
	}
	be = 0
aP:
	bf = r
	s = bd
	t = be
	goto b8
cI:
	dU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dU {
		be = af
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dU + 1
	be = af
	goto aP
b9:
	hP = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	g = hP
	goto ca
cb:
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hQ = m.G12
	hR = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[373])))
	if dY != hQ {
		goto cJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bh&1 == 0 {
		goto cK
	}
	hS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = hS
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if l == 0 {
		aA = g
		aB = bg
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto aQ
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	h2 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[372])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h3)+76))
	if d8 == d6 {
		goto cL
	}
	h4 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, c, d7, l)
	a = m.M
	d9 = h4
cM:
	ea = 0
	if d9 < ea {
		aA = ea
		aB = bg
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto aR
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ed + 1
cN:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, h7, b+72, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto aS
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ef
	if ef != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if ag != 0 {
		goto cO
	}
	aA = bi
	aB = 740
	goto F
cP:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d0 != 0 {
		goto cQ
	}
	d3 = d2
cR:
	h1 = m.Env.PyLong_FromLong(m, d3+-1)
	a = m.M
	l = h1
	goto h
cJ:
	hY = m.G34
	if dY != hY {
		goto cS
	}
	iB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hZ = m.Env.PyFloat_FromDouble(m, base.F64_add(iB, float64(-1)))
	a = m.M
	l = hZ
	goto h
cK:
	d0 = bh & 2
	d1 = int32(uint32(bh) >> 3)
	if d1 == 1 {
		goto cP
	}
	if d1 != 2 {
		goto cT
	}
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fO = iw<<30 | ix
	if d0 != 0 {
		goto cU
	}
	fP = fO
cV:
	hT = m.Env.PyLong_FromLongLong(m, fP+-1)
	a = m.M
	l = hT
	goto h
cT:
	hU = m.G12
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+48))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	hX = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, g, dZ)
	a = m.M
	l = hX
	goto h
cU:
	fP = 0 - fO
	goto cV
cS:
	h0 = m.Env.PyNumber_InPlaceSubtract(m, g, dZ)
	a = m.M
	l = h0
	goto h
cQ:
	d3 = 0 - d2
	goto cR
cL:
	h5 = m.Env.PyObject_SetAttr(m, c, d7, l)
	a = m.M
	d9 = h5
	goto cM
cO:
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto aT
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	ei = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bf
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	if aw == ej {
		goto Q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	if s == 0 {
		goto R
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		goto S
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ep
	if ep != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto aU
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if h8 == P {
		goto aU
	}
	h9 = m.Env.PyException_SetTraceback(m, ay, P)
	a = m.M
aU:
	az = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = ay
	if az == 0 {
		goto T
	}
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto T
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	if ax == 0 {
		goto U
	}
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	if P == 0 {
		goto V
	}
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	u = dG
	goto c
bw:
	ic = m.G1
	id = m.Env.Py_EnterRecursiveCall(m, ic+10430)
	a = m.M
	if id != 0 {
		goto aV
	}
	eT = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, e, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eT != 0 {
		p = eT
		goto ap
	}
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie != 0 {
		goto aV
	}
	ig = m.G1
	ih = m.G19
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	m.Env.PyErr_SetString(m, ii, ig+41256)
	a = m.M
aV:
	p = 0
	goto ap
bx:
	in = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bn = in
	goto by
bz:
	if Q == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e2
	if R == e2 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e5
	if S == e5 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aq
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9
	if aI == e9 {
		goto Z
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fa {
		goto Z
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	if fb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fc {
		goto aa
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fd
	if fd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if j == 0 {
		goto ab
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		goto ab
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fg = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if !(fh <= 1073741823) {
		aN = fg
		aO = v
		aP = n
		goto r
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = fh + 1
	aN = fi
	aO = v
	aP = n
	goto r
}
func Fn11159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, i9, b, ea, dq, dr, eb, ds, ec, dt, ed, ja, jb, ee, jc, b4 int32
	var ef, b5, jd, du, je, b6, eg, dv, dw, eh, dx, ei, jf, b7, ej, aF int32
	var jg, ek, el, jh, ji, jj, aG, c, e, em, jk, en, jl, eo, jm, jn int32
	var Q, f, ep, eq, er, jo, jp, es, jq, et, jr, js, D, R, eu, ev int32
	var ew, ex, jt, ey, ju, ez, jv, jw, eA, eB, eC, eD, jx, eE, jy, eF int32
	var jz, jA, S, eG, eH, eI, jB, dy, eJ, jC, jD, eK, eL, jE, dz, jF int32
	var aH, eM, eN, jG, jH, jI, eO, y, jJ, eP, jK, eQ, jL, jM, u, eR int32
	var eS, eT, jN, eU, jO, eV, jP, jQ, E, aI, eW, eX, eY, jR, jS, jT int32
	var jU, jV, jW, jX, aJ, eZ, e0, e1, e2, aK, e3, e4, jY, jZ, b8, dA int32
	var e5, e6, e7, e8, e9, an, aL, fa, j0, j1, h, fb, fc, fd, fe, ff int32
	var fg, fh, fi, j2, j3, fj, j4, dB, fk, fl, dC, j5, j6, j7, j8, fm int32
	var fn, fo, fp, fq, j9, ka, kb, dD, fr, fs, dE, aM, ft, fu, v, fv int32
	var fw, kc, fx, aN, fy, kd, ke, dF, fz, fA, fB, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, kf, dG, fO, kg, kh, ki, d, kj, fP int32
	var kk, fQ, kl, km, T, fR, fS, fT, fU, r, fV, kn, ko, ao, dH, fW int32
	var fX, fY, kp, kq, kr, ks, kt, ku, kv, kw, fZ, f0, kx, ap, s, ky int32
	var f1, f2, kz, aO, dI, f3, dJ, f4, f5, f6, f7, aP, f8, dK, dL, dM int32
	var kA, kB, dN, f9, kC, kD, kE, kF, dO, ga, aQ, kG, kH, aR, gb, b9 int32
	var aS, gc, gd, ge, gf, gg, kI, dP, gh, kJ, kK, kL, kM, F, kN, gi int32
	var kO, gj, kP, kQ, g, gk, gl, gm, ca, G, kR, kS, H, gn, gp, gq int32
	var gr, gs, kT, gt, kU, gu, kV, kW, p, gv, gw, gx, kX, kY, I, kZ int32
	var gy, k0, gz, k1, k2, q, cb, gA, gB, k3, k4, J, gC, k5, gD, k6 int32
	var gE, k7, k8, z, dQ, gF, gG, k9, gH, la, gI, lb, lc, K, gJ, ld int32
	var le, aq, gK, aT, aU, gL, gM, gN, gO, gP, gQ, lf, lg, dR, dS, gR int32
	var gS, gT, gU, dT, gV, aV, gW, dU, gX, gY, gZ, g0, g1, g2, dV, U int32
	var lh, li, lj, cc, dW, g3, g4, g5, g6, cd, ar, g7, g8, lk, V, g9 int32
	var W, ha, hb, hc, hd, he, hf, hg, hh, hi, ll, hj, lm, hk, ln, lo int32
	var hl, hm, hn, ho, lp, hp, lq, hq, lr, ls, L, lt, lu, as, X, dX int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, lv, hD, lw, hE int32
	var lx, ly, hF, hG, A, N, lz, hH, lA, hI, lB, lC, w, hJ, hK, lD int32
	var lE, x, hL, dY, hM, hN, hO, lF, hP, lG, hQ, lH, lI, B, lJ, hR int32
	var lK, hS, lL, lM, O, hT, hU, hV, hW, hX, hY, dZ, hZ, h0, lN, h1 int32
	var lO, h2, lP, lQ, h3, h4, ce, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, aW, ij, ik, cf, cg, ch, ci, cj, ck, cl, il, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, im, in, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, io, Y, ba, ip, cN, cO, cP, iq, ir, is, it, iu, iv, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, iw, ix, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, iy, iz, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, d9, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, iA, iB, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, iC, iD, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, iE, iF, iG, iH, iI, iJ, iK, iL, i, j, k int32
	var l, n, o, iM, dd, de, df, dg, dh, bX, bY, bZ, b0, b1, iN, iO int32
	var aj, ak, al, am, iP, iQ, P, t, C, iR, iS, di, iT, iU, dj, iV int32
	var iW, dk, iX, iY, iZ, dl, lR, lS, lT, dm, i0, i1, dn, i2, i3, do int32
	var i4, i5, i6, b2, b3 int32
	var lU, lV, lW, lX, i7, i8 int64
	var lY float64
	_, _, _, _, _, _, _ = jg, jj, jV, j8, kb, ki, lT
	dp = 0
	i9 = m.G0
	b = i9 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	ea = m.G1
	lU = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lV
	if l3 == dp {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dq < 0 {
		goto t
	}
	if dq == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 13603
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 20997
	jg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aW
	}
	ek = aF + 4790
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	if l2 < 2 {
		goto aY
	}
	el = 3
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, aF+99579, b)
	a = m.M
f:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dn == 0 {
		goto u
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < i2 {
		goto u
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = i3
	if i3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
u:
	do = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if do == 0 {
		goto v
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < i4 {
		goto v
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = i5
	if i5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
v:
	i6 = m.G1
	Fn10885(m, i6+13578, 798, i6+2805)
	a = m.M
	b2 = b
	b3 = 0
g:
	m.G0 = b2 + 176
	return b3
t:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dm == 0 {
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < i0 {
		goto f
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = i1
	if i1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl + 13603
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl + 20997
	lR = m.G15
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_Format(m, lS, dl+99579, b+96)
	a = m.M
	goto t
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = em + 1
a0:
	jk = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[381])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if eo == 0 {
		goto a1
	}
	jm = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, c, en)
	a = m.M
	Q = jm
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	f = 0
	if Q != 0 {
		goto a3
	}
	ba = 799
h:
	ip = 0
	i = e
	j = b
	k = ip
	l = f
	n = ba
	o = ip
a:
	iM = m.G1
	Fn10885(m, iM+13578, n, iM+2805)
	a = m.M
	dd = i
	de = j
	df = k
	dg = l
	dh = o
L:
	if dh == 0 {
		aj = dd
		ak = de
		al = df
		am = dg
		goto w
	}
	bX = dd
	bY = de
	bZ = df
	b0 = dg
	b1 = dh
M:
	iN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iN {
		aj = bX
		ak = bY
		al = bZ
		am = b0
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iO
	if iO != 0 {
		aj = bX
		ak = bY
		al = bZ
		am = b0
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	aj = bX
	ak = bY
	al = bZ
	am = b0
w:
	if al == 0 {
		P = aj
		t = ak
		C = am
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iP {
		P = aj
		t = ak
		C = am
		goto c
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iQ
	if iQ != 0 {
		P = aj
		t = ak
		C = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	P = aj
	t = ak
	C = am
c:
	iR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iR {
		goto N
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iS
	if iS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	di = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if di == 0 {
		goto x
	}
	iT = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iT {
		goto x
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = iU
	if iU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
x:
	dj = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if dj == 0 {
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iV {
		goto y
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iW
	if iW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
y:
	dk = *(*int32)(unsafe.Add(a, uint32(t)+160))
	if dk == 0 {
		b2 = t
		b3 = C
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < iX {
		b2 = t
		b3 = C
		goto g
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = iY
	if iY != 0 {
		b2 = t
		b3 = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	b2 = t
	b3 = C
	goto g
G:
	switch l2 + -2 {
	case 0:
		dv = dp
		goto O
	case 1:
		goto a4
	default:
		goto aV
	}
H:
	ja = m.G1
	jb = Fn11038(m, l3, l1+l2<<2, b+128, b+152, l2, dq, ja+13603)
	a = m.M
	if jb < 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ee != 0 {
		b5 = ee
		goto a5
	}
	jc = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[382])))
	ef = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ef {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ef + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = b4
a5:
	if 1 < uint32(l2) {
		aG = b5
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b+152+l2<<2)))
	if jd == 0 {
		iZ = l2
		goto K
	}
	du = l2 + 1
	if du == 2 {
		aG = b5
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(b+152+du<<2)))
	if je == 0 {
		iZ = du
		goto K
	}
	aG = b5
	goto b
I:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ed {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = ed + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	goto H
J:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ec {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ec + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	goto I
aU:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < eb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = eb + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	goto J
O:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eh {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eh + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ei {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ei + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dx
	if dv != 0 {
		aG = dv
		goto b
	}
	jf = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[382])))
	ej = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ej {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ej + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	aG = b7
	goto b
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eg + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	dv = b6
	goto O
aW:
	ek = aF + 5543
	goto aX
aY:
	el = 2
	goto aZ
a1:
	jn = m.Env.PyObject_GetAttr(m, c, en)
	a = m.M
	Q = jn
	goto a2
i:
	if ag == 0 {
		goto z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iE {
		goto z
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iF
	if iF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ah == 0 {
		goto A
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iG {
		goto A
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iH
	if iH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iI {
		goto B
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iJ
	if iJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if af == 0 {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iK {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iL
	if iL != 0 {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	i = Z
	j = aa
	k = ab
	l = ac
	n = ad
	o = ae
	goto a
P:
	iC = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iC {
		Z = c2
		aa = c3
		ab = c4
		ac = c5
		ad = c6
		ae = c7
		af = c8
		ag = c9
		ah = da
		ai = db
		goto i
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iD
	if iD != 0 {
		Z = c2
		aa = c3
		ab = c4
		ac = c5
		ad = c6
		ae = c7
		af = c8
		ag = c9
		ah = da
		ai = db
		goto i
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	Z = c2
	aa = c3
	ab = c4
	ac = c5
	ad = c6
	ae = c7
	af = c8
	ag = c9
	ah = da
	ai = db
	goto i
j:
	if bW == 0 {
		Z = bM
		aa = bN
		ab = bO
		ac = bP
		ad = bQ
		ae = bR
		af = bS
		ag = bT
		ah = bU
		ai = bV
		goto i
	}
	c2 = bM
	c3 = bN
	c4 = bO
	c5 = bP
	c6 = bQ
	c7 = bR
	c8 = bS
	c9 = bT
	da = bU
	db = bV
	dc = bW
	goto P
k:
	iA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iA {
		bM = at
		bN = au
		bO = av
		bP = ax
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aD
		bW = aE
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iB
	if iB != 0 {
		bM = at
		bN = au
		bO = av
		bP = ax
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aD
		bW = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bM = at
	bN = au
	bO = av
	bP = ax
	bQ = ay
	bR = az
	bS = aA
	bT = aB
	bU = aC
	bV = aD
	bW = aE
	goto j
l:
	d9 = 0
	if bD == d9 {
		bM = bB
		bN = bC
		bO = d9
		bP = bE
		bQ = bF
		bR = bG
		bS = bH
		bT = bI
		bU = bJ
		bV = bK
		bW = bL
		goto j
	}
	at = bB
	au = bC
	av = d9
	aw = bD
	ax = bE
	ay = bF
	az = bG
	aA = bH
	aB = bI
	aC = bJ
	aD = bK
	aE = bL
	goto k
Q:
	iy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iy {
		bB = cQ
		bC = cR
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = cW
		bI = cY
		bJ = cZ
		bK = c0
		bL = c1
		goto l
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iz
	if iz != 0 {
		bB = cQ
		bC = cR
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = cW
		bI = cY
		bJ = cZ
		bK = c0
		bL = c1
		goto l
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bB = cQ
	bC = cR
	bD = cS
	bE = cT
	bF = cU
	bG = cV
	bH = cW
	bI = cY
	bJ = cZ
	bK = c0
	bL = c1
	goto l
m:
	if bw == 0 {
		bB = bp
		bC = bq
		bD = br
		bE = bs
		bF = bt
		bG = bu
		bH = bv
		bI = bx
		bJ = by
		bK = bz
		bL = bA
		goto l
	}
	cQ = bp
	cR = bq
	cS = br
	cT = bs
	cU = bt
	cV = bu
	cW = bv
	cX = bw
	cY = bx
	cZ = by
	c0 = bz
	c1 = bA
	goto Q
C:
	iw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iw {
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		bx = bl
		by = bm
		bz = bn
		bA = bo
		goto m
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ix
	if ix != 0 {
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		bx = bl
		by = bm
		bz = bn
		bA = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bp = bd
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	bx = bl
	by = bm
	bz = bn
	bA = bo
	goto m
R:
	bb = 0
	bc = ir
	bd = e
	be = b
	bf = bb
	bg = f
	bh = is
	bi = bb
	bj = it
	bk = bb
	bl = iu
	bm = iv
	bn = bb
	bo = bb
	goto C
n:
	iq = 0
	ir = cN
	is = cO
	it = cP
	iu = iq
	iv = iq
	goto R
a3:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	jo = m.G5
	if Q != jo {
		A = e
		N = er
		goto T
	}
	jp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[383])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if et == 0 {
		goto be
	}
	jr = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	D = jr
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	if D != 0 {
		goto bg
	}
	ba = 800
	goto h
U:
	ba = 803
	goto h
V:
	Y = 0
	bc = io
	bd = e
	be = b
	bf = Y
	bg = f
	bh = 804
	bi = d
	bj = Y
	bk = Y
	bl = Y
	bm = Y
	bn = Y
	bo = Y
	goto C
o:
	if aX == 0 {
		bp = aY
		bq = aZ
		br = a0
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = a9
		goto m
	}
	bc = aX
	bd = aY
	be = aZ
	bf = a0
	bg = a1
	bh = a2
	bi = a3
	bj = a4
	bk = a5
	bl = a6
	bm = a7
	bn = a8
	bo = a9
	goto C
W:
	im = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < im {
		aX = cz
		aY = cA
		aZ = cB
		a0 = cD
		a1 = cE
		a2 = cF
		a3 = cG
		a4 = cH
		a5 = cI
		a6 = cJ
		a7 = cK
		a8 = cL
		a9 = cM
		goto o
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = in
	if in != 0 {
		aX = cz
		aY = cA
		aZ = cB
		a0 = cD
		a1 = cE
		a2 = cF
		a3 = cG
		a4 = cH
		a5 = cI
		a6 = cJ
		a7 = cK
		a8 = cL
		a9 = cM
		goto o
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aX = cz
	aY = cA
	aZ = cB
	a0 = cD
	a1 = cE
	a2 = cF
	a3 = cG
	a4 = cH
	a5 = cI
	a6 = cJ
	a7 = cK
	a8 = cL
	a9 = cM
	goto o
p:
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	cG = ct
	cH = 0
	cI = cu
	cJ = cv
	cK = cw
	cL = cx
	cM = cy
	goto W
D:
	cm = d0
	cn = e
	co = b
	cp = d1
	cq = d2
	cr = f
	cs = d3
	ct = d4
	cu = d5
	cv = 0
	cw = d6
	cx = d7
	cy = d8
	goto p
q:
	il = 0
	d0 = cf
	d1 = cg
	d2 = ch
	d3 = ci
	d4 = cj
	d5 = ck
	d6 = il
	d7 = il
	d8 = cl
	goto D
X:
	ik = 0
	cf = ij
	cg = g
	ch = ik
	ci = 808
	cj = d
	ck = p
	cl = ik
	goto q
Y:
	aW = 0
	at = e
	au = b
	av = aW
	aw = ig
	ax = f
	ay = ih
	az = d
	aA = ii
	aB = aW
	aC = aW
	aD = aW
	aE = aW
	goto k
bh:
	i = dX
	j = b
	k = hG
	l = f
	n = 812
	o = d
	goto a
Z:
	d0 = h9
	d1 = ia
	d2 = ib
	d3 = ic
	d4 = d
	d5 = p
	d6 = id
	d7 = 0
	d8 = ie
	goto D
bi:
	h8 = 0
	h9 = cd
	ia = ar
	ib = h8
	ic = ca
	id = U
	ie = h8
	goto Z
bj:
	hZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hZ {
		goto aa
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h0
	if h0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	lN = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[384])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(lO)+76))
	if h2 == 0 {
		goto bk
	}
	lP = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, c, h1, O)
	a = m.M
	h3 = lP
bl:
	h4 = 0
	if h4 <= h3 {
		goto bm
	}
	ce = 0
	at = A
	au = b
	av = x
	aw = O
	ax = f
	ay = 815
	az = N
	aA = h4
	aB = ce
	aC = ce
	aD = ce
	aE = ce
	goto k
ab:
	dZ = 0
	c2 = hT
	c3 = b
	c4 = hU
	c5 = f
	c6 = hV
	c7 = hW
	c8 = dZ
	c9 = dZ
	da = dZ
	db = hX
	dc = hY
	goto P
T:
	lz = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[381])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if hI == 0 {
		goto bn
	}
	lB = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, c, hH)
	a = m.M
	w = lB
bo:
	hJ = 814
	if w != 0 {
		goto bp
	}
	i = A
	j = b
	k = 0
	l = f
	n = hJ
	o = N
	goto a
be:
	js = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	D = js
	goto bf
bg:
	R = Fn11085(m, D, e, 1)
	a = m.M
	if R != 0 {
		goto bq
	}
	eu = 0
	gn = eu
	gp = D
	gq = 800
	gr = eu
br:
	gs = 0
	hr = gn
	hs = gp
	ht = gs
	hu = gq
	hv = gr
	hw = gs
bs:
	cf = hr
	cg = hs
	ch = ht
	ci = hu
	cj = hv
	ck = hw
	cl = 0
	goto q
bt:
	hx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hx {
		goto ac
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hy
	if hy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	hz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hz {
		goto ad
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hA
	if hA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hB {
		goto ae
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hC
	if hC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	lv = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[383])))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(lw)+76))
	if hE == 0 {
		goto bu
	}
	lx = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, c, hD, 0)
	a = m.M
	hF = lx
bv:
	hG = 0
	if hF < hG {
		goto bh
	}
	A = dX
	N = d
	goto T
bw:
	kT = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[385])))
	kU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if gu == 0 {
		goto bx
	}
	kV = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, H, gt)
	a = m.M
	p = kV
by:
	if p != 0 {
		goto bz
	}
	gv = 0
	cf = G
	cg = g
	ch = gv
	ci = ca
	cj = d
	ck = gv
	cl = H
	goto q
bq:
	ev = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ev {
		goto af
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ew
	if ew != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ex
	jt = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[383])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if ez == ex {
		goto bA
	}
	jv = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, R)
	a = m.M
	eA = jv
bB:
	eB = 0
	if eB <= eA {
		goto bC
	}
	cN = R
	cO = 800
	cP = eB
	goto n
bA:
	jw = m.Env.PyObject_SetAttr(m, c, ey, R)
	a = m.M
	eA = jw
	goto bB
bC:
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	jx = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[383])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if eF == 0 {
		goto bD
	}
	jz = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	S = jz
bE:
	if S != 0 {
		goto bF
	}
	ba = 801
	goto h
bD:
	jA = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	S = jA
	goto bE
bF:
	eG = m.Env.PyObject_Size(m, S)
	a = m.M
	if eG == -1 {
		cN = S
		cO = 801
		cP = 0
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	if 4 < eG {
		goto bG
	}
	jB = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[386])))
	eJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eJ {
		P = e
		t = b
		C = dy
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eJ + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[386])))
	P = e
	t = b
	C = jD
	goto c
bG:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[387])))
	dz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[388])))
	jF = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jE, dz, jF)
	a = m.M
	if aH == eK {
		goto bH
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		y = aH
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eM + 1
	y = aH
ai:
	jJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[389])))
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eQ == 0 {
		goto bI
	}
	jL = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, y, eP)
	a = m.M
	u = jL
bJ:
	if u != 0 {
		goto bK
	}
	eR = 0
	eZ = eR
	e0 = 803
	e1 = eR
	e2 = y
bL:
	aK = 0
	cQ = e
	cR = b
	cS = eZ
	cT = f
	cU = e0
	cV = e1
	cW = aK
	cX = e2
	cY = aK
	cZ = aK
	c0 = aK
	c1 = aK
	goto Q
bH:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto bM
	}
	jG = m.G18
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, eN, jH)
	a = m.M
	if jI == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eO = Fn10904(m, dz)
	a = m.M
	if eO == 0 {
		goto U
	}
	y = eO
	goto ai
bI:
	jM = m.Env.PyObject_GetAttr(m, y, eP)
	a = m.M
	u = jM
	goto bJ
d:
	kj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[383])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fQ == 0 {
		goto bN
	}
	kl = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	T = kl
bO:
	if T != 0 {
		goto bP
	}
	i = e
	j = b
	k = fh
	l = f
	n = 804
	o = d
	goto a
bQ:
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aj
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	fN = 803
	kf = Fn11046(m)
	a = m.M
	if kf != 0 {
		ba = fN
		goto h
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	fO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO + 20997
	kg = m.G26
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, fO+42843, b+80)
	a = m.M
	i = e
	j = b
	k = dG
	l = f
	n = fN
	o = dG
	goto a
ak:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	d = fK
	goto d
bR:
	fH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fH {
		d = aN
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fI
	if fI != 0 {
		d = aN
		goto d
	}
	fJ = v
	fK = aN
	goto ak
al:
	fG = 0
	at = e
	au = b
	av = fG
	aw = fz
	ax = f
	ay = fA
	az = fG
	aA = fB
	aB = fC
	aC = fD
	aD = fE
	aE = fF
	goto k
bS:
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	jY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jZ = m.G23
	if jY == jZ {
		goto bT
	}
	e9 = b + 132
	an = 0
	aL = u
	fa = -2147483646
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j1
	h = Fn10894(m, aL, e9, fa)
	a = m.M
	if an == 0 {
		goto E
	}
	fb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fb {
		goto E
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fc
	if fc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	ff = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ao:
	fh = 0
	if h != 0 {
		goto bV
	}
	i = e
	j = b
	k = fh
	l = f
	n = 803
	o = 0
	goto a
bK:
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto ap
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	jN = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[383])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eV == 0 {
		goto bW
	}
	jP = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, c, eU)
	a = m.M
	E = jP
bX:
	if E != 0 {
		goto bY
	}
	aI = 0
	fz = u
	fA = 803
	fB = aI
	fC = aI
	fD = aI
	fE = aI
	fF = aI
	goto al
bW:
	jQ = m.Env.PyObject_GetAttr(m, c, eU)
	a = m.M
	E = jQ
	goto bX
bY:
	eW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+56))
	if eX == 0 {
		goto bZ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if eY != 0 {
		goto b0
	}
bZ:
	jR = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jR
	jS = m.G1
	jT = m.G15
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, jS+58385, b+32)
	a = m.M
b1:
	eZ = u
	e0 = 803
	e1 = 0
	e2 = E
	goto bL
b0:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[391])))
	aJ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, E, jX)
	a = m.M
	if aJ != 0 {
		goto bS
	}
	goto b1
bT:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	dA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e5 + 1
b2:
	e6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < e6 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = e6 + 1
b3:
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto aq
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e8
	if e8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	e9 = b + 128
	an = b8
	aL = dA
	fa = 3
	goto bU
bV:
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j2 = m.G32
	if fi == j2 {
		goto b4
	}
	j3 = m.G31
	if fi != j3 {
		goto b5
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fj != 1 {
		dC = fj
		goto ar
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(j4)))
	fk = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fk <= 1073741823 {
		fs = fk
		dE = dB
		goto as
	}
	aM = dB
at:
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		d = aM
		goto d
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu == 0 {
		fJ = h
		fK = aM
		goto ak
	}
	d = aM
	goto d
b6:
	fv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fv {
		goto au
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fw
	if fw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	kc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kc)+112))
	aN = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aN == 0 {
		goto bQ
	}
	fy = 0
	kd = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ke = Fn11045(m, kd, 1)
	a = m.M
	if fy <= ke {
		goto bR
	}
	dF = 0
	fz = aN
	fA = 803
	fB = fy
	fC = dF
	fD = dF
	fE = dF
	fF = v
	goto al
av:
	cN = h
	cO = 803
	cP = 0
	goto n
b5:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto b6
	}
	goto av
as:
	*(*int32)(unsafe.Add(a, uint32(dE))) = fs + 1
	aM = dE
	goto at
b7:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741824 <= fr {
		aM = dD
		goto at
	}
	fs = fr
	dE = dD
	goto as
ar:
	if dC < 2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	j5 = m.G1
	j6 = m.G26
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, j5+99663, b+48)
	a = m.M
	goto av
b4:
	fl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fl == 1 {
		goto b7
	}
	dC = fl
	goto ar
b8:
	fm = 0
	fn = 803
	if !(fm <= dC) {
		fo = 0
		ir = h
		is = fn
		it = fo
		iu = fo
		iv = fm
		goto R
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fp
	fq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fq + 20997
	j9 = m.G26
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, fq+42843, b+64)
	a = m.M
	cN = h
	cO = fn
	cP = fp
	goto n
bN:
	km = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	T = km
	goto bO
bP:
	fR = m.Env.PyObject_Size(m, T)
	a = m.M
	if fR == -1 {
		io = T
		goto V
	}
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		goto aw
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	fU = 0
	r = m.Env.PyLong_FromSsize_t(m, fR)
	a = m.M
	if r == 0 {
		i = e
		j = b
		k = fU
		l = f
		n = 804
		o = d
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kn = m.G12
	ko = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[392])))
	if fV != kn {
		goto b9
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dH&1 == 0 {
		goto ca
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fW {
		s = ao
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW + 1
	s = ao
ax:
	ky = m.G5
	if r == ky {
		goto ay
	}
	f1 = 1
	if r == s {
		aS = f1
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kz = m.G12
	if f2 != kz {
		goto cb
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aO != dI {
		goto cc
	}
	aP = int32(uint32(aO) >> 3)
cd:
	if aP == 0 {
		aS = f1
		goto r
	}
	if aP == 1 {
		goto ce
	}
	f8 = aP<<2 + 8
	dK = s + f8
	dL = r + f8
	dM = aP
cf:
	kA = *(*int32)(unsafe.Add(a, uint32(dL)))
	kB = *(*int32)(unsafe.Add(a, uint32(dK)))
	dN = kA - kB
	if uint32(dM) < 2 {
		aR = dN
		goto az
	}
	f9 = -4
	if dN == 0 {
		dK = dK + f9
		dL = dL + f9
		dM = dM + -1
		goto cf
	}
	aR = dN
az:
	if aR != 0 {
		goto cg
	}
	aS = 1
r:
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto aB
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	if aS == 0 {
		goto ch
	}
	gg = 0
	kI = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[386])))
	gh = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < gh {
		bX = e
		bY = b
		bZ = gg
		b0 = dP
		b1 = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = gh + 1
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[386])))
	bX = e
	bY = b
	bZ = gg
	b0 = kK
	b1 = d
	goto M
e:
	if ap == 0 {
		io = r
		goto V
	}
	s = ap
	goto ax
ci:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fX != 0 {
		goto cj
	}
	f0 = fZ
ck:
	kx = m.Env.PyLong_FromLong(m, f0+4)
	a = m.M
	ap = kx
	goto e
b9:
	ku = m.G34
	if fV != ku {
		goto cl
	}
	lY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	kv = m.Env.PyFloat_FromDouble(m, base.F64_add(lY, float64(4)))
	a = m.M
	ap = kv
	goto e
ca:
	fX = dH & 2
	fY = int32(uint32(dH) >> 3)
	if fY == 1 {
		goto ci
	}
	if fY != 2 {
		goto cm
	}
	lW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	lX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	i7 = lW<<30 | lX
	if fX != 0 {
		goto cn
	}
	i8 = i7
co:
	kp = m.Env.PyLong_FromLongLong(m, i8+4)
	a = m.M
	ap = kp
	goto e
cm:
	kq = m.G12
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+48))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, ao, d)
	a = m.M
	ap = kt
	goto e
cn:
	i8 = 0 - i7
	goto co
cl:
	kw = m.Env.PyNumber_Add(m, ao, d)
	a = m.M
	ap = kw
	goto e
cj:
	f0 = 0 - fZ
	goto ck
s:
	aS = base.B2i32(b9 < 1)
	goto r
ce:
	kG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aR = kG - kH
	goto az
aC:
	ga = 0
	if ga <= dO {
		aS = dO
		goto r
	}
	aQ = 0
	aX = r
	aY = e
	aZ = b
	a0 = s
	a1 = f
	a2 = 804
	a3 = d
	a4 = aQ
	a5 = ga
	a6 = aQ
	a7 = aQ
	a8 = aQ
	a9 = aQ
	goto o
ay:
	kE = m.Env.PyObject_RichCompare(m, r, s, int32(1))
	a = m.M
	kF = Fn11058(m, kE)
	a = m.M
	dO = kF
	goto aC
cb:
	kC = m.G34
	if f2 != kC {
		goto ay
	}
	kD = Fn11160(m, r, s)
	a = m.M
	dO = kD
	goto aC
cc:
	f3 = 3
	dJ = aO & f3
	f4 = dI & f3
	if !(uint32(dJ) <= uint32(f4)) {
		b9 = -1
		goto s
	}
	if !(uint32(f4) <= uint32(dJ)) {
		b9 = 1
		goto s
	}
	f5 = 3
	f6 = int32(uint32(aO) >> (uint(f5) % 32))
	f7 = (f6 - int32(uint32(dI)>>(uint(f5)%32))) * (1 - dJ)
	if f7 != 0 {
		b9 = f7
		goto s
	}
	aP = f6
	goto cd
cg:
	if aO&2 != 0 {
		goto cp
	}
	gb = aR
cq:
	b9 = gb
	goto s
cp:
	gb = 0 - aR
	goto cq
ch:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[393])))
	F = Fn10883(m, kM)
	a = m.M
	if F == 0 {
		i = e
		j = b
		k = fU
		l = f
		n = 807
		o = d
		goto a
	}
	kN = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[394])))
	kO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gj == 0 {
		goto cr
	}
	kP = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, F, gi)
	a = m.M
	g = kP
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g != 0 {
		goto ct
	}
	gk = 0
	hT = e
	hU = gk
	hV = 807
	hW = d
	hX = gk
	hY = F
	goto ab
cr:
	kQ = m.Env.PyObject_GetAttr(m, F, gi)
	a = m.M
	g = kQ
	goto cs
ct:
	gl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gl {
		goto aD
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gm
	if gm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	ca = 807
	G = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[393])))
	H = Fn10883(m, kS)
	a = m.M
	if H != 0 {
		goto bw
	}
	gn = G
	gp = g
	gq = ca
	gr = d
	goto br
bx:
	kW = m.Env.PyObject_GetAttr(m, H, gt)
	a = m.M
	p = kW
	goto by
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gw {
		goto aE
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gx
	if gx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[393])))
	I = Fn10883(m, kY)
	a = m.M
	if I == 0 {
		ij = G
		goto X
	}
	kZ = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[395])))
	k0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gz == 0 {
		goto cu
	}
	k1 = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, I, gy)
	a = m.M
	q = k1
cv:
	if q != 0 {
		goto cw
	}
	cb = 0
	cm = G
	cn = e
	co = b
	cp = g
	cq = cb
	cr = f
	cs = 808
	ct = d
	cu = p
	cv = I
	cw = cb
	cx = cb
	cy = cb
	goto p
cu:
	k2 = m.Env.PyObject_GetAttr(m, I, gy)
	a = m.M
	q = k2
	goto cv
cw:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto aF
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[393])))
	J = Fn10883(m, k4)
	a = m.M
	if J == 0 {
		gC = 0
		h9 = G
		ia = g
		ib = gC
		ic = 808
		id = q
		ie = gC
		goto Z
	}
	k5 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[396])))
	k6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gE == 0 {
		goto cx
	}
	k7 = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, J, gD)
	a = m.M
	z = k7
cy:
	if z != 0 {
		goto cz
	}
	dQ = 0
	cm = G
	cn = e
	co = b
	cp = g
	cq = dQ
	cr = f
	cs = 808
	ct = d
	cu = p
	cv = J
	cw = q
	cx = dQ
	cy = dQ
	goto p
cx:
	k8 = m.Env.PyObject_GetAttr(m, J, gD)
	a = m.M
	z = k8
	goto cy
cz:
	gF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gF {
		goto aG
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gG
	if gG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	k9 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[383])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if gI == 0 {
		goto cA
	}
	lb = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	K = lb
cB:
	if K != 0 {
		goto cC
	}
	gJ = 0
	d0 = G
	d1 = g
	d2 = gJ
	d3 = 809
	d4 = d
	d5 = p
	d6 = q
	d7 = z
	d8 = gJ
	goto D
cA:
	lc = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	K = lc
	goto cB
cC:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[392])))
	aq = Fn11048(m, le, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	if aq == 0 {
		gK = 0
		cm = G
		cn = e
		co = b
		cp = g
		cq = gK
		cr = f
		cs = 809
		ct = d
		cu = p
		cv = K
		cw = q
		cx = z
		cy = gK
		goto p
	}
	aT = 0
	aU = Fn11047(m, K, 4, aT, aT, b+168, aT, 1, aT)
	a = m.M
	if aU == 0 {
		gL = 0
		cz = aT
		cA = e
		cB = b
		cC = g
		cD = gL
		cE = f
		cF = 809
		cG = d
		cH = aq
		cI = p
		cJ = K
		cK = q
		cL = z
		cM = gL
		goto W
	}
	gM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gM {
		goto aH
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gN
	if gN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto aI
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gQ
	lf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lg = m.G23
	if lf == lg {
		goto cD
	}
	dT = gQ
	gV = -2147483646
	aV = q
	gW = b + 132
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	dU = Fn10894(m, aV, gW, gV)
	a = m.M
	Fn10863(m, dT)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gX {
		goto aJ
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gY
	if gY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	gZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gZ {
		goto aK
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = g0
	if g0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aK:
	g1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g1 {
		goto aL
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g2
	if g2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aL:
	dV = 0
	if dU == dV {
		ij = dV
		goto X
	}
	U = m.Env.PyList_New(m, int32(1))
	a = m.M
	if U != 0 {
		goto cF
	}
	cf = dV
	cg = g
	ch = 0
	ci = ca
	cj = d
	ck = p
	cl = dU
	goto q
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gR {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = gR + 1
cG:
	gS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gS {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gS + 1
cH:
	gT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	dT = dS
	gV = 3
	aV = dR
	gW = b + 128
	goto cE
cF:
	lh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(lh))) = dU
	li = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lj = m.G23
	if li == lj {
		goto cI
	}
	cd = 0
	ar = g
	g7 = b + 132
	g8 = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	lk = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[397])))
	if V == 0 {
		goto bi
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g9 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = g9 + 1
cK:
	W = m.Env.PyObject_Vectorcall(m, ar, g7, g8, V)
	a = m.M
	Fn10863(m, cd)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ha {
		goto aN
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hb
	if hb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aN:
	hc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hc {
		goto aO
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hd
	if hd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	he = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < he {
		goto aP
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hf
	if hf != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	hg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hg {
		goto aQ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hh
	if hh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hi
	if W != 0 {
		goto cL
	}
	i = e
	j = b
	k = hi
	l = f
	n = 807
	o = d
	goto a
cI:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < g3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = g3 + 1
cM:
	g4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g4 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = g4 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cc
	g5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g5 {
		goto aR
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	cd = dW
	ar = cc
	g7 = b + 128
	g8 = 2
	goto cJ
cL:
	ll = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[381])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(lm)+76))
	if hk == 0 {
		goto cO
	}
	ln = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, c, hj, W)
	a = m.M
	hl = ln
cP:
	hm = 0
	if hm <= hl {
		goto cQ
	}
	ig = W
	ih = 807
	ii = hm
	goto Y
cO:
	lo = m.Env.PyObject_SetAttr(m, c, hj, W)
	a = m.M
	hl = lo
	goto cP
cQ:
	hn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hn {
		goto aS
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ho
	if ho != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	lp = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[383])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if hq == 0 {
		goto cR
	}
	lr = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	L = lr
cS:
	if L != 0 {
		goto cT
	}
	i = e
	j = b
	k = 0
	l = f
	n = 811
	o = d
	goto a
cR:
	ls = m.Env.PyObject_GetAttr(m, c, hp)
	a = m.M
	L = ls
	goto cS
cT:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[392])))
	as = Fn11048(m, lu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	if as == 0 {
		ig = L
		ih = 811
		ii = 0
		goto Y
	}
	X = 0
	dX = Fn11047(m, L, X, X, b+172, X, X, X, X)
	a = m.M
	if dX != 0 {
		goto bt
	}
	hr = X
	hs = as
	ht = L
	hu = 811
	hv = d
	hw = 0
	goto bs
bu:
	ly = m.Env.PyObject_SetAttr(m, c, hD, int32(0))
	a = m.M
	hF = ly
	goto bv
bn:
	lC = m.Env.PyObject_GetAttr(m, c, hH)
	a = m.M
	w = lC
	goto bo
bp:
	hK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hK {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hK + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	x = m.Env.PyObject_VectorcallMethod(m, lE, b+128, int32(-2147483645), int32(0))
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	if hL < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
F:
	if x != 0 {
		goto cW
	}
	i = A
	j = b
	k = 0
	l = f
	n = hJ
	o = N
	goto a
cV:
	dY = hL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dY
	if dY == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hN = dY
cY:
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hO
	if hO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto F
cX:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hM {
		goto F
	}
	hN = hM
	goto cY
cW:
	lF = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[381])))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if hQ == 0 {
		goto cZ
	}
	lH = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, c, hP)
	a = m.M
	B = lH
c0:
	if B != 0 {
		goto c1
	}
	i = A
	j = b
	k = x
	l = f
	n = 815
	o = N
	goto a
cZ:
	lI = m.Env.PyObject_GetAttr(m, c, hP)
	a = m.M
	B = lI
	goto c0
c1:
	lJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[384])))
	lK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if hS == 0 {
		goto c2
	}
	lL = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, B, hR)
	a = m.M
	O = lL
c3:
	if O != 0 {
		goto bj
	}
	hT = A
	hU = x
	hV = 815
	hW = N
	hX = 0
	hY = B
	goto ab
c2:
	lM = m.Env.PyObject_GetAttr(m, B, hR)
	a = m.M
	O = lM
	goto c3
bk:
	lQ = m.Env.PyObject_SetAttr(m, c, h1, O)
	a = m.M
	h3 = lQ
	goto bl
bm:
	h5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h5 {
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h6
	if h6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	h7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(h7 <= 1073741823) {
		dd = A
		de = b
		df = x
		dg = x
		dh = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h7 + 1
	dd = A
	de = b
	df = x
	dg = x
	dh = N
	goto L
}
