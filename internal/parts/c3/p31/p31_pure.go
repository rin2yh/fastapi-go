//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p30"
	"unsafe"
)

func Fn236(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 5034
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO + 21592
	gd = m.G15
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, aO+102398, b+48)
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
	Fn632(m, f8+5006, 341, f8+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs + 5034
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs + 21592
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bs+102398, b+80)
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
	gs = m.G11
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
	gu = m.G9
	if cv == gu {
		goto aO
	}
	gv = m.G33
	if cv != gv {
		goto aP
	}
aO:
	gw = Fn798(m, bE, d)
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
	Fn632(m, fP+5006, i, fP+1605)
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
	gh = Fn760(m, l3, cf, b+104, bA, b+120, l2, aN, gg+5034, bA)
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
	gc = Fn760(m, l3, cf, b+104, bx, b+120, l2, aN, gb+5034, bx)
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
	Fn667(m, aF, aj, aj, aj)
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
	jf = m.G28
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
	aF = Fn628(m, W, bf, be, fB)
	a = m.M
	Fn602(m, aE)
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
	i3 = m.G24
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
	iN = m.G24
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
	O = Fn619(m, iB)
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
	in = m.Env.PyErr_Format(m, im, ik+60018, b+16)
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
	h1 = m.G28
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
	u = Fn628(m, U, a2, a1, bZ)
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
	h9 = m.G44
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	b1 = 0
	Fn667(m, ia, b1, b1, b1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 5146
	gN = m.G43
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, cM+7274, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	gF = m.G15
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, cA+21363, b+32)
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
	gz = m.G23
	if c == gz {
		goto ai
	}
	gA = m.G24
	if c == gA {
		goto ai
	}
	gB = m.G5
	if c != gB {
		goto bl
	}
ai:
	gC = m.G23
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
	g4 = m.G24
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
	gX = m.G23
	if q == gX {
		goto aj
	}
	gY = m.G24
	if q == gY {
		goto aj
	}
	gZ = m.G5
	if q != gZ {
		goto br
	}
aj:
	g0 = m.G23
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
	hh = m.G28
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
	s = Fn628(m, R, aS, aR, bK)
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
	g5 = m.G24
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
	g6 = m.G24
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
	hb = m.G17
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
	cX = Fn635(m, bH)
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
	L = Fn619(m, hG)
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
	hv = m.G28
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
	t = Fn628(m, S, aV, aU, bP)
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
	hp = m.G17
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
	dg = Fn635(m, bM)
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
	hN = m.G28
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
	au = Fn628(m, T, aY, aX, dM)
	a = m.M
	Fn602(m, at)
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
	Fn667(m, au, bV, bV, bV)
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
	hV = m.G17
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
	dZ = Fn635(m, bW)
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
	iv = m.G23
	if r == iv {
		goto aw
	}
	iw = m.G24
	if r == iw {
		goto aw
	}
	ix = m.G5
	if r != ix {
		goto b3
	}
aw:
	iy = m.G23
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
	iI = m.G28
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
	aB = Fn628(m, V, a5, a4, eP)
	a = m.M
	Fn602(m, aA)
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
	Fn667(m, aB, b5, b5, b5)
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
	Fn602(m, c)
	a = m.M
	e7 = m.G5
	iV = m.G23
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
	i0 = m.G23
	if 1073741823 < fi {
		a9 = a8
		ba = i0
		goto J
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fj
	i1 = m.G23
	if fj != 0 {
		a9 = a8
		ba = i1
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i2 = m.G23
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
	P = Fn619(m, i5)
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
func Fn3366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var rz, c, rA, gO, rB, gP, rC, rD, P, rE, gQ, rF, gR, rG, rH, n int32
	var gS, gT, rI, gU, rJ, gV, rK, rL, T, gW, rM, fi, rN, bL, gX, gY int32
	var rO, rP, rQ, gZ, Y, rR, g0, rS, g1, rT, rU, a7, U, rV, rW, fj int32
	var fk, g2, g3, g4, g5, a8, bM, g6, g7, rX, rY, g8, f, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, rZ, r0, hi, a9, hj, hk, hl, hm, r1, r2 int32
	var hn, ba, ho, hp, hq, hr, r3, r4, hs, bb, ht, hu, hv, hw, r5, r6 int32
	var bc, bd, hx, hy, r7, hz, r8, fl, r9, bN, hA, hB, sa, sb, sc, sd int32
	var se, hC, fm, sf, hD, sg, hE, sh, j, si, hF, sj, fn, sk, bO, hG int32
	var hH, sl, sm, sn, so, sp, hI, fo, sq, hJ, sr, hK, ss, d, st, hL int32
	var su, fp, sv, bP, hM, hN, sw, sx, sy, sz, sA, hO, fq, sB, hP, sC int32
	var hQ, sD, k, sE, hR, sF, fr, sG, bQ, hS, hT, sH, sI, sJ, sK, sL int32
	var hU, fs, sM, hV, sN, hW, sO, l, sP, ft, hX, sQ, sR, dO, sS, fu int32
	var hY, sT, sU, fv, hZ, h0, fw, be, aD, sV, sW, sX, dP, fx, fy, b int32
	var g, e, p, af, h, i, h1, h2, h3, h4, h5, sY, sZ, s0, s1, q int32
	var fz, h6, h7, h8, s2, fA, s3, bR, h9, ia, s4, s5, s6, ib, s7, ic int32
	var s8, id, s9, ta, ie, ig, tb, ih, tc, ii, td, te, ij, ik, il, aE int32
	var im, in, io, tf, ip, tg, fB, th, bS, iq, ir, ti, tj, tk, is, aF int32
	var it, iu, iv, iw, tl, tm, tn, to, ix, iy, iz, tp, tq, bT, bU, iA int32
	var iB, fC, fD, iC, iD, at, dQ, dR, aG, fE, dS, iE, iF, iG, iH, fF int32
	var iI, iJ, iK, tr, ts, iL, fG, tt, iM, iN, tu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, fH, tD, bV, iO, iP, tE, tF, tG, iQ, aH, iR, iS, iT int32
	var iU, iV, iW, tH, tI, G, iX, iY, dT, iZ, i0, tJ, i1, i2, tK, tL int32
	var tM, tN, tO, i3, i4, tP, fI, tQ, bW, i5, i6, tR, tS, tT, i7, aI int32
	var i8, i9, ja, jb, fJ, jc, jd, je, tU, tV, jf, jg, jh, ji, jj, o int32
	var tW, jk, jl, tX, tY, tZ, t0, jm, t1, jn, t2, t3, t4, ag, t5, jo int32
	var jp, t6, t7, au, jq, t8, t9, jr, ua, ub, js, jt, ju, jv, jw, Z int32
	var jx, jy, jz, jA, uc, jB, ud, jC, ue, uf, X, jD, jE, ug, uh, dU int32
	var jF, fK, jG, jH, jI, jJ, jK, jL, ui, uj, av, uk, ul, fL, fM, jM int32
	var jN, jO, jP, dV, bf, jQ, jR, um, aJ, jS, bX, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, un, fN, j6, j7, j8, uo, up, bY int32
	var bZ, j9, ka, fO, fP, kb, kc, aw, dW, dX, aK, kd, dY, ke, kf, kg int32
	var kh, ki, kj, kk, uq, ur, b0, b1, kl, km, fQ, fR, kn, ko, ax, dZ int32
	var d0, aL, fS, d1, kp, kq, kr, ks, kt, ku, kv, kw, us, ut, bg, fT int32
	var kx, ky, kz, uu, uv, uw, ux, uy, uz, uA, uB, kA, kB, kC, uC, uD int32
	var b2, b3, kD, kE, fU, fV, kF, kG, ay, d2, d3, aM, kH, d4, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, uE, bh, aN, fW, fX, kT, kU int32
	var kV, kW, uF, uG, bi, fY, kX, kY, kZ, uH, uI, uJ, uK, uL, uM, uN int32
	var uO, k0, k1, uP, bj, ah, k2, k3, k4, k5, uQ, uR, uS, uT, ai, k6 int32
	var k7, k8, uU, fZ, uV, b4, k9, la, uW, uX, uY, lb, aO, lc, ld, le int32
	var lf, lg, lh, li, uZ, u0, b5, b6, lj, lk, f0, f1, ll, lm, az, d5 int32
	var d6, aP, f2, d7, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, u1 int32
	var f3, u2, b7, ly, lz, u3, u4, u5, lA, b8, lB, lC, lD, u6, u7, lE int32
	var f4, u8, lF, lG, u9, va, vb, vc, vd, ve, vf, vg, lH, lI, vh, aa int32
	var lJ, lK, lL, lM, vi, f5, vj, b9, lN, lO, vk, vl, vm, lP, ca, lQ int32
	var lR, lS, f6, lT, lU, vn, vo, cb, lV, lW, lX, lY, lZ, l3, vp, vq int32
	var cc, l4, l5, l6, l7, l8, H, vr, l9, ma, vs, vt, vu, vv, vw, mb int32
	var f7, f8, mc, md, vx, vy, cd, ce, me, mf, f9, ga, mg, mh, aA, aQ int32
	var d8, d9, mi, ea, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, vz, gb int32
	var vA, cf, mt, mu, vB, vC, vD, mv, cg, mw, mx, my, mz, vE, eb, mA int32
	var vF, vG, vH, vI, mB, vJ, mC, mD, vK, vL, vM, vN, vO, mE, gc, gd int32
	var vP, vQ, ab, vR, mF, vS, vT, bk, vU, vV, bl, mG, mH, vW, vX, ge int32
	var gf, mI, mJ, mK, mL, ec, bm, mM, mN, vY, aR, mO, ch, mP, mQ, mR int32
	var mS, mT, mU, gg, mV, mW, mX, mY, mZ, m0, m1, vZ, v0, ci, cj, m2 int32
	var m3, gh, gi, m4, m5, aB, ed, ee, aS, m6, ef, m7, m8, m9, na, nb int32
	var nc, nd, ne, nf, gj, ng, nh, ni, v1, v2, ck, cl, nj, nk, gk, gl int32
	var nl, nm, aT, cm, eg, eh, ei, nn, no, np, nq, nr, v3, v4, cn, co int32
	var ns, nt, gm, gn, nu, nv, aC, ej, ek, aU, gp, el, nw, nx, ny, nz int32
	var gq, nA, nB, nC, v5, v6, nD, gr, v7, nE, nF, v8, v9, wa, wb, wc int32
	var wd, we, wf, nG, nH, nI, wg, wh, cp, cq, nJ, nK, gs, gt, nL, nM int32
	var aV, cr, em, en, eo, nN, nO, nP, nQ, nR, nS, nT, nU, nV, wi, ac int32
	var nW, nX, nY, wj, gu, wk, cs, nZ, n0, wl, wm, wn, n1, ct, n2, n3 int32
	var Q, R, S, gv, ad, n4, n5, n6, wo, gw, wp, cu, n7, n8, wq, wr int32
	var ws, n9, cv, oa, ob, wt, oc, wu, od, wv, oe, of, og, oh, oi, oj int32
	var ww, wx, aj, wy, gx, wz, ok, wA, wB, wC, wD, aW, ol, wE, wF, gy int32
	var gz, om, on, oo, op, ep, bn, oq, or, wG, aX, os, cw, ot, ou, ov int32
	var ow, ox, oy, gA, oz, oA, oB, gB, gC, gD, gE, gF, gG, oC, oD, oE int32
	var gH, wH, oF, wI, oG, oH, oI, oJ, wJ, oK, wK, oL, wL, gI, wM, cx int32
	var oM, oN, wN, wO, wP, wQ, wR, oO, ak, wS, oP, wT, oQ, wU, wV, ae int32
	var wW, oR, oS, oT, wX, wY, bo, gJ, oU, oV, oW, wZ, w0, w1, w2, w3 int32
	var w4, w5, w6, oX, oY, w7, bp, w8, cy, cz, cA, cB, cC, oZ, o0, o1 int32
	var o2, o3, o4, bq, br, bs, bt, bu, bv, bw, o5, o6, o7, bx, w9, xa int32
	var gK, gL, o8, o9, pa, pb, cD, by, pc, pd, pe, V, pf, pg, ph, pi int32
	var pj, pk, pl, xb, pm, pn, po, xc, pp, pq, xd, xe, W, pr, ps, xf int32
	var pt, xg, xh, pu, gM, xi, pv, pw, xj, xk, xl, xm, xn, xo, xp, xq int32
	var px, py, xr, al, xs, pz, pA, pB, xt, pC, pD, am, an, ao, ap, aq int32
	var ar, as, J, K, L, N, O, I, pE, xu, xv, bz, gN, pF, pG, pH int32
	var xw, xx, xy, xz, xA, xB, xC, xD, pI, pJ, xE, bA, cE, pK, pL, pM int32
	var pN, pO, eq, er, es, et, eu, ev, ew, pP, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2 int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, p3, p4, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, p5, p6, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, p7, p8, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, dz, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, qP, dA, dB, qQ, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri int32
	var xF, xG, rj, rk, xH, xI, rl, rm, xJ, xK, rn, ro, xL, xM, rp, rq int64
	var xN, xO, rr, rs, xP, xQ, rt, ru, xR, xS, rv, rw, xT, xU, rx, ry int64
	var xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7 float64
	rz = m.G0
	c = rz - 32
	m.G0 = c
	rA = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[22])))
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if gP == 0 {
		goto cz
	}
	rC = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, l0, gO)
	a = m.M
	P = rC
cA:
	if P != 0 {
		goto cB
	}
	gS = 0
	gT = 882
cC:
	qd = gS
	qe = gT
	qf = 0
cD:
	qg = qd
	qh = qe
	qi = qf
	qj = 0
cE:
	qk = 0
	ql = qg
	qm = qh
	qn = qi
	qo = qj
	qp = qk
	qq = qk
cF:
	qr = ql
	qs = qm
	qt = qn
	qu = qo
	qv = qp
	qw = qq
	qx = 0
cG:
	qy = qr
	qz = qs
	qA = qt
	qB = qu
	qC = qv
	qD = qw
	qE = qx
	qF = 0
cH:
	qG = qy
	qH = qz
	qI = qA
	qJ = qB
	qK = qC
	qL = qD
	qM = qE
	qN = qF
	qO = 0
cI:
	bB = 0
	bC = qG
	bD = qH
	bE = qI
	bF = qJ
	bG = qK
	bH = qL
	bI = qM
	bJ = qN
	bK = qO
i:
	dz = 0
	r = bB
	s = bC
	t = bD
	u = bE
	v = bF
	w = bG
	x = bH
	y = bI
	z = bJ
	A = bK
	B = dz
	C = dz
	D = dz
	E = dz
	F = dz
a:
	qP = m.G1
	Fn3161(m, qP+49400, t, qP+811)
	a = m.M
	dA = r
	dB = s
	qQ = 0
	dC = u
	dD = v
	dE = w
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
cJ:
	if dB == 0 {
		goto y
	}
	qR = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < qR {
		goto y
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = qS
	if qS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
y:
	if dC == 0 {
		goto z
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < qT {
		goto z
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = qU
	if qU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
z:
	if dD == 0 {
		goto A
	}
	qV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < qV {
		goto A
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = qW
	if qW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
A:
	if dE == 0 {
		goto B
	}
	qX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < qX {
		goto B
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = qY
	if qY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
B:
	if dF == 0 {
		goto C
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qZ {
		goto C
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = q0
	if q0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
C:
	if dG == 0 {
		goto D
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < q1 {
		goto D
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = q2
	if q2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
D:
	if dH == 0 {
		goto E
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < q3 {
		goto E
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = q4
	if q4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
E:
	if dI == 0 {
		goto F
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < q5 {
		goto F
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = q6
	if q6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
F:
	if dA == 0 {
		goto G
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < q7 {
		goto G
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = q8
	if q8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
G:
	if dJ == 0 {
		goto H
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < q9 {
		goto H
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ra
	if ra != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
H:
	if dK == 0 {
		goto I
	}
	rb = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < rb {
		goto I
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = rc
	if rc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
I:
	if dL == 0 {
		goto J
	}
	rd = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < rd {
		goto J
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = re
	if re != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
J:
	if dM == 0 {
		goto K
	}
	rf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < rf {
		goto K
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = rg
	if rg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
K:
	if dN == 0 {
		goto L
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < rh {
		goto L
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ri
	if ri != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
L:
	m.G0 = c + 32
	return qQ
cz:
	rD = m.Env.PyObject_GetAttr(m, l0, gO)
	a = m.M
	P = rD
	goto cA
cK:
	rI = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[23])))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if gV == 0 {
		goto cL
	}
	rK = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, l0, gU)
	a = m.M
	T = rK
cM:
	if T != 0 {
		goto cN
	}
	qd = P
	qe = 884
	qf = n
	goto cD
cB:
	rE = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[24])))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if gR == 0 {
		goto cO
	}
	rG = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l0, gQ)
	a = m.M
	n = rG
cP:
	if n != 0 {
		goto cK
	}
	gS = P
	gT = 883
	goto cC
cO:
	rH = m.Env.PyObject_GetAttr(m, l0, gQ)
	a = m.M
	n = rH
	goto cP
cL:
	rL = m.Env.PyObject_GetAttr(m, l0, gU)
	a = m.M
	T = rL
	goto cM
cN:
	gW = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[25])))
	fi = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[26])))
	rN = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, rM, fi, rN)
	a = m.M
	if bL == 0 {
		goto cQ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gX {
		Y = bL
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = gX + 1
	Y = bL
at:
	rR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[27])))
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if g1 == 0 {
		goto cR
	}
	rT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	a7 = rT
cS:
	if a7 != 0 {
		goto cT
	}
	U = 0
	ex = U
	ey = P
	ez = 885
	eA = T
	eB = Y
	eC = U
	eD = U
	eE = U
	eF = U
	eG = U
	eH = U
	eI = U
	eJ = U
	eK = U
	eL = U
	eM = U
	eN = U
cU:
	p3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < p3 {
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eC
		cT = eD
		cU = eE
		cV = eF
		cW = eG
		cX = eH
		cY = eI
		cZ = eJ
		c0 = eK
		c1 = eL
		c2 = eM
		c3 = eN
		goto M
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = p4
	if p4 != 0 {
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eC
		cT = eD
		cU = eE
		cV = eF
		cW = eG
		cX = eH
		cY = eI
		cZ = eJ
		c0 = eK
		c1 = eL
		c2 = eM
		c3 = eN
		goto M
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	cO = ex
	cP = ey
	cQ = ez
	cR = eA
	cS = eC
	cT = eD
	cU = eE
	cV = eF
	cW = eG
	cX = eH
	cY = eI
	cZ = eJ
	c0 = eK
	c1 = eL
	c2 = eM
	c3 = eN
M:
	if c2 == 0 {
		dk = cO
		dl = cP
		dm = cQ
		dn = cR
		do = cS
		dp = cT
		dq = cU
		dr = cV
		ds = cW
		dt = cX
		du = cY
		dv = cZ
		dw = c0
		dx = c1
		dy = c3
		goto N
	}
	c4 = cO
	c5 = cP
	c6 = cQ
	c7 = cR
	c8 = cS
	c9 = cT
	da = cU
	db = cV
	dc = cW
	dd = cX
	de = cY
	df = cZ
	dg = c0
	dh = c1
	di = c2
	dj = c3
au:
	p5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < p5 {
		dk = c4
		dl = c5
		dm = c6
		dn = c7
		do = c8
		dp = c9
		dq = da
		dr = db
		ds = dc
		dt = dd
		du = de
		dv = df
		dw = dg
		dx = dh
		dy = dj
		goto N
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = p6
	if p6 != 0 {
		dk = c4
		dl = c5
		dm = c6
		dn = c7
		do = c8
		dp = c9
		dq = da
		dr = db
		ds = dc
		dt = dd
		du = de
		dv = df
		dw = dg
		dx = dh
		dy = dj
		goto N
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
	dp = c9
	dq = da
	dr = db
	ds = dc
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = dj
N:
	if dy == 0 {
		r = dk
		s = dl
		t = dm
		u = n
		v = dn
		w = do
		x = dp
		y = dq
		z = dr
		A = ds
		B = dt
		C = du
		D = dv
		E = dw
		F = dx
		goto a
	}
	eO = dk
	eP = dl
	eQ = dm
	eR = dn
	eS = do
	eT = dp
	eU = dq
	eV = dr
	eW = ds
	eX = dt
	eY = du
	eZ = dv
	e0 = dw
	e1 = dx
	e2 = dy
cV:
	p7 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < p7 {
		r = eO
		s = eP
		t = eQ
		u = n
		v = eR
		w = eS
		x = eT
		y = eU
		z = eV
		A = eW
		B = eX
		C = eY
		D = eZ
		E = e0
		F = e1
		goto a
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = p8
	if p8 != 0 {
		r = eO
		s = eP
		t = eQ
		u = n
		v = eR
		w = eS
		x = eT
		y = eU
		z = eV
		A = eW
		B = eX
		C = eY
		D = eZ
		E = e0
		F = e1
		goto a
	}
	e3 = eO
	e4 = eP
	e5 = eQ
	e6 = eR
	e7 = eS
	e8 = eT
	e9 = eU
	fa = eV
	fb = eW
	fc = eX
	fd = eY
	fe = eZ
	ff = e0
	fg = e1
	fh = e2
O:
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	r = e3
	s = e4
	t = e5
	u = n
	v = e6
	w = e7
	x = e8
	y = e9
	z = fa
	A = fb
	B = fc
	C = fd
	D = fe
	E = ff
	F = fg
	goto a
av:
	qg = P
	qh = 885
	qi = n
	qj = T
	goto cE
cQ:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto cW
	}
	rO = m.G17
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_GivenExceptionMatches(m, gY, rP)
	a = m.M
	if rQ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gZ = Fn3164(m, fi)
	a = m.M
	if gZ == 0 {
		goto av
	}
	Y = gZ
	goto at
cR:
	rU = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	a7 = rU
	goto cS
aw:
	bB = bc
	bC = P
	bD = 891
	bE = n
	bF = T
	bG = f
	bH = qc
	bI = ba
	bJ = bb
	bK = bd
	goto i
ax:
	bB = bc
	bC = P
	bD = 893
	bE = n
	bF = T
	bG = f
	bH = j
	bI = qb
	bJ = bb
	bK = bd
	goto i
ay:
	bB = bc
	bC = P
	bD = 895
	bE = n
	bF = T
	bG = f
	bH = j
	bI = d
	bJ = qa
	bK = bd
	goto i
az:
	bB = bc
	bC = P
	bD = 897
	bE = n
	bF = T
	bG = f
	bH = j
	bI = d
	bJ = k
	bK = p9
	goto i
aA:
	r = b
	s = g
	t = 912
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
cT:
	rV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	rW = m.G28
	if rV == rW {
		goto cX
	}
	a8 = 0
	bM = Y
	g6 = c + 20
	g7 = -2147483646
cY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rY
	g8 = 0
	f = Fn3151(m, bM, g6, g7, g8)
	a = m.M
	if a8 == g8 {
		goto P
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g9 {
		goto P
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ha
	if ha != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
P:
	hb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hb {
		goto aB
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hc
	if hc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aB:
	hd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hd {
		goto aC
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = he
	if he != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aC:
	if f != 0 {
		goto cZ
	}
	hf = 0
	ql = P
	qm = 885
	qn = n
	qo = T
	qp = hf
	qq = hf
	goto cF
cX:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < g2 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = g2 + 1
c0:
	g3 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < g3 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = g3 + 1
c1:
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g4 {
		goto aD
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g5
	if g5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	a8 = fk
	bM = fj
	g6 = c + 16
	g7 = 3
	goto cY
cZ:
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hg + 1
c2:
	hh = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hi = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, r0, c+16, int32(-2147483646), hi)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hj {
		goto aE
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hk
	if hk != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aE:
	if a9 == 0 {
		qr = P
		qs = 886
		qt = n
		qu = T
		qv = f
		qw = 0
		qx = hi
		goto cG
	}
	hl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hl {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hl + 1
c3:
	hm = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hn = 0
	ba = m.Env.PyObject_VectorcallMethod(m, r2, c+16, int32(-2147483646), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ho {
		goto aF
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hp
	if hp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	if ba == 0 {
		qy = P
		qz = 887
		qA = n
		qB = T
		qC = f
		qD = a9
		qE = 0
		qF = hn
		goto cH
	}
	hq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hq {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hq + 1
c4:
	hr = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hs = 0
	bb = m.Env.PyObject_VectorcallMethod(m, r4, c+16, int32(-2147483646), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ht {
		goto aG
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hu
	if hu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if bb == 0 {
		qG = P
		qH = 888
		qI = n
		qJ = T
		qK = f
		qL = a9
		qM = ba
		qN = 0
		qO = hs
		goto cI
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hv {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hv + 1
c5:
	hw = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bc = 0
	bd = m.Env.PyObject_VectorcallMethod(m, r6, c+16, int32(-2147483646), bc)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hx {
		goto aH
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	if bd == 0 {
		bB = bc
		bC = P
		bD = 889
		bE = n
		bF = T
		bG = f
		bH = a9
		bI = ba
		bJ = bb
		bK = 0
		goto i
	}
	r7 = m.G5
	if a9 != r7 {
		j = a9
		goto c6
	}
	hz = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[25])))
	fl = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[34])))
	r9 = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, r8, fl, r9)
	a = m.M
	if bN == 0 {
		goto c7
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hA {
		fm = bN
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hA + 1
	fm = bN
aI:
	sf = m.G5
	hD = *(*int32)(unsafe.Add(a, uint32(sf)))
	if 1073741823 < hD {
		goto aJ
	}
	sg = m.G5
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = hE
	if hE != 0 {
		goto aJ
	}
	sh = m.G5
	m.Env.X_Py_Dealloc(m, sh)
	a = m.M
aJ:
	j = fm
c6:
	si = m.G5
	if ba != si {
		d = ba
		goto c8
	}
	hF = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[25])))
	fn = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[35])))
	sk = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, sj, fn, sk)
	a = m.M
	if bO == 0 {
		goto c9
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hG {
		fo = bO
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hG + 1
	fo = bO
aK:
	sq = m.G5
	hJ = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < hJ {
		goto aL
	}
	sr = m.G5
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(sr))) = hK
	if hK != 0 {
		goto aL
	}
	ss = m.G5
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
aL:
	d = fo
c8:
	st = m.G5
	if bb != st {
		k = bb
		goto da
	}
	hL = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[25])))
	fp = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[35])))
	sv = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, su, fp, sv)
	a = m.M
	if bP == 0 {
		goto db
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hM {
		fq = bP
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hM + 1
	fq = bP
aM:
	sB = m.G5
	hP = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < hP {
		goto aN
	}
	sC = m.G5
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = hQ
	if hQ != 0 {
		goto aN
	}
	sD = m.G5
	m.Env.X_Py_Dealloc(m, sD)
	a = m.M
aN:
	k = fq
da:
	sE = m.G5
	if bd != sE {
		l = bd
		goto dc
	}
	hR = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[25])))
	fr = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[34])))
	sG = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, sF, fr, sG)
	a = m.M
	if bQ == 0 {
		goto dd
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hS {
		fs = bQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hS + 1
	fs = bQ
aO:
	sM = m.G5
	hV = *(*int32)(unsafe.Add(a, uint32(sM)))
	if 1073741823 < hV {
		goto aP
	}
	sN = m.G5
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = hW
	if hW != 0 {
		goto aP
	}
	sO = m.G5
	m.Env.X_Py_Dealloc(m, sO)
	a = m.M
aP:
	l = fs
dc:
	sP = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[36])))
	hX = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < hX {
		dO = ft
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = hX + 1
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[36])))
	dO = sR
de:
	sS = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[37])))
	hY = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < hY {
		fv = fu
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = hY + 1
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[37])))
	fv = sU
df:
	hZ = 0
	h0 = Fn3367(m, dO, l2)
	a = m.M
	if hZ <= h0 {
		goto dg
	}
	fw = 0
	r = dO
	s = P
	t = 901
	u = n
	v = T
	w = f
	x = j
	y = d
	z = k
	A = l
	B = fv
	C = hZ
	D = fw
	E = fw
	F = fw
	goto a
c7:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dh
	}
	sa = m.G17
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.G5
	sd = m.Env.PyErr_GivenExceptionMatches(m, hB, sb)
	a = m.M
	if sd == 0 {
		qc = sc
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	se = m.G5
	hC = Fn3164(m, fl)
	a = m.M
	if hC == 0 {
		qc = se
		goto aw
	}
	fm = hC
	goto aI
c9:
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH == 0 {
		goto di
	}
	sl = m.G17
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.G5
	so = m.Env.PyErr_GivenExceptionMatches(m, hH, sm)
	a = m.M
	if so == 0 {
		qb = sn
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	sp = m.G5
	hI = Fn3164(m, fn)
	a = m.M
	if hI == 0 {
		qb = sp
		goto ax
	}
	fo = hI
	goto aK
db:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto dj
	}
	sw = m.G17
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.G5
	sz = m.Env.PyErr_GivenExceptionMatches(m, hN, sx)
	a = m.M
	if sz == 0 {
		qa = sy
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	sA = m.G5
	hO = Fn3164(m, fp)
	a = m.M
	if hO == 0 {
		qa = sA
		goto ay
	}
	fq = hO
	goto aM
dd:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto dk
	}
	sH = m.G17
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.G5
	sK = m.Env.PyErr_GivenExceptionMatches(m, hT, sI)
	a = m.M
	if sK == 0 {
		p9 = sJ
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	sL = m.G5
	hU = Fn3164(m, fr)
	a = m.M
	if hU == 0 {
		p9 = sL
		goto az
	}
	fs = hU
	goto aO
dg:
	be = c + 20
	aD = c + 16 | 4
	sV = m.G5
	sW = m.G24
	sX = m.G23
	dP = base.B2i32(n == sX)
	fx = dP | (base.B2i32(n == sW) | base.B2i32(n == sV))
	fy = 0
	b = dO
	g = P
	e = T
	p = fv
	af = fy
	h = fy
	i = fy
	h1 = h0
dl:
	if h1 == 0 {
		goto dm
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(h2)+56))
	if h4 == 0 {
		goto aQ
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	if h5 == 0 {
		goto aQ
	}
	sY = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	q = sY
aR:
	fz = 0
	if q != 0 {
		goto dn
	}
	r = b
	s = g
	t = 902
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = fz
	goto a
f:
	if a0 == 0 {
		cO = b
		cP = g
		cQ = aY
		cR = aZ
		cS = f
		cT = j
		cU = d
		cV = k
		cW = l
		cX = a1
		cY = q
		cZ = a2
		c0 = a3
		c1 = a4
		c2 = a5
		c3 = a6
		goto M
	}
	ex = b
	ey = g
	ez = aY
	eA = aZ
	eB = a0
	eC = f
	eD = j
	eE = d
	eF = k
	eG = l
	eH = a1
	eI = q
	eJ = a2
	eK = a3
	eL = a4
	eM = a5
	eN = a6
	goto cU
aS:
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
	aY = pU
	aZ = pV
	a0 = pW
	a1 = pX
	a2 = pY
	a3 = pZ
	a4 = p0
	a5 = p1
	a6 = p2
	goto f
Q:
	pQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if pQ <= 1073741823 {
		goto do
	}
	aY = cG
	aZ = cH
	a0 = cI
	a1 = cJ
	a2 = cK
	a3 = cL
	a4 = 0
	a5 = cM
	a6 = cN
	goto f
q:
	pP = 0
	cF = eq
	cG = er
	cH = es
	cI = et
	cJ = eu
	cK = ev
	cL = ew
	cM = pP
	cN = pP
	goto Q
aT:
	r = b
	s = g
	t = 917
	u = n
	v = pO
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
dp:
	r = cE
	s = J
	t = 901
	u = n
	v = K
	w = f
	x = j
	y = d
	z = k
	A = l
	B = L
	C = q
	D = N
	E = O
	F = pM
	goto a
R:
	im = Fn3343(m, g, aE)
	a = m.M
	if 0 <= im {
		goto dq
	}
	eq = aE
	er = 905
	es = e
	et = 0
	eu = p
	ev = h
	ew = i
	goto q
dm:
	s7 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[22])))
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	id = *(*int32)(unsafe.Add(a, uint32(s8)+76))
	if id == 0 {
		goto dr
	}
	s9 = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, l0, ic, g)
	a = m.M
	ie = s9
ds:
	ig = 0
	if ig <= ie {
		goto dt
	}
	r = b
	s = g
	t = 1024
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = ig
	goto a
aQ:
	if h3 == 0 {
		goto du
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	if sZ != 0 {
		s0 = Fn3169(m, l1, b)
		a = m.M
		q = s0
		goto aR
	}
du:
	s1 = Fn3170(m, l1, b)
	a = m.M
	q = s1
	goto aR
dn:
	if af == 0 {
		goto S
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h6 {
		goto S
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h7
	if h7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	h8 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[25])))
	fA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[38])))
	s3 = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, s2, fA, s3)
	a = m.M
	if bR == 0 {
		goto dv
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h9 {
		aE = bR
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = h9 + 1
	aE = bR
	goto R
dv:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto aU
	}
	s4 = m.G17
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	s6 = m.Env.PyErr_GivenExceptionMatches(m, ia, s5)
	a = m.M
	if s6 != 0 {
		goto dw
	}
	r = b
	s = g
	t = 905
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fz
	goto a
aU:
	ib = Fn3164(m, fA)
	a = m.M
	if ib != 0 {
		aE = ib
		goto R
	}
	r = b
	s = g
	t = 905
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fz
	goto a
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
dr:
	ta = m.Env.PyObject_SetAttr(m, l0, ic, g)
	a = m.M
	ie = ta
	goto ds
dt:
	tb = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[23])))
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(tc)+76))
	if ii == 0 {
		goto dx
	}
	td = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, l0, ih, e)
	a = m.M
	ij = td
