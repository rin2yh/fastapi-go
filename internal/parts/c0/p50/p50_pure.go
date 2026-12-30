//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p49"
	"unsafe"
)

func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gH, b, cJ, gI, a4, cK, bF, cL, bG, cM, bH, gJ, gK, bI, cN, bJ int32
	var cO, a5, gL, gM, gN, bK, gO, gP, cP, bL, bM, cQ, gQ, cR, cS, bN int32
	var P, Q, gR, gS, gT, gU, cT, c, d, bO, gV, bP, gW, gX, a6, gY int32
	var bQ, cU, gZ, g0, R, g1, g2, g3, cV, g4, g5, y, bR, g6, g7, cW int32
	var cX, g8, g9, ha, cY, hb, bS, hc, at, cZ, c0, hd, he, hf, c1, z int32
	var hg, c2, hh, c3, hi, hj, A, au, c4, c5, hk, hl, bT, bU, c6, c7 int32
	var c8, c9, av, S, da, db, w, dc, dd, de, df, dg, dh, hm, hn, ho int32
	var hp, di, dj, bV, hq, hr, dk, hs, ht, aw, N, dl, dm, B, dn, do int32
	var dp, dq, dr, hu, bW, hv, ax, ds, dt, hw, hx, hy, du, C, hz, dv int32
	var hA, dw, hB, hC, D, a7, dx, dy, hD, hE, bX, bY, dz, dA, dB, dC int32
	var ay, T, dD, dE, x, dF, dG, dH, dI, bZ, hF, hG, hH, hI, dJ, dK int32
	var dL, dM, dN, dO, az, a8, hJ, hK, b0, b1, dP, dQ, dR, dS, dT, dU int32
	var U, aA, dV, dW, dX, dY, dZ, d0, d1, d2, hL, b2, hM, aB, d3, d4 int32
	var hN, hO, hP, d5, E, hQ, d6, hR, d7, hS, hT, F, a9, d8, d9, hU int32
	var hV, b3, b4, ea, eb, ec, ed, aC, V, ee, ef, hW, hX, h, eg, eh int32
	var ei, ej, b5, hY, b6, ek, hZ, h0, b7, h1, h2, h3, h4, h5, el, em int32
	var en, W, eo, ep, h6, h7, h8, eq, er, h9, ia, ba, ib, bb, b8, G int32
	var b9, ic, id, f, es, ca, et, eu, ev, ew, ie, ig, ex, ey, bc, ez int32
	var ih, eA, cb, eB, eC, aD, ii, ij, ik, il, cc, eD, eE, eF, im, in int32
	var io, bd, eG, cd, eH, eI, eJ, ce, aE, aF, eK, eL, i, eM, eN, eO int32
	var ip, cf, O, aG, eP, iq, ir, cg, eQ, eR, eS, eT, eU, g, e, eV int32
	var ch, is, it, X, eW, eX, iu, iv, H, eY, eZ, iw, ix, iy, Y, e0 int32
	var e1, l, e2, e3, iz, iA, e4, e5, e6, iB, ci, be, e7, e8, e9, fa int32
	var iC, fb, fc, iD, iE, iF, cj, fd, ck, fe, ff, Z, aa, ab, ac, bf int32
	var bg, bh, bi, bj, fg, fh, fi, bk, I, J, fj, fk, fl, fm, fn, fo int32
	var ad, fp, cl, cm, cn, co, cp, cq, cr, fq, iG, cs, ct, bl, fr, bm int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, n, j, k int32
	var aH, o, fF, iH, cu, iI, aI, fG, fH, iJ, iK, iL, fI, p, ae, aJ int32
	var iM, iN, cv, cw, fJ, fK, fL, fM, af, aK, fN, fO, K, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, iO, cx, iP, aL, fY, fZ, f0, iQ, iR, iS int32
	var cy, iT, aM, cz, f1, f2, f3, iU, iV, cA, cB, f4, f5, f6, f7, f8 int32
	var f9, ag, aN, ga, gb, gc, gd, ge, aO, bn, bo, bp, bq, br, bs, bt int32
	var gf, gg, aP, aQ, aR, aS, aT, aU, aV, gh, gi, ah, ai, aj, ak, al int32
	var am, bu, bv, bw, bx, by, bz, aW, aX, aY, aZ, a0, a1, gj, gk, gl int32
	var cC, cD, cE, cF, cG, cH, q, r, s, t, u, v, gm, an, ao, ap int32
	var aq, ar, as, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, L, bA, gy int32
	var gz, bB, gA, gB, a2, bC, iW, iX, iY, bD, gC, gD, bE, gE, gF, gG int32
	var a3 int32
	var iZ int64
	var i0, cI float64
	_, _, _, _, _ = gN, il, io, iF, iY
	gH = m.G0
	b = gH - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cJ = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gI
	iZ = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iZ
	if l3 == 0 {
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto g
	}
	if a4 == 0 {
		goto J
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto K
	case 2:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5 + 20153
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5 + 30796
	gL = m.G10
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, a5+124823, b+48)
	a = m.M
h:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bE == 0 {
		goto n
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gE {
		goto n
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gF
	if gF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
n:
	gG = m.G1
	Fn389(m, gG+20134, 717, gG+2451)
	a = m.M
	a3 = 0
i:
	m.G0 = b + 128
	return a3
g:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD == 0 {
		goto h
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gC {
		goto h
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gD
	if gD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC + 20153
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC + 30796
	iW = m.G10
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bC+124823, b+80)
	a = m.M
	goto g
aZ:
	a2 = P + 2
	goto d
a0:
	a2 = P + 3
	goto d
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+87)))
	if gV&1 == 0 {
		goto a1
	}
	bP = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[2])))
	a6 = Fn597(m, d, gX)
	a = m.M
	if bP <= a6 {
		goto a2
	}
	I = bP
	J = 740
b:
	fj = 0
	fk = fj
	fl = fj
	fm = I
	fn = J
a3:
	fo = 0
	q = fk
	r = fl
	s = fm
	t = fo
	u = fo
	v = fn
a:
	gm = m.G1
	Fn389(m, gm+20134, v, gm+2451)
	a = m.M
	an = 0
	ao = q
	ap = r
	aq = s
	ar = t
	as = u
L:
	if as == 0 {
		goto o
	}
	gn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gn {
		goto o
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gp
	if gp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
o:
	if ar == 0 {
		goto p
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gq {
		goto p
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gr
	if gr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	if ao == 0 {
		goto q
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gs {
		goto q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gt
	if gt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	if ap == 0 {
		goto r
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gu {
		goto r
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gv
	if gv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if aq == 0 {
		L = an
		goto k
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gw {
		L = an
		goto k
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gx
	if gx != 0 {
		L = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	L = an
k:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bA == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bB == 0 {
		a3 = L
		goto i
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gA {
		a3 = L
		goto i
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gB
	if gB != 0 {
		a3 = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a3 = L
	goto i
M:
	cP = (2 - l2) & 3
	if cP == 0 {
		bN = l2
		goto a4
	}
	bL = l2
	bM = b + 104 + l2<<2
	cQ = cP
a5:
	gQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gQ == 0 {
		a2 = bL
		goto d
	}
	cR = bL + 1
	cS = cQ + -1
	if cS != 0 {
		bL = cR
		bM = bM + 4
		cQ = cS
		goto a5
	}
	bN = cR
a4:
	if uint32(l2+1) < 3 {
		goto j
	}
	P = bN
	Q = b + 104 + bN<<2
a6:
	gR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gR == 0 {
		a2 = P
		goto d
	}
	gS = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if gS != 0 {
		goto a7
	}
	a2 = P + 1
	goto d
aW:
	bK = 0
	gO = m.G1
	gP = Fn526(m, l3, cK, b+112, bK, b+104, l2, a4, gO+20153, bK)
	a = m.M
	if gP < bK {
		goto g
	}
	goto M
J:
	if l2 != 2 {
		goto aY
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cN + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cO {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cO + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	goto j
K:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cM {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cM + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = 0
	gJ = m.G1
	gK = Fn526(m, l3, cK, b+112, bH, b+104, l2, a4, gJ+20153, bH)
	a = m.M
	if gK < bH {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto M
aX:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cL {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cL + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	goto K
a7:
	gT = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if gT == 0 {
		goto aZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if gU == 0 {
		goto a0
	}
	cT = P + 4
	if cT != 2 {
		P = cT
		Q = Q + 16
		goto a6
	}
	goto j
t:
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	q = cC
	r = cD
	s = 0
	t = cF
	u = cG
	v = cH
	goto a
u:
	gj = 0
	gk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gk {
		q = aW
		r = aX
		s = gj
		t = aZ
		u = a0
		v = a1
		goto a
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gl
	if gl != 0 {
		q = aW
		r = aX
		s = gj
		t = aZ
		u = a0
		v = a1
		goto a
	}
	cC = aW
	cD = aX
	cE = aY
	cF = aZ
	cG = a0
	cH = a1
	goto t
l:
	q = bz
	r = bu
	s = bv
	t = bw
	u = bx
	v = by
	goto a
e:
	if ah == 0 {
		goto bc
	}
	aW = am
	aX = ak
	aY = ah
	aZ = ai
	a0 = aj
	a1 = al
	goto u
v:
	gh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gh {
		ah = aP
		ai = aR
		aj = aS
		ak = aT
		al = aU
		am = aV
		goto e
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gi
	if gi != 0 {
		ah = aP
		ai = aR
		aj = aS
		ak = aT
		al = aU
		am = aV
		goto e
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ah = aP
	ai = aR
	aj = aS
	ak = aT
	al = aU
	am = aV
	goto e
w:
	gf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gf {
		goto N
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gg
	if gg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	if bo == 0 {
		ah = bn
		ai = bp
		aj = bq
		ak = br
		al = bs
		am = bt
		goto e
	}
	aP = bn
	aQ = bo
	aR = bp
	aS = bq
	aT = br
	aU = bs
	aV = bt
	goto v
f:
	fF = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[3])))
	cu = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[4])))
	iI = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iH, cu, iI)
	a = m.M
	if aI == 0 {
		goto bd
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fG {
		p = aI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fG + 1
	p = aI
O:
	ae = m.Env.PyLong_FromLong(m, base.B2i32(aH == 0))
	a = m.M
	if ae != 0 {
		goto be
	}
	aW = o
	aX = n
	aY = p
	aZ = j
	a0 = k
	a1 = 756
	goto u
P:
	fE = 0
	n = fE
	j = fD
	k = R
	aH = a6
	o = fE
	goto f
Q:
	n = fz
	j = fA
	k = fB
	aH = fC
	o = fy
	goto f
R:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	fy = ft
	fz = fu
	fA = fv
	fB = fw
	fC = fx
	goto Q
S:
	if 1073741823 < ct {
		fD = bl
		goto P
	}
	fr = ct + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = fr
	bm = 0
	if fr != 0 {
		n = bm
		j = bl
		k = R
		aH = a6
		o = bm
		goto f
	}
	fs = cs
	ft = bm
	fu = bm
	fv = bl
	fw = R
	fx = a6
	goto R
bf:
	iG = *(*int32)(unsafe.Add(a, uint32(ad)))
	cs = ad
	ct = iG
	bl = fp
	goto S
x:
	fq = 0
	aO = cm
	bn = fq
	bo = fq
	bp = cn
	bq = co
	br = cp
	bs = cq
	bt = cr
	goto w
y:
	fp = m.Env.PyObject_Str(m, ad)
	a = m.M
	if fp != 0 {
		goto bf
	}
	cl = 0
	cm = ad
	cn = cl
	co = R
	cp = cl
	cq = 742
	cr = cl
	goto x
a1:
	g8 = m.G35
	if bO == g8 {
		goto bg
	}
	g9 = m.G35
	ha = m.Env.PyType_IsSubtype(m, bO, g9)
	a = m.M
	if ha == 0 {
		goto bh
	}
bg:
	cY = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[5])))
	hc = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bS, hc)
	a = m.M
	if at == 0 {
		goto bi
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		z = at
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ + 1
	z = at
T:
	hg = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[6])))
	hh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if c3 == 0 {
		goto bj
	}
	hi = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, z, c2)
	a = m.M
	A = hi
bk:
	if A != 0 {
		goto bl
	}
	au = 0
	aP = au
	aQ = z
	aR = au
	aS = au
	aT = au
	aU = 744
	aV = au
	goto v
a2:
	gY = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[2])))
	cU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cU {
		R = bQ
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cU + 1
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2])))
	R = g0
bm:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = m.G36
	if g1 != g2 {
		goto bn
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g3&2 != 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		ad = d
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV + 1
	ad = d
	goto y
U:
	if y != 0 {
		goto bp
	}
	bR = 0
	q = bR
	r = bR
	s = bP
	t = bR
	u = R
	v = 742
	goto a
bn:
	g5 = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	y = g5
	goto U
bo:
	g4 = Fn598(m, d)
	a = m.M
	y = g4
	goto U
bp:
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g7 = m.G17
	if g6 != g7 {
		ad = y
		goto y
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		fD = y
		goto P
	}
	cX = cW + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	cs = y
	ct = cX
	bl = y
	goto S
V:
	I = 0
	J = 744
	goto b
W:
	I = 0
	J = dh
	goto b
X:
	fg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fg <= 1073741823 {
		goto bq
	}
	fh = 0
	q = bf
	r = bg
	s = fh
	t = fh
	u = bi
	v = bj
	goto a
c:
	bf = Z
	bg = aa
	bh = ab
	bi = 0
	bj = ac
	goto X
Y:
	Z = 0
	aa = fe
	ab = ff
	ac = 744
	goto c
Z:
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dp {
		goto aa
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dq
	if dq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	if do != 0 {
		goto ab
	}
	dr = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[3])))
	bW = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[5])))
	hv = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bW, hv)
	a = m.M
	if ax == 0 {
		goto br
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ds {
		C = ax
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds + 1
	C = ax
ac:
	hz = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[7])))
	hA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dw == 0 {
		goto bs
	}
	hB = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, C, dv)
	a = m.M
	D = hB
bt:
	if D != 0 {
		goto bu
	}
	a7 = 0
	cm = C
	cn = a7
	co = a7
	cp = a7
	cq = 744
	cr = a7
	goto x
bh:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr
	dk = 754
	hs = m.G10
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	aw = Fn400(m, ht, b+116, -2147483647)
	a = m.M
	if aw == bV {
		I = bV
		J = dk
		goto b
	}
	N = 0
	Fn402(m, aw, N, N)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		q = N
		r = N
		s = N
		t = N
		u = N
		v = dk
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	B = 0
	dn = 754
	if dm != 0 {
		q = B
		r = B
		s = B
		t = B
		u = B
		v = dn
		goto a
	}
	cC = B
	cD = B
	cE = aw
	cF = B
	cG = B
	cH = dn
	goto t
bi:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bv
	}
	hd = m.G11
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, c0, he)
	a = m.M
	if hf == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	c1 = Fn411(m, bS)
	a = m.M
	if c1 == 0 {
		goto V
	}
	z = c1
	goto T
bj:
	hj = m.Env.PyObject_GetAttr(m, z, c2)
	a = m.M
	A = hj
	goto bk
bl:
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hl = m.G43
	if hk == hl {
		goto bw
	}
	av = A
	S = 0
	da = b + 116
	db = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	w = Fn400(m, av, da, db)
	a = m.M
	if S == 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ae:
	dg = 0
	dh = 744
	if w == dg {
		goto W
	}
	hm = m.G31
	if w == hm {
		goto af
	}
	hn = m.G30
	if w == hn {
		goto af
	}
	ho = m.G5
	if w != ho {
		goto by
	}
af:
	hp = m.G31
	do = base.B2i32(w == hp)
	goto Z
bw:
	bT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c6 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c6 + 1
bz:
	c7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c7 + 1
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		goto ag
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c9
	if c9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	av = bT
	S = bU
	da = b + 112
	db = 2
	goto bx
by:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if di <= dj {
		do = dj
		goto Z
	}
	fe = di
	ff = w
	goto Y
bB:
	d2 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[3])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[5])))
	hM = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hL, b2, hM)
	a = m.M
	if aB == 0 {
		goto bC
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		E = aB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d3 + 1
	E = aB
ah:
	hQ = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[9])))
	hR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if d7 == 0 {
		goto bD
	}
	hS = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, E, d6)
	a = m.M
	F = hS
bE:
	if F != 0 {
		goto bF
	}
	a9 = 0
	cm = E
	cn = a9
	co = a9
	cp = a9
	cq = 746
	cr = a9
	goto x
ab:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + 1
bG:
	az = m.Env.PyObject_Repr(m, d)
	a = m.M
	if az != 0 {
		goto bH
	}
	a8 = 0
	aW = a8
	aX = a8
	aY = c
	aZ = a8
	a0 = a8
	a1 = 745
	goto u
br:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bI
	}
	hw = m.G11
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dt, hx)
	a = m.M
	if hy == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	du = Fn411(m, bW)
	a = m.M
	if du == 0 {
		I = dg
		J = dh
		goto b
	}
	C = du
	goto ac
bs:
	hC = m.Env.PyObject_GetAttr(m, C, dv)
	a = m.M
	D = hC
	goto bt
bu:
	dx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	hD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hE = m.G43
	if hD == hE {
		goto bJ
	}
	ay = D
	T = 0
	dD = b + 116
	dE = -2147483647
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	x = Fn400(m, ay, dD, dE)
	a = m.M
	if T == 0 {
		goto A
	}
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		goto A
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dG
	if dG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dH {
		goto aj
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI
	if dI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aj:
	bZ = 0
	if x != 0 {
		goto bL
	}
	I = bZ
	J = 744
	goto b
bJ:
	bX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dz {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dz + 1
bM:
	dA = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dA {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dA + 1
bN:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto ak
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	ay = bX
	T = bY
	dD = b + 112
	dE = 2
	goto bK
bL:
	hF = m.G31
	if x == hF {
		goto al
	}
	hG = m.G30
	if x == hG {
		goto al
	}
	hH = m.G5
	if x != hH {
		goto bO
	}
al:
	hI = m.G31
	dL = base.B2i32(x == hI)
bP:
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dM {
		goto am
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dN
	if dN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	if dL == 0 {
		goto bB
	}
	goto ab
bO:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dK < dJ {
		fe = dJ
		ff = x
		goto Y
	}
	dL = dK
	goto bP
bH:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hK = m.G43
	if hJ == hK {
		goto bQ
	}
	dT = b + 116
	dU = -2147483647
	U = 0
	aA = c
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	dV = Fn400(m, aA, dT, dU)
	a = m.M
	if U == 0 {
		goto B
	}
	dW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dW {
		goto B
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dX
	if dX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	dY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dY {
		goto an
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dZ
	if dZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d0 {
		goto ao
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d1
	if d1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ao:
	if dV != 0 {
		L = dV
		goto k
	}
	I = 0
	J = 745
	goto b
bQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dP + 1
bS:
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dQ + 1
bT:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto ap
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	dT = b + 112
	dU = 2
	U = b1
	aA = b0
	goto bR
C:
	I = ck
	J = 746
	goto b
bC:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bU
	}
	hN = m.G11
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, d4, hO)
	a = m.M
	if hP == 0 {
		ck = bZ
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	d5 = Fn411(m, b2)
	a = m.M
	if d5 == 0 {
		ck = bZ
		goto C
	}
	E = d5
	goto ah
bD:
	hT = m.Env.PyObject_GetAttr(m, E, d6)
	a = m.M
	F = hT
	goto bE
bF:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	hU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hV = m.G43
	if hU == hV {
		goto bV
	}
	aC = F
	V = 0
	ee = b + 116
	ef = -2147483646
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX
	h = Fn400(m, aC, ee, ef)
	a = m.M
	if V == 0 {
		goto D
	}
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		goto D
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	ei = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	b5 = 0
	if h == b5 {
		ck = b5
		goto C
	}
	hY = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[10])))
	if h != b6 {
		goto bX
	}
	W = 1
as:
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto at
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h7 = m.G36
	if h6 != h7 {
		goto bY
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h8&2 != 0 {
		goto bZ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		G = d
		goto au
	}
	er = eq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = er
	bb = d
	b8 = er
b0:
	if 1073741823 < b8 {
		G = bb
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b8 + 1
	G = bb
au:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = m.Env.PyObject_VectorcallMethod(m, id, b+112, int32(-2147483647), b9)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < es {
		goto E
	}
	ca = es + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	if ca != 0 {
		eu = ca
		goto b1
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		goto E
	}
	eu = et
b1:
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if f == 0 {
		fd = b9
		goto av
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ie = m.G21
	if ew == ie {
		goto b2
	}
	ig = m.G20
	if ew != ig {
		goto b3
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ex != 2 {
		aD = ex
		goto aw
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ez {
		eA = ey
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ez + 1
	ih = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eA = ih
b4:
	cb = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eB <= 1073741823 {
		eI = eB
		eJ = bc
		ce = cb
		goto ax
	}
	aE = bc
	aF = cb
ay:
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eK {
		g = aE
		e = aF
		goto m
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eL
	if eL == 0 {
		eS = aE
		eT = aF
		eU = f
		goto az
	}
	g = aE
	e = aF
m:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eV + 1
b5:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	X = m.Env.PyObject_VectorcallMethod(m, it, b+112, int32(-2147483647), ch)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		goto aA
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	if X != 0 {
		goto b6
	}
	fk = g
	fl = e
	fm = ch
	fn = 751
	goto a3
bV:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ea {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ea + 1
b7:
	eb = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eb {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eb + 1
b8:
	ec = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ec {
		goto aB
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ed
	if ed != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	aC = b3
	V = b4
	ee = b + 112
	ef = 3
	goto bW
bX:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hZ = m.G35
	if ek != hZ {
		goto b9
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	cI = i0
aC:
	W = base.F64_eq(cI, float64(1))
	goto as
aD:
	em = 0
	en = Fn424(m, el)
	a = m.M
	if em <= en {
		W = en
		goto as
	}
	Z = 0
	aa = em
	ab = h
	ac = 746
	goto c
ca:
	h5 = m.Env.PyObject_RichCompare(m, h, b6, int32(2))
	a = m.M
	el = h5
	goto aD
cb:
	h2 = m.G35
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+100))
	h4 = m.T0[h3].(func(*base.Module, int32, int32, int32) int32)(m, b6, h, 2)
	a = m.M
	el = h4
	goto aD
b9:
	h0 = m.G36
	if ek != h0 {
		goto ca
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b7&1 != 0 {
		cI = float64(0)
		goto aC
	}
	if 15 < uint32(b7) {
		goto cb
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = base.F64_convert_i32_s(h1 * (1 - b7&2))
	goto aC
av:
	I = fd
	J = 750
	goto b
aE:
	if ba == 0 {
		fd = b5
		goto av
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = ba
	b8 = ib
	goto b0
bY:
	ia = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	ba = ia
	goto aE
bZ:
	h9 = Fn598(m, d)
	a = m.M
	ba = h9
	goto aE
aF:
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto aG
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	iC = Fn555(m)
	a = m.M
	if iC != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e8
	fb = m.G1
	if O != 0 {
		goto cd
	}
	fc = 30796
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb + fc
	iD = m.G25
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fb+60307, b+32)
	a = m.M
cc:
	cj = 0
	ah = O
	ai = cj
	aj = 0
	ak = cj
	al = 750
	am = cj
	goto e
az:
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	g = eS
	e = eT
	goto m
cf:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto aH
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	if eO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	ip = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	O = m.T0[cf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if O != 0 {
		goto cg
	}
	e8 = 0
	goto aF
aI:
	eM = 0
	Z = eM
	aa = eM
	ab = f
	ac = 750
	goto c
b3:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto cf
	}
	goto aI
ax:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eI + 1
	aE = eJ
	aF = ce
	goto ay
ch:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eG {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eG + 1
ci:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= eH {
		aE = bd
		aF = cd
		goto ay
	}
	eI = eH
	eJ = bd
	ce = cd
	goto ax
aw:
	if aD < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ii = m.G1
	ij = m.G25
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, ii+124907, b)
	a = m.M
	goto aI
b2:
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eC == 2 {
		goto ch
	}
	aD = eC
	goto aw
cj:
	cc = 0
	eD = 750
	if !(cc <= aD) {
		Z = 0
		aa = cc
		ab = f
		ac = eD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	eE = m.G1
	if aD == 1 {
		goto ck
	}
	eF = 30796
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE + eF
	im = m.G25
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, eE+60307, b+16)
	a = m.M
	Z = 0
	aa = cc
	ab = f
	ac = eD
	goto c
ck:
	eF = 125401
	goto cl
cg:
	aG = m.T0[cf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aG == 0 {
		e8 = 1
		goto aF
	}
	eP = 0
	iq = m.T0[cf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ir = Fn558(m, iq)
	a = m.M
	if !(eP <= ir) {
		cg = 0
		aO = i
		bn = O
		bo = aG
		bp = cg
		bq = eP
		br = cg
		bs = 750
		bt = cg
		goto w
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eQ {
		g = O
		e = aG
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eR
	if eR != 0 {
		g = O
		e = aG
		goto m
	}
	eS = O
	eT = aG
	eU = i
	goto az
b6:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[13])))
	H = Fn394(m, X, iv, 1, 0)
	a = m.M
	if H == 0 {
		Z = g
		aa = e
		ab = X
		ac = 751
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eY {
		goto aJ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eZ
	if eZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[14])))
	iy = m.G5
	Y = m.Env.PyNumber_Power(m, ix, H, iy)
	a = m.M
	if Y == 0 {
		e0 = 0
		q = g
		r = e
		s = e0
		t = e0
		u = H
		v = 752
		goto a
	}
	e1 = 0
	l = Fn574(m, g, Y, e1)
	a = m.M
	if l == 0 {
		aP = 0
		aQ = Y
		aR = e1
		aS = H
		aT = e
		aU = 752
		aV = g
		goto v
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e2 {
		goto aK
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e3
	if e3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	iz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iA = m.G17
	if iz != iA {
		goto cm
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if e4 <= 1073741823 {
		goto cn
	}
	n = e
	j = l
	k = H
	aH = W
	o = g
	goto f
aL:
	if 1073741823 < ci {
		fy = g
		fz = e
		fA = be
		fB = H
		fC = W
		goto Q
	}
	e7 = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 == 0 {
		fs = l
		ft = g
		fu = e
		fv = be
		fw = H
		fx = W
		goto R
	}
	n = e
	j = be
	k = H
	aH = W
	o = g
	goto f
cm:
	e6 = m.Env.PyObject_Str(m, l)
	a = m.M
	if e6 != 0 {
		goto co
	}
	bf = g
	bg = e
	bh = l
	bi = H
	bj = 752
	goto X
cn:
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = e5
	ci = e5
	be = l
	goto aL
co:
	iB = *(*int32)(unsafe.Add(a, uint32(l)))
	ci = iB
	be = e6
	goto aL
cd:
	fc = 125401
	goto ce
bq:
	fi = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fi
	bk = 0
	if fi == bk {
		cC = bf
		cD = bg
		cE = bh
		cF = bk
		cG = bi
		cH = bj
		goto t
	}
	q = bf
	r = bg
	s = bk
	t = bk
	u = bi
	v = bj
	goto a
F:
	bu = n
	bv = 0
	bw = j
	bx = k
	by = 756
	bz = o
	goto l
bd:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto cp
	}
	iJ = m.G11
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, fH, iK)
	a = m.M
	if iL == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	fI = Fn411(m, cu)
	a = m.M
	if fI == 0 {
		goto F
	}
	p = fI
	goto O
be:
	aJ = m.Env.PyNumber_Negative(m, k)
	a = m.M
	if aJ == 0 {
		aO = ae
		bn = p
		bo = 0
		bp = j
		bq = k
		br = n
		bs = 756
		bt = o
		goto w
	}
	iM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iN = m.G43
	if iM == iN {
		goto cq
	}
	af = 0
	aK = p
	fN = b + 112 | 4
	fO = -2147483645
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	K = Fn400(m, aK, fN, fO)
	a = m.M
	if af == 0 {
		goto G
	}
	fP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fP {
		goto G
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fQ
	if fQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	fR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fR {
		goto aM
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fS
	if fS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	fV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fV {
		goto aO
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	if K == 0 {
		goto F
	}
	fX = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[3])))
	cx = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[15])))
	iP = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cx, iP)
	a = m.M
	if aL == 0 {
		goto cs
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fY < 1073741824 {
		goto ct
	}
	if c == aL {
		goto H
	}
aP:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f3 + 1
cu:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iV = m.G43
	if iU == iV {
		goto cv
	}
	f8 = b + 116
	f9 = -2147483647
	ag = 0
	aN = c
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	ga = Fn400(m, aN, f8, f9)
	a = m.M
	if ag == 0 {
		goto I
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gb {
		goto I
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gc
	if gc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	gd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gd {
		goto aQ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ge
	if ge != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	if ga == 0 {
		goto cx
	}
	an = ga
	ao = o
	ap = n
	aq = K
	ar = j
	as = k
	goto L
cq:
	cv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fJ {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fJ + 1
cy:
	fK = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fK {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fK + 1
cz:
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto aR
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fM
	if fM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	af = cw
	aK = cv
	fN = b + 112
	fO = 4
	goto cr
aS:
	bu = n
	bv = K
	bw = j
	bx = k
	by = 757
	bz = o
	goto l
H:
	f2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f2 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = f2 + 1
cA:
	an = K
	ao = o
	ap = n
	aq = K
	ar = j
	as = k
	goto L
aT:
	if 1073741823 < cz {
		goto aU
	}
	f1 = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f1
	if f1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	if c != aM {
		goto aP
	}
	goto H
cs:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto cB
	}
	iQ = m.G11
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, f0, iR)
	a = m.M
	if iS == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	cy = Fn411(m, cx)
	a = m.M
	if cy == 0 {
		goto aS
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cy)))
	aM = cy
	cz = iT
	goto aT
ct:
	fZ = fY + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fZ
	aM = aL
	cz = fZ
	goto aT
aU:
	if c != aM {
		goto aP
	}
	goto H
cv:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f4 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f4 + 1
cC:
	f5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = f5 + 1
cD:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto aV
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	if f7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	f8 = b + 112
	f9 = 2
	ag = cB
	aN = cA
	goto cw
cx:
	bu = n
	bv = K
	bw = j
	bx = k
	by = 760
	bz = o
	goto l
bc:
	bu = ak
	bv = 0
	bw = ai
	bx = aj
	by = al
	bz = am
	goto l
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, fr, n, bE, a2, a3, bF, a4, bG, a5, bH, a6, fs, ft, fu, fv int32
	var bI, fw, fx, fy, a7, fz, a8, bJ, bK, a9, bL, ba, bM, fA, bN, fB int32
	var fC, aa, fD, bO, bP, fE, fF, fG, E, bQ, o, bR, fH, bb, fI, ab int32
	var bS, bT, fJ, fK, fL, bU, F, fM, fN, au, K, bV, bW, bX, bY, fO int32
	var fP, bZ, fQ, bc, fR, b0, L, b1, ac, b2, ad, b3, b, b4, b5, b6 int32
	var b7, b8, b9, bd, ca, cb, fS, cc, fT, cd, fU, fV, A, ce, fW, fX int32
	var fY, fZ, cf, cg, ch, ci, be, av, cj, ck, cl, f0, cm, f1, cn, f2 int32
	var f3, B, f4, f5, f6, f7, co, cp, cq, cr, cs, ct, f8, bf, f9, ae int32
	var cu, cv, ga, gb, gc, cw, gd, cx, ge, cy, gf, gg, C, cz, gh, gi int32
	var gj, gk, cA, cB, cC, cD, cE, gl, cF, gm, cG, gn, gp, D, gq, gr int32
	var gs, gt, cH, cI, cJ, cK, cL, cM, gu, bg, gv, af, cN, cO, gw, gx int32
	var gy, cP, gz, cQ, gA, cR, gB, gC, c, cS, bh, gD, gE, d, cT, cU int32
	var bi, cV, bj, gF, gG, e, cW, cX, cY, gH, gI, gJ, gK, cZ, c0, c1 int32
	var gL, gM, gN, gO, c2, c3, c4, bk, c5, gP, c6, gQ, c7, gR, gS, N int32
	var c8, c9, da, aw, gT, db, gU, dc, gV, gW, ax, dd, p, gX, de, gY int32
	var df, gZ, g0, O, dg, dh, di, dj, ay, g1, dk, g2, dl, g3, g4, az int32
	var x, dm, dn, G, g5, g6, g7, g8, g9, bl, do, dp, ha, hb, hc, hd int32
	var dq, he, dr, hf, hg, hh, hi, ds, hj, hk, dt, hl, hm, hn, ho, du int32
	var dv, dw, hp, dx, dy, hq, hr, hs, ht, hu, hv, H, dz, bm, hw, hx int32
	var dA, dB, hy, hz, dC, bn, hA, hB, dD, dE, hC, hD, dF, bo, hE, hF int32
	var dG, dH, hG, hH, dI, bp, hI, hJ, dJ, dK, bq, hK, hL, dL, dM, hM int32
	var hN, dN, br, hO, hP, dO, dP, hQ, hR, dQ, bs, hS, hT, dR, dS, hU int32
	var hV, dT, bt, hW, hX, dU, dV, dW, bu, hY, hZ, dX, bv, dY, bw, h0 int32
	var h1, dZ, h2, d0, h3, d1, h4, h5, I, h6, d2, h7, d3, h8, h9, P int32
	var d4, d5, d6, d7, d8, d9, ia, ib, ic, id, ea, eb, ie, ec, ig, ed int32
	var ih, ii, J, ee, ij, ef, ik, eg, il, im, Q, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, in, io, ip, iq, et, eu, bx, ir, is int32
	var ev, ew, by, it, iu, ex, bz, iv, iw, ey, ez, bA, ix, iy, eA, bB int32
	var iz, iA, eB, eC, iB, iC, eD, iD, iE, eE, eF, iF, iG, eG, iH, iI int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aA, aB, aC, aD int32
	var aE, Y, ag, ah, ai, aj, ak, eT, eU, al, am, an, ao, Z, ap, aq int32
	var ar, as, eV, eW, aF, aG, aH, aI, aJ, aK, aL, bC, eX, eY, R, aM int32
	var eZ, aN, f, g, h, i, j, k, l, e0, q, r, s, t, u, v int32
	var w, aO, aP, aQ, aR, aS, aT, aU, e1, e2, S, T, U, V, W, X int32
	var e3, e4, e5, e6, e7, e8, e9, fa, y, z, fb, fc, aV, fd, fe, aW int32
	var ff, fg, aX, fh, fi, fj, aY, iJ, iK, iL, aZ, fk, fl, a0, fm, fn int32
	var a1, fo, fp, fq, at int32
	var iM, iN int64
	var iO float64
	_, _, _ = fD, fG, iL
	bD = 0
	fr = m.G0
	n = fr - 96
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(n)+80)) = 0
	bE = m.G1
	iM = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = iN
	if l3 == bD {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto m
	}
	if a2 == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 57372
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa + 30796
	fD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aE
	}
	bO = aa + 6360
aF:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bO
	if l2 < 2 {
		goto aG
	}
	bP = 3
aH:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bP
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aa+124823, n)
	a = m.M
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if a0 == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if a1 == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fo {
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fp
	if fp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	fq = m.G1
	Fn389(m, fq+57353, 2999, fq+2451)
	a = m.M
	at = 0
g:
	m.G0 = n + 96
	return at
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+80))
	if aZ == 0 {
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fk {
		goto f
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fl
	if fl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(n+48))) = fj
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aY + 57372
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aY + 7330
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aY + 30796
	iJ = m.G10
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, aY+124823, n+32)
	a = m.M
	goto m
e:
	E = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ + 1
aI:
	o = *(*int32)(unsafe.Add(a, uint32(n)+80))
	bR = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[18])))
	fI = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bb, fI)
	a = m.M
	if ab == 0 {
		goto aJ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		F = ab
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS + 1
	F = ab
C:
	fM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fN = m.G43
	if fM != fN {
		goto aK
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)+8))
	K = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bV + 1
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW + 1
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto D
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	fO = m.G31
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = fO
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = K
	fP = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[19])))
	if bZ == 0 {
		goto aN
	}
	L = bZ
	b1 = n + 64
	ac = au
	b2 = 2
	ad = K
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b3 + 1
aP:
	b = m.Env.PyObject_Vectorcall(m, ac, b1, b2, L)
	a = m.M
	if ad == 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto E
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b9
	if b9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	bd = 0
	if b == bd {
		eZ = bd
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	fS = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[20])))
	fT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if cd == 0 {
		goto aQ
	}
	fU = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, o, cc)
	a = m.M
	A = fU