dy:
	ik = 0
	if ik <= ij {
		goto dz
	}
	r = b
	s = g
	t = 1025
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = ik
	goto a
dx:
	te = m.Env.PyObject_SetAttr(m, l0, ih, e)
	a = m.M
	ij = te
	goto dy
dz:
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < il {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = il + 1
dA:
	dA = b
	dB = g
	qQ = l2
	dC = n
	dD = e
	dE = f
	dF = j
	dG = d
	dH = k
	dI = l
	dJ = p
	dK = af
	dL = h
	dM = i
	dN = 0
	goto cJ
dq:
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto aV
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = io
	if io != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	tf = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[25])))
	if im == 0 {
		goto dB
	}
	tg = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[39])))
	th = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, ip, fB, th)
	a = m.M
	if bS == 0 {
		goto dC
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iq {
		aF = bS
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iq + 1
	aF = bS
aW:
	it = 0
	iu = Fn3343(m, q, aF)
	a = m.M
	if it <= iu {
		goto dD
	}
	eq = aF
	er = 912
	es = e
	et = it
	eu = p
	ev = h
	ew = i
	goto q
b:
	pE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	xu = m.G25
	xv = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[40])))
	if pE != xu {
		goto dE
	}
	gN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if gN&1 == 0 {
		goto dF
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pF {
		cE = bz
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = pF + 1
	cE = bz
aX:
	pK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pK {
		goto aY
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pL
	if pL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aY:
	pM = 0
	pN = Fn3367(m, cE, l2)
	a = m.M
	if pM <= pN {
		b = cE
		g = J
		e = K
		p = L
		af = q
		h = N
		i = O
		h1 = pN
		goto dl
	}
	goto dp
d:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	J = an
	K = ao
	L = ap
	N = aq
	O = ar
	I = as
	goto b
T:
	w9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	xa = m.G28
	if w9 == xa {
		goto dG
	}
	cD = ae
	by = 0
	pc = aD
	pd = -2147483645
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by
	pe = 0
	V = Fn3151(m, cD, pc, pd, pe)
	a = m.M
	if by == pe {
		goto U
	}
	pf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pf {
		goto U
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pg
	if pg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
U:
	ph = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ph {
		goto aZ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pi
	if pi != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aZ:
	pj = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pj {
		goto a0
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pk
	if pk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a0:
	pl = 0
	xb = m.G23
	if V != 0 {
		goto dI
	}
	r = b
	s = g
	t = 917
	u = n
	v = xb
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = pl
	goto a
r:
	o5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if o5 <= 1073741823 {
		goto dJ
	}
	aY = br
	aZ = bs
	a0 = bt
	a1 = bu
	a2 = h
	a3 = i
	a4 = bv
	a5 = bw
	a6 = 0
	goto f
a1:
	bq = oZ
	br = o0
	bs = o1
	bt = o2
	bu = o3
	bv = o4
	bw = 0
	goto r
j:
	oZ = cy
	o0 = cz
	o1 = cA
	o2 = 0
	o3 = cB
	o4 = cC
	goto a1
a2:
	wH = m.G23
	oF = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < oF {
		goto dK
	}
	wI = m.G23
	*(*int32)(unsafe.Add(a, uint32(wI))) = oF + 1
dK:
	oG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oG {
		goto a3
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oH
	if oH != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	if fx != 0 {
		oK = dP
		goto a4
	}
	oI = 0
	oJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	wJ = m.G23
	if oI <= oJ {
		oK = oJ
		goto a4
	}
	r = b
	s = g
	t = 916
	u = n
	v = wJ
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = oI
	goto a
dL:
	gG = 0
	Fn3198(m, cw, gG, gG)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if oC <= 1073741823 {
		goto dM
	}
	r = b
	s = g
	t = 914
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = gG
	goto a
a5:
	if gB != 0 {
		bq = gB
		br = gC
		bs = e
		bt = gD
		bu = p
		bv = gE
		bw = gF
		goto r
	}
	aY = gC
	aZ = e
	a0 = gD
	a1 = p
	a2 = h
	a3 = i
	a4 = gE
	a5 = gF
	a6 = 0
	goto f
a6:
	if og == 0 {
		goto a2
	}
	if fx != 0 {
		oj = dP
		goto a7
	}
	oh = 0
	oi = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if oh <= oi {
		oj = oi
		goto a7
	}
	r = b
	s = g
	t = 913
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = oh
	goto a
g:
	if ad != 0 {
		goto dN
	}
	r = b
	s = g
	t = 925
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
a8:
	r = b
	s = g
	t = 929
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
e:
	vr = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[37])))
	if H == l9 {
		goto a9
	}
	ma = *(*int32)(unsafe.Add(a, uint32(H)+4))
	vs = m.G25
	if ma != vs {
		goto dO
	}
	vt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if vt&-6 != 10 {
		goto dP
	}
	vu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f7 = base.B2i32(vu != 1)
ba:
	if f7 == 0 {
		goto a9
	}
dP:
	f8 = 0
	mc = Fn3369(m, b, H)
	a = m.M
	if f8 <= mc {
		goto dQ
	}
	Q = b
	R = 944
	S = f8
c:
	r = Q
	s = g
	t = R
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = H
	F = S
	goto a
bb:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	H = l8
	goto e
bc:
	lZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lZ {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lZ + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	l3 = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = vp
	vq = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	cc = m.Env.PyObject_VectorcallMethod(m, vq, c+16, int32(-2147483644), int32(0))
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l4 {
		goto bd
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l5
	if l5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bd:
	if cc != 0 {
		goto dS
	}
	r = b
	s = g
	t = 940
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = dT
	goto a
be:
	lT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lT {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lT + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	lU = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	cb = m.Env.PyObject_VectorcallMethod(m, vo, c+16, int32(-2147483644), int32(0))
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lV {
		goto bf
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = lW
	if lW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bf:
	if cb != 0 {
		goto dU
	}
	r = b
	s = g
	t = 938
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = dT
	goto a
V:
	if f6 == 0 {
		goto bc
	}
	goto be
bg:
	r = b
	s = g
	t = 990
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
W:
	fW = 0
	fX = 1003
	kT = Fn3367(m, aN, l2)
	a = m.M
	if kT < fW {
		cy = aN
		cz = fX
		cA = e
		cB = o
		cC = fW
		goto j
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kU {
		goto bh
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kV
	if kV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bh:
	if kT == 0 {
		goto bi
	}
	kW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	uF = m.G25
	uG = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[40])))
	if kW != uF {
		goto dV
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fY&1 == 0 {
		goto dW
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kX {
		ah = bi
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = kX + 1
	ah = bi
bj:
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+52))
	k4 = *(*int32)(unsafe.Add(a, uint32(k2)+56))
	if k4 == 0 {
		goto bk
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	if k5 == 0 {
		goto bk
	}
	uQ = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, l1, ah)
	a = m.M
	ai = uQ
bl:
	if ai == 0 {
		cy = ah
		cz = fX
		cA = e
		cB = o
		cC = fW
		goto j
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k6 {
		goto bm
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k7
	if k7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	k8 = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[25])))
	fZ = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[39])))
	uV = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, uU, fZ, uV)
	a = m.M
	if b4 == 0 {
		goto dX
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k9 {
		aO = b4
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = k9 + 1
	aO = b4
bn:
	lc = 0
	ld = Fn3369(m, ai, aO)
	a = m.M
	if lc <= ld {
		goto dY
	}
	bq = aO
	br = fX
	bs = e
	bt = 0
	bu = o
	bv = lc
	bw = ai
	goto r
k:
	if bh != 0 {
		aN = bh
		goto W
	}
	r = b
	s = g
	t = 1003
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kt
	goto a
dZ:
	kR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ky != 0 {
		goto d0
	}
	kS = kR
d1:
	uE = m.Env.PyLong_FromLong(m, kS+1)
	a = m.M
	bh = uE
	goto k
bo:
	kA = 0
	kB = Fn3369(m, b, l2)
	a = m.M
	if kA <= kB {
		goto d2
	}
	r = b
	s = g
	t = 1013
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kA
	goto a
bp:
	j6 = 0
	j7 = Fn3369(m, b, o)
	a = m.M
	if j6 <= j7 {
		goto d3
	}
	r = b
	s = g
	t = 998
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = j6
	goto a
X:
	if fN == 0 {
		goto bo
	}
	goto bp
d4:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if iM != 0 {
		goto d5
	}
	j5 = j4
d6:
	un = m.Env.PyLong_FromLong(m, j5+-1)
	a = m.M
	ad = un
	goto g
dB:
	tC = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[43])))
	tD = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, ip, fH, tD)
	a = m.M
	if bV == 0 {
		goto d7
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iO {
		aH = bV
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iO + 1
	aH = bV
bq:
	iR = 0
	iS = Fn3343(m, g, aH)
	a = m.M
	if iR <= iS {
		goto d8
	}
	cy = aH
	cz = 929
	cA = e
	cB = p
	cC = iR
	goto j
dC:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto d9
	}
	ti = m.G17
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, ir, tj)
	a = m.M
	if tk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	is = Fn3164(m, fB)
	a = m.M
	if is == 0 {
		goto aA
	}
	aF = is
	goto aW
dD:
	iv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iv {
		goto br
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iw
	if iw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
br:
	if iu == 0 {
		goto ea
	}
	tl = m.G23
	if e == tl {
		goto bs
	}
	tm = m.G24
	if e == tm {
		goto bs
	}
	tn = m.G5
	if e != tn {
		goto eb
	}
bs:
	to = m.G23
	og = base.B2i32(e == to)
	goto a6
ea:
	iz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iz {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iz + 1
ec:
	tp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tq = m.G28
	if tp == tq {
		goto ed
	}
	at = 0
	dQ = be
	dR = -2147483648
	aG = j
Y:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	dS = Fn3151(m, aG, dQ, dR, fE)
	a = m.M
	if at == fE {
		goto Z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iE {
		goto Z
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iF
	if iF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	iG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iG {
		goto bt
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iH
	if iH != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bt:
	fF = 0
	if dS != 0 {
		goto ee
	}
	r = b
	s = g
	t = 924
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
eb:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ix <= iy {
		og = iy
		goto a6
	}
	r = b
	s = g
	t = 913
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = ix
	goto a
ed:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iA {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA + 1
ef:
	iB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iB {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = iB + 1
eg:
	fC = 1
	fD = c + 16
	iC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iC {
		at = bU
		dQ = fD
		dR = fC
		aG = bT
		goto Y
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iD
	if iD != 0 {
		at = bU
		dQ = fD
		dR = fC
		aG = bT
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	at = bU
	dQ = fD
	dR = fC
	aG = bT
	goto Y
ee:
	iI = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iI {
		goto bu
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = iJ
	if iJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bu:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tr = m.G25
	ts = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[40])))
	if iK != tr {
		goto eh
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fG&1 == 0 {
		goto ei
	}
	tt = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ad = tt
	goto g
eh:
	tz = m.G22
	if iK != tz {
		goto ej
	}
	xV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	tA = m.Env.PyFloat_FromDouble(m, base.F64_add(xV, float64(-1)))
	a = m.M
	ad = tA
	goto g
ei:
	iM = fG & 2
	iN = int32(uint32(fG) >> 3)
	if iN == 1 {
		goto d4
	}
	if iN != 2 {
		goto ek
	}
	xF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	xG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	rj = xF<<30 | xG
	if iM != 0 {
		goto el
	}
	rk = rj
em:
	tu = m.Env.PyLong_FromLongLong(m, rk+-1)
	a = m.M
	ad = tu
	goto g
ek:
	tv = m.G25
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+48))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+4))
	ty = m.T0[tx].(func(*base.Module, int32, int32) int32)(m, b, iL)
	a = m.M
	ad = ty
	goto g
el:
	rk = 0 - rj
	goto em
ej:
	tB = m.Env.PyNumber_InPlaceSubtract(m, b, iL)
	a = m.M
	ad = tB
	goto g
d7:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP == 0 {
		goto en
	}
	tE = m.G17
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_GivenExceptionMatches(m, iP, tF)
	a = m.M
	if tG == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	iQ = Fn3164(m, fH)
	a = m.M
	if iQ == 0 {
		goto a8
	}
	aH = iQ
	goto bq
d8:
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto bv
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bv:
	if iS == 0 {
		goto eo
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iV {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iV + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	iW = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tH
	tI = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	G = m.Env.PyObject_VectorcallMethod(m, tI, c+16, int32(-2147483644), int32(0))
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iX {
		goto bw
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iY
	if iY != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bw:
	dT = 0
	if G != 0 {
		goto eq
	}
	r = b
	s = g
	t = 932
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = dT
	goto a
eo:
	i4 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[25])))
	fI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[45])))
	tQ = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, tP, fI, tQ)
	a = m.M
	if bW == 0 {
		goto er
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i5 {
		aI = bW
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = i5 + 1
	aI = bW
bx:
	i8 = 0
	i9 = Fn3343(m, g, aI)
	a = m.M
	if i8 <= i9 {
		goto es
	}
	cy = aI
	cz = 990
	cA = e
	cB = p
	cC = i8
	goto j
eq:
	iZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iZ {
		goto by
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i0
	if i0 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
by:
	tJ = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[37])))
	if G == i1 {
		goto bc
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tK = m.G25
	if i2 != tK {
		goto et
	}
	tL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if tL&-6 != 10 {
		goto be
	}
	tM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f6 = base.B2i32(tM != 1)
	goto V
et:
	tN = m.G22
	if i2 == tN {
		xW = *(*float64)(unsafe.Add(a, uint32(G)+8))
		f6 = base.F64_ne(xW, float64(-1))
		goto V
	}
	tO = m.Env.PyObject_RichCompare(m, G, i1, int32(3))
	a = m.M
	i3 = Fn3284(m, tO)
	a = m.M
	if 0 <= i3 {
		f6 = i3
		goto V
	}
	r = b
	s = g
	t = 937
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = 0
	goto a
er:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eu
	}
	tR = m.G17
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = m.Env.PyErr_GivenExceptionMatches(m, i6, tS)
	a = m.M
	if tT == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eu:
	i7 = Fn3164(m, fI)
	a = m.M
	if i7 == 0 {
		goto bg
	}
	aI = i7
	goto bx
es:
	ja = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ja {
		goto bz
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jb
	if jb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bz:
	if i9 == 0 {
		goto ev
	}
	fJ = 0
	jc = Fn3367(m, p, b)
	a = m.M
	if fJ <= jc {
		goto ew
	}
	r = b
	s = g
	t = 992
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fJ
	goto a
ev:
	t2 = m.G1
	t3 = Fn3368(m, g)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[46])))
	ag = Fn3308(m, t3, t4)
	a = m.M
	if ag != 0 {
		goto ex
	}
	r = b
	s = g
	t = 1018
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
ew:
	if jc == 0 {
		o = p
		goto bA
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jd {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jd + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	je = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	jf = m.Env.PyObject_VectorcallMethod(m, tV, c+16, int32(-2147483644), int32(0))
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jg {
		goto bB
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jh
	if jh != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bB:
	if jf != 0 {
		goto ez
	}
	r = b
	s = g
	t = 993
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fJ
	goto a
bA:
	tW = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[37])))
	if o == jk {
		goto bo
	}
	jl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tX = m.G25
	if jl != tX {
		goto eA
	}
	tY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if tY&-6 != 10 {
		goto bp
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fN = base.B2i32(tZ != 1)
	goto X
ez:
	ji = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ji {
		goto bC
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jj
	if jj != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bC:
	o = jf
	goto bA
eA:
	t0 = m.G22
	if jl == t0 {
		xX = *(*float64)(unsafe.Add(a, uint32(o)+8))
		fN = base.F64_ne(xX, float64(-1))
		goto X
	}
	jm = 0
	t1 = m.Env.PyObject_RichCompare(m, o, jk, int32(3))
	a = m.M
	jn = Fn3284(m, t1)
	a = m.M
	if jm <= jn {
		fN = jn
		goto X
	}
	r = b
	s = g
	t = 997
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = jm
	goto a
ex:
	t5 = m.G1
	jo = 1018
	jp = 0
	t6 = Fn3368(m, b)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[46])))
	au = Fn3308(m, t6, t7)
	a = m.M
	if au == 0 {
		oZ = ag
		o0 = jo
		o1 = e
		o2 = jp
		o3 = p
		o4 = 0
		goto a1
	}
	jq = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t9
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	jr = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	ua = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ub = *(*int32)(unsafe.Add(a, uint32(au)+8))
	js = *(*int32)(unsafe.Add(a, uint32(au)+16))
	jt = 25
	ju = 31
	jv = 2
	jw = 7
	Z = Fn3309(m, c+16, 4, ua+ub+29, js<<(uint(jt)%32)>>(uint(ju)%32)+int32(uint32(js)>>(uint(jv)%32))&jw|(jr<<(uint(jt)%32)>>(uint(ju)%32)+int32(uint32(jr)>>(uint(jv)%32))&jw))
	a = m.M
	if Z == 0 {
		bq = ag
		br = jo
		bs = e
		bt = jp
		bu = p
		bv = 0
		bw = au
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jx {
		goto bD
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jy
	if jy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bD:
	jz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jz {
		goto bE
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jA
	if jA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bE:
	uc = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[49])))
	ud = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(ud)+72))
	if jC == 0 {
		goto eB
	}
	ue = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	X = ue