aR:
	ce = 3009
	if A == 0 {
		R = ce
		goto d
	}
	fW = m.G31
	if A == fW {
		goto I
	}
	fX = m.G30
	if A == fX {
		goto I
	}
	fY = m.G5
	if A != fY {
		goto aS
	}
I:
	fZ = m.G31
	cj = base.B2i32(A == fZ)
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if cj == 0 {
		goto K
	}
	f0 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[20])))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cn == 0 {
		goto aU
	}
	f2 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, b, cm)
	a = m.M
	B = f2
aV:
	if B == 0 {
		R = ce
		goto d
	}
	f4 = m.G31
	if B == f4 {
		goto L
	}
	f5 = m.G30
	if B == f5 {
		goto L
	}
	f6 = m.G5
	if B != f6 {
		goto aW
	}
L:
	f7 = m.G31
	cq = base.B2i32(B == f7)
aX:
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		goto M
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if cq != 0 {
		goto K
	}
	ct = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[21])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bf, f9)
	a = m.M
	if ae == 0 {
		goto aY
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		y = ae
		z = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu + 1
	y = ae
	z = b
c:
	fb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+80))
	if aV == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if aW == 0 {
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ff {
		goto r
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fg
	if fg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if aX == 0 {
		at = y
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fh {
		at = y
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fi
	if fi != 0 {
		at = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	at = y
	goto g
x:
	switch l2 + -2 {
	case 0:
		bK = 1
		goto O
	case 1:
		goto aZ
	default:
		goto aD
	}
y:
	a6 = 0
	fs = m.G1
	ft = Fn526(m, l3, l1+l2<<2, n+64, a6, n+80, l2, a2, fs+57372, a6)
	a = m.M
	if ft < a6 {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if fu != 0 {
		goto a0
	}
	fv = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < bI {
		goto a1
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = bI + 1
a1:
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = fx
a0:
	if 1 < uint32(l2) {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n+80+l2<<2)))
	if fy == 0 {
		fj = l2
		goto B
	}
	a7 = l2 + 1
	if a7 == 2 {
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(n+80+a7<<2)))
	if fz == 0 {
		fj = a7
		goto B
	}
	goto e
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = a5
	goto y
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bG + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = a4
	goto z
aC:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = a3
	goto A
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bL {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bL + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bM + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = ba
	if bK == 0 {
		goto e
	}
	fA = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < bN {
		goto a7
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = bN + 1
a7:
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = fC
	goto e
aZ:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bJ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = a8
	bK = 0
	goto O
aE:
	bO = aa + 7330
	goto aF
aG:
	bP = 2
	goto aH
h:
	if W == 0 {
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e3 {
		goto s
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e4
	if e4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto t
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e6
	if e6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e7 {
		goto u
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e8
	if e8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if V == 0 {
		y = T
		z = U
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e9 {
		y = T
		z = U
		goto c
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fa
	if fa != 0 {
		y = T
		z = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	y = T
	z = U
	goto c
P:
	e1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e1 {
		S = aO
		T = aP
		U = aQ
		V = aR
		W = aT
		X = aU
		goto h
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e2
	if e2 != 0 {
		S = aO
		T = aP
		U = aQ
		V = aR
		W = aT
		X = aU
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	S = aO
	T = aP
	U = aQ
	V = aR
	W = aT
	X = aU
	goto h
b:
	if u == 0 {
		S = q
		T = r
		U = s
		V = t
		W = v
		X = w
		goto h
	}
	aO = q
	aP = r
	aQ = s
	aR = t
	aS = u
	aT = v
	aU = w
	goto P
a:
	e0 = m.G1
	Fn389(m, e0+57353, k, e0+2451)
	a = m.M
	q = f
	r = 0
	s = g
	t = h
	u = i
	v = j
	w = l
	goto b
G:
	aN = 0
	f = aN
	g = E
	h = eZ
	i = aN
	j = aN
	k = 3006
	l = aN
	goto a
Q:
	eZ = 0
	goto G
aJ:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a9
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, bT, fK)
	a = m.M
	if fL == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bU = Fn411(m, bb)
	a = m.M
	if bU == 0 {
		goto Q
	}
	F = bU
	goto C
d:
	aM = 0
	f = aM
	g = b
	h = bd
	i = aM
	j = aM
	k = R
	l = aM
	goto a
R:
	bC = 0
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eX {
		f = aF
		g = aH
		h = bC
		i = aI
		j = aJ
		k = aK
		l = aL
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eY
	if eY != 0 {
		f = aF
		g = aH
		h = bC
		i = aI
		j = aJ
		k = aK
		l = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	f = aF
	g = aH
	h = bC
	i = aI
	j = aJ
	k = aK
	l = aL
	goto a
i:
	eV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eV {
		goto S
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	if eW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	if an != 0 {
		aF = am
		aG = an
		aH = ao
		aI = ap
		aJ = aq
		aK = ar
		aL = as
		goto R
	}
	f = am
	g = ao
	h = 0
	i = ap
	j = aq
	k = ar
	l = as
	goto a
j:
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto T
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	al = 0
	if ag == al {
		f = al
		g = b
		h = al
		i = ah
		j = ai
		k = aj
		l = ak
		goto a
	}
	am = al
	an = al
	ao = b
	Z = ag
	ap = ah
	aq = ai
	ar = aj
	as = ak
	goto i
k:
	Y = aA
	ag = 0
	ah = aB
	ai = aC
	aj = aD
	ak = aE
	goto j
U:
	eS = 0
	aA = eP
	aB = eQ
	aC = eS
	aD = eR
	aE = eS
	goto k
V:
	eP = eN
	eQ = eO
	eR = 3009
	goto U
W:
	R = 3010
	goto d
X:
	eP = eL
	eQ = eM
	eR = 3011
	goto U
Y:
	R = 3012
	goto d
Z:
	f = 0
	g = b
	h = eK
	i = c
	j = d
	k = 3018
	l = e
	goto a
aa:
	f = 0
	g = b
	h = eJ
	i = c
	j = d
	k = 3021
	l = e
	goto a
ab:
	aF = p
	aG = eI
	aH = b
	aI = c
	aJ = d
	aK = 3022
	aL = e
	goto R
ac:
	if eF == 0 {
		goto ba
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[22])))
	eG = Fn383(m, iG)
	a = m.M
	if eG != 0 {
		q = p
		r = eG
		s = b
		t = x
		u = c
		v = d
		w = e
		goto b
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3025
	l = e
	goto a
ad:
	if eC == 0 {
		goto bb
	}
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[21])))
	eD = Fn383(m, iC)
	a = m.M
	if eD != 0 {
		q = p
		r = eD
		s = b
		t = x
		u = c
		v = d
		w = e
		goto b
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3030
	l = e
	goto a
ae:
	if ez == 0 {
		goto bc
	}
	bA = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[22])))
	eA = Fn383(m, iy)
	a = m.M
	if eA == bA {
		goto bd
	}
	q = 0
	r = eA
	s = b
	t = bA
	u = c
	v = d
	w = e
	goto b
be:
	eo = Fn561(m, J, Q)
	a = m.M
	if 0 <= eo {
		goto bf
	}
	Y = Q
	ag = J
	ah = c
	ai = d
	aj = 3064
	ak = e
	goto j
af:
	en = 0
	am = en
	an = en
	ao = eh
	Z = ei
	ap = ej
	aq = ek
	ar = el
	as = em
	goto i
v:
	av = 0
	am = av
	an = av
	ao = E
	Z = au
	ap = 0
	aq = av
	ar = 3006
	as = av
	goto i
bg:
	be = 0
	eh = E
	ei = F
	ej = be
	ek = be
	el = 3006
	em = be
	goto af
aN:
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto v
aK:
	fQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = fQ
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = E
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = bc
	fR = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[19])))
	if b0 == bc {
		goto bg
	}
	L = b0
	b1 = n + 68
	ac = F
	b2 = -2147483647
	ad = bc
	goto aO
aQ:
	fV = m.Env.PyObject_GetAttr(m, o, cc)
	a = m.M
	A = fV
	goto aR
aS:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if cf <= cg {
		cj = cg
		goto aT
	}
	eN = A
	eO = cf
	goto V
K:
	gd = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[20])))
	ge = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cy == 0 {
		goto bh
	}
	gf = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, o, cx)
	a = m.M
	C = gf
bi:
	cz = 3011
	if C == 0 {
		R = cz
		goto d
	}
	gh = m.G31
	if C == gh {
		goto ag
	}
	gi = m.G30
	if C == gi {
		goto ag
	}
	gj = m.G5
	if C != gj {
		goto bj
	}
ag:
	gk = m.G31
	cC = base.B2i32(C == gk)
bk:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto ah
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	if cC != 0 {
		goto ai
	}
	gl = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[20])))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cG == 0 {
		goto bl
	}
	gn = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, b, cF)
	a = m.M
	D = gn
bm:
	if D == 0 {
		R = cz
		goto d
	}
	gq = m.G31
	if D == gq {
		goto aj
	}
	gr = m.G30
	if D == gr {
		goto aj
	}
	gs = m.G5
	if D != gs {
		goto bn
	}
aj:
	gt = m.G31
	cJ = base.B2i32(D == gt)
bo:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	if cJ == 0 {
		goto ai
	}
	cM = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[3])))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[22])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bg, gv)
	a = m.M
	if af == 0 {
		goto bp
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		y = af
		z = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cN + 1
	y = af
	z = b
	goto c
aU:
	f3 = m.Env.PyObject_GetAttr(m, b, cm)
	a = m.M
	B = f3
	goto aV
aW:
	co = 0
	cp = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if cp < co {
		eN = B
		eO = co
		goto V
	}
	cq = cp
	goto aX
aY:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bq
	}
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cv, gb)
	a = m.M
	if gc == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cw = Fn411(m, bf)
	a = m.M
	if cw != 0 {
		y = cw
		z = b
		goto c
	}
	goto W
bh:
	gg = m.Env.PyObject_GetAttr(m, o, cx)
	a = m.M
	C = gg
	goto bi
bj:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if cB < cA {
		eL = C
		eM = cA
		goto X
	}
	cC = cB
	goto bk
ai:
	gz = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[20])))
	gA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cR == 0 {
		goto br
	}
	gB = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, o, cQ)
	a = m.M
	c = gB
bs:
	if c != 0 {
		goto bt
	}
	R = 3013
	goto d
bl:
	gp = m.Env.PyObject_GetAttr(m, b, cF)
	a = m.M
	D = gp
	goto bm
bn:
	cH = 0
	cI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if cI < cH {
		eL = D
		eM = cH
		goto X
	}
	cJ = cI
	goto bo
bp:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bu
	}
	gw = m.G11
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, cO, gx)
	a = m.M
	if gy == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cP = Fn411(m, bg)
	a = m.M
	if cP != 0 {
		y = cP
		z = b
		goto c
	}
	goto Y
br:
	gC = m.Env.PyObject_GetAttr(m, o, cQ)
	a = m.M
	c = gC
	goto bs
bt:
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cS + 1
bv:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bh
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = o
	d = m.Env.PyObject_VectorcallMethod(m, gE, n+64, int32(-2147483647), bh)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if d == 0 {
		bi = 0
		f = bi
		g = b
		h = bh
		i = c
		j = bi
		k = 3016
		l = bi
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 1
bw:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bj
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = b
	e = m.Env.PyObject_VectorcallMethod(m, gG, n+64, int32(-2147483647), bj)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	if e == 0 {
		cY = 0
		f = cY
		g = b
		h = bj
		i = c
		j = d
		k = 3017
		l = cY
		goto a
	}
	gH = m.G31
	if d == gH {
		goto an
	}
	gI = m.G30
	if d == gI {
		goto an
	}
	gJ = m.G5
	if d != gJ {
		goto bx
	}
an:
	gK = m.G31
	c1 = base.B2i32(d == gK)
by:
	if c1 != 0 {
		goto bz
	}
	gL = m.G31
	if e == gL {
		goto ao
	}
	gM = m.G30
	if e == gM {
		goto ao
	}
	gN = m.G5
	if e != gN {
		goto bA
	}
ao:
	gO = m.G31
	c4 = base.B2i32(e == gO)
bB:
	if c4 == 0 {
		goto w
	}
bz:
	bk = 0
	c5 = Fn393(m, d, e)
	a = m.M
	if bk <= c5 {
		goto bC
	}
	f = 0
	g = b
	h = bk
	i = c
	j = d
	k = 3019
	l = e
	goto a
bx:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c0 < cZ {
		eK = cZ
		goto Z
	}
	c1 = c0
	goto by
w:
	dV = 0
	dW = Fn575(m, o, b)
	a = m.M
	if dV <= dW {
		goto bD
	}
	f = 0
	g = b
	h = dV
	i = c
	j = d
	k = 3054
	l = e
	goto a
bA:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if c3 < c2 {
		eK = c2
		goto Z
	}
	c4 = c3
	goto bB
bC:
	if c5 == 0 {
		goto bE
	}
	gP = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[24])))
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c7 == 0 {
		goto bF
	}
	gR = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, o, c6)
	a = m.M
	N = gR
bG:
	if N == 0 {
		eJ = bk
		goto aa
	}
	c8 = m.Env.PyObject_Size(m, N)
	a = m.M
	if c8 != -1 {
		goto bH
	}
	aA = N
	aB = c
	aC = d
	aD = 3021
	aE = e
	goto k
bE:
	hl = m.G31
	if c == hl {
		goto ap
	}
	hm = m.G30
	if c == hm {
		goto ap
	}
	hn = m.G5
	if c != hn {
		goto bI
	}
ap:
	ho = m.G31
	dw = base.B2i32(c == ho)
bJ:
	hp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[13])))
	if d != dx {
		goto bK
	}
	H = 1
l:
	if dw == 0 {
		goto bL
	}
	dz = 0
	if dz <= H {
		goto bM
	}
	f = 0
	g = b
	h = dz
	i = c
	j = d
	k = 3036
	l = e
	goto a
bF:
	gS = m.Env.PyObject_GetAttr(m, o, c6)
	a = m.M
	N = gS
	goto bG
bH:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	aw = m.Env.PyLong_FromSsize_t(m, c8)
	a = m.M
	if aw == 0 {
		eJ = 0
		goto aa
	}
	gT = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[24])))
	gU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dc == 0 {
		goto bN
	}
	gV = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, o, db)
	a = m.M
	ax = gV
bO:
	dd = 3021
	if ax == 0 {
		aA = aw
		aB = c
		aC = d
		aD = dd
		aE = e
		goto k
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		Y = aw
		ag = ax
		ah = c
		ai = d
		aj = dd
		ak = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aw
	gX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[24])))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if df == 0 {
		goto bP
	}
	gZ = m.T0[df].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	O = gZ
bQ:
	dg = 0
	if O != 0 {
		goto bR
	}
	f = p
	g = b
	h = dg
	i = c
	j = d
	k = 3022
	l = e
	goto a
bN:
	gW = m.Env.PyObject_GetAttr(m, o, db)
	a = m.M
	ax = gW
	goto bO
bP:
	g0 = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	O = g0
	goto bQ
bR:
	dh = m.Env.PyObject_Size(m, O)
	a = m.M
	if dh == -1 {
		eI = O
		goto ab
	}
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto ar
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dj
	if dj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	ay = m.Env.PyLong_FromSsize_t(m, dh)
	a = m.M
	if ay == 0 {
		f = p
		g = b
		h = dg
		i = c
		j = d
		k = 3022
		l = e
		goto a
	}
	g1 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[24])))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dl == 0 {
		goto bS
	}
	g3 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, b, dk)
	a = m.M
	az = g3
bT:
	if az == 0 {
		eI = ay
		goto ab
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x != 0 {
		goto bU
	}
	am = p
	an = ay
	ao = b
	Z = az
	ap = c
	aq = d
	ar = 3022
	as = e
	goto i
bS:
	g4 = m.Env.PyObject_GetAttr(m, b, dk)
	a = m.M
	az = g4
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ay
	dm = 3023
	dn = 0
	G = m.Env.PyObject_RichCompare(m, p, x, dn)
	a = m.M
	if G == dn {
		f = p
		g = b
		h = x
		i = c
		j = d
		k = dm
		l = e
		goto a
	}
	g5 = m.G31
	if G == g5 {
		goto as
	}
	g6 = m.G30
	if G == g6 {
		goto as
	}
	g7 = m.G5
	if G != g7 {
		goto bV
	}
as:
	g8 = m.G31
	bl = base.B2i32(G == g8)
bW:
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto at
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	if bl < 0 {
		f = p
		g = b
		h = x
		i = c
		j = d
		k = dm
		l = e
		goto a
	}
	if bl == 0 {
		goto bX
	}
	ha = m.G31
	if c == ha {
		goto au
	}
	hb = m.G30
	if c == hb {
		goto au
	}
	hc = m.G5
	if c != hc {
		goto bY
	}
au:
	hd = m.G31
	eF = base.B2i32(c == hd)
	goto ac
bV:
	g9 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bl = g9
	goto bW
bX:
	he = m.Env.PyObject_RichCompare(m, p, x, int32(4))
	a = m.M
	dr = Fn424(m, he)
	a = m.M
	if 0 <= dr {
		goto bZ
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3028
	l = e
	goto a
bY:
	dq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dq {
		eF = dq
		goto ac
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3024
	l = e
	goto a
bZ:
	if dr == 0 {
		goto b0
	}
	hf = m.G31
	if c == hf {
		goto av
	}
	hg = m.G30
	if c == hg {
		goto av
	}
	hh = m.G5
	if c != hh {
		goto b1
	}
av:
	hi = m.G31
	eC = base.B2i32(c == hi)
	goto ad
b0:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[25])))
	dt = Fn383(m, hk)
	a = m.M
	if dt != 0 {
		aO = p
		aP = dt
		aQ = b
		aR = x
		aS = c
		aT = d
		aU = e
		goto P
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3033
	l = e
	goto a
b1:
	ds = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ds {
		eC = ds
		goto ad
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3029
	l = e
	goto a
bI:
	du = 0
	dv = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if du <= dv {
		dw = dv
		goto bJ
	}
	f = 0
	g = b
	h = du
	i = c
	j = d
	k = 3035
	l = e
	goto a
bK:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hq = m.G36
	if dy != hq {
		goto b2
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hr&-6 == 8 {
		goto b3
	}
	H = 0
	goto l
b2:
	ht = m.G35
	if dy != ht {
		goto b4
	}
	iO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	H = base.F64_eq(iO, float64(1))
	goto l
b3:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = base.B2i32(hs == 1)
	goto l
b4:
	hu = m.Env.PyObject_RichCompare(m, d, dx, int32(2))
	a = m.M
	hv = Fn424(m, hu)
	a = m.M
	H = hv
	goto l
bL:
	dK = 0
	if dK <= H {
		goto b5
	}
	f = 0
	g = b
	h = dK
	i = c
	j = d
	k = 3045
	l = e
	goto a
bM:
	if H == 0 {
		goto b6
	}
	bm = 0
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[21])))
	dA = Fn383(m, hx)
	a = m.M
	if dA == bm {
		goto b7
	}
	q = 0
	r = dA
	s = b
	t = bm
	u = c
	v = d
	w = e
	goto b
b6:
	dB = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[13])))
	dC = Fn548(m, e, hz, 1)
	a = m.M
	if dB <= dC {
		goto b8
	}
	f = 0
	g = b
	h = dB
	i = c
	j = d
	k = 3038
	l = e
	goto a
b7:
	f = 0
	g = b
	h = bm
	i = c
	j = d
	k = 3037
	l = e
	goto a
b8:
	if dC == 0 {
		goto b9
	}
	bn = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[22])))
	dD = Fn383(m, hB)
	a = m.M
	if dD == bn {
		goto ca
	}
	q = 0
	r = dD
	s = b
	t = bn
	u = c
	v = d
	w = e
	goto b
b9:
	dE = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[26])))
	dF = Fn548(m, d, hD, 2)
	a = m.M
	if dE <= dF {
		goto cb
	}
	f = 0
	g = b
	h = dE
	i = c
	j = d
	k = 3040
	l = e
	goto a
ca:
	f = 0
	g = b
	h = bn
	i = c
	j = d
	k = 3039
	l = e
	goto a
cb:
	if dF == 0 {
		goto cc
	}
	bo = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[21])))
	dG = Fn383(m, hF)
	a = m.M
	if dG == bo {
		goto cd
	}
	q = 0
	r = dG
	s = b
	t = bo
	u = c
	v = d
	w = e
	goto b
cc:
	dH = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[26])))
	dI = Fn548(m, e, hH, 2)
	a = m.M
	if dH <= dI {
		goto ce
	}
	f = 0
	g = b
	h = dH
	i = c
	j = d
	k = 3042
	l = e
	goto a
cd:
	f = 0
	g = b
	h = bo
	i = c
	j = d
	k = 3041
	l = e
	goto a
ce:
	if dI == 0 {
		goto w
	}
	bp = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[22])))
	dJ = Fn383(m, hJ)
	a = m.M
	if dJ != bp {
		q = 0
		r = dJ
		s = b
		t = bp
		u = c
		v = d
		w = e
		goto b
	}
	f = 0
	g = b
	h = bp
	i = c
	j = d
	k = 3043
	l = e
	goto a
b5:
	if H == 0 {
		goto cf
	}
	bq = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[22])))
	dL = Fn383(m, hL)
	a = m.M
	if dL == bq {
		goto cg
	}
	q = 0
	r = dL
	s = b
	t = bq
	u = c
	v = d
	w = e
	goto b
cf:
	dM = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[13])))
	dN = Fn548(m, e, hN, 1)
	a = m.M
	if dM <= dN {
		goto ch
	}
	f = 0
	g = b
	h = dM
	i = c
	j = d
	k = 3047
	l = e
	goto a
cg:
	f = 0
	g = b
	h = bq
	i = c
	j = d
	k = 3046
	l = e
	goto a
ch:
	if dN == 0 {
		goto ci
	}
	br = 0
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[21])))
	dO = Fn383(m, hP)
	a = m.M
	if dO == br {
		goto cj
	}
	q = 0
	r = dO
	s = b
	t = br
	u = c
	v = d
	w = e
	goto b
ci:
	dP = 0
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[26])))
	dQ = Fn548(m, d, hR, 2)
	a = m.M
	if dP <= dQ {
		goto ck
	}
	f = 0
	g = b
	h = dP
	i = c
	j = d
	k = 3049
	l = e
	goto a
cj:
	f = 0
	g = b
	h = br
	i = c
	j = d
	k = 3048
	l = e
	goto a
ck:
	if dQ == 0 {
		goto cl
	}
	bs = 0
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[22])))
	dR = Fn383(m, hT)
	a = m.M
	if dR == bs {
		goto cm
	}
	q = 0
	r = dR
	s = b
	t = bs
	u = c
	v = d
	w = e
	goto b
cl:
	dS = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[26])))
	dT = Fn548(m, e, hV, 2)
	a = m.M
	if dS <= dT {
		goto cn
	}
	f = 0
	g = b
	h = dS
	i = c
	j = d
	k = 3051
	l = e
	goto a
cm:
	f = 0
	g = b
	h = bs
	i = c
	j = d
	k = 3050
	l = e
	goto a
cn:
	if dT == 0 {
		goto w
	}
	bt = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[21])))
	dU = Fn383(m, hX)
	a = m.M
	if dU != bt {
		q = 0
		r = dU
		s = b
		t = bt
		u = c
		v = d
		w = e
		goto b
	}
	f = 0
	g = b
	h = bt
	i = c
	j = d
	k = 3052
	l = e
	goto a
bD:
	if dW == 0 {
		goto co
	}
	bu = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[21])))
	dX = Fn383(m, hZ)
	a = m.M
	if dX == bu {
		goto cp
	}
	q = 0
	r = dX
	s = b
	t = bu
	u = c
	v = d
	w = e
	goto b
co:
	bv = 0
	dY = Fn561(m, o, b)
	a = m.M
	if bv <= dY {
		goto cq
	}
	f = 0
	g = b
	h = bv
	i = c
	j = d
	k = 3056
	l = e
	goto a
cp:
	f = 0
	g = b
	h = bu
	i = c
	j = d
	k = 3055
	l = e
	goto a
cq:
	if dY == 0 {
		goto cr
	}
	bw = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[22])))
	dZ = Fn383(m, h1)
	a = m.M
	if dZ == bw {
		goto cs
	}
	q = 0
	r = dZ
	s = b
	t = bw
	u = c
	v = d
	w = e
	goto b
cr:
	h2 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[27])))
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if d1 == 0 {
		goto ct
	}
	h4 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, o, d0)
	a = m.M
	I = h4
cu:
	if I != 0 {
		goto cv
	}
	f = 0
	g = b
	h = bv
	i = c
	j = d
	k = 3059
	l = e
	goto a
cs:
	f = 0
	g = b
	h = bw
	i = c
	j = d
	k = 3057
	l = e
	goto a
ct:
	h5 = m.Env.PyObject_GetAttr(m, o, d0)
	a = m.M
	I = h5
	goto cu
cv:
	h6 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[27])))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if d3 == 0 {
		goto cw
	}
	h8 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, b, d2)
	a = m.M
	P = h8
cx:
	d4 = 3059
	if P == 0 {
		aA = I
		aB = c
		aC = d
		aD = d4
		aE = e
		goto k
	}
	d5 = Fn575(m, I, P)
	a = m.M
	if d5 < 0 {
		Y = I
		ag = P
		ah = c
		ai = d
		aj = d4
		ak = e
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if d5 == 0 {
		goto cy
	}
	ia = m.G31
	if c == ia {
		goto ay
	}
	ib = m.G30
	if c == ib {
		goto ay
	}
	ic = m.G5
	if c != ic {
		goto cz
	}
ay:
	id = m.G31
	ez = base.B2i32(c == id)
	goto ae
cw:
	h9 = m.Env.PyObject_GetAttr(m, b, d2)
	a = m.M
	P = h9
	goto cx
cy:
	ie = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[27])))
	ig = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if ed == 0 {
		goto cA
	}
	ih = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, o, ec)
	a = m.M
	J = ih
cB:
	if J != 0 {
		goto cC
	}
	ee = 0
	f = ee
	g = b
	h = ee
	i = c
	j = d
	k = 3064
	l = e
	goto a
cz:
	ea = 0
	eb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ea <= eb {
		ez = eb
		goto ae
	}
	f = 0
	g = b
	h = ea
	i = c
	j = d
	k = 3060
	l = e
	goto a
cA:
	ii = m.Env.PyObject_GetAttr(m, o, ec)
	a = m.M
	J = ii
	goto cB
cC:
	ij = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[27])))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if eg == 0 {
		goto cD
	}
	il = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, b, ef)
	a = m.M
	Q = il
cE:
	if Q != 0 {
		goto be
	}
	eh = b
	ei = J
	ej = c
	ek = d
	el = 3064
	em = e
	goto af
cD:
	im = m.Env.PyObject_GetAttr(m, b, ef)
	a = m.M
	Q = im
	goto cE
bf:
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto az
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	er = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < er {
		goto aA
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = es
	if es != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if eo == 0 {
		goto cF
	}
	in = m.G31
	if c == in {
		goto aB
	}
	io = m.G30
	if c == io {
		goto aB
	}
	ip = m.G5
	if c != ip {
		goto cG
	}
aB:
	iq = m.G31
	ew = base.B2i32(c == iq)
cH:
	if ew == 0 {
		goto cI
	}
	by = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[21])))
	ex = Fn383(m, iu)
	a = m.M
	if ex == by {
		goto cJ
	}
	q = 0
	r = ex
	s = b
	t = by
	u = c
	v = d
	w = e
	goto b
cF:
	bx = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[25])))
	ev = Fn383(m, is)
	a = m.M
	if ev == bx {
		goto cK
	}
	q = 0
	r = ev
	s = b
	t = bx
	u = c
	v = d
	w = e
	goto b
cG:
	et = 0
	eu = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if et <= eu {
		ew = eu
		goto cH
	}
	f = 0
	g = b
	h = et
	i = c
	j = d
	k = 3065
	l = e
	goto a
cK:
	f = 0
	g = b
	h = bx
	i = c
	j = d
	k = 3069
	l = e
	goto a
cI:
	bz = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[22])))
	ey = Fn383(m, iw)
	a = m.M
	if ey == bz {
		goto cL
	}
	q = 0
	r = ey
	s = b
	t = bz
	u = c
	v = d
	w = e
	goto b
cJ:
	f = 0
	g = b
	h = by
	i = c
	j = d
	k = 3066
	l = e
	goto a
cL:
	f = 0
	g = b
	h = bz
	i = c
	j = d
	k = 3068
	l = e
	goto a
bc:
	bB = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[21])))
	eB = Fn383(m, iA)
	a = m.M
	if eB == bB {
		goto cM
	}
	q = 0
	r = eB
	s = b
	t = bB
	u = c
	v = d
	w = e
	goto b
bd:
	f = 0
	g = b
	h = bA
	i = c
	j = d
	k = 3061
	l = e
	goto a
cM:
	f = 0
	g = b
	h = bB
	i = c
	j = d
	k = 3063
	l = e
	goto a
bb:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[22])))
	eE = Fn383(m, iE)
	a = m.M
	if eE != 0 {
		q = p
		r = eE
		s = b
		t = x
		u = c
		v = d
		w = e
		goto b
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3032
	l = e
	goto a
ba:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[21])))
	eH = Fn383(m, iI)
	a = m.M
	if eH != 0 {
		q = p
		r = eH
		s = b
		t = x
		u = c
		v = d
		w = e
		goto b
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3027
	l = e
	goto a
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, fZ, c, b5, bo, bp, b6, bq, b7, br, b8, bs, f0, f1, b9, f2 int32
	var ca, f3, cb, aW, f4, bt, f5, aX, cc, bu, bv, cd, bw, ce, f6, cf int32
	var f7, cg, ac, f8, ch, ci, f9, ga, gb, n, d, b, cj, ck, cl, gc int32
	var bx, gd, ad, cm, cn, ge, gf, gg, co, I, cp, cq, cr, aY, cs, ct int32
	var cu, gh, by, gi, ae, cv, cw, gj, gk, gl, cx, w, gm, cy, gn, cz int32
	var gp, gq, J, cA, cB, cC, cD, cE, gr, cF, gs, cG, gt, gu, o, gv int32
	var gw, gx, gy, cH, cI, gz, gA, gB, cJ, gC, cK, cL, cM, gD, bz, gE int32
	var af, cN, cO, gF, gG, gH, cP, x, gI, cQ, gJ, cR, gK, gL, K, cS int32
	var cT, cU, cV, cW, gM, cX, gN, cY, gO, gP, p, gQ, cZ, c0, gR, gS int32
	var gT, c1, gU, c2, aZ, c3, c4, gV, c5, gW, c6, gX, gY, bA, c7, c8 int32
	var i, c9, gZ, g0, g1, da, g2, bB, g3, ag, db, dc, g4, g5, g6, dd int32
	var g7, bC, de, g8, g9, y, ha, hb, bD, bE, df, dg, dh, di, ah, U int32
	var dj, dk, dl, h, dm, dn, do, dp, hc, dq, dr, hd, ds, he, dt, hf int32
	var hg, G, du, hh, bF, hi, ai, dv, dw, hj, hk, hl, dx, L, hm, hn int32
	var ho, dy, dz, dA, dB, dC, dD, hp, bG, hq, aj, dE, dF, hr, hs, ht int32
	var dG, V, dH, hu, hv, a0, dI, dJ, dK, dL, dM, dN, dO, dP, hw, bH int32
	var hx, ak, dQ, dR, hy, hz, hA, dS, z, hB, dT, hC, dU, hD, hE, A int32
	var dV, dW, hF, hG, bI, bJ, dX, dY, dZ, d0, al, d1, W, d2, bK, d3 int32
	var d4, d5, d6, a1, d7, d8, X, d9, ea, eb, ec, ed, hH, bL, hI, am int32
	var ee, ef, hJ, hK, hL, eg, j, hM, eh, hN, ei, hO, hP, t, bM, hQ int32
	var ej, hR, ek, hS, hT, k, an, el, em, hU, hV, en, eo, ep, eq, hW int32
	var bN, a2, er, B, hX, es, hY, et, hZ, h0, N, q, eu, ev, ew, ex int32
	var h1, h2, ey, ez, eA, h3, bO, a3, eB, H, h4, eC, h5, eD, h6, h7 int32
	var Y, eE, C, D, E, F, eF, eG, bP, eH, eI, bQ, h8, h9, bR, bS int32
	var eJ, eK, eL, eM, ao, Z, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, u, e2, ia, bT, ib, ap, e3, e4, ic, id, ie int32
	var e5, v, ig, e6, ih, e7, ii, ij, aa, ik, il, bU, bV, e8, e9, fa int32
	var fb, aq, fc, ab, fd, bW, fe, ff, fg, fh, fi, fj, a4, fk, O, P int32
	var Q, R, S, ar, as, at, au, av, aw, fl, fm, a5, fn, fo, fp, fq int32
	var fr, fs, ft, fu, bX, bY, bZ, b0, b1, b2, b3, ax, ay, az, aA, aB int32
	var aC, aD, a6, a7, a8, a9, ba, bb, bc, fv, fw, aE, aF, aG, aH, T int32
	var aI, fx, fy, aJ, aK, aL, aM, aN, fz, fA, aO, aP, aQ, bd, fB, b4 int32
	var aR, aS, aT, aU, fC, fD, be, bf, fE, fF, e, f, g, fG, l, r int32
	var s, fH, fI, fJ, fK, bg, fL, fM, bh, fN, fO, bi, fP, fQ, fR, bj int32
	var im, in, io, bk, fS, fT, bl, fU, fV, bm, fW, fX, fY, aV int32
	var ip, iq int64
	var ir float64
	_, _, _ = f8, gb, io
	bn = 0
	fZ = m.G0
	c = fZ - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	b5 = m.G1
	ip = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = iq
	if l3 == bn {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto k
	}
	if bo == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 49648
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac + 30796
	f8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	ch = ac + 6360
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ch
	if l2 < 2 {
		goto aR
	}
	ci = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci
	f9 = m.G10
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, ac+124823, c)
	a = m.M
h:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bl == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bm == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
m:
	fY = m.G1
	Fn389(m, fY+49637, 6115, fY+2451)
	a = m.M
	aV = 0
i:
	m.G0 = c + 96
	return aV
k:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bk == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = fR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bj + 49648
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj + 7330
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj + 30796
	im = m.G10
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, bj+124823, c+32)
	a = m.M
	goto k
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cj + 1
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aU:
	cl = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[15])))
	gd = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bx, gd)
	a = m.M
	if ad == 0 {
		goto aV
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cm {
		I = ad
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm + 1
	I = ad
G:
	cp = m.Env.PyObject_IsInstance(m, d, I)
	a = m.M
	if cp != -1 {
		goto aW
	}
	be = I
	bf = 6122
aX:
	fE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fE {
		e = d
		f = b
		g = bf
		goto a
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fF
	if fF != 0 {
		e = d
		f = b
		g = bf
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = d
	f = b
	g = bf
a:
	fG = m.G1
	Fn389(m, fG+49637, g, fG+2451)
	a = m.M
	l = 0
	r = e
	s = f
b:
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fJ {
		goto I
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fK
	if fK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bg == 0 {
		goto n
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto n
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bh == 0 {
		goto o
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fN {
		goto o
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fO
	if fO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bi == 0 {
		aV = l
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fP {
		aV = l
		goto i
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fQ
	if fQ != 0 {
		aV = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aV = l
	goto i
B:
	switch l2 + -2 {
	case 0:
		bu = bn
		goto J
	case 1:
		goto aY
	default:
		goto aO
	}
C:
	bs = 0
	f0 = m.G1
	f1 = Fn526(m, l3, l1+l2<<2, c+80, bs, c+64, l2, bo, f0+49648, bs)
	a = m.M
	if f1 < bs {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b9 != 0 {
		aW = b9
		goto aZ
	}
	f2 = m.G30
	ca = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ca {
		goto a0
	}
	f3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(f3))) = ca + 1
a0:
	cb = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cb
	aW = cb
aZ:
	if 1 < uint32(l2) {
		n = aW
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c+64+l2<<2)))
	if f4 == 0 {
		fR = l2
		goto F
	}
	bt = l2 + 1
	if bt == 2 {
		n = aW
		goto d
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+64+bt<<2)))
	if f5 == 0 {
		fR = bt
		goto F
	}
	n = aW
	goto d
D:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = br
	goto C
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bq
	goto D
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b6 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bp
	goto E
J:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ce + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	if bu != 0 {
		n = bu
		goto d
	}
	f6 = m.G30
	cf = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < cf {
		goto a6
	}
	f7 = m.G30
	*(*int32)(unsafe.Add(a, uint32(f7))) = cf + 1
a6:
	cg = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cg
	n = cg
	goto d
aY:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aX
	bu = aX
	goto J
aP:
	ch = ac + 7330
	goto aQ
aR:
	ci = 2
	goto aS
aV:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto K
	}
	ge = m.G11
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cn, gf)
	a = m.M
	if gg != 0 {
		goto a8
	}
	e = d
	f = b
	g = 6122
	goto a
K:
	co = Fn411(m, bx)
	a = m.M
	if co != 0 {
		I = co
		goto G
	}
	e = d
	f = b
	g = 6122
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if cp == 0 {
		goto a9
	}
	aY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aY != 0 {
		goto ba
	}
	e = d
	f = b
	g = 6123
	goto a
a9:
	cu = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3])))
	by = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[30])))
	gi = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gh, by, gi)
	a = m.M
	if ae == 0 {
		goto bb
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		w = ae
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	w = ae
M:
	gm = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[31])))
	gn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cz == 0 {
		goto bc
	}
	gp = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, w, cy)
	a = m.M
	J = gp
bd:
	if J != 0 {
		goto be
	}
	be = w
	bf = 6129
	goto aX
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cs {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cs + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = b
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ct + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = d
	l = aY
	r = d
	s = b
	goto b
bb:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto N
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cw, gk)
	a = m.M
	if gl != 0 {
		goto bh
	}
	e = d
	f = b
	g = 6129
	goto a
N:
	cx = Fn411(m, by)
	a = m.M
	if cx != 0 {
		w = cx
		goto M
	}
	e = d
	f = b
	g = 6129
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
bc:
	gq = m.Env.PyObject_GetAttr(m, w, cy)
	a = m.M
	J = gq
	goto bd
be:
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	cC = m.Env.PyObject_IsInstance(m, d, J)
	a = m.M
	if cC != -1 {
		goto bi
	}
	O = d
	P = b
	Q = J
	R = 0
	S = 6129
c:
	ar = O
	as = P
	at = Q
	au = R
	av = S
	aw = 0
P:
	fl = *(*int32)(unsafe.Add(a, uint32(at)))
	if fl <= 1073741823 {
		goto bj
	}
	ax = 0
	ay = ar
	az = as
	aA = au
	aB = 0
	aC = av
	aD = aw
p:
	if aD == 0 {
		aE = ax
		aF = ay
		aG = az
		aH = aA
		T = aB
		aI = aC
		goto q
	}
	a6 = ax
	a7 = ay
	a8 = az
	a9 = aA
	ba = aB
	bb = aC
	bc = aD
bk:
	fv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fv {
		aE = a6
		aF = a7
		aG = a8
		aH = a9
		T = ba
		aI = bb
		goto q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fw
	if fw != 0 {
		aE = a6
		aF = a7
		aG = a8
		aH = a9
		T = ba
		aI = bb
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aE = a6
	aF = a7
	aG = a8
	aH = a9
	T = ba
	aI = bb
q:
	if T == 0 {
		goto r
	}
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fx {
		goto r
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fy
	if fy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if aE == 0 {
		aO = aF
		aP = aG
		aQ = aH
		bd = aI
		goto s
	}
	aJ = aE
	aK = aF
	aL = aG
	aM = aH
	aN = aI
Q:
	fz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fz {
		aO = aK
		aP = aL
		aQ = aM
		bd = aN
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fA
	if fA != 0 {
		aO = aK
		aP = aL
		aQ = aM
		bd = aN
		goto s
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aO = aK
	aP = aL
	aQ = aM
	bd = aN
s:
	fB = m.G1
	Fn389(m, fB+49637, bd, fB+2451)
	a = m.M
	b4 = 0
	if aQ == b4 {
		l = b4
		r = aO
		s = aP
		goto b
	}
	aR = b4
	aS = aO
	aT = aP
	aU = aQ
R:
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fC {
		l = aR
		r = aS
		s = aT
		goto b
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fD
	if fD != 0 {
		l = aR
		r = aS
		s = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	l = aR
	r = aS
	s = aT
	goto b
t:
	ax = bX
	ay = bY
	az = bZ
	aA = b0
	aB = b2
	aC = b1
	aD = b3
	goto p
S:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	bX = fn
	bY = fo
	bZ = fp
	b0 = fr
	b1 = fs
	b2 = ft
	b3 = fu
	goto t
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if cC == 0 {
		goto bl
	}
	gr = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[37])))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cG == 0 {
		goto bm
	}
	gt = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, b, cF)
	a = m.M
	o = gt
bn:
	if o != 0 {
		goto bo
	}
	e = d
	f = b
	g = 6130
	goto a
U:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto V
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	if ea != 0 {
		u = b
		goto W
	}
	ed = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[3])))
	bL = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[4])))
	hI = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hH, bL, hI)
	a = m.M
	if am == 0 {
		goto bp
	}
	ee = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ee {
		j = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ee + 1
	j = am
X:
	hM = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[20])))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if ei == 0 {
		goto bq
	}
	hO = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, b, eh)
	a = m.M
	t = hO
br:
	bM = 0
	if t != 0 {
		goto bs
	}
	el = 6131
bt:
	em = 0
	C = em
	D = el
	E = em
	F = bM
e:
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		goto Y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eG
	if eG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	bP = 0
	if t == bP {
		bX = C
		bY = d
		bZ = b
		b0 = bP
		b1 = D
		b2 = E
		b3 = F
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eH {
		bX = C
		bY = d
		bZ = b
		b0 = bP
		b1 = D
		b2 = E
		b3 = F
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eI
	bQ = 0
	if eI == bQ {
		fn = C
		fo = d
		fp = b
		fq = t
		fr = bQ
		fs = D
		ft = E
		fu = F
		goto S
	}
	ax = C
	ay = d
	az = b
	aA = bQ
	aB = E
	aC = D
	aD = F
	goto p
bl:
	gz = m.G5
	gA = m.G30
	gB = m.G31
	cJ = base.B2i32(n == gB) | (base.B2i32(n == gA) | base.B2i32(n == gz))
	if cJ != 1 {
		goto bu
	}
	gC = m.G31
	cL = base.B2i32(n == gC)
bv:
	if cL == 0 {
		i = d
		goto j
	}
	cM = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[3])))
	bz = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[30])))
	gE = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bz, gE)
	a = m.M
	if af == 0 {
		goto bw
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		x = af
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cN + 1
	x = af
Z:
	gI = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[38])))
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if cR == 0 {
		goto bx
	}
	gK = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, x, cQ)
	a = m.M
	K = gK
by:
	if K != 0 {
		goto bz
	}
	aJ = x
	aK = d
	aL = b
	aM = 0
	aN = 6139
	goto Q
bm:
	gu = m.Env.PyObject_GetAttr(m, b, cF)
	a = m.M
	o = gu
	goto bn
bo:
	gv = m.G31
	if o == gv {
		goto aa
	}
	gw = m.G30
	if o == gw {
		goto aa
	}
	gx = m.G5
	if o != gx {
		goto bA
	}
aa:
	gy = m.G31
	ea = base.B2i32(o == gy)
	goto U
bA:
	cH = 0
	cI = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cH <= cI {
		ea = cI
		goto U
	}
	O = d
	P = b
	Q = o
	R = cH
	S = 6130
	goto c
bu:
	cK = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto bv
	}
	e = d
	f = b
	g = 6139
	goto a
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gZ = m.G35
	if c9 == gZ {
		goto bB
	}
	g0 = m.G35
	g1 = m.Env.PyType_IsSubtype(m, c9, g0)
	a = m.M
	if g1 == 0 {
		goto bC
	}
bB:
	da = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[3])))
	bB = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[32])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bB, g3)
	a = m.M
	if ag == 0 {
		goto bD
	}
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		y = ag
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = db + 1
	y = ag
ab:
	ha = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hb = m.G43
	if ha == hb {
		goto bE
	}
	ah = y
	U = 0
	dj = c + 84
	dk = -2147483648
bF:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dl
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U
	h = Fn400(m, ah, dj, dk)
	a = m.M
	if U == dl {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto ac
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ac:
	if h != 0 {
		goto bG
	}
	e = i
	f = b
	g = 6142
	goto a
bw:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ad
	}
	gF = m.G11
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, cO, gG)
	a = m.M
	if gH != 0 {
		goto bH
	}
	e = d
	f = b
	g = 6139
	goto a
ad:
	cP = Fn411(m, bz)
	a = m.M
	if cP != 0 {
		x = cP
		goto Z
	}
	e = d
	f = b
	g = 6139
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bx:
	gL = m.Env.PyObject_GetAttr(m, x, cQ)
	a = m.M
	K = gL
	goto by
bz:
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	cU = m.Env.PyObject_IsInstance(m, d, K)
	a = m.M
	if cU == -1 {
		O = d
		P = b
		Q = K
		R = 0
		S = 6139
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	if cU == 0 {
		i = d
		goto j
	}
	gM = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[39])))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if cY == 0 {
		goto bI
	}
	gO = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, d, cX)
	a = m.M
	p = gO
bJ:
	if p != 0 {
		goto bK
	}
	e = d
	f = b
	g = 6139
	goto a
bI:
	gP = m.Env.PyObject_GetAttr(m, d, cX)
	a = m.M
	p = gP
	goto bJ
bK:
	gQ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[2])))
	if p != cZ {
		goto bL
	}
	aZ = 1
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if aZ == 0 {
		i = d
		goto j
	}
	gV = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[40])))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if c6 == 0 {
		goto bM
	}
	gX = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	bA = gX
bN:
	if bA != 0 {
		goto bO
	}
	e = d
	f = b
	g = 6140
	goto a
bL:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gR = m.G36
	if c0 == gR {
		gS = *(*int32)(unsafe.Add(a, uint32(p)+8))
		aZ = gS & 1
		goto v
	}
	gT = m.G35
	if c0 == gT {
		ir = *(*float64)(unsafe.Add(a, uint32(p)+8))
		aZ = base.F64_eq(ir, float64(0))
		goto v
	}
	c1 = 0
	gU = m.Env.PyObject_RichCompare(m, p, cZ, int32(2))
	a = m.M
	c2 = Fn424(m, gU)
	a = m.M
	if c1 <= c2 {
		aZ = c2
		goto v
	}
	O = d
	P = b
	Q = p
	R = c1
	S = 6139
	goto c
bM:
	gY = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	bA = gY
	goto bN
bO:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	i = bA
	goto j
bC:
	g7 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[41])))
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < de {
		l = bC
		r = i
		s = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = de + 1
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[41])))
	l = g9
	r = i
	s = b
	goto b
bD:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto ai
	}
	g4 = m.G11
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dc, g5)
	a = m.M
	if g6 != 0 {
		goto bP
	}
	e = i
	f = b
	g = 6142
	goto a
ai:
	dd = Fn411(m, bB)
	a = m.M
	if dd != 0 {
		y = dd
		goto ab
	}
	e = i
	f = b
	g = 6142
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bE:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = df + 1
bQ:
	dg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dg + 1
bR:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	ah = bD
	U = bE
	dj = c + 80
	dk = 1
	goto bF
bG:
	if cJ == 0 {
		goto bS
	}
	hc = m.G31
	dr = base.B2i32(n == hc)
bT:
	if dr == 0 {
		goto bU
	}
	hd = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[42])))
	he = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dt == 0 {
		goto bV
	}
	hf = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, h, ds)
	a = m.M
	G = hf
bW:
	if G != 0 {
		goto bX
	}
	X = 6144
f:
	d9 = m.G1
	Fn389(m, d9+49637, X, d9+2451)
	a = m.M
	aR = 0
	aS = i
	aT = b
	aU = h
	goto R
bS:
	dq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dq {
		dr = dq
		goto bT
	}
	X = 6143
	goto f
ak:
	O = i
	P = b
	Q = G
	R = h
	S = 6144
	goto c
al:
	ar = i
	as = b
	at = h
	au = h
	av = 6146
	aw = 0
	goto P
g:
	dP = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[3])))
	bH = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[15])))
	hx = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hw, bH, hx)
	a = m.M
	if ak == 0 {
		goto bY
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dQ {
		z = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ + 1
	z = ak
am:
	hB = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[36])))
	hC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if dU == 0 {
		goto bZ
	}
	hD = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, z, dT)
	a = m.M
	A = hD
b0:
	if A != 0 {
		goto b1
	}
	O = i
	P = b
	Q = z
	R = h
	S = 6148
	goto c
an:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	goto g
bU:
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dC {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dC + 1
b2:
	dD = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[33])))
	hq = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bG, hq)
	a = m.M
	if aj == 0 {
		goto b3
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		V = aj
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE + 1
	V = aj
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = V
	dH = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	a0 = m.Env.PyObject_VectorcallMethod(m, hv, c+80, int32(-2147483645), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dK {
		goto aq
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dL
	if dL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	if a0 != 0 {
		goto b4
	}
	X = 6146
	goto f
bV:
	hg = m.Env.PyObject_GetAttr(m, h, ds)
	a = m.M
	G = hg
	goto bW
bX:
	du = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	bF = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[33])))
	hi = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bF, hi)
	a = m.M
	if ai == 0 {
		goto b5
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dv {
		L = ai
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv + 1
	L = ai
ar:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[13])))
	ho = m.Env.PyObject_SetItem(m, G, L, hn)
	a = m.M
	if 0 <= ho {
		goto b6
	}
	ar = i
	as = b
	at = G
	au = h
	av = 6144
	aw = L
	goto P