eC:
	jD = 1019
	if X == 0 {
		r = b
		s = g
		t = jD
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jE {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jE + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	dU = m.Env.PyObject_VectorcallMethod(m, uh, c+4, int32(-2147483646), int32(0))
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jF {
		goto aa
	}
	fK = jF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fK
	if fK != 0 {
		jH = fK
		goto eE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jG {
		goto aa
	}
	jH = jG
eE:
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jI
	if jI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	if dU == 0 {
		r = b
		s = g
		t = jD
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < jJ {
		goto bF
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = jK
	if jK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bF:
	jL = 1020
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[51])))
	av = Fn3143(m, uj)
	a = m.M
	if av == 0 {
		r = b
		s = g
		t = jL
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	uk = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ul = m.G28
	if uk == ul {
		goto eF
	}
	dV = 0
	bf = av
	jQ = -2147483647
	jR = c + 8
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dV
	um = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[52])))
	if aJ == 0 {
		jY = dV
		jZ = bf
		goto eH
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jS {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS + 1
eI:
	bX = m.Env.PyObject_Vectorcall(m, bf, jR, jQ, aJ)
	a = m.M
	Fn3129(m, dV)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jT {
		goto bG
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jU
	if jU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bG:
	jV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jV {
		goto bH
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jW
	if jW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bH:
	if bX != 0 {
		goto eJ
	}
	jX = 0
	jY = jX
	jZ = jX
eH:
	gB = jY
	gC = 1020
	gD = 0
	gE = Z
	gF = jZ
	goto a5
eB:
	uf = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	X = uf
	goto eC
eF:
	fL = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(av)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < jM {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = jM + 1
eK:
	jN = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < jN {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = jN + 1
eL:
	jO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jO {
		goto bI
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jP
	if jP != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bI:
	dV = fM
	bf = fL
	jQ = 2
	jR = c + 4
	goto eG
eJ:
	j0 = 0
	Fn3198(m, bX, j0, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < j1 {
		r = b
		s = g
		t = jL
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = j2
	j3 = 1020
	if j2 == 0 {
		e3 = b
		e4 = g
		e5 = j3
		e6 = e
		e7 = f
		e8 = j
		e9 = d
		fa = k
		fb = l
		fc = p
		fd = q
		fe = h
		ff = i
		fg = Z
		fh = bX
		goto O
	}
	r = b
	s = g
	t = j3
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = Z
	goto a
d5:
	j5 = 0 - j4
	goto d6
d3:
	if j7 == 0 {
		goto s
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j8 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j8 + 1
eM:
	uo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	up = m.G28
	if uo == up {
		goto eN
	}
	aw = 0
	dW = aD
	dX = -2147483645
	aK = k
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	kd = 0
	dY = Fn3151(m, aK, dW, dX, kd)
	a = m.M
	if aw == kd {
		goto ac
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ke {
		goto ac
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kf
	if kf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	kg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kg {
		goto bJ
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kh
	if kh != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bJ:
	if dY != 0 {
		goto eO
	}
	r = b
	s = g
	t = 999
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
s:
	kk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kk {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kk + 1
eP:
	uq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ur = m.G28
	if uq == ur {
		goto eQ
	}
	ax = 0
	dZ = be
	d0 = -2147483648
	aL = l
ad:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	d1 = Fn3151(m, aL, dZ, d0, fS)
	a = m.M
	if ax == fS {
		goto ae
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kp {
		goto ae
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kq
	if kq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	kr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kr {
		goto bK
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ks
	if ks != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bK:
	kt = 0
	if d1 != 0 {
		goto eR
	}
	r = b
	s = g
	t = 1000
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kt
	goto a
eN:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j9 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j9 + 1
eS:
	ka = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ka {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ka + 1
eT:
	fO = 4
	fP = c + 16
	kb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kb {
		aw = bZ
		dW = fP
		dX = fO
		aK = bY
		goto ab
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kc
	if kc != 0 {
		aw = bZ
		dW = fP
		dX = fO
		aK = bY
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aw = bZ
	dW = fP
	dX = fO
	aK = bY
	goto ab
eO:
	ki = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ki {
		goto s
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = kj
	if kj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	goto s
eQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kl {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = kl + 1
eU:
	km = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < km {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = km + 1
eV:
	fQ = 1
	fR = c + 16
	kn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kn {
		ax = b1
		dZ = fR
		d0 = fQ
		aL = b0
		goto ad
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ko
	if ko != 0 {
		ax = b1
		dZ = fR
		d0 = fQ
		aL = b0
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = b1
	dZ = fR
	d0 = fQ
	aL = b0
	goto ad
eR:
	ku = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ku {
		goto bL
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = kv
	if kv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bL:
	kw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	us = m.G25
	ut = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[40])))
	if kw != us {
		goto eW
	}
	fT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fT&1 == 0 {
		goto eX
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kx {
		aN = bg
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = kx + 1
	aN = bg
	goto W
eW:
	uz = m.G22
	if kw != uz {
		goto eY
	}
	xY = *(*float64)(unsafe.Add(a, uint32(o)+8))
	uA = m.Env.PyFloat_FromDouble(m, base.F64_add(xY, float64(1)))
	a = m.M
	bh = uA
	goto k
eX:
	ky = fT & 2
	kz = int32(uint32(fT) >> 3)
	if kz == 1 {
		goto dZ
	}
	if kz != 2 {
		goto eZ
	}
	xH = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xI = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rl = xH<<30 | xI
	if ky != 0 {
		goto e0
	}
	rm = rl
e1:
	uu = m.Env.PyLong_FromLongLong(m, rm+1)
	a = m.M
	bh = uu
	goto k
eZ:
	uv = m.G25
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+48))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, o, bg)
	a = m.M
	bh = uy
	goto k
e0:
	rm = 0 - rl
	goto e1
eY:
	uB = m.Env.PyNumber_Add(m, o, bg)
	a = m.M
	bh = uB
	goto k
d2:
	if kB == 0 {
		goto t
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kC {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kC + 1
e2:
	uC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	uD = m.G28
	if uC == uD {
		goto e3
	}
	ay = 0
	d2 = aD
	d3 = -2147483645
	aM = k
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	kH = 0
	d4 = Fn3151(m, aM, d2, d3, kH)
	a = m.M
	if ay == kH {
		goto ag
	}
	kI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kI {
		goto ag
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kJ
	if kJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ag:
	kK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kK {
		goto bM
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kL
	if kL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bM:
	if d4 != 0 {
		goto e4
	}
	r = b
	s = g
	t = 1014
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
t:
	kO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kO {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kO + 1
e5:
	kP = *(*int32)(unsafe.Add(a, uint32(b)))
	if kP <= 1073741823 {
		goto e6
	}
	J = g
	K = e
	L = o
	N = h
	O = i
	I = l2
	goto b
e3:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kD {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = kD + 1
e7:
	kE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kE {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = kE + 1
e8:
	fU = 4
	fV = c + 16
	kF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kF {
		ay = b3
		d2 = fV
		d3 = fU
		aM = b2
		goto af
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kG
	if kG != 0 {
		ay = b3
		d2 = fV
		d3 = fU
		aM = b2
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ay = b3
	d2 = fV
	d3 = fU
	aM = b2
	goto af
e4:
	kM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kM {
		goto t
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = kN
	if kN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	goto t
e6:
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kQ
	if kQ == 0 {
		am = b
		an = g
		ao = e
		ap = o
		aq = h
		ar = i
		as = l2
		goto d
	}
	J = g
	K = e
	L = o
	N = h
	O = i
	I = l2
	goto b
d0:
	kS = 0 - kR
	goto d1
bN:
	lS = 0
	c4 = b
	c5 = g
	c6 = 1003
	c7 = e
	c8 = f
	c9 = j
	da = d
	db = k
	dc = l
	dd = o
	de = q
	df = h
	dg = i
	dh = lS
	di = ai
	dj = lS
	goto au
bO:
	r = o
	s = g
	t = 1006
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lr
	goto a
bi:
	lD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	u6 = m.G25
	u7 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[40])))
	if lD != u6 {
		goto e9
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f4&1 == 0 {
		goto fa
	}
	u8 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aa = u8
l:
	lJ = 0
	if aa != 0 {
		goto fb
	}
	r = b
	s = g
	t = 1008
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lJ
	goto a
m:
	if bj != 0 {
		ah = bj
		goto bj
	}
	r = b
	s = g
	t = 1003
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
fc:
	k0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kY != 0 {
		goto fd
	}
	k1 = k0
fe:
	uP = m.Env.PyLong_FromLong(m, k1+1)
	a = m.M
	bj = uP
	goto m
dV:
	uM = m.G22
	if kW != uM {
		goto ff
	}
	xZ = *(*float64)(unsafe.Add(a, uint32(o)+8))
	uN = m.Env.PyFloat_FromDouble(m, base.F64_add(xZ, float64(1)))
	a = m.M
	bj = uN
	goto m
dW:
	kY = fY & 2
	kZ = int32(uint32(fY) >> 3)
	if kZ == 1 {
		goto fc
	}
	if kZ != 2 {
		goto fg
	}
	xJ = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xK = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rn = xJ<<30 | xK
	if kY != 0 {
		goto fh
	}
	ro = rn
fi:
	uH = m.Env.PyLong_FromLongLong(m, ro+1)
	a = m.M
	bj = uH
	goto m
fg:
	uI = m.G25
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+48))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.T0[uK].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	bj = uL
	goto m
fh:
	ro = 0 - rn
	goto fi
ff:
	uO = m.Env.PyNumber_Add(m, o, bi)
	a = m.M
	bj = uO
	goto m
fd:
	k1 = 0 - k0
	goto fe
bk:
	if k3 == 0 {
		goto fj
	}
	uR = *(*int32)(unsafe.Add(a, uint32(k3)+12))
	if uR != 0 {
		uS = Fn3169(m, l1, ah)
		a = m.M
		ai = uS
		goto bl
	}
fj:
	uT = Fn3170(m, l1, ah)
	a = m.M
	ai = uT
	goto bl
dX:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la == 0 {
		goto fk
	}
	uW = m.G17
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, la, uX)
	a = m.M
	if uY == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fk:
	lb = Fn3164(m, fZ)
	a = m.M
	if lb == 0 {
		goto bN
	}
	aO = lb
	goto bn
dY:
	le = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < le {
		goto bP
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lf
	if lf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bP:
	lg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lg {
		goto bQ
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lh
	if lh != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	if ld == 0 {
		goto bi
	}
	li = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < li {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = li + 1
fl:
	uZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u0 = m.G28
	if uZ == u0 {
		goto fm
	}
	az = 0
	d5 = be
	d6 = -2147483648
	aP = j
ah:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	d7 = Fn3151(m, aP, d5, d6, f2)
	a = m.M
	if az == f2 {
		goto ai
	}
	ln = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ln {
		goto ai
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lo
	if lo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ai:
	lp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lp {
		goto bR
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lq
	if lq != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bR:
	lr = 0
	if d7 != 0 {
		goto fn
	}
	r = b
	s = g
	t = 1004
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lr
	goto a
fm:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lj {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = lj + 1
fo:
	lk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lk {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = lk + 1
fp:
	f0 = 1
	f1 = c + 16
	ll = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ll {
		az = b6
		d5 = f1
		d6 = f0
		aP = b5
		goto ah
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lm
	if lm != 0 {
		az = b6
		d5 = f1
		d6 = f0
		aP = b5
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	az = b6
	d5 = f1
	d6 = f0
	aP = b5
	goto ah
fn:
	ls = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ls {
		goto bS
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = lt
	if lt != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bS:
	lu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lu {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lu + 1
fq:
	lv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lv {
		goto bT
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lw
	if lw != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bT:
	lx = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[25])))
	f3 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[43])))
	u2 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, u1, f3, u2)
	a = m.M
	if b7 == 0 {
		goto fr
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ly {
		b8 = b7
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ly + 1
	b8 = b7
bU:
	lB = *(*int32)(unsafe.Add(a, uint32(g)))
	if lB <= 1073741823 {
		goto fs
	}
	J = b8
	K = e
	L = o
	N = h
	O = i
	I = o
	goto b
fr:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto ft
	}
	u3 = m.G17
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	u5 = m.Env.PyErr_GivenExceptionMatches(m, lz, u4)
	a = m.M
	if u5 == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ft:
	lA = Fn3164(m, f3)
	a = m.M
	if lA == 0 {
		goto bO
	}
	b8 = lA
	goto bU
fs:
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lC
	if lC == 0 {
		am = g
		an = b8
		ao = e
		ap = o
		aq = h
		ar = i
		as = o
		goto d
	}
	J = b8
	K = e
	L = o
	N = h
	O = i
	I = o
	goto b
fu:
	lH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if lF != 0 {
		goto fv
	}
	lI = lH
fw:
	vh = m.Env.PyLong_FromLong(m, lI+-1)
	a = m.M
	aa = vh
	goto l
e9:
	ve = m.G22
	if lD != ve {
		goto fx
	}
	x0 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	vf = m.Env.PyFloat_FromDouble(m, base.F64_add(x0, float64(-1)))
	a = m.M
	aa = vf
	goto l
fa:
	lF = f4 & 2
	lG = int32(uint32(f4) >> 3)
	if lG == 1 {
		goto fu
	}
	if lG != 2 {
		goto fy
	}
	xL = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xM = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rp = xL<<30 | xM
	if lF != 0 {
		goto fz
	}
	rq = rp
fA:
	u9 = m.Env.PyLong_FromLongLong(m, rq+-1)
	a = m.M
	aa = u9
	goto l
fy:
	va = m.G25
	vb = *(*int32)(unsafe.Add(a, uint32(va)+48))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+4))
	vd = m.T0[vc].(func(*base.Module, int32, int32) int32)(m, o, lE)
	a = m.M
	aa = vd
	goto l
fz:
	rq = 0 - rp
	goto fA
fx:
	vg = m.Env.PyNumber_Subtract(m, o, lE)
	a = m.M
	aa = vg
	goto l
fv:
	lI = 0 - lH
	goto fw
fb:
	lK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lK {
		goto bV
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lL
	if lL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bV:
	lM = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[25])))
	f5 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[38])))
	vj = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, vi, f5, vj)
	a = m.M
	if b9 == 0 {
		goto fB
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lN {
		ca = b9
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = lN + 1
	ca = b9
bW:
	lQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if lQ <= 1073741823 {
		goto fC
	}
	J = ca
	K = e
	L = o
	N = h
	O = i
	I = aa
	goto b
bX:
	r = aa
	s = g
	t = 1009
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lJ
	goto a
fB:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO == 0 {
		goto fD
	}
	vk = m.G17
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.Env.PyErr_GivenExceptionMatches(m, lO, vl)
	a = m.M
	if vm == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fD:
	lP = Fn3164(m, f5)
	a = m.M
	if lP == 0 {
		goto bX
	}
	ca = lP
	goto bW
fC:
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lR
	if lR == 0 {
		am = g
		an = ca
		ao = e
		ap = o
		aq = h
		ar = i
		as = aa
		goto d
	}
	J = ca
	K = e
	L = o
	N = h
	O = i
	I = aa
	goto b
dU:
	if i == 0 {
		H = cb
		goto e
	}
	lX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lX {
		H = cb
		goto e
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lY
	if lY == 0 {
		l8 = cb
		goto bb
	}
	H = cb
	goto e
dS:
	if i == 0 {
		H = cc
		goto e
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l6 {
		H = cc
		goto e
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = l7
	if l7 != 0 {
		H = cc
		goto e
	}
	l8 = cc
	goto bb
aj:
	r = b
	s = g
	t = gv
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = H
	F = 0
	goto a
bY:
	Q = H
	R = 951
	S = f8
	goto c
a9:
	if fx != 0 {
		mz = dP
		goto bZ
	}
	my = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= my {
		mz = my
		goto bZ
	}
	gv = 954
	goto aj
dO:
	vv = m.G22
	if ma == vv {
		x1 = *(*float64)(unsafe.Add(a, uint32(H)+8))
		f7 = base.F64_ne(x1, float64(-1))
		goto ba
	}
	vw = m.Env.PyObject_RichCompare(m, H, l9, int32(3))
	a = m.M
	mb = Fn3284(m, vw)
	a = m.M
	if 0 <= mb {
		f7 = mb
		goto ba
	}
	gv = 942
	goto aj
dQ:
	if mc == 0 {
		goto u
	}
	md = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < md {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = md + 1
fE:
	vx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vy = m.G28
	if vx == vy {
		goto fF
	}
	aA = 0
	aQ = d
	d8 = -2147483645
	d9 = aD
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	mi = 0
	ea = Fn3151(m, aQ, d9, d8, mi)
	a = m.M
	if aA == mi {
		goto al
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mj {
		goto al
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mk
	if mk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
al:
	ml = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ml {
		goto b0
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mm
	if mm != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b0:
	if ea != 0 {
		goto fG
	}
	Q = b
	R = 945
	S = 0
	goto c
u:
	mp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mp {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = mp + 1
fH:
	mq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mq {
		goto b1
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mr
	if mr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b1:
	ms = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[25])))
	gb = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[45])))
	vA = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, vz, gb, vA)
	a = m.M
	if cf == 0 {
		goto fI
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mt {
		cg = cf
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mt + 1
	cg = cf
b2:
	mw = *(*int32)(unsafe.Add(a, uint32(g)))
	if mw <= 1073741823 {
		goto fJ
	}
	J = cg
	K = e
	L = G
	N = h
	O = H
	I = H
	goto b
fF:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	me = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < me {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = me + 1
fK:
	mf = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mf {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mf + 1
fL:
	f9 = 4
	ga = c + 16
	mg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mg {
		aA = ce
		aQ = cd
		d8 = f9
		d9 = ga
		goto ak
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mh
	if mh != 0 {
		aA = ce
		aQ = cd
		d8 = f9
		d9 = ga
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aA = ce
	aQ = cd
	d8 = f9
	d9 = ga
	goto ak
fG:
	mn = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mn {
		goto u
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mo
	if mo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	goto u
fI:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto fM
	}
	vB = m.G17
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	vD = m.Env.PyErr_GivenExceptionMatches(m, mu, vC)
	a = m.M
	if vD == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fM:
	mv = Fn3164(m, gb)
	a = m.M
	if mv == 0 {
		goto bY
	}
	cg = mv
	goto b2
fJ:
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mx
	if mx == 0 {
		am = g
		an = cg
		ao = e
		ap = G
		aq = h
		ar = H
		as = H
		goto d
	}
	J = cg
	K = e
	L = G
	N = h
	O = H
	I = H
	goto b
bZ:
	vE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[37])))
	if mz != 0 {
		goto fN
	}
	if G == eb {
		goto b3
	}
	mA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vF = m.G25
	if mA != vF {
		goto fO
	}
	vG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if vG&-6 != 10 {
		goto fP
	}
	vH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gj = base.B2i32(vH != 1)
b4:
	if gj == 0 {
		goto b3
	}
fP:
	ng = 0
	nh = Fn3369(m, b, G)
	a = m.M
	if ng <= nh {
		goto fQ
	}
	Q = b
	R = 960
	S = ng
	goto c
h:
	if ac != 0 {
		goto fR
	}
	Q = b
	R = 964
	S = gq
	goto c
fS:
	nU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if nE != 0 {
		goto fT
	}
	nV = nU
fU:
	wi = m.Env.PyLong_FromLong(m, nV+-1)
	a = m.M
	ac = wi
	goto h
b5:
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
b3:
	nG = 0
	nH = Fn3369(m, b, l2)
	a = m.M
	if nG <= nH {
		goto fV
	}
	Q = b
	R = 969
	S = nG
	goto c
fN:
	if G == eb {
		goto b6
	}
	mD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vK = m.G25
	if mD != vK {
		goto fW
	}
	vL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if vL&-6 != 10 {
		goto fX
	}
	vM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gc = base.B2i32(vM != 1)
b7:
	if gc == 0 {
		goto b6
	}
fX:
	gd = 977
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[51])))
	ab = Fn3143(m, vQ)
	a = m.M
	if ab == 0 {
		Q = b
		R = gd
		S = dT
		goto c
	}
	vR = m.G1
	mF = 0
	vS = Fn3368(m, b)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[46])))
	bk = Fn3308(m, vS, vT)
	a = m.M
	if bk != 0 {
		goto fY
	}
	eq = ab
	er = 980
	es = e
	et = mF
	eu = G
	ev = h
	ew = H
	goto q
fO:
	vI = m.G22
	if mA == vI {
		x2 = *(*float64)(unsafe.Add(a, uint32(G)+8))
		gj = base.F64_ne(x2, float64(-1))
		goto b4
	}
	mB = 0
	vJ = m.Env.PyObject_RichCompare(m, G, eb, int32(3))
	a = m.M
	mC = Fn3284(m, vJ)
	a = m.M
	if mB <= mC {
		gj = mC
		goto b4
	}
	Q = b
	R = 959
	S = mB
	goto c
fZ:
	cF = bm
	cG = 977
	cH = e
	cI = bl
	cJ = G
	cK = h
	cL = H
	cM = 0
	cN = ec
	goto Q
b6:
	mZ = 0
	m0 = Fn3369(m, b, l2)
	a = m.M
	if mZ <= m0 {
		goto f0
	}
	Q = b
	R = 986
	S = mZ
	goto c
fW:
	vN = m.G22
	if mD == vN {
		x3 = *(*float64)(unsafe.Add(a, uint32(G)+8))
		gc = base.F64_ne(x3, float64(-1))
		goto b7
	}
	vO = m.Env.PyObject_RichCompare(m, G, eb, int32(3))
	a = m.M
	mE = Fn3284(m, vO)
	a = m.M
	if 0 <= mE {
		gc = mE
		goto b7
	}
	gv = 976
	goto aj
fY:
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[53])))
	bl = m.Env.PyUnicode_Concat(m, vV, bk)
	a = m.M
	if bl == 0 {
		cF = ab
		cG = 978
		cH = e
		cI = mF
		cJ = G
		cK = h
		cL = H
		cM = bk
		cN = 0
		goto Q
	}
	mG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mG {
		goto b8
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mH
	if mH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b8:
	vW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	vX = m.G28
	if vW == vX {
		goto f1
	}
	ec = 0
	bm = ab
	mM = -2147483647
	mN = be
f2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ec
	vY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[52])))
	if aR == 0 {
		goto fZ
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mO {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = mO + 1
f3:
	ch = m.Env.PyObject_Vectorcall(m, bm, mN, mM, aR)
	a = m.M
	Fn3129(m, ec)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mP {
		goto b9
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mQ
	if mQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b9:
	mR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mR {
		goto ca
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mS
	if mS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ca:
	mT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mT {
		goto cb
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mU
	if mU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cb:
	if ch != 0 {
		goto f4
	}
	Q = b
	R = gd
	S = 0
	goto c
f1:
	ge = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	mI = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < mI {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = mI + 1
f5:
	mJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < mJ {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = mJ + 1
f6:
	mK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mK {
		goto cc
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mL
	if mL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cc:
	ec = gf
	bm = ge
	mM = 2
	mN = c + 16
	goto f2
f4:
	gg = 0
	Fn3198(m, ch, gg, gg)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mV {
		Q = b
		R = gd
		S = gg
		goto c
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mW
	mX = 977
	mY = 0
	if mW != 0 {
		Q = b
		R = mX
		S = mY
		goto c
	}
	e3 = b
	e4 = g
	e5 = mX
	e6 = e
	e7 = f
	e8 = j
	e9 = d
	fa = k
	fb = l
	fc = G
	fd = q
	fe = h
	ff = H
	fg = mY
	fh = ch
	goto O
f0:
	if m0 == 0 {
		goto v
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
f7:
	vZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v0 = m.G28
	if vZ == v0 {
		goto f8
	}
	aB = 0
	ed = -2147483645
	ee = aD
	aS = d
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	m6 = 0
	ef = Fn3151(m, aS, ee, ed, m6)
	a = m.M
	if aB == m6 {
		goto an
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m7 {
		goto an
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m8
	if m8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
an:
	m9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < m9 {
		goto cd
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = na
	if na != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cd:
	if ef != 0 {
		goto f9
	}
	Q = b
	R = 987
	S = 0
	goto c
v:
	nd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nd {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nd + 1
ga:
	ne = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ne {
		goto b5
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nf
	if nf == 0 {
		am = b
		an = g
		ao = e
		ap = G
		aq = h
		ar = H
		as = l2
		goto d
	}
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
f8:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < m2 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = m2 + 1
gb:
	m3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < m3 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = m3 + 1
gc:
	gh = 4
	gi = c + 16
	m4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m4 {
		aB = cj
		ed = gh
		ee = gi
		aS = ci
		goto am
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m5
	if m5 != 0 {
		aB = cj
		ed = gh
		ee = gi
		aS = ci
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = cj
	ed = gh
	ee = gi
	aS = ci
	goto am
f9:
	nb = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nb {
		goto v
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nc
	if nc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	goto v
fQ:
	if nh == 0 {
		goto w
	}
	ni = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ni {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ni + 1
gd:
	v1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v2 = m.G28
	if v1 == v2 {
		goto ge
	}
	aT = d
	cm = 0
	eg = aD
	eh = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	ei = Fn3151(m, aT, eg, eh, 0)
	a = m.M
	Fn3129(m, cm)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nn {
		goto ce
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = no
	if no != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ce:
	if ei != 0 {
		goto gf
	}
	Q = b
	R = 961
	S = 0
	goto c
w:
	nr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nr {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = nr + 1
gg:
	v3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v4 = m.G28
	if v3 == v4 {
		goto gh
	}
	aC = 0
	ej = -2147483648
	ek = be
	aU = l
ap:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	el = Fn3151(m, aU, ek, ej, gp)
	a = m.M
	if aC == gp {
		goto aq
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nw {
		goto aq
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nx
	if nx != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	ny = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ny {
		goto cf
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nz
	if nz != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cf:
	gq = 0
	if el != 0 {
		goto gi
	}
	Q = b
	R = 962
	S = gq
	goto c
ge:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nj {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = nj + 1
gj:
	nk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nk {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = nk + 1
gk:
	gk = 4
	gl = c + 16
	nl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nl {
		aT = ck
		cm = cl
		eg = gl
		eh = gk
		goto ao
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nm
	if nm != 0 {
		aT = ck
		cm = cl
		eg = gl
		eh = gk
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aT = ck
	cm = cl
	eg = gl
	eh = gk
	goto ao
gf:
	np = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < np {
		goto w
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nq
	if nq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto w
gh:
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ns {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ns + 1
gl:
	nt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nt {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = nt + 1
gm:
	gm = 1
	gn = c + 16
	nu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nu {
		aC = co
		ej = gm
		ek = gn
		aU = cn
		goto ap
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nv
	if nv != 0 {
		aC = co
		ej = gm
		ek = gn
		aU = cn
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aC = co
	ej = gm
	ek = gn
	aU = cn
	goto ap
gi:
	nA = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < nA {
		goto cg
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = nB
	if nB != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cg:
	nC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	v5 = m.G25
	v6 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[40])))
	if nC != v5 {
		goto gn
	}
	gr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if gr&1 == 0 {
		goto gp
	}
	v7 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ac = v7
	goto h
gn:
	wd = m.G22
	if nC != wd {
		goto gq
	}
	x4 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	we = m.Env.PyFloat_FromDouble(m, base.F64_add(x4, float64(-1)))
	a = m.M
	ac = we
	goto h
gp:
	nE = gr & 2
	nF = int32(uint32(gr) >> 3)
	if nF == 1 {
		goto fS
	}
	if nF != 2 {
		goto gr
	}
	xN = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	xO = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	rr = xN<<30 | xO
	if nE != 0 {
		goto gs
	}
	rs = rr
gt:
	v8 = m.Env.PyLong_FromLongLong(m, rs+-1)
	a = m.M
	ac = v8
	goto h
gr:
	v9 = m.G25
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+48))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	wc = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, G, nD)
	a = m.M
	ac = wc
	goto h
gs:
	rs = 0 - rr
	goto gt
gq:
	wf = m.Env.PyNumber_Subtract(m, G, nD)
	a = m.M
	ac = wf
	goto h
fV:
	if nH == 0 {
		goto x
	}
	nI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nI {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nI + 1
gu:
	wg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wh = m.G28
	if wg == wh {
		goto gv
	}
	aV = d
	cr = 0
	em = aD
	en = -2147483645
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr
	eo = Fn3151(m, aV, em, en, 0)
	a = m.M
	Fn3129(m, cr)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nN {
		goto ch
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nO
	if nO != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ch:
	if eo != 0 {
		goto gw
	}
	Q = b
	R = 970
	S = 0
	goto c
x:
	nR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nR {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nR + 1
gx:
	nS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nS {
		goto b5
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nT
	if nT == 0 {
		am = b
		an = g
		ao = e
		ap = G
		aq = h
		ar = H
		as = l2
		goto d
	}
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
gv:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nJ {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = nJ + 1
gy:
	nK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nK {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = nK + 1
gz:
	gs = 4
	gt = c + 16
	nL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nL {
		aV = cp
		cr = cq
		em = gt
		en = gs
		goto ar
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nM
	if nM != 0 {
		aV = cp
		cr = cq
		em = gt
		en = gs
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aV = cp
	cr = cq
	em = gt
	en = gs
	goto ar
gw:
	nP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nP {
		goto x
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = nQ
	if nQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	goto x
fT:
	nV = 0 - nU
	goto fU
fR:
	nW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nW {
		goto ci
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nX
	if nX != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ci:
	nY = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[25])))
	gu = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[38])))
	wk = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, wj, gu, wk)
	a = m.M
	if cs == 0 {
		goto gA
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nZ {
		ct = cs
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = nZ + 1
	ct = cs
cj:
	n2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if n2 <= 1073741823 {
		goto gB
	}
	J = ct
	K = e
	L = G
	N = h
	O = H
	I = ac
	goto b
ck:
	Q = ac
	R = 965
	S = gq
	goto c
gA:
	n0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n0 == 0 {
		goto gC
	}
	wl = m.G17
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	wn = m.Env.PyErr_GivenExceptionMatches(m, n0, wm)
	a = m.M
	if wn == 0 {
		goto ck
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gC:
	n1 = Fn3164(m, gu)
	a = m.M
	if n1 == 0 {
		goto ck
	}
	ct = n1
	goto cj
gB:
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n3
	if n3 == 0 {
		am = g
		an = ct
		ao = e
		ap = G
		aq = h
		ar = H
		as = ac
		goto d
	}
	J = ct
	K = e
	L = G
	N = h
	O = H
	I = ac
	goto b
dN:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n4 {
		goto cl
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n5
	if n5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
cl:
	n6 = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[25])))
	gw = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[43])))
	wp = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, wo, gw, wp)
	a = m.M
	if cu == 0 {
		goto gD
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < n7 {
		cv = cu
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = n7 + 1
	cv = cu
cm:
	oa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oa {
		goto cn
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ob
	if ob != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cn:
	wt = m.G24
	oc = *(*int32)(unsafe.Add(a, uint32(wt)))
	if 1073741823 < oc {
		goto gE
	}
	wu = m.G24
	*(*int32)(unsafe.Add(a, uint32(wu))) = oc + 1
gE:
	od = *(*int32)(unsafe.Add(a, uint32(e)))
	wv = m.G24
	if od <= 1073741823 {
		goto gF
	}
	J = cv
	K = wv
	L = p
	N = h
	O = i
	I = ad
	goto b
co:
	r = ad
	s = g
	t = 926
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
gD:
	n8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n8 == 0 {
		goto gG
	}
	wq = m.G17
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_GivenExceptionMatches(m, n8, wr)
	a = m.M
	if ws == 0 {
		goto co
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gG:
	n9 = Fn3164(m, gw)
	a = m.M
	if n9 == 0 {
		goto co
	}
	cv = n9
	goto cm
gF:
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oe
	of = m.G24
	if oe == 0 {
		am = e
		an = cv
		ao = of
		ap = p
		aq = h
		ar = i
		as = ad
		goto d
	}
	J = cv
	K = of
	L = p
	N = h
	O = i
	I = ad
	goto b
a7:
	if oj == 0 {
		goto a2
	}
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[51])))
	aj = Fn3143(m, wx)
	a = m.M
	if aj == 0 {
		r = b
		s = g
		t = 914
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = 0
		goto a
	}
	wy = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[54])))
	wz = m.G5
	if gx == wz {
		goto gH
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wA = *(*int32)(unsafe.Add(a, uint32(ok)+84))
	wB = m.G11
	if ok == wB {
		goto cp
	}
	if wA&268435456 == 0 {
		goto cp
	}
gH:
	wC = m.Env.PyNumber_Remainder(m, gx, b)
	a = m.M
	aW = wC
gI:
	if aW != 0 {
		goto gJ
	}
	ol = 0
	c4 = b
	c5 = g
	c6 = 914
	c7 = e
	c8 = f
	c9 = j
	da = d
	db = k
	dc = l
	dd = p
	de = q
	df = h
	dg = i
	dh = ol
	di = aj
	dj = ol
	goto au
cp:
	wD = m.Env.PyUnicode_Format(m, gx, b)
	a = m.M
	aW = wD
	goto gI
gJ:
	wE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	wF = m.G28
	if wE == wF {
		goto gK
	}
	ep = 0
	bn = aj
	oq = -2147483647
	or = be
gL:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ep
	wG = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[52])))
	if aX == 0 {
		oz = aW
		oA = ep
		oB = bn
		goto gM
	}
	os = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < os {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = os + 1
gN:
	cw = m.Env.PyObject_Vectorcall(m, bn, or, oq, aX)
	a = m.M
	Fn3129(m, ep)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ot {
		goto cq
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ou
	if ou != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cq:
	ov = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ov {
		goto cr
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ow
	if ow != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cr:
	ox = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ox {
		goto cs
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oy
	if oy != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cs:
	if cw != 0 {
		goto dL
	}
	gA = 0
	oz = gA
	oA = gA
	oB = gA
gM:
	gB = oz
	gC = 914
	gD = oA
	gE = 0
	gF = oB
	goto a5
gK:
	gy = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	om = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < om {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = om + 1
gO:
	on = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < on {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = on + 1
gP:
	oo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < oo {
		goto ct
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = op
	if op != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ct:
	ep = gz
	bn = gy
	oq = 2
	or = c + 16
	goto gL
dM:
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = oD
	oE = 914
	gH = 0
	if oD == gH {
		e3 = b
		e4 = g
		e5 = oE
		e6 = e
		e7 = f
		e8 = j
		e9 = d
		fa = k
		fb = l
		fc = p
		fd = q
		fe = h
		ff = i
		fg = gH
		fh = cw
		goto O
	}
	r = b
	s = g
	t = oE
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = gH
	goto a
a4:
	wK = m.G23
	if oK != 0 {
		J = g
		K = wK
		L = p
		N = h
		O = i
		I = b
		goto b
	}
	oL = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[25])))
	gI = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[55])))
	wM = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, wL, gI, wM)
	a = m.M
	if cx == 0 {
		goto gQ
	}
	oM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < oM {
		ak = cx
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = oM + 1
	ak = cx
cu:
	wS = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[56])))
	wT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(wT)+72))
	if oQ == 0 {
		goto gR
	}
	wU = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, ak, oP)
	a = m.M
	ae = wU
gS:
	wW = m.G23
	if ae != 0 {
		goto gT
	}
	eO = b
	eP = g
	eQ = 917
	eR = wW
	eS = f
	eT = j
	eU = d
	eV = k
	eW = l
	eX = p
	eY = q
	eZ = h
	e0 = i
	e1 = 0
	e2 = ak
	goto cV
gQ:
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN == 0 {
		goto gU
	}
	wN = m.G17
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	wP = m.G23
	wQ = m.Env.PyErr_GivenExceptionMatches(m, oN, wO)
	a = m.M
	if wQ == 0 {
		pO = wP
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gU:
	wR = m.G23
	oO = Fn3164(m, gI)
	a = m.M
	if oO == 0 {
		pO = wR
		goto aT
	}
	ak = oO
	goto cu
gR:
	wV = m.Env.PyObject_GetAttr(m, ak, oP)
	a = m.M
	ae = wV
	goto gS
gT:
	oR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oR {
		goto cv
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oS
	if oS != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cv:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wX = m.G25
	wY = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[40])))
	if oT != wX {
		goto gV
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gJ&1 == 0 {
		goto gW
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oU {
		bx = bo
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = oU + 1
	bx = bo
	goto T
n:
	w8 = m.G23
	if bp != 0 {
		bx = bp
		goto T
	}
	cy = ae
	cz = 917
	cA = w8
	cB = p
	cC = 0
	goto j
gX:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if oV != 0 {
		goto gY
	}
	oY = oX
gZ:
	w7 = m.Env.PyLong_FromLong(m, oY+1)
	a = m.M
	bp = w7
	goto n
gV:
	w4 = m.G22
	if oT != w4 {
		goto g0
	}
	x5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	w5 = m.Env.PyFloat_FromDouble(m, base.F64_add(x5, float64(1)))
	a = m.M
	bp = w5
	goto n
gW:
	oV = gJ & 2
	oW = int32(uint32(gJ) >> 3)
	if oW == 1 {
		goto gX
	}
	if oW != 2 {
		goto g1
	}
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	xQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	rt = xP<<30 | xQ
	if oV != 0 {
		goto g2
	}
	ru = rt
g3:
	wZ = m.Env.PyLong_FromLongLong(m, ru+1)
	a = m.M
	bp = wZ
	goto n
g1:
	w0 = m.G25
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+48))
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.T0[w2].(func(*base.Module, int32, int32) int32)(m, b, bo)
	a = m.M
	bp = w3
	goto n
g2:
	ru = 0 - rt
	goto g3
g0:
	w6 = m.Env.PyNumber_Add(m, b, bo)
	a = m.M
	bp = w6
	goto n
gY:
	oY = 0 - oX
	goto gZ
dJ:
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = o6
	o7 = 0
	if o6 != 0 {
		aY = br
		aZ = bs
		a0 = bt
		a1 = bu
		a2 = h
		a3 = i
		a4 = bv
		a5 = bw
		a6 = o7
		goto f
	}
	pT = bq
	pU = br
	pV = bs
	pW = bt
	pX = bu
	pY = h
	pZ = i
	p0 = bv
	p1 = bw
	p2 = o7
	goto aS
dG:
	gK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < o8 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = o8 + 1
g4:
	o9 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < o9 {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = o9 + 1
g5:
	pa = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pa {
		goto cw
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pb
	if pb != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cw:
	cD = gK
	by = gL
	pc = c + 16
	pd = 4
	goto dH
dI:
	if h == 0 {
		goto as
	}
	pm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pm {
		goto as
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pn
	if pn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	po = m.G5
	xc = m.G23
	if V == po {
		J = g
		K = xc
		L = p
		N = po
		O = i
		I = b
		goto b
	}
	pp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pp {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = pp + 1
g6:
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = pq
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	W = m.Env.PyObject_VectorcallMethod(m, xe, c+16, int32(-2147483647), pq)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pr {
		goto cx
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ps
	if ps != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cx:
	xf = m.G23
	if W == 0 {
		r = b
		s = g
		t = 919
		u = n
		v = xf
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = V
		E = i
		F = pl
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	xg = m.G25
	xh = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[40])))
	if pt != xg {
		goto g7
	}
	gM = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if gM&1 == 0 {
		goto g8
	}
	xi = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	al = xi
o:
	xs = m.G23
	if al != 0 {
		goto g9
	}
	eq = W
	er = 919
	es = xs
	et = 0
	eu = p
	ev = V
	ew = i
	goto q
ha:
	px = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if pv != 0 {
		goto hb
	}
	py = px
hc:
	xr = m.Env.PyLong_FromLong(m, py+-1)
	a = m.M
	al = xr
	goto o
g7:
	xo = m.G22
	if pt != xo {
		goto hd
	}
	x6 = *(*float64)(unsafe.Add(a, uint32(W)+8))
	xp = m.Env.PyFloat_FromDouble(m, base.F64_add(x6, float64(-1)))
	a = m.M
	al = xp
	goto o
g8:
	pv = gM & 2
	pw = int32(uint32(gM) >> 3)
	if pw == 1 {
		goto ha
	}
	if pw != 2 {
		goto he
	}
	xR = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	xS = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	rv = xR<<30 | xS
	if pv != 0 {
		goto hf
	}
	rw = rv
hg:
	xj = m.Env.PyLong_FromLongLong(m, rw+-1)
	a = m.M
	al = xj
	goto o
he:
	xk = m.G25
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+48))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+4))
	xn = m.T0[xm].(func(*base.Module, int32, int32) int32)(m, W, pu)
	a = m.M
	al = xn
	goto o
hf:
	rw = 0 - rv
	goto hg
hd:
	xq = m.Env.PyNumber_Subtract(m, W, pu)
	a = m.M
	al = xq
	goto o
hb:
	py = 0 - px
	goto hc
g9:
	pz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pz {
		goto cy
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pA
	if pA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cy:
	pB = *(*int32)(unsafe.Add(a, uint32(b)))
	xt = m.G23
	if !(pB <= 1073741823) {
		J = g
		K = xt
		L = p
		N = V
		O = i
		I = al
		goto b
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pC
	pD = m.G23
	if pC != 0 {
		J = g
		K = pD
		L = p
		N = V
		O = i
		I = al
		goto b
	}
	am = b
	an = g
	ao = pD
	ap = p
	aq = V
	ar = i
	as = al
	goto d
p:
	if bA != 0 {
		cE = bA
		goto aX
	}
	r = I
	s = J
	t = 1022
	u = n
	v = K
	w = f
	x = j
	y = d
	z = k
	A = l
	B = L
	C = q
	D = N
	E = O
	F = 0
	goto a
hh:
	pI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if pG != 0 {
		goto hi
	}
	pJ = pI
hj:
	xE = m.Env.PyLong_FromLong(m, pJ+1)
	a = m.M
	bA = xE
	goto p
dE:
	xB = m.G22
	if pE != xB {
		goto hk
	}
	x7 = *(*float64)(unsafe.Add(a, uint32(I)+8))
	xC = m.Env.PyFloat_FromDouble(m, base.F64_add(x7, float64(1)))
	a = m.M
	bA = xC
	goto p
dF:
	pG = gN & 2
	pH = int32(uint32(gN) >> 3)
	if pH == 1 {
		goto hh
	}
	if pH != 2 {
		goto hl
	}
	xT = int64(*(*uint32)(unsafe.Add(a, uint32(I)+16)))
	xU = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	rx = xT<<30 | xU
	if pG != 0 {
		goto hm
	}
	ry = rx
hn:
	xw = m.Env.PyLong_FromLongLong(m, ry+1)
	a = m.M
	bA = xw
	goto p
hl:
	xx = m.G25
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+48))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	xA = m.T0[xz].(func(*base.Module, int32, int32) int32)(m, I, bz)
	a = m.M
	bA = xA
	goto p
hm:
	ry = 0 - rx
	goto hn
hk:
	xD = m.Env.PyNumber_InPlaceAdd(m, I, bz)
	a = m.M
	bA = xD
	goto p
hi:
	pJ = 0 - pI
	goto hj
do:
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pR
	pS = 0
	if pR != 0 {
		aY = cG
		aZ = cH
		a0 = cI
		a1 = cJ
		a2 = cK
		a3 = cL
		a4 = pS
		a5 = cM
		a6 = cN
		goto f
	}
	pT = cF
	pU = cG
	pV = cH
	pW = cI
	pX = cJ
	pY = cK
	pZ = cL
	p0 = pS
	p1 = cM
	p2 = cN
	goto aS
}
func Fn3667(m *base.Module) int32 {
	a := m.M
	var C, on, b, eW, oo, d, cm, eX, op, e, ai, oq, dw, aj, or, eY int32
	var bf, eZ, cn, e0, os, bg, bh, aM, e1, ot, e2, ou, e3, ov, ow, ak int32
	var e4, e5, e6, ox, oy, oz, oA, oB, oC, oD, aN, e7, e8, e9, fa, oE int32
	var oF, o, fb, fc, fd, fe, ff, fg, oG, oH, fh, fi, co, fj, oI, fk int32
	var cp, fl, fm, bi, oJ, oK, oL, oM, fn, fo, oN, oO, oP, bj, fp, bk int32
	var fq, bl, bm, fr, I, fs, ft, dx, oQ, dy, aO, aP, fu, fv, fw, oR int32
	var fx, fy, oS, oT, oU, oV, oW, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var bn, B, f, cq, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, oX, oY, fR int32
	var fS, fT, dz, oZ, o0, o1, fU, fV, cr, dA, cs, ct, al, g, h, R int32
	var am, an, o2, o3, fW, o4, dB, fX, dC, fY, fZ, dD, cu, dE, f0, o5 int32
	var o6, o7, o8, f1, f2, f3, o9, f4, pa, f5, pb, pc, ao, pd, f6, pe int32
	var f7, pf, f8, pg, ph, f9, pi, ga, gb, gc, dF, dG, pj, pk, bo, gd int32
	var ge, gf, gg, pl, pm, gh, bp, gi, gj, pn, gk, gl, po, pp, pq, pr int32
	var ps, gm, gn, gp, cv, pt, pu, dH, gq, pv, pw, gr, px, gs, gt, l int32
	var gu, py, pz, gv, gw, gx, dI, pA, pB, pC, gy, gz, gA, cw, dJ, pD int32
	var pE, bq, gB, br, bs, D, bt, j, F, bu, ap, pF, pG, gC, pH, dK int32
	var gD, dL, gE, gF, dM, cx, dN, gG, pI, pJ, pK, pL, gH, gI, gJ, gK int32
	var pM, bv, pN, pO, bw, gL, gM, gN, gO, pP, gP, gQ, gR, gS, gT, gU int32
	var gV, c, X, gW, gX, pQ, gY, pR, pS, pT, pU, bx, dO, gZ, g0, pV int32
	var g1, pW, pX, pY, pZ, p0, g2, p1, g3, p2, by, g4, p3, g5, p4, p5 int32
	var g6, p6, g7, p7, p8, Y, p9, g8, g9, qa, ha, qb, hb, qc, qd, cy int32
	var qe, hc, hd, he, hf, hg, bz, qf, dP, aq, qg, hh, bA, hi, cz, hj int32
	var qh, bB, bC, aQ, dQ, qi, cA, dR, qj, qk, ql, hk, hl, qm, qn, aR int32
	var hm, qo, hn, ho, hp, cB, hq, hr, hs, cC, ht, hu, hv, cD, hw, hx int32
	var i, hy, hz, qp, dS, qq, bD, hA, dT, cE, hB, hC, qr, hD, qs, hE int32
	var ar, as, aC, at, qt, hF, qu, qv, qw, qx, qy, dU, qz, hG, dV, hH int32
	var qA, hI, dW, hJ, qB, qC, dX, hK, qD, qE, qF, hL, dY, hM, hN, qG int32
	var dZ, qH, bE, hO, hP, qI, qJ, qK, hQ, S, qL, hR, qM, hS, qN, qO int32
	var Z, d0, d1, qP, hT, qQ, hU, qR, qS, aS, hV, hW, hX, qT, qU, cF int32
	var d2, hY, hZ, h0, h1, h2, h3, bF, h4, qV, cG, h5, h6, h7, h8, d3 int32
	var h9, ia, ib, ic, cH, id, ie, qW, J, ig, qX, ih, qY, ii, qZ, q0 int32
	var y, ij, q1, cI, q2, q3, q4, ik, H, q5, cJ, q6, q7, q8, il, T int32
	var d4, q9, ra, im, rb, rc, in, io, ip, iq, ir, is, it, iu, d5, rd int32
	var K, cK, iv, iw, re, ix, iy, iz, aT, d6, bG, bH, d7, iA, rf, iB int32
	var iC, iD, rg, iE, iF, iG, iH, iI, iJ, rh, ri, cL, iK, iL, iM, iN int32
	var iO, iP, d8, rj, rk, rl, iQ, iR, iS, iT, iU, iV, d9, iW, iX, iY int32
	var iZ, i0, cM, i1, i2, i3, cN, rm, i4, cO, cP, i5, i6, i7, i8, cQ int32
	var i9, ja, jb, G, U, V, bI, aD, jc, ea, jd, je, jf, jg, jh, ji int32
	var jj, jk, aa, rn, ro, jl, jm, jn, eb, jo, bJ, jp, ec, jq, aU, aV int32
	var ed, jr, js, jt, cR, ju, jv, jw, jx, jy, jz, aW, cS, cT, rp, rq int32
	var cU, jA, jB, jC, jD, jE, jF, aX, rr, rs, rt, ru, bK, au, av, aw int32
	var ax, jG, cV, jH, jI, jJ, jK, bL, jL, jM, ay, rv, jN, rw, jO, rx int32
	var ry, ab, ee, ef, rz, jP, rA, jQ, rB, rC, aY, jR, jS, rD, rE, cW int32
	var cX, jT, jU, jV, jW, bM, aZ, jX, jY, bN, jZ, j0, j1, j2, j3, j4 int32
	var cY, j5, j6, j7, rF, j8, rG, rH, rI, rJ, bO, eg, j9, ka, rK, kb int32
	var rL, rM, rN, rO, rP, kc, rQ, kd, rR, bP, ke, rS, kf, rT, kg, kh int32
	var rU, rV, ki, kj, kk, rW, bQ, rX, kl, km, bR, bS, az, bT, aA, a0 int32
	var aE, kn, ko, kp, kq, cZ, kr, ks, kt, c0, ku, kv, kw, c1, kx, ky int32
	var kz, ac, rY, eh, rZ, kA, kB, ei, kC, bU, kD, ej, kE, ek, el, em int32
	var r0, kF, r1, r2, r3, r4, bV, en, kG, kH, r5, kI, r6, r7, r8, r9 int32
	var sa, kJ, sb, kK, sc, bW, kL, sd, kM, kN, kO, kP, se, sf, kQ, kR int32
	var kS, sg, bX, kT, sh, si, sj, sk, aF, sl, sm, sn, kU, kV, so, sp int32
	var sq, bY, bZ, kW, kX, c2, kY, kZ, k0, k1, k2, k3, a1, c3, c4, sr int32
	var ss, c5, k4, k5, k6, k7, k8, k9, aG, st, E, a2, la, su, sv, lb int32
	var lc, eo, ld, sw, le, ep, lf, lg, b0, lh, sx, sy, sz, sA, eq, li int32
	var er, lj, sB, sC, sD, es, lk, et, ll, lm, ln, sE, sF, c6, L, lo int32
	var lp, eu, sG, ev, a3, lq, lr, ls, lt, sH, ew, sI, sJ, lu, sK, sL int32
	var lv, lw, n, lx, ly, lz, a4, lA, lB, sM, b1, sN, sO, ex, sP, sQ int32
	var sR, sS, ey, sT, lC, sU, ez, lD, sV, sW, sX, sY, lE, ad, sZ, s0 int32
	var s1, s2, s3, eA, lF, lG, s4, lH, lI, lJ, b2, s5, lK, s6, lL, aH int32
	var aI, eB, s7, s8, s9, ta, c7, c8, tb, lM, ae, tc, td, te, tf, tg int32
	var eC, lN, lO, th, lP, lQ, lR, lS, lT, lU, eD, eE, eF, lV, lW, N int32
	var O, P, lX, lY, lZ, l0, l1, l2, a5, l3, l4, c9, l5, l6, da, l7 int32
	var l8, aB, eG, l9, a6, ma, a7, mb, z, af, ti, mc, tj, md, tk, tl int32
	var A, tm, tn, to, tp, me, tq, mf, eH, mg, mh, eI, mi, tr, mj, eJ int32
	var mk, ts, b3, ml, eK, eL, mm, tt, mn, eM, a8, tu, tv, tw, db, eN int32
	var mo, eO, mp, tx, mq, eP, mr, ty, ms, b4, eQ, tz, dc, mt, mu, mv int32
	var tA, tB, dd, mw, mx, my, mz, mA, mB, eR, mC, Q, mD, tC, mE, tD int32
	var mF, tE, tF, ag, mG, tG, mH, tH, mI, tI, tJ, mJ, mK, mL, mM, tK int32
	var tL, b5, mN, mO, mP, mQ, tM, tN, b6, mR, mS, mT, mU, tO, tP, b7 int32
	var mV, mW, mX, mY, tQ, tR, b8, mZ, m0, m1, m2, tS, tT, m3, b9, m4 int32
	var m5, m6, m7, m8, m9, de, na, nb, nc, nd, ne, df, nf, ng, nh, dg int32
	var tU, ni, dh, di, nj, nk, nl, nm, nn, no, eS, tV, tW, tX, W, aJ int32
	var ca, aK, np, nq, nr, ah, dj, tY, ns, nt, eT, nu, cb, nv, eU, nw int32
	var a9, ba, eV, nx, ny, nz, dk, nA, nB, nC, nD, nE, nF, bb, dl, dm int32
	var tZ, t0, dn, nG, nH, nI, nJ, nK, nL, bc, bd, nM, do, t1, dp, dq int32
	var nN, nO, nP, nQ, t2, dr, t3, nR, nS, t4, t5, cc, cd, ce, be, nT int32
	var nU, nV, aL, k, p, q, r, s, t, u, v, w, x, ds, nW, nX int32
	var dt, nY, nZ, du, n0, n1, dv, n2, n3, n4, n5, t6, n6, cf, cg, ch int32
	var ci, cj, ck, cl, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var oj, ok, ol, om int32
	_, _, _, _, _, _, _, _, _, _, _, _ = oB, oM, oP, oU, rq, ss, sz, sD, sX, tB, tX, t0
	C = 0
	on = m.G0
	b = on - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	eW = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[58])))
	d = Fn3572(m, oo, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	if d != 0 {
		goto cL
	}
	nT = C
	nU = eW + 2254
	nV = 189
cM:
	aL = 0
	k = nT
	p = nU
	q = nV
	r = aL
	s = aL
	t = aL
	u = aL
	v = aL
	w = aL
	x = aL
a:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ds == 0 {
		goto C
	}
	nW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nW {
		goto C
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = nX
	if nX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
C:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dt == 0 {
		goto D
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nY {
		goto D
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nZ
	if nZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
D:
	du = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if du == 0 {
		goto E
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < n0 {
		goto E
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = n1
	if n1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
E:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dv == 0 {
		goto F
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < n2 {
		goto F
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = n3
	if n3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n4 {
		goto G
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = n5
	if n5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	t6 = m.G1
	Fn3575(m, t6+40443, q, p)
	a = m.M
	n6 = 0
	cf = r
	cg = s
	ch = t
	ci = u
	cj = v
	ck = w
	cl = x
cN:
	if d == 0 {
		goto H
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n7 {
		goto H
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n8
	if n8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if cf == 0 {
		goto I
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < n9 {
		goto I
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = oa
	if oa != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
I:
	if cj == 0 {
		goto J
	}
	ob = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ob {
		goto J
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = oc
	if oc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
J:
	if cl == 0 {
		goto K
	}
	od = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < od {
		goto K
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = oe
	if oe != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
K:
	if cg == 0 {
		goto L
	}
	of = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < of {
		goto L
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = og
	if og != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
L:
	if ch == 0 {
		goto M
	}
	oh = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < oh {
		goto M
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = oi
	if oi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
M:
	if ci == 0 {
		goto N
	}
	oj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < oj {
		goto N
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ok
	if ok != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
N:
	if ck == 0 {
		goto O
	}
	ol = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ol {
		goto O
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = om
	if om != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
O:
	m.G0 = b + 224
	return n6
cL:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cm
	eX = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[59])))
	e = Fn3572(m, op, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	if e == 0 {
		nT = cm
		nU = eX + 2254
		nV = 190
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	dw = oq
cO:
	aj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if aj == 0 {
		goto cP
	}
	or = m.G5
	if aj != or {
		goto cQ
	}
cP:
	eY = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if eY != 0 {
		dw = eY
		goto cO
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bf
	bg = bf
	bh = bf
	aM = bf
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e1 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e1 + 1
cS:
	ot = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[60])))
	ou = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if e3 == 0 {
		goto cT
	}
	ov = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, d, e2)
	a = m.M
	ak = ov
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	if ak == 0 {
		a5 = e
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+56))
	if e5 == 0 {
		goto cV
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if e6 != 0 {
		goto cW
	}
cV:
	ox = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ox
	oy = m.G1
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+60018, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	a5 = e
P:
	l3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < l3 {
		goto n
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = l4
	if l4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c9 == 0 {
		goto Q
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < l5 {
		goto Q
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = l6
	if l6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
Q:
	da = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if da == 0 {
		goto R
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < l7 {
		goto R
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = l8
	if l8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
R:
	aB = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	if aB != 0 {
		goto cX
	}
	l9 = 0
	z = l9
	af = l9
S:
	ti = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[61])))
	tj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	md = *(*int32)(unsafe.Add(a, uint32(tj)+72))
	if md == 0 {
		goto cY
	}
	tk = m.T0[md].(func(*base.Module, int32, int32) int32)(m, e, mc)
	a = m.M
	A = tk
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = A
	if A != 0 {
		goto c0
	}
	bd = 193
a6:
	nM = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	do = *(*int32)(unsafe.Add(a, uint32(nM)))
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(nM))) = t1
	dp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if do == 0 {
		goto T
	}
	nN = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nN {
		goto T
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nO
	if nO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
T:
	if dq == 0 {
		goto U
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nP {
		goto U
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nQ
	if nQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
U:
	t2 = m.G1
	dr = 0
	if dp != 0 {
		goto c1
	}
	cc = dr
	cd = t2 + 2254
	ce = bd
o:
	be = 0
	k = cc
	p = cd
	q = ce
	r = e
	s = be
	t = be
	u = be
	v = be
	w = be
	x = be
	goto a
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	eZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ + 1
c2:
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cn
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e0 + 1
c3:
	os = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	bg = aj
	bh = cn
	aM = os
	goto cR
cT:
	ow = m.Env.PyObject_GetAttr(m, d, e2)
	a = m.M
	ak = ow
	goto cU
cW:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[62])))
	aN = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, ak, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aN
	if aN == 0 {
		a5 = e
		goto P
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e7 {
		goto a7
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e8
	if e8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a7:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	fa = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	o = m.Env.PyObject_VectorcallMethod(m, oF, b+144, int32(-2147483645), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = o
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		goto a8
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fc
	if fc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto a9
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a9:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ff
	if o == ff {
		goto V
	}
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oG = m.G29
	if fg == oG {
		goto c4
	}
	oH = m.G12
	if fg != oH {
		goto c5
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fh != 2 {
		bi = fh
		goto ba
	}
	fi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	co = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fj {
		fk = fi
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fj + 1
	oI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fk = oI
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fl {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fl + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	bl = cp
	bm = co
bb:
	fr = *(*int32)(unsafe.Add(a, uint32(o)))
	if fr <= 1073741823 {
		goto c8
	}
	bn = b + 220
	B = bl
	f = bm
p:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cq
	if bh == cq {
		goto W
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fI {
		goto W
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fJ
	if fJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
W:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fK
	if bg == fK {
		goto X
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto X
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
X:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fN
	if aM == fN {
		goto Y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fO {
		goto Y
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fP
	if fP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oX = m.G12
	if fQ == oX {
		goto c9
	}
	oY = m.G29
	if fQ != oY {
		goto da
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fR = 0
	fS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fS {
		dA = fR
		cs = fR
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fS + 1
	fT = 0
	dA = fT
	cs = fT
bc:
	ct = 0
	al = ct
	g = ct
	h = ct
	R = dA
	am = ct
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cs != 0 {
		goto db
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	o3 = m.G12
	fW = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if o2 != o3 {
		goto dc
	}
	if fW <= R {
		goto q
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(o4+R<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fX < 1073741824 {
		fZ = fX
		dD = dB
		goto bd
	}
	cu = dB
be:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cu
	E = cu
	a2 = R + 1
dd:
	la = *(*int32)(unsafe.Add(a, uint32(E)+4))
	su = m.G29
	if la == su {
		goto de
	}
	sv = m.G12
	if la != sv {
		goto df
	}
	lb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if lb != 2 {
		b0 = lb
		goto bf
	}
	lc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ld {
		le = lc
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = ld + 1
	sw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	le = sw
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(le)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < lf {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = lf + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep
bg:
	lm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lm {
		goto bh
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ln
	if ln != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	sE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	n = sE
Z:
	if g == 0 {
		goto aa
	}
	lx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lx {
		goto aa
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ly
	if ly != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lz
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if h == lz {
		goto ab
	}
	lA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lA {
		goto ab
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lB
	if lB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	sM = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[64])))
	sN = m.G5
	if b1 != sN {
		goto di
	}
	sO = m.G5
	if n == sO {
		goto dj
	}
ac:
	sY = m.G1
	lE = 203
	ad = m.Env.PyObject_RichCompare(m, n, b1, int32(2))
	a = m.M
	if ad != 0 {
		goto dk
	}
	lT = sY + 2254
	lU = lE
dl:
	eD = 0
	eE = lT
	eF = lU
bi:
	lV = 0
	k = eD
	p = eE
	q = eF
	r = e
	s = n
	t = a4
	u = lV
	v = f
	w = lV
	x = B
	goto a
r:
	l1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < l1 {
		goto bj
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	if l2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto n
bk:
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	bn = fF
	B = fG
	f = fH
	goto p
c8:
	fC = fr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	fD = b + 220
	if fC != 0 {
		bn = fD
		B = bl
		f = bm
		goto p
	}
	fE = o
	fF = fD
	fG = bl
	fH = bm
	goto bk
dm:
	oV = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	oW = Fn3669(m, oV)
	a = m.M
	if oW < 0 {
		a5 = aP
		goto P
	}
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if fz <= 1073741823 {
		goto dn
	}
	bn = b + 200
	B = aP
	f = aO
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto n
c5:
	I = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	if I == 0 {
		goto r
	}
	fs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fs {
		goto bl
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ft
	if ft != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bl:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
	oQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(oQ)+112))
	aO = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aO
	if aO == dx {
		fu = dx
		goto do
	}
	aP = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aP
	if aP != 0 {
		goto dm
	}
	fu = 1
do:
	fv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fv {
		goto bm
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fw
	if fw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	oR = Fn3668(m)
	a = m.M
	if oR != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fu
	fx = m.G1
	if aO != 0 {
		goto dp
	}
	fy = 21592
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx + fy
	oS = m.G35
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_Format(m, oT, fx+44210, b+112)
	a = m.M
	goto V
dr:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bj
	fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fp {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fp + 1
ds:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	fq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fq {
		bl = bk
		bm = bj
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fq + 1
	bl = bk
	bm = bj
	goto bb
ba:
	if bi < 3 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	oJ = m.G1
	oK = m.G35
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, oJ+102482, b+80)
	a = m.M
	goto r
c4:
	fm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fm == 2 {
		goto dr
	}
	bi = fm
	goto ba
dt:
	if bi < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	fn = m.G1
	if bi != 0 {
		goto du
	}
	fo = 21592
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn + fo
	oN = m.G35
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, fn+44210, b+96)
	a = m.M
	goto r
du:
	fo = 102944
	goto dv
dp:
	fy = 102944
	goto dq
dn:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	fB = b + 200
	if fA == 0 {
		fE = I
		fF = fB
		fG = aP
		fH = aO
		goto bk
	}
	bn = fB
	B = aP
	f = aO
	goto p
da:
	dz = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dz
	oZ = m.G1
	if dz != 0 {
		goto dw
	}
	fV = oZ + 2254
dx:
	cr = 0
	k = 0
	p = fV
	q = 202
	r = e
	s = cr
	t = cr
	u = cr
	v = f
	w = cr
	x = B
	goto a
dw:
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(o1)+112))
	if fU != 0 {
		dA = -1
		cs = fU
		goto bc
	}
	fV = o0 + 2254
	goto dx
bn:
	k = lX
	p = lY
	q = lZ
	r = e
	s = g
	t = h
	u = 0
	v = f
	w = l0
	x = B
	goto a
b:
	lX = N
	lY = O
	lZ = P
	l0 = 0
	goto bn
bo:
	N = 0
	O = lW
	P = 202
	goto b
q:
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		goto bp
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bp:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f3
	if am == f3 {
		goto ad
	}
	if al == 0 {
		goto ad
	}
	o9 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[65])))
	pa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if f5 == 0 {
		goto dy
	}
	pb = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, d, f4)
	a = m.M
	ao = pb
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ao
	pd = m.G1
	f6 = 206
	if ao != 0 {
		goto dA
	}
	N = 0
	O = pd + 2254
	P = f6
	goto b
db:
	dE = m.T0[cs].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dE
	if dE != 0 {
		E = dE
		a2 = R
		goto dd
	}
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto q
	}
	o5 = m.G1
	o6 = m.G30
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = Fn3629(m, f0, o7)
	a = m.M
	if o8 != 0 {
		goto dB
	}
	lW = o5 + 2254
	goto bo
bd:
	*(*int32)(unsafe.Add(a, uint32(dD))) = fZ + 1
	cu = dD
	goto be
dc:
	if fW <= R {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an+R<<2+16)))
	fY = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fY {
		cu = dC
		goto be
	}
	fZ = fY
	dD = dC
	goto bd
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ad:
	po = m.G23
	if B == po {
		goto bq
	}
	pp = m.G24
	if B == pp {
		goto bq
	}
	pq = m.G5
	if B != pq {
		goto dC
	}
bq:
	pr = m.G23
	gp = base.B2i32(B == pr)
dD:
	if gp == 0 {
		goto dE
	}
	l = B
dF:
	gu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	py = m.G12
	if gu == py {
		goto dG
	}
	pz = m.G29
	if gu != pz {
		goto dH
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	gv = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		cw = gv
		dJ = gv
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gw + 1
	gx = 0
	cw = gx
	dJ = gx
br:
	pD = m.G24
	pE = m.G23
	if am != 0 {
		goto dI
	}
	bq = pD
dJ:
	gB = b + 132
	br = 0
	bs = br
	D = br
	bt = br
	j = br
	F = dJ
	bu = br
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cw != 0 {
		goto dK
	}
	pF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pG = m.G12
	gC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if pF != pG {
		goto dL
	}
	if gC <= F {
		goto s
	}
	pH = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(pH+F<<2)))
	gD = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gD < 1073741824 {
		gF = gD
		dM = dK
		goto bs
	}
	cx = dK
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cx
	c = cx
	X = F + 1
dM:
	if D == 0 {
		goto ae
	}
	gW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gW {
		goto ae
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gX
	if gX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pQ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[66])))
	if c == gY {
		goto bu
	}
	pR = m.G5
	if c == pR {
		goto t
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pT = m.G11
	if pS != pT {
		goto dN
	}
	pU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pU != 1 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dO = bx & 32
	gZ = int32(uint32(bx)>>2) & 7
	if gZ == 1 {
		goto dO
	}
	if gZ != 2 {
		goto dP
	}
	if dO == 0 {
		goto dQ
	}
	if bx&64 != 0 {
		goto dR
	}
	g0 = 28
dS:
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(c+g0))))
	by = pV
u:
	if by != 45 {
		goto t
	}
bu:
	p5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[67])))
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if g7 == 0 {
		goto dT
	}
	p7 = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, d, g6)
	a = m.M
	Y = p7
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Y
	p9 = m.G1
	g8 = 0
	g9 = 213
	if Y != 0 {
		goto dV
	}
	k = g8
	p = p9 + 2254
	q = g9
	r = e
	s = g
	t = h
	u = c
	v = f
	w = j
	x = l
	goto a
dy:
	pc = m.Env.PyObject_GetAttr(m, d, f4)
	a = m.M
	ao = pc
	goto dz
dA:
	pe = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[68])))
	pf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(pf)+76))
	if f8 == 0 {
		goto dW
	}
	pg = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, d, f7, ao)
	a = m.M
	f9 = pg
dX:
	pi = m.G1
	ga = 0
	if ga <= f9 {
		goto dY
	}
	N = ga
	O = pi + 2254
	P = f6
	goto b
dW:
	ph = m.Env.PyObject_SetAttr(m, d, f7, ao)
	a = m.M
	f9 = ph
	goto dX
dY:
	gb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gb {
		goto bv
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gc
	if gc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bv:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[70])))
	bo = Fn3581(m, pk, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	if bo == 0 {
		N = dF
		O = dG + 2254
		P = 207
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gd {
		goto bw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ge
	if ge != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gf {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gf + 1
dZ:
	gg = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	gh = 0
	bp = m.Env.PyObject_VectorcallMethod(m, pm, b+144, int32(-2147483646), gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bp
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gi {
		goto bx
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gj
	if gj != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pn = m.G1
	if bp == 0 {
		N = gh
		O = pn + 2254
		P = 208
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gk {
		goto by
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gl
	if gl != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto ad
dC:
	ps = m.G1
	gm = 0
	gn = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if gm <= gn {
		gp = gn
		goto dD
	}
	N = gm
	O = ps + 2254
	P = 209
	goto b
dE:
	cv = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cv
	pt = m.G1
	if cv == 0 {
		N = 0
		O = pt + 2254
		P = 209
		goto b
	}
	pu = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[66])))
	gq = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < gq {
		gr = dH
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = gq + 1
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[66])))
	gr = pw
d0:
	px = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(px))) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gs {
		goto bz
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gt
	if gt != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	l = cv
	goto dF
dH:
	dI = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dI
	pA = m.G1
	if dI != 0 {
		goto d1
	}
	gz = pA + 2254
d2:
	gA = 0
	k = 0
	p = gz
	q = 211
	r = e
	s = g
	t = h
	u = gA
	v = f
	w = gA
	x = l
	goto a
d1:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(pC)+112))
	if gy != 0 {
		cw = gy
		dJ = -1
		goto br
	}
	gz = pB + 2254
	goto d2
dI:
	bq = pE
	goto dJ
g:
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	if az == aE {
		goto af
	}
	kn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kn {
		goto af
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ko
	if ko != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
af:
	if aA == 0 {
		goto ag
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kp {
		goto ag
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kq
	if kq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cZ == 0 {
		goto ah
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kr {
		goto ah
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ks
	if ks != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ah:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kt
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c0 == kt {
		goto ai
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < ku {
		goto ai
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kv
	if kv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ai:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kw
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if c1 == kw {
		goto aj
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kx {
		goto aj
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ky
	if ky != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aj:
	kz = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(kz)))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(kz))) = rY
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eh
	if ac == eh {
		goto d3
	}
	rZ = m.G5
	if ac != rZ {
		goto d4
	}
d3:
	if ac == 0 {
		goto ak
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kA {
		goto ak
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kB
	if kB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kE = 0
	ek = kE
	el = kE
	em = eh
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = el
	Fn3576(m, a0, b+216, b+212, b+208)
	a = m.M
	r0 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[66])))
	if c == kF {
		bY = ek
		bZ = el
		kW = em
		goto bA
	}
	r1 = m.G5
	if c == r1 {
		goto d6
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r3 = m.G11
	if r2 != r3 {
		goto d7
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r4 != 1 {
		goto d8
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	en = bV & 32
	kG = int32(uint32(bV)>>2) & 7
	if kG == 1 {
		goto d9
	}
	if kG != 2 {
		goto ea
	}
	if en == 0 {
		goto eb
	}
	if bV&64 != 0 {
		goto ec
	}
	kH = 28
ed:
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+kH))))
	bW = r5
v:
	if bW == 45 {
		kL = 2
		goto ee
	}
d8:
	kL = 3
ee:
	kN = base.B2i32(3 == kL)
ef:
	if kN == 0 {
		goto bB
	}
d6:
	kO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kO + 1
eg:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kP
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	kQ = m.Env.PyObject_VectorcallMethod(m, sf, b+128, int32(-2147483647), kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kR {
		bX = kQ
		goto eh
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kS
	if kS != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ei:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bX = sg
eh:
	if bX != 0 {
		goto ej
	}
	kT = 228
ek:
	sh = *(*int32)(unsafe.Add(a, uint32(b)+192))
	si = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn3577(m, a0, sh, si, sj)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn3562(m, sk)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aF
	sl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn3562(m, sl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aF
	sm = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn3562(m, sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aF
	sn = m.G1
	k = aF
	p = sn + 2254
	q = kT
	r = e
	s = g
	t = h
	u = c
	v = f
	w = i
	x = l
	goto a
el:
	az = 0
	bT = bR
	aA = bS
	goto g
s:
	gH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gH {
		goto bC
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gI
	if gI != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bC:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gJ
	if bt == gJ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	gK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gK {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gK + 1
em:
	pM = m.G1
	bv = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if bv != 0 {
		goto en
	}
	gV = pM + 2254
eo:
	k = 0
	p = gV
	q = 230
	r = e
	s = g
	t = h
	u = D
	v = f
	w = j
	x = l
	goto a
dK:
	dN = m.T0[cw].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dN
	if dN != 0 {
		c = dN
		X = F
		goto dM
	}
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto s
	}
	pI = m.G1
	pJ = m.G30
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = Fn3629(m, gG, pK)
	a = m.M
	if pL != 0 {
		goto ep
	}
	k = 0
	p = pI + 2254
	q = 211
	r = e
	s = g
	t = h
	u = D
	v = f
	w = j
	x = l
	goto a
bs:
	*(*int32)(unsafe.Add(a, uint32(dM))) = gF + 1
	cx = dM
	goto bt
dL:
	if gC <= F {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ap+F<<2+16)))
	gE = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gE {
		cx = dL
		goto bt
	}
	gF = gE
	dM = dL
	goto bs
ep:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bD:
	gR = m.G5
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < gS {
		gU = gR
		goto eq
	}
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(gT))) = gS + 1
	gU = gT
eq:
	n6 = gU
	cf = e
	cg = g
	ch = h
	ci = D
	cj = f
	ck = j
	cl = l
	goto cN
en:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	bw = m.Env.PyObject_VectorcallMethod(m, pO, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bw
	gL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gL {
		goto bE
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gM
	if gM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gN {
		goto bF
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gO
	if gO != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bF:
	pP = m.G1
	if bw == 0 {
		gV = pP + 2254
		goto eo
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gP {
		goto bG
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gQ
	if gQ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto bD
h:
	goto el
i:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	rF = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[66])))
	if c == j8 {
		D = c
		j = i
		F = X
		goto c
	}
	rG = m.G5
	if c == rG {
		goto al
	}
	rH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rI = m.G11
	if rH != rI {
		goto er
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rJ != 1 {
		goto al
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eg = bO & 32
	j9 = int32(uint32(bO)>>2) & 7
	if j9 == 1 {
		goto es
	}
	if j9 != 2 {
		goto et
	}
	if eg == 0 {
		goto eu
	}
	if bO&64 != 0 {
		goto ev
	}
	ka = 28
ew:
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(c+ka))))
	bP = rK
w:
	if bP == 45 {
		D = c
		j = i
		F = X
		goto c
	}
al:
	kg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kg {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kg + 1
ex:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kh
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	ki = m.Env.PyObject_VectorcallMethod(m, rV, b+128, int32(-2147483647), kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kj {
		bQ = ki
		goto ey
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kk
	if kk != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ez:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bQ = rW
ey:
	rX = m.G1
	if bQ != 0 {
		goto eA
	}
	k = 0
	p = rX + 2254
	q = 228
	r = e
	s = g
	t = h
	u = c
	v = f
	w = i
	x = l
	goto a
bH:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	goto i
bI:
	rv = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[68])))
	rw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if jO == 0 {
		goto eB
	}
	rx = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, d, jN)
	a = m.M
	ab = rx
eC:
	ee = 223
	ef = 0
	if ab == ef {
		bR = ee
		bS = ef
		goto h
	}
	rz = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[74])))
	rA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if jQ == 0 {
		goto eD
	}
	rB = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, ab, jP)
	a = m.M
	aY = rB
eE:
	if aY == 0 {
		az = ab
		bT = ee
		aA = ef
		goto g
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jR {
		goto bJ
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jS
	if jS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bJ:
	rD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	rE = m.G28
	if rD == rE {
		goto eF
	}
	bM = ay
	aZ = 0
	jX = b + 132
	jY = -2147483646
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	bN = Fn3581(m, bM, jX, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bN
	if aZ == 0 {
		goto am
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jZ {
		goto am
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j0
	if j0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < j1 {
		goto bK
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = j2
	if j2 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bK:
	j3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < j3 {
		goto bL
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = j4
	if j4 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bL:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	if bN == cY {
		az = cY
		bT = ee
		aA = cY
		goto g
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j5 {
		goto i
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = j6
	if j6 != 0 {
		goto i
	}
	j7 = bN
	goto bH
j:
	jG = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	cV = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = bK
	if cV == 0 {
		goto an
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < jH {
		goto an
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = jI
	if jI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
an:
	if aw == 0 {
		goto ao
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jJ {
		goto ao
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jK
	if jK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	bL = 0
	if ax == bL {
		k = bL
		p = au
		q = av
		r = e
		s = g
		t = h
		u = c
		v = f
		w = j
		x = l
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jL {
		k = bL
		p = au
		q = av
		r = e
		s = g
		t = h
		u = c
		v = f
		w = j
		x = l
		goto a
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jM
	if jM != 0 {
		k = bL
		p = au
		q = av
		r = e
		s = g
		t = h
		u = c
		v = f
		w = j
		x = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	k = bL
	p = au
	q = av
	r = e
	s = g
	t = h
	u = c
	v = f
	w = j
	x = l
	goto a
x:
	qW = m.G1
	Fn3575(m, qW+40443, ar, as)
	a = m.M
	Fn3576(m, bz, b+200, b+204, b+196)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ig = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ig {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ig + 1
eH:
	qX = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[65])))
	qY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qY)+72))
	if ii == 0 {
		goto eI
	}
	qZ = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, d, ih)
	a = m.M
	y = qZ
eJ:
	if y == 0 {
		goto bM
	}
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ij + 1
eK:
	q1 = m.G1
	cI = m.Env.PyObject_Str(m, c)
	a = m.M
	if cI == 0 {
		goto bN
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[75])))
	q3 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	q4 = m.G11
	if q3 == q4 {
		H = cI
		goto eL
	}
	ik = Fn3670(m, cI, q2)
	a = m.M
	if ik == 0 {
		goto bN
	}
	H = ik
eL:
	q5 = m.G1
	cJ = m.Env.PyObject_Str(m, J)
	a = m.M
	if cJ != 0 {
		goto eM
	}
	G = y
	U = H
	V = 0
d:
	bI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aD
	if G == aD {
		goto y
	}
	jc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jc {
		goto y
	}
	ea = jc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ea
	if ea != 0 {
		je = ea
		goto eN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jd {
		goto y
	}
	je = jd
eN:
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jf
	if jf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	if U == 0 {
		goto ap
	}
	jg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jg {
		goto ap
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jh
	if jh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	if V == 0 {
		goto aq
	}
	ji = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ji {
		goto aq
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jj
	if jj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	jk = *(*int32)(unsafe.Add(a, uint32(bI)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(jk)))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(jk))) = rn
	if aa == 0 {
		goto eO
	}
	ro = m.G5
	if aa != ro {
		goto eP
	}
eO:
	jl = 0
	if aa == jl {
		goto ar
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jm {
		goto ar
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jn
	if jn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	jq = 0
	aU = jq
	aV = jq
	ed = jl
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aV
	Fn3576(m, bI, b+172, b+176, b+180)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jr {
		goto bO
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = js
	if js != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bO:
	jt = *(*int32)(unsafe.Add(a, uint32(bI)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = ed
	if cR == 0 {
		goto as
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ju {
		goto as
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jv
	if jv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
as:
	if aU == 0 {
		goto at
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jw {
		goto at
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jx
	if jx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
at:
	if aV == 0 {
		goto au
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jy {
		goto au
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jz
	if jz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
au:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cT == 0 {
		goto bP
	}
	rp = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if rp == aW {
		goto bP
	}
	rq = m.Env.PyException_SetTraceback(m, cT, aW)
	a = m.M
bP:
	cU = *(*int32)(unsafe.Add(a, uint32(bI)+88))
	*(*int32)(unsafe.Add(a, uint32(bI)+88)) = cT
	if cU == 0 {
		goto av
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < jA {
		goto av
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = jB
	if jB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
av:
	if cS == 0 {
		goto aw
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jC {
		goto aw
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jD
	if jD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aw:
	if aW == 0 {
		goto ax
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jE {
		goto ax
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jF
	if jF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ax:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(b)+216))
	rt = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ru = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bK = rt
	au = rr + 2254
	av = 218
	aw = ru
	ax = rs
	goto j
eR:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hM
	hN = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[76])))
	dZ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[77])))
	qH = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, qG, dZ, qH)
	a = m.M
	if bE == hM {
		goto eS
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hO {
		S = bE
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hO + 1
	S = bE
bQ:
	qL = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[68])))
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if hS == 0 {
		goto eT
	}
	qN = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, d, hR)
	a = m.M
	Z = qN
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Z
	d0 = 0
	d1 = 225
	if Z == d0 {
		az = d0
		bT = d1
		aA = S
		goto g
	}
	qP = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[74])))
	qQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if hU == 0 {
		goto eV
	}
	qR = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, Z, hT)
	a = m.M
	aS = qR
eW:
	if aS == 0 {
		az = d0
		bT = d1
		aA = S
		goto g
	}
	hV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hV {
		goto bR
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hW
	if hW != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bR:
	hX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hX {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hX + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq
	qT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	qU = m.G28
	if qT == qU {
		goto eY
	}
	h2 = -2147483645
	h3 = 0
	bF = S
	h4 = b + 128 | 4
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h3
	qV = Fn3581(m, bF, h4, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qV
	cG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cG == 0 {
		goto ay
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h5 {
		goto ay
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = h6
	if h6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h7 {
		goto bS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h8
	if h8 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bS:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	h9 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < h9 {
		goto bT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ia
	if ia != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ib {
		goto bU
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ic
	if ic != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bU:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cH != 0 {
		goto e0
	}
	bR = d1
	bS = 0
	goto h
e1:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto bV
	}
	qD = m.G17
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, hK, qE)
	a = m.M
	if qF != 0 {
		goto e2
	}
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hL
	bR = 223
	bS = hL
	goto h
e3:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dT
	cE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cE == dT {
		goto az
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hB {
		goto az
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hC
	if hC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	qr = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	qs = m.G55
	hE = 216
	if hD != 0 {
		goto e4
	}
	bK = bB
	au = qr + 2254
	av = hE
	aw = bC
	ax = aQ
	goto j
bW:
	if al == 0 {
		goto eR
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hy
	hz = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[76])))
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[78])))
	qq = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, qp, dS, qq)
	a = m.M
	if bD == hy {
		goto e1
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hA + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bD
	ay = bD
	goto bI
t:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	dP = qf
e6:
	aq = *(*int32)(unsafe.Add(a, uint32(dP)))
	if aq == 0 {
		goto e7
	}
	qg = m.G5
	if aq != qg {
		goto e8
	}
e7:
	hh = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if hh != 0 {
		dP = hh
		goto e6
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bA
	bB = bA
	bC = bA
	aQ = bA
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dQ = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qi
	cA = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[80])))
	dR = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[81])))
	if dR != qj {
		goto fa
	}
	hk = 24
fb:
	hl = *(*int32)(unsafe.Add(a, uint32(cA+hk)))
	if hl == 0 {
		goto bX
	}
	qm = m.T0[hl].(func(*base.Module, int32, int32, int32, int32) int32)(m, cA, gB, -2147483646, 0)
	a = m.M
	aR = qm
fc:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	qo = m.G1
	if aR == hm {
		goto e3
	}
	if j == 0 {
		goto aA
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hn {
		goto aA
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ho
	if ho != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hp
	cB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cB == hp {
		goto aB
	}
	hq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hq {
		goto aB
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hr
	if hr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aB:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hs
	cC = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cC == hs {
		goto aC
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ht {
		goto aC
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = hu
	if hu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aC:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hv
	cD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cD == hv {
		goto aD
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hw {
		goto aD
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = hx
	if hx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	i = aR
	goto bW
dN:
	g4 = 0
	p3 = m.Env.PyObject_RichCompare(m, c, gY, int32(2))
	a = m.M
	g5 = Fn3639(m, p3)
	a = m.M
	p4 = m.G1
	if g4 <= g5 {
		goto fd
	}
	k = g4
	p = p4 + 2254
	q = 212
	r = e
	s = g
	t = h
	u = c
	v = f
	w = j
	x = l
	goto a
dP:
	if dO == 0 {
		goto fe
	}
	if bx&64 != 0 {
		goto ff
	}
	g2 = 28
fg:
	g3 = c + g2
fh:
	p2 = *(*int32)(unsafe.Add(a, uint32(g3)))
	by = p2
	goto u
dQ:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(pZ))))
	by = p0
	goto u
dO:
	if dO == 0 {
		goto fi
	}
	if bx&64 != 0 {
		goto fj
	}
	g1 = 28
fk:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(c+g1))))
	by = pW
	goto u
dR:
	g0 = 20
	goto dS
fi:
	pX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(pX))))
	by = pY
	goto u
fj:
	g1 = 20
	goto fk
fe:
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g3 = p1
	goto fh
ff:
	g2 = 20
	goto fg
fd:
	if g5 == 0 {
		goto t
	}
	goto bu
dT:
	p8 = m.Env.PyObject_GetAttr(m, d, g6)
	a = m.M
	Y = p8
	goto dU
dV:
	qa = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[74])))
	qb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if hb == 0 {
		goto fl
	}
	qc = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, Y, ha)
	a = m.M
	cy = qc
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	qe = m.G1
	if cy != 0 {
		goto fn
	}
	k = g8
	p = qe + 2254
	q = g9
	r = e
	s = g
	t = h
	u = c
	v = f
	w = j
	x = l
	goto a
fl:
	qd = m.Env.PyObject_GetAttr(m, Y, ha)
	a = m.M
	cy = qd
	goto fm
fn:
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hc {
		goto bY
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hd
	if hd != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bY:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = he
	if j == he {
		goto aE
	}
	hf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hf {
		goto aE
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hg
	if hg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	i = cy
	goto bW
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aq
	hi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hi {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = hi + 1
fo:
	cz = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cz
	hj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hj {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = hj + 1
fp:
	qh = m.Env.PyException_GetTraceback(m, aq)
	a = m.M
	bB = aq
	bC = cz
	aQ = qh
	goto e9
bX:
	qn = m.Env.PyObject_VectorcallDict(m, cA, gB, int32(-2147483646), int32(0))
	a = m.M
	aR = qn
	goto fc
fa:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+85)))
	if qk&8 == 0 {
		goto bX
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dR)+28))
	hk = ql
	goto fb
e4:
	if aR != 0 {
		goto fq
	}
	ar = 216
fr:
	if aR != 0 {
		goto fs
	}
	as = qo + 2254
ft:
	aC = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	at = *(*int32)(unsafe.Add(a, uint32(qs)))
	if aC == at {
		goto x
	}
	qt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(qt)+84))
	if hF&67108864 == 0 {
		goto fu
	}
	qu = Fn3583(m, aC, at)
	a = m.M
	dX = qu
bZ:
	if dX != 0 {
		goto x
	}
	bK = bB
	au = as
	av = ar
	aw = bC
	ax = aQ
	goto j
fq:
	ar = bu
	goto fr
fs:
	as = bs
	goto ft
fu:
	qv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+84))
	if -1 < qw {
		goto z
	}
	if -1 < hF {
		goto z
	}
	qx = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if qx&1073741824 == 0 {
		goto z
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if qy&64 == 0 {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+172))
	if dU == 0 {
		goto fv
	}
	qz = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if 1 <= hG {
		goto fw
	}
	bK = bB
	au = qz + 2254
	av = hE
	aw = bC
	ax = aQ
	goto j
z:
	qC = m.Env.PyErr_GivenExceptionMatches(m, aC, at)
	a = m.M
	dX = qC
	goto bZ
fv:
	dW = aC
fx:
	if dW == 0 {
		goto fy
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(dW)+128))
	if hJ == at {
		goto x
	}
	dW = hJ
	goto fx
fw:
	dV = dU + 16
	hH = hG
fz:
	qA = *(*int32)(unsafe.Add(a, uint32(dV)))
	if qA == at {
		goto x
	}
	hI = hH + -1
	if hI != 0 {
		dV = dV + 4
		hH = hI
		goto fz
	}
	bK = bB
	au = as
	av = ar
	aw = bC
	ax = aQ
	goto j
fy:
	qB = m.G20
	dX = base.B2i32(at == qB)
	goto bZ
bV:
	dY = Fn3589(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dY
	if dY != 0 {
		ay = dY
		goto bI
	}
	bR = 223
	bS = 0
	goto h
e2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
b0:
	bR = 225
	bS = 0
	goto h
eS:
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP == 0 {
		goto fA
	}
	qI = m.G17
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_GivenExceptionMatches(m, hP, qJ)
	a = m.M
	if qK == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fA:
	hQ = Fn3589(m, dZ)
	a = m.M
	if hQ == 0 {
		goto b0
	}
	S = hQ
	goto bQ
eT:
	qO = m.Env.PyObject_GetAttr(m, d, hR)
	a = m.M
	Z = qO
	goto eU
eV:
	qS = m.Env.PyObject_GetAttr(m, Z, hT)
	a = m.M
	aS = qS
	goto eW
eY:
	cF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cF
	d2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hY {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hY + 1
fB:
	hZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hZ {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hZ + 1
fC:
	h0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h0 {
		goto b1
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h1
	if h1 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b1:
	h2 = 4
	h3 = cF
	bF = d2
	h4 = b + 128
	goto eZ
e0:
	id = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < id {
		goto i
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ie
	if ie != 0 {
		goto i
	}
	j7 = cH
	goto bH
eI:
	q0 = m.Env.PyObject_GetAttr(m, d, ih)
	a = m.M
	y = q0
	goto eJ
bN:
	jb = 0
	G = y
	U = jb
	V = jb
	goto d
fD:
	iS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iS {
		goto b2
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iT
	if iT != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
b2:
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iU {
		goto b3
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	if iV != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b3:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	iW = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iW {
		goto b4
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iX
	if iX != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iY {
		goto b5
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iZ
	if iZ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b5:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cM == i0 {
		goto aF
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < i1 {
		goto aF
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = i2
	if i2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aF:
	i3 = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(i3)))
	rm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(i3))) = rm
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i4
	cO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cN == i4 {
		goto aG
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i5 {
		goto aG
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = i6
	if i6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aG:
	if cP == 0 {
		goto aH
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < i7 {
		goto aH
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = i8
	if i8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aH:
	cQ = 1
	if cO == 0 {
		bs = as
		D = c
		bt = cQ
		F = X
		bu = ar
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < i9 {
		bs = as
		D = c
		bt = cQ
		F = X
		bu = ar
		goto c
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ja
	if ja != 0 {
		bs = as
		D = c
		bt = cQ
		F = X
		bu = ar
		goto c
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bs = as
	D = c
	bt = cQ
	F = X
	bu = ar
	goto c
b6:
	iQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iQ {
		G = y
		U = H
		V = T
		goto d
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iR
	if iR != 0 {
		G = y
		U = H
		V = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	G = y
	U = H
	V = T
	goto d
b7:
	rj = m.G1
	rk = m.G32
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	m.Env.PyErr_SetString(m, rl, rj+45944)
	a = m.M
	goto b6
bM:
	d8 = 0
	G = d8
	U = d8
	V = d8
	goto d
eM:
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[75])))
	q7 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	q8 = m.G11
	if q7 == q8 {
		T = cJ
		goto b8
	}
	il = Fn3670(m, cJ, q6)
	a = m.M
	if il != 0 {
		T = il
		goto b8
	}
	G = y
	U = H
	V = 0
	goto d
b8:
	d4 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q9
	ra = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	im = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	rb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	in = rb + rc + 16
	io = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ip = 25
	iq = 31
	ir = 2
	is = 7
	it = io<<(uint(ip)%32)>>(uint(iq)%32) + int32(uint32(io)>>(uint(ir)%32))&is | (im<<(uint(ip)%32)>>(uint(iq)%32) + int32(uint32(im)>>(uint(ir)%32))&is)
	iu = 4
	if it < iu {
		goto fE
	}
	d5 = iu
fF:
	rd = *(*int32)(unsafe.Add(a, uint32(d4+333680+d5<<2)))
	K = m.Env.PyUnicode_New(m, in, rd)
	a = m.M
	if K == 0 {
		G = y
		U = H
		V = T
		goto d
	}
	cK = d5 >> 1
	iv = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if iv&32 == 0 {
		goto fG
	}
	if iv&64 != 0 {
		goto fH
	}
	iw = 28
fI:
	ix = K + iw
fJ:
	iy = int32(base.Ui32(int32(2147483647)) >> (uint(cK) % 32))
	if iy < in {
		goto b7
	}
	iz = 0
	aT = iz
	d6 = iz
fK:
	bG = *(*int32)(unsafe.Add(a, uint32(b+144+d6)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if bH == 0 {
		iE = aT
		goto fL
	}
	if iy-bH < aT {
		goto b7
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if d7&32 == 0 {
		goto fM
	}
	if d7&64 != 0 {
		goto fN
	}
	iA = 28
fO:
	iB = bG + iA
fP:
	if int32(uint32(d7)>>2)&7 != int32(1)<<(uint(cK)%32) {
		goto fQ
	}
	iC = bH << (uint(cK) % 32)
	if iC == 0 {
		goto b9
	}
	base.MemoryCopy(m, int32(int64(ix)+int64(aT<<(uint(cK)%32))), iB, iC)
b9:
	iE = bH + aT
fL:
	iF = d6 + 4
	if iF != 16 {
		aT = iE
		d6 = iF
		goto fK
	}
	iG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iG {
		goto ca
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iH
	if iH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ca:
	iI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iI {
		goto cb
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iJ
	if iJ != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	cL = m.Env.PyObject_VectorcallMethod(m, ri, b+128, int32(-2147483646), int32(0))
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iK {
		goto cc
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iL
	if iL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cc:
	iM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iM {
		goto cd
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iN
	if iN != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cd:
	iO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iO {
		goto ce
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iP
	if iP != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ce:
	if cL != 0 {
		goto fD
	}
	goto bM
fE:
	d5 = it
	goto fF
fG:
	re = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ix = re
	goto fJ
fH:
	iw = 20
	goto fI
fM:
	rf = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	iB = rf
	goto fP
fN:
	iA = 20
	goto fO
fQ:
	iD = 0
	rg = m.Env.PyUnicode_CopyCharacters(m, K, aT, bG, iD, bH)
	a = m.M
	if rg < iD {
		goto b6
	}
	goto b9
eP:
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < jo {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = jo + 1
fR:
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if bJ != 0 {
		goto fS
	}
	ec = 0
cf:
	aU = eb
	aV = ec
	ed = aa
	goto eQ
fS:
	jp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jp {
		ec = bJ
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jp + 1
	ec = bJ
	goto cf
eB:
	ry = m.Env.PyObject_GetAttr(m, d, jN)
	a = m.M
	ab = ry
	goto eC
eD:
	rC = m.Env.PyObject_GetAttr(m, ab, jP)
	a = m.M
	aY = rC
	goto eE
eF:
	cW = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jT {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = jT + 1
fT:
	jU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jU {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = jU + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cX
	jV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jV {
		goto cg
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jW
	if jW != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cg:
	bM = cX
	aZ = cW
	jX = b + 128
	jY = 3
	goto eG
er:
	ke = 0
	rS = m.Env.PyObject_RichCompare(m, c, j8, int32(3))
	a = m.M
	kf = Fn3639(m, rS)
	a = m.M
	rT = m.G1
	if ke <= kf {
		goto fV
	}
	k = ke
	p = rT + 2254
	q = 227
	r = e
	s = g
	t = h
	u = c
	v = f
	w = i
	x = l
	goto a
et:
	if eg == 0 {
		goto fW
	}
	if bO&64 != 0 {
		goto fX
	}
	kc = 28
fY:
	kd = c + kc
fZ:
	rR = *(*int32)(unsafe.Add(a, uint32(kd)))
	bP = rR
	goto w
eu:
	rO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(rO))))
	bP = rP
	goto w
es:
	if eg == 0 {
		goto f0
	}
	if bO&64 != 0 {
		goto f1
	}
	kb = 28
f2:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(c+kb))))
	bP = rL
	goto w
ev:
	ka = 20
	goto ew
f0:
	rM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(rM))))
	bP = rN
	goto w
f1:
	kb = 20
	goto f2
fW:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kd = rQ
	goto fZ
fX:
	kc = 20
	goto fY
fV:
	if kf == 0 {
		D = c
		j = i
		F = X
		goto c
	}
	goto al
eA:
	kl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kl {
		goto ch
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = km
	if km != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	D = c
	j = i
	F = X
	goto c
d4:
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < kC {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = kC + 1
f3:
	bU = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bU != 0 {
		goto f4
	}
	ej = 0
ci:
	ek = ei
	el = ej
	em = ac
	goto d5
f4:
	kD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kD {
		ej = bU
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD + 1
	ej = bU
	goto ci
bA:
	kX = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	c2 = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kW
	if c2 == 0 {
		goto aI
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kY {
		goto aI
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = kZ
	if kZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aI:
	if bY == 0 {
		goto aJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < k0 {
		goto aJ
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = k1
	if k1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aJ:
	if bZ == 0 {
		goto aK
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < k2 {
		goto aK
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = k3
	if k3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aK:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c4 == 0 {
		goto cj
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if sr == a1 {
		goto cj
	}
	ss = m.Env.PyException_SetTraceback(m, c4, a1)
	a = m.M
cj:
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = c4
	if c5 == 0 {
		goto aL
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < k4 {
		goto aL
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = k5
	if k5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aL:
	if c3 == 0 {
		goto aM
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < k6 {
		goto aM
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = k7
	if k7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aM:
	if a1 == 0 {
		goto aN
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < k8 {
		goto aN
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = k9
	if k9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aN:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aG
	st = m.G1
	k = aG
	p = st + 2254
	q = bT
	r = e
	s = g
	t = h
	u = c
	v = f
	w = i
	x = l
	goto a
bB:
	so = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bY = sp
	bZ = sq
	kW = so
	goto bA
ej:
	kU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kU {
		goto ck
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kV
	if kV != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	goto bB
d7:
	sd = m.Env.PyObject_RichCompare(m, c, kF, int32(3))
	a = m.M
	kM = Fn3639(m, sd)
	a = m.M
	if 0 <= kM {
		kN = kM
		goto ef
	}
	kT = 227
	goto ek
ea:
	if en == 0 {
		goto f5
	}
	if bV&64 != 0 {
		goto f6
	}
	kJ = 28
f7:
	kK = c + kJ
f8:
	sc = *(*int32)(unsafe.Add(a, uint32(kK)))
	bW = sc
	goto v
eb:
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(r9))))
	bW = sa
	goto v
d9:
	if en == 0 {
		goto f9
	}
	if bV&64 != 0 {
		goto ga
	}
	kI = 28
gb:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+kI))))
	bW = r6
	goto v
ec:
	kH = 20
	goto ed
f9:
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(r7))))
	bW = r8
	goto v
ga:
	kI = 20
	goto gb
f5:
	sb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kK = sb
	goto f8
f6:
	kJ = 20
	goto f7
cl:
	if lQ != 0 {
		goto gc
	}
	lS = al
gd:
	al = lS
	g = n
	h = a4
	R = a2
	am = lR
	goto f
A:
	tb = m.G1
	lM = 204
	ae = m.Env.PyObject_RichCompare(m, n, c7, int32(2))
	a = m.M
	if ae != 0 {
		goto ge
	}
	lT = tb + 2254
	lU = lM
	goto dl
cm:
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s7 = m.G22
	if eB == s7 {
		c7 = aH
		c8 = aI
		goto A
	}
	s8 = m.G25
	if eB != s8 {
		goto gf
	}
	if n == aH {
		al = 1
		g = n
		h = a4
		R = a2
		am = aI
		goto f
	}
	c7 = aH
	c8 = aI
	goto A
aO:
	s5 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[85])))
	s6 = m.G5
	if lK != s6 {
		aH = lK
		aI = b2
		goto cm
	}
	lL = m.G5
	if n == lL {
		al = 1
		g = n
		h = a4
		R = a2
		am = b2
		goto f
	}
	c7 = lL
	c8 = b2
	goto A
cn:
	if lI != 0 {
		goto gg
	}
	lJ = am
gh:
	b2 = lJ
	goto aO
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	ez = m.G1
	if a3 != 0 {
		goto gj
	}
	lD = 21592
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez + lD
	sV = m.G35
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_Format(m, sW, ez+44210, b+64)
	a = m.M
	N = ew
	O = ez + 2254
	P = c6
	goto b
df:
	sF = m.G1
	c6 = 202
	L = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if L != 0 {
		goto gl
	}
	N = 0
	O = sF + 2254
	P = c6
	goto b
gm:
	es = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = es
	lk = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lk {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = lk + 1
gn:
	et = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = et
	ll = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ll {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = ll + 1
	goto bg
bf:
	if b0 < 3 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	lh = m.G1
	sx = m.G35
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_Format(m, sy, lh+102482, b+32)
	a = m.M
	lW = lh + 2254
	goto bo
de:
	lg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if lg == 2 {
		goto gm
	}
	b0 = lg
	goto bf
gp:
	sA = m.G1
	eq = 0
	li = 202
	if !(eq <= b0) {
		N = eq
		O = sA + 2254
		P = li
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	er = m.G1
	if b0 != 0 {
		goto gq
	}
	lj = 21592
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er + lj
	sB = m.G35
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_Format(m, sC, er+44210, b+48)
	a = m.M
	N = eq
	O = er + 2254
	P = li
	goto b
gq:
	lj = 102944
	goto gr
gl:
	lo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lo {
		goto co
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lp
	if lp != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
co:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eu
	sG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(sG)+112))
	a3 = m.T0[ev].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a3
	if a3 == eu {
		lr = eu
		goto gs
	}
	lq = m.T0[ev].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lq
	if lq != 0 {
		goto gt
	}
	lr = 1
gs:
	ls = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ls {
		goto cp
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lt
	if lt != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cp:
	sH = m.G1
	ew = 0
	sI = Fn3668(m)
	a = m.M
	if sI == ew {
		goto gi
	}
	N = ew
	O = sH + 2254
	P = c6
	goto b
gt:
	sJ = m.G1
	lu = 0
	sK = m.T0[ev].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	sL = Fn3669(m, sK)
	a = m.M
	if !(lu <= sL) {
		lX = L
		lY = sJ + 2254
		lZ = c6
		l0 = lu
		goto bn
	}
	lv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lv {
		n = a3
		goto Z
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lw
	if lw != 0 {
		n = a3
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = a3
	goto Z
dj:
	ey = 1
	sT = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[85])))
	sU = m.G5
	if lC == sU {
		al = ey
		g = n
		h = a4
		R = a2
		am = ey
		goto f
	}
	aH = lC
	aI = ey
	goto cm
di:
	ex = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sP = m.G22
	if ex == sP {
		goto ac
	}
	sQ = m.G25
	if ex != sQ {
		goto gu
	}
	if n != b1 {
		goto ac
	}
	b2 = 1
	goto aO
gu:
	sR = m.G11
	if ex != sR {
		goto ac
	}
	if n == b1 {
		b2 = 1
		goto aO
	}
	sS = m.Env.PyUnicode_Equal(m, n, b1)
	a = m.M
	lI = base.B2i32(sS != 0)
	goto cn
gj:
	lD = 102944
	goto gk
dk:
	sZ = m.G23
	if ad == sZ {
		goto cq
	}
	s0 = m.G24
	if ad == s0 {
		goto cq
	}
	s1 = m.G5
	if ad != s1 {
		goto gv
	}
cq:
	s2 = m.G23
	eA = base.B2i32(ad == s2)
gw:
	lF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lF {
		goto cr
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lG
	if lG != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cr:
	s4 = m.G1
	lH = 0
	if lH <= eA {
		lI = eA
		goto cn
	}
	eD = lH
	eE = s4 + 2254
	eF = lE
	goto bi
gv:
	s3 = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	eA = s3
	goto gw
gg:
	lJ = 1
	goto gh
gf:
	s9 = m.G11
	if eB != s9 {
		c7 = aH
		c8 = aI
		goto A
	}
	if n == aH {
		al = 1
		g = n
		h = a4
		R = a2
		am = aI
		goto f
	}
	ta = m.Env.PyUnicode_Equal(m, n, aH)
	a = m.M
	lQ = base.B2i32(ta != 0)
	lR = aI
	goto cl
ge:
	tc = m.G23
	if ae == tc {
		goto cs
	}
	td = m.G24
	if ae == td {
		goto cs
	}
	te = m.G5
	if ae != te {
		goto gx
	}
cs:
	tf = m.G23
	eC = base.B2i32(ae == tf)
gy:
	lN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lN {
		goto ct
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lO
	if lO != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ct:
	th = m.G1
	lP = 0
	if lP <= eC {
		lQ = eC
		lR = c8
		goto cl
	}
	eD = lP
	eE = th + 2254
	eF = lM
	goto bi
gx:
	tg = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	eC = tg
	goto gy
gc:
	lS = 1
	goto gd
cX:
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a6
	ma = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ma {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ma + 1
gz:
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a7
	if a7 == 0 {
		z = a6
		af = 0
		goto S
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mb {
		z = a6
		af = a7
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = mb + 1
	z = a6
	af = a7
	goto S
cY:
	tl = m.Env.PyObject_GetAttr(m, e, mc)
	a = m.M
	A = tl
	goto cZ
c0:
	if z == A {
		dc = 1
		goto B
	}
	tm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+84))
	if -1 < tn {
		goto aP
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if to&64 == 0 {
		goto aP
	}
	tp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	me = *(*int32)(unsafe.Add(a, uint32(tp)+84))
	if -1 < me {
		goto cu
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if tq&64 == 0 {
		goto cu
	}
	mf = 1
	if z == A {
		b3 = mf
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if eH == 0 {
		goto gA
	}
	mg = 0
	mh = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if mh < 1 {
		b3 = mg
		goto k
	}
	eI = eH + 16
	mi = mh
gB:
	tr = *(*int32)(unsafe.Add(a, uint32(eI)))
	if tr == A {
		goto gC
	}
	mj = mi + -1
	if mj == 0 {
		b3 = mg
		goto k
	}
	eI = eI + 4
	mi = mj
	goto gB
B:
	mt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mt {
		goto cv
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mu
	if mu != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cv:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mv
	if aB == mv {
		goto cw
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if tA == af {
		goto cw
	}
	tB = m.Env.PyException_SetTraceback(m, aB, af)
	a = m.M
cw:
	dd = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = aB
	if dd == 0 {
		goto aQ
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mw {
		goto aQ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mx
	if mx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aQ:
	if z == 0 {
		goto aR
	}
	my = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < my {
		goto aR
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mz
	if mz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aR:
	if af == 0 {
		goto aS
	}
	mA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mA {
		goto aS
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mB
	if mB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eR
	if dc != 0 {
		goto gD
	}
	bd = 192
	goto a6
aP:
	tz = m.Env.PyErr_GivenExceptionMatches(m, z, A)
	a = m.M
	dc = tz
	goto B
cu:
	if me&67108864 == 0 {
		goto aP
	}
	eK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 1 <= eK {
		goto gE
	}
	eQ = 0
cx:
	dc = eQ
	goto B
cy:
	dc = ml
	goto B
k:
	ml = b3
	goto cy
gA:
	eJ = z
gF:
	if eJ == 0 {
		goto gG
	}
	mk = *(*int32)(unsafe.Add(a, uint32(eJ)+128))
	if mk != A {
		eJ = mk
		goto gF
	}
	b3 = mf
	goto k
gC:
	ml = 1
	goto cy
gG:
	ts = m.G20
	b3 = base.B2i32(A == ts)
	goto k
gE:
	eL = A + 16
	mm = eK
gH:
	tt = *(*int32)(unsafe.Add(a, uint32(eL)))
	if z == tt {
		goto gI
	}
	mn = mm + -1
	if mn != 0 {
		eL = eL + 4
		mm = mn
		goto gH
	}
	eM = 0
gJ:
	a8 = *(*int32)(unsafe.Add(a, uint32(A+16+eM<<2)))
	tu = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+84))
	if -1 < tv {
		goto l
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if tw&64 == 0 {
		goto l
	}
	db = 1
	if z == a8 {
		b4 = db
		goto m
	}
	eN = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if eN == 0 {
		goto gK
	}
	mo = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	if mo < 1 {
		goto l
	}
	eO = eN + 16
	mp = mo
gL:
	tx = *(*int32)(unsafe.Add(a, uint32(eO)))
	if tx == a8 {
		b4 = db
		goto m
	}
	mq = mp + -1
	if mq == 0 {
		goto l
	}
	eO = eO + 4
	mp = mq
	goto gL
gI:
	eQ = 1
	goto cx
m:
	eQ = b4
	goto cx
gM:
	b4 = 0
	goto m
l:
	ms = eM + 1
	if ms != eK {
		eM = ms
		goto gJ
	}
	goto gM
gK:
	eP = z
gN:
	if eP == 0 {
		goto gO
	}
	mr = *(*int32)(unsafe.Add(a, uint32(eP)+128))
	if mr != a8 {
		eP = mr
		goto gN
	}
	b4 = db
	goto m
gO:
	ty = m.G20
	if a8 == ty {
		b4 = db
		goto m
	}
	goto l
gD:
	mC = m.G1
	Fn3575(m, mC+40443, 192, mC+2254)
	a = m.M
	Fn3576(m, ai, b+196, b+204, b+220)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mD {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = mD + 1
gP:
	tC = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[65])))
	tD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if mF == 0 {
		goto gQ
	}
	tE = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, d, mE)
	a = m.M
	ag = tE
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ag
	mG = 194
	if ag != 0 {
		goto gS
	}
	W = 0
	aJ = mG
e:
	ca = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aK
	if W == aK {
		goto aT
	}
	np = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < np {
		goto aT
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = nq
	if nq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aT:
	nr = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(nr)))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(nr))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dj
	if ah == dj {
		goto gT
	}
	tY = m.G5
	if ah != tY {
		goto gU
	}
gT:
	if ah == 0 {
		goto aU
	}
	ns = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ns {
		goto aU
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nt
	if nt != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	nw = 0
	a9 = nw
	ba = nw
	eV = dj
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	Fn3576(m, ca, b+192, b+188, b+184)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nx {
		goto cz
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ny
	if ny != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cz:
	nz = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = eV
	if dk == 0 {
		goto aV
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < nA {
		goto aV
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nB
	if nB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aV:
	if a9 == 0 {
		goto aW
	}
	nC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nC {
		goto aW
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nD
	if nD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aW:
	if ba == 0 {
		goto aX
	}
	nE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nE {
		goto aX
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nF
	if nF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dm == 0 {
		goto cA
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	if tZ == bb {
		goto cA
	}
	t0 = m.Env.PyException_SetTraceback(m, dm, bb)
	a = m.M
cA:
	dn = *(*int32)(unsafe.Add(a, uint32(ca)+88))
	*(*int32)(unsafe.Add(a, uint32(ca)+88)) = dm
	if dn == 0 {
		goto aY
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nG {
		goto aY
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nH
	if nH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aY:
	if dl == 0 {
		goto aZ
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nI {
		goto aZ
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nJ
	if nJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aZ:
	if bb == 0 {
		goto a0
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nK {
		goto a0
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nL
	if nL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a0:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bc
	bd = aJ
	goto a6
gQ:
	tF = m.Env.PyObject_GetAttr(m, d, mE)
	a = m.M
	ag = tF
	goto gR
gS:
	tG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[68])))
	tH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(tH)+76))
	if mI == 0 {
		goto gW
	}
	tI = m.T0[mI].(func(*base.Module, int32, int32, int32) int32)(m, d, mH, ag)
	a = m.M
	mJ = tI
gX:
	if mJ < 0 {
		W = ag
		aJ = mG
		goto e
	}
	mK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mK {
		goto cB
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mL
	if mL != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mM
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[70])))
	b5 = Fn3581(m, tL, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	if b5 != 0 {
		goto gY
	}
	W = mM
	aJ = 195
	goto e
gW:
	tJ = m.Env.PyObject_SetAttr(m, d, mH, ag)
	a = m.M
	mJ = tJ
	goto gX
gY:
	mN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mN {
		goto cC
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = mO
	if mO != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cC:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mP
	mQ = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tM
	tN = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[70])))
	b6 = Fn3581(m, tN, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b6
	if b6 == 0 {
		W = mP
		aJ = 196
		goto e
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mR {
		goto cD
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mS
	if mS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cD:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mT
	mU = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[70])))
	b7 = Fn3581(m, tP, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b7
	if b7 == 0 {
		W = mT
		aJ = 197
		goto e
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mV {
		goto cE
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mW
	if mW != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cE:
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mX
	mY = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[70])))
	b8 = Fn3581(m, tR, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b8
	if b8 == 0 {
		W = mX
		aJ = 198
		goto e
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mZ {
		goto cF
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = m0
	if m0 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cF:
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
gZ:
	m2 = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tS
	tT = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	m3 = 0
	b9 = m.Env.PyObject_VectorcallMethod(m, tT, b+144, int32(-2147483646), m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b9
	m4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m4 {
		goto cG
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m5
	if m5 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cG:
	if b9 == 0 {
		W = m3
		aJ = 199
		goto e
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < m6 {
		goto cH
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = m7
	if m7 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	m8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < m8 {
		goto cI
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = m9
	if m9 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cI:
	de = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if de == 0 {
		goto a1
	}
	na = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < na {
		goto a1
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nb
	if nb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	nc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nc {
		goto cJ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = nd
	if nd != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cJ:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ne
	df = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if df == ne {
		goto a2
	}
	nf = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nf {
		goto a2
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ng
	if ng != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
a2:
	nh = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(nh)))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(nh))) = tU
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ni
	dh = *(*int32)(unsafe.Add(a, uint32(b)+208))
	di = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dg == ni {
		goto a3
	}
	nj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nj {
		goto a3
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nk
	if nk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
a3:
	if di == 0 {
		goto a4
	}
	nl = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nl {
		goto a4
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nm
	if nm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
a4:
	if dh == 0 {
		goto a5
	}
	nn = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nn {
		goto a5
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = no
	if no != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a5:
	eS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS + 12390
	tV = m.G43
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_Format(m, tW, eS+7274, b)
	a = m.M
	cc = 0
	cd = eS + 2254
	ce = 202
	goto o
gU:
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < nu {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = nu + 1
g0:
	cb = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if cb != 0 {
		goto g1
	}
	eU = 0
cK:
	a9 = eT
	ba = eU
	eV = ah
	goto gV
g1:
	nv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nv {
		eU = cb
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = nv + 1
	eU = cb
	goto cK
c1:
	t3 = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(dp)))
	if !(nR <= 1073741823) {
		cc = dr
		cd = t3 + 2254
		ce = bd
		goto o
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = nS
	t4 = m.G1
	if nS != 0 {
		cc = dr
		cd = t4 + 2254
		ce = bd
		goto o
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	t5 = m.G1
	cc = dr
	cd = t5 + 2254
	ce = bd
	goto o
}
func Fn9250(m *base.Module) int32 {
	a := m.M
	var us, b, jU, ut, hu, uu, dA, jV, jW, uv, uw, ux, jX, ay, uy, jY int32
	var uz, jZ, uA, uB, N, j0, j1, j2, uC, dB, uD, uE, hv, uF, uG, uH int32
	var j3, az, uI, uJ, uK, uL, uM, hw, j4, j5, j6, uN, dC, j7, j8, hx int32
	var uO, uP, ae, j9, ka, uQ, uR, O, kb, kc, uS, uT, uU, uV, kd, ke int32
	var uW, hy, uX, dD, kf, kg, uY, uZ, u0, kh, aA, u1, ki, u2, kj, u3 int32
	var u4, P, kk, kl, u5, dE, u6, u7, hz, u8, u9, va, km, aB, vb, vc int32
	var vd, ve, vf, hA, kn, ko, kp, vg, dF, kq, kr, ks, vh, hB, vi, dG int32
	var kt, ku, vj, vk, vl, kv, br, vm, vn, kw, kx, ky, kz, vo, hC, vp int32
	var dH, kA, kB, vq, vr, vs, kC, aC, vt, kD, vu, kE, vv, vw, dI, kF int32
	var kG, kH, vx, hD, vy, dJ, kI, kJ, vz, vA, vB, kK, aD, vC, kL, vD int32
	var kM, vE, vF, bs, kN, kO, kP, vG, vH, kQ, kR, kS, kT, vI, fk, vJ int32
	var am, kU, kV, vK, vL, vM, kW, aE, vN, kX, vO, kY, vP, vQ, aF, af int32
	var kZ, k0, k1, vR, vS, k2, vT, vU, vV, ag, an, k3, k4, k5, k6, vW int32
	var vX, k7, j, k8, hE, k9, la, lb, lc, vY, vZ, ld, le, fl, lf, v0 int32
	var hF, fm, lg, v1, lh, hG, li, lj, dK, v2, v3, v4, v5, hH, lk, ll int32
	var lm, v6, v7, v8, fn, ln, fo, lo, hI, lp, lq, lr, ls, hJ, dL, dM int32
	var dN, lt, lu, Q, lv, lw, v9, wa, fp, cw, lx, wb, cx, wc, dO, ly int32
	var wd, we, aQ, lz, lA, lB, lC, lD, lE, dP, dQ, dR, lF, lG, lH, lI int32
	var lJ, wf, wg, wh, lK, aG, wi, lL, wj, lM, wk, wl, aH, ao, lN, lO int32
	var wm, wn, hK, hL, lP, lQ, lR, lS, lT, dS, cy, lU, lV, i, lW, lX int32
	var lY, lZ, l0, wo, wp, l1, l2, fq, l3, wq, hM, fr, l4, wr, hN, fs int32
	var l5, ws, hO, ft, l6, wt, l7, hP, l8, l9, dT, wu, wv, ww, wx, hQ int32
	var ma, mb, mc, wy, wz, wA, fu, md, fv, me, fw, mf, fx, mg, hR, mh int32
	var mi, mj, mk, ml, mm, hS, dU, dV, dW, dX, dY, mn, mo, B, mp, mq int32
	var wB, wC, cz, bt, fy, wD, hT, aR, mr, wE, bu, wF, cA, wG, dZ, ms int32
	var wH, wI, cB, mt, mu, mv, mw, mx, my, mz, mA, ap, I, aq, ar, J int32
	var mB, hU, wJ, wK, aS, wL, mC, wM, mD, wN, wO, bv, bw, mE, mF, mG int32
	var wP, wQ, cC, cD, mH, mI, mJ, mK, wR, mL, wS, mM, wT, wU, bx, mN int32
	var wV, wW, aI, cE, mO, mP, mQ, mR, wX, mS, wY, mT, wZ, w0, by, mU int32
	var w1, w2, mV, cF, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, cG int32
	var cH, d0, d1, cI, m7, m8, m9, w3, w4, w5, w6, w7, na, d, f, c int32
	var e, g, h, fz, w8, w9, nb, xa, xb, aT, xc, nc, xd, nd, xe, xf int32
	var bz, ne, nf, ng, nh, xg, xh, ni, nj, nk, xi, hV, nl, xj, xk, K int32
	var nm, nn, no, xl, xm, aU, xn, xo, hW, hX, np, nq, nr, ns, d2, hY int32
	var nt, nu, xp, xq, W, nv, nw, nx, ny, nz, v, nA, cJ, nB, xr, xs int32
	var xt, nC, nD, xu, xv, xw, nE, nF, xx, xy, xz, nG, nH, xA, xB, xC int32
	var nI, nJ, xD, xE, xF, hZ, xG, nK, xH, fA, nL, nM, nN, nO, ah, d3 int32
	var xI, xJ, nP, cK, xK, nQ, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU int32
	var xV, fB, nR, nS, nT, xW, xX, cL, nU, xY, xZ, nV, nW, nX, h0, cM int32
	var nY, x0, x1, nZ, n0, n1, x2, h1, n2, x3, x4, L, n3, n4, h2, ai int32
	var x5, x6, n5, n6, n7, x7, h3, fC, n8, aV, n9, x8, x9, R, oa, ob int32
	var h4, ya, oc, od, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, fD int32
	var ym, h5, fE, oe, S, of, og, oh, yn, yo, yp, yq, yr, ys, yt, T int32
	var h6, yu, oi, oj, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, fF int32
	var yG, fG, h7, ok, as, yH, yI, ol, yJ, yK, om, on, oo, op, oq, at int32
	var h8, or, os, ot, ou, ov, ow, X, ox, oy, yL, yM, yN, oz, oA, yO int32
	var yP, yQ, yR, yS, aW, yT, oB, yU, oC, yV, yW, bA, oD, oE, oF, oG int32
	var U, oH, oI, oJ, h9, yX, oK, oL, yY, yZ, y0, y1, y2, y3, y4, y5 int32
	var y6, y7, y8, fH, y9, fI, ia, oM, aX, za, zb, cN, oN, oO, oP, fJ int32
	var oQ, oR, oS, fK, oT, aJ, oU, ib, oV, oW, zc, zd, cO, oX, ze, zf int32
	var oY, oZ, o0, o1, zg, zh, cP, zi, zj, z, d4, o2, o3, o4, zk, zl int32
	var d5, d6, o5, o6, ic, id, o7, o8, bB, d7, fL, fM, o9, pa, pb, pc int32
	var pd, ie, pe, pf, zm, zn, cQ, pg, zo, zp, ph, pi, pj, zq, ig, pk int32
	var zr, zs, aK, pl, pm, ih, zt, zu, Y, pn, po, zv, pp, zw, aj, pq int32
	var pr, zx, zy, C, zz, zA, zB, zC, ps, pt, pu, ii, pv, pw, zD, zE int32
	var cR, px, zF, zG, py, pz, pA, zH, zI, aY, zJ, pB, zK, pC, zL, zM int32
	var bC, pD, pE, pF, zN, zO, pG, pH, pI, zP, zQ, aZ, zR, zS, ij, ik int32
	var pJ, pK, pL, pM, d8, il, pN, pO, a0, pP, pQ, zT, pR, zU, pS, zV int32
	var zW, bD, pT, pU, pV, zX, zY, aL, pW, pX, pY, pZ, zZ, z0, a1, z1 int32
	var p0, z2, p1, z3, z4, a2, cS, p2, p3, p4, p5, z5, z6, a3, z7, p6 int32
	var z8, p7, z9, Aa, aM, p8, p9, Ab, qa, Ac, qb, Ad, Ae, d9, qc, qd int32
	var qe, qf, ak, im, Af, Ag, A, qg, Ah, Ai, a4, Aj, Ak, in, io, qh int32
	var qi, qj, qk, ea, ql, qm, ip, eb, qn, qo, Al, Am, qp, k, qq, qr int32
	var fN, qs, An, Ao, qt, qu, fO, qv, Ap, iq, fP, qw, Aq, qx, ir, qy int32
	var qz, ec, Ar, As, At, Au, is, qA, qB, qC, Av, Aw, Ax, fQ, qD, fR int32
	var qE, it, qF, qG, qH, iu, qI, ed, ee, ef, qJ, qK, V, qL, qM, Ay int32
	var Az, fS, cT, qN, AA, cU, AB, eg, qO, AC, AD, qP, qQ, qR, qS, qT int32
	var qU, bE, bF, bG, qV, qW, qX, qY, qZ, fT, q0, a5, a6, a7, AE, AF int32
	var AG, AH, AI, iv, iw, ix, q1, q2, AJ, AK, AL, AM, AN, bH, bI, bJ int32
	var bK, fU, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg int32
	var rh, ri, rj, iy, AO, AP, fV, rk, rl, rm, fW, eh, ei, ej, ek, el int32
	var em, en, eo, ep, rn, ro, rp, rq, rr, iz, eq, rs, rt, ru, rv, rw int32
	var rx, er, iA, es, ry, rz, rA, rB, rC, rD, fX, et, au, iB, AQ, rE int32
	var AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, fY, iC, iD, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, aN, A2, A3, rN, A4, A5, rO, rP, rQ, rR int32
	var rS, iE, iF, rT, rU, rV, rW, bL, rX, rY, rZ, r0, fZ, r1, r2, r3 int32
	var eu, w, x, D, E, F, G, H, y, a8, r4, r5, r6, A6, iG, A7 int32
	var A8, ev, r7, r8, A9, iH, Ba, Bb, cV, r9, sa, Bc, Bd, iI, sb, sc int32
	var iJ, sd, se, sf, sg, sh, si, sj, sk, sl, sm, a9, ba, bb, bc, bd int32
	var ew, iK, iL, iM, iN, iO, iP, iQ, sn, so, sp, sq, f0, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, sr, i5, i6, i7, ss, st, Be int32
	var Bf, Bg, Bh, Bi, gf, gg, gh, gi, gj, l, su, sv, sw, Bj, i8, Bk int32
	var ex, sx, sy, Bl, Bm, Bn, sz, aO, Bo, sA, Bp, sB, Bq, Br, i9, Z int32
	var sC, sD, av, aw, gk, sE, aa, sF, sG, ab, ac, ad, al, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, sH, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, sI, sJ, ja, jb int32
	var jc, jd, aP, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var ey, b0, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, sX, sY int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, sZ, s0, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, s1, s2, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, s3, eX int32
	var s4, ax, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti int32
	var tj, tk, tl, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, tm, tn, eY, eZ, e0, hh, e1, e2, e3, e4, e5, e6, ch int32
	var e7, e8, e9, fa, to, tp, tq, jr, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, tr, ts, ci, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, tt, tu, tv, dl, js, jt, dm, n, o, p, q int32
	var r, s, t, u, fb, fc, fd, fe, ff, fg, fh, fi, fj, tw, tx, ty int32
	var tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, t3, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, t4, t5, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh int32
	var ui, uj, uk, ul, um, un, uo, up, uq, ur, cv int32
	_, _, _, _, _, _, _, _, _, _, _ = v5, v8, wx, wA, w7, yr, Au, Ax, AI, AN, Bi
	us = m.G0
	b = us - 224
	m.G0 = b
	jU = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[89])))
	hu = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[90])))
	uu = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, ut, hu, uu)
	a = m.M
	if dA == 0 {
		goto cJ
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jV {
		ay = dA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = jV + 1
	ay = dA
ap:
	uy = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[91])))
	uz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(uz)+72))
	if jZ == 0 {
		goto cK
	}
	uA = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, ay, jY)
	a = m.M
	N = uA
cL:
	j0 = 0
	if N != 0 {
		goto cM
	}
	jb = ay
	jc = j0
	jd = 671
aq:
	aP = 0
	sK = aP
	sL = jb
	sM = aP
	sN = jc
	sO = jd
	sP = aP
	sQ = aP
	sR = aP
	sS = aP
	sT = aP
	sU = aP
	sV = aP
cN:
	sW = 0
	ey = sK
	b0 = sL
	ez = sM
	eA = sN
	eB = sO
	eC = sW
	eD = sW
	eE = sP
	eF = sQ
	eG = sR
	eH = sS
	eI = sT
	eJ = sU
	eK = sV
o:
	sX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sX {
		goto ar
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = sY
	if sY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ar:
	je = ey
	jf = eA
	jg = eB
	jh = eC
	ji = eK
	jj = eD
	jk = ez
	jl = eE
	jm = eF
	jn = eG
	jo = eH
	jp = eI
	jq = eJ
cO:
	if jh == 0 {
		eL = je
		eM = jf
		eN = jg
		eO = ji
		eP = jj
		eQ = jk
		eR = jl
		eS = jm
		eT = jn
		eU = jo
		eV = jp
		eW = jq
		goto A
	}
	gC = je
	gD = jf
	gE = jg
	gF = jh
	gG = ji
	gH = jj
	gI = jk
	gJ = jl
	gK = jm
	gL = jn
	gM = jo
	gN = jp
	gO = jq
cP:
	sZ = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < sZ {
		eL = gC
		eM = gD
		eN = gE
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gO
		goto A
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = s0
	if s0 != 0 {
		eL = gC
		eM = gD
		eN = gE
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gO
		goto A
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
	eL = gC
	eM = gD
	eN = gE
	eO = gG
	eP = gH
	eQ = gI
	eR = gJ
	eS = gK
	eT = gL
	eU = gM
	eV = gN
	eW = gO
A:
	if eP == 0 {
		cW = eL
		cX = eM
		cY = eN
		cZ = eO
		c0 = eQ
		c1 = eR
		c2 = eS
		c3 = eT
		c4 = eU
		c5 = eV
		c6 = eW
		goto p
	}
	gP = eL
	gQ = eM
	gR = eN
	gS = eO
	gT = eP
	gU = eQ
	gV = eR
	gW = eS
	gX = eT
	gY = eU
	gZ = eV
	g0 = eW
cQ:
	s1 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < s1 {
		cW = gP
		cX = gQ
		cY = gR
		cZ = gS
		c0 = gU
		c1 = gV
		c2 = gW
		c3 = gX
		c4 = gY
		c5 = gZ
		c6 = g0
		goto p
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = s2
	if s2 != 0 {
		cW = gP
		cX = gQ
		cY = gR
		cZ = gS
		c0 = gU
		c1 = gV
		c2 = gW
		c3 = gX
		c4 = gY
		c5 = gZ
		c6 = g0
		goto p
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	cW = gP
	cX = gQ
	cY = gR
	cZ = gS
	c0 = gU
	c1 = gV
	c2 = gW
	c3 = gX
	c4 = gY
	c5 = gZ
	c6 = g0
p:
	be = 0
	if cW == be {
		b1 = be
		b2 = be
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		b8 = c2
		b9 = c3
		ca = c4
		cb = c5
		cc = c6
		cd = be
		ce = be
		cf = be
		cg = be
		goto j
	}
	bf = cW
	bg = cX
	bh = cY
	bi = cZ
	bj = c0
	bk = c1
	bl = c2
	bm = c3
	bn = c4
	bo = c5
	bp = c6
	bq = be
k:
	s3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if s3 <= 1073741823 {
		goto cR
	}
	eX = 0
	b1 = eX
	b2 = eX
	b3 = bg
	b4 = bh
	b5 = bi
	b6 = bj
	b7 = bk
	b8 = bl
	b9 = bm
	ca = bn
	cb = bo
	cc = bp
	cd = eX
	ce = eX
	cf = eX
	cg = bq
j:
	if b5 == 0 {
		eY = b1
		eZ = b2
		e0 = b3
		hh = b4
		e1 = b6
		e2 = b7
		e3 = b8
		e4 = b9
		e5 = ca
		e6 = cb
		ch = cc
		e7 = cd
		e8 = ce
		e9 = cf
		fa = cg
		goto B
	}
	g1 = b1
	g2 = b2
	g3 = b3
	g4 = b4
	g5 = b5
	g6 = b6
	g7 = b7
	g8 = b8
	g9 = b9
	ha = ca
	hb = cb
	hc = cc
	hd = cd
	he = ce
	hf = cf
	hg = cg
cS:
	tm = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < tm {
		eY = g1
		eZ = g2
		e0 = g3
		hh = g4
		e1 = g6
		e2 = g7
		e3 = g8
		e4 = g9
		e5 = ha
		e6 = hb
		ch = hc
		e7 = hd
		e8 = he
		e9 = hf
		fa = hg
		goto B
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = tn
	if tn != 0 {
		eY = g1
		eZ = g2
		e0 = g3
		hh = g4
		e1 = g6
		e2 = g7
		e3 = g8
		e4 = g9
		e5 = ha
		e6 = hb
		ch = hc
		e7 = hd
		e8 = he
		e9 = hf
		fa = hg
		goto B
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	eY = g1
	eZ = g2
	e0 = g3
	hh = g4
	e1 = g6
	e2 = g7
	e3 = g8
	e4 = g9
	e5 = ha
	e6 = hb
	ch = hc
	e7 = hd
	e8 = he
	e9 = hf
	fa = hg
B:
	if ch == 0 {
		goto C
	}
	to = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < to {
		goto C
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = tp
	if tp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
C:
	tq = m.G1
	Fn9135(m, tq+40898, hh, tq+2760)
	a = m.M
	jr = 0
	if eZ == jr {
		ci = eY
		hi = e0
		hj = jr
		hk = e1
		hl = e2
		hm = e3
		hn = e4
		ho = e5
		hp = e6
		hq = e7
		hr = e8
		hs = e9
		ht = fa
		goto D
	}
	c7 = eY
	c8 = eZ
	c9 = e0
	da = jr
	db = e1
	dc = e2
	dd = e3
	de = e4
	df = e5
	dg = e6
	dh = e7
	di = e8
	dj = e9
	dk = fa
E:
	tr = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < tr {
		ci = c7
		hi = c9
		hj = da
		hk = db
		hl = dc
		hm = dd
		hn = de
		ho = df
		hp = dg
		hq = dh
		hr = di
		hs = dj
		ht = dk
		goto D
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ts
	if ts != 0 {
		ci = c7
		hi = c9
		hj = da
		hk = db
		hl = dc
		hm = dd
		hn = de
		ho = df
		hp = dg
		hq = dh
		hr = di
		hs = dj
		ht = dk
		goto D
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	ci = c7
	hi = c9
	hj = da
	hk = db
	hl = dc
	hm = dd
	hn = de
	ho = df
	hp = dg
	hq = dh
	hr = di
	hs = dj
	ht = dk
D:
	tt = 0
	if ci == tt {
		goto F
	}
	tu = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < tu {
		goto F
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = tv
	if tv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
F:
	jH = tt
	jI = hi
	jJ = hj
	jK = hk
	jL = hl
	jM = hm
	jN = hn
	jO = ho
	jP = hp
	jQ = hq
	jR = hr
	jS = hs
	jT = ht
cT:
	if jI == 0 {
		cj = jH
		ck = jJ
		cl = jK
		cm = jL
		cn = jM
		co = jN
		cp = jO
		cq = jP
		cr = jQ
		cs = jR
		ct = jS
		cu = jT
		goto G
	}
	dn = jH
	do = jI
	dp = jJ
	dq = jK
	dr = jL
	ds = jM
	dt = jN
	du = jO
	dv = jP
	dw = jQ
	dx = jR
	dy = jS
	dz = jT
H:
	t4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < t4 {
		cj = dn
		ck = dp
		cl = dq
		cm = dr
		cn = ds
		co = dt
		cp = du
		cq = dv
		cr = dw
		cs = dx
		ct = dy
		cu = dz
		goto G
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = t5
	if t5 != 0 {
		cj = dn
		ck = dp
		cl = dq
		cm = dr
		cn = ds
		co = dt
		cp = du
		cq = dv
		cr = dw
		cs = dx
		ct = dy
		cu = dz
		goto G
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	cj = dn
	ck = dp
	cl = dq
	cm = dr
	cn = ds
	co = dt
	cp = du
	cq = dv
	cr = dw
	cs = dx
	ct = dy
	cu = dz
G:
	if cl == 0 {
		goto I
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < t6 {
		goto I
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = t7
	if t7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
I:
	if cm == 0 {
		goto J
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < t8 {
		goto J
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = t9
	if t9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
J:
	if cn == 0 {
		goto K
	}
	ua = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ua {
		goto K
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ub
	if ub != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
K:
	if co == 0 {
		goto L
	}
	uc = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < uc {
		goto L
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ud
	if ud != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
L:
	if cp == 0 {
		goto M
	}
	ue = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ue {
		goto M
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uf
	if uf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if cu == 0 {
		goto N
	}
	ug = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ug {
		goto N
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = uh
	if uh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
N:
	if cj == 0 {
		goto O
	}
	ui = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ui {
		goto O
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uj
	if uj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
O:
	if cs == 0 {
		goto P
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uk {
		goto P
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ul
	if ul != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
P:
	if cr == 0 {
		goto Q
	}
	um = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < um {
		goto Q
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = un
	if un != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
Q:
	if ct == 0 {
		goto R
	}
	uo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < uo {
		goto R
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = up
	if up != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
R:
	if cq == 0 {
		cv = ck
		goto g
	}
	uq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < uq {
		cv = ck
		goto g
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ur
	if ur != 0 {
		cv = ck
		goto g
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	cv = ck
g:
	m.G0 = b + 224
	return cv
S:
	t3 = m.G1
	Fn9135(m, t3+40898, jv, t3+2760)
	a = m.M
	jH = ju
	jI = jw
	jJ = 0
	jK = jx
	jL = jy
	jM = jz
	jN = jA
	jO = jB
	jP = jC
	jQ = jD
	jR = jE
	jS = jF
	jT = jG
	goto cT
as:
	ju = tR
	jv = tS
	jw = tT
	jx = tU
	jy = tV
	jz = tW
	jA = tX
	jB = tY
	jC = 0
	jD = tZ
	jE = t0
	jF = t1
	jG = t2
	goto S
at:
	tR = tG
	tS = tH
	tT = tI
	tU = tJ
	tV = tK
	tW = tL
	tX = tM
	tY = tN
	tZ = tO
	t0 = tP
	t1 = 0
	t2 = tQ
	goto as
au:
	tG = tw
	tH = tx
	tI = ty
	tJ = tz
	tK = tA
	tL = tB
	tM = tC
	tN = tD
	tO = 0
	tP = tE
	tQ = tF
	goto at
l:
	tw = fb
	tx = fc
	ty = fd
	tz = fe
	tA = ff
	tB = fg
	tC = fh
	tD = fi
	tE = 0
	tF = fj
	goto au
a:
	fb = 0
	fc = n
	fd = o
	fe = p
	ff = q
	fg = r
	fh = s
	fi = t
	fj = u
	goto l
T:
	dm = 0
	n = js
	o = jt
	p = dm
	q = dm
	r = dm
	s = dm
	t = dm
	u = dm
	goto a
h:
	js = dl
	jt = 0
	goto T
av:
	dl = 671
	goto h
cJ:
	jW = m.Env.PyErr_Occurred(m)
	a = m.M
	if jW == 0 {
		goto cU
	}
	uv = m.G17
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = m.Env.PyErr_GivenExceptionMatches(m, jW, uw)
	a = m.M
	if ux == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	jX = Fn9137(m, hu)
	a = m.M
	if jX == 0 {
		goto av
	}
	ay = jX
	goto ap
cK:
	uB = m.Env.PyObject_GetAttr(m, ay, jY)
	a = m.M
	N = uB
	goto cL
aw:
	m.Env.X_Py_Dealloc(m, s5)
	a = m.M
	b1 = s6
	b2 = s7
	b3 = s8
	b4 = s9
	b5 = ta
	b6 = tb
	b7 = tc
	b8 = td
	b9 = te
	ca = tf
	cb = tg
	cc = th
	cd = ti
	ce = tj
	cf = tk
	cg = tl
	goto j
cM:
	j1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j1 {
		goto ax
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j2
	if j2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	uC = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[92])))
	uD = m.G5
	if dB != uD {
		goto cV
	}
	uE = m.G5
	if N != uE {
		goto q
	}
	dC = 1
r:
	j7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < j7 {
		goto ay
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = j8
	if j8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if dC == 0 {
		goto cW
	}
	hx = 0
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[93])))
	ae = Fn9120(m, uP, hx, hx)
	a = m.M
	if ae != 0 {
		goto cX
	}
	js = 672
	jt = hx
	goto T
az:
	sI = *(*int32)(unsafe.Add(a, uint32(gl)))
	if sI <= 1073741823 {
		goto cY
	}
	b1 = gm
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
	b6 = gs
	b7 = gt
	b8 = gu
	b9 = gv
	ca = gw
	cb = gx
	cc = 0
	cd = gy
	ce = gz
	cf = gA
	cg = gB
	goto j
f:
	sH = 0
	gl = bM
	gm = sH
	gn = sH
	gp = bN
	gq = bO
	gr = bP
	gs = bQ
	gt = bR
	gu = bS
	gv = bT
	gw = bU
	gx = bV
	gy = bW
	gz = bX
	gA = bY
	gB = bZ
	goto az
b:
	al = 0
	bM = ab
	bN = al
	bO = ac
	bP = ad
	bQ = al
	bR = al
	bS = al
	bT = al
	bU = al
	bV = al
	bW = al
	bX = al
	bY = al
	bZ = al
	goto f
aA:
	ab = sF
	ac = sG
	ad = 0
	goto b
cZ:
	uN = m.Env.PyUnicode_Equal(m, N, dB)
	a = m.M
	dC = base.B2i32(uN != 0)
	goto r
q:
	j3 = 671
	az = m.Env.PyObject_RichCompare(m, N, dB, int32(2))
	a = m.M
	if az == 0 {
		sF = N
		sG = j3
		goto aA
	}
	uI = m.G23
	if az == uI {
		goto aB
	}
	uJ = m.G24
	if az == uJ {
		goto aB
	}
	uK = m.G5
	if az != uK {
		goto c0
	}
aB:
	uL = m.G23
	hw = base.B2i32(az == uL)
c1:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto aC
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	j6 = 0
	if j6 <= hw {
		dC = hw
		goto r
	}
	ab = N
	ac = j3
	ad = j6
	goto b
cV:
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	uF = m.G22
	if hv == uF {
		goto q
	}
	uG = m.G25
	if hv != uG {
		goto c2
	}
	if N != dB {
		goto q
	}
	dC = 1
	goto r
c2:
	uH = m.G11
	if hv != uH {
		goto q
	}
	if N != dB {
		goto cZ
	}
	dC = 1
	goto r
c0:
	uM = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	hw = uM
	goto c1
s:
	sE = m.G1
	Fn9135(m, sE+40898, gk, sE+2760)
	a = m.M
	aa = 0
	c7 = O
	c8 = ae
	c9 = aa
	da = aa
	db = aa
	dc = aa
	dd = aa
	de = aa
	df = aa
	dg = aa
	dh = aa
	di = aa
	dj = aa
	dk = aa
	goto E
aD:
	if su == 0 {
		goto c3
	}
	sv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = sv + 1
c4:
	aw = 0
	c7 = O
	c8 = ae
	c9 = 0
	da = O
	db = aw
	dc = aw
	dd = aw
	de = aw
	df = aw
	dg = aw
	dh = aw
	di = aw
	dj = aw
	dk = aw
	goto E
cW:
	ke = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[89])))
	hy = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[90])))
	uX = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	dD = m.Env.X_PyDict_GetItem_KnownHash(m, uW, hy, uX)
	a = m.M
	if dD == 0 {
		goto c5
	}
	kf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < kf {
		aA = dD
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = kf + 1
	aA = dD
aE:
	u1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[91])))
	u2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if kj == 0 {
		goto c6
	}
	u3 = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, aA, ki)
	a = m.M
	P = u3
c7:
	if P != 0 {
		goto c8
	}
	jb = aA
	jc = j0
	jd = 678
	goto aq
cX:
	j9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j9 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = j9 + 1
c9:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ka
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	O = m.Env.PyObject_VectorcallMethod(m, uR, b+192, int32(-2147483647), ka)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kb {
		goto aF
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kc
	if kc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	if O == 0 {
		gk = 673
		goto s
	}
	uS = m.G23
	if O == uS {
		goto aG
	}
	uT = m.G24
	if O == uT {
		goto aG
	}
	uU = m.G5
	if O != uU {
		goto da
	}
aG:
	uV = m.G23
	su = base.B2i32(O == uV)
	goto aD
da:
	kd = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if 0 <= kd {
		su = kd
		goto aD
	}
	gk = 674
	goto s
t:
	dl = 678
	goto h
c5:
	kg = m.Env.PyErr_Occurred(m)
	a = m.M
	if kg == 0 {
		goto db
	}
	uY = m.G17
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	u0 = m.Env.PyErr_GivenExceptionMatches(m, kg, uZ)
	a = m.M
	if u0 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	kh = Fn9137(m, hy)
	a = m.M
	if kh == 0 {
		goto t
	}
	aA = kh
	goto aE
c6:
	u4 = m.Env.PyObject_GetAttr(m, aA, ki)
	a = m.M
	P = u4
	goto c7
c8:
	kk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kk {
		goto aH
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kl
	if kl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	u5 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[95])))
	u6 = m.G5
	if dE != u6 {
		goto dc
	}
	u7 = m.G5
	if P != u7 {
		goto u
	}
	dF = 0
v:
	kq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kq {
		goto aI
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kr
	if kr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	if dF != 0 {
		goto aJ
	}
	ks = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[89])))
	hB = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[90])))
	vi = *(*int32)(unsafe.Add(a, uint32(hB)+12))
	dG = m.Env.X_PyDict_GetItem_KnownHash(m, vh, hB, vi)
	a = m.M
	if dG == 0 {
		goto dd
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < kt {
		br = dG
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = kt + 1
	br = dG
aK:
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[96])))
	kw = m.Env.PyObject_HasAttrWithError(m, br, vn)
	a = m.M
	if kw != -1 {
		goto de
	}
	ab = br
	ac = 678
	ad = 0
	goto b
df:
	vg = m.Env.PyUnicode_Equal(m, P, dE)
	a = m.M
	dF = base.B2i32(vg == 0)
	goto v
u:
	km = 678
	aB = m.Env.PyObject_RichCompare(m, P, dE, int32(3))
	a = m.M
	if aB == 0 {
		sF = P
		sG = km
		goto aA
	}
	vb = m.G23
	if aB == vb {
		goto aL
	}
	vc = m.G24
	if aB == vc {
		goto aL
	}
	vd = m.G5
	if aB != vd {
		goto dg
	}
aL:
	ve = m.G23
	hA = base.B2i32(aB == ve)
dh:
	kn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kn {
		goto aM
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ko
	if ko != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aM:
	kp = 0
	if kp <= hA {
		dF = hA
		goto v
	}
	ab = P
	ac = km
	ad = kp
	goto b
dc:
	hz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u8 = m.G22
	if hz == u8 {
		goto u
	}
	u9 = m.G25
	if hz != u9 {
		goto di
	}
	if P != dE {
		goto u
	}
	dF = 0
	goto v
di:
	va = m.G11
	if hz != va {
		goto u
	}
	if P != dE {
		goto df
	}
	dF = 0
	goto v
dg:
	vf = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	hA = vf
	goto dh
aN:
	dl = 680
	goto h
dj:
	kH = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[89])))
	hD = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[90])))
	vy = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	dJ = m.Env.X_PyDict_GetItem_KnownHash(m, vx, hD, vy)
	a = m.M
	if dJ == 0 {
		goto dk
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < kI {
		aD = dJ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = kI + 1
	aD = dJ
aO:
	vC = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[97])))
	vD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if kM == 0 {
		goto dl
	}
	vE = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, aD, kL)
	a = m.M
	bs = vE
dm:
	if bs != 0 {
		goto dn
	}
	jb = aD
	jc = 0
	jd = 683
	goto aq
aJ:
	kz = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[89])))
	hC = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[98])))
	vp = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	dH = m.Env.X_PyDict_GetItem_KnownHash(m, vo, hC, vp)
	a = m.M
	if dH == 0 {
		goto do
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kA {
		aC = dH
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = kA + 1
	aC = dH
aP:
	vt = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[99])))
	vu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if kE == 0 {
		goto dp
	}
	vv = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, aC, kD)
	a = m.M
	dI = vv
dq:
	if dI != 0 {
		goto dr
	}
	ab = aC
	ac = 680
	ad = 0
	goto b
dd:
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto ds
	}
	vj = m.G17
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_GivenExceptionMatches(m, ku, vk)
	a = m.M
	if vl == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	kv = Fn9137(m, hB)
	a = m.M
	if kv == 0 {
		goto t
	}
	br = kv
	goto aK
de:
	kx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kx {
		goto aQ
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ky
	if ky != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aQ:
	if kw != 0 {
		goto dj
	}
	goto aJ
do:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto dt
	}
	vq = m.G17
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	vs = m.Env.PyErr_GivenExceptionMatches(m, kB, vr)
	a = m.M
	if vs == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	kC = Fn9137(m, hC)
	a = m.M
	if kC == 0 {
		goto aN
	}
	aC = kC
	goto aP
dp:
	vw = m.Env.PyObject_GetAttr(m, aC, kD)
	a = m.M
	dI = vw
	goto dq
dr:
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		cv = dI
		goto g
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		cv = dI
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cv = dI
	goto g
aR:
	dl = 683
	goto h
dk:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ == 0 {
		goto du
	}
	vz = m.G17
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = m.Env.PyErr_GivenExceptionMatches(m, kJ, vA)
	a = m.M
	if vB == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	kK = Fn9137(m, hD)
	a = m.M
	if kK == 0 {
		goto aR
	}
	aD = kK
	goto aO
dl:
	vF = m.Env.PyObject_GetAttr(m, aD, kL)
	a = m.M
	bs = vF
	goto dm
dn:
	kN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kN {
		goto aS
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kO
	if kO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aS:
	kP = 0
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[100])))
	kQ = m.Env.PySequence_Contains(m, bs, vH)
	a = m.M
	if !(kP <= kQ) {
		ab = bs
		ac = 683
		ad = kP
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kR {
		goto aT
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kS
	if kS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aT:
	kT = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[89])))
	fk = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[90])))
	vJ = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, vI, fk, vJ)
	a = m.M
	if kQ != 1 {
		goto dv
	}
	if am == 0 {
		goto dw
	}
	kU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kU {
		aE = am
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = kU + 1
	aE = am
aU:
	vN = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[97])))
	vO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if kY == 0 {
		goto dx
	}
	vP = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, aE, kX)
	a = m.M
	aF = vP
dy:
	if aF != 0 {
		goto dz
	}
	af = 0
	gC = af
	gD = af
	gE = 684
	gF = aE
	gG = af
	gH = af
	gI = af
	gJ = af
	gK = af
	gL = af
	gM = af
	gN = af
	gO = af
	goto cP
aV:
	dl = 684
	goto h
U:
	l = 0
	if gg == l {
		je = gf
		jf = l
		jg = gh
		jh = gi
		ji = l
		jj = gj
		jk = l
		jl = l
		jm = l
		jn = l
		jo = l
		jp = l
		jq = l
		goto cO
	}
	ey = gf
	b0 = gg
	ez = l
	eA = l
	eB = gh
	eC = gi
	eD = gj
	eE = l
	eF = l
	eG = l
	eH = l
	eI = l
	eJ = l
	eK = l
	goto o
V:
	ss = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ss {
		goto aW
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = st
	if st != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aW:
	Be = Fn9212(m)
	a = m.M
	if Be != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i6
	Bf = m.G1
	Bg = m.G35
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	Bi = m.Env.PyErr_Format(m, Bh, Bf+44210, b+112)
	a = m.M
dA:
	gf = 0
	gg = i5
	gh = 684
	gi = cw
	gj = 0
	goto U
aX:
	fb = fz
	fc = 696
	fd = d
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = 0
	goto l
w:
	sr = 0
	g1 = sr
	g2 = sr
	g3 = f1
	g4 = f2
	g5 = f3
	g6 = f4
	g7 = f5
	g8 = f6
	g9 = f7
	ha = f8
	hb = f9
	hc = ga
	hd = gb
	he = gc
	hf = gd
	hg = ge
	goto cS
W:
	f1 = iS
	f2 = iR
	f3 = iT
	f4 = iU
	f5 = iV
	f6 = iW
	f7 = iX
	f8 = iY
	f9 = iZ
	ga = i0
	gb = i1
	gc = i2
	gd = i3
	ge = i4
	goto w
aY:
	f0 = 0
	iR = sn
	iS = d
	iT = so
	iU = f
	iV = c
	iW = e
	iX = g
	iY = h
	iZ = sp
	i0 = sq
	i1 = f0
	i2 = f0
	i3 = f0
	i4 = f0
	goto W
X:
	sn = iO
	so = iP
	sp = 0
	sq = iQ
	goto aY
Y:
	n = iL
	o = iK
	p = f
	q = c
	r = iN
	s = g
	t = h
	u = iM
	goto a
d:
	ew = 0
	f1 = a9
	f2 = ba
	f3 = bb
	f4 = f
	f5 = c
	f6 = bd
	f7 = g
	f8 = h
	f9 = ew
	ga = bc
	gb = ew
	gc = ew
	gd = ew
	ge = ew
	goto w
aZ:
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
	dn = 0
	do = se
	dp = sf
	dq = f
	dr = sg
	ds = sh
	dt = g
	du = h
	dv = si
	dw = sj
	dx = sk
	dy = sl
	dz = sm
	goto H
c:
	a8 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a8 == 0 {
		iJ = fz
		goto Z
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < r4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = r4 + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = w
	r5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < r5 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = r5 + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = y
	r6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < r6 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = r6 + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a8
	A6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A6
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iG
	A7 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[101])))
	ev = Fn9127(m, A8, b+184, -2147483646)
	a = m.M
	Fn9112(m, iG)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < r7 {
		goto a0
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = r8
	if r8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a0:
	if ev == 0 {
		iJ = iG
		goto Z
	}
	A9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A9
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iH
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	cV = Fn9127(m, Bb, b+184, -2147483646)
	a = m.M
	Fn9112(m, iH)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < r9 {
		goto a1
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = sa
	if sa != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
a1:
	if cV == 0 {
		iJ = iH
		goto Z
	}
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[103])))
	iI = m.Env.PyUnicode_Join(m, Bd, cV)
	a = m.M
	if iI != 0 {
		goto dE
	}
	bM = cV
	bN = w
	bO = 751
	bP = 0
	bQ = f
	bR = x
	bS = y
	bT = g
	bU = h
	bV = D
	bW = E
	bX = F
	bY = G
	bZ = H
	goto f
a2:
	eu = 0
	w = r1
	x = r2
	D = eu
	E = eu
	F = eu
	G = eu
	H = eu
	y = r3
	goto c
a3:
	fZ = 0
	dn = rY
	do = d
	dp = rZ
	dq = f
	dr = c
	ds = e
	dt = g
	du = h
	dv = fZ
	dw = fZ
	dx = fZ
	dy = fZ
	dz = r0
	goto H
aa:
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = A3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = au
	rN = *(*int32)(unsafe.Add(a, uint32(au)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
	A4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	rP = 25
	rQ = 31
	rR = 2
	rS = 7
	iE = Fn9129(m, b+192, 3, A4+A5+1, rO<<(uint(rP)%32)>>(uint(rQ)%32)+int32(uint32(rO)>>(uint(rR)%32))&rS|(rN<<(uint(rP)%32)>>(uint(rQ)%32)+int32(uint32(rN)>>(uint(rR)%32))&rS))
	a = m.M
	if iE != 0 {
		goto dF
	}
	iF = 0
	bf = au
	bg = d
	bh = 719
	bi = aN
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = iF
	bp = iF
	bq = iF
	goto k
a4:
	rM = 0
	bf = rI
	bg = d
	bh = rJ
	bi = rM
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = rK
	bp = rM
	bq = rL
	goto k
a5:
	rI = rF
	rJ = rG
	rK = 0
	rL = rH
	goto a4
ab:
	rF = iC
	rG = iD
	rH = 0
	goto a5
ac:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AQ = m.G11
	if iB != AQ {
		goto dG
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rE {
		aN = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rE + 1
	aN = c
	goto aa
a6:
	et = 0
	w = d
	x = c
	D = et
	E = et
	F = et
	G = et
	H = et
	y = e
	goto c
a7:
	fX = 0
	bM = rA
	bN = L
	bO = rB
	bP = rC
	bQ = f
	bR = c
	bS = e
	bT = g
	bU = h
	bV = rD
	bW = fX
	bX = fX
	bY = fX
	bZ = fX
	goto f
a8:
	rz = 0
	rA = ry
	rB = 723
	rC = rz
	rD = rz
	goto a7
ad:
	es = 0
	f1 = L
	f2 = 723
	f3 = iA
	f4 = f
	f5 = c
	f6 = e
	f7 = g
	f8 = h
	f9 = es
	ga = n9
	gb = es
	gc = es
	gd = es
	ge = es
	goto w
a9:
	er = 0
	bM = rt
	bN = ru
	bO = rv
	bP = rw
	bQ = f
	bR = c
	bS = rx
	bT = g
	bU = h
	bV = er
	bW = er
	bX = er
	bY = er
	bZ = er
	goto f
ba:
	rt = X
	ru = L
	rv = 727
	rw = rs
	rx = at
	goto a9
ae:
	eq = 0
	bM = iz
	bN = L
	bO = 728
	bP = eq
	bQ = f
	bR = c
	bS = at
	bT = g
	bU = h
	bV = eq
	bW = eq
	bX = eq
	bY = eq
	bZ = X
	goto f
bb:
	rI = rp
	rJ = rq
	rK = rr
	rL = 0
	goto a4
bc:
	tR = 0
	tS = rn
	tT = aK
	tU = f
	tV = c
	tW = e
	tX = g
	tY = h
	tZ = aj
	t0 = Y
	t1 = C
	t2 = ro
	goto as
m:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	w = eh
	x = ei
	D = ek
	E = el
	F = em
	G = en
	H = eo
	y = ep
	goto c
bd:
	if rh != 0 {
		goto dH
	}
	ri = 0
	w = aK
	x = c
	D = ri
	E = aj
	F = Y
	G = C
	H = ri
	y = e
	goto c
be:
	n = 742
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
bf:
	sn = 748
	so = A
	sp = A
	sq = 0
	goto aY
bg:
	bM = q3
	bN = q5
	bO = q4
	bP = q6
	bQ = q7
	bR = q8
	bS = q9
	bT = ra
	bU = rb
	bV = rc
	bW = rd
	bX = re
	bY = rf
	bZ = rg
	goto f
bh:
	fz = 0
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[104])))
	nb = Fn9124(m, d, w9)
	a = m.M
	if nb < fz {
		goto aX
	}
	if nb != 0 {
		goto bi
	}
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[98])))
	aT = Fn9123(m, xb)
	a = m.M
	if aT == 0 {
		goto aX
	}
	xc = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[99])))
	xd = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(xd)+72))
	if nd == 0 {
		goto dI
	}
	xe = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, aT, nc)
	a = m.M
	bz = xe
dJ:
	if bz != 0 {
		goto dK
	}
	ne = 0
	bH = aT
	bI = 696
	bJ = ne
	bK = ne
i:
	fU = 0
	q3 = bH
	q4 = bI
	q5 = d
	q6 = bJ
	q7 = f
	q8 = c
	q9 = e
	ra = g
	rb = h
	rc = bK
	rd = fU
	re = fU
	rf = fU
	rg = fU
	goto bg
bj:
	d = dQ
	f = dP
	c = dR
	e = na
	g = 0
	h = 0
	goto bh
dv:
	if am == 0 {
		goto dL
	}
	lI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lI {
		aG = am
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = lI + 1
	aG = am
bk:
	wi = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[96])))
	wj = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(wj)+72))
	if lM == 0 {
		goto dM
	}
	wk = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, aG, lL)
	a = m.M
	aH = wk
dN:
	if aH != 0 {
		goto dO
	}
	ao = 0
	sK = ao
	sL = aG
	sM = ao
	sN = ao
	sO = 688
	sP = ao
	sQ = ao
	sR = ao
	sS = ao
	sT = ao
	sU = ao
	sV = ao
	goto cN
dw:
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto dP
	}
	vK = m.G17
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = m.Env.PyErr_GivenExceptionMatches(m, kV, vL)
	a = m.M
	if vM == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	kW = Fn9137(m, fk)
	a = m.M
	if kW == 0 {
		goto aV
	}
	aE = kW
	goto aU
dx:
	vQ = m.Env.PyObject_GetAttr(m, aE, kX)
	a = m.M
	aF = vQ
	goto dy
dz:
	kZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kZ {
		goto bl
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k0
	if k0 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bl:
	k1 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	vR = m.G9
	vS = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[100])))
	if k1 == vR {
		goto dQ
	}
	vT = m.G33
	if k1 != vT {
		goto dR
	}
dQ:
	vU = Fn9125(m, aF, k2)
	a = m.M
	ag = vU
dS:
	if ag != 0 {
		goto dT
	}
	an = 0
	gP = an
	gQ = an
	gR = 684
	gS = an
	gT = aF
	gU = an
	gV = an
	gW = an
	gX = an
	gY = an
	gZ = an
	g0 = an
	goto cQ
dR:
	vV = m.Env.PyObject_GetItem(m, aF, k2)
	a = m.M
	ag = vV
	goto dS
dT:
	k3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k3 {
		goto bm
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k4
	if k4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bm:
	k5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k5 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = k5 + 1
dU:
	k6 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	k7 = 0
	j = m.Env.PyObject_VectorcallMethod(m, vX, b+192, int32(-2147483646), k7)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k8 {
		goto af
	}
	hE = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hE
	if hE != 0 {
		la = hE
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k9 {
		goto af
	}
	la = k9
dV:
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lb
	if lb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	if j == 0 {
		js = 684
		jt = k7
		goto T
	}
	lc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	vY = m.G29
	if lc == vY {
		goto dW
	}
	vZ = m.G12
	if lc != vZ {
		goto dX
	}
	ld = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ld != 3 {
		dK = ld
		goto bn
	}
	le = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lf {
		hF = le
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lf + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hF = v0
dY:
	fm = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lg {
		lh = hF
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lg + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lh = v1
dZ:
	hG = *(*int32)(unsafe.Add(a, uint32(lh)+8))
	li = *(*int32)(unsafe.Add(a, uint32(hG)))
	if li <= 1073741823 {
		lq = fm
		lr = li
		ls = fl
		hJ = hG
		goto bo
	}
	dL = fm
	dM = fl
	dN = hG
bp:
	lt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lt {
		dP = dL
		dQ = dM
		dR = dN
		goto x
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lu
	if lu == 0 {
		lB = j
		lC = dL
		lD = dM
		lE = dN
		goto bq
	}
	dP = dL
	dQ = dM
	dR = dN
x:
	lF = m.G5
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < lG {
		na = lF
		goto bj
	}
	lH = m.G5
	*(*int32)(unsafe.Add(a, uint32(lH))) = lG + 1
	na = lH
	goto bj
bq:
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
	dP = lC
	dQ = lD
	dR = lE
	goto x
d0:
	lv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lv {
		goto br
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lw
	if lw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
br:
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(wa)+112))
	cw = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cw != 0 {
		goto d1
	}
	lx = 0
	i5 = lx
	i6 = v9 + 21592
	i7 = lx
	goto V
bs:
	ab = j
	ac = 684
	ad = 0
	goto b
dX:
	Q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if Q != 0 {
		goto d0
	}
	goto bs
bo:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = lr + 1
	dL = lq
	dM = ls
	dN = hJ
	goto bp
d2:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < ln {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = ln + 1
d3:
	fo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	lo = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < lo {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = lo + 1
d4:
	hI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	lp = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741824 <= lp {
		dL = fo
		dM = fn
		dN = hI
		goto bp
	}
	lq = fo
	lr = lp
	ls = fn
	hJ = hI
	goto bo
bn:
	if dK < 4 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	v2 = m.G1
	v3 = m.G35
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+102482, b+80)
	a = m.M
	goto bs
dW:
	lj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lj == 3 {
		goto d2
	}
	dK = lj
	goto bn
d5:
	hH = 0
	lk = 684
	if dK < hH {
		ab = j
		ac = lk
		ad = hH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	ll = m.G1
	if dK == 1 {
		goto d6
	}
	lm = 21592
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ll + lm
	v6 = m.G35
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, ll+44210, b+96)
	a = m.M
	ab = j
	ac = lk
	ad = hH
	goto b
d6:
	lm = 102944
	goto d7
d1:
	wb = m.G1
	cx = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cx == 0 {
		i5 = 0
		i6 = wb + 102944
		i7 = 1
		goto V
	}
	wc = m.G1
	dO = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if dO == 0 {
		i5 = cx
		i6 = wc + 21592
		i7 = 2
		goto V
	}
	ly = 0
	wd = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	we = Fn9215(m, wd, 3)
	a = m.M
	if !(ly <= we) {
		aQ = 0
		ey = Q
		b0 = cx
		ez = aQ
		eA = ly
		eB = 684
		eC = cw
		eD = dO
		eE = aQ
		eF = aQ
		eG = aQ
		eH = aQ
		eI = aQ
		eJ = aQ
		eK = aQ
		goto o
	}
	lz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lz {
		dP = cx
		dQ = cw
		dR = dO
		goto x
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lA
	if lA != 0 {
		dP = cx
		dQ = cw
		dR = dO
		goto x
	}
	lB = Q
	lC = cx
	lD = cw
	lE = dO
	goto bq
ag:
	dl = 688
	goto h
dL:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ == 0 {
		goto d8
	}
	wf = m.G17
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	wh = m.Env.PyErr_GivenExceptionMatches(m, lJ, wg)
	a = m.M
	if wh == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	lK = Fn9137(m, fk)
	a = m.M
	if lK == 0 {
		goto ag
	}
	aG = lK
	goto bk
dM:
	wl = m.Env.PyObject_GetAttr(m, aG, lL)
	a = m.M
	aH = wl
	goto dN
dO:
	lN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lN {
		goto bt
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lO
	if lO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bt:
	wm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	wn = m.G28
	if wm == wn {
		goto d9
	}
	lT = b + 196
	dS = aH
	cy = 0
	lU = -2147483648
ea:
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	i = Fn9127(m, dS, lT, lU)
	a = m.M
	if cy == lV {
		goto ah
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lW {
		goto ah
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lX
	if lX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ah:
	lY = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lY {
		goto bu
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = lZ
	if lZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bu:
	if i == 0 {
		goto ag
	}
	l0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	wo = m.G29
	if l0 == wo {
		goto eb
	}
	wp = m.G12
	if l0 != wp {
		goto ec
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l1 != 5 {
		dT = l1
		goto bv
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < l3 {
		hM = l2
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = l3 + 1
	wq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hM = wq
ed:
	fr = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < l4 {
		hN = hM
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = l4 + 1
	wr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hN = wr
ee:
	fs = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < l5 {
		hO = hN
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = l5 + 1
	ws = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hO = ws
ef:
	ft = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	l6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < l6 {
		l7 = hO
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = l6 + 1
	wt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l7 = wt
eg:
	hP = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if l8 <= 1073741823 {
		mi = fs
		mj = l8
		mk = fq
		ml = fr
		mm = ft
		hS = hP
		goto bw
	}
	dU = fs
	dV = fq
	dW = fr
	dX = ft
	dY = hP
bx:
	mn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mn {
		ap = dU
		I = dV
		aq = dW
		ar = dX
		J = dY
		goto y
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mo
	if mo == 0 {
		mv = i
		mw = dU
		mx = dV
		my = dW
		mz = dX
		mA = dY
		goto by
	}
	ap = dU
	I = dV
	aq = dW
	ar = dX
	J = dY
y:
	mB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = mB + 1
eh:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[106])))
	aS = m.Env.PyObject_VectorcallMethod(m, wK, b+192, int32(-2147483647), hU)
	a = m.M
	Fn9112(m, I)
	a = m.M
	if aS != 0 {
		goto ei
	}
	m0 = 692
	m1 = I
	m2 = hU
ej:
	m3 = m0
	m4 = m1
	m5 = m2
	m6 = J
ek:
	n = m3
	o = m4
	p = m5
	q = m6
	r = ap
	s = aq
	t = ar
	u = 0
	goto a
d9:
	hK = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < lP {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = lP + 1
el:
	lQ = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < lQ {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = lQ + 1
em:
	lR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lR {
		goto bz
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lS
	if lS != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bz:
	lT = b + 192
	dS = hK
	cy = hL
	lU = 1
	goto ea
n:
	m7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < m7 {
		goto bA
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = m8
	if m8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	m9 = 688
	w3 = Fn9212(m)
	a = m.M
	if w3 != 0 {
		gf = cG
		gg = cH
		gh = m9
		gi = bt
		gj = cI
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	w4 = m.G1
	w5 = m.G35
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	w7 = m.Env.PyErr_Format(m, w6, w4+44210, b+160)
	a = m.M
	gf = cG
	gg = cH
	gh = m9
	gi = bt
	gj = cI
	goto U
by:
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
	ap = mw
	I = mx
	aq = my
	ar = mz
	J = mA
	goto y
en:
	mp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mp {
		goto bB
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mq
	if mq != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(wC)+112))
	bt = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if bt != 0 {
		goto eo
	}
	fy = 0
	cG = fy
	cH = fy
	d0 = fy
	d1 = wB + 21592
	cI = fy
	goto n
bC:
	ab = i
	ac = 688
	ad = 0
	goto b
ec:
	B = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if B != 0 {
		goto en
	}
	goto bC
bw:
	*(*int32)(unsafe.Add(a, uint32(hS))) = mj + 1
	dU = mi
	dV = mk
	dW = ml
	dX = mm
	dY = hS
	goto bx
ep:
	fu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	md = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < md {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = md + 1
eq:
	fv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	me = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < me {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = me + 1
er:
	fw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	mf = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mf {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = mf + 1
es:
	fx = *(*int32)(unsafe.Add(a, uint32(i)+28))
	mg = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mg {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = mg + 1
et:
	hR = *(*int32)(unsafe.Add(a, uint32(i)+32))
	mh = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741824 <= mh {
		dU = fw
		dV = fu
		dW = fv
		dX = fx
		dY = hR
		goto bx
	}
	mi = fw
	mj = mh
	mk = fu
	ml = fv
	mm = fx
	hS = hR
	goto bw
bv:
	if dT < 6 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 5
	wu = m.G1
	wv = m.G35
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_Format(m, ww, wu+102482, b+128)
	a = m.M
	goto bC
eb:
	l9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l9 == 5 {
		goto ep
	}
	dT = l9
	goto bv
eu:
	hQ = 0
	ma = 688
	if dT < hQ {
		ab = i
		ac = ma
		ad = hQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dT
	mb = m.G1
	if dT == 1 {
		goto ev
	}
	mc = 21592
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mb + mc
	wy = m.G35
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_Format(m, wz, mb+44210, b+144)
	a = m.M
	ab = i
	ac = ma
	ad = hQ
	goto b
ev:
	mc = 102944
	goto ew
eo:
	wD = m.G1
	hT = 0
	aR = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if aR == 0 {
		mr = 0
		cG = hT
		cH = mr
		d0 = 1
		d1 = wD + 102944
		cI = mr
		goto n
	}
	wE = m.G1
	bu = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if bu == 0 {
		cG = hT
		cH = 0
		d0 = 2
		d1 = wE + 21592
		cI = aR
		goto n
	}
	wF = m.G1
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cA == 0 {
		cG = hT
		cH = bu
		d0 = 3
		d1 = wF + 21592
		cI = aR
		goto n
	}
	wG = m.G1
	dZ = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if dZ == 0 {
		cG = cA
		cH = bu
		d0 = 4
		d1 = wG + 21592
		cI = aR
		goto n
	}
	ms = 0
	wH = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	wI = Fn9215(m, wH, 5)
	a = m.M
	if !(ms <= wI) {
		cB = 0
		ey = cA
		b0 = bu
		ez = cB
		eA = ms
		eB = 688
		eC = bt
		eD = aR
		eE = cB
		eF = cB
		eG = cB
		eH = cB
		eI = cB
		eJ = B
		eK = dZ
		goto o
	}
	mt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mt {
		ap = bu
		I = bt
		aq = aR
		ar = cA
		J = dZ
		goto y
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mu
	if mu != 0 {
		ap = bu
		I = bt
		aq = aR
		ar = cA
		J = dZ
		goto y
	}
	mv = B
	mw = bu
	mx = bt
	my = aR
	mz = cA
	mA = dZ
	goto by
ei:
	wL = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[107])))
	wM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(wM)+72))
	if mD == 0 {
		goto ex
	}
	wN = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, aS, mC)
	a = m.M
	bv = wN
ey:
	if bv != 0 {
		goto ez
	}
	bw = 0
	q3 = aS
	q4 = 692
	q5 = I
	q6 = bw
	q7 = bw
	q8 = J
	q9 = ap
	ra = aq
	rb = ar
	rc = bw
	rd = bw
	re = bw
	rf = bw
	rg = bw
	goto bg
ex:
	wO = m.Env.PyObject_GetAttr(m, aS, mC)
	a = m.M
	bv = wO
	goto ey
ez:
	mE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mE {
		goto bD
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mF
	if mF != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bD:
	mG = 0
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[108])))
	cC = Fn9187(m, bv, wQ, mG)
	a = m.M
	if cC == 0 {
		cD = 0
		iR = 692
		iS = I
		iT = bv
		iU = cD
		iV = J
		iW = ap
		iX = aq
		iY = ar
		iZ = cD
		i0 = mG
		i1 = cD
		i2 = cD
		i3 = cD
		i4 = cD
		goto W
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mH {
		goto bE
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mI
	if mI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bE:
	mJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mJ {
		goto bF
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mK
	if mK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bF:
	wR = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[107])))
	wS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if mM == 0 {
		goto eA
	}
	wT = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, J, mL)
	a = m.M
	bx = wT
eB:
	if bx != 0 {
		goto eC
	}
	m0 = 693
	m1 = cC
	m2 = 0
	goto ej
eA:
	wU = m.Env.PyObject_GetAttr(m, J, mL)
	a = m.M
	bx = wU
	goto eB
eC:
	mN = 0
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[109])))
	aI = Fn9187(m, bx, wW, mN)
	a = m.M
	if aI == 0 {
		cE = 0
		bM = bx
		bN = cC
		bO = 693
		bP = mN
		bQ = cE
		bR = J
		bS = ap
		bT = aq
		bU = ar
		bV = cE
		bW = cE
		bX = cE
		bY = cE
		bZ = cE
		goto f
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mO {
		goto bG
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mP
	if mP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	mQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mQ {
		goto bH
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mR
	if mR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bH:
	wX = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[107])))
	wY = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if mT == 0 {
		goto eD
	}
	wZ = m.T0[mT].(func(*base.Module, int32, int32) int32)(m, aI, mS)
	a = m.M
	by = wZ
eE:
	if by != 0 {
		goto eF
	}
	m3 = 694
	m4 = cC
	m5 = 0
	m6 = aI
	goto ek
eD:
	w0 = m.Env.PyObject_GetAttr(m, aI, mS)
	a = m.M
	by = w0
	goto eE
eF:
	mU = 0
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[110])))
	mV = Fn9187(m, by, w2, mU)
	a = m.M
	if mV == 0 {
		cF = 0
		f1 = cC
		f2 = 694
		f3 = by
		f4 = cF
		f5 = aI
		f6 = ap
		f7 = aq
		f8 = ar
		f9 = cF
		ga = mU
		gb = cF
		gc = cF
		gd = cF
		ge = cF
		goto w
	}
	mW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mW {
		goto bI
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mX
	if mX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bI:
	mY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mY {
		goto bJ
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mZ
	if mZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bJ:
	d = cC
	f = 0
	c = mV
	e = ap
	g = aq
	h = ar
	goto bh
eG:
	d3 = 0
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[111])))
	nP = Fn9124(m, d, xJ)
	a = m.M
	if d3 <= nP {
		goto eH
	}
	n = 715
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
bi:
	xi = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[104])))
	nl = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < nl {
		K = hV
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = nl + 1
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[104])))
	K = xk
eI:
	nm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nm {
		goto bK
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nn
	if nn != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bK:
	no = 698
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[112])))
	aU = Fn9123(m, xm)
	a = m.M
	if aU != 0 {
		goto eJ
	}
	fb = fz
	fc = no
	fd = K
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = 0
	goto l
dI:
	xf = m.Env.PyObject_GetAttr(m, aT, nc)
	a = m.M
	bz = xf
	goto dJ
dK:
	nf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nf {
		goto bL
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ng
	if ng != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bL:
	nh = 0
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[104])))
	ni = Fn9124(m, bz, xh)
	a = m.M
	if !(nh <= ni) {
		iO = 696
		iP = bz
		iQ = nh
		goto X
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nj {
		goto bM
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nk
	if nk != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bM:
	if ni == 0 {
		goto eG
	}
	goto bi
eJ:
	xn = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	xo = m.G28
	if xn == xo {
		goto eK
	}
	d2 = aU
	hY = 0
	nt = b + 196
	nu = -2147483647
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hY
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xq
	W = Fn9127(m, d2, nt, nu)
	a = m.M
	Fn9112(m, hY)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nv {
		goto bN
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = nw
	if nw != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bN:
	nx = 0
	if W != 0 {
		goto eM
	}
	n = no
	o = K
	p = f
	q = c
	r = e
	s = g
	t = h
	u = nx
	goto a
eK:
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	np = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < np {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = np + 1
eN:
	nq = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < nq {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = nq + 1
eO:
	nr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nr {
		goto bO
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ns
	if ns != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bO:
	d2 = hW
	hY = hX
	nt = b + 192
	nu = 2
	goto eL
eM:
	ny = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ny {
		goto bP
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nz
	if nz != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bP:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		iK = K
		iL = 708
		iM = nx
		iN = W
		goto Y
	}
	nA = 0
	cJ = 708
	nB = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[114])))
	xs = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[115])))
	xt = m.Env.PyDict_SetItem(m, v, xr, xs)
	a = m.M
	if xt < nA {
		a9 = K
		ba = cJ
		bb = v
		bc = nA
		bd = W
		goto d
	}
	nC = 0
	nD = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[116])))
	xv = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[117])))
	xw = m.Env.PyDict_SetItem(m, v, xu, xv)
	a = m.M
	if xw < nC {
		a9 = K
		ba = cJ
		bb = v
		bc = nC
		bd = W
		goto d
	}
	nE = 0
	nF = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[118])))
	xy = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[117])))
	xz = m.Env.PyDict_SetItem(m, v, xx, xy)
	a = m.M
	if xz < nE {
		a9 = K
		ba = cJ
		bb = v
		bc = nE
		bd = W
		goto d
	}
	nG = 0
	nH = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[119])))
	xB = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[117])))
	xC = m.Env.PyDict_SetItem(m, v, xA, xB)
	a = m.M
	if xC < nG {
		a9 = K
		ba = cJ
		bb = v
		bc = nG
		bd = W
		goto d
	}
	nI = 0
	nJ = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[120])))
	xE = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[121])))
	xF = m.Env.PyDict_SetItem(m, v, xD, xE)
	a = m.M
	if xF < nI {
		a9 = K
		ba = cJ
		bb = v
		bc = nI
		bd = W
		goto d
	}
	hZ = 0
	xG = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[122])))
	xH = m.Env.PyDict_SetItem(m, v, nK, nK)
	a = m.M
	if xH < hZ {
		a9 = K
		ba = cJ
		bb = v
		bc = hZ
		bd = W
		goto d
	}
	fA = Fn9125(m, v, c)
	a = m.M
	if fA == 0 {
		a9 = K
		ba = 714
		bb = v
		bc = hZ
		bd = W
		goto d
	}
	nL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nL {
		goto bQ
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nM
	if nM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bQ:
	nN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nN {
		r1 = K
		r2 = fA
		r3 = W
		goto a2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nO
	ah = 0
	if nO == ah {
		eh = K
		ei = fA
		ej = c
		ek = ah
		el = ah
		em = ah
		en = ah
		eo = ah
		ep = W
		goto m
	}
	w = K
	x = fA
	D = ah
	E = ah
	F = ah
	G = ah
	H = ah
	y = W
	goto c
eH:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nP == 0 {
		goto eP
	}
	xK = m.G11
	if cK != xK {
		goto eQ
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nQ {
		au = d
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nQ + 1
	au = d
	goto ac
eP:
	nR = 720
	nS = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if nS == 0 {
		a6 = cK
		a7 = nR
		goto e
	}
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	if nT == 0 {
		a6 = cK
		a7 = nR
		goto e
	}
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[123])))
	cL = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, d, xX)
	a = m.M
	if cL != 0 {
		goto eR
	}
	n = 720
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eQ:
	xL = m.G25
	if cK != xL {
		goto eS
	}
	xM = m.G25
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+44))
	xO = m.T0[xN].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	fB = xO
bR:
	if fB != 0 {
		au = fB
		goto ac
	}
	n = 719
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eS:
	xP = m.G22
	if cK == xP {
		xQ = m.G22
		xR = *(*int32)(unsafe.Add(a, uint32(xQ)+44))
		xS = m.T0[xR].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		fB = xS
		goto bR
	}
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[124])))
	xV = m.Env.PyObject_Format(m, d, xU)
	a = m.M
	fB = xV
	goto bR
ai:
	q1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < q1 {
		goto bS
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = q2
	if q2 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bS:
	AJ = Fn9212(m)
	a = m.M
	if AJ != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iv
	AK = m.G1
	AL = m.G35
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	AN = m.Env.PyErr_Format(m, AM, AK+44210, b+48)
	a = m.M
eT:
	cW = cT
	cX = d
	cY = 747
	cZ = ix
	c0 = f
	c1 = c
	c2 = e
	c3 = g
	c4 = h
	c5 = A
	c6 = 0
	goto p
e:
	AE = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = AE
	AF = m.G1
	AG = m.G15
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	AI = m.Env.PyErr_Format(m, AH, AF+60018, b)
	a = m.M
	n = a7
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eR:
	nU = 0
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[125])))
	nV = Fn9124(m, cL, xZ)
	a = m.M
	if !(nU <= nV) {
		bH = cL
		bI = 720
		bJ = nU
		bK = 0
		goto i
	}
	nW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nW {
		goto bT
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nX
	if nX != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bT:
	if nV == 0 {
		goto eU
	}
	h0 = 0
	cM = Fn9128(m, e, h0, h0)
	a = m.M
	if cM != 0 {
		goto eV
	}
	n = 721
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = h0
	goto a
eU:
	oU = 730
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(ib)+56))
	if oV == 0 {
		a6 = ib
		a7 = oU
		goto e
	}
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+4))
	if oW == 0 {
		a6 = ib
		a7 = oU
		goto e
	}
	zc = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[126])))
	cO = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, d, zd)
	a = m.M
	if cO != 0 {
		goto eW
	}
	n = 730
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
eV:
	nY = 0
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[127])))
	nZ = Fn9251(m, cM, x1)
	a = m.M
	if !(nY <= nZ) {
		bH = cM
		bI = 721
		bJ = nY
		bK = 0
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < n0 {
		goto bU
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = n1
	if n1 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bU:
	if nZ == 0 {
		goto a6
	}
	x2 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[128])))
	n2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < n2 {
		L = h1
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = n2 + 1
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[128])))
	L = x4