b5:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto b7
	}
	hj = m.G11
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, dw, hk)
	a = m.M
	if hl == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dx = Fn411(m, bF)
	a = m.M
	if dx == 0 {
		goto ak
	}
	L = dx
	goto ar
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		goto g
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB == 0 {
		dO = L
		goto an
	}
	goto g
b3:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto b8
	}
	hr = m.G11
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dF, hs)
	a = m.M
	if ht == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dG = Fn411(m, bG)
	a = m.M
	if dG == 0 {
		goto al
	}
	V = dG
	goto ao
b4:
	dM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dM {
		goto g
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dN
	if dN != 0 {
		goto g
	}
	dO = a0
	goto an
bY:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto at
	}
	hy = m.G11
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_GivenExceptionMatches(m, dR, hz)
	a = m.M
	if hA != 0 {
		goto b9
	}
	X = 6148
	goto f
at:
	dS = Fn411(m, bH)
	a = m.M
	if dS != 0 {
		z = dS
		goto am
	}
	X = 6148
	goto f
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bZ:
	hE = m.Env.PyObject_GetAttr(m, z, dT)
	a = m.M
	A = hE
	goto b0
b1:
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto au
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	hF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hG = m.G43
	if hF == hG {
		goto ca
	}
	al = A
	d1 = c + 84
	W = 0
	d2 = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = W
	bK = Fn400(m, al, d1, d2)
	a = m.M
	if W == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	if bK != 0 {
		goto cc
	}
	X = 6148
	goto f
ca:
	bI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dX {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dX + 1
cd:
	dY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dY {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dY + 1
ce:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		goto aw
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	al = bI
	d1 = c + 80
	W = bJ
	d2 = 2
	goto cb
cc:
	a1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a1 == 0 {
		d7 = 0
		a6 = d7
		a7 = i
		a8 = b
		a9 = h
		ba = d7
		bb = 6148
		bc = bK
		goto bk
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d8 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d8 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = bK
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = b
	aR = a1
	aS = i
	aT = b
	aU = h
	goto R
W:
	e2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[3])))
	bT = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[15])))
	ib = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bT, ib)
	a = m.M
	if ap == 0 {
		goto cg
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e3 {
		v = ap
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e3 + 1
	v = ap
ax:
	ig = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[43])))
	ih = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if e7 == 0 {
		goto ch
	}
	ii = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, d, e6)
	a = m.M
	aa = ii
ci:
	if aa != 0 {
		goto cj
	}
	aJ = v
	aK = d
	aL = u
	aM = 0
	aN = 6134
	goto Q
bp:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto ay
	}
	hJ = m.G11
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, ef, hK)
	a = m.M
	if hL != 0 {
		goto ck
	}
	e = d
	f = b
	g = 6131
	goto a
ay:
	eg = Fn411(m, bL)
	a = m.M
	if eg != 0 {
		j = eg
		goto X
	}
	e = d
	f = b
	g = 6131
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bq:
	hP = m.Env.PyObject_GetAttr(m, b, eh)
	a = m.M
	t = hP
	goto br
cl:
	h8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h9 = m.G43
	if h8 == h9 {
		goto cm
	}
	ao = j
	Z = 0
	eN = -2147483645
	eO = c + 80 | 4
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	eP = Fn400(m, ao, eO, eN)
	a = m.M
	if Z == 0 {
		goto x
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto x
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	eS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eS {
		goto az
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eT
	if eT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eU {
		goto aA
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eV
	if eV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	eW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eW {
		goto aB
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eX
	if eX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	eY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eY {
		goto aC
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eZ
	if eZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	if eP != 0 {
		goto co
	}
	e = d
	f = b
	g = 6131
	goto a
cp:
	hU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hV = m.G36
	if hU != hV {
		goto cq
	}
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if en <= 1073741823 {
		goto cr
	}
	B = k
y:
	hX = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[44])))
	hY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if et == 0 {
		goto cs
	}
	hZ = m.T0[et].(func(*base.Module, int32, int32) int32)(m, d, es)
	a = m.M
	N = hZ
ct:
	if N != 0 {
		goto cu
	}
	C = 0
	D = an
	E = B
	F = bM
	goto e
bs:
	hQ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[24])))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if ek == 0 {
		goto cv
	}
	hS = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, b, ej)
	a = m.M
	k = hS
cw:
	an = 6132
	if k != 0 {
		goto cp
	}
	el = an
	goto bt
cv:
	hT = m.Env.PyObject_GetAttr(m, b, ej)
	a = m.M
	k = hT
	goto cw
aD:
	if 1073741823 < bN {
		B = a2
		goto y
	}
	er = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = er
	if er != 0 {
		B = a2
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	B = a2
	goto y
cq:
	ep = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ep != 0 {
		goto cx
	}
	eq = 0
	C = eq
	D = an
	E = eq
	F = k
	goto e
cr:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = eo
	bN = eo
	a2 = k
	goto aD
cx:
	hW = *(*int32)(unsafe.Add(a, uint32(k)))
	bN = hW
	a2 = ep
	goto aD
cs:
	h0 = m.Env.PyObject_GetAttr(m, d, es)
	a = m.M
	N = h0
	goto ct
cu:
	q = Fn622(m, B, N)
	a = m.M
	if q == 0 {
		C = 0
		D = an
		E = B
		F = N
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto aE
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ew {
		goto aF
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ex
	if ex != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	h1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h2 = m.G17
	if h1 != h2 {
		goto cy
	}
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if ey <= 1073741823 {
		goto cz
	}
	H = q
z:
	h4 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[27])))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if eD == 0 {
		goto cA
	}
	h6 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, b, eC)
	a = m.M
	Y = h6
cB:
	if Y != 0 {
		goto cl
	}
	eE = 0
	C = eE
	D = 6133
	E = eE
	F = H
	goto e
aG:
	if 1073741823 < bO {
		H = a3
		goto z
	}
	eB = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	if eB != 0 {
		H = a3
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	H = a3
	goto z
cy:
	eA = m.Env.PyObject_Str(m, q)
	a = m.M
	if eA != 0 {
		goto cC
	}
	C = q
	D = an
	E = 0
	F = bM
	goto e
cz:
	ez = ey + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ez
	bO = ez
	a3 = q
	goto aG
cC:
	h3 = *(*int32)(unsafe.Add(a, uint32(q)))
	bO = h3
	a3 = eA
	goto aG
cA:
	h7 = m.Env.PyObject_GetAttr(m, b, eC)
	a = m.M
	Y = h7
	goto cB
cm:
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eJ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ + 1
cD:
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
cE:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	ao = bR
	Z = bS
	eN = 4
	eO = c + 80
	goto cn
co:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e0 {
		goto aI
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if e1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aI:
	u = eP
	goto W
cg:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto aJ
	}
	ic = m.G11
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, e4, id)
	a = m.M
	if ie != 0 {
		goto cF
	}
	e = d
	f = u
	g = 6134
	goto a
aJ:
	e5 = Fn411(m, bT)
	a = m.M
	if e5 != 0 {
		v = e5
		goto ax
	}
	e = d
	f = u
	g = 6134
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ch:
	ij = m.Env.PyObject_GetAttr(m, d, e6)
	a = m.M
	aa = ij
	goto ci
cj:
	ik = *(*int32)(unsafe.Add(a, uint32(v)+4))
	il = m.G43
	if ik == il {
		goto cG
	}
	aq = v
	fc = c + 84
	ab = 0
	fd = -2147483647
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ab
	bW = Fn400(m, aq, fc, fd)
	a = m.M
	if ab == 0 {
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fe {
		goto A
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ff
	if ff != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	fg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fg {
		goto aK
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh
	if fh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aL:
	if bW != 0 {
		goto cI
	}
	e = d
	f = u
	g = 6134
	goto a
cG:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < e8 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = e8 + 1
cJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < e9 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = e9 + 1
cK:
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aM:
	aq = bU
	fc = c + 80
	ab = bV
	fd = 2
	goto cH
cI:
	a4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a4 == 0 {
		O = d
		P = u
		Q = bW
		R = 0
		S = 6134
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fk {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fk + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = u
	l = a4
	r = d
	s = u
	goto b
bj:
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fm
	a5 = 0
	if fm != 0 {
		ax = a5
		ay = ar
		az = as
		aA = au
		aB = a5
		aC = av
		aD = aw
		goto p
	}
	fn = a5
	fo = ar
	fp = as
	fq = at
	fr = au
	fs = av
	ft = a5
	fu = aw
	goto S
}
func Fn1348(m *base.Module) int32 {
	a := m.M
	var bu, b, am, c, A, bv, bw, bx, by, bz, bA, an, Y, bB, bC, bD int32
	var bE, ao, t, bF, bG, bH, bI, bJ, bK, bL, ap, u, bM, bN, bO, bP int32
	var bQ, bR, bS, aq, v, bT, bU, bV, bW, bX, bY, bZ, ar, Z, b0, b1 int32
	var b2, b3, as, aa, b4, b5, b6, b7, at, ab, b8, b9, ca, cb, au, p int32
	var cc, cd, ce, cf, cg, ch, ci, av, B, cj, ck, cl, cm, cn, co, aw int32
	var e, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, ax, k, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var ay, ac, cS, cT, cU, cV, az, l, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, aA, J, c5, c6, c7, c8, c9, aB, w, da, db, aC, aD, dc, dd int32
	var de, aE, C, df, dg, dh, di, dj, dk, aF, K, dl, dm, dn, do, dp int32
	var aG, L, dq, dr, ds, dt, du, aH, N, dv, dw, dx, dy, dz, aI, j int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aJ, g, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aK, x, d1 int32
	var d2, d3, aL, d4, d5, d6, aM, O, d7, d8, d9, ea, eb, aN, q, ec int32
	var ed, ee, ef, eg, eh, ei, ej, aO, ad, ek, el, em, en, aP, r, eo int32
	var ep, eq, er, es, et, aQ, P, eu, ev, ew, ex, ey, aR, h, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aS, ae, eO int32
	var eP, eQ, eR, aT, Q, eS, eT, eU, eV, eW, aU, R, eX, aV, eY, eZ int32
	var e0, aW, S, e1, aX, e2, e3, e4, aY, T, e5, aZ, e6, e7, e8, a0 int32
	var U, e9, a1, fa, fb, fc, a2, y, fd, fe, ff, fg, fh, fi, fj, a3 int32
	var n, fk, fl, fm, fn, fo, fp, fq, fr, fs, a4, D, ft, fu, aj, fv int32
	var fw, fx, a5, o, fy, fz, fA, fB, fC, fD, fE, fF, fG, a6, E, fH int32
	var fI, fJ, fK, fL, fM, a7, F, fN, fO, fP, fQ, fR, fS, a8, V, fT int32
	var fU, fV, fW, fX, a9, G, fY, fZ, f0, f1, f2, f3, ba, f, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bb, bc, gh, gi, gj int32
	var bd, i, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int32
	var be, af, gz, gA, gB, gC, bf, ag, gD, gE, gF, gG, bg, d, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, bh, s, g1, g2, g3, g4, g5, g6, g7, g8, bi, H, g9, ha int32
	var hb, hc, hd, he, bj, ah, hf, hg, hh, hi, bk, z, hj, hk, hl, hm int32
	var hn, ho, hp, bl, W, hq, hr, hs, ht, hu, bm, X, hv, hw, hx, hy int32
	var hz, bn, I, hA, hB, hC, hD, hE, hF, bo, bp, bq, ak, br, al, bs int32
	var bt, ai int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	bu = m.G0
	b = bu - 528
	m.G0 = b
	am = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ai = am
		goto b
	}
	A = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bx
	hG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hG
	by = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	an = Fn1375(m, b+440, b+448, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52]))) = an
	if an == 0 {
		goto a
	}
	Y = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bB
	hH = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hH
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	bD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[55])))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[56])))
	ao = Fn1375(m, b+432, b+448, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[57]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bI
	hI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hI
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62])))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	ap = Fn1375(m, b+424, b+448, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[64]))) = ap
	if ap == 0 {
		goto a
	}
	u = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bP
	hJ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hJ
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	aq = Fn1375(m, b+416, b+448, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69]))) = aq
	if aq == 0 {
		goto a
	}
	v = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bW
	hK = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hK
	bX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	ar = Fn1375(m, b+408, b+448, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73]))) = ar
	if ar == 0 {
		goto a
	}
	Z = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b0
	hL = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hL
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[49])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[75])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	as = Fn1375(m, b+400, b+448, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[77]))) = as
	if as == 0 {
		goto a
	}
	aa = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b4
	hM = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hM
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[80])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[81])))
	at = Fn1375(m, b+392, b+448, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[82]))) = at
	if at == 0 {
		goto a
	}
	ab = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b8
	hN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hN
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[80])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[84])))
	au = Fn1375(m, b+384, b+448, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[85]))) = au
	if au == 0 {
		goto a
	}
	p = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cf
	hO = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hP
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	av = Fn1375(m, b+376, b+448, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))) = av
	if av == 0 {
		goto a
	}
	B = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cl
	hQ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hQ
	cm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	aw = Fn1375(m, b+368, b+448, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100]))) = aw
	if aw == 0 {
		goto a
	}
	e = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cw
	hR = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = base.I64_rotl(hR, int64(32))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	hS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hS
	ax = Fn1375(m, b+360, b+448, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = ax
	if ax == 0 {
		goto a
	}
	k = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	hT = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hT
	ay = Fn1375(m, b+352, b+448, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))) = ay
	if ay == 0 {
		goto a
	}
	ac = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cS
	hU = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hU
	cT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[128])))
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[129])))
	az = Fn1375(m, b+344, b+448, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[130]))) = az
	if az == 0 {
		goto a
	}
	l = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = c1
	hV = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hV
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	aA = Fn1375(m, b+336, b+448, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139]))) = aA
	if aA == 0 {
		goto a
	}
	J = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = c6
	hW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hW
	c7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	c8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[141])))
	c9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142])))
	aB = Fn1375(m, b+328, b+448, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[143]))) = aB
	if aB == 0 {
		goto a
	}
	w = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = db
	aC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aD
	hX = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hX
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	aE = Fn1375(m, b+320, b+448, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148]))) = aE
	if aE == 0 {
		goto a
	}
	C = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dh
	hY = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hY
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	aF = Fn1375(m, b+312, b+448, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[152]))) = aF
	if aF == 0 {
		goto a
	}
	K = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dm
	hZ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hZ
	dn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	do = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	dp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	aG = Fn1375(m, b+304, b+448, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[156]))) = aG
	if aG == 0 {
		goto a
	}
	L = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dr
	h0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h0
	ds = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[158])))
	du = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
	aH = Fn1375(m, b+296, b+448, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[160]))) = aH
	if aH == 0 {
		goto a
	}
	N = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dw
	h1 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h1
	dx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	dy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	dz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
	aI = Fn1375(m, b+288, b+448, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[165]))) = aI
	if aI == 0 {
		goto a
	}
	j = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	h2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h2
	aJ = Fn1375(m, b+280, b+448, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170]))) = aJ
	if aJ == 0 {
		goto a
	}
	g = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dS
	h3 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = base.I64_rotl(h3, int64(32))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dX
	h4 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h4
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	aK = Fn1375(m, b+272, b+448, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183]))) = aK
	if aK == 0 {
		goto a
	}
	x = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = d3
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aL
	h5 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h5
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[185])))
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[186])))
	aM = Fn1375(m, b+264, b+448, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187]))) = aM
	if aM == 0 {
		goto a
	}
	O = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = d8
	h6 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h6
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[49])))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[189])))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[190])))
	aN = Fn1375(m, b+256, b+448, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[191]))) = aN
	if aN == 0 {
		goto a
	}
	q = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eg
	h7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h7
	eh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	ei = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	aO = Fn1375(m, b+248, b+448, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196]))) = aO
	if aO == 0 {
		goto a
	}
	ad = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ek
	h8 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h8
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[49])))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	en = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[198])))
	aP = Fn1375(m, b+240, b+448, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[199]))) = aP
	if aP == 0 {
		goto a
	}
	r = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eq
	h9 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = base.I64_rotl(ib, int64(32))
	er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	et = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[202])))
	aQ = Fn1375(m, b+232, b+448, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203]))) = aQ
	if aQ == 0 {
		goto a
	}
	P = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ev
	ic = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ic
	ew = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	ex = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[206])))
	ey = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[207])))
	aR = Fn1375(m, b+224, b+448, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[208]))) = aR
	if aR == 0 {
		goto a
	}
	h = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eK
	id = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = id
	eL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	aS = Fn1375(m, b+216, b+448, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216]))) = aS
	if aS == 0 {
		goto a
	}
	ae = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eO
	ie = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ie
	eP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[218])))
	aT = Fn1375(m, b+208, b+448, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[219]))) = aT
	if aT == 0 {
		goto a
	}
	Q = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eT
	ig = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ig
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[222])))
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	aU = Fn1375(m, b+200, b+448, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[223]))) = aU
	if aU == 0 {
		goto a
	}
	R = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eX
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aV
	ih = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ih
	eY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	eZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[226])))
	e0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[227])))
	aW = Fn1375(m, b+192, b+448, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[228]))) = aW
	if aW == 0 {
		goto a
	}
	S = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aX
	ii = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ii
	e2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49])))
	e3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[230])))
	e4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[231])))
	aY = Fn1375(m, b+184, b+448, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[232]))) = aY
	if aY == 0 {
		goto a
	}
	T = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e5
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aZ
	ij = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ij
	e6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[49])))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[234])))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[235])))
	a0 = Fn1375(m, b+176, b+448, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[236]))) = a0
	if a0 == 0 {
		goto a
	}
	U = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e9
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a1
	ik = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ik
	fa = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[49])))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[238])))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[239])))
	a2 = Fn1375(m, b+168, b+448, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[240]))) = a2
	if a2 == 0 {
		goto a
	}
	y = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fg
	il = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = il
	fh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	fi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[244])))
	fj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[245])))
	a3 = Fn1375(m, b+160, b+448, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[246]))) = a3
	if a3 == 0 {
		goto a
	}
	n = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fp
	im = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = im
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	a4 = Fn1375(m, b+152, b+448, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252]))) = a4
	if a4 == 0 {
		goto a
	}
	D = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fu
	aj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aj
	in = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = in
	fv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	fw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[254])))
	fx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[255])))
	a5 = Fn1375(m, b+144, b+448, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256]))) = a5
	if a5 == 0 {
		goto a
	}
	o = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fD
	io = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = io
	fE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	fF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	fG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	a6 = Fn1375(m, b+136, b+448, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260]))) = a6
	if a6 == 0 {
		goto a
	}
	E = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fJ
	ip = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ip
	fK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[263])))
	fM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[264])))
	a7 = Fn1375(m, b+128, b+448, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265]))) = a7
	if a7 == 0 {
		goto a
	}
	F = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fP
	iq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iq
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	fR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[268])))
	fS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[269])))
	a8 = Fn1375(m, b+120, b+448, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[270]))) = a8
	if a8 == 0 {
		goto a
	}
	V = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fU
	ir = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ir
	fV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	fW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[272])))
	fX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[273])))
	a9 = Fn1375(m, b+112, b+448, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[274]))) = a9
	if a9 == 0 {
		goto a
	}
	G = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = f0
	is = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = is
	f1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	f2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[276])))
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[277])))
	ba = Fn1375(m, b+104, b+448, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[278]))) = ba
	if ba == 0 {
		goto a
	}
	f = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gg
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bc
	it = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = it
	gh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	gj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288])))
	bd = Fn1375(m, b+96, b+448, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289]))) = bd
	if bd == 0 {
		goto a
	}
	i = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gv
	iu = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iu
	gw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	be = Fn1375(m, b+88, b+448, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296]))) = be
	if be == 0 {
		goto a
	}
	af = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gz
	iv = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	gA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[49])))
	gB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[299])))
	gC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[300])))
	bf = Fn1375(m, b+80, b+448, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[301]))) = bf
	if bf == 0 {
		goto a
	}
	ag = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gD
	iw = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	gE = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[303])))
	gG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[304])))
	bg = Fn1375(m, b+72, b+448, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[305]))) = bg
	if bg == 0 {
		goto a
	}
	d = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gO
	ix = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = base.I64_rotl(ix, int64(32))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	iy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iy
	bh = Fn1375(m, b+64, b+448, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318]))) = bh
	if bh == 0 {
		goto a
	}
	s = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g5
	iz = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iz
	g6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[321])))
	g8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[322])))
	bi = Fn1375(m, b+56, b+448, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[323]))) = bi
	if bi == 0 {
		goto a
	}
	H = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hb
	iA = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iA
	hc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	hd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[328])))
	he = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[329])))
	bj = Fn1375(m, b+48, b+448, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[330]))) = bj
	if bj == 0 {
		goto a
	}
	ah = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hf
	iB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iB
	hg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	hh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[332])))
	hi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[333])))
	bk = Fn1375(m, b+40, b+448, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[334]))) = bk
	if bk == 0 {
		goto a
	}
	z = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hm
	iC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iC
	hn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	ho = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[336])))
	hp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[337])))
	bl = Fn1375(m, b+32, b+448, hn, ho, hp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[338]))) = bl
	if bl == 0 {
		goto a
	}
	W = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hr
	iD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iD
	hs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	ht = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[340])))
	hu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[341])))
	bm = Fn1375(m, b+24, b+448, hs, ht, hu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[342]))) = bm
	if bm == 0 {
		goto a
	}
	X = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hw
	iE = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iE
	hx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	hy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	hz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[344])))
	bn = Fn1375(m, b+16, b+448, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[345]))) = bn
	if bn == 0 {
		goto a
	}
	I = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hC
	iF = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iF
	hD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	hE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[348])))
	hF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[349])))
	bo = Fn1375(m, b+8, b+448, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[350]))) = bo
	if bo == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		ai = 0
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	ak = 0
	if bq == ak {
		bt = ak
		goto c
	}
	ai = ak
b:
	m.G0 = b + 528
	return ai
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = bt
	goto b
a:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		ai = am
		goto b
	}
	al = -1
	bs = br + al
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		ai = al
		goto b
	}
	bt = al
	goto c
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, gY, b, cr, bn, c2, cs, c3, ct, c4, cu, c5, cv, c6, cw, gZ int32
	var g0, cx, g1, g2, g3, g4, bo, g5, g6, g7, cy, g8, g9, c7, c8, c9 int32
	var cz, cA, ha, da, db, cB, aw, ax, hb, hc, hd, he, dc, dd, aS, de int32
	var hf, hg, hh, hi, hj, hk, df, bp, hl, hm, p, hn, dg, ho, hp, t int32
	var hq, hr, hs, ht, dh, di, ay, dj, dk, dl, hu, cC, dm, hv, hw, c int32
	var d, hx, dn, hy, do, hz, hA, F, hB, dp, hC, dq, hD, hE, I, az int32
	var dr, ds, hF, dt, hG, du, hH, hI, af, aT, hJ, cD, hK, ag, dv, hL int32
	var hM, q, dw, dx, dy, dz, dA, dB, dC, dD, dE, bq, dF, hN, hO, dG int32
	var dH, dI, dJ, dK, br, bs, hP, dL, cE, hQ, cF, bt, bu, bv, dM, bw int32
	var e, aU, hR, hS, hT, dN, bx, i, J, j, k, g, hU, hV, dO, hW int32
	var cG, dP, cH, dQ, dR, cI, cJ, dS, dT, hX, hY, hZ, dU, dV, cK, dW int32
	var by, dX, h, cL, dY, h0, h1, dZ, d0, bz, d1, h2, d2, cM, d3, d4 int32
	var aV, h3, h4, h5, h6, d5, d6, d7, h7, h8, h9, bA, d8, cN, d9, cO int32
	var ea, eb, aW, aX, ec, ed, r, ee, ef, ia, cP, K, aY, ib, ic, eg int32
	var eh, ei, ej, ek, f, l, el, em, en, eo, ep, id, ie, eq, ig, er int32
	var es, et, ih, eu, aA, ii, cQ, ah, ij, ev, cR, ew, cS, ex, ik, ai int32
	var aj, ak, il, ey, im, ez, in, io, aZ, ip, iq, ir, bB, eA, eB, eC int32
	var eD, eE, eF, is, eG, it, eH, iu, eI, eJ, eK, eL, eM, eN, iv, iw int32
	var eO, ix, cT, iy, a0, eP, eQ, iz, iA, iB, iC, iD, eR, u, iE, eS int32
	var iF, eT, iG, iH, al, iI, iJ, iK, cU, cV, eU, eV, eW, eX, am, aB int32
	var eY, eZ, iL, an, e0, s, e1, e2, e3, e4, e5, e6, e7, e8, iM, e9 int32
	var fa, iN, fb, iO, fc, iP, iQ, o, iR, iS, iT, fd, bC, fe, iU, iV int32
	var iW, iX, iY, ff, bD, iZ, fg, fh, fi, fj, fk, i0, cW, i1, a1, fl int32
	var fm, i2, i3, i4, i5, i6, fn, G, i7, fo, i8, fp, i9, ja, H, fq int32
	var jb, fr, fs, jc, jd, cX, cY, ft, fu, fv, fw, aC, fx, a2, fy, fz int32
	var fA, fB, fC, fD, je, jf, fE, jg, fF, jh, L, bE, fG, bF, fH, ji int32
	var jj, jk, bG, bH, bI, bJ, bK, bL, bM, fI, fJ, bN, bO, bP, bQ, bR int32
	var bS, fK, fL, fM, fN, cZ, fO, fP, fQ, fR, fS, fT, fU, fV, fW, jl int32
	var fX, fY, jm, jn, jo, bT, bU, bV, bW, bX, bY, bZ, fZ, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, f0, f1, bb, bc, bd, be, bf, bg, bh, b0, b1 int32
	var b2, b3, b4, b5, b6, f2, f3, v, w, x, y, z, A, B, C, D int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, N, O, P, Q int32
	var R, S, T, U, V, b7, b8, b9, ca, cb, cc, cd, ce, cf, W, X int32
	var Y, Z, aa, ab, ac, ad, ao, ae, gg, gh, gi, gj, aD, aE, aF, bi int32
	var aG, aH, aI, aJ, gk, c0, gl, gm, bj, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, gn, gp, ap, aq, ar, as, at, au, av, gq, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, E, n, cg, gC, gD, ch, gE, gF, ci, gG int32
	var gH, cj, gI, gJ, ck, gK, gL, bk, cl, jp, jq, jr, cm, gM, gN, cn int32
	var gO, gP, co, gQ, gR, cp, gS, gT, cq, gU, gV, gW, bl, bm int32
	var gX, js, jt, ju int64
	_, _, _, _, _, _, _ = g4, g7, hj, h6, h9, jo, jr
	c1 = 0
	gY = m.G0
	b = gY - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c1
	gX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gX
	cr = m.G1
	js = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ju
	if l3 == c1 {
		goto Q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto c
	}
	if bn == 0 {
		goto Q
	}
	c2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo + 30796
	g5 = m.G10
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, bo+124823, b+16)
	a = m.M
h:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cn == 0 {
		goto q
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gO {
		goto q
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gP
	if gP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
q:
	co = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if co == 0 {
		goto r
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gQ {
		goto r
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gR
	if gR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cp == 0 {
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cq == 0 {
		goto t
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gU {
		goto t
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gV
	if gV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	gW = m.G1
	Fn1374(m, gW+76011, 889, gW+2848)
	a = m.M
	bl = 0
	bm = b
i:
	m.G0 = bm + 208
	return bl
c:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cm == 0 {
		goto h
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gM {
		goto h
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gN
	if gN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 4
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl + 30796
	jp = m.G10
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, cl+124823, b+112)
	a = m.M
	goto c
aS:
	bk = ax + 2
	goto e
aT:
	bk = ax + 3
	goto e
u:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aS != 0 {
		goto aU
	}
	de = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hg
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, de+115467, b+48)
	a = m.M
	goto c
U:
	c7 = 0
	c8 = (c7 - l2) & 3
	if c8 == c7 {
		cB = l2
		goto aV
	}
	c9 = c8
	cz = b + 144 + l2<<2
	cA = l2
aW:
	ha = *(*int32)(unsafe.Add(a, uint32(cz)))
	if ha == 0 {
		bk = cA
		goto e
	}
	da = cA + 1
	db = c9 + -1
	if db != 0 {
		c9 = db
		cz = cz + 4
		cA = da
		goto aW
	}
	cB = da
aV:
	if uint32(l2+-1) < 3 {
		goto u
	}
	aw = b + 144 + cB<<2
	ax = cB
aX:
	hb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hb == 0 {
		bk = ax
		goto e
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if hc != 0 {
		goto aY
	}
	bk = ax + 1
	goto e
aP:
	cy = 0
	g8 = m.G1
	g9 = Fn1500(m, l3, c2, b+176, cy, b+144, l2, bn, g8+76025, cy)
	a = m.M
	if g9 < cy {
		goto c
	}
	goto U
Q:
	if l2 != 4 {
		goto aR
	}
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cx + 76025
	g1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, cx+115467, b)
	a = m.M
	goto c
R:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < c6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = c6 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = 0
	gZ = m.G1
	g0 = Fn1500(m, l3, c2, b+176, cw, b+144, l2, bn, gZ+76025, cw)
	a = m.M
	if g0 < cw {
		goto c
	}
	if 3 < uint32(l2) {
		goto u
	}
	goto U
S:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < c5 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = c5 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cu
	goto R
T:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < c4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = c4 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ct
	goto S
aQ:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < c3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = c3 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cs
	goto T
aY:
	hd = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if hd == 0 {
		goto aS
	}
	he = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if he == 0 {
		goto aT
	}
	dc = 4
	dd = ax + dc
	if dd != dc {
		aw = aw + 16
		ax = dd
		goto aX
	}
	goto u
aU:
	hk = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[354])))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dg == 0 {
		goto a3
	}
	ho = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, p, df)
	a = m.M
	t = ho
a4:
	if t != 0 {
		goto a5
	}
	gA = 890
a6:
	gB = m.G1
	Fn1374(m, gB+76011, gA, gB+2848)
	a = m.M
	E = 0
	n = b
d:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+144))
	if cg == 0 {
		goto v
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gC {
		goto v
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gD
	if gD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
v:
	ch = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if ch == 0 {
		goto w
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gE {
		goto w
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gF
	if gF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(n)+152))
	if ci == 0 {
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gG {
		goto x
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = gH
	if gH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(n)+156))
	if cj == 0 {
		goto y
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gI {
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gJ
	if gJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if ck == 0 {
		bl = E
		bm = n
		goto i
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gK {
		bl = E
		bm = n
		goto i
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gL
	if gL != 0 {
		bl = E
		bm = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	bl = E
	bm = n
	goto i
a3:
	hp = m.Env.PyObject_GetAttr(m, p, df)
	a = m.M
	t = hp
	goto a4
a5:
	hq = m.G31
	if t == hq {
		goto V
	}
	hr = m.G30
	if t == hr {
		goto V
	}
	hs = m.G5
	if t != hs {
		goto a7
	}
V:
	ht = m.G31
	dj = base.B2i32(t == ht)
a8:
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	if dj != 0 {
		goto a9
	}
	hu = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[355])))
	dm = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dm {
		E = cC
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dm + 1
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[355])))
	E = hw
	n = b
	goto d
j:
	if as == 0 {
		goto z
	}
	gq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gq {
		goto z
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gr
	if gr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if at == 0 {
		goto A
	}
	gs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gs {
		goto A
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gt
	if gt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if au == 0 {
		goto B
	}
	gu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gu {
		goto B
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gv
	if gv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	if ar == 0 {
		goto C
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gw {
		goto C
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gx
	if gx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	if av == 0 {
		E = ap
		n = aq
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gy {
		E = ap
		n = aq
		goto d
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gz
	if gz != 0 {
		E = ap
		n = aq
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	E = ap
	n = aq
	goto d
k:
	gn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gn {
		ap = aK
		aq = aL
		ar = aM
		as = aO
		at = aP
		au = aQ
		av = aR
		goto j
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gp
	if gp != 0 {
		ap = aK
		aq = aL
		ar = aM
		as = aO
		at = aP
		au = aQ
		av = aR
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ap = aK
	aq = aL
	ar = aM
	as = aO
	at = aP
	au = aQ
	av = aR
	goto j
X:
	gm = m.G1
	Fn1374(m, gm+76011, gl, gm+2848)
	a = m.M
	bj = 0
	aK = bj
	aL = b
	aM = bj
	aN = c
	aO = d
	aP = bj
	aQ = bj
	aR = bj
	goto k
f:
	gk = m.G1
	Fn1374(m, gk+76011, bi, gk+2848)
	a = m.M
	c0 = 0
	if aF == c0 {
		ap = c0
		aq = aD
		ar = aE
		as = aG
		at = aH
		au = aI
		av = aJ
		goto j
	}
	aK = c0
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
	aR = aJ
	goto k
g:
	gg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gg {
		goto Y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	if gh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	if ae == 0 {
		aD = W
		aE = X
		aF = Y
		bi = Z
		aG = aa
		aH = ab
		aI = ac
		aJ = ad
		goto f
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gi {
		aD = W
		aE = X
		aF = Y
		bi = Z
		aG = aa
		aH = ab
		aI = ac
		aJ = ad
		goto f
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gj
	if gj != 0 {
		aD = W
		aE = X
		aF = Y
		bi = Z
		aG = aa
		aH = ab
		aI = ac
		aJ = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aD = W
	aE = X
	aF = Y
	bi = Z
	aG = aa
	aH = ab
	aI = ac
	aJ = ad
	goto f
l:
	W = b7
	X = b8
	Y = b9
	Z = ca
	aa = cb
	ab = cc
	ac = cd
	ad = ce
	ao = cf
	ae = 0
	goto g
b:
	if V == 0 {
		aD = N
		aE = O
		aF = P
		bi = Q
		aG = R
		aH = S
		aI = T
		aJ = U
		goto f
	}
	b7 = N
	b8 = O
	b9 = P
	ca = Q
	cb = R
	cc = S
	cd = T
	ce = U
	cf = V
	goto l
Z:
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	N = f7
	O = f8
	P = f9
	Q = ga
	R = gb
	S = gc
	T = gd
	U = ge
	V = gf
	goto b
a:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		N = b
		O = w
		P = x
		Q = y
		R = z
		S = A
		T = B
		U = C
		V = D
		goto b
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f5
	if f5 != 0 {
		N = b
		O = w
		P = x
		Q = y
		R = z
		S = A
		T = B
		U = C
		V = D
		goto b
	}
	f6 = v
	f7 = b
	f8 = w
	f9 = x
	ga = y
	gb = z
	gc = A
	gd = B
	ge = C
	gf = D
	goto Z
a7:
	dh = 0
	di = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dh <= di {
		dj = di
		goto a8
	}
	ay = 0
	v = t
	w = ay
	x = dh
	y = 890
	z = ay
	A = ay
	B = ay
	C = ay
	D = ay
	goto a
a9:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		gA = 892
		goto a6
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		gl = 893
		goto X
	}
	hx = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[356])))
	hy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if do == 0 {
		goto ba
	}
	hz = m.T0[do].(func(*base.Module, int32, int32) int32)(m, p, dn)
	a = m.M
	F = hz
bb:
	if F != 0 {
		goto bc
	}
	gl = 894
	goto X
ba:
	hA = m.Env.PyObject_GetAttr(m, p, dn)
	a = m.M
	F = hA
	goto bb
bc:
	hB = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[357])))
	hC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if dq == 0 {
		goto bd
	}
	hD = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, F, dp)
	a = m.M
	I = hD
be:
	if I != 0 {
		goto bf
	}
	az = 0
	a3 = F
	a4 = az
	a5 = az
	a6 = 894
	a7 = az
	a8 = az
	a9 = az
	ba = az
aa:
	f0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f0 {
		bb = a4
		bc = a5
		bd = a6
		be = a7
		bf = a8
		bg = a9
		bh = ba
		goto D
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f1
	if f1 != 0 {
		bb = a4
		bc = a5
		bd = a6
		be = a7
		bf = a8
		bg = a9
		bh = ba
		goto D
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bb = a4
	bc = a5
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
D:
	if bb == 0 {
		N = b
		O = bc
		P = c
		Q = bd
		R = d
		S = be
		T = bf
		U = bg
		V = bh
		goto b
	}
	b0 = bb
	b1 = bc
	b2 = bd
	b3 = be
	b4 = bf
	b5 = bg
	b6 = bh
bg:
	f2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < f2 {
		N = b
		O = b1
		P = c
		Q = b2
		R = d
		S = b3
		T = b4
		U = b5
		V = b6
		goto b
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = f3
	if f3 != 0 {
		N = b
		O = b1
		P = c
		Q = b2
		R = d
		S = b3
		T = b4
		U = b5
		V = b6
		goto b
	}
	f6 = b0
	f7 = b
	f8 = b1
	f9 = c
	ga = b2
	gb = d
	gc = b3
	gd = b4
	ge = b5
	gf = b6
	goto Z
bd:
	hE = m.Env.PyObject_GetAttr(m, F, dp)
	a = m.M
	I = hE
	goto be
bf:
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dr {
		goto ab
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ds
	if ds != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	hF = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[354])))
	hG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if du == 0 {
		goto bh
	}
	hH = m.T0[du].(func(*base.Module, int32, int32) int32)(m, p, dt)
	a = m.M
	af = hH
bi:
	if af != 0 {
		goto bj
	}
	aT = 0
	b0 = I
	b1 = aT
	b2 = 894
	b3 = aT
	b4 = aT
	b5 = aT
	b6 = aT
	goto bg
bh:
	hI = m.Env.PyObject_GetAttr(m, p, dt)
	a = m.M
	af = hI
	goto bi
bj:
	hJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cD
	hK = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[358])))
	if ag == cD {
		dD = af
		dE = I
		goto bk
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dv {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dv + 1
bl:
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[359])))
	q = m.Env.PyObject_Vectorcall(m, hM, b+176|4, int32(-2147483646), ag)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	dA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dA {
		goto ae
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dB
	if dB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	if q != 0 {
		goto bm
	}
	dC = 0
	dD = dC
	dE = dC
bk:
	bq = 0
	bT = dD
	bU = dE
	bV = bq
	bW = bq
	bX = bq
	bY = bq
	bZ = cD
af:
	fZ = 894
	if bT == 0 {
		bb = bU
		bc = bV
		bd = fZ
		be = bW
		bf = bX
		bg = bY
		bh = bZ
		goto D
	}
	a3 = bT
	a4 = bU
	a5 = bV
	a6 = fZ
	a7 = bW
	a8 = bX
	a9 = bY
	ba = bZ
	goto aa
bm:
	dF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hN = m.G20
	if dF == hN {
		goto bn
	}
	hO = m.G21
	if dF != hO {
		goto bo
	}
bn:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if dG <= 1073741823 {
		goto bp
	}
	bw = 0
	e = q
	aU = 0
E:
	hR = m.G5
	hS = m.G30
	hT = m.G31
	dN = base.B2i32(aS == hT)
	bx = 0
	i = bx
	J = bw
	j = bx
	k = bx
	g = bx
ag:
	if aU != 0 {
		goto bq
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hV = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hU != hV {
		goto br
	}
	if dO <= J {
		goto m
	}
	hW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(hW+J<<2)))
	dP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if dP < 1073741824 {
		dR = dP
		cI = cG
		goto ah
	}
	cJ = cG
ai:
	h = cJ
	cL = J + 1
bs:
	dY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h0 = m.G21
	if dY == h0 {
		goto bt
	}
	h1 = m.G20
	if dY != h1 {
		goto bu
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dZ != 2 {
		aV = dZ
		goto aj
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d1 {
		d2 = d0
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d1 + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d2 = h2
bv:
	cM = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if d3 <= 1073741823 {
		cO = cM
		ea = bz
		eb = d3
		goto ak
	}
	aW = cM
	aX = bz
al:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		f = aW
		l = aX
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if ed == 0 {
		ei = aW
		ej = aX
		ek = h
		goto am
	}
	f = aW
	l = aX
n:
	if j == 0 {
		goto F
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		goto F
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = em
	if em != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto G
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eo
	if eo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	ep = 0
	id = m.Env.PyDict_SetItem(m, d, l, f)
	a = m.M
	if ep <= id {
		goto bw
	}
	fR = i
	fS = 895
bx:
	W = b
	X = fR
	Y = c
	Z = fS
	aa = d
	ab = l
	ac = f
	ad = g
	ao = e
	ae = ep
	goto g
an:
	if 1073741823 < cF {
		bw = bt
		e = bu
		aU = bv
		goto E
	}
	dM = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	if dM != 0 {
		bw = bt
		e = bu
		aU = bv
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bw = bt
	e = bu
	aU = bv
	goto E
bo:
	dJ = 894
	dK = 0
	br = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if br != 0 {
		goto by
	}
	bs = 0
	v = q
	w = bs
	x = c
	y = dJ
	z = d
	A = dK
	B = bs
	C = bs
	D = bs
	goto a
bp:
	dH = dG + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	dI = 0
	cF = dH
	bt = dI
	bu = q
	bv = dI
	goto an
by:
	hP = *(*int32)(unsafe.Add(a, uint32(br)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hP)+112))
	if dL == 0 {
		cE = 0
		v = q
		w = cE
		x = c
		y = dJ
		z = d
		A = dK
		B = cE
		C = cE
		D = br
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(q)))
	cF = hQ
	bt = -1
	bu = br
	bv = dL
	goto an
ao:
	fU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	fW = 0
	jl = Fn1525(m)
	a = m.M
	if jl != 0 {
		bT = K
		bU = fW
		bV = i
		bW = j
		bX = k
		bY = g
		bZ = e
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fT
	fX = m.G1
	if K != 0 {
		goto bz
	}
	fY = 30796
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fX + fY
	jm = m.G25
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, fX+60307, b+96)
	a = m.M
	bT = K
	bU = fW
	bV = i
	bW = j
	bX = k
	bY = g
	bZ = e
	goto af
aq:
	N = b
	O = fO
	P = c
	Q = fP
	R = d
	S = l
	T = f
	U = fQ
	V = e
	goto b
H:
	fO = cZ
	fP = 905
	fQ = g
	goto aq
ar:
	W = b
	X = fM
	Y = c
	Z = fN
	aa = d
	ab = l
	ac = f
	ad = s
	ao = e
	ae = 0
	goto g
as:
	v = o
	w = fL
	x = c
	y = 913
	z = d
	A = l
	B = f
	C = s
	D = e
	goto a
at:
	fM = fK
	fN = 914
	goto ar
o:
	a3 = bP
	a4 = bN
	a5 = bO
	a6 = bQ
	a7 = bR
	a8 = bS
	a9 = g
	ba = e
	goto aa
au:
	fI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fI {
		bN = bG
		bO = bH
		bP = bI
		bQ = bJ
		bR = bK
		bS = bL
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fJ
	if fJ != 0 {
		bN = bG
		bO = bH
		bP = bI
		bQ = bJ
		bR = bK
		bS = bL
		goto o
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bN = bG
	bO = bH
	bP = bI
	bQ = bJ
	bR = bK
	bS = bL
	goto o
bB:
	jk = m.G5
	bG = am
	bH = jk
	bI = aB
	bJ = 905
	bK = l
	bL = f
	bM = al
	goto au
bC:
	fO = L
	fP = 915
	fQ = bE
	goto aq
m:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	cK = m.Env.PyList_AsTuple(m, c)
	a = m.M
	if cK != 0 {
		goto bD
	}
	dW = m.G1
	Fn1374(m, dW+76011, 916, dW+2848)
	a = m.M
	aK = 0
	aL = b
	aM = i
	aN = c
	aO = d
	aP = j
	aQ = k
	aR = g
	goto k
bq:
	dS = m.T0[aU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dS != 0 {
		h = dS
		cL = J
		goto bs
	}
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto m
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn1396(m, dT, hY)
	a = m.M
	if hZ != 0 {
		goto bE
	}
	b7 = b
	b8 = i
	b9 = c
	ca = 894
	cb = d
	cc = j
	cd = k
	ce = g
	cf = e
	goto l
ah:
	*(*int32)(unsafe.Add(a, uint32(cI))) = dR + 1
	cJ = cI
	goto ai
br:
	if dO <= J {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e+16+J<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dQ {
		cJ = cH
		goto ai
	}
	dR = dQ
	cI = cH
	goto ah
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bD:
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if by == 0 {
		b7 = b
		b8 = i
		b9 = c
		ca = 916
		cb = d
		cc = j
		cd = k
		ce = g
		cf = cK
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = cK
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dX {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dX + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = d
	aK = by
	aL = b
	aM = i
	aN = c
	aO = d
	aP = j
	aQ = k
	aR = g
	goto k
am:
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	f = ei
	l = ej
	goto n
bu:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto bG
	}
	v = h
	w = i
	x = c
	y = 894
	z = d
	A = j
	B = k
	C = g
	D = e
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(cO))) = eb + 1
	aW = cO
	aX = ea
	goto al
bH:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d8 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d8 + 1
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741824 <= d9 {
		aW = cN
		aX = bA
		goto al
	}
	cO = cN
	ea = bA
	eb = d9
	goto ak
aj:
	if aV < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	h3 = m.G1
	h4 = m.G25
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, h3+124907, b+64)
	a = m.M
	v = h
	w = i
	x = c
	y = 894
	z = d
	A = j
	B = k
	C = g
	D = e
	goto a
bt:
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d4 == 2 {
		goto bH
	}
	aV = d4
	goto aj
bJ:
	d5 = 894
	if aV < 0 {
		v = h
		w = i
		x = c
		y = d5
		z = d
		A = j
		B = k
		C = g
		D = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	d6 = m.G1
	if aV == 1 {
		goto bK
	}
	d7 = 30796
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6 + d7
	h7 = m.G25
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, d6+60307, b+80)
	a = m.M
	v = h
	w = i
	x = c
	y = d5
	z = d
	A = j
	B = k
	C = g
	D = e
	goto a
bK:
	d7 = 125401
	goto bL
bG:
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto aw
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	if ef != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aw:
	ia = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	K = m.T0[cP].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if K == 0 {
		fT = 0
		goto ao
	}
	aY = m.T0[cP].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aY == 0 {
		fT = 1
		goto ao
	}
	ib = m.T0[cP].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ic = Fn1531(m, ib)
	a = m.M
	if !(0 <= ic) {
		bG = aY
		bH = i
		bI = K
		bJ = 894
		bK = j
		bL = k
		bM = r
		goto au
	}
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		f = aY
		l = K
		goto n
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		f = aY
		l = K
		goto n
	}
	ei = aY
	ej = K
	ek = r
	goto am
bw:
	ie = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < eq {
		goto bM
	}
	ig = m.G5
	*(*int32)(unsafe.Add(a, uint32(ig))) = eq + 1
bM:
	if i == 0 {
		goto I
	}
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		goto I
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = es
	if es != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if dN|(base.B2i32(aS == hS)|base.B2i32(aS == hR)) != 0 {
		eu = dN
		goto ax
	}
	et = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	ih = m.G5
	if 0 <= et {
		eu = et
		goto ax
	}
	b7 = b
	b8 = ih
	b9 = c
	ca = 897
	cb = d
	cc = l
	cd = f
	ce = g
	cf = e
	goto l
ax:
	if eu == 0 {
		goto ay
	}
	aA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	cQ = ii
bN:
	ah = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if ah == 0 {
		goto bO
	}
	ij = m.G5
	if ah != ij {
		goto bP
	}
bO:
	ev = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if ev != 0 {
		cQ = ev
		goto bN
	}
	cR = 0
	ai = cR
	aj = cR
	ak = cR
bQ:
	il = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[360])))
	im = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if ez == 0 {
		goto bR
	}
	in = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, f, ey)
	a = m.M
	aZ = in
bS:
	if aZ != 0 {
		goto bT
	}
	ip = m.G25
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = Fn1511(m, aA, iq)
	a = m.M
	if ir == 0 {
		goto bU
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+88)) = eA
	if bB == eA {
		goto J
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eB {
		goto J
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
J:
	Fn1512(m, aA, aj, ai, ak)
	a = m.M
ay:
	eO = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[361])))
	cT = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[362])))
	iy = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, ix, cT, iy)
	a = m.M
	if a0 == 0 {
		goto bV
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eP {
		u = a0
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eP + 1
	u = a0
az:
	iE = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[363])))
	iF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if eT == 0 {
		goto bW
	}
	iG = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, p, eS)
	a = m.M
	al = iG
bX:
	iI = m.G5
	if al != 0 {
		goto bY
	}
	bN = 0
	bO = iI
	bP = u
	bQ = 909
	bR = l
	bS = f
	goto o
aA:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fG <= bF {
		goto aB
	}
	if bF <= fG>>1 {
		goto aB
	}
	fH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fH {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fH + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF + 1
	ji = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ji+bF<<2))) = L
	i = L
	J = cL
	j = l
	k = f
	g = bE
	goto ag
bP:
	ew = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ew {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ew + 1
b0:
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ex + 1
b1:
	ik = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	aj = cS
	ak = ik
	goto bQ
bR:
	io = m.Env.PyObject_GetAttr(m, f, ey)
	a = m.M
	aZ = io
	goto bS
bU:
	Fn1512(m, aA, aj, ai, ak)
	a = m.M
	iw = m.G5
	fR = iw
	fS = 899
	goto bx
bT:
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		goto aC
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aC:
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eF {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eF + 1
b2:
	is = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < eG {
		goto aD
	}
	it = m.G5
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = eH
	if eH != 0 {
		goto aD
	}
	iu = m.G5
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
aD:
	if aj == 0 {
		goto K
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eI {
		goto K
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eJ
	if eJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if ai == 0 {
		goto L
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eK {
		goto L
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eL
	if eL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	if ak == 0 {
		goto M
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eM {
		goto M
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eN
	if eN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	iv = m.G5
	if f == iv {
		goto ay
	}
	L = f
	bE = g
	goto aA
bV:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto b3
	}
	iz = m.G11
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.G5
	iC = m.Env.PyErr_GivenExceptionMatches(m, eQ, iA)
	a = m.M
	if iC == 0 {
		cZ = iB
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	iD = m.G5
	eR = Fn1377(m, cT)
	a = m.M
	if eR == 0 {
		cZ = iD
		goto H
	}
	u = eR
	goto az
bW:
	iH = m.Env.PyObject_GetAttr(m, p, eS)
	a = m.M
	al = iH
	goto bX
bY:
	iJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iK = m.G43
	if iJ == iK {
		goto b4
	}
	am = 0
	aB = u
	eY = b + 176 | 4
	eZ = -2147483647
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = am
	iL = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[364])))
	if an == 0 {
		goto bB
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = e0 + 1
b6:
	s = m.Env.PyObject_Vectorcall(m, aB, eY, eZ, an)
	a = m.M
	if am == 0 {
		goto N
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e1 {
		goto N
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e2
	if e2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto aE
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aF
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	iM = m.G5
	if s == 0 {
		cZ = iM
		goto H
	}
	if g == 0 {
		goto O
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e9 {
		goto O
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fa
	if fa != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	iN = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[365])))
	iO = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if fc == 0 {
		goto b7
	}
	iP = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, bp, fb)
	a = m.M
	o = iP
b8:
	iR = m.G5
	if o != 0 {
		goto b9
	}
	fM = iR
	fN = 913
	goto ar
b4:
	cU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eU {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eU + 1
ca:
	eV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eV {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eV + 1
cb:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto aH
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	am = cV
	aB = cU
	eY = b + 176
	eZ = 2
	goto b5
b7:
	iQ = m.Env.PyObject_GetAttr(m, bp, fb)
	a = m.M
	o = iQ
	goto b8
b9:
	iS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iT = m.G20
	if iS != iT {
		goto cc
	}
	fd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fd <= bC {
		goto aI
	}
	if bC <= fd>>1 {
		goto aI
	}
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fe {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fe + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bC + 1
	iU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(iU+bC<<2))) = s
p:
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto aJ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fj
	if fj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	fk = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[361])))
	cW = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[366])))
	i1 = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, i0, cW, i1)
	a = m.M
	if a1 == 0 {
		goto ce
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fl {
		G = a1
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fl + 1
	G = a1
aK:
	i7 = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[367])))
	i8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fp == 0 {
		goto cf
	}
	i9 = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, G, fo)
	a = m.M
	H = i9
cg:
	fq = 914
	jb = m.G5
	if H != 0 {
		goto ch
	}
	W = b
	X = jb
	Y = c
	Z = fq
	aa = d
	ab = l
	ac = f
	ad = s
	ao = e
	ae = G
	goto g
cc:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = o
	ff = 0
	bD = m.Env.PyObject_VectorcallMethod(m, iY, b+176, int32(-2147483646), ff)
	a = m.M
	iZ = m.G5
	if bD == ff {
		fL = iZ
		goto as
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto p
aI:
	iV = m.Env.PyList_Append(m, o, s)
	a = m.M
	iW = m.G5
	if 0 <= iV {
		goto p
	}
	fL = iW
	goto as
ce:
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto ci
	}
	i2 = m.G11
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.G5
	i5 = m.Env.PyErr_GivenExceptionMatches(m, fm, i3)
	a = m.M
	if i5 == 0 {
		fK = i4
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	i6 = m.G5
	fn = Fn1377(m, cW)
	a = m.M
	if fn == 0 {
		fK = i6
		goto at
	}
	G = fn
	goto aK
cf:
	ja = m.Env.PyObject_GetAttr(m, G, fo)
	a = m.M
	H = ja
	goto cg
ch:
	fr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fr {
		goto aL
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fs
	if fs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aL:
	jc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jd = m.G43
	if jc == jd {
		goto cj
	}
	aC = 0
	fx = -2147483647
	a2 = H
	fy = b + 180
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aC
	fz = Fn1366(m, a2, fy, fx)
	a = m.M
	if aC == 0 {
		goto P
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fA {
		goto P
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB
	if fB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	fC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fC {
		goto aM
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fD
	if fD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aM:
	je = m.G5
	if fz != 0 {
		goto cl
	}
	W = b
	X = je
	Y = c
	Z = fq
	aa = d
	ab = l
	ac = f
	ad = s
	ao = e
	ae = 0
	goto g
cj:
	cX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ft {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ft + 1
cm:
	fu = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fu {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fu + 1
cn:
	fv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fv {
		goto aN
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fw
	if fw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aN:
	aC = cY
	fx = 2
	a2 = cX
	fy = b + 176
	goto ck
cl:
	jf = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < fE {
		goto aO
	}
	jg = m.G5
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = fF
	if fF != 0 {
		goto aO
	}
	jh = m.G5
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
aO:
	L = fz
	bE = s
	goto aA
aB:
	jj = m.Env.PyList_Append(m, c, L)
	a = m.M
	if jj != -1 {
		i = L
		J = cL
		j = l
		k = f
		g = bE
		goto ag
	}
	goto bC
bz:
	fY = 125401
	goto bA
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, ch, b, ci, T, U, aq, cj, ck, x, Q, cl, cm, cn, R, ar int32
	var c, co, as, cp, at, cq, S, cr, cs, ct, au, av, cu, d, aw, ax int32
	var cv, V, cw, D, ay, az, cx, cy, cz, aA, k, cA, aB, cB, aC, cC int32
	var cD, l, W, aD, aE, aF, cE, aG, cF, aH, cG, cH, y, aI, aJ, X int32
	var aK, aL, aM, Y, cI, cJ, v, cK, cL, Z, aa, aN, aO, aP, aQ, aR int32
	var ab, E, aS, cM, cN, F, aT, aU, G, aV, aW, aX, aY, aZ, cO, ac int32
	var cP, H, a0, a1, cQ, cR, cS, a2, n, cT, a3, cU, a4, cV, cW, o int32
	var ad, a5, a6, cX, a7, cY, a8, cZ, c0, z, a9, ba, ae, bb, bc, bd int32
	var c1, be, c2, bf, c3, bg, c4, c5, bh, c6, af, c7, I, bi, bj, c8 int32
	var c9, da, bk, p, db, bl, dc, bm, dd, de, q, ag, bn, bo, df, bp int32
	var dg, bq, dh, di, A, br, bs, ah, bt, bu, bv, ai, dj, dk, w, dl int32
	var dm, aj, ak, bw, bx, by, bz, bA, al, J, bB, dn, do, K, bC, bD int32
	var L, bE, bF, bG, am, bH, dp, an, dq, N, bI, bJ, dr, ds, dt, bK int32
	var r, du, bL, dv, bM, dw, dx, s, ao, bN, bO, dy, bP, dz, bQ, dA int32
	var dB, B, bR, bS, bT, bU, bV, bW, bX, bY, bZ, dC, b0, dD, b1, dE int32
	var dF, O, b2, b3, b4, b5, b6, b7, b8, b9, ca, C, t, u, cb, e int32
	var f, g, h, cc, cd, i, j, ce, cf, cg, P int32
	var dG int64
	_, _ = cn, ct
	ap = 0
	ch = m.G0
	b = ch - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	ci = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	if l3 == ap {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto d
	}
	if T == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 50364
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 125401
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, S+124823, b)
	a = m.M
d:
	cg = m.G1
	Fn3117(m, cg+50254, 95, cg+1959)
	a = m.M
	P = 0
f:
	m.G0 = b + 64
	return P
j:
	aw = 0
	if d != 0 {
		goto N
	}
	C = 106
e:
	t = 0
	u = C
b:
	cb = 0
	e = t
	f = cb
	g = cb
	h = u
a:
	Fn3098(m, d)
	a = m.M
	Fn3098(m, g)
	a = m.M
	Fn3098(m, f)
	a = m.M
	Fn3098(m, e)
	a = m.M
	cc = m.G1
	Fn3117(m, cc+50254, h, cc+1959)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cd == 0 {
		P = aw
		goto f
	}
	i = cd
	j = aw
c:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		P = j
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		P = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	P = j
	goto f
O:
	cu = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	d = cu
	goto j
P:
	if x == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
g:
	co = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[370])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if at == 0 {
		goto O
	}
	cq = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	d = cq
	goto j
h:
	if l2 != 1 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	c = R
	goto g
i:
	cj = m.G1
	ck = Fn3219(m, l3, l1+l2<<2, b+56, b+52, l2, T, cj+50364)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ck < 0 {
		goto P
	}
	if l2 != 0 {
		c = x
		goto g
	}
	if x != 0 {
		c = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 50364
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 125401
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, Q+124823, b+32)
	a = m.M
	goto d
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto i
N:
	ax = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[371])))
	V = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[372])))
	cw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cv, V, cw)
	a = m.M
	if D == 0 {
		goto S
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		k = D
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ay + 1
	k = D
k:
	cA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[373])))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aC == 0 {
		goto T
	}
	cC = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	l = cC