eX:
	n3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n3 {
		goto bV
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n4
	if n4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bV:
	h2 = 0
	ai = Fn9128(m, e, h2, h2)
	a = m.M
	if ai == 0 {
		n = 723
		o = L
		p = f
		q = c
		r = e
		s = g
		t = h
		u = h2
		goto a
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	x6 = m.G25
	if x5 != x6 {
		goto eY
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if n5 <= 1073741823 {
		goto eZ
	}
	aV = ai
aj:
	n9 = 0
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[129])))
	R = Fn9252(m, aV, x9)
	a = m.M
	if R == n9 {
		iA = aV
		goto ad
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oa {
		goto bW
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ob
	if ob != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bW:
	h4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ya = m.G11
	if h4 != ya {
		goto e0
	}
	oc = *(*int32)(unsafe.Add(a, uint32(R)))
	if oc <= 1073741823 {
		goto e1
	}
	S = R
ak:
	of = *(*int32)(unsafe.Add(a, uint32(e)+4))
	og = *(*int32)(unsafe.Add(a, uint32(of)+56))
	if og == 0 {
		goto e2
	}
	oh = *(*int32)(unsafe.Add(a, uint32(og)+4))
	if oh != 0 {
		goto e3
	}
e2:
	yn = *(*int32)(unsafe.Add(a, uint32(of)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yn
	yo = m.G1
	yp = m.G15
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = m.Env.PyErr_Format(m, yq, yo+60018, b+64)
	a = m.M
	iA = S
	goto ad
bX:
	if 1073741823 < h3 {
		aV = fC
		goto aj
	}
	n8 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = n8
	if n8 != 0 {
		aV = fC
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aV = fC
	goto aj
eY:
	n7 = m.Env.PyNumber_Long(m, ai)
	a = m.M
	if n7 == 0 {
		ry = ai
		goto a8
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	h3 = x7
	fC = n7
	goto bX
eZ:
	n6 = n5 + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = n6
	h3 = n6
	fC = ai
	goto bX
bY:
	if 1073741823 < h5 {
		S = fE
		goto ak
	}
	oe = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oe
	if oe != 0 {
		S = fE
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = fE
	goto ak
e0:
	yb = m.G25
	if h4 != yb {
		goto e4
	}
	yc = m.G25
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+44))
	ye = m.T0[yd].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	fD = ye
bZ:
	if fD == 0 {
		ry = R
		goto a8
	}
	ym = *(*int32)(unsafe.Add(a, uint32(R)))
	h5 = ym
	fE = fD
	goto bY
e1:
	od = oc + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = od
	h5 = od
	fE = R
	goto bY
e4:
	yf = m.G22
	if h4 == yf {
		yg = m.G22
		yh = *(*int32)(unsafe.Add(a, uint32(yg)+44))
		yi = m.T0[yh].(func(*base.Module, int32) int32)(m, R)
		a = m.M
		fD = yi
		goto bZ
	}
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[124])))
	yl = m.Env.PyObject_Format(m, R, yk)
	a = m.M
	fD = yl
	goto bZ
e3:
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[130])))
	T = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, e, yt)
	a = m.M
	if T == 0 {
		iA = S
		goto ad
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	yu = m.G11
	if h6 != yu {
		goto e5
	}
	oi = *(*int32)(unsafe.Add(a, uint32(T)))
	if oi <= 1073741823 {
		goto e6
	}
	as = T
al:
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yI
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = S
	ol = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = as
	yJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	yK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	om = *(*int32)(unsafe.Add(a, uint32(as)+16))
	on = 25
	oo = 31
	op = 2
	oq = 7
	at = Fn9129(m, b+192, 3, yJ+yK+1, om<<(uint(on)%32)>>(uint(oo)%32)+int32(uint32(om)>>(uint(op)%32))&oq|(ol<<(uint(on)%32)>>(uint(oo)%32)+int32(uint32(ol)>>(uint(op)%32))&oq))
	a = m.M
	if at != 0 {
		goto e7
	}
	h8 = 0
	bf = as
	bg = L
	bh = 723
	bi = S
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = h8
	bp = h8
	bq = h8
	goto k
b0:
	if 1073741823 < h7 {
		as = fG
		goto al
	}
	ok = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ok
	if ok != 0 {
		as = fG
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	as = fG
	goto al
e5:
	yv = m.G25
	if h6 != yv {
		goto e8
	}
	yw = m.G25
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+44))
	yy = m.T0[yx].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	fF = yy