U:
	W = 107
	if l != 0 {
		goto V
	}
	aD = 0
	e = aD
	f = aD
	g = k
	h = W
	goto a
l:
	C = 107
	goto e
S:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto W
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, az, cy)
	a = m.M
	if cz == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aA = Fn3120(m, V)
	a = m.M
	if aA == 0 {
		goto l
	}
	k = aA
	goto k
T:
	cD = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	l = cD
	goto U
V:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	cE = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[374])))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aH == 0 {
		goto X
	}
	cG = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l, aG)
	a = m.M
	y = cG
Y:
	if y == 0 {
		bR = l
		bS = W
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	X = 0
	aK = Fn3225(m, d, y)
	a = m.M
	if X <= aK {
		goto Z
	}
	e = 0
	f = X
	g = y
	h = W
	goto a
X:
	cH = m.Env.PyObject_GetAttr(m, l, aG)
	a = m.M
	y = cH
	goto Y
p:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	C = ca
	goto e
q:
	t = 0
	u = 109
	goto b
r:
	t = 0
	u = 111
	goto b
s:
	t = 0
	u = 113
	goto b
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bW = 0
	bX = Fn3225(m, d, B)
	a = m.M
	if bW <= bX {
		goto ab
	}
	e = bW
	f = 0
	g = B
	h = ao
	goto a
n:
	bT = 0
	e = bT
	f = bR
	g = bT
	h = bS
	goto a
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if aK == 0 {
		goto ac
	}
	Y = 108
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[375])))
	v = Fn3109(m, cJ)
	a = m.M
	if v == 0 {
		C = Y
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = m.G43
	if cK == cL {
		goto ad
	}
	aR = b + 60
	ab = 0
	E = v
	aS = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	F = Fn3110(m, E, aR, aS)
	a = m.M
	Fn3098(m, ab)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if F == 0 {
		C = Y
		goto e
	}
	G = 0
	Fn3151(m, F, G, G, G)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		t = G
		u = Y
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	aX = 108
	aY = 0
	if aW != 0 {
		e = G
		f = aY
		g = aY
		h = aX
		goto a
	}
	b9 = F
	ca = aX
	goto p
ac:
	aZ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[371])))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[372])))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ac, cP)
	a = m.M
	if H == 0 {
		goto af
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		n = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
	n = H
w:
	cT = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[373])))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a4 == 0 {
		goto ag
	}
	cV = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	o = cV
ah:
	ad = 109
	if o != 0 {
		goto ai
	}
	e = 0
	f = X
	g = n
	h = ad
	goto a
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	aR = b + 56
	ab = aa
	E = Z
	aS = 2
	goto ae
af:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto al
	}
	cQ = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, a1, cR)
	a = m.M
	if cS == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	a2 = Fn3120(m, ac)
	a = m.M
	if a2 == 0 {
		goto q
	}
	n = a2
	goto w
ag:
	cW = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	o = cW
	goto ah
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	cX = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[377])))
	cY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if a8 == 0 {
		goto am
	}
	cZ = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, o, a7)
	a = m.M
	z = cZ
an:
	if z == 0 {
		t = o
		u = ad
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	ae = 0
	bb = Fn3225(m, d, z)
	a = m.M
	if ae <= bb {
		goto ao
	}
	e = 0
	f = ae
	g = z
	h = ad
	goto a
am:
	c0 = m.Env.PyObject_GetAttr(m, o, a7)
	a = m.M
	z = c0
	goto an
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if bb == 0 {
		goto ap
	}
	c1 = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < be {
		goto aq
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = be + 1
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = m.G5
	if 1073741823 < bf {
		i = c
		j = c3
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	c4 = m.G5
	if bg != 0 {
		i = c
		j = c4
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c5 = m.G5
	i = c
	j = c5
	goto c
ap:
	bh = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[371])))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[372])))
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c6, af, c7)
	a = m.M
	if I == 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		p = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bi + 1
	p = I
B:
	db = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[373])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bm == 0 {
		goto as
	}
	dd = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, p, bl)
	a = m.M
	q = dd
at:
	ag = 111
	if q != 0 {
		goto au
	}
	e = 0
	f = ae
	g = p
	h = ag
	goto a
ar:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto av
	}
	c8 = m.G11
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bj, c9)
	a = m.M
	if da == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bk = Fn3120(m, af)
	a = m.M
	if bk == 0 {
		goto r
	}
	p = bk
	goto B
as:
	de = m.Env.PyObject_GetAttr(m, p, bl)
	a = m.M
	q = de
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	df = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[378])))
	dg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bq == 0 {
		goto aw
	}
	dh = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, q, bp)
	a = m.M
	A = dh
ax:
	if A == 0 {
		t = q
		u = ag
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	ah = 0
	bt = Fn3225(m, d, A)
	a = m.M
	if ah <= bt {
		goto ay
	}
	e = ah
	f = 0
	g = A
	h = ag
	goto a
aw:
	di = m.Env.PyObject_GetAttr(m, q, bp)
	a = m.M
	A = di
	goto ax
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if bt == 0 {
		goto az
	}
	ai = 112
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[379])))
	w = Fn3109(m, dk)
	a = m.M
	if w == 0 {
		C = ai
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dm = m.G43
	if dl == dm {
		goto aA
	}
	bA = b + 60
	al = 0
	J = w
	bB = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	K = Fn3110(m, J, bA, bB)
	a = m.M
	Fn3098(m, al)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if K == 0 {
		C = ai
		goto e
	}
	L = 0
	Fn3151(m, K, L, L, L)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		t = L
		u = ai
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	bG = 112
	am = 0
	if bF == am {
		b9 = K
		ca = bG
		goto p
	}
	e = L
	f = am
	g = am
	h = bG
	goto a
az:
	bH = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[371])))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[372])))
	dq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dp, an, dq)
	a = m.M
	if N == 0 {
		goto aC
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		r = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bI + 1
	r = N
G:
	du = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[373])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bM == 0 {
		goto aD
	}
	dw = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, r, bL)
	a = m.M
	s = dw
aE:
	ao = 113
	if s != 0 {
		goto aF
	}
	e = ah
	f = 0
	g = r
	h = ao
	goto a
aA:
	aj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
aG:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx + 1
aH:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	bA = b + 56
	al = ak
	J = aj
	bB = 2
	goto aB
aC:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aI
	}
	dr = m.G11
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bJ, ds)
	a = m.M
	if dt == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bK = Fn3120(m, an)
	a = m.M
	if bK == 0 {
		goto s
	}
	r = bK
	goto G
aD:
	dx = m.Env.PyObject_GetAttr(m, r, bL)
	a = m.M
	s = dx
	goto aE
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dy = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[381])))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bQ == 0 {
		goto aJ
	}
	dA = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, s, bP)
	a = m.M
	B = dA
aK:
	if B != 0 {
		goto aa
	}
	bR = s
	bS = ao
	goto n
aJ:
	dB = m.Env.PyObject_GetAttr(m, s, bP)
	a = m.M
	B = dB
	goto aK
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if bX == 0 {
		goto aL
	}
	dC = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[382])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if b1 == 0 {
		goto aM
	}
	dE = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	O = dE
aN:
	if O != 0 {
		goto aO
	}
	t = 0
	u = 114
	goto b
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		i = c
		j = b6
		goto c
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	i = c
	j = b8
	goto c
aM:
	dF = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	O = dF
	goto aN
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(b2 <= 1073741823) {
		i = c
		j = O
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		i = c
		j = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = O
	goto c
}
func Fn11306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, fz, b, fA, a2, a3, bR, fB, fC, Q, aw, fD, fE, fF, ax, bS int32
	var c, E, fG, bT, fH, bU, fI, ay, fJ, fK, fL, bV, bW, fM, v, bX int32
	var fN, fO, fP, fQ, bY, bZ, b0, b1, b2, b3, b4, b5, R, fR, a4, S int32
	var fS, b6, a5, b7, a6, b8, fT, T, n, o, fU, b9, fV, ca, fW, fX int32
	var w, cb, cc, cd, fY, fZ, d, ce, a7, cf, cg, ch, f0, ci, f1, f2 int32
	var az, f3, f4, ad, a8, cj, ck, k, p, aA, cl, f5, i, f6, U, f7 int32
	var x, f8, f9, ga, ae, a9, ba, cm, cn, bb, bc, co, bd, gb, be, cp int32
	var gc, cq, bf, cr, bg, bh, cs, ct, bi, cu, gd, q, aB, cv, cw, cx int32
	var cy, cz, cA, F, ge, bj, V, gf, cB, bk, gg, gh, cC, cD, cE, ac int32
	var aC, aD, gi, gj, aE, cF, cG, cH, cI, aF, aG, aH, aI, cJ, cK, cL int32
	var gk, W, K, gl, cM, gm, gn, gp, gq, gr, bl, cN, bm, cO, gs, cP int32
	var bn, cQ, gt, gu, bo, cR, r, cS, cT, cU, gv, gw, aJ, cV, cW, cX int32
	var cY, gx, cZ, gy, bp, c0, c1, bq, c2, c3, c4, br, c5, c6, c7, c8 int32
	var aK, c9, da, db, dc, dd, af, gz, de, gA, df, gB, gC, aL, dg, dh int32
	var gD, gE, gF, gG, gH, gI, bs, ag, ah, ai, aj, bt, L, di, aM, dj int32
	var dk, dl, dm, ak, dn, do, dp, bu, dq, gJ, X, G, H, gK, dr, gL int32
	var ds, gM, gN, y, dt, gO, gP, l, du, bv, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, gQ, gR, gS, gT, al, am, gU, j, gV, Y, gW int32
	var z, gX, gY, gZ, an, bw, bx, dG, dH, by, bz, dI, bA, g0, bB, dJ int32
	var g1, dK, bC, dL, bD, bE, dM, dN, bF, dO, g2, s, aN, g3, g4, g5 int32
	var g6, aO, dP, Z, dQ, dR, dS, g7, dT, g8, g9, dU, ha, hb, hc, hd int32
	var he, dV, dW, dX, dY, hf, hg, hh, hi, hj, hk, hl, dZ, t, d0, d1 int32
	var d2, hm, hn, aP, d3, d4, d5, d6, ho, d7, hp, bG, d8, d9, ea, eb int32
	var bH, ec, ed, ee, ef, eg, aQ, eh, ei, ej, ek, ao, hq, el, hr, em int32
	var hs, ht, aR, en, eo, hu, hv, hw, hx, hy, hz, bI, ep, eq, er, es int32
	var bJ, et, eu, ev, ew, ex, hA, hB, ap, ey, ez, eA, eB, eC, eD, eE int32
	var aa, hC, bK, ab, hD, eF, bL, eG, bM, eH, hE, aS, aT, aU, hF, eI int32
	var hG, eJ, hH, hI, A, eK, hJ, hK, aV, eL, bN, eM, eN, eO, eP, eQ int32
	var eR, aq, eS, hL, eT, hM, hN, hO, hP, hQ, eU, eV, eW, eX, hR, hS int32
	var hT, hU, hV, hW, hX, eY, u, eZ, e0, e1, hY, hZ, aW, e2, e3, e4 int32
	var e5, e6, e7, h0, e8, e9, fa, h1, aX, fb, fc, h2, h3, h4, h5, h6 int32
	var h7, bO, fd, fe, ff, fg, bP, fh, B, C, D, aY, fi, fj, N, O int32
	var P, aZ, fk, fl, ar, as, at, a0, fm, fn, fo, fp, fq, fr, e, f int32
	var g, h, fs, ft, fu, fv, J, I, a1, fw, fx, fy, au, av int32
	var h8 int64
	_, _, _ = fF, fL, gj
	bQ = 0
	fz = m.G0
	b = fz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	fA = m.G1
	h8 = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h8
	if l3 == bQ {
		goto O
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto e
	}
	if a2 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 41526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 125401
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, ay+124823, b)
	a = m.M
e:
	fy = m.G1
	Fn11032(m, fy+41477, 977, fy+933)
	a = m.M
	au = 0
	av = b
h:
	m.G0 = av + 112
	return au
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto aB
	}
	bX = 0
	N = bX
	O = bX
	P = 978
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		ar = N
		as = O
		at = P
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fk {
		ar = N
		as = O
		at = P
		goto j
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fl
	if fl != 0 {
		ar = N
		as = O
		at = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ar = N
	as = O
	at = P
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	fo = m.G1
	Fn11032(m, fo+41477, at, fo+933)
	a = m.M
	e = 0
	f = b
	g = ar
	h = as
a:
	if h == 0 {
		goto o
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fs {
		goto o
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ft
	if ft != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		J = e
		I = f
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		J = e
		I = f
		goto g
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		J = e
		I = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	J = e
	I = f
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+60))
	if a1 == 0 {
		au = J
		av = I
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fw {
		au = J
		av = I
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fx
	if fx != 0 {
		au = J
		av = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	au = J
	av = I
	goto h
aC:
	fM = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	v = fM
	goto Q
aD:
	if Q == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
p:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	fG = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[384])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if bU == E {
		goto aC
	}
	fI = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	v = fI
	goto Q
O:
	if l2 != 1 {
		goto aA
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bS {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bS + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	c = ax
	goto p
P:
	fB = m.G1
	fC = Fn11199(m, l3, l1+l2<<2, b+64, b+60, l2, a2, fB+41526)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fC < 0 {
		goto aD
	}
	if l2 != 0 {
		c = Q
		goto p
	}
	if Q != 0 {
		c = Q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 41526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 125401
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aw+124823, b+32)
	a = m.M
	goto e
az:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	goto P
R:
	fp = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < fq {
		e = fp
		f = b
		g = l
		h = d
		goto a
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq + 1
	e = fr
	f = b
	g = l
	h = d
	goto a
aB:
	fN = m.G31
	if v == fN {
		goto S
	}
	fO = m.G30
	if v == fO {
		goto S
	}
	fP = m.G5
	if v != fP {
		goto aG
	}
S:
	fQ = m.G31
	b0 = base.B2i32(v == fQ)
aH:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	if b0 == 0 {
		goto aI
	}
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
		J = b3
		I = b
		goto g
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 + 1
	J = b5
	I = b
	goto g
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		N = B
		O = C
		P = D
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fi {
		N = B
		O = C
		P = D
		goto i
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fj
	if fj != 0 {
		N = B
		O = C
		P = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	N = B
	O = C
	P = D
	goto i
aG:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto aH
	}
	B = bY
	C = 0
	D = 978
	goto d
aI:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(R)+92))
	a4 = fR
aJ:
	S = *(*int32)(unsafe.Add(a, uint32(a4)))
	if S == 0 {
		goto aK
	}
	fS = m.G5
	if S != fS {
		goto aL
	}
aK:
	b6 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if b6 != 0 {
		a4 = b6
		goto aJ
	}
	a5 = 0
	T = a5
	n = a5
	o = a5
aM:
	fU = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[385])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if ca == 0 {
		goto aN
	}
	fW = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	w = fW
aO:
	cb = 982
	if w != 0 {
		goto aP
	}
	k = 0
	p = cb
f:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	cl = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if cl == aA {
		i = 0
		goto aQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	i = f5
aQ:
	f6 = m.G75
	U = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = m.G76
	if i == U {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(f7)))
	if i == x {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+84))
	if -1 < f9 {
		goto U
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ga&64 == 0 {
		goto U
	}
	if U == 0 {
		goto aR
	}
	ae = 1
	if i == U {
		q = ae
		goto b
	}
	if i == x {
		q = ae
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if a9 != 0 {
		goto aS
	}
	ba = i
aT:
	if ba == 0 {
		goto aU
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	if cm != U {
		ba = cm
		goto aT
	}
	q = ae
b:
	aB = q
r:
	cC = aB
aV:
	if cC == 0 {
		goto aW
	}
q:
	cD = m.G1
	Fn11032(m, cD+41477, p, cD+933)
	a = m.M
	Fn11033(m, R, b+108, b+100, b+104)
	a = m.M
	cE = m.Env.PyThreadState_Get(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto V
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if gi == ac {
		goto V
	}
	gj = m.Env.PyException_SetTraceback(m, aD, ac)
	a = m.M
V:
	aE = *(*int32)(unsafe.Add(a, uint32(cE)+88))
	*(*int32)(unsafe.Add(a, uint32(cE)+88)) = aD
	if aE == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	aF = 986
	aG = b + 104
	aH = b + 100
	aI = b + 108
	if ac == 0 {
		ag = aG
		ah = aF
		ai = aH
		aj = aI
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		ag = aG
		ah = aF
		ai = aH
		aj = aI
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		ag = aG
		ah = aF
		ai = aH
		aj = aI
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ag = aG
	ah = aF
	ai = aH
	aj = aI
k:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = bt
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt
	L = ah
l:
	di = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = T
	if aM == 0 {
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dj {
		goto u
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dk
	if dk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto v
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	ak = 0
	if o == ak {
		B = ak
		C = k
		D = L
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		B = ak
		C = k
		D = L
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		B = ak
		C = k
		D = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	B = ak
	C = k
	D = L
	goto d
aL:
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b7 + 1
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b8 + 1
aY:
	fT = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	n = a6
	o = fT
	goto aM
aN:
	fX = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	w = fX
	goto aO
W:
	gK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[386])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if ds == 0 {
		goto aZ
	}
	gM = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, c, dr)
	a = m.M
	y = gM
a0:
	if y == 0 {
		goto X
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dt + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	l = m.Env.PyObject_VectorcallMethod(m, gP, b+64, int32(-2147483646), int32(0))
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	if du < 1073741824 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
w:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	if l == dy {
		goto X
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	if G == dz {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if X == 0 {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	if H == 0 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	gQ = m.G31
	if l == gQ {
		goto Y
	}
	gR = m.G30
	if l == gR {
		goto Y
	}
	gS = m.G5
	if l != gS {
		goto a3
	}
Y:
	gT = m.G31
	ev = base.B2i32(l == gT)
a4:
	if ev != 0 {
		goto a5
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ew + 1
a6:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = m.Env.PyObject_VectorcallMethod(m, hB, b+64, int32(-2147483647), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto Z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ap != 0 {
		goto a7
	}
	ar = l
	as = d
	at = 1003
	goto j
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dp {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dp + 1
a9:
	bu = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
ba:
	gJ = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	X = V
	G = bu
	H = gJ
	goto W
aW:
	cL = *(*int32)(unsafe.Add(a, uint32(R)+88))
	gk = m.G70
	if cL == 0 {
		L = p
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	K = *(*int32)(unsafe.Add(a, uint32(gk)))
	if W == K {
		goto A
	}
	gl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if cM&67108864 == 0 {
		goto bb
	}
	gm = Fn11051(m, W, K)
	a = m.M
	bo = gm
aa:
	if bo == 0 {
		L = p
		goto l
	}
A:
	cR = m.G1
	Fn11032(m, cR+41477, p, cR+933)
	a = m.M
	Fn11033(m, R, b+104, b+100, b+108)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cS + 1
bc:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	cU = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aJ = m.Env.PyObject_VectorcallMethod(m, gw, b+64, int32(-2147483645), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if aJ == 0 {
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ac:
	gx = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < cZ {
		goto bf
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = cZ + 1
bf:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < c0 {
		goto ad
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = c1
	if c1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c4 < 1073741824 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = T
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	if aK == c9 {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto D
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dd
	if dd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	af = 0
	gz = m.G5
	if o == af {
		e = gz
		f = b
		g = af
		h = k
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	gA = m.G5
	if 1073741823 < de {
		e = gA
		f = b
		g = af
		h = k
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	gB = m.G5
	if df != 0 {
		e = gB
		f = b
		g = af
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	gC = m.G5
	e = gC
	f = b
	g = af
	h = k
	goto a
U:
	gg = m.Env.PyErr_GivenExceptionMatches(m, i, U)
	a = m.M
	if gg != 0 {
		goto q
	}
	gh = m.Env.PyErr_GivenExceptionMatches(m, i, x)
	a = m.M
	cC = gh
	goto aV
bh:
	if n == 0 {
		goto E
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if T == 0 {
		goto F
	}
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if o == 0 {
		goto G
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto G
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bj = ge
bi:
	V = *(*int32)(unsafe.Add(a, uint32(bj)))
	if V == 0 {
		goto bj
	}
	gf = m.G5
	if V != gf {
		goto a8
	}
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cB != 0 {
		bj = cB
		goto bi
	}
	bk = 0
	X = bk
	G = bk
	H = bk
	goto W
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cc + 1
bk:
	cd = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	d = m.Env.PyObject_VectorcallMethod(m, fZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if ce < 1073741824 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	if d != 0 {
		goto bm
	}
	k = 0
	p = cb
	goto f
bl:
	a7 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cg = a7
bo:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto H
bn:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf
	goto bo
bm:
	f0 = m.Env.PyObject_Size(m, d)
	a = m.M
	switch f0 + 1 {
	case 0:
		k = d
		p = 983
		goto f
	case 1:
	default:
		goto bh
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f2
	az = 984
	f3 = m.G6
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ad = Fn11037(m, f4, b+68, -2147483647)
	a = m.M
	if ad == ci {
		k = d
		p = az
		goto f
	}
	a8 = 0
	Fn11082(m, ad, a8, a8, a8)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		k = d
		p = az
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		k = d
		p = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	k = d
	p = az
	goto f
aR:
	cq = 1
	if i == x {
		q = cq
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bf == 0 {
		goto bp
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if 1 <= cr {
		goto bq
	}
	aB = 0
	goto r
aU:
	gb = m.G14
	if U == gb {
		q = ae
		goto b
	}
	be = i
br:
	if be == 0 {
		goto bs
	}
	cp = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if cp != x {
		be = cp
		goto br
	}
	q = ae
	goto b
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if !(1 <= cn) {
		aB = 0
		goto r
	}
	bb = a9 + 16
	bc = cn + -1
bt:
	co = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = base.B2i32(co == U) | base.B2i32(co == x)
	if bd != 0 {
		q = bd
		goto b
	}
	if bc != 0 {
		bb = bb + 4
		bc = bc + -1
		goto bt
	}
	q = bd
	goto b
bs:
	gc = m.G14
	aB = base.B2i32(x == gc)
	goto r
bp:
	bi = i
bu:
	if bi == 0 {
		goto bv
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cu != x {
		bi = cu
		goto bu
	}
	q = cq
	goto b
bq:
	bg = bf + 16
	bh = cr + -1
bw:
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	ct = base.B2i32(cs == x)
	if cs == x {
		q = ct
		goto b
	}
	if bh != 0 {
		bg = bg + 4
		bh = bh + -1
		goto bw
	}
	q = ct
	goto b
bv:
	gd = m.G14
	q = base.B2i32(x == gd)
	goto b
bb:
	gn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if -1 < gp {
		goto m
	}
	if -1 < cM {
		goto m
	}
	gq = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if gq&1073741824 == 0 {
		goto m
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if gr&64 == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if bl == 0 {
		goto bx
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if cN < 1 {
		L = p
		goto l
	}
	bm = bl + 16
	cO = cN
by:
	gs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gs == K {
		goto A
	}
	cP = cO + -1
	if cP == 0 {
		L = p
		goto l
	}
	bm = bm + 4
	cO = cP
	goto by
m:
	gu = m.Env.PyErr_GivenExceptionMatches(m, W, K)
	a = m.M
	bo = gu
	goto aa
bx:
	bn = W
bz:
	if bn == 0 {
		goto bA
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if cQ != K {
		bn = cQ
		goto bz
	}
	goto A
bA:
	gt = m.G14
	bo = base.B2i32(K == gt)
	goto aa
be:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn11228(m, aL, b+84, b+80, b+76)
	a = m.M
	Fn11033(m, aL, b+96, b+92, b+88)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto af
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	if dh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11034(m, aL, gD, gE, gF)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11078(m, aL, gG, gH, gI)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	ag = b + 76
	ah = 988
	ai = b + 80
	aj = b + 84
	goto k
bg:
	br = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c6 = br
bC:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto B
bB:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5
	goto bC
aZ:
	gN = m.Env.PyObject_GetAttr(m, c, dr)
	a = m.M
	y = gN
	goto a0
a3:
	eu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= eu {
		ev = eu
		goto a4
	}
	B = l
	C = d
	D = 1002
	goto d
X:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	am = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if am == al {
		j = al
		goto bD
	}
	gU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	j = gU
bD:
	gV = m.G80
	Y = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = m.G79
	if j == Y {
		Z = am
		goto I
	}
	z = *(*int32)(unsafe.Add(a, uint32(gW)))
	if j == z {
		Z = am
		goto I
	}
	gX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+84))
	if -1 < gY {
		goto ag
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if gZ&64 == 0 {
		goto ag
	}
	if Y == 0 {
		goto bE
	}
	an = 1
	if j == Y {
		s = an
		goto c
	}
	if j == z {
		s = an
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if bw != 0 {
		goto bF
	}
	bx = j
bG:
	if bx == 0 {
		goto bH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bx)+128))
	if dG != Y {
		bx = dG
		goto bG
	}
	s = an
c:
	aN = s
J:
	aO = am
	dP = aN
bI:
	if dP == 0 {
		goto bJ
	}
	Z = aO
I:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = dQ
	if Z == dQ {
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dR {
		goto K
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS
	if dS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	g7 = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < dT {
		goto ah
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = dT + 1
ah:
	eg = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = X
	if aQ == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
L:
	if G == 0 {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	ao = 0
	hq = m.G5
	if H == ao {
		e = hq
		f = b
		g = ao
		h = d
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	hr = m.G5
	if 1073741823 < el {
		e = hr
		f = b
		g = ao
		h = d
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = em
	hs = m.G5
	if em != 0 {
		e = hs
		f = b
		g = ao
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ht = m.G5
	e = ht
	f = b
	g = ao
	h = d
	goto a
a2:
	bv = du + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dw = bv
bL:
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dx
	if dx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto w
bK:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv
	goto bL
ai:
	Fn11034(m, F, G, X, H)
	a = m.M
	B = 0
	C = d
	D = et
	goto d
aj:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(ep))) = bJ
	*(*int32)(unsafe.Add(a, uint32(er))) = bJ
	*(*int32)(unsafe.Add(a, uint32(eq))) = bJ
	et = es
	goto ai
bM:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Fn11228(m, aR, b+88, b+92, b+96)
	a = m.M
	Fn11033(m, aR, b+76, b+80, b+84)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto ak
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11034(m, aR, hu, hv, hw)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11078(m, aR, hx, hy, hz)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	ep = b + 92
	eq = b + 96
	er = b + 88
	es = 999
	goto aj
bJ:
	if aO != 0 {
		goto bN
	}
	dU = 0
bO:
	ha = m.G76
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.G75
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = Fn11086(m, dU, hd, hb)
	a = m.M
	if he == 0 {
		goto bP
	}
	dV = m.G1
	Fn11032(m, dV+41477, 993, dV+933)
	a = m.M
	dW = b + 108
	dX = b + 104
	dY = b + 100
	Fn11033(m, F, dW, dX, dY)
	a = m.M
	hf = m.Env.PyThreadState_Get(m)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11078(m, hf, hg, hh, hi)
	a = m.M
	ep = dX
	eq = dY
	er = dW
	es = 997
	goto aj
ag:
	g3 = m.Env.PyErr_GivenExceptionMatches(m, j, Y)
	a = m.M
	if g3 == 0 {
		goto bQ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	Z = g4
	goto I
bE:
	dK = 1
	if j == z {
		s = dK
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if bC == 0 {
		goto bR
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if 1 <= dL {
		goto bS
	}
	aN = 0
	goto J
bH:
	g0 = m.G14
	if Y == g0 {
		s = an
		goto c
	}
	bB = j
bT:
	if bB == 0 {
		goto bU
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	if dJ != z {
		bB = dJ
		goto bT
	}
	s = an
	goto c
bF:
	dH = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if !(1 <= dH) {
		aN = 0
		goto J
	}
	by = bw + 16
	bz = dH + -1
bV:
	dI = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = base.B2i32(dI == Y) | base.B2i32(dI == z)
	if bA != 0 {
		s = bA
		goto c
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bV
	}
	s = bA
	goto c
bU:
	g1 = m.G14
	aN = base.B2i32(z == g1)
	goto J
bR:
	bF = j
bW:
	if bF == 0 {
		goto bX
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if dO != z {
		bF = dO
		goto bW
	}
	s = dK
	goto c
bS:
	bD = bC + 16
	bE = dL + -1
bY:
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	dN = base.B2i32(dM == z)
	if dM == z {
		s = dN
		goto c
	}
	if bE != 0 {
		bD = bD + 4
		bE = bE + -1
		goto bY
	}
	s = dN
	goto c
bX:
	g2 = m.G14
	s = base.B2i32(z == g2)
	goto c
bQ:
	g5 = m.Env.PyErr_GivenExceptionMatches(m, j, z)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	aO = g6
	dP = g5
	goto bI
bN:
	g9 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dU = g9
	goto bO
bP:
	hj = m.G70
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = Fn11031(m, F, hk)
	a = m.M
	if hl == 0 {
		et = 993
		goto ai
	}
	dZ = m.G1
	Fn11032(m, dZ+41477, 993, dZ+933)
	a = m.M
	Fn11033(m, F, b+100, b+104, b+108)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d0 + 1
bZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	d2 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aP = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483645), int32(0))
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto al
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if aP == 0 {
		goto bM
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto am
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	ho = m.G5
	d7 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < d7 {
		goto b1
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = d7 + 1
b1:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ea {
		goto ao
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ec {
		goto ap
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ed
	if ed != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto aq
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ef
	if ef != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto ah
a5:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bK = hC
b2:
	ab = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ab == 0 {
		goto b3
	}
	hD = m.G5
	if ab != hD {
		goto b4
	}
b3:
	eF = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if eF != 0 {
		bK = eF
		goto b2
	}
	bL = 0
	aS = bL
	aT = bL
	aU = bL
b5:
	hF = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[385])))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if eJ == 0 {
		goto b6
	}
	hH = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	A = hH
b7:
	if A == 0 {
		goto ar
	}
	eK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eK {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eK + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aV = m.Env.PyObject_VectorcallMethod(m, hK, b+64, int32(-2147483646), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(A)))
	if eL < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
N:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eP
	if aV == eP {
		goto ar
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eQ {
		goto as
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eR
	if eR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Fn11010(m, aT)
	a = m.M
	Fn11010(m, aS)
	a = m.M
	Fn11010(m, aU)
	a = m.M
	goto R
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eA {
		goto at
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eB
	if eB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		e = eC
		f = b
		g = l
		h = d
		goto a
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = eD + 1
	e = eE
	f = b
	g = l
	h = d
	goto a
b4:
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG + 1
ca:
	bM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eH {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eH + 1
cb:
	hE = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	aS = ab
	aT = bM
	aU = hE
	goto b5
b6:
	hI = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	A = hI
	goto b7
ar:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	eS = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	if eS == aq {
		eT = aq
		goto cc
	}
	hL = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eT = hL
cc:
	hM = m.G76
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.G75
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = Fn11086(m, eT, hP, hN)
	a = m.M
	if hQ == 0 {
		goto cd
	}
	eU = m.G1
	Fn11032(m, eU+41477, 1007, eU+933)
	a = m.M
	eV = b + 108
	eW = b + 100
	eX = b + 104
	Fn11033(m, aa, eV, eW, eX)
	a = m.M
	hR = m.Env.PyThreadState_Get(m)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11078(m, hR, hS, hT, hU)
	a = m.M
	fd = eW
	fe = eX
	ff = 1009
	fg = eV
ce:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(fd))) = bP
	*(*int32)(unsafe.Add(a, uint32(fg))) = bP
	*(*int32)(unsafe.Add(a, uint32(fe))) = bP
	fh = ff
cf:
	Fn11034(m, aa, aT, aS, aU)
	a = m.M
	B = l
	C = d
	D = fh
	goto d
b9:
	bN = eL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eN = bN
ch:
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	if eO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto N
cg:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto N
	}
	eN = eM
	goto ch
cd:
	hV = m.G70
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = Fn11031(m, aa, hW)
	a = m.M
	if hX == 0 {
		fh = 1007
		goto cf
	}
	eY = m.G1
	Fn11032(m, eY+41477, 1007, eY+933)
	a = m.M
	Fn11033(m, aa, b+104, b+100, b+108)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eZ + 1
ci:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e0 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	e1 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto au
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if aW == 0 {
		goto ck
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e4 {
		goto av
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e5
	if e5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
av:
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11010(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fa
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11010(m, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fa
	Fn11034(m, aa, aT, aS, aU)
	a = m.M
	goto R
ck:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn11228(m, aX, b+84, b+80, b+76)
	a = m.M
	Fn11033(m, aX, b+96, b+92, b+88)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11034(m, aX, h2, h3, h4)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11078(m, aX, h5, h6, h7)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	fd = b + 80
	fe = b + 76
	ff = 1011
	fg = b + 84
	goto ce
}
func Fn13673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, gd, b, cg, ch, g, bA, bB, bC, ci, bD, cj, ck, cl, ge, cm int32
	var gf, cn, gg, co, gh, cp, aX, gi, gj, bE, cq, cr, gk, cs, gl, ct int32
	var aY, cu, bF, bG, cv, gm, cw, cx, bH, Q, R, gn, gp, gq, gr, cy int32
	var bI, cz, bJ, cA, gs, cB, gt, gu, gv, bK, cC, gw, cD, gx, bL, A int32
	var S, cE, aZ, bM, bN, cF, gy, cG, cH, u, gz, a0, gA, gB, gC, gD int32
	var cI, cJ, cK, cL, cM, c, cN, cO, cP, cQ, gE, v, gF, Y, gG, gH int32
	var gI, gJ, cR, gK, gL, a1, gM, gN, Z, cS, cT, cU, cV, gO, gP, gQ int32
	var cW, cX, gR, gS, a2, gT, gU, aa, cY, cZ, c0, gV, gW, c1, gX, bO int32
	var gY, ab, c2, c3, gZ, g0, g1, c4, o, g2, c5, g3, c6, g4, g5, p int32
	var c7, c8, g6, g7, bP, bQ, c9, da, db, dc, ac, dd, T, de, df, U int32
	var dg, dh, di, dj, g8, dk, ad, dl, dm, g9, bR, ha, dn, bS, hb, hc int32
	var do, hd, he, hf, hg, dp, dq, ae, hh, hi, hj, hk, dr, ds, dt, hl int32
	var bT, hm, af, du, dv, hn, ho, hp, dw, f, ag, dx, hq, hr, dy, dz int32
	var a3, dA, hs, dB, dC, i, bU, B, l, ht, hu, dD, hv, bV, dE, bW int32
	var dF, dG, bX, bY, dH, dI, hw, hx, hy, dJ, dK, dL, dM, bZ, dN, h int32
	var dO, dP, hz, dQ, b0, hA, dR, hB, hC, j, ah, dS, dT, b1, w, dU int32
	var b2, dV, hD, dW, hE, hF, dX, dY, C, D, dZ, d0, d1, d2, hG, d3 int32
	var hH, hI, d4, hJ, hK, hL, hM, b3, d5, E, d6, d7, d8, d9, hN, b4 int32
	var hO, b5, ea, eb, a4, b6, b7, F, G, H, x, I, ec, ed, ee, a5 int32
	var a6, a7, a8, a9, ba, bb, ef, eg, ai, aj, ak, al, am, an, q, hP int32
	var eh, hQ, ei, hR, hS, n, ej, ek, el, hT, b8, hU, ao, em, en, hV int32
	var hW, hX, eo, r, hY, hZ, b9, ca, ep, eq, er, es, et, eu, ap, V int32
	var h0, h1, y, ev, ew, ex, ey, ez, bc, eA, h2, eB, eC, J, h3, h4 int32
	var eD, eE, eF, eG, z, eH, eI, h5, aq, h6, h7, h8, h9, ia, ar, eJ int32
	var eK, eL, eM, ib, ic, as, eN, eO, eP, eQ, cb, cc, eR, eS, eT, eU int32
	var W, eV, eW, at, eX, eY, eZ, e0, e1, e2, e3, au, e4, id, cd, ie int32
	var av, e5, e6, ig, ih, ii, e7, s, ij, e8, ik, e9, il, im, t, fa int32
	var fb, in, io, ce, cf, fc, fd, fe, ff, X, fg, aw, fh, ip, fi, fj int32
	var fk, fl, fm, ax, iq, ir, is, it, ay, d, e, fn, bd, fo, fp, fq int32
	var fr, fs, ft, be, az, aA, aB, aC, aD, aE, fu, fv, aF, aG, aH, aI int32
	var aJ, fw, fx, fy, fz, fA, fB, aK, aL, aM, aN, aO, fC, fD, aP, aQ int32
	var aR, aS, bf, bg, bh, bi, fE, fF, K, bj, bk, bl, bm, L, fG, fH int32
	var fI, fJ, fK, k, N, O, P, fL, fM, bn, fN, fO, bo, fP, fQ, bp int32
	var fR, fS, bq, fT, fU, br, fV, fW, fX, fY, aT, bs, iu, iv, iw, bt int32
	var fZ, f0, bu, f1, f2, bv, f3, f4, bw, f5, f6, bx, f7, f8, f9, ga int32
	var gb, aU, aV int32
	var gc, ix, iy, iz, aW, by int64
	_, _, _, _ = gz, gC, h3, iw
	bz = 0
	gd = m.G0
	b = gd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	cg = 2
	if cg < l2 {
		goto aJ
	}
	ch = cg
aK:
	g = m.Env.PyTuple_FromArray(m, l1+8, ch+-2)
	a = m.M
	if g == 0 {
		aU = b
		aV = bz
		goto e
	}
	bA = m.G1
	ix = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iz
	if l3 == 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB < 0 {
		goto N
	}
	if bB == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ci + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
aL:
	ck = 2
	if l2 < ck {
		goto aP
	}
	cl = ck
aQ:
	ge = m.G1
	cm = 0
	gf = Fn13583(m, l3, l1+l2<<2, b+64, b+96, cl, bB, ge+45787, cm)
	a = m.M
	if gf < cm {
		goto N
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cn != 0 {
		aX = cn
		goto aR
	}
	gg = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < co {
		goto aS
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = co + 1
aS:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	aX = cp
aR:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gi != 0 {
		goto aT
	}
	gj = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[400])))
	cq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cq {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cq + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cr != 0 {
		aY = cr
		goto aV
	}
	gk = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cs {
		goto aW
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = cs + 1
aW:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	aY = ct
aV:
	if 1 < l2 {
		A = aY
		S = aX
		goto f
	}
	cu = (2 - l2) & 3
	if cu == 0 {
		bH = l2
		goto aX
	}
	bF = b + 96 + l2<<2
	bG = l2
	cv = cu
aY:
	gm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gm == 0 {
		aT = bG
		goto g
	}
	cw = bG + 1
	cx = cv + -1
	if cx != 0 {
		bF = bF + 4
		bG = cw
		cv = cx
		goto aY
	}
	bH = cw
aX:
	if uint32(l2+1) < 3 {
		A = aY
		S = aX
		goto f
	}
	Q = b + 96 + bH<<2
	R = bH
aZ:
	gn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gn == 0 {
		aT = R
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if gp != 0 {
		goto a0
	}
	aT = R + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs + 45787
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs + 30796
	iu = m.G10
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, bs+124823, b+32)
	a = m.M
N:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bt == 0 {
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fZ {
		goto h
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f0
	if f0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
h:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bu == 0 {
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f1 {
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f2
	if f2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bv == 0 {
		goto o
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f3 {
		goto o
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f4
	if f4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bw == 0 {
		goto p
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f5 {
		goto p
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f6
	if f6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx == 0 {
		goto q
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f7 {
		goto q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f8
	if f8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
q:
	f9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= f9 {
		goto O
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ga
	if ga != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	gb = m.G1
	Fn13461(m, gb+45753, 610, gb+2597)
	a = m.M
	aU = b
	aV = bz
e:
	m.G0 = aU + 128
	return aV
aJ:
	ch = l2
	goto aK
a1:
	aT = R + 2
	goto g
a2:
	aT = R + 3
	goto g
b:
	fL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fL {
		goto P
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fM
	if fM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if bn == 0 {
		goto r
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fN {
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fO
	if fO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if bo == 0 {
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fP {
		goto s
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fQ
	if fQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if bp == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if bq == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if br == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	fX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= fX {
		aU = k
		aV = N
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fY
	if fY != 0 {
		aU = k
		aV = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aU = k
	aV = N
	goto e
i:
	if L == 0 {
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto w
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	fI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fI {
		goto x
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fJ
	if fJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	fK = m.G1
	Fn13461(m, fK+45753, bk, fK+2597)
	a = m.M
	k = bj
	N = 0
	O = bl
	P = bm
	goto b
Q:
	fE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fE {
		K = bf
		bj = b
		bk = bg
		bl = g
		bm = c
		L = bi
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fF
	if fF != 0 {
		K = bf
		bj = b
		bk = bg
		bl = g
		bm = c
		L = bi
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	K = bf
	bj = b
	bk = bg
	bl = g
	bm = c
	L = bi
	goto i
j:
	if aR == 0 {
		K = aP
		bj = b
		bk = aQ
		bl = g
		bm = c
		L = aS
		goto i
	}
	bf = aP
	bg = aQ
	bh = aR
	bi = aS
	goto Q
y:
	fC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fC {
		aP = aK
		aQ = aL
		aR = aM
		aS = aO
		goto j
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD
	if fD != 0 {
		aP = aK
		aQ = aL
		aR = aM
		aS = aO
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aP = aK
	aQ = aL
	aR = aM
	aS = aO
	goto j
R:
	fB = 0
	aK = fB
	aL = fy
	aM = fz
	aN = fA
	aO = fB
	goto y
S:
	fy = fw
	fz = 0
	fA = fx
	goto R
k:
	if aI == 0 {
		aP = aF
		aQ = aG
		aR = aH
		aS = aJ
		goto j
	}
	aK = aF
	aL = aG
	aM = aH
	aN = aI
	aO = aJ
	goto y
z:
	fu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fu {
		aF = aA
		aG = aB
		aH = aC
		aI = aD
		aJ = aE
		goto k
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fv
	if fv != 0 {
		aF = aA
		aG = aB
		aH = aC
		aI = aD
		aJ = aE
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aF = aA
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	goto k
T:
	be = 0
	az = fs
	aA = be
	aB = ft
	aC = be
	aD = be
	aE = be
	goto z
A:
	fw = 648
	fx = n
	goto S
B:
	fr = 0
	az = y
	aA = 0
	aB = eN
	aC = fr
	aD = n
	aE = fr
	goto z
a3:
	bd = Fn13675(m, ay)
	a = m.M
	if bd != 0 {
		goto a4
	}
	fo = m.G1
	Fn13461(m, fo+45753, 678, fo+2597)
	a = m.M
a4:
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		k = b
		N = bd
		O = g
		P = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		k = b
		N = bd
		O = g
		P = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = b
	N = bd
	O = g
	P = c
	goto b
a:
	fn = m.G1
	Fn13461(m, fn+45753, d, fn+2597)
	a = m.M
	k = b
	N = 0
	O = g
	P = e
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	cN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cN + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bM
	cO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cO {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cO + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cP + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		v = A
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ + 1
	gE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = gE
a8:
	gF = m.G5
	if v == gF {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y < 1073741824 {
		goto a9
	}
	gG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+87)))
	if gH&1 == 0 {
		goto V
	}
ba:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gO = m.G5
	if cV == gO {
		goto C
	}
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[400])))
	cW = Fn13640(m, cV, gQ)
	a = m.M
	if 0 <= cW {
		goto bb
	}
	d = 639
	e = c
	goto a
W:
	gD = *(*int32)(unsafe.Add(a, uint32(aZ)+152))
	cI = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, aZ, 0)
	a = m.M
	if cI != 0 {
		c = cI
		goto U
	}
	cJ = 610
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		d = cJ
		e = cK
		goto a
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	d = cJ
	e = cM
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 45787
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 30796
	gA = m.G10
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, a0+124823, b)
	a = m.M
	goto h
f:
	cE = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[401])))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[402])))
	if cF < 1 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if gy != 40 {
		goto W
	}
	cG = m.G1
	cH = cF + -1
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[402]))) = cH
	u = *(*int32)(unsafe.Add(a, uint32(cG+1015044+cH<<2)+1804))
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(u))) = aW
	gz = m.Env.PyObject_Init(m, u, aZ)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto U
M:
	if l2 < 2 {
		goto bc
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cz {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cz + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	gs = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < cB {
		goto bf
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = cB + 1
bf:
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gu
	gv = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[400])))
	cC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cC + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	gw = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < cD {
		goto bh
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = cD + 1
bh:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	A = bL
	S = bL
	goto f
aP:
	cl = l2
	goto aQ
a0:
	gq = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if gq == 0 {
		goto a1
	}
	gr = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if gr == 0 {
		goto a2
	}
	cy = R + 4
	if cy != 2 {
		Q = Q + 16
		R = cy
		goto aZ
	}
	A = aY
	S = aX
	goto f
C:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gW = m.G5
	if gV == gW {
		goto X
	}
	c1 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[403])))
	bO = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[404])))
	gY = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bO, gY)
	a = m.M
	if ab == 0 {
		goto bi
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c2 {
		o = ab
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2 + 1
	o = ab
Y:
	g2 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[405])))
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if c6 == 0 {
		goto bj
	}
	g4 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, o, c5)
	a = m.M
	p = g4
bk:
	if p != 0 {
		goto bl
	}
	fw = 643
	fx = o
	goto S
V:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	a1 = 638
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	Z = Fn13451(m, gN, b+68, -2147483647)
	a = m.M
	if Z == cR {
		d = a1
		e = c
		goto a
	}
	cS = 0
	Fn13495(m, Z, cS, cS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		d = a1
		e = c
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU
	if cU != 0 {
		d = a1
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	d = a1
	e = c
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
	gI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+84))
	if Y == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	if Y != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if gJ&16777216 != 0 {
		goto ba
	}
	goto V
bb:
	if cW == 0 {
		goto C
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cX
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	a2 = 640
	gT = m.G25
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aa = Fn13451(m, gU, b+68, -2147483647)
	a = m.M
	if aa == cX {
		d = a2
		e = c
		goto a
	}
	cY = 0
	Fn13495(m, aa, cY, cY)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		d = a2
		e = c
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		d = a2
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = a2
	e = c
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	e4 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[403])))
	cd = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[408])))
	ie = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, id, cd, ie)
	a = m.M
	if av == 0 {
		goto bm
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		s = av
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e5 + 1
	s = av
aa:
	ij = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[409])))
	ik = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if e9 == 0 {
		goto bn
	}
	il = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, s, e8)
	a = m.M
	t = il
bo:
	if t != 0 {
		goto bp
	}
	fs = s
	ft = 655
	goto T
D:
	hP = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[410])))
	hQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if ei == 0 {
		goto bq
	}
	hR = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, q, eh)
	a = m.M
	n = hR
br:
	if n != 0 {
		goto bs
	}
	fs = q
	ft = 647
	goto T
l:
	if ai == 0 {
		aF = aj
		aG = ak
		aH = al
		aI = am
		aJ = an
		goto k
	}
	az = ai
	aA = aj
	aB = ak
	aC = al
	aD = am
	aE = an
	goto z
ab:
	ef = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ef {
		ai = a5
		aj = a7
		ak = a8
		al = a9
		am = ba
		an = bb
		goto l
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eg
	if eg != 0 {
		ai = a5
		aj = a7
		ak = a8
		al = a9
		am = ba
		an = bb
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ai = a5
	aj = a7
	ak = a8
	al = a9
	am = ba
	an = bb
	goto l
X:
	g9 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[411])))
	ha = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ha)+64))
	if dn == 0 {
		goto bt
	}
	bS = 645
	hb = m.G1
	hc = m.Env.Py_EnterRecursiveCall(m, hb+19531)
	a = m.M
	if hc != 0 {
		d = bS
		e = c
		goto a
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, bR, g, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		dq = do
		goto ac
	}
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		d = bS
		e = c
		goto a
	}
	he = m.G1
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+56327)
	a = m.M
	d = bS
	e = c
	goto a
bi:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto ad
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, c3, g0)
	a = m.M
	if g1 != 0 {
		goto bu
	}
	d = 643
	e = c
	goto a
ad:
	c4 = Fn13464(m, bO)
	a = m.M
	if c4 != 0 {
		o = c4
		goto Y
	}
	d = 643
	e = c
	goto a
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bj:
	g5 = m.Env.PyObject_GetAttr(m, o, c5)
	a = m.M
	p = g5
	goto bk
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto ae
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G43
	if g6 == g7 {
		goto bv
	}
	ac = p
	dd = -2147483648
	T = 0
	de = b + 68
bw:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = Fn13451(m, ac, de, dd)
	a = m.M
	if T == df {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < di {
		goto af
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dj
	if dj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	if U != 0 {
		goto bx
	}
	d = 643
	e = c
	goto a
bv:
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c9 + 1
by:
	da = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < da {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = da + 1
bz:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	ac = bP
	dd = 1
	T = bQ
	de = b + 64
	goto bw
bx:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dk = Fn13636(m, g8, U)
	a = m.M
	if dk == 0 {
		ad = 0
		a5 = ad
		a6 = U
		a7 = ad
		a8 = 643
		a9 = ad
		ba = ad
		bb = ad
		goto ab
	}
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dk
	goto X
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dq
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hh = m.G31
	if ae == hh {
		goto ai
	}
	hi = m.G30
	if ae == hi {
		goto ai
	}
	hj = m.G5
	if ae != hj {
		goto bA
	}
ai:
	hk = m.G31
	ds = base.B2i32(ae == hk)
bB:
	if ds == 0 {
		goto bC
	}
	dt = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[403])))
	bT = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[412])))
	hm = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bT, hm)
	a = m.M
	if af == 0 {
		goto bD
	}
	du = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < du {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = du + 1
	q = af
	goto D
bt:
	dp = m.Env.PyObject_Call(m, bR, g, int32(0))
	a = m.M
	if dp != 0 {
		dq = dp
		goto ac
	}
	d = 645
	e = c
	goto a
bA:
	dr = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if 0 <= dr {
		ds = dr
		goto bB
	}
	d = 646
	e = c
	goto a
bC:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto bE
	}
	d = 651
	e = c
	goto a
bD:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto aj
	}
	hn = m.G11
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dv, ho)
	a = m.M
	if hp != 0 {
		goto bF
	}
	d = 647
	e = c
	goto a
aj:
	dw = Fn13464(m, bT)
	a = m.M
	if dw != 0 {
		q = dw
		goto D
	}
	d = 647
	e = c
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bE:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hq = m.G20
	if dx == hq {
		goto bG
	}
	hr = m.G21
	if dx != hr {
		goto bH
	}
bG:
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		dz = 0
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy + 1
	dz = 0
bI:
	dC = dz
	i = ag
	bU = 0
bJ:
	B = dC
	l = 0
bK:
	if bU != 0 {
		goto bL
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hu = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ht != hu {
		goto bM
	}
	if dD <= B {
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(hv+B<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dE < 1073741824 {
		dG = dE
		bX = bV
		goto ak
	}
	bY = bV
al:
	dN = B + 1
	h = bY
bN:
	if l == 0 {
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto F
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	hz = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[413])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hA = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dR == 0 {
		goto bO
	}
	hB = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, b0, dQ)
	a = m.M
	j = hB
bP:
	ah = 0
	if j != 0 {
		goto bQ
	}
	dS = h
	dT = ah
bR:
	b1 = 0
	F = b1
	G = b1
	H = b1
	x = dS
	I = dT
d:
	ec = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ee = 651
	if G == 0 {
		ai = F
		aj = H
		ak = ee
		al = f
		am = i
		an = I
		goto l
	}
	a5 = F
	a6 = G
	a7 = H
	a8 = ee
	a9 = f
	ba = i
	bb = I
	goto ab
bH:
	a3 = m.Env.PyObject_GetIter(m, ag)
	a = m.M
	if a3 == 0 {
		dA = 0
		bf = dA
		bg = 651
		bh = f
		bi = dA
		goto Q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hs)+112))
	if dB != 0 {
		dC = -1
		i = a3
		bU = dB
		goto bJ
	}
	fy = 651
	fz = f
	fA = a3
	goto R
G:
	F = 0
	G = b7
	H = j
	x = h
	I = D
	goto d
bS:
	b7 = 0
	goto G
bQ:
	w = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if w != 0 {
		goto bT
	}
	dU = 0
	F = dU
	G = dU
	H = j
	x = h
	I = ah
	goto d
bU:
	bZ = 0
	if l == bZ {
		goto bV
	}
	dS = l
	dT = bZ
	goto bR
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	if l == 0 {
		au = f
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dL {
		au = f
		goto c
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dM
	if dM != 0 {
		au = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	au = f
	goto c
bL:
	dH = m.T0[bU].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dH != 0 {
		dN = B
		h = dH
		goto bN
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto m
	}
	hw = m.G22
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = Fn13484(m, dI, hx)
	a = m.M
	if hy == 0 {
		goto bU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(bX))) = dG + 1
	bY = bX
	goto al
bM:
	if dD <= B {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i+16+B<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dF {
		bY = bW
		goto al
	}
	dG = dF
	bX = bW
	goto ak
bV:
	aK = 0
	aL = 651
	aM = f
	aN = i
	aO = bZ
	goto y
bO:
	hC = m.Env.PyObject_GetAttr(m, b0, dQ)
	a = m.M
	j = hC
	goto bP
bT:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dV {
		dW = b2
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dV + 1
	hD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dW = hD
bW:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = dW
	hE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hF = m.G21
	if hE != hF {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		C = h
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dX + 1
	C = h
ao:
	D = m.Env.PyNumber_Add(m, w, C)
	a = m.M
	if D == 0 {
		F = C
		G = w
		H = j
		x = h
		I = ah
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto ap
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	hG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hG)+64))
	if d3 == 0 {
		goto bY
	}
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+19531)
	a = m.M
	if hI != 0 {
		goto ar
	}
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, j, D, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d4 != 0 {
		E = d4
		goto as
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto ar
	}
	hK = m.G1
	hL = m.G12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+56327)
	a = m.M
	b7 = 0
	goto G
bX:
	dY = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if dY != 0 {
		C = dY
		goto ao
	}
	F = 0
	G = w
	H = j
	x = h
	I = ah
	goto d
ar:
	goto bS
as:
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d8 {
		goto au
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	hN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hN <= b4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b4 + 1
	hO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(hO+b4<<2))) = E
	a4 = 0
H:
	b6 = 0
	if a4 == b6 {
		B = dN
		l = h
		goto bK
	}
	F = E
	G = b6
	H = b6
	x = h
	I = ah
	goto d
bY:
	b3 = 0
	d5 = m.Env.PyObject_Call(m, j, D, b3)
	a = m.M
	if d5 == b3 {
		b7 = b3
		goto G
	}
	E = d5
	goto as
bZ:
	b5 = m.Env.PyList_Append(m, f, E)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		a4 = b5
		goto H
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		a4 = b5
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	a4 = b5
	goto H
bq:
	hS = m.Env.PyObject_GetAttr(m, q, eh)
	a = m.M
	n = hS
	goto br
bs:
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	el = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[403])))
	b8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[414])))
	hU = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hT, b8, hU)
	a = m.M
	if ao == 0 {
		goto b0
	}
	em = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < em {
		r = ao
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = em + 1
	r = ao
aw:
	hY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hZ = m.G43
	if hY == hZ {
		goto b1
	}
	et = b + 68
	eu = -2147483646
	ap = r
	V = 0
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h1
	y = Fn13451(m, ap, et, eu)
	a = m.M
	if V == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	ex = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	if y == 0 {
		goto A
	}
	ez = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[415])))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[416])))
	if eA < 1 {
		goto ay
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if h2 != 32 {
		goto ay
	}
	eB = m.G1
	eC = eA + -1
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[416]))) = eC
	J = *(*int32)(unsafe.Add(a, uint32(eB+1015044+eC<<2)+1840))
	by = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = by
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(J))) = by
	h3 = m.Env.PyObject_Init(m, J, bc)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	z = J
b3:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eI {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eI + 1
b5:
	h5 = m.G2
	aq = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[417])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[418])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[419])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[420])))
	ia = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[421])))
	ar = Fn13611(m, h6, h5+8262, h7, z, h8, h9, ia)
	a = m.M
	if ar == 0 {
		as = z
		goto J
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto aA
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	ib = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ic = m.G43
	if ib == ic {
		goto b6
	}
	W = 0
	eV = -2147483647
	eW = b + 68
	at = n
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	eX = Fn13451(m, at, eW, eV)
	a = m.M
	if W == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e0 {
		goto aB
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e1
	if e1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	if eX != 0 {
		au = eX
		goto c
	}
	d = 647
	e = c
	goto a
b0:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto b8
	}
	hV = m.G11
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, en, hW)
	a = m.M
	if hX == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	eo = Fn13464(m, b8)
	a = m.M
	if eo == 0 {
		goto A
	}
	r = eo
	goto aw