b1:
	if fF != 0 {
		goto e9
	}
	rA = T
	rB = 723
	rC = S
	rD = 0
	goto a7
e6:
	oj = oi + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = oj
	fG = T
	h7 = oj
	goto b0
e8:
	yz = m.G22
	if h6 == yz {
		yA = m.G22
		yB = *(*int32)(unsafe.Add(a, uint32(yA)+44))
		yC = m.T0[yB].(func(*base.Module, int32) int32)(m, T)
		a = m.M
		fF = yC
		goto b1
	}
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[124])))
	yF = m.Env.PyObject_Format(m, T, yE)
	a = m.M
	fF = yF
	goto b1
e9:
	yG = *(*int32)(unsafe.Add(a, uint32(T)))
	fG = fF
	h7 = yG
	goto b0
e7:
	or = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < or {
		goto b2
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = os
	if os != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b2:
	ot = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ot {
		goto b3
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ou
	if ou != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b3:
	ov = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ov {
		goto b4
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ow
	if ow != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b4:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		iK = L
		iL = 727
		iM = 0
		iN = at
		goto Y
	}
	ox = 0
	oy = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[132])))
	yM = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[133])))
	yN = m.Env.PyDict_SetItem(m, X, yL, yM)
	a = m.M
	if yN < ox {
		rs = ox
		goto ba
	}
	oz = 0
	oA = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[134])))
	yP = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[135])))
	yQ = m.Env.PyDict_SetItem(m, X, yO, yP)
	a = m.M
	if yQ < oz {
		rs = oz
		goto ba
	}
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[98])))
	aW = Fn9123(m, yS)
	a = m.M
	if aW == 0 {
		fb = 0
		fc = 728
		fd = L
		fe = f
		ff = c
		fg = at
		fh = g
		fi = h
		fj = X
		goto l
	}
	yT = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[136])))
	yU = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oC == 0 {
		goto fa
	}
	yV = m.T0[oC].(func(*base.Module, int32, int32) int32)(m, aW, oB)
	a = m.M
	bA = yV