b1:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ep {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ep + 1
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eq + 1
ca:
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	et = b + 64
	eu = 3
	ap = b9
	V = ca
	goto b2
b6:
	cb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eR + 1
cb:
	eS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eS {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eS + 1
cc:
	eT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aE:
	W = cc
	eV = 2
	eW = b + 64
	at = cb
	goto b7
J:
	eN = 648
	eO = m.G1
	Fn13461(m, eO+33269, eN, eO+2597)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eP {
		goto B
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eQ
	if eQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto B
ay:
	h4 = *(*int32)(unsafe.Add(a, uint32(bc)+152))
	eD = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, bc, 0)
	a = m.M
	if eD != 0 {
		z = eD
		goto b3
	}
	eE = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < eF {
		as = eE
		goto J
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = eF + 1
	as = eG
	goto J
bm:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aF
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, e6, ih)
	a = m.M
	if ii != 0 {
		goto cd
	}
	d = 655
	e = c
	goto a
aF:
	e7 = Fn13464(m, cd)
	a = m.M
	if e7 != 0 {
		s = e7
		goto aa
	}
	d = 655
	e = c
	goto a
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bn:
	im = m.Env.PyObject_GetAttr(m, s, e8)
	a = m.M
	t = im
	goto bo
bp:
	fa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fa {
		goto aG
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fb
	if fb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	in = *(*int32)(unsafe.Add(a, uint32(t)+4))
	io = m.G43
	if in == io {
		goto ce
	}
	X = 0
	fg = -2147483647
	aw = t
	fh = b + 68
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	ip = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ip
	fi = Fn13451(m, aw, fh, fg)
	a = m.M
	if X == 0 {
		goto L
	}
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fj {
		goto L
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	fl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	if fi != 0 {
		goto cg
	}
	d = 655
	e = c
	goto a
ce:
	ce = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fc {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fc + 1
ch:
	fd = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fd {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fd + 1
ci:
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	X = cf
	fg = 2
	aw = ce
	fh = b + 64
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fi
	ax = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[422])))
	ir = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[421])))
	is = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[403])))
	it = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[423])))
	ay = Fn13456(m, ax+895752, iq, c, ir, is, it)
	a = m.M
	if ay != 0 {
		goto a3
	}
	d = 659
	e = c
	goto a
}
func Fn14413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, fy, b, bR, bS, l, fz, bg, bh, bT, bU, bV, fA, bW, fB, G int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, aH, b5, H, I, b6, aI, b7, fC int32
	var b8, b9, am, fD, aJ, fE, fF, fG, ca, cb, fH, cc, cd, ce, cf, cg int32
	var ch, h, ci, fI, aK, cj, bi, bj, bk, bl, ae, af, fJ, fK, fL, j int32
	var ck, bm, cl, fM, bn, fN, an, cm, cn, fO, fP, fQ, co, J, fR, cp int32
	var fS, cq, fT, fU, C, cr, cs, ct, fV, fW, aL, aM, cu, cv, cw, cx int32
	var ag, ao, cy, cz, cA, bo, cB, cC, cD, cE, cF, cG, cH, ap, fX, fY int32
	var fZ, f0, n, aN, e, c, f, d, P, ah, f1, cI, f2, cJ, f3, f4 int32
	var B, cK, Q, f5, f6, f7, f8, cL, cM, cN, cO, cP, cQ, f9, cR, ga int32
	var cS, gb, gc, p, K, gd, ge, cT, gf, cU, gg, gh, gi, gj, g, cV int32
	var cW, cX, gk, gl, cY, cZ, aO, c0, gm, c1, bp, c2, c3, aq, gn, gp int32
	var gq, gr, bq, c4, c5, gs, gt, gu, ar, c6, br, c7, bs, c8, c9, z int32
	var da, db, bt, gv, bu, ai, dc, dd, de, df, dg, gw, dh, di, gx, gy int32
	var gz, dj, gA, gB, dk, dl, o, dm, dn, do, D, dp, dq, dr, gC, gD int32
	var gE, gF, gG, gH, ds, dt, aP, gI, bv, R, gJ, du, bw, dv, bx, dw int32
	var gK, dx, as, at, gL, dy, gM, dz, gN, gO, L, au, aQ, aR, dA, dB int32
	var N, dC, aS, dD, dE, dF, aT, dG, dH, dI, dJ, gP, S, O, gQ, dK int32
	var gR, gS, gT, gU, gV, by, dL, bz, dM, gW, dN, bA, dO, gX, gY, bB int32
	var dP, dQ, gZ, g0, g1, g2, dR, g3, dS, g4, g5, dT, dU, aj, aU, aV int32
	var g6, g7, aW, dV, dW, dX, dY, dZ, d0, bC, E, d1, aX, d2, d3, d4 int32
	var d5, av, d6, d7, g8, d8, d9, ea, g9, ha, aY, eb, bD, ec, ed, aw int32
	var hb, hc, ee, ef, eg, ax, hd, bE, T, he, eh, bF, ei, bG, ej, hf int32
	var U, V, W, hg, hh, bH, ek, hi, hj, aZ, el, em, hk, en, hl, eo int32
	var hm, hn, ay, ep, a0, bI, eq, ho, er, es, hp, hq, a1, et, eu, ev int32
	var i, hr, hs, ew, bJ, ht, bK, hu, ex, hv, hw, ey, bL, hx, hy, hz int32
	var hA, ez, eA, bM, F, bN, eB, eC, hB, hC, hD, hE, eD, eE, eF, eG int32
	var hF, eH, hG, eI, hH, bO, bP, eJ, hI, hJ, X, Y, Z, eK, eL, eM int32
	var eN, eO, eP, aa, ab, ak, hK, a2, hL, hM, hN, hO, eQ, A, eR, a3 int32
	var a4, eS, eT, hP, hQ, hR, hS, hT, hU, al, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, hV, bQ, hW, hX, ac, ad, a5, a6, a7, q, r, s, t, k int32
	var u, v, w, x, y, a8, e2, e3, a9, e4, e5, e6, e7, ba, e8, e9 int32
	var fa, az, bb, aA, bc, aB, aC, aD, aE, aF, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, bd, fr, fs, ft, fu, be int32
	var hY, hZ, h0, fv, fw, fx, aG int32
	var h1 int64
	_, _, _, _, _, _, _, _ = fD, fG, gr, gu, gz, g1, g7, h0
	bf = 0
	fy = m.G0
	b = fy - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	bR = 1
	if bR < l2 {
		goto aw
	}
	bS = bR
ax:
	l = m.Env.PyTuple_FromArray(m, l1+4, bS+-1)
	a = m.M
	if l == 0 {
		aG = bf
		goto g
	}
	fz = m.G1
	h1 = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h1
	if l3 == 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg < 0 {
		goto b
	}
	if bg == 0 {
		goto P
	}
	if l2 == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
ay:
	bU = 1
	if l2 < bU {
		goto aA
	}
	bV = bU
aB:
	fA = m.G1
	bW = 0
	fB = Fn14322(m, l3, l1+l2<<2, b+128, 0, b+124, bV, bg, fA+99865, bW)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if fB < bW {
		goto aC
	}
	if 0 < l2 {
		H = G
		goto j
	}
	bX = (1 - l2) & 7
	if bX == 0 {
		b2 = l2
		goto aD
	}
	bY = l2
	bZ = bX
aE:
	if G == 0 {
		goto Q
	}
	b0 = bY + 1
	b1 = bZ + -1
	if b1 != 0 {
		bY = b0
		bZ = b1
		goto aE
	}
	b2 = b0
aD:
	if uint32(l2+6) < 7 {
		H = G
		goto j
	}
	b3 = b2 + -1
aF:
	if G == 0 {
		goto Q
	}
	b4 = b3 + 8
	if b4 != 0 {
		b3 = b4
		goto aF
	}
	H = G
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	b6 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[425])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[426])))
	if b7 < 1 {
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fC != 12 {
		goto R
	}
	b8 = m.G1
	b9 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[426]))) = b9
	am = *(*int32)(unsafe.Add(a, uint32(b8+1019348+b9<<2)+2572))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	fD = m.Env.PyObject_Init(m, am, aI)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	h = am
aG:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ci + 1
aH:
	fI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(fI) < 2 {
		goto aI
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cj {
		af = aK
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cj + 1
	af = aK
S:
	fJ = m.G5
	fK = m.G31
	fL = m.G30
	if af == fJ {
		goto aJ
	}
	j = fK
aK:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ck + 1
aL:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	cl = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[427])))
	bn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[428])))
	fN = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bn, fN)
	a = m.M
	if an == bm {
		goto aM
	}
	cm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cm {
		J = an
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cm + 1
	J = an
T:
	fR = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[429])))
	fS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cq == 0 {
		goto aN
	}
	fT = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, J, cp)
	a = m.M
	C = fT
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
	cr = 636
	if C == 0 {
		a5 = cr
		a6 = J
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	fV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fW = m.G43
	if fV == fW {
		goto aP
	}
	ag = 0
	ao = C
	cy = b + 132
	cz = -2147483648
aQ:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	bo = Fn14063(m, ao, cy, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bo
	if ag == cA {
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cB {
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC
	if cC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
V:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cG
	if bo == cG {
		a5 = cr
		a6 = cD
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bo
	cH = 0
	ap = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[430])))
	fY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[431])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[427])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[432])))
	n = Fn14062(m, ap+909392, cH, fX, h, fY, fZ, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	if n != 0 {
		goto aR
	}
	a5 = 637
	a6 = cH
k:
	a7 = 0
	q = a7
	r = af
	s = h
	t = a5
	k = a6
	u = a7
	v = a7
	w = a7
	x = j
	y = l
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a8 == 0 {
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e2 {
		goto m
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e3
	if e3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a9 == 0 {
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e4 {
		goto n
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e5
	if e5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e6 {
		goto o
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e7
	if e7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e8 {
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e9
	if e9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
p:
	fa = m.G1
	Fn14065(m, fa+99724, t, fa+2827)
	a = m.M
	az = q
	bb = 0
	aA = r
	bc = s
	aB = u
	aC = v
	aD = w
	aE = x
	aF = y
aS:
	if aF == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fb {
		goto q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fc
	if fc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if aE == 0 {
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ff {
		goto s
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fg
	if fg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
s:
	if aD == 0 {
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fh {
		goto t
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fi
	if fi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	if aC == 0 {
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fj {
		goto u
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fk
	if fk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	if az == 0 {
		goto v
	}
	fl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fl {
		goto v
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fm
	if fm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	if aB == 0 {
		goto w
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fn {
		goto w
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fo
	if fo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	fp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fp {
		goto W
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fq
	if fq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
W:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == 0 {
		goto x
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fr {
		goto x
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fs
	if fs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	ft = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ft {
		aG = bb
		goto g
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fu
	if fu != 0 {
		aG = bb
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aG = bb
g:
	m.G0 = b + 176
	return aG
aw:
	bS = l2
	goto ax
b:
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto X
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	fx = m.G1
	Fn14065(m, fx+99724, 630, fx+2827)
	a = m.M
	aG = bf
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 125401
	hY = m.G10
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, be+124823, b+96)
	a = m.M
	goto b
y:
	ae = 0
	q = ae
	r = ae
	s = bj
	t = bk
	k = bl
	u = ae
	v = ae
	w = ae
	x = ae
	y = l
	goto a
R:
	fH = *(*int32)(unsafe.Add(a, uint32(aI)+152))
	cc = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, aI, 0)
	a = m.M
	if cc != 0 {
		h = cc
		goto aG
	}
	cd = 630
	ce = 0
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		bj = cf
		bk = cd
		bl = ce
		goto y
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	bj = ch
	bk = cd
	bl = ce
	goto y
aC:
	if G == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cb
	if cb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 125401
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aJ+124823, b)
	a = m.M
	goto b
P:
	if l2 < 1 {
		goto aT
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b5 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b5 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	H = aH
	goto j
aA:
	bV = l2
	goto aB
aI:
	bi = Fn14414(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	if bi != 0 {
		af = bi
		goto S
	}
	bj = h
	bk = 631
	bl = 0
	goto y
aJ:
	j = fL
	goto aK
Y:
	a5 = 636
	a6 = 0
	goto k
aM:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto aV
	}
	fO = m.G11
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, cn, fP)
	a = m.M
	if fQ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	co = Fn14068(m, bn)
	a = m.M
	if co == 0 {
		goto Y
	}
	J = co
	goto T
aN:
	fU = m.Env.PyObject_GetAttr(m, J, cp)
	a = m.M
	C = fU
	goto aO
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cu + 1
aW:
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cv + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aM
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	ag = aL
	ao = aM
	cy = b + 128
	cz = 1
	goto aQ
aR:
	aN = 0
	e = aN
	c = af
	f = aN
	d = l
	P = aN
	ah = aN
f:
	f1 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[433])))
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cJ == 0 {
		goto aY
	}
	f3 = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, H, cI)
	a = m.M
	B = f3
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	cK = 655
	Q = 0
	if B == Q {
		ac = cK
		ad = Q
		goto c
	}
	f5 = m.G31
	if B == f5 {
		goto aa
	}
	f6 = m.G30
	if B == f6 {
		goto aa
	}
	f7 = m.G5
	if B != f7 {
		goto a0
	}
aa:
	f8 = m.G31
	cN = base.B2i32(B == f8)
a1:
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cQ
	if cN == cQ {
		goto a2
	}
	f9 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[433])))
	ga = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cS == 0 {
		goto a3
	}
	gb = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, H, cR)
	a = m.M
	p = gb
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	K = 656
	if p == 0 {
		ac = K
		ad = Q
		goto c
	}
	gd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ge = m.G20
	if gd != ge {
		goto a5
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cT <= gf>>1 {
		goto a6
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cU
	gg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+cU<<2)))
	g = gh
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	if g == 0 {
		ac = K
		ad = Q
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto ad
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gk = m.G21
	if cX == gk {
		goto a7
	}
	gl = m.G20
	if cX != gl {
		goto a8
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cY != 2 {
		aq = cY
		goto ae
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c0 {
		c1 = cZ
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c0 + 1
	gm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c1 = gm
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	bp = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = c2 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	bs = aO
af:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto ag
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	o = bs
z:
	if f == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = do
	D = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if e == do {
		goto B
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto B
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dr
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[434])))
	if gD == dr {
		goto ah
	}
	gE = m.G31
	if o == gE {
		goto ai
	}
	gF = m.G30
	if o == gF {
		goto ai
	}
	gG = m.G5
	if o != gG {
		goto bb
	}
ai:
	gH = m.G31
	ed = base.B2i32(o == gH)
bc:
	if ed != 0 {
		goto ah
	}
	aw = 0
	hb = m.G23
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	Fn14098(m, hc, aw, aw, aw)
	a = m.M
	ee = 657
	ef = aw
	eg = aw
bd:
	q = D
	r = c
	s = h
	t = ee
	k = ef
	u = eg
	v = o
	w = n
	x = j
	y = d
	goto a
be:
	q = e
	r = c
	s = h
	t = ac
	k = ad
	u = 0
	v = f
	w = n
	x = j
	y = d
	goto a
aY:
	f4 = m.Env.PyObject_GetAttr(m, H, cI)
	a = m.M
	B = f4
	goto aZ
c:
	goto be
a0:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if cL <= cM {
		cN = cM
		goto a1
	}
	q = e
	r = c
	s = h
	t = cK
	k = 0
	u = cL
	v = f
	w = n
	x = j
	y = d
	goto a
ah:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bE = hd
bf:
	T = *(*int32)(unsafe.Add(a, uint32(bE)))
	if T == 0 {
		goto bg
	}
	he = m.G5
	if T != he {
		goto bh
	}
bg:
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if eh != 0 {
		bE = eh
		goto bf
	}
	bF = 0
	U = bF
	V = bF
	W = bF
bi:
	hg = m.G5
	if c != hg {
		goto bj
	}
	hh = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[435])))
	ek = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ek {
		aZ = bH
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ek + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[435])))
	aZ = hj
bk:
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		i = aZ
		goto C
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		i = aZ
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = aZ
C:
	hr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hs = m.G21
	if hr != hs {
		goto bl
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ew {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ew + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	bK = i
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(hu)+64))
	if ex == 0 {
		goto bo
	}
	hv = m.G1
	hw = m.Env.Py_EnterRecursiveCall(m, hv+19531)
	a = m.M
	if hw != 0 {
		goto D
	}
	ey = 0
	bL = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, D, bK, ey)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bL == ey {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bL
	F = bL
bq:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eB {
		goto aj
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eC
	if eC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hB = m.G31
	if F == hB {
		goto ak
	}
	hC = m.G30
	if F == hC {
		goto ak
	}
	hD = m.G5
	if F != hD {
		goto br
	}
ak:
	hE = m.G31
	eE = base.B2i32(F != hE)
bs:
	eF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eF {
		goto al
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eG
	if eG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if eE != 0 {
		X = c
		Y = P
		Z = ah
		goto E
	}
	hF = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < eH {
		goto bt
	}
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG))) = eH + 1
bt:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	hH = m.G5
	bO = 1
	bP = 0
	if eI <= 1073741823 {
		goto bu
	}
	X = hH
	Y = bP
	Z = bO
E:
	if W == 0 {
		goto F
	}
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		goto F
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	if U == 0 {
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eM {
		goto G
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eN
	if eN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	if V == 0 {
		e = D
		c = X
		f = o
		d = i
		P = Y
		ah = Z
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		e = D
		c = X
		f = o
		d = i
		P = Y
		ah = Z
		goto f
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		e = D
		c = X
		f = o
		d = i
		P = Y
		ah = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	e = D
	c = X
	f = o
	d = i
	P = Y
	ah = Z
	goto f
a2:
	if P == 0 {
		goto bv
	}
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	bv = gI
bw:
	R = *(*int32)(unsafe.Add(a, uint32(bv)))
	if R == 0 {
		goto bx
	}
	gJ = m.G5
	if R != gJ {
		goto by
	}
bx:
	du = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if du != 0 {
		bv = du
		goto bw
	}
	bw = 0
	dx = bw
	as = bw
	at = bw
bz:
	gL = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[436])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dz == 0 {
		goto bA
	}
	gN = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	L = gN
bB:
	if L != 0 {
		goto bC
	}
	N = 677
h:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dC
	aS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aS == dC {
		goto H
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	aT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aT == dF {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
I:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	gP = m.G70
	if dJ == dI {
		E = N
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	O = *(*int32)(unsafe.Add(a, uint32(gP)))
	if S == O {
		goto J
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gQ)+84))
	if dK&67108864 == 0 {
		goto bD
	}
	gR = Fn14368(m, S, O)
	a = m.M
	bB = gR
am:
	if bB == 0 {
		E = N
		goto d
	}
J:
	dP = m.G1
	Fn14065(m, dP+99724, N, dP+2827)
	a = m.M
	Fn14334(m, aP, b+172, b+168, b+164)
	a = m.M
	if L != 0 {
		goto bE
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ + 4197
	gZ = m.G27
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, dQ+11197, b+32)
	a = m.M
	E = 680
d:
	d1 = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = dx
	if aX == 0 {
		goto K
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d2 {
		goto K
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d3
	if d3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
K:
	if as == 0 {
		goto L
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	av = 0
	if at == av {
		q = e
		r = c
		s = h
		t = E
		k = av
		u = L
		v = f
		w = n
		x = j
		y = d
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d6 {
		q = e
		r = c
		s = h
		t = E
		k = av
		u = L
		v = f
		w = n
		x = j
		y = d
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d7
	if d7 != 0 {
		q = e
		r = c
		s = h
		t = E
		k = av
		u = L
		v = f
		w = n
		x = j
		y = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	q = e
	r = c
	s = h
	t = E
	k = av
	u = L
	v = f
	w = n
	x = j
	y = d
	goto a
a3:
	gc = m.Env.PyObject_GetAttr(m, H, cR)
	a = m.M
	p = gc
	goto a4
a5:
	gj = Fn14393(m, p)
	a = m.M
	g = gj
	goto ac
a6:
	gi = Fn14392(m, p)
	a = m.M
	g = gi
	goto ac
a8:
	z = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if z == 0 {
		ac = K
		ad = Q
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
	gv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(gv)+112))
	ai = m.T0[bu].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ai
	if ai == bt {
		dd = bt
		goto bF
	}
	dc = m.T0[bu].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	if dc != 0 {
		goto bG
	}
	dd = 1
bF:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < de {
		goto ao
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dg = 0
	gw = Fn14401(m)
	a = m.M
	if gw != 0 {
		ac = K
		ad = dg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dd
	dh = m.G1
	if ai != 0 {
		goto bH
	}
	di = 30796
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh + di
	gx = m.G25
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dh+60307, b+80)
	a = m.M
	q = e
	r = c
	s = h
	t = K
	k = dg
	u = 0
	v = f
	w = n
	x = j
	y = d
	goto a
bJ:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ar
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c6 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = c6 + 1
bK:
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	c7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c7 {
		bs = ar
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c7 + 1
	bs = ar
	goto af
ae:
	if aq < 3 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gn = m.G1
	gp = m.G25
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+124907, b+48)
	a = m.M
	q = e
	r = c
	s = h
	t = K
	k = Q
	u = 0
	v = f
	w = n
	x = j
	y = d
	goto a
a7:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c3 == 2 {
		goto bJ
	}
	aq = c3
	goto ae
bL:
	bq = 0
	if aq < bq {
		ac = K
		ad = bq
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	c4 = m.G1
	if aq != 0 {
		goto bM
	}
	c5 = 30796
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4 + c5
	gs = m.G25
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, c4+60307, b+64)
	a = m.M
	ac = K
	ad = bq
	goto c
bM:
	c5 = 125401
	goto bN
bG:
	dj = 0
	gA = m.T0[bu].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	gB = Fn14400(m, gA)
	a = m.M
	if dj <= gB {
		goto bO
	}
	q = e
	r = c
	s = h
	t = K
	k = z
	u = dj
	v = f
	w = n
	x = j
	y = d
	goto a
bH:
	di = 125401
	goto bI
bO:
	dk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dk {
		o = ai
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dl
	if dl != 0 {
		o = ai
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = ai
	goto z
bb:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ds <= dt {
		ed = dt
		goto bc
	}
	ee = 657
	ef = 0
	eg = ds
	goto bd
bv:
	g8 = m.G5
	if af != g8 {
		goto bP
	}
	d8 = m.G30
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < d9 {
		bD = d8
		goto ap
	}
	ea = m.G30
	*(*int32)(unsafe.Add(a, uint32(ea))) = d9 + 1
	bD = ea
ap:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ec
	az = e
	bb = bD
	aA = c
	bc = h
	aB = ec
	aC = f
	aD = n
	aE = j
	aF = d
	goto aS
by:
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dv + 1
bQ:
	bx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dw {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dw + 1
bR:
	gK = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	dx = R
	as = bx
	at = gK
	goto bz
bA:
	gO = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	L = gO
	goto bB
bC:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	Fn14098(m, c, au, au, au)
	a = m.M
	aQ = 678
	aR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aR == au {
		N = aQ
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dA {
		N = aQ
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dB
	if dB != 0 {
		N = aQ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	N = aQ
	goto h
bD:
	gS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+84))
	if -1 < gT {
		goto i
	}
	if -1 < dK {
		goto i
	}
	gU = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if gU&1073741824 == 0 {
		goto i
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if gV&64 == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if by == 0 {
		goto bS
	}
	dL = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if dL < 1 {
		E = N
		goto d
	}
	bz = by + 16
	dM = dL
bT:
	gW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gW == O {
		goto J
	}
	dN = dM + -1
	if dN == 0 {
		E = N
		goto d
	}
	bz = bz + 4
	dM = dN
	goto bT
i:
	gY = m.Env.PyErr_GivenExceptionMatches(m, S, O)
	a = m.M
	bB = gY
	goto am
bS:
	bA = S
bU:
	if bA == 0 {
		goto bV
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dO != O {
		bA = dO
		goto bU
	}
	goto J
bV:
	gX = m.G14
	bB = base.B2i32(O == gX)
	goto am
bE:
	g2 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[436])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(g3)+76))
	if dS == 0 {
		goto bW
	}
	g4 = m.T0[dS].(func(*base.Module, int32, int32, int32) int32)(m, c, dR, L)
	a = m.M
	dT = g4
bX:
	if 0 <= dT {
		goto bY
	}
	E = 680
	goto d
bW:
	g5 = m.Env.PyObject_SetAttr(m, c, dR, L)
	a = m.M
	dT = g5
	goto bX
bY:
	dU = m.Env.PyThreadState_Get(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aV == 0 {
		goto aq
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if g6 == aj {
		goto aq
	}
	g7 = m.Env.PyException_SetTraceback(m, aV, aj)
	a = m.M
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(dU)+88))
	*(*int32)(unsafe.Add(a, uint32(dU)+88)) = aV
	if aW == 0 {
		goto M
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dV {
		goto M
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dW
	if dW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	if aU == 0 {
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dX {
		goto N
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dY
	if dY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
N:
	if aj == 0 {
		goto O
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto O
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	E = 681
	goto d
bP:
	g9 = m.G30
	ha = m.G31
	if ah != 0 {
		goto bZ
	}
	aY = g9
b0:
	eb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eb {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eb + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bD = aY
	goto ap
bZ:
	aY = ha
	goto b0
bh:
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ei + 1
b2:
	bG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ej {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ej + 1
b3:
	hf = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	V = hf
	W = bG
	goto bi
e:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn14020(m, hK)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	hL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn14020(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a2
	Fn14020(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	hM = m.G70
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = Fn14367(m, ax, hN)
	a = m.M
	if hO == a2 {
		eU = ab
		goto b4
	}
	eQ = m.G1
	Fn14065(m, eQ+99724, ab, eQ+2827)
	a = m.M
	Fn14334(m, ax, b+164, b+168, b+172)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eR + 1
b5:
	a3 = Fn14415(m, n, A, c)
	a = m.M
	if a3 != 0 {
		goto b6
	}
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	Fn14371(m, a4, b+148, b+144, b+140)
	a = m.M
	Fn14334(m, a4, b+160, b+156, b+152)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eS {
		goto ar
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eT
	if eT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn14346(m, a4, hP, hQ, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn14093(m, a4, hS, hT, hU)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	eU = 669
b4:
	Fn14346(m, ax, W, U, V)
	a = m.M
	q = D
	r = c
	s = h
	t = eU
	k = Q
	u = 0
	v = o
	w = n
	x = j
	y = aa
	goto a
bj:
	hk = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[437])))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if eo == 0 {
		goto b7
	}
	hm = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, c, en)
	a = m.M
	ay = hm
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ay
	ep = 662
	if ay != 0 {
		goto b9
	}
	aa = d
	ab = ep
	ak = 0
	goto e
b7:
	hn = m.Env.PyObject_GetAttr(m, c, en)
	a = m.M
	ay = hn
	goto b8
b9:
	a0 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a0
	if a0 == 0 {
		aa = d
		ab = ep
		ak = ay
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eq {
		er = bI
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eq + 1
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = ho
ca:
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < es {
		a1 = a0
		et = ay
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = es + 1
	hp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = hq
	et = hp
cb:
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = et
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto as
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	i = a1
	goto C
bl:
	bJ = m.Env.PySequence_Tuple(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bJ
	if bJ != 0 {
		bK = bJ
		goto bn
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aa = i
	ab = 663
	ak = ht
	goto e
bo:
	eA = 0
	bM = m.Env.PyObject_Call(m, D, bK, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bM
	if bM != 0 {
		F = bM
		goto bq
	}
	aa = i
	ab = 663
	ak = eA
	goto e
D:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
	aa = i
	ab = 663
	ak = ez
	goto e
bp:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx != 0 {
		goto D
	}
	hy = m.G1
	hz = m.G12
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+56327)
	a = m.M
	goto D
br:
	eD = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if !(0 <= eD) {
		aa = i
		ab = 663
		ak = F
		goto e
	}
	eE = base.B2i32(eD == 0)
	goto bs
bu:
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ
	hI = m.G5
	if eJ != 0 {
		X = hI
		Y = bP
		Z = bO
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	hJ = m.G5
	X = hJ
	Y = bP
	Z = bO
	goto E
b6:
	eV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eV {
		goto at
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW
	if eW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
at:
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eX + 1
cc:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto au
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e0 {
		goto av
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e1
	if e1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn14020(m, hV)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bQ
	hW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn14020(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	hX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn14020(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	Fn14346(m, ax, W, U, V)
	a = m.M
	e = D
	c = A
	f = o
	d = aa
	P = 1
	goto f
}