fb:
	if bA == 0 {
		iz = aW
		goto ae
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oD {
		goto b5
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oE
	if oE != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b5:
	oF = 728
	oG = 0
	U = Fn9125(m, X, bA)
	a = m.M
	if U != 0 {
		goto fc
	}
	oH = 0
	bf = bA
	bg = L
	bh = oF
	bi = oH
	bj = f
	bk = c
	bl = at
	bm = g
	bn = h
	bo = oG
	bp = oH
	bq = X
	goto k
fa:
	yW = m.Env.PyObject_GetAttr(m, aW, oB)
	a = m.M
	bA = yW
	goto fb
fc:
	oI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < oI {
		goto b6
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oJ
	if oJ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b6:
	h9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yX = m.G11
	if h9 != yX {
		goto fd
	}
	oK = *(*int32)(unsafe.Add(a, uint32(U)))
	if oK <= 1073741823 {
		goto fe
	}
	aX = U
am:
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[131])))
	cN = m.Env.PyUnicode_Concat(m, zb, aX)
	a = m.M
	if cN != 0 {
		goto ff
	}
	oN = 0
	bf = aX
	bg = L
	bh = oF
	bi = oN
	bj = f
	bk = c
	bl = at
	bm = g
	bn = h
	bo = oG
	bp = oN
	bq = X
	goto k
b7:
	if 1073741823 < ia {
		aX = fI
		goto am
	}
	oM = ia + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oM
	if oM != 0 {
		aX = fI
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aX = fI
	goto am
fd:
	yY = m.G25
	if h9 != yY {
		goto fg
	}
	yZ = m.G25
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+44))
	y1 = m.T0[y0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	fH = y1
b8:
	if fH == 0 {
		iz = U
		goto ae
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(U)))
	fI = fH
	ia = y9
	goto b7
fe:
	oL = oK + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = oL
	fI = U
	ia = oL
	goto b7
fg:
	y2 = m.G22
	if h9 == y2 {
		y3 = m.G22
		y4 = *(*int32)(unsafe.Add(a, uint32(y3)+44))
		y5 = m.T0[y4].(func(*base.Module, int32) int32)(m, U)
		a = m.M
		fH = y5
		goto b8
	}
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[124])))
	y8 = m.Env.PyObject_Format(m, U, y7)
	a = m.M
	fH = y8
	goto b8
ff:
	oO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oO {
		goto b9
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = oP
	if oP != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b9:
	fJ = m.Env.PyNumber_InPlaceAdd(m, c, cN)
	a = m.M
	if fJ == 0 {
		iz = cN
		goto ae
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oQ {
		goto ca
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = oR
	if oR != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ca:
	oS = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(oS <= 1073741823) {
		fK = 0
		w = L
		x = fJ
		D = fK
		E = fK
		F = fK
		G = fK
		H = X
		y = at
		goto c
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oT
	aJ = 0
	if oT == aJ {
		eh = L
		ei = fJ
		ej = c
		ek = aJ
		el = aJ
		em = aJ
		en = aJ
		eo = X
		ep = at
		goto m
	}
	w = L
	x = fJ
	D = aJ
	E = aJ
	F = aJ
	G = aJ
	H = X
	y = at
	goto c
eW:
	oX = 0
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[137])))
	oY = Fn9124(m, cO, zf)
	a = m.M
	if !(oX <= oY) {
		rp = cO
		rq = 730
		rr = oX
		goto bb
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < oZ {
		goto cb
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = o0
	if o0 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cb:
	if oY == 0 {
		goto fh
	}
	o1 = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[139])))
	cP = Fn9120(m, zh, b+192, 1)
	a = m.M
	if cP != 0 {
		goto fi
	}
	n = 731
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fh:
	pd = 733
	ie = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+56))
	if pe == 0 {
		a6 = ie
		a7 = pd
		goto e
	}
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	if pf == 0 {
		a6 = ie
		a7 = pd
		goto e
	}
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[140])))
	cQ = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, d, zn)
	a = m.M
	if cQ != 0 {
		goto fj
	}
	n = 733
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fi:
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[138])))
	z = Fn9121(m, cP, zj)
	a = m.M
	if z == 0 {
		iC = cP
		iD = 731
		goto ab
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d4 + 1
	if d4 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d4
	if d4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	o2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < o2 {
		goto cc
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = o3
	if o3 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cc:
	o4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o4 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = o4 + 1
fk:
	zk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	zl = m.G28
	if zk == zl {
		goto fl
	}
	bB = z
	d7 = 0
	fL = -2147483648
	fM = b + 196
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	o9 = Fn9127(m, bB, fM, fL)
	a = m.M
	Fn9112(m, d7)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pa {
		goto cd
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pb
	if pb != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cd:
	pc = 0
	if o9 != 0 {
		rY = z
		rZ = o9
		r0 = pc
		goto a3
	}
	fb = z
	fc = 732
	fd = d
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = pc
	goto l
fl:
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < o5 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = o5 + 1
fm:
	o6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < o6 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = o6 + 1
fn:
	ic = 1
	id = b + 192
	o7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o7 {
		bB = d5
		d7 = d6
		fL = ic
		fM = id
		goto ao
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = o8
	if o8 != 0 {
		bB = d5
		d7 = d6
		fL = ic
		fM = id
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bB = d5
	d7 = d6
	fL = ic
	fM = id
	goto ao
fj:
	pg = 0
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[141])))
	ph = Fn9124(m, cQ, zp)
	a = m.M
	if !(pg <= ph) {
		rp = cQ
		rq = 733
		rr = pg
		goto bb
	}
	pi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pi {
		goto ce
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pj
	if pj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ce:
	if ph == 0 {
		goto fo
	}
	zq = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[141])))
	pk = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < pk {
		aK = ig
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = pk + 1
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[141])))
	aK = zs
fp:
	pl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pl {
		goto cf
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pm
	if pm != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cf:
	ih = 0
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[142])))
	Y = Fn9120(m, zu, ih, ih)
	a = m.M
	if Y != 0 {
		goto fq
	}
	n = 735
	o = aK
	p = f
	q = c
	r = e
	s = g
	t = h
	u = ih
	goto a
fo:
	pu = 740
	ii = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(ii)+56))
	if pv == 0 {
		a6 = ii
		a7 = pu
		goto e
	}
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+4))
	if pw == 0 {
		a6 = ii
		a7 = pu
		goto e
	}
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[140])))
	cR = m.T0[pw].(func(*base.Module, int32, int32) int32)(m, d, zE)
	a = m.M
	if cR != 0 {
		goto fr
	}
	n = 740
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fq:
	pn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pn {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = pn + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Y
	po = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = zv
	pp = 0
	zw = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[144])))
	aj = m.Env.PyObject_VectorcallMethod(m, zw, b+192, int32(-2147483646), pp)
	a = m.M
	Fn9112(m, Y)
	a = m.M
	if aj == 0 {
		tw = 0
		tx = 736
		ty = aK
		tz = f
		tA = c
		tB = e
		tC = g
		tD = h
		tE = Y
		tF = pp
		goto au
	}
	pq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pq {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = pq + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aj
	pr = 0
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[145])))
	C = m.Env.PyObject_VectorcallMethod(m, zy, b+192, int32(-2147483646), pr)
	a = m.M
	Fn9112(m, aj)
	a = m.M
	if C == 0 {
		tG = 0
		tH = 737
		tI = aK
		tJ = f
		tK = c
		tL = e
		tM = g
		tN = h
		tO = aj
		tP = Y
		tQ = pr
		goto at
	}
	zz = m.G23
	if C == zz {
		goto cg
	}
	zA = m.G24
	if C == zA {
		goto cg
	}
	zB = m.G5
	if C != zB {
		goto fu
	}
cg:
	zC = m.G23
	rh = base.B2i32(C == zC)
	goto bd
fu:
	ps = 0
	pt = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if ps <= pt {
		rh = pt
		goto bd
	}
	rn = 738
	ro = ps
	goto bc
fr:
	px = 0
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[146])))
	py = Fn9124(m, cR, zG)
	a = m.M
	if !(px <= py) {
		rF = cR
		rG = 740
		rH = px
		goto a5
	}
	pz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < pz {
		goto ch
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = pA
	if pA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ch:
	if py == 0 {
		goto a6
	}
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[98])))
	aY = Fn9123(m, zI)
	a = m.M
	if aY == 0 {
		n = 741
		o = d
		p = f
		q = c
		r = e
		s = g
		t = h
		u = 0
		goto a
	}
	zJ = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[99])))
	zK = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(zK)+72))
	if pC == 0 {
		goto fv
	}
	zL = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, aY, pB)
	a = m.M
	bC = zL
fw:
	if bC != 0 {
		goto fx
	}
	iC = aY
	iD = 741
	goto ab
fv:
	zM = m.Env.PyObject_GetAttr(m, aY, pB)
	a = m.M
	bC = zM
	goto fw
fx:
	pD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pD {
		goto ci
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pE
	if pE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ci:
	pF = 0
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[147])))
	pG = Fn9124(m, bC, zO)
	a = m.M
	if !(pF <= pG) {
		iO = 741
		iP = bC
		iQ = pF
		goto X
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pH {
		goto cj
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = pI
	if pI != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cj:
	if pG == 0 {
		goto fy
	}
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[148])))
	aZ = Fn9123(m, zQ)
	a = m.M
	if aZ == 0 {
		goto be
	}
	zR = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	zS = m.G28
	if zR == zS {
		goto fz
	}
	d8 = aZ
	il = 0
	pN = -2147483648
	pO = b + 196
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = il
	a0 = Fn9127(m, d8, pO, pN)
	a = m.M
	Fn9112(m, il)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pP {
		goto ck
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pQ
	if pQ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ck:
	if a0 == 0 {
		goto be
	}
	zT = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[149])))
	zU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(zU)+72))
	if pS == 0 {
		goto fB
	}
	zV = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, a0, pR)
	a = m.M
	bD = zV
fC:
	if bD != 0 {
		goto fD
	}
	iO = 742
	iP = a0
	iQ = 0
	goto X
fy:
	im = 0
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[150])))
	A = Fn9120(m, Ag, im, im)
	a = m.M
	if A != 0 {
		goto fE
	}
	n = 746
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = im
	goto a
fz:
	ij = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < pJ {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = pJ + 1
fF:
	pK = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < pK {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = pK + 1
fG:
	pL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pL {
		goto cl
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pM
	if pM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cl:
	d8 = ij
	il = ik
	pN = 1
	pO = b + 192
	goto fA
fB:
	zW = m.Env.PyObject_GetAttr(m, a0, pR)
	a = m.M
	bD = zW
	goto fC
fD:
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pT {
		goto cm
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pU
	if pU != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cm:
	pV = 0
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[151])))
	aL = Fn9187(m, bD, zY, pV)
	a = m.M
	if aL == 0 {
		bH = bD
		bI = 742
		bJ = pV
		bK = 0
		goto i
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pW {
		goto cn
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = pX
	if pX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cn:
	pY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pY {
		goto co
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pZ
	if pZ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
co:
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[98])))
	a1 = Fn9123(m, z0)
	a = m.M
	if a1 == 0 {
		n = 743
		o = d
		p = f
		q = c
		r = aL
		s = g
		t = h
		u = 0
		goto a
	}
	z1 = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[99])))
	z2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(z2)+72))
	if p1 == 0 {
		goto fH
	}
	z3 = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, a1, p0)
	a = m.M
	a2 = z3
fI:
	if a2 != 0 {
		goto fJ
	}
	cS = 0
	iR = 743
	iS = d
	iT = a1
	iU = f
	iV = c
	iW = aL
	iX = g
	iY = h
	iZ = cS
	i0 = cS
	i1 = cS
	i2 = cS
	i3 = cS
	i4 = cS
	goto W
fH:
	z4 = m.Env.PyObject_GetAttr(m, a1, p0)
	a = m.M
	a2 = z4
	goto fI
fJ:
	p2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < p2 {
		goto cp
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = p3
	if p3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cp:
	p4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p4 {
		goto cq
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p5
	if p5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cq:
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[98])))
	a3 = Fn9123(m, z6)
	a = m.M
	if a3 == 0 {
		iK = a2
		iL = 744
		iM = 0
		iN = aL
		goto Y
	}
	z7 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[152])))
	z8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(z8)+72))
	if p7 == 0 {
		goto fK
	}
	z9 = m.T0[p7].(func(*base.Module, int32, int32) int32)(m, a3, p6)
	a = m.M
	aM = z9
fL:
	if aM != 0 {
		goto fM
	}
	rt = a3
	ru = a2
	rv = 744
	rw = 0
	rx = aL
	goto a9
fK:
	Aa = m.Env.PyObject_GetAttr(m, a3, p6)
	a = m.M
	aM = Aa
	goto fL
fM:
	p8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < p8 {
		goto cr
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = p9
	if p9 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cr:
	Ab = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[153])))
	Ac = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(Ac)+72))
	if qb == 0 {
		goto fN
	}
	Ad = m.T0[qb].(func(*base.Module, int32, int32) int32)(m, aM, qa)
	a = m.M
	d9 = Ad
fO:
	if d9 != 0 {
		goto fP
	}
	a9 = a2
	ba = 744
	bb = aM
	bc = 0
	bd = aL
	goto d
fN:
	Ae = m.Env.PyObject_GetAttr(m, aM, qa)
	a = m.M
	d9 = Ae
	goto fO
fP:
	qc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < qc {
		goto cs
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = qd
	if qd != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cs:
	qe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qe {
		r1 = a2
		r2 = d9
		r3 = aL
		goto a2
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qf
	ak = 0
	if qf == ak {
		eh = a2
		ei = d9
		ej = c
		ek = ak
		el = ak
		em = ak
		en = ak
		eo = ak
		ep = aL
		goto m
	}
	w = a2
	x = d9
	D = ak
	E = ak
	F = ak
	G = ak
	H = ak
	y = aL
	goto c
fE:
	qg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qg {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = qg + 1
fQ:
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[148])))
	a4 = Fn9123(m, Ai)
	a = m.M
	if a4 == 0 {
		goto bf
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Ak = m.G28
	if Aj == Ak {
		goto fR
	}
	ea = a4
	ql = b + 196
	qm = -2147483648
	ip = 0
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ip
	eb = Fn9127(m, ea, ql, qm)
	a = m.M
	Fn9112(m, ip)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qn {
		goto ct
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qo
	if qo != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ct:
	if eb == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eb
	qp = 0
	k = m.Env.PyObject_VectorcallMethod(m, Am, b+192, int32(-2147483643), qp)
	a = m.M
	Fn9112(m, A)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qq {
		goto cu
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qr
	if qr != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cu:
	if k != 0 {
		goto fT
	}
	fN = 0
	ju = fN
	jv = 747
	jw = d
	jx = f
	jy = c
	jz = e
	jA = g
	jB = h
	jC = A
	jD = fN
	jE = fN
	jF = fN
	jG = qp
	goto S
fR:
	in = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	io = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	qh = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qh {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = qh + 1
fU:
	qi = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qi {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = qi + 1
fV:
	qj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < qj {
		goto cv
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = qk
	if qk != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cv:
	ea = in
	ql = b + 192
	qm = 1
	ip = io
	goto fS
fT:
	qs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	An = m.G29
	if qs == An {
		goto fW
	}
	Ao = m.G12
	if qs != Ao {
		goto fX
	}
	qt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if qt != 3 {
		ec = qt
		goto cw
	}
	qu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(qu)))
	qv = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < qv {
		iq = qu
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = qv + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iq = Ap
fY:
	fP = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qw {
		qx = iq
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = qw + 1
	Aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	qx = Aq
fZ:
	ir = *(*int32)(unsafe.Add(a, uint32(qx)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(ir)))
	if qy <= 1073741823 {
		qG = qy
		qH = fO
		iu = ir
		qI = fP
		goto cx
	}
	ed = fO
	ee = ir
	ef = fP
cy:
	qJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qJ {
		bE = ed
		bF = ee
		bG = ef
		goto z
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qK
	if qK == 0 {
		qR = k
		qS = ed
		qT = ee
		qU = ef
		goto cz
	}
	bE = ed
	bF = ee
	bG = ef
z:
	qV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qV {
		goto cA
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qW
	if qW != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cA:
	qX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qX {
		goto cB
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = qY
	if qY != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cB:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if qZ <= 1073741823 {
		goto f0
	}
	fT = 0
	w = bE
	x = bF
	D = A
	E = fT
	F = fT
	G = fT
	H = fT
	y = bG
	goto c
cz:
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
	bE = qS
	bF = qT
	bG = qU
	goto z
f1:
	qL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qL {
		goto cC
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qM
	if qM != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cC:
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(Az)+112))
	cT = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if cT != 0 {
		goto f2
	}
	qN = 0
	iv = Ay + 21592
	iw = qN
	ix = qN
	goto ai
cD:
	bH = k
	bI = 747
	bJ = 0
	bK = A
	goto i
fX:
	V = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if V != 0 {
		goto f1
	}
	goto cD
cx:
	*(*int32)(unsafe.Add(a, uint32(iu))) = qG + 1
	ed = qH
	ee = iu
	ef = qI
	goto cy
f3:
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < qD {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qD + 1
f4:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	qE = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < qE {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = qE + 1
f5:
	it = *(*int32)(unsafe.Add(a, uint32(k)+24))
	qF = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741824 <= qF {
		ed = fQ
		ee = it
		ef = fR
		goto cy
	}
	qG = qF
	qH = fQ
	iu = it
	qI = fR
	goto cx
cw:
	if ec < 4 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	Ar = m.G1
	As = m.G35
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	Au = m.Env.PyErr_Format(m, At, Ar+102482, b+16)
	a = m.M
	goto cD
fW:
	qz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if qz == 3 {
		goto f3
	}
	ec = qz
	goto cw
f6:
	is = 0
	qA = 747
	if ec < is {
		bH = k
		bI = qA
		bJ = is
		bK = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	qB = m.G1
	if ec == 1 {
		goto f7
	}
	qC = 21592
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qB + qC
	Av = m.G35
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = m.Env.PyErr_Format(m, Aw, qB+44210, b+32)
	a = m.M
	bH = k
	bI = qA
	bJ = is
	bK = A
	goto i
f7:
	qC = 102944
	goto f8
f2:
	AA = m.G1
	cU = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if cU == 0 {
		iv = AA + 102944
		iw = 1
		ix = 0
		goto ai
	}
	AB = m.G1
	eg = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if eg == 0 {
		iv = AB + 21592
		iw = 2
		ix = cU
		goto ai
	}
	qO = 0
	AC = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	AD = Fn9215(m, AC, 3)
	a = m.M
	if !(qO <= AD) {
		ey = cT
		b0 = V
		ez = f
		eA = d
		eB = 747
		eC = 0
		eD = eg
		eE = c
		eF = e
		eG = g
		eH = h
		eI = A
		eJ = qO
		eK = cU
		goto o
	}
	qP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qP {
		bE = cT
		bF = eg
		bG = cU
		goto z
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qQ
	if qQ != 0 {
		bE = cT
		bF = eg
		bG = cU
		goto z
	}
	qR = V
	qS = cT
	qT = eg
	qU = cU
	goto cz
f0:
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q0
	a5 = 0
	if q0 != 0 {
		w = bE
		x = bF
		D = A
		E = a5
		F = a5
		G = a5
		H = a5
		y = bG
		goto c
	}
	eh = bE
	ei = bF
	ej = c
	ek = A
	el = a5
	em = a5
	en = a5
	eo = a5
	ep = bG
	goto m
dH:
	rj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < rj {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = rj + 1
f9:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	AO = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[155])))
	fV = m.Env.PyObject_VectorcallMethod(m, AP, b+192, int32(-2147483647), iy)
	a = m.M
	Fn9112(m, C)
	a = m.M
	if fV == 0 {
		rn = 739
		ro = iy
		goto bc
	}
	rk = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(rk <= 1073741823) {
		rl = 0
		w = aK
		x = c
		D = rl
		E = aj
		F = Y
		G = C
		H = rl
		y = fV
		goto c
	}
	rm = rk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rm
	fW = 0
	if rm != 0 {
		w = aK
		x = c
		D = fW
		E = aj
		F = Y
		G = C
		H = fW
		y = fV
		goto c
	}
	eh = aK
	ei = c
	ej = e
	ek = fW
	el = aj
	em = Y
	en = C
	eo = fW
	ep = fV
	goto m
dG:
	AR = m.G25
	if iB != AR {
		goto ga
	}
	AS = m.G25
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+44))
	AU = m.T0[AT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	fY = AU
cE:
	if fY != 0 {
		aN = fY
		goto aa
	}
	iC = au
	iD = 719
	goto ab
ga:
	AV = m.G22
	if iB == AV {
		AW = m.G22
		AX = *(*int32)(unsafe.Add(a, uint32(AW)+44))
		AY = m.T0[AX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		fY = AY
		goto cE
	}
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[124])))
	A1 = m.Env.PyObject_Format(m, c, A0)
	a = m.M
	fY = A1
	goto cE
dF:
	rT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rT {
		goto cF
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = rU
	if rU != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cF:
	rV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < rV {
		rX = 0
		goto gb
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rW
	bL = 0
	if rW == bL {
		sd = aN
		se = d
		sf = iE
		sg = c
		sh = e
		si = bL
		sj = bL
		sk = bL
		sl = bL
		sm = bL
		goto aZ
	}
	rX = bL
gb:
	rY = 0
	rZ = iE
	r0 = rX
	goto a3
Z:
	ju = iJ
	jv = 751
	jw = w
	jx = f
	jy = x
	jz = y
	jA = g
	jB = h
	jC = D
	jD = E
	jE = F
	jF = G
	jG = H
	goto S
dE:
	sb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < sb {
		goto gc
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = sc
	if sc == 0 {
		sd = cV
		se = w
		sf = iI
		sg = x
		sh = y
		si = D
		sj = E
		sk = F
		sl = G
		sm = H
		goto aZ
	}
gc:
	dn = 0
	do = w
	dp = iI
	dq = f
	dr = x
	ds = y
	dt = g
	du = h
	dv = D
	dw = E
	dx = F
	dy = G
	dz = H
	goto H
c3:
	sw = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[89])))
	i8 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[98])))
	Bk = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	ex = m.Env.X_PyDict_GetItem_KnownHash(m, Bj, i8, Bk)
	a = m.M
	if ex == 0 {
		goto gd
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < sx {
		aO = ex
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = sx + 1
	aO = ex
cG:
	Bo = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[99])))
	Bp = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(Bp)+72))
	if sB == 0 {
		goto ge
	}
	Bq = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, aO, sA)
	a = m.M
	i9 = Bq
gf:
	if i9 != 0 {
		goto gg
	}
	Z = 0
	gl = aO
	gm = O
	gn = ae
	gp = Z
	gq = 676
	gr = Z
	gs = Z
	gt = Z
	gu = Z
	gv = Z
	gw = Z
	gx = Z
	gy = Z
	gz = Z
	gA = Z
	gB = Z
	goto az
gd:
	sy = m.Env.PyErr_Occurred(m)
	a = m.M
	if sy == 0 {
		goto cH
	}
	Bl = m.G17
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bn = m.Env.PyErr_GivenExceptionMatches(m, sy, Bm)
	a = m.M
	if Bn != 0 {
		goto gh
	}
	gk = 676
	goto s
cH:
	sz = Fn9137(m, i8)
	a = m.M
	if sz != 0 {
		aO = sz
		goto cG
	}
	gk = 676
	goto s
gh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cH
ge:
	Br = m.Env.PyObject_GetAttr(m, aO, sA)
	a = m.M
	i9 = Br
	goto gf
gg:
	sC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sC {
		goto cI
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sD
	if sD != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cI:
	av = 0
	c7 = O
	c8 = ae
	c9 = 0
	da = i9
	db = av
	dc = av
	dd = av
	de = av
	df = av
	dg = av
	dh = av
	di = av
	dj = av
	dk = av
	goto E
cY:
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = sJ
	ja = 0
	if sJ == ja {
		s5 = gl
		s6 = gm
		s7 = gn
		s8 = gp
		s9 = gq
		ta = gr
		tb = gs
		tc = gt
		td = gu
		te = gv
		tf = gw
		tg = gx
		th = ja
		ti = gy
		tj = gz
		tk = gA
		tl = gB
		goto aw
	}
	b1 = gm
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
	b6 = gs
	b7 = gt
	b8 = gu
	b9 = gv
	ca = gw
	cb = gx
	cc = ja
	cd = gy
	ce = gz
	cf = gA
	cg = gB
	goto j
cR:
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = s4
	ax = 0
	if s4 != 0 {
		b1 = ax
		b2 = ax
		b3 = bg
		b4 = bh
		b5 = bi
		b6 = bj
		b7 = bk
		b8 = bl
		b9 = bm
		ca = bn
		cb = bo
		cc = bp
		cd = ax
		ce = ax
		cf = ax
		cg = bq
		goto j
	}
	s5 = bf
	s6 = ax
	s7 = ax
	s8 = bg
	s9 = bh
	ta = bi
	tb = bj
	tc = bk
	td = bl
	te = bm
	tf = bn
	tg = bo
	th = bp
	ti = ax
	tj = ax
	tk = ax
	tl = bq
	goto aw
}
