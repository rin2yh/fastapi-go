//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p48"
	"unsafe"
)

func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5 + 19996
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5 + 30434
	gL = m.G10
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, a5+123345, b+48)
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
	Fn388(m, gG+19977, 717, gG+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC + 19996
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC + 30434
	iW = m.G10
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bC+123345, b+80)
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
	a6 = Fn595(m, d, gX)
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
	Fn388(m, gm+19977, v, gm+2422)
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
	gP = Fn524(m, l3, cK, b+112, bK, b+104, l2, a4, gO+19996, bK)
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
	gK = Fn524(m, l3, cK, b+112, bH, b+104, l2, a4, gJ+19996, bH)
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
	g4 = Fn596(m, d)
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
	aw = Fn399(m, ht, b+116, -2147483647)
	a = m.M
	if aw == bV {
		I = bV
		J = dk
		goto b
	}
	N = 0
	Fn401(m, aw, N, N)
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
	c1 = Fn410(m, bS)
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
	w = Fn399(m, av, da, db)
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
	du = Fn410(m, bW)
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
	x = Fn399(m, ay, dD, dE)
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
	dV = Fn399(m, aA, dT, dU)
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
	d5 = Fn410(m, b2)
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
	h = Fn399(m, aC, ee, ef)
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
	en = Fn423(m, el)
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
	h9 = Fn596(m, d)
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
	iC = Fn553(m)
	a = m.M
	if iC != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e8
	fb = m.G1
	if O != 0 {
		goto cd
	}
	fc = 30434
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb + fc
	iD = m.G25
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fb+59554, b+32)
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
	il = m.Env.PyErr_Format(m, ik, ii+123429, b)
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
	eF = 30434
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE + eF
	im = m.G25
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, eE+59554, b+16)
	a = m.M
	Z = 0
	aa = cc
	ab = f
	ac = eD
	goto c
ck:
	eF = 123923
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
	ir = Fn556(m, iq)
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
	H = Fn393(m, X, iv, 1, 0)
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
	l = Fn572(m, g, Y, e1)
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
	fc = 123923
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
	fI = Fn410(m, cu)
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
	K = Fn399(m, aK, fN, fO)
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
	ga = Fn399(m, aN, f8, f9)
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
	cy = Fn410(m, cx)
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
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	js = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo + 75160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo + 30434
	g5 = m.G10
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, bo+123345, b+16)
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
	Fn1370(m, gW+75146, 889, gW+2819)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl + 75160
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl + 30434
	jp = m.G10
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, cl+123345, b+112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de + 75160
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hg
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, de+114032, b+48)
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
	g9 = Fn1495(m, l3, c2, b+176, cy, b+144, l2, bn, g8+75160, cy)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cx + 75160
	g1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, cx+114032, b)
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
	g0 = Fn1495(m, l3, c2, b+176, cw, b+144, l2, bn, gZ+75160, cw)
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
	df = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[20])))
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
	Fn1370(m, gB+75146, gA, gB+2819)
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
	cC = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[21])))
	dm = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dm {
		E = cC
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dm + 1
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[21])))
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
	Fn1370(m, gm+75146, gl, gm+2819)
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
	Fn1370(m, gk+75146, bi, gk+2819)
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
	dn = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[22])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[23])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[20])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[24])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[25])))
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
	jl = Fn1520(m)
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
	fY = 30434
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fX + fY
	jm = m.G25
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, fX+59554, b+96)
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
	Fn1370(m, dW+75146, 916, dW+2819)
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
	hZ = Fn1392(m, dT, hY)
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
	h6 = m.Env.PyErr_Format(m, h5, h3+123429, b+64)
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
	d7 = 30434
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6 + d7
	h7 = m.G25
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, d6+59554, b+80)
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
	d7 = 123923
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
	ic = Fn1526(m, ib)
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
	ey = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[26])))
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
	ir = Fn1506(m, aA, iq)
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
	Fn1507(m, aA, aj, ai, ak)
	a = m.M
ay:
	eO = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[27])))
	cT = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[28])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[29])))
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
	Fn1507(m, aA, aj, ai, ak)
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
	eR = Fn1373(m, cT)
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
	an = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[30])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[31])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[27])))
	cW = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[32])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[33])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[34])))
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
	fn = Fn1373(m, cW)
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
	fz = Fn1362(m, a2, fy, fx)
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
	fY = 123923
	goto bA
}
func Fn6492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, fn, b, c, fo, fp, fq, bL, bM, fr, fs, ft, aS, J, fu, bN int32
	var aT, bO, aU, bP, fv, bQ, bR, bS, fw, aV, fx, ad, bT, bU, fy, fz int32
	var fA, aW, fB, fC, fD, bV, fE, bW, fF, aX, fG, fH, aY, aZ, a0, bX int32
	var bY, bZ, D, fI, fJ, O, P, b0, b1, a1, b2, b3, E, K, aq, ar int32
	var b4, L, b5, b6, b7, b8, b9, ca, fK, cb, a2, fL, cc, fM, fN, cd int32
	var ce, cf, cg, fO, ch, a3, fP, ci, fQ, fR, g, cj, ck, cl, fS, fT int32
	var Q, cm, a4, cn, co, cp, cq, cr, cs, ct, fU, fV, fW, as, cu, cv int32
	var fX, a5, cw, fY, cx, a6, fZ, cy, f0, f1, h, cz, cA, f2, f3, f4 int32
	var ae, cB, a7, cC, cD, cE, cF, cG, cH, cI, at, cJ, cK, cL, au, cM int32
	var cN, cO, av, cP, cQ, cR, f5, cS, a8, f6, cT, cU, cV, o, cW, cX int32
	var f7, f8, R, cY, a9, cZ, c0, c1, c2, c3, c4, c5, ba, c6, c7, aw int32
	var c8, c9, f9, da, bb, ga, db, gb, gc, u, gd, ge, dc, gf, dd, gg int32
	var gh, v, gi, de, df, gj, dg, bc, gk, dh, gl, gm, i, gn, af, gp int32
	var gq, bd, di, dj, be, gr, gs, bf, S, dk, dl, gt, dm, gu, gv, dn int32
	var bg, gw, gx, gy, gz, gA, bh, gB, p, do, w, ag, gC, dp, dq, bi int32
	var dr, ah, ds, bj, dt, q, r, s, gD, du, bk, gE, dv, gF, gG, x int32
	var gH, dw, gI, dx, gJ, gK, y, dy, dz, gL, dA, bl, gM, dB, gN, gO int32
	var j, gP, gQ, bm, dC, dD, bn, gR, T, bo, dE, dF, gS, dG, gT, gU int32
	var dH, bp, gV, gW, gX, gY, dI, bq, ai, dJ, dK, dL, dM, dN, dO, dP int32
	var gZ, g0, g1, g2, g3, g4, ax, dQ, dR, U, br, V, bs, bt, W, bu int32
	var dS, ay, dT, dU, dV, dW, dX, dY, dZ, X, az, aA, g5, g6, aB, d0 int32
	var d1, d2, d3, d4, d5, bv, z, F, G, H, g7, bw, g8, g9, ha, aj int32
	var d6, d7, d8, d9, ea, eb, ec, hb, aC, ed, ee, hc, Y, ef, hd, eg int32
	var A, aD, eh, ei, B, ej, aE, ek, el, bx, em, he, N, I, hf, en int32
	var hg, hh, hi, hj, hk, by, eo, bz, ep, hl, eq, bA, er, hm, hn, bB int32
	var es, Z, et, ho, eu, bC, hp, ev, hq, hr, l, ew, ex, hs, ht, hu int32
	var aF, ey, bD, ez, eA, eB, eC, eD, eE, aG, hv, aa, hw, aH, eF, eG int32
	var eH, eI, eJ, eK, bE, bF, ab, eL, C, bG, hx, eM, eN, bH, eO, ak int32
	var eP, bI, eQ, al, eR, am, bJ, eS, eT, eU, eV, aI, eW, eX, eY, eZ int32
	var e0, e1, ac, aJ, aK, hy, hz, aL, e2, e3, e4, e5, e6, e7, bK, n int32
	var t, e8, aM, hA, aN, aO, e9, fa, fb, fc, hB, hC, fd, fe, hD, hE int32
	var d, e, f, aP, ff, fg, an, ao, ap, aQ, fh, fi, aR, fj, fk, hF int32
	var hG, hH, fl int32
	var fm int64
	_, _, _ = g6, hw, hz
	k = 0
	fn = m.G0
	b = fn - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fo {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	default:
		fl = k
	}
aH:
	m.G0 = b + 48
	return fl
e:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fl = hH
	goto aH
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6332(m, l0)
	a = m.M
	goto e
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aQ == 0 {
		goto k
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fh {
		goto k
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fi
	if fi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aR == 0 {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto l
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	hF = *(*int32)(unsafe.Add(a, uint32(an)+88))
	if hF == 0 {
		goto j
	}
	hG = m.G1
	Fn6495(m)
	a = m.M
	Fn6319(m, hG+52893, ao, ap)
	a = m.M
	goto j
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP == 0 {
		an = d
		ao = e
		ap = f
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		an = d
		ao = e
		ap = f
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		an = d
		ao = e
		ap = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	an = d
	ao = e
	ap = f
	goto f
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(e8)))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(e8))) = hA
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aM == 0 {
		goto m
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e9 {
		goto m
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fa
	if fa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	if aO == 0 {
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fb {
		goto n
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fc
	if fc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	hB = m.G1
	if aN != 0 {
		goto aI
	}
	d = n
	e = t
	f = hB + 2770
	goto a
g:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ej
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE == ej {
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ek {
		goto o
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = el
	if el != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	em = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	he = m.G70
	if em == bx {
		n = l1
		t = B
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(em)+4))
	I = *(*int32)(unsafe.Add(a, uint32(he)))
	if N == I {
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hf)+84))
	if en&67108864 == 0 {
		goto aJ
	}
	hg = Fn6484(m, N, I)
	a = m.M
	bB = hg
Z:
	if bB == 0 {
		n = l1
		t = B
		goto c
	}
p:
	es = m.G1
	Fn6319(m, es+52846, B, es+2770)
	a = m.M
	Fn6478(m, l1, b+28, b+20, b+24)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < et {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = et + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ho = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[35])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if ev == 0 {
		goto aL
	}
	hq = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, bC, eu)
	a = m.M
	l = hq
aM:
	ew = 143
	if l == 0 {
		bF = ew
		goto aa
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ex + 1
aN:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hs
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aF = m.Env.PyObject_VectorcallMethod(m, hu, b, int32(-2147483646), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ey {
		goto q
	}
	bD = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		eA = bD
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez
aO:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eB
	if eB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if aF == 0 {
		bF = ew
		goto aa
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ab:
	eE = m.Env.PyThreadState_Get(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hv = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hv == aa {
		goto aP
	}
	hw = m.Env.PyException_SetTraceback(m, Z, aa)
	a = m.M
aP:
	aH = *(*int32)(unsafe.Add(a, uint32(eE)+88))
	*(*int32)(unsafe.Add(a, uint32(eE)+88)) = Z
	if aH == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eF {
		goto r
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eG
	if eG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eH {
		goto s
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eI
	if eI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eJ {
		goto t
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eK
	if eK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = 144
aa:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	C = *(*int32)(unsafe.Add(a, uint32(eL)))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(eL))) = bG
	if C == bG {
		goto aQ
	}
	hx = m.G5
	if C != hx {
		goto aR
	}
aQ:
	if C == 0 {
		goto u
	}
	eM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eM {
		goto u
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	if eN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	eQ = 0
	al = eQ
	eR = bG
	am = eQ
aS:
	Fn6478(m, ab, b+16, b+12, b+8)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ac:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eR
	if aI == eU {
		goto v
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eW {
		goto v
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eX
	if eX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	eY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eY {
		goto w
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eZ
	if eZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if al == 0 {
		goto x
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e0 {
		goto x
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e1
	if e1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aK == 0 {
		goto ad
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if hy == ac {
		goto ad
	}
	hz = m.Env.PyException_SetTraceback(m, aK, ac)
	a = m.M
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = aK
	if aL == 0 {
		goto y
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e2 {
		goto y
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e3
	if e3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto z
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	if ac == 0 {
		goto A
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e6 {
		goto A
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e7
	if e7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	n = ab
	t = bF
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		B = A
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		B = A
		goto g
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		B = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	B = A
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	ef = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ef {
		eg = Y
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ef + 1
	hd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eg = hd
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eg
	goto j
ae:
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto af
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		goto ag
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ea = Fn6494(m, l0, aj, b+44)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	hb = m.G1
	if ea == 1 {
		goto aU
	}
	if ea == 0 {
		goto aV
	}
	d = l1
	e = af
	f = hb + 2770
	goto a
b:
	Fn6477(m, z, G, H, F)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6288(m, g7)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6288(m, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6288(m, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	ha = m.G1
	d = z
	e = 158
	f = ha + 2770
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	dS = *(*int32)(unsafe.Add(a, uint32(U)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bu
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	if ay == dT {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	if W == 0 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	if V == 0 {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dY {
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	if dZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA == 0 {
		goto ai
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if g5 == X {
		goto ai
	}
	g6 = m.Env.PyException_SetTraceback(m, aA, X)
	a = m.M
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = aA
	if aB == 0 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	if az == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	if X == 0 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	d = U
	e = bs
	f = bt
	goto a
h:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(p)+92))
	w = *(*int32)(unsafe.Add(a, uint32(do)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(do))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	if w == ag {
		goto aW
	}
	gC = m.G5
	if w != gC {
		goto aX
	}
aW:
	if w == 0 {
		goto J
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	dt = 0
	q = dt
	r = dt
	s = ag
aY:
	Fn6478(m, p, b+32, b+36, b+40)
	a = m.M
	gD = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[37])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gE = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dv == 0 {
		goto aZ
	}
	gF = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, bk, du)
	a = m.M
	x = gF
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if x == 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	gH = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[38])))
	gI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dx == 0 {
		goto a1
	}
	gJ = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, x, dw)
	a = m.M
	y = gJ
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if y == 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dy {
		goto aj
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dz
	if dz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	gL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[39])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dB == 0 {
		goto a3
	}
	gN = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bl, dA)
	a = m.M
	j = gN
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gQ = m.G21
	if gP != gQ {
		goto a5
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		dD = bm
		goto a6
	}
	dC = bm + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	dD = dC
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	T = j
	bo = dD
a7:
	if 1073741823 < bo {
		goto ak
	}
	dE = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dF
	gS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gS)+64))
	if dG == dF {
		goto a8
	}
	gT = m.G1
	gU = m.Env.Py_EnterRecursiveCall(m, gT+19374)
	a = m.M
	if gU != 0 {
		goto K
	}
	dH = 0
	bp = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, y, T, dH)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bp == dH {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	ai = bp
ba:
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto al
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dL {
		goto am
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dN = Fn6494(m, l0, ai, b+44)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if dN == 1 {
		goto bb
	}
	if dN != 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g0 = m.G1
	U = p
	br = gZ
	V = q
	bs = 153
	bt = g0 + 2770
	W = r
	bu = s
	goto C
ao:
	f9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[37])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if db == 0 {
		goto bc
	}
	gb = m.T0[db].(func(*base.Module, int32, int32) int32)(m, bb, da)
	a = m.M
	u = gb
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	gd = m.G1
	if u != 0 {
		goto be
	}
	d = l1
	e = 158
	f = gd + 2770
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	fY = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[35])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cy == cw {
		goto bf
	}
	f0 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, a6, cx)
	a = m.M
	h = f0
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	cz = 146
	if h == 0 {
		n = l1
		t = cz
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cA + 1
bh:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ae = m.Env.PyObject_VectorcallMethod(m, f4, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if cB < 1073741824 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
M:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF
	if ae == cF {
		n = l1
		t = cz
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		goto ap
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH
	if cH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ap:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if at == cI {
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cJ {
		goto N
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	if cK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au == cL {
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == cO {
		goto P
	}
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	f5 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[41])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cT == cR {
		goto bj
	}
	cU = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, a8, cS)
	a = m.M
	if cU == 0 {
		goto h
	}
	o = cU
bk:
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cW + 1
bl:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	R = m.Env.PyObject_VectorcallMethod(m, f8, b, int32(-2147483647), cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if cY < 1073741824 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
Q:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	if R == c2 {
		goto h
	}
	c3 = Fn6494(m, l0, R, b+44)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	if c3 == 1 {
		goto bn
	}
	if c3 != 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c6 {
		goto ar
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = c7
	if c7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ao
as:
	fI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fJ = m.G43
	if fI == fJ {
		goto bo
	}
	E = 0
	K = D
	aq = -2147483648
	ar = b + 4
R:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	L = Fn6312(m, K, ar, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if E == b4 {
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		goto at
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	ca = 140
	if L == b9 {
		A = ca
		goto d
	}
	fK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[41])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fL)+76))
	if cc == 0 {
		goto bp
	}
	fM = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, a2, cb, L)
	a = m.M
	cd = fM
bq:
	if cd < 0 {
		A = ca
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto au
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	fO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[37])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if ci == cg {
		goto br
	}
	fQ = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, a3, ch)
	a = m.M
	g = fQ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	cj = 141
	if g == 0 {
		A = cj
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
bt:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Q = m.Env.PyObject_VectorcallMethod(m, fT, b, int32(-2147483647), cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm < 1073741824 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
T:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	if Q == cq {
		A = cj
		goto d
	}
	cr = Fn6494(m, l0, Q, b+44)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto av
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
av:
	if cr == 1 {
		goto bv
	}
	if cr == 0 {
		goto bw
	}
	B = 141
	goto g
aw:
	A = 140
	goto d
aG:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	fG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = fm
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fG
	if l2 == aX {
		z = l1
		F = aY
		G = aZ
		H = a0
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bZ {
		U = l1
		br = l2
		V = aY
		bs = bY
		bt = bX
		W = aZ
		bu = a0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ + 1
	U = l1
	br = l2
	V = aY
	bs = bY
	bt = bX
	W = aZ
	bu = a0
	goto C
aF:
	fE = m.G1
	if l2 != 0 {
		goto bx
	}
	d = l1
	e = 158
	f = fE + 2770
	goto a
aE:
	if l2 == 0 {
		goto h
	}
	goto ao
aD:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fC
	if l2 != 0 {
		goto by
	}
	A = 141
	goto d
aC:
	fp = m.G5
	if l2 == fp {
		goto bz
	}
	fq = m.G1
	bL = 138
	if l2 != 0 {
		goto bA
	}
	d = l1
	e = bL
	f = fq + 2770
	goto a
bz:
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aS = ft
bB:
	J = *(*int32)(unsafe.Add(a, uint32(aS)))
	if J == 0 {
		goto bC
	}
	fu = m.G5
	if J != fu {
		goto bD
	}
bC:
	bN = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bN != 0 {
		aS = bN
		goto bB
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	bQ = aT
bE:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	bS = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[44])))
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[45])))
	fx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fw, aV, fx)
	a = m.M
	if ad == bR {
		goto bF
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	D = ad
	goto as
bA:
	bM = m.G1
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.Env.PyErr_SetString(m, fs, bM+78268)
	a = m.M
	d = l1
	e = bL
	f = bM + 2770
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bO + 1
bH:
	aU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
bI:
	fv = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	bQ = fv
	goto bE
bF:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto ax
	}
	fy = m.G11
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, bU, fz)
	a = m.M
	if fA != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto aw
ax:
	aW = Fn6322(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	if aW != 0 {
		D = aW
		goto as
	}
	goto aw
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
by:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bV {
		a5 = l2
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bV + 1
	a5 = l2
	goto L
bx:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		Y = l2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
	Y = l2
	goto B
bo:
	O = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b0 + 1
bK:
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b1 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	a1 = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		E = O
		K = P
		aq = a1
		ar = b
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		E = O
		K = P
		aq = a1
		ar = b
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = O
	K = P
	aq = a1
	ar = b
	goto R
bp:
	fN = m.Env.PyObject_SetAttr(m, a2, cb, L)
	a = m.M
	cd = fN
	goto bq
br:
	fR = m.Env.PyObject_GetAttr(m, a3, ch)
	a = m.M
	g = fR
	goto bs
bu:
	a4 = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	co = a4
bN:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto T
bM:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto T
	}
	co = cn
	goto bN
bw:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	a5 = fX
	goto L
bv:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fW
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
bf:
	f1 = m.Env.PyObject_GetAttr(m, a6, cx)
	a = m.M
	h = f1
	goto bg
bi:
	a7 = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cD = a7
bP:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto M
bO:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto M
	}
	cD = cC
	goto bP
bj:
	cV = m.Env.PyObject_GetAttr(m, a8, cS)
	a = m.M
	if cV == 0 {
		goto h
	}
	o = cV
	goto bk
bm:
	a9 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c0 = a9
bR:
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto Q
bQ:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Q
	}
	c0 = cZ
	goto bR
bn:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto V
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
bc:
	gc = m.Env.PyObject_GetAttr(m, bb, da)
	a = m.M
	u = gc
	goto bd
be:
	ge = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[38])))
	gf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dd == 0 {
		goto bS
	}
	gg = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, u, dc)
	a = m.M
	v = gg
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	gi = m.G1
	if v != 0 {
		goto bU
	}
	an = l1
	ao = 158
	ap = gi + 2770
	goto f
bS:
	gh = m.Env.PyObject_GetAttr(m, u, dc)
	a = m.M
	v = gh
	goto bT
bU:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		goto ay
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = df
	if df != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	gj = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[39])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if dh == 0 {
		goto bV
	}
	gl = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bc, dg)
	a = m.M
	i = gl
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	gn = m.G1
	af = 158
	if i != 0 {
		goto bX
	}
	d = l1
	e = af
	f = gn + 2770
	goto a
bV:
	gm = m.Env.PyObject_GetAttr(m, bc, dg)
	a = m.M
	i = gm
	goto bW
bX:
	gp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gq = m.G21
	if gp != gq {
		goto bY
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		dj = bd
		goto bZ
	}
	di = bd + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	dj = di
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	bf = dj
	S = i
b0:
	if 1073741823 < bf {
		goto az
	}
	dk = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dl
	gt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gt)+64))
	if dm == dl {
		goto b1
	}
	gu = m.G1
	gv = m.Env.Py_EnterRecursiveCall(m, gu+19374)
	a = m.M
	if gv != 0 {
		goto W
	}
	dn = 0
	bg = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, v, S, dn)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg == dn {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	aj = bg
	goto ae
bY:
	be = m.Env.PySequence_Tuple(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	gr = m.G1
	if be == 0 {
		d = l1
		e = af
		f = gr + 2770
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = gs
	S = be
	goto b0
b1:
	bh = m.Env.PyObject_Call(m, v, S, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	gB = m.G1
	if bh != 0 {
		aj = bh
		goto ae
	}
	d = l1
	e = af
	f = gB + 2770
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gA = m.G1
	d = l1
	e = af
	f = gA + 2770
	goto a
b2:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw != 0 {
		goto W
	}
	gx = m.G1
	gy = m.G12
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	m.Env.PyErr_SetString(m, gz, gx+55649)
	a = m.M
	goto W
aX:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dr {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dr + 1
b3:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ah != 0 {
		goto b4
	}
	bj = 0
aA:
	q = bj
	r = bi
	s = w
	goto aY
b4:
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		bj = ah
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds + 1
	bj = ah
	goto aA
aZ:
	gG = m.Env.PyObject_GetAttr(m, bk, du)
	a = m.M
	x = gG
	goto a0
a1:
	gK = m.Env.PyObject_GetAttr(m, x, dw)
	a = m.M
	y = gK
	goto a2
a3:
	gO = m.Env.PyObject_GetAttr(m, bl, dA)
	a = m.M
	j = gO
	goto a4
a5:
	bn = m.Env.PySequence_Tuple(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	if bn == 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(j)))
	T = bn
	bo = gR
	goto a7
a8:
	dI = 0
	bq = m.Env.PyObject_Call(m, y, T, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	if bq == dI {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	ai = bq
	goto ba
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = p
	F = q
	G = r
	H = s
	goto b
a9:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV != 0 {
		goto K
	}
	gW = m.G1
	gX = m.G12
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	m.Env.PyErr_SetString(m, gY, gW+55649)
	a = m.M
	goto K
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g3
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 657129996288
	g4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g4 + 2770
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto X
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
aV:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = hc
	goto B
aU:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ed {
		goto Y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ee
	if ee != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
aJ:
	hh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+84))
	if -1 < hi {
		goto i
	}
	if -1 < en {
		goto i
	}
	hj = *(*int32)(unsafe.Add(a, uint32(N)+84))
	if hj&1073741824 == 0 {
		goto i
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if hk&64 == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)+172))
	if by == 0 {
		goto b5
	}
	eo = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if eo < 1 {
		n = l1
		t = B
		goto c
	}
	bz = by + 16
	ep = eo
b6:
	hl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if hl == I {
		goto p
	}
	eq = ep + -1
	if eq == 0 {
		n = l1
		t = B
		goto c
	}
	bz = bz + 4
	ep = eq
	goto b6
i:
	hn = m.Env.PyErr_GivenExceptionMatches(m, N, I)
	a = m.M
	bB = hn
	goto Z
b5:
	bA = N
b7:
	if bA == 0 {
		goto b8
	}
	er = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if er != I {
		bA = er
		goto b7
	}
	goto p
b8:
	hm = m.G14
	bB = base.B2i32(I == hm)
	goto Z
aL:
	hr = m.Env.PyObject_GetAttr(m, bC, eu)
	a = m.M
	l = hr
	goto aM
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eO + 1
b9:
	ak = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ak != 0 {
		goto ca
	}
	bI = 0
aB:
	al = bI
	eR = C
	am = bH
	goto aS
ca:
	eP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eP {
		bI = ak
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eP + 1
	bI = ak
	goto aB
aI:
	hC = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if !(fd <= 1073741823) {
		d = n
		e = t
		f = hC + 2770
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	hD = m.G1
	if fe != 0 {
		d = n
		e = t
		f = hD + 2770
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	hE = m.G1
	d = n
	e = t
	f = hE + 2770
	goto a
}
func Fn8127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bh, fk, b, d, fl, fm, bi, fn, fo, fp, fq, fr, X, fs, ft, fu int32
	var fv, bj, bk, bl, fw, fx, ay, bm, aK, bn, bo, Y, fy, fz, fA, fB int32
	var bp, bq, Z, fC, fD, fE, fF, br, bs, bt, fG, az, fH, g, bu, bv int32
	var fI, fJ, fK, bw, bx, by, fL, fM, fN, bz, i, fO, bA, fP, bB, fQ int32
	var fR, j, bC, bD, fS, bE, fT, bF, fU, fV, aa, bG, bH, k, fW, bI int32
	var fX, bJ, fY, fZ, l, bK, bL, bM, f0, bN, f1, bO, f2, f3, ab, bP int32
	var bQ, bR, bS, bT, ac, bU, f4, aL, f5, ad, bV, bW, f6, f7, f8, bX int32
	var n, f9, bY, ga, bZ, gb, gc, o, b0, b1, gd, ge, aM, aN, b2, b3 int32
	var b4, b5, O, ae, b6, b7, gf, b8, b9, ca, cb, cc, aO, cd, ce, cf int32
	var gg, aP, gh, af, cg, ch, gi, gj, gk, ci, E, ag, gl, gm, cj, ck int32
	var cl, gn, cm, aQ, gp, cn, gq, gr, e, co, gs, aR, gt, ah, cp, cq int32
	var gu, gv, gw, cr, p, gx, cs, gy, ct, gz, gA, F, aA, cu, cv, f int32
	var cw, cx, gB, gC, cy, gD, cz, gE, cA, cB, cC, cD, gF, cE, cF, gG int32
	var gH, cG, gI, cH, cI, gJ, cJ, cK, gK, cL, gL, cM, gM, cN, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, ai, cO, aB, gX, aC, aS, cP, q int32
	var cQ, cR, gY, cS, aT, gZ, cT, g0, g1, cU, cV, cW, cX, cY, g2, aU int32
	var g3, aj, cZ, c0, g4, g5, g6, c1, r, g7, c2, g8, c3, g9, ha, s int32
	var c4, c5, c6, hb, hc, aV, aW, c7, c8, c9, da, P, ak, db, dc, dd int32
	var de, df, dg, dh, di, dj, hd, aX, he, al, dk, dl, hf, hg, hh, dm int32
	var t, hi, dn, hj, do, hk, hl, u, dp, dq, hm, hn, aY, aZ, dr, ds int32
	var dt, du, Q, am, dv, dw, dx, dy, dz, dA, dB, dC, ho, hp, a0, hq int32
	var hr, hs, R, ht, hu, G, dD, dE, dF, dG, dH, a1, dI, hv, C, hw int32
	var hx, a2, a3, dJ, dK, dL, dM, dN, an, dO, a4, hy, dP, dQ, dR, dS int32
	var dT, dU, a5, dV, hz, a6, hA, ao, dW, dX, hB, hC, hD, dY, v, hE int32
	var dZ, hF, d0, hG, hH, S, d1, d2, d3, hI, hJ, d4, d5, ap, d6, hK int32
	var H, d7, hL, hM, d8, d9, ea, eb, ec, hN, a7, hO, aq, ed, ee, hP int32
	var hQ, hR, ef, w, hS, eg, hT, eh, hU, hV, h, ei, ej, hW, ek, a8 int32
	var hX, el, hY, hZ, T, h0, h1, a9, ba, em, en, eo, ep, U, eq, ar int32
	var er, h2, h3, h4, as, es, et, eu, ev, ew, ex, ey, ez, eA, eB, h5 int32
	var aD, bb, eC, h6, D, h7, h8, bc, bd, eD, eE, eF, eG, I, eH, V int32
	var eI, h9, ia, ib, ic, J, eJ, x, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, id, eU, be, ie, eV, ig, ih, W, ii, ij, at, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, bf, e4, e5, bg, e6, ik, e7, aE, e8, e9, K int32
	var L, y, N, fa, fb, aF, aG, aH, z, A, B, fc, fd, au, av, aw int32
	var ax, fe, ff, aI, aJ, fg, fh, c, il, fi, im, fj int32
	var in, io, ip, iq int64
	_ = gV
	bh = 0
	fk = m.G0
	b = fk - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fl {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	default:
		fj = bh
	}
aN:
	m.G0 = b + 48
	return fj
m:
	im = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fj = im
	goto aN
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto m
a:
	il = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if il == 0 {
		goto n
	}
	fi = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, fi+45021, c, fi+1478)
	a = m.M
	goto n
z:
	fg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fg {
		c = aJ
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fh
	if fh != 0 {
		c = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	c = aJ
	goto a
o:
	fe = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fe {
		c = ax
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ff
	if ff != 0 {
		c = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	c = ax
	goto a
f:
	if au == 0 {
		c = av
		goto a
	}
	aw = au
	ax = av
	goto o
b:
	fc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fc {
		au = z
		av = B
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fd
	if fd != 0 {
		au = z
		av = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	au = z
	av = B
	goto f
p:
	if aG == 0 {
		au = aF
		av = aH
		goto f
	}
	z = aF
	A = aG
	B = aH
	goto b
c:
	fa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	aF = K
	aG = N
	aH = L
	goto p
B:
	K = 0
	L = 140
	y = e
	N = ag
	goto c
aO:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
g:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e6 {
		e7 = bg
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = e6 + 1
	ik = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e7 = ik
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e7
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aD
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eC {
		D = bb
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eC + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = h6
aQ:
	h7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h8 = m.G43
	if h7 == h8 {
		goto aR
	}
	I = 0
	eH = b + 16 | 4
	V = D
	eI = -2147483648
aS:
	iq = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(iq, int64(32))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ia = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ib
	ic = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[53])))
	if J != 0 {
		goto aT
	}
	eR = I
	eS = V
aU:
	aF = eR
	aG = eS
	aH = 173
	goto p
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fy = m.G31
	if Y == fy {
		goto C
	}
	fz = m.G30
	if Y == fz {
		goto C
	}
	fA = m.G5
	if Y != fA {
		goto aV
	}
C:
	fB = m.G31
	bq = base.B2i32(Y == fB)
aW:
	if bq != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fC = m.G31
	if Z == fC {
		goto D
	}
	fD = m.G30
	if Z == fD {
		goto D
	}
	fE = m.G5
	if Z != fE {
		goto aX
	}
D:
	fF = m.G31
	bs = base.B2i32(Z == fF)
aY:
	bt = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[46])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[47])))
	fH = *(*int32)(unsafe.Add(a, uint32(az)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, fG, az, fH)
	a = m.M
	if bs == 0 {
		goto aZ
	}
	if g == 0 {
		goto a0
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		k = g
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bu + 1
	k = g
E:
	fW = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[54])))
	fX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if bJ == 0 {
		goto a1
	}
	fY = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, k, bI)
	a = m.M
	l = fY
a2:
	if l != 0 {
		goto a3
	}
	bK = k
a4:
	z = 0
	A = bK
	B = 134
	goto b
F:
	fw = m.G31
	fx = m.G30
	if bl != 0 {
		goto a5
	}
	ay = fw
a6:
	bm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bm + 1
a7:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto i
aM:
	if l2 != 0 {
		goto g
	}
	c = 180
	goto a
aL:
	if l2 != 0 {
		goto a8
	}
	c = 164
	goto a
aK:
	fm = m.G5
	if l2 == fm {
		goto a9
	}
	bi = 100
	if l2 == 0 {
		c = bi
		goto a
	}
	fn = m.G1
	fo = m.G10
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+78268)
	a = m.M
	c = bi
	goto a
a9:
	fq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fr = m.G5
	if fq != fr {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fs = m.G31
	if X == fs {
		goto G
	}
	ft = m.G30
	if X == ft {
		goto G
	}
	fu = m.G5
	if X != fu {
		goto ba
	}
G:
	fv = m.G31
	bl = base.B2i32(X == fv)
	goto F
ba:
	bj = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if 0 <= bj {
		bl = bj
		goto F
	}
	c = 130
	goto a
a8:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bk {
		aD = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk + 1
	aD = l2
	goto h
a5:
	ay = fx
	goto a6
aV:
	bp = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto aW
	}
	c = 132
	goto a
d:
	cY = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[46])))
	aU = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[47])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g2, aU, g3)
	a = m.M
	if aj == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		r = aj
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cZ + 1
	r = aj
H:
	g7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[48])))
	g8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if c3 == 0 {
		goto bc
	}
	g9 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, r, c2)
	a = m.M
	s = g9
bd:
	if s != 0 {
		goto be
	}
	c4 = 0
	K = c4
	L = 142
	y = r
	N = c4
	goto c
aX:
	br = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if 0 <= br {
		bs = br
		goto aY
	}
	c = 134
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	bU = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[46])))
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[47])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f4, aL, f5)
	a = m.M
	if ad == 0 {
		goto bf
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		n = ad
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV + 1
	n = ad
I:
	f9 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[55])))
	ga = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if bZ == 0 {
		goto bg
	}
	gb = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, n, bY)
	a = m.M
	o = gb
bh:
	if o != 0 {
		goto bi
	}
	aI = n
	aJ = 136
	goto z
J:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	ac = bT
	goto e
bj:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		ac = ab
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		ac = ab
		goto e
	}
	bS = l
	bT = ab
	goto J
K:
	aI = bP
	aJ = 134
	goto z
a3:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	f0 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[56])))
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if bO == 0 {
		goto bk
	}
	f2 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, l, bN)
	a = m.M
	ab = f2
bl:
	if ab != 0 {
		goto bj
	}
	bP = l
	goto K
aZ:
	if g == 0 {
		goto bm
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		i = g
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bx + 1
	i = g
M:
	fO = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[54])))
	fP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if bB == 0 {
		goto bn
	}
	fQ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, i, bA)
	a = m.M
	j = fQ
bo:
	if j == 0 {
		bK = i
		goto a4
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	fS = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[57])))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if bF == 0 {
		goto bp
	}
	fU = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, j, bE)
	a = m.M
	aa = fU
bq:
	if aa == 0 {
		bP = j
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		ac = aa
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		ac = aa
		goto e
	}
	bS = j
	bT = aa
	goto J
a0:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto O
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, bv, fJ)
	a = m.M
	if fK != 0 {
		goto br
	}
	c = 134
	goto a
O:
	bw = Fn7960(m, az)
	a = m.M
	if bw != 0 {
		k = bw
		goto E
	}
	c = 134
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
bm:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	fL = m.G11
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, by, fM)
	a = m.M
	if fN != 0 {
		goto bs
	}
	c = 134
	goto a
P:
	bz = Fn7960(m, az)
	a = m.M
	if bz != 0 {
		i = bz
		goto M
	}
	c = 134
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
bn:
	fR = m.Env.PyObject_GetAttr(m, i, bA)
	a = m.M
	j = fR
	goto bo
bp:
	fV = m.Env.PyObject_GetAttr(m, j, bE)
	a = m.M
	aa = fV
	goto bq
a1:
	fZ = m.Env.PyObject_GetAttr(m, k, bI)
	a = m.M
	l = fZ
	goto a2
bk:
	f3 = m.Env.PyObject_GetAttr(m, l, bN)
	a = m.M
	ab = f3
	goto bl
bf:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto Q
	}
	f6 = m.G11
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, bW, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	c = 136
	goto a
Q:
	bX = Fn7960(m, aL)
	a = m.M
	if bX != 0 {
		n = bX
		goto I
	}
	c = 136
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bg:
	gc = m.Env.PyObject_GetAttr(m, n, bY)
	a = m.M
	o = gc
	goto bh
bi:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	gd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ge = m.G43
	if gd == ge {
		goto bu
	}
	O = 0
	ae = o
	b6 = -2147483647
	b7 = b + 20
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	gf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gf
	b8 = Fn7949(m, ae, b7, b6)
	a = m.M
	if O == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	if b8 != 0 {
		goto bw
	}
	c = 136
	goto a
bu:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b2 + 1
bx:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
by:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	O = aN
	ae = aM
	b6 = 2
	b7 = b + 16
	goto bv
bw:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b8
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	cf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[46])))
	aP = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[47])))
	gh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gg, aP, gh)
	a = m.M
	if af == 0 {
		goto bz
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		E = af
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cg + 1
	E = af
V:
	ag = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[58])))
	cj = m.Env.PyObject_HasAttrWithError(m, E, gm)
	a = m.M
	if cj != -1 {
		goto bA
	}
	K = 0
	L = 139
	y = E
	N = ag
	goto c
bz:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto W
	}
	gi = m.G11
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, ch, gj)
	a = m.M
	if gk != 0 {
		goto bB
	}
	c = 139
	goto a
W:
	ci = Fn7960(m, aP)
	a = m.M
	if ci != 0 {
		E = ci
		goto V
	}
	c = 139
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bA:
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if cj == 0 {
		goto d
	}
	gn = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[59])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cn == 0 {
		goto bC
	}
	gq = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aQ, cm)
	a = m.M
	e = gq
bD:
	if e != 0 {
		goto bE
	}
	c = 140
	goto a
bC:
	gr = m.Env.PyObject_GetAttr(m, aQ, cm)
	a = m.M
	e = gr
	goto bD
bE:
	co = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[46])))
	aR = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[47])))
	gt = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gs, aR, gt)
	a = m.M
	if ah == 0 {
		goto bF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		p = ah
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cp + 1
	p = ah
Y:
	gx = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[58])))
	gy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if ct == 0 {
		goto bG
	}
	gz = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, p, cs)
	a = m.M
	F = gz
bH:
	aA = 140
	if F == 0 {
		K = p
		L = aA
		y = e
		N = ag
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	f = m.Env.PyNumber_Invert(m, F)
	a = m.M
	if f != 0 {
		goto bI
	}
	K = 0
	L = aA
	y = e
	N = F
	goto c
bF:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bJ
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cq, gv)
	a = m.M
	if gw == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cr = Fn7960(m, aR)
	a = m.M
	if cr == 0 {
		goto B
	}
	p = cr
	goto Y
bG:
	gA = m.Env.PyObject_GetAttr(m, p, cs)
	a = m.M
	F = gA
	goto bH
bI:
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto aa
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gC = m.G36
	if gB != gC {
		goto bK
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gD = m.G36
	if cy != gD {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cz) {
		goto bL
	}
	gE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cA = gE * (1 - cz&3)
	if cA != 0 {
		goto bM
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if cB <= 1073741823 {
		goto bN
	}
	q = e
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	gY = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[59])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if cT == 0 {
		goto bO
	}
	g0 = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, aT, cS, q)
	a = m.M
	cU = g0
bP:
	cV = 0
	if cV <= cU {
		goto bQ
	}
	z = cV
	A = q
	B = 140
	goto b
ac:
	if 1073741823 < aS {
		q = aC
		goto t
	}
	cP = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		q = aC
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = aC
	goto t
j:
	gX = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = aB
	aS = gX
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = cO + 1
	aB = f
	goto j
k:
	if ai == 0 {
		K = f
		L = aA
		y = e
		N = ag
		goto c
	}
	aB = ai
	goto j
bK:
	gW = m.Env.PyNumber_InPlaceAnd(m, e, f)
	a = m.M
	ai = gW
	goto k
s:
	cJ = *(*int32)(unsafe.Add(a, uint32(cy)+48))
	if cJ == 0 {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+52))
	if cK == 0 {
		goto l
	}
	gK = m.G41
	cL = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if gK != cL {
		ai = cL
		goto k
	}
	gL = m.G41
	cM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cM {
		goto l
	}
	gM = m.G41
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = cN
	if cN != 0 {
		goto l
	}
	gN = m.G41
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15654
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gP
	gS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	gT = m.G10
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, gS+123706, b)
	a = m.M
	K = f
	L = aA
	y = e
	N = ag
	goto c
ae:
	gI = m.G36
	cH = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	if cH == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+52))
	if cI == 0 {
		goto s
	}
	gJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	ai = gJ
	goto k
bL:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if gH&1 == 0 {
		goto ae
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if cG < 1073741824 {
		cO = cG
		goto ad
	}
	aB = f
	goto j
bM:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cD) {
		goto ae
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = gF * (1 - cD&3)
	if cE != 0 {
		goto bR
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cF {
		aB = f
		goto j
	}
	cO = cF
	goto ad
bN:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	aC = e
	aS = cC
	goto ac
bR:
	gG = m.Env.PyLong_FromSsize_t(m, cE&cA)
	a = m.M
	ai = gG
	goto k
bO:
	g1 = m.Env.PyObject_SetAttr(m, aT, cS, q)
	a = m.M
	cU = g1
	goto bP
bQ:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
bb:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto af
	}
	g4 = m.G11
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, c0, g5)
	a = m.M
	if g6 != 0 {
		goto bS
	}
	c = 142
	goto a
af:
	c1 = Fn7960(m, aU)
	a = m.M
	if c1 != 0 {
		r = c1
		goto H
	}
	c = 142
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bc:
	ha = m.Env.PyObject_GetAttr(m, r, c2)
	a = m.M
	s = ha
	goto bd
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	hb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hc = m.G43
	if hb == hc {
		goto bT
	}
	P = 0
	ak = s
	db = -2147483648
	dc = b + 20
bU:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	de = Fn7949(m, ak, dc, db)
	a = m.M
	if P == dd {
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto u
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	dh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	if de != 0 {
		goto bV
	}
	c = 142
	goto a
bT:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7 + 1
bW:
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c8 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c8 + 1
bX:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	P = aW
	ak = aV
	db = 1
	dc = b + 16
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = de
	dj = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[46])))
	aX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[47])))
	he = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hd, aX, he)
	a = m.M
	if al == 0 {
		goto bY
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		t = al
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dk + 1
	t = al
aj:
	hi = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[48])))
	hj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if do == 0 {
		goto bZ
	}
	hk = m.T0[do].(func(*base.Module, int32, int32) int32)(m, t, dn)
	a = m.M
	u = hk
b0:
	if u != 0 {
		goto b1
	}
	aw = t
	ax = 143
	goto o
bY:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto ak
	}
	hf = m.G11
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, dl, hg)
	a = m.M
	if hh != 0 {
		goto b2
	}
	c = 143
	goto a
ak:
	dm = Fn7960(m, aX)
	a = m.M
	if dm != 0 {
		t = dm
		goto aj
	}
	c = 143
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bZ:
	hl = m.Env.PyObject_GetAttr(m, t, dn)
	a = m.M
	u = hl
	goto b0
b1:
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	hm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hn = m.G43
	if hm == hn {
		goto b3
	}
	Q = 0
	am = u
	dv = -2147483648
	dw = b + 20
b4:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	dy = Fn7949(m, am, dw, dv)
	a = m.M
	if Q == dx {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if dy != 0 {
		goto b5
	}
	c = 143
	goto a
b3:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dr {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dr + 1
b6:
	ds = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ds {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ds + 1
b7:
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	Q = aZ
	am = aY
	dv = 1
	dw = b + 16
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dy
	ho = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hp = m.G5
	if ho == hp {
		goto b8
	}
	a0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[61])))
	hs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[62])))
	R = Fn7945(m, hr, b+16, 1, hs, 2)
	a = m.M
	if R != 0 {
		goto b9
	}
	c = 148
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a5
	dV = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[46])))
	a6 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[47])))
	hA = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hz, a6, hA)
	a = m.M
	if ao == 0 {
		goto ca
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dW {
		v = ao
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dW + 1
	v = ao
ao:
	hE = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[49])))
	hF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if d0 == 0 {
		goto cb
	}
	hG = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, v, dZ)
	a = m.M
	S = hG
cc:
	d1 = 0
	if S != 0 {
		goto cd
	}
	z = d1
	A = v
	B = 156
	goto b
b8:
	dS = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < dT {
		a5 = dS
		goto w
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = dT + 1
	a5 = dU
	goto w
b9:
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[60])))
	G = Fn7946(m, R, hu)
	a = m.M
	if G == 0 {
		z = 0
		A = R
		B = 148
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dD + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dI {
		C = a1
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI + 1
	hv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	C = hv
cf:
	hw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hx = m.G43
	if hw == hx {
		goto cg
	}
	dN = b + 20
	an = C
	dO = -2147483647
	a4 = 0
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	hy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hy
	dP = Fn7949(m, an, dN, dO)
	a = m.M
	Fn7923(m, a4)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	if dP != 0 {
		a5 = dP
		goto w
	}
	c = 150
	goto a
cg:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dJ + 1
ci:
	dK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dK + 1
cj:
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	dN = b + 16
	an = a2
	dO = 2
	a4 = a3
	goto ch
ca:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto at
	}
	hB = m.G11
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, dX, hC)
	a = m.M
	if hD != 0 {
		goto ck
	}
	c = 156
	goto a
at:
	dY = Fn7960(m, a6)
	a = m.M
	if dY != 0 {
		v = dY
		goto ao
	}
	c = 156
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
cb:
	hH = m.Env.PyObject_GetAttr(m, v, dZ)
	a = m.M
	S = hH
	goto cc
cd:
	d2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d2 {
		goto au
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d3
	if d3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d4 {
		goto av
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d5
	if d5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	if hJ != S {
		goto cl
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d6 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	in = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = in
	io = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(io, int64(32))
	hK = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[63])))
	if H == 0 {
		eb = ap
		goto cn
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d7 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = d7 + 1
co:
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[52])))
	d8 = m.Env.PyObject_VectorcallMethod(m, hM, b+16, int32(-2147483645), H)
	a = m.M
	Fn7923(m, ap)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto aw
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	if d8 != 0 {
		aD = d8
		goto h
	}
	eb = 0
cn:
	aF = 0
	aG = eb
	aH = 157
	goto p
cl:
	ec = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[46])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[50])))
	hO = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hN, a7, hO)
	a = m.M
	if aq == 0 {
		goto cp
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ed {
		w = aq
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ed + 1
	w = aq
ax:
	hS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[51])))
	hT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if eh == 0 {
		goto cq
	}
	hU = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, w, eg)
	a = m.M
	h = hU
cr:
	if h != 0 {
		goto cs
	}
	z = d1
	A = w
	B = 164
	goto b
cp:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto ay
	}
	hP = m.G11
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, ee, hQ)
	a = m.M
	if hR != 0 {
		goto ct
	}
	c = 164
	goto a
ay:
	ef = Fn7960(m, a7)
	a = m.M
	if ef != 0 {
		w = ef
		goto ax
	}
	c = 164
	goto a
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cq:
	hV = m.Env.PyObject_GetAttr(m, w, eg)
	a = m.M
	h = hV
	goto cr
cs:
	ei = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ei {
		goto az
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ej
	if ej != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	hW = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[52])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hX = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if el == 0 {
		goto cu
	}
	hY = m.T0[el].(func(*base.Module, int32, int32) int32)(m, a8, ek)
	a = m.M
	T = hY
cv:
	if T != 0 {
		goto cw
	}
	aw = h
	ax = 165
	goto o
cu:
	hZ = m.Env.PyObject_GetAttr(m, a8, ek)
	a = m.M
	T = hZ
	goto cv
cw:
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h1 = m.G43
	if h0 == h1 {
		goto cx
	}
	U = 0
	eq = b + 16 | 4
	ar = h
	er = -2147483642
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h3
	h4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2
	ip = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(ip, int64(32))
	as = Fn7949(m, ar, eq, er)
	a = m.M
	if U == 0 {
		goto x
	}
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < es {
		goto x
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = et
	if et != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto aB
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ex
	if ex != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	ey = 164
	if as == 0 {
		c = ey
		goto a
	}
	ez = Fn8133(m, l0, as, b+44)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eA {
		goto aC
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eB
	if eB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aC:
	if ez == 1 {
		goto cz
	}
	if ez != 0 {
		c = ey
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aD = h5
	goto h
cx:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < em {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = em + 1
cA:
	en = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < en {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = en + 1
cB:
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto aD
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	U = ba
	eq = b + 16
	ar = a9
	er = 7
	goto cy
cz:
	Fn7980(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
aR:
	bc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eD {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eD + 1
cC:
	eE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eE {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eE + 1
cD:
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	I = bd
	eH = b + 16
	V = bc
	eI = 1
	goto aS
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = x
	eT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eT + 1
cF:
	id = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[64])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eV == 0 {
		goto cG
	}
	ig = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, be, eU)
	a = m.M
	W = ig
cH:
	if W != 0 {
		goto cI
	}
	z = 0
	A = x
	B = 180
	goto b
aT:
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eJ + 1
cJ:
	x = m.Env.PyObject_Vectorcall(m, V, eH, eI, J)
	a = m.M
	if I == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eM {
		goto aF
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eN
	if eN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		goto aG
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	if x != 0 {
		goto cE
	}
	eQ = 0
	eR = eQ
	eS = eQ
	goto aU
cG:
	ih = m.Env.PyObject_GetAttr(m, be, eU)
	a = m.M
	W = ih
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	at = m.Env.PyObject_VectorcallMethod(m, ij, b+16, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eW {
		goto aH
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eX
	if eX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aI:
	e0 = 180
	if at == 0 {
		c = e0
		goto a
	}
	e1 = Fn8133(m, l0, at, b+44)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e2 {
		goto aJ
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e3
	if e3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	if e1 == 1 {
		goto aO
	}
	if e1 != 0 {
		c = e0
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto g
}
func Fn11246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, eQ, b, eR, aE, aF, a3, eS, eT, A, ak, eU, eV, eW, al, a4 int32
	var c, am, eX, a5, eY, a6, eZ, e0, an, e1, e2, e3, a7, a8, e4, e5 int32
	var a9, R, e6, aG, B, e7, ba, aH, bb, aI, bc, e8, C, e, f, e9 int32
	var bd, fa, be, fb, fc, g, bf, bg, bh, fd, fe, h, bi, aJ, bj, bk int32
	var bl, bm, ff, fg, fh, fi, bn, bo, bp, bq, br, bs, bt, fj, aK, fk int32
	var S, bu, bv, fl, fm, fn, bw, t, fo, bx, fp, by, fq, fr, l, bz int32
	var bA, fs, ft, ao, ap, bB, bC, bD, bE, N, T, bF, bG, fu, fv, U int32
	var bH, bI, bJ, bK, fw, aL, aM, bL, bM, fx, bN, fy, bO, fz, fA, i int32
	var bP, fB, aN, fC, V, bQ, bR, fD, fE, fF, aO, D, fG, bS, fH, bT int32
	var fI, fJ, E, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, fK, fL, fM int32
	var fN, W, b4, b5, b6, b7, fO, b8, fP, b9, fQ, fR, F, ca, fS, aP int32
	var fT, X, cb, cc, fU, fV, fW, aQ, w, fX, cd, fY, ce, fZ, f0, G int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, f1, aR, f2, Y, cq int32
	var cr, f3, f4, f5, aS, x, f6, cs, f7, ct, f8, f9, O, cu, cv, cw int32
	var ga, gb, Z, cx, cy, cz, cA, cB, cC, gc, cD, gd, cE, ge, gf, j int32
	var cF, gg, gh, gi, gj, cG, cH, cI, cJ, gk, cK, gl, cL, aq, cM, cN int32
	var cO, cP, gm, cQ, gn, cR, gp, gq, cS, cT, gr, gs, aa, cU, cV, cW int32
	var cX, gt, cY, gu, cZ, gv, gw, H, aT, c0, gx, aU, gy, ab, c1, c2 int32
	var gz, gA, gB, c3, u, gC, c4, gD, c5, gE, gF, I, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, gG, gH, ac, df, dg, dh, di, dj, gI, gJ, y int32
	var gK, dk, gL, dl, gM, gN, P, dm, dn, gO, gP, ad, do, dp, dq, dr int32
	var ds, dt, du, dv, gQ, gR, ae, dw, dx, dy, dz, gS, dA, gT, dB, gU int32
	var gV, J, gW, gX, v, gY, dC, gZ, dD, g0, g1, K, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, g2, g3, af, dO, dP, dQ, dR, ar, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, n, o, p, d1, d2, as, ag, ah, d3 int32
	var d4, d, q, at, d5, d6, d7, au, d8, d9, ea, eb, g4, L, z, g5 int32
	var ec, g6, g7, g8, g9, ha, aV, ed, aW, ee, hb, ef, aX, eg, hc, hd int32
	var aY, aZ, eh, he, ei, hf, hg, k, ej, ek, el, hh, hi, av, em, a0 int32
	var en, eo, ep, eq, er, es, Q, aw, ax, hj, hk, ay, et, eu, ev, ew int32
	var ex, ey, a1, r, ez, az, eA, eB, eC, eD, eE, eF, ai, aA, eG, eH int32
	var aB, eI, eJ, aC, eK, eL, eM, s, aD, eN, eO, eP, aj int32
	var hl int64
	_, _, _ = eW, e3, hk
	a2 = 0
	eQ = m.G0
	b = eQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	eR = m.G1
	hl = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hl
	if l3 == a2 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto e
	}
	if aE == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 87258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 123923
	e1 = m.G10
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, an+123345, b)
	a = m.M
e:
	eP = m.G1
	Fn11106(m, eP+87189, 453, eP+2272)
	a = m.M
	aj = 0
i:
	m.G0 = b + 80
	return aj
K:
	if 0 <= a9 {
		goto aG
	}
	ai = 461
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eI {
		goto p
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eJ
	if eJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eK {
		goto q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eL
	if eL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	eM = m.G1
	Fn11106(m, eM+87189, ai, eM+2272)
	a = m.M
	s = 0
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == 0 {
		aj = s
		goto i
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eN {
		aj = s
		goto i
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eO
	if eO != 0 {
		aj = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aj = s
	goto i
aH:
	e4 = m.G31
	e5 = m.Env.PyObject_SetAttr(m, c, a5, e4)
	a = m.M
	a9 = e5
	goto K
aI:
	if A == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	eX = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[67])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if a6 == am {
		goto aH
	}
	eZ = m.G31
	e0 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, eZ)
	a = m.M
	a9 = e0
	goto K
I:
	if l2 != 1 {
		goto aF
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	c = al
	goto r
J:
	eS = m.G1
	eT = Fn11177(m, l3, l1+l2<<2, b+56, b+52, l2, aE, eS+87258)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eT < 0 {
		goto aI
	}
	if l2 != 0 {
		c = A
		goto r
	}
	if A != 0 {
		c = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 87258
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 123923
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, ak+123345, b+32)
	a = m.M
	goto e
aE:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	goto J
aG:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aG = e6
aL:
	B = *(*int32)(unsafe.Add(a, uint32(aG)))
	if B == 0 {
		goto aM
	}
	e7 = m.G5
	if B != e7 {
		goto aN
	}
aM:
	ba = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if ba != 0 {
		aG = ba
		goto aL
	}
	aH = 0
	C = aH
	e = aH
	f = aH
aO:
	e9 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[68])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if be == 0 {
		goto aP
	}
	fb = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	g = fb
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bf = 463
	if g == 0 {
		d = bf
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + 1
aR:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = m.Env.PyObject_VectorcallMethod(m, fe, b+56, int32(-2147483647), bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto s
	}
	aJ = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		bk = aJ
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj
aS:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	if h == bm {
		d = bf
		goto a
	}
	ff = m.G31
	if h == ff {
		goto L
	}
	fg = m.G30
	if h == fg {
		goto L
	}
	fh = m.G5
	if h != fh {
		goto aT
	}
L:
	fi = m.G31
	bo = base.B2i32(h == fi)
aU:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	if bo == br {
		goto k
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[70])))
	aK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[71])))
	fk = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fj, aK, fk)
	a = m.M
	if S == bs {
		goto aV
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		t = S
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bu + 1
	t = S
N:
	fo = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[72])))
	fp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	by = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if by == 0 {
		goto aW
	}
	fq = m.T0[by].(func(*base.Module, int32, int32) int32)(m, t, bx)
	a = m.M
	l = fq
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	if l != 0 {
		goto aY
	}
	ag = t
	ah = 464
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d3 {
		q = ah
		goto h
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d4
	if d4 != 0 {
		q = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	q = ah
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d5 {
		goto t
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d6
	if d6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == d7 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(R)+88))
	g4 = m.G11
	if eb == ea {
		r = q
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g4)))
	if L == z {
		goto v
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(g5)+84))
	if ec&67108864 == 0 {
		goto aZ
	}
	g6 = Fn11120(m, L, z)
	a = m.M
	aY = g6
P:
	if aY == 0 {
		r = q
		goto g
	}
v:
	aZ = m.G1
	Fn11106(m, aZ+87189, q, aZ+2272)
	a = m.M
	Fn11107(m, R, b+68, b+72, b+76)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[73])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if ei == 0 {
		goto a0
	}
	hf = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, c, eh)
	a = m.M
	k = hf
a1:
	ej = 485
	if k == 0 {
		r = ej
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ek + 1
a2:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = el
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	av = m.Env.PyObject_VectorcallMethod(m, hi, b+56, int32(-2147483647), el)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto w
	}
	a0 = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		eo = a0
		goto a3
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto w
	}
	eo = en
a3:
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if av == 0 {
		r = ej
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eq {
		goto Q
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = er
	if er != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	es = m.Env.PyThreadState_Get(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		goto R
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if hj == Q {
		goto R
	}
	hk = m.Env.PyException_SetTraceback(m, ax, Q)
	a = m.M
R:
	ay = *(*int32)(unsafe.Add(a, uint32(es)+88))
	*(*int32)(unsafe.Add(a, uint32(es)+88)) = ax
	if ay == 0 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	if aw == 0 {
		goto y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ev {
		goto y
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew
	if ew != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	if Q == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ex {
		goto z
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ey
	if ey != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	r = 486
g:
	ez = *(*int32)(unsafe.Add(a, uint32(R)+92))
	az = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = C
	if az == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eA {
		goto A
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eB
	if eB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		ai = r
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eE {
		ai = r
		goto j
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eF
	if eF != 0 {
		ai = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ai = r
	goto j
aN:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bb + 1
a4:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
a5:
	e8 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	e = aI
	f = e8
	goto aO
aP:
	fc = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	g = fc
	goto aQ
a:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	q = d
	goto h
S:
	d = 464
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	q = as
	goto h
d:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		as = p
		goto l
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		as = p
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	as = p
	goto l
k:
	fx = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[75])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bO == 0 {
		goto a6
	}
	fz = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	i = fz
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto a8
	}
	n = 466
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	q = n
	goto h
a9:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
T:
	if aL == 0 {
		as = aM
		goto l
	}
	o = aL
	p = aM
	goto d
aT:
	bn = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bn {
		bo = bn
		goto aU
	}
	aL = h
	aM = 463
	goto T
aV:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto ba
	}
	fl = m.G11
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, bv, fm)
	a = m.M
	if fn == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bw = Fn11122(m, aK)
	a = m.M
	if bw == 0 {
		goto S
	}
	t = bw
	goto N
aW:
	fr = m.Env.PyObject_GetAttr(m, t, bx)
	a = m.M
	l = fr
	goto aX
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto U
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	fs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ft = m.G43
	if fs == ft {
		goto bb
	}
	N = 0
	T = l
	bF = -2147483646
	bG = b + 60
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fv
	U = Fn11117(m, T, bG, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	if N == 0 {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if U != 0 {
		goto a9
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = fw
	aM = 464
	goto T
bb:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
bd:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	N = ao
	T = ap
	bF = 3
	bG = b + 56
	goto bc
a6:
	fA = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	i = fA
	goto a7
a8:
	bP = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[70])))
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[77])))
	fC = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fB, aN, fC)
	a = m.M
	if V == 0 {
		goto bf
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	D = V
bh:
	fG = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[78])))
	fH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if bT == 0 {
		goto bi
	}
	fI = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, D, bS)
	a = m.M
	E = fI
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bU = 466
	if E == 0 {
		o = i
		p = bU
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto X
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = Fn11229(m, i, E)
	a = m.M
	if bY < bX {
		o = i
		p = bU
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	if bY == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
bl:
	fK = m.G83
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fL
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, fN, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if W != 0 {
		goto bm
	}
	n = 467
	goto c
bf:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto ab
	}
	fD = m.G11
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_GivenExceptionMatches(m, bR, fE)
	a = m.M
	if fF != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o = i
	p = 466
	goto d
ab:
	aO = Fn11122(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	if aO != 0 {
		D = aO
		goto bh
	}
	o = i
	p = 466
	goto d
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bi:
	fJ = m.Env.PyObject_GetAttr(m, D, bS)
	a = m.M
	E = fJ
	goto bj
ac:
	n = 470
	goto c
b:
	if e == 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dU {
		goto E
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dV
	if dV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	dY = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		s = dY
		goto f
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = dZ + 1
	s = d0
	goto f
m:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto b
bk:
	fO = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[75])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if b9 == 0 {
		goto bo
	}
	fQ = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	F = fQ
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if F != 0 {
		goto bq
	}
	d = 469
	goto a
bm:
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 == 0 {
		ar = W
		goto m
	}
	goto b
bo:
	fR = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	F = fR
	goto bp
bq:
	ca = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[70])))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[77])))
	fT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fS, aP, fT)
	a = m.M
	if X == 0 {
		goto br
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cb + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	w = X
bt:
	fX = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[80])))
	fY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if ce == 0 {
		goto bu
	}
	fZ = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, w, cd)
	a = m.M
	G = fZ
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	if G != 0 {
		goto bw
	}
	o = w
	p = 469
	goto d
br:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ad
	}
	fU = m.G11
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cc, fV)
	a = m.M
	if fW != 0 {
		goto bx
	}
	n = 469
	goto c
ad:
	aQ = Fn11122(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if aQ != 0 {
		w = aQ
		goto bt
	}
	n = 469
	goto c
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bu:
	f0 = m.Env.PyObject_GetAttr(m, w, cd)
	a = m.M
	G = f0
	goto bv
bw:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	ci = Fn11229(m, F, G)
	a = m.M
	if !(ch <= ci) {
		n = 469
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cl {
		goto ag
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cm
	if cm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	if ci == cn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
bz:
	cp = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[70])))
	aR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[77])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f1, aR, f2)
	a = m.M
	if Y == 0 {
		goto bA
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	x = Y
bC:
	f6 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[81])))
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if ct == 0 {
		goto bD
	}
	f8 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, x, cs)
	a = m.M
	O = f8
bE:
	if O != 0 {
		goto bF
	}
	o = x
	p = 470
	goto d
by:
	gt = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[75])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cZ == 0 {
		goto bG
	}
	gv = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	H = gv
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aT = 476
	if H == 0 {
		d = aT
		goto a
	}
	c0 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[70])))
	aU = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[77])))
	gy = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gx, aU, gy)
	a = m.M
	if ab == 0 {
		goto bI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		u = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c1 + 1
	u = ab
ah:
	gC = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[81])))
	gD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if c5 == 0 {
		goto bJ
	}
	gE = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, u, c4)
	a = m.M
	I = gE
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	if I != 0 {
		goto bL
	}
	ag = u
	ah = 476
	goto O
bA:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ai
	}
	f3 = m.G11
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, cr, f4)
	a = m.M
	if f5 != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto ac
ai:
	aS = Fn11122(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if aS == 0 {
		goto ac
	}
	x = aS
	goto bC
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bD:
	f9 = m.Env.PyObject_GetAttr(m, x, cs)
	a = m.M
	O = f9
	goto bE
bF:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cu {
		goto aj
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cv
	if cv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, gb, b+56, int32(-2147483646), cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cz {
		goto al
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cA
	if cA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	if Z == 0 {
		d = 470
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cB {
		goto am
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cC
	if cC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	gc = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[83])))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cE == 0 {
		goto bN
	}
	ge = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	j = ge
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cF = 471
	if j == 0 {
		d = cF
		goto a
	}
	gg = m.G31
	if j == gg {
		goto an
	}
	gh = m.G30
	if j == gh {
		goto an
	}
	gi = m.G5
	if j != gi {
		goto bP
	}
an:
	gj = m.G31
	cH = base.B2i32(j == gj)
bQ:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto ao
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if cH == 0 {
		goto bR
	}
	gk = m.G31
	cK = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cK {
		goto bS
	}
	gl = m.G31
	*(*int32)(unsafe.Add(a, uint32(gl))) = cK + 1
bS:
	cL = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = C
	if aq == 0 {
		goto G
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto H
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	gm = m.G31
	if f == 0 {
		s = gm
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	gn = m.G31
	if 1073741823 < cQ {
		s = gn
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	gp = m.G31
	if cR != 0 {
		s = gp
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	gq = m.G31
	s = gq
	goto f
bN:
	gf = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	j = gf
	goto bO
bP:
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cG < 0 {
		d = cF
		goto a
	}
	cH = cG
	goto bQ
bR:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
bT:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, gs, b+56, int32(-2147483647), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto ap
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if aa == 0 {
		d = 474
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX == 0 {
		ar = aa
		goto m
	}
	goto b
bG:
	gw = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	H = gw
	goto bH
bI:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bU
	}
	gz = m.G11
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, c2, gA)
	a = m.M
	if gB == 0 {
		d = aT
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	c3 = Fn11122(m, aU)
	a = m.M
	if c3 == 0 {
		d = aT
		goto a
	}
	u = c3
	goto ah
bJ:
	gF = m.Env.PyObject_GetAttr(m, u, c4)
	a = m.M
	I = gF
	goto bK
bL:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	c8 = Fn11229(m, H, I)
	a = m.M
	if !(0 <= c8) {
		d = 476
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		goto ar
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = da
	if da != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	if c8 == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bW:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = de
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, gH, b+56, int32(-2147483647), de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto at
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if ac != 0 {
		goto bX
	}
	d = 477
	goto a
bV:
	gS = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[75])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dB == 0 {
		goto bY
	}
	gU = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	J = gU
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	if J != 0 {
		goto b0
	}
	d = 481
	goto a
bX:
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		goto au
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
b1:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[77])))
	y = Fn11110(m, gJ)
	a = m.M
	if y == 0 {
		d = 478
		goto a
	}
	gK = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[86])))
	gL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dl == 0 {
		goto b2
	}
	gM = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, y, dk)
	a = m.M
	P = gM
b3:
	if P != 0 {
		goto b4
	}
	ag = y
	ah = 478
	goto O
b2:
	gN = m.Env.PyObject_GetAttr(m, y, dk)
	a = m.M
	P = gN
	goto b3
b4:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto av
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, gP, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto aw
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto ax
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dr
	if dr != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if ad == 0 {
		n = 478
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ds {
		goto ay
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dt
	if dt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
b5:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dv
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, gR, b+56, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if ae == 0 {
		n = 479
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto b
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz == 0 {
		ar = ae
		goto m
	}
	goto b
bY:
	gV = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	J = gV
	goto bZ
b0:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[77])))
	v = Fn11110(m, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	if v == 0 {
		n = 481
		goto c
	}
	gY = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[86])))
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dD == 0 {
		goto b6
	}
	g0 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, v, dC)
	a = m.M
	K = g0
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	if K != 0 {
		goto b8
	}
	o = v
	p = 481
	goto d
b6:
	g1 = m.Env.PyObject_GetAttr(m, v, dC)
	a = m.M
	K = g1
	goto b7
b8:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto aA
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
	dH = Fn11229(m, J, K)
	a = m.M
	if !(dG <= dH) {
		n = 481
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dI {
		goto aB
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dJ
	if dJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	dK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dK {
		goto aC
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dL
	if dL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	if dH == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
b9:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, g3, b+56, int32(-2147483647), dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto aD
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if af == 0 {
		d = 482
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dQ {
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dR
	if dR != 0 {
		goto b
	}
	ar = af
	goto m
aZ:
	g7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+84))
	if -1 < g8 {
		goto n
	}
	if -1 < ec {
		goto n
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if g9&1073741824 == 0 {
		goto n
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if ha&64 == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if aV == 0 {
		goto ca
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if ed < 1 {
		r = q
		goto g
	}
	aW = aV + 16
	ee = ed
cb:
	hb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if hb == z {
		goto v
	}
	ef = ee + -1
	if ef == 0 {
		r = q
		goto g
	}
	aW = aW + 4
	ee = ef
	goto cb
n:
	hd = m.Env.PyErr_GivenExceptionMatches(m, L, z)
	a = m.M
	aY = hd
	goto P
ca:
	aX = L
cc:
	if aX == 0 {
		goto cd
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if eg != z {
		aX = eg
		goto cc
	}
	goto v
cd:
	hc = m.G14
	aY = base.B2i32(z == hc)
	goto P
a0:
	hg = m.Env.PyObject_GetAttr(m, c, eh)
	a = m.M
	k = hg
	goto a1
}
func Fn11657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e9, b, bj, fa, af, bk, aL, bl, aM, bm, aN, fb, fc, aO, bn, aP int32
	var bo, ag, fd, fe, ff, aQ, fg, fh, bp, aR, aS, bq, fi, br, bs, aT int32
	var R, S, fj, fk, fl, fm, bt, fn, bu, g, c, fo, bv, fp, fq, l int32
	var bw, bx, fr, fs, ah, ai, by, aU, bz, bA, bB, bC, bD, bE, ft, aV int32
	var fu, aa, bF, bG, fv, fw, fx, bH, B, fy, bI, fz, bJ, fA, fB, u int32
	var T, bK, bL, fC, bM, fD, bN, fE, fF, U, aj, fG, fH, aW, aX, bO int32
	var bP, bQ, bR, V, bS, ab, bT, bU, ak, bV, bW, bX, bY, bZ, b0, al int32
	var b1, b2, fI, b3, fJ, b4, fK, fL, W, b5, b6, b7, fM, fN, b8, fO int32
	var b9, fP, fQ, n, fR, fS, fT, fU, ca, cb, cc, cd, fV, ce, fW, cf int32
	var fX, fY, o, cg, ch, ci, fZ, f0, v, cj, aY, ck, cl, cm, f1, f2 int32
	var f3, f4, cn, co, cp, cq, cr, f5, cs, f6, ct, f7, f8, p, cu, cv int32
	var f9, ga, gb, cw, am, cx, aZ, cy, cz, cA, cB, cC, cD, a0, gc, gd int32
	var w, cE, cF, ge, gf, gg, gh, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var a1, gi, gj, f, cP, cQ, gk, cR, cS, a2, cT, gl, cU, gm, cV, gn int32
	var gp, j, gq, gr, cW, an, cX, gs, gt, gu, gv, cY, ao, cZ, c0, c1 int32
	var c2, c3, gw, gx, x, c4, c5, c6, gy, gz, gA, gB, c7, c8, c9, da int32
	var gC, db, gD, dc, gE, gF, X, dd, de, gG, gH, df, gI, dg, gJ, gK int32
	var dh, gL, di, gM, dj, gN, gO, q, dk, dl, dm, gP, gQ, y, dn, a3 int32
	var do, dp, dq, gR, gS, gT, gU, dr, ds, dt, du, gV, ap, gW, dv, gX int32
	var gY, k, dw, Y, a4, h, a5, gZ, aq, g0, g1, g2, dx, C, g3, dy int32
	var g4, dz, g5, g6, i, a6, g7, dA, dB, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, ar, dC, hj, as, a7, dD, z, a8, hk, hl, hm, dE int32
	var hn, ho, dF, dG, dH, dI, dJ, Z, dK, dL, dM, dN, dO, hp, hq, hr int32
	var dP, dQ, dR, hs, ht, hu, dS, dT, hv, hw, hx, dU, hy, hz, at, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, hA, d6, hB, hC, r, d7 int32
	var hD, hE, hF, hG, d8, d9, ea, eb, hH, ec, hI, ed, hJ, hK, s, hL int32
	var hM, hN, hO, ee, ef, eg, eh, ei, ej, hP, hQ, au, ek, el, em, en int32
	var hR, eo, hS, ep, hT, hU, hV, hW, eq, hX, er, hY, es, hZ, h0, t int32
	var et, eu, ev, h1, h2, av, ew, a9, ex, ey, ez, eA, eB, eC, eD, eE int32
	var aw, eF, eG, G, H, I, J, K, D, E, F, eH, eI, ba, bb, bc int32
	var ax, bd, be, bf, ac, eJ, eK, eL, eM, ay, az, aA, aB, aC, aD, eN int32
	var eO, L, N, O, P, Q, eP, eQ, eR, eS, eT, eU, eV, eW, eX, d int32
	var e, eY, aE, bg, h3, bh, bi, aF, eZ, A, aG, e0, e1, aH, e2, e3 int32
	var ad, aI, h4, h5, h6, aJ, e4, e5, aK, e6, e7, e8, ae int32
	var h7 int64
	_, _ = ff, h6
	e9 = m.G0
	b = e9 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bj = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fa
	h7 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h7
	if l3 == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto h
	}
	if af == 0 {
		goto B
	}
	bk = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto C
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 77537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 30434
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, ag+123345, b)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e6 {
		goto o
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e7
	if e7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	e8 = m.G1
	Fn11527(m, e8+77508, 255, e8+1262)
	a = m.M
	ae = 0
j:
	m.G0 = b + 112
	return ae
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto i
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 77537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 30434
	h4 = m.G10
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, aI+123345, b+32)
	a = m.M
	goto h
aA:
	ad = R + 2
	goto f
aB:
	ad = R + 3
	goto f
k:
	fn = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[90])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if bv == 0 {
		goto aC
	}
	fp = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	l = fp
aD:
	bw = 256
	if l != 0 {
		goto aE
	}
	d = 0
	e = bw
a:
	eY = m.G1
	Fn11527(m, eY+77508, e, eY+1262)
	a = m.M
	aE = d
	bg = 0
aF:
	if aE == 0 {
		A = bg
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	bh = aE
	bi = h3
	aF = bg
aG:
	if 1073741823 < bi {
		A = aF
		goto c
	}
	eZ = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eZ
	if eZ != 0 {
		A = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	A = aF
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aG == 0 {
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e0 {
		goto p
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e1
	if e1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH == 0 {
		ae = A
		goto j
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e2 {
		ae = A
		goto j
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e3
	if e3 != 0 {
		ae = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ae = A
	goto j
D:
	bp = (2 - l2) & 3
	if bp == 0 {
		aT = l2
		goto aH
	}
	aR = l2
	aS = b + 64 + l2<<2
	bq = bp
aI:
	fi = *(*int32)(unsafe.Add(a, uint32(aS)))
	if fi == 0 {
		ad = aR
		goto f
	}
	br = aR + 1
	bs = bq + -1
	if bs != 0 {
		aR = br
		aS = aS + 4
		bq = bs
		goto aI
	}
	aT = br
aH:
	if uint32(l2+1) < 3 {
		goto k
	}
	R = aT
	S = b + 64 + aT<<2
aJ:
	fj = *(*int32)(unsafe.Add(a, uint32(S)))
	if fj == 0 {
		ad = R
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fk != 0 {
		goto aK
	}
	ad = R + 1
	goto f
ax:
	aQ = 0
	fg = m.G1
	fh = Fn11628(m, l3, bk, b+80, aQ, b+64, l2, af, fg+77537, aQ)
	a = m.M
	if fh < aQ {
		goto h
	}
	goto D
B:
	if l2 != 2 {
		goto az
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	goto k
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bm + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = 0
	fb = m.G1
	fc = Fn11628(m, l3, bk, b+80, aN, b+64, l2, af, fb+77537, aN)
	a = m.M
	if fc < aN {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto D
ay:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bl {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bl + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	goto C
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fl == 0 {
		goto aA
	}
	fm = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fm == 0 {
		goto aB
	}
	bt = R + 4
	if bt != 2 {
		R = bt
		S = S + 16
		goto aJ
	}
	goto k
aC:
	fq = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	l = fq
	goto aD
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bx + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	ah = 0
	ai = m.Env.PyObject_VectorcallMethod(m, fs, b+80, int32(-2147483646), ah)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto q
	}
	aU = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		bA = aU
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz
aQ:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ai == 0 {
		d = ah
		e = bw
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	bE = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	aV = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[93])))
	fu = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ft, aV, fu)
	a = m.M
	if aa == 0 {
		goto aR
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		B = aa
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bF + 1
	B = aa
F:
	fy = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[94])))
	fz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if bJ == 0 {
		goto aS
	}
	fA = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, B, bI)
	a = m.M
	u = fA
aT:
	if u != 0 {
		goto aU
	}
	T = 0
	ba = T
	bb = T
	bc = T
	ax = B
	bd = T
	be = 258
	bf = T
	ac = T
aV:
	eJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eJ {
		goto G
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eK
	if eK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
G:
	if ac == 0 {
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		goto r
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	if eM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if bd == 0 {
		L = ba
		N = bb
		O = bc
		P = be
		Q = bf
		goto s
	}
	ay = ba
	az = bb
	aA = bc
	aB = bd
	aC = be
	aD = bf
aW:
	eN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eN {
		L = ay
		N = az
		O = aA
		P = aC
		Q = aD
		goto s
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eO
	if eO != 0 {
		L = ay
		N = az
		O = aA
		P = aC
		Q = aD
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	L = ay
	N = az
	O = aA
	P = aC
	Q = aD
s:
	if Q == 0 {
		goto t
	}
	eP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eP {
		goto t
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eQ
	if eQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	if L == 0 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eR {
		goto u
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if O == 0 {
		d = N
		e = P
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		d = N
		e = P
		goto a
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eU
	if eU != 0 {
		d = N
		e = P
		goto a
	}
	eV = N
	eW = O
	eX = P
aX:
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	d = eV
	e = eX
	goto a
aR:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto H
	}
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, bG, fw)
	a = m.M
	if fx != 0 {
		goto aY
	}
	d = ah
	e = 258
	goto a
H:
	bH = Fn11569(m, aV)
	a = m.M
	if bH != 0 {
		B = bH
		goto F
	}
	d = ah
	e = 258
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aS:
	fB = m.Env.PyObject_GetAttr(m, B, bI)
	a = m.M
	u = fB
	goto aT
aU:
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	fC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[95])))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if bN == 0 {
		goto aZ
	}
	fE = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	U = fE
a0:
	if U != 0 {
		goto a1
	}
	aj = 0
	ay = aj
	az = aj
	aA = aj
	aB = u
	aC = 258
	aD = aj
	goto aW
aZ:
	fF = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	U = fF
	goto a0
a1:
	fG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fH = m.G43
	if fG == fH {
		goto a2
	}
	V = 0
	bS = b + 84
	ab = u
	bT = -2147483646
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	bU = 0
	ak = Fn11553(m, ab, bS, bT, bU)
	a = m.M
	if V == bU {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	al = 0
	if ak != 0 {
		goto a4
	}
	d = al
	e = 258
	goto a
a2:
	aW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bP {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP + 1
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	V = aX
	bS = b + 80
	ab = aW
	bT = 3
	goto a3
a4:
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	fI = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[96])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if b4 == 0 {
		goto a7
	}
	fK = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	W = fK
a8:
	b5 = 260
	if W == 0 {
		d = al
		e = b5
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	fM = m.G5
	if W == fM {
		goto d
	}
	fN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[90])))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if b9 == 0 {
		goto a9
	}
	fP = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	n = fP
ba:
	if n == 0 {
		d = al
		e = b5
		goto a
	}
	fR = m.G31
	if n == fR {
		goto O
	}
	fS = m.G30
	if n == fS {
		goto O
	}
	fT = m.G5
	if n != fT {
		goto bb
	}
O:
	fU = m.G31
	cb = base.B2i32(n == fU)
bc:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto P
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if cb != 0 {
		goto d
	}
	fV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[96])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cf == 0 {
		goto bd
	}
	fX = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	o = fX
be:
	cg = 261
	if o == 0 {
		d = al
		e = cg
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ch + 1
bf:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	v = m.Env.PyObject_VectorcallMethod(m, f0, b+80, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cj {
		goto w
	}
	aY = cj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		cl = aY
		goto bg
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck
bg:
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if v != 0 {
		goto bh
	}
	d = 0
	e = cg
	goto a
a7:
	fL = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	W = fL
	goto a8
b:
	eH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eH {
		d = D
		e = F
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eI
	if eI != 0 {
		d = D
		e = F
		goto a
	}
	eV = D
	eW = E
	eX = F
	goto aX
d:
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bi:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	w = m.Env.PyObject_VectorcallMethod(m, gd, b+80, int32(-2147483647), a0)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if w != 0 {
		goto bj
	}
	d = a0
	e = 264
	goto a
a9:
	fQ = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	n = fQ
	goto ba
bb:
	ca = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= ca {
		cb = ca
		goto bc
	}
	D = 0
	E = n
	F = 260
	goto b
bd:
	fY = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	o = fY
	goto be
bh:
	f1 = m.G31
	if v == f1 {
		goto R
	}
	f2 = m.G30
	if v == f2 {
		goto R
	}
	f3 = m.G5
	if v != f3 {
		goto bk
	}
R:
	f4 = m.G31
	cp = base.B2i32(v == f4)
bl:
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	if cp != 0 {
		goto d
	}
	f5 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[96])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if ct == 0 {
		goto bm
	}
	f7 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	p = f7
bn:
	cu = 262
	if p != 0 {
		goto bo
	}
	d = 0
	e = cu
	goto a
bk:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cn <= co {
		cp = co
		goto bl
	}
	D = cn
	E = v
	F = 261
	goto b
bm:
	f8 = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	p = f8
	goto bn
bo:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cv + 1
bp:
	f9 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f9
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	cw = 0
	am = m.Env.PyObject_VectorcallMethod(m, gb, b+80, int32(-2147483646), cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto x
	}
	aZ = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		cz = aZ
		goto bq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy
bq:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if am == 0 {
		d = cw
		e = cu
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
bj:
	ge = m.G31
	if w == ge {
		goto T
	}
	gf = m.G30
	if w == gf {
		goto T
	}
	gg = m.G5
	if w != gg {
		goto br
	}
T:
	gh = m.G31
	cI = base.B2i32(w == gh)
bs:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if cI == 0 {
		goto bt
	}
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		A = cL
		goto c
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	A = cN
	goto c
br:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cG <= cH {
		cI = cH
		goto bs
	}
	D = cG
	E = w
	F = 264
	goto b
bt:
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cO + 1
bu:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	f = m.Env.PyObject_VectorcallMethod(m, gj, b+80, int32(-2147483647), a1)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if f == 0 {
		d = a1
		e = 267
		goto a
	}
	gk = m.G5
	if f != gk {
		goto bv
	}
	cR = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < cS {
		A = cR
		goto c
	}
	a2 = m.G5
	cT = cS + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cT
	bh = a2
	bi = cT
	aF = a2
	goto aG
bv:
	gl = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[101])))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cV == 0 {
		goto bw
	}
	gn = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, cU)
	a = m.M
	j = gn
bx:
	if j != 0 {
		goto by
	}
	d = f
	e = 271
	goto a
bw:
	gp = m.Env.PyObject_GetAttr(m, c, cU)
	a = m.M
	j = gp
	goto bx
by:
	gq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gr = m.G20
	if gq != gr {
		goto bz
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cW <= an {
		goto W
	}
	if an <= cW>>1 {
		goto W
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = an + 1
	gs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gs+an<<2))) = f
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c1 {
		goto X
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c2
	if c2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	x = m.Env.PyObject_VectorcallMethod(m, gx, b+80, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	c6 = 272
	if x != 0 {
		goto bC
	}
	d = f
	e = c6
	goto a
Z:
	D = f
	E = j
	F = 271
	goto b
bz:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	cY = 0
	ao = m.Env.PyObject_VectorcallMethod(m, gv, b+80, int32(-2147483646), cY)
	a = m.M
	if ao == cY {
		goto Z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto l
W:
	gt = m.Env.PyList_Append(m, j, f)
	a = m.M
	if 0 <= gt {
		goto l
	}
	goto Z
bC:
	gy = m.G31
	if x == gy {
		goto aa
	}
	gz = m.G30
	if x == gz {
		goto aa
	}
	gA = m.G5
	if x != gA {
		goto bD
	}
aa:
	gB = m.G31
	c8 = base.B2i32(x == gB)
bE:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if c8 == 0 {
		goto y
	}
	gC = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[104])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dc == 0 {
		goto bF
	}
	gE = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	X = gE
bG:
	if X != 0 {
		goto bH
	}
	d = f
	e = c6
	goto a
bD:
	c7 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= c7 {
		c8 = c7
		goto bE
	}
	D = f
	E = x
	F = 272
	goto b
y:
	gL = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[95])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dj == 0 {
		goto bI
	}
	gN = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	q = gN
bJ:
	dk = 275
	if q != 0 {
		goto bK
	}
	d = f
	e = dk
	goto a
bF:
	gF = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	X = gF
	goto bG
bH:
	dd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dd {
		goto ac
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = de
	if de != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ac:
	gG = m.G5
	if X != gG {
		goto y
	}
	gH = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[104])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if dg == 0 {
		goto bL
	}
	gJ = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, c, df, f)
	a = m.M
	dh = gJ
bM:
	if 0 <= dh {
		goto y
	}
	d = f
	e = 273
	goto a
bL:
	gK = m.Env.PyObject_SetAttr(m, c, df, f)
	a = m.M
	dh = gK
	goto bM
bI:
	gO = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	q = gO
	goto bJ
bK:
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dl {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dl + 1
bN:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	y = m.Env.PyObject_VectorcallMethod(m, gQ, b+80, int32(-2147483647), dm)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto z
	}
	a3 = dn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		dp = a3
		goto bO
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto z
	}
	dp = do
bO:
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dq
	if dq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if y == 0 {
		d = f
		e = dk
		goto a
	}
	gR = m.G31
	if y == gR {
		goto ad
	}
	gS = m.G30
	if y == gS {
		goto ad
	}
	gT = m.G5
	if y != gT {
		goto bP
	}
ad:
	gU = m.G31
	ds = base.B2i32(y == gU)
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto ae
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if ds == 0 {
		goto bR
	}
	gW = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[105])))
	if ap == 0 {
		goto bS
	}
	gX = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	k = gX
bT:
	if k == 0 {
		goto af
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dw {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dw + 1
bU:
	Y = 279
	a4 = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto bV
	}
	a5 = 0
	G = a5
	H = a4
	I = Y
	J = a5
	K = a5
e:
	ba = G
	bb = f
	bc = H
	ax = k
	bd = k
	be = I
	bf = J
	ac = K
	goto aV
bP:
	dr = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= dr {
		ds = dr
		goto bQ
	}
	D = f
	E = y
	F = 275
	goto b
af:
	d = f
	e = 278
	goto a
ag:
	eG = 0
	G = eG
	H = a4
	I = Y
	J = eG
	K = h
	goto e
ah:
	D = f
	E = eF
	F = 286
	goto b
m:
	aE = f
	bg = aw
	goto aF
bR:
	hA = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[106])))
	if ap == 0 {
		goto bW
	}
	hB = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	r = hB
bX:
	d7 = 286
	if r != 0 {
		goto bY
	}
	d = f
	e = d7
	goto a
bS:
	gY = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	k = gY
	goto bT
bV:
	gZ = m.G1
	aq = m.Env.PyObject_Repr(m, g)
	a = m.M
	if aq == 0 {
		goto ag
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[107])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	g2 = m.G17
	if g1 == g2 {
		C = aq
		goto bZ
	}
	dx = Fn11639(m, aq, g0)
	a = m.M
	if dx == 0 {
		goto ag
	}
	C = dx
bZ:
	g3 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[95])))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dz == 0 {
		goto b0
	}
	g5 = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	i = g5
b1:
	if i != 0 {
		goto b2
	}
	dC = 0
b3:
	G = dC
	H = a4
	I = 280
	J = C
	K = h
	goto e
b0:
	g6 = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	i = g6
	goto b1
n:
	a8 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	dE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	hn = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dG = 25
	dH = 31
	dI = 2
	dJ = 7
	Z = Fn11635(m, b+80, 5, hn+ho+63, dF<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dF)>>(uint(dI)%32))&dJ|(dE<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dE)>>(uint(dI)%32))&dJ))
	a = m.M
	if Z != 0 {
		goto b4
	}
	G = 0
	H = z
	I = Y
	J = C
	K = h
	goto e
ai:
	if 1073741823 < a7 {
		z = as
		goto n
	}
	dD = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		z = as
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = as
	goto n
b5:
	hj = *(*int32)(unsafe.Add(a, uint32(i)))
	as = ar
	a7 = hj
	goto ai
b2:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g7 = m.G17
	if a6 != g7 {
		goto b6
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if dA <= 1073741823 {
		goto b7
	}
	z = i
	goto n
b6:
	g8 = m.G36
	if a6 != g8 {
		goto b8
	}
	g9 = m.G36
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+44))
	hb = m.T0[ha].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ar = hb
aj:
	if ar != 0 {
		goto b5
	}
	dC = i
	goto b3
b7:
	dB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	as = i
	a7 = dB
	goto ai
b8:
	hc = m.G35
	if a6 == hc {
		hd = m.G35
		he = *(*int32)(unsafe.Add(a, uint32(hd)+44))
		hf = m.T0[he].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ar = hf
		goto aj
	}
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[107])))
	hi = m.Env.PyObject_Format(m, i, hh)
	a = m.M
	ar = hi
	goto aj
b4:
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		goto ak
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	if dL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	dO = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[111])))
	hr = m.Env.PyDict_SetItem(m, h, hq, Z)
	a = m.M
	if !(dO <= hr) {
		G = Z
		H = 0
		I = Y
		J = dO
		K = h
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	dR = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[100])))
	hu = m.Env.PyDict_SetItem(m, h, ht, f)
	a = m.M
	if !(dR <= hu) {
		dS = 0
		G = dS
		H = dS
		I = Y
		J = dR
		K = h
		goto e
	}
	dT = 0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[112])))
	hx = m.Env.PyDict_SetItem(m, h, hw, g)
	a = m.M
	if !(dT <= hx) {
		dU = 0
		G = dT
		H = dU
		I = Y
		J = dU
		K = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	at = m.Env.PyObject_VectorcallMethod(m, hz, b+72, int32(-2147483646), int32(0))
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto ao
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dZ {
		goto ap
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d0
	if d0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	if at == 0 {
		goto af
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aq:
	d3 = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		aw = d3
		goto m
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4 + 1
	aw = d5
	goto m
bW:
	hC = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	r = hC
	goto bX
bY:
	hD = m.G31
	if r == hD {
		goto ar
	}
	hE = m.G30
	if r == hE {
		goto ar
	}
	hF = m.G5
	if r != hF {
		goto b9
	}
ar:
	hG = m.G31
	d9 = base.B2i32(r == hG)
ca:
	ea = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	if d9 != 0 {
		goto g
	}
	hH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[114])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if ed == 0 {
		goto cb
	}
	hJ = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, c, ec)
	a = m.M
	s = hJ
cc:
	if s != 0 {
		goto cd
	}
	d = f
	e = d7
	goto a
b9:
	d8 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d8 < 0 {
		eF = r
		goto ah
	}
	d9 = d8
	goto ca
g:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		aw = eC
		goto m
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = eD + 1
	aw = eE
	goto m
cb:
	hK = m.Env.PyObject_GetAttr(m, c, ec)
	a = m.M
	s = hK
	goto cc
cd:
	hL = m.G31
	if s == hL {
		goto at
	}
	hM = m.G30
	if s == hM {
		goto at
	}
	hN = m.G5
	if s != hN {
		goto ce
	}
at:
	hO = m.G31
	ef = base.B2i32(s == hO)
cf:
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if ef != 0 {
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
cg:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ej
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	au = m.Env.PyObject_VectorcallMethod(m, hQ, b+80, int32(-2147483647), ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		goto av
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	if el != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if au != 0 {
		goto ch
	}
	d = f
	e = 305
	goto a
ce:
	ee = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ee < 0 {
		eF = s
		goto ah
	}
	ef = ee
	goto cf
ch:
	em = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < em {
		goto aw
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = en
	if en != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	hR = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[114])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hS)+76))
	if ep == 0 {
		goto ci
	}
	hT = m.G31
	hU = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, c, eo, hT)
	a = m.M
	eq = hU
cj:
	if 0 <= eq {
		goto ck
	}
	d = f
	e = 306
	goto a
ci:
	hV = m.G31
	hW = m.Env.PyObject_SetAttr(m, c, eo, hV)
	a = m.M
	eq = hW
	goto cj
ck:
	hX = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[95])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if es == 0 {
		goto cl
	}
	hZ = m.T0[es].(func(*base.Module, int32, int32) int32)(m, c, er)
	a = m.M
	t = hZ
cm:
	et = 307
	if t != 0 {
		goto cn
	}
	d = f
	e = et
	goto a
cl:
	h0 = m.Env.PyObject_GetAttr(m, c, er)
	a = m.M
	t = h0
	goto cm
cn:
	eu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eu {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eu + 1
co:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ev
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	av = m.Env.PyObject_VectorcallMethod(m, h2, b+80, int32(-2147483647), ev)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ew {
		goto A
	}
	a9 = ew + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		ey = a9
		goto cp
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ex {
		goto A
	}
	ey = ex
cp:
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if av == 0 {
		d = f
		e = et
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eB
	if eB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto g
}
func Fn13519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fz, b, b3, fA, bg, bh, b4, bi, b5, bj, b6, bk, b7, bl, fB, fC int32
	var b8, fD, b9, fE, ca, aF, cb, fF, cc, fG, bm, aG, cd, ce, aH, cf int32
	var bn, bo, bp, cg, bq, ch, fH, ci, fI, cj, aI, fJ, ck, fK, ad, fL int32
	var cl, cm, fM, fN, fO, aJ, cn, co, aK, cp, cq, aL, cr, cs, aM, ct int32
	var cu, cv, aN, cw, p, d, ae, g, br, cx, cy, cz, cA, fP, fQ, af int32
	var cB, fR, fS, fT, bs, fU, cC, cD, bt, fV, cE, bu, cF, e, fW, fX int32
	var fY, fZ, f0, cG, cH, f1, cI, cJ, f2, bv, f3, ag, cK, cL, f4, f5 int32
	var f6, cM, f7, bw, f8, cN, cO, f9, bx, ga, ah, cP, cQ, gb, gc, gd int32
	var ge, gf, cR, u, gg, cS, gh, cT, gi, gj, s, gk, cU, cV, cW, cX int32
	var gl, gm, aO, aP, cY, cZ, c0, c1, ai, P, c2, c3, c4, aj, c5, c6 int32
	var c7, c8, c9, gn, da, gp, db, gq, dc, dd, D, gr, de, gs, df, gt int32
	var gu, Q, gv, by, dg, dh, gw, di, gx, dj, dk, gy, c, gz, gA, gB int32
	var dl, gC, dm, gD, gE, aQ, aR, dn, do, bz, dp, dq, dr, R, gF, gG int32
	var ds, dt, du, gH, dv, gI, bA, gJ, ak, dw, dx, gK, gL, gM, dy, gN int32
	var bB, gO, E, gP, dz, gQ, dA, gR, gS, f, gT, dB, dC, dD, al, gU int32
	var dE, gV, gW, gX, bC, gY, gZ, dF, g0, g1, dG, g2, aS, bD, dH, dI int32
	var dJ, dK, am, g3, dL, bE, bF, bG, g4, g5, bH, dM, g6, bI, g7, g8 int32
	var dN, g9, ha, hb, hc, hd, he, hf, hg, dO, hh, hi, dP, hj, hk, hl int32
	var hm, hn, ho, dQ, hp, hq, hr, hs, ht, hu, bJ, hv, bK, hw, hx, S int32
	var dR, h, dS, bL, dT, dU, hy, dV, hz, dW, hA, r, an, hB, bM, F int32
	var hC, dX, bN, dY, bO, dZ, hD, G, H, I, d0, hE, bP, hF, ao, d1 int32
	var d2, hG, hH, hI, bQ, bR, d3, v, d4, d5, d6, d7, hJ, hK, hL, hM int32
	var x, d8, d9, aT, hN, hO, ea, hP, hQ, hR, eb, ec, ed, ee, ef, eg int32
	var eh, hS, hT, ap, T, U, hU, V, hV, hW, hX, hY, ei, J, hZ, h0 int32
	var h1, ej, bS, h2, h3, t, ek, el, em, en, h4, h5, bT, i, eo, bU int32
	var ep, eq, er, es, h6, h7, W, et, h8, eu, ev, h9, ew, ia, ex, ib int32
	var ic, ey, ez, id, eA, ie, eB, ig, ih, eC, eD, ii, eE, ij, eF, ik int32
	var il, eG, bV, im, in, io, ip, eH, eI, eJ, bW, iq, ir, y, eK, is int32
	var eL, it, eM, iu, iv, w, eN, eO, iw, ix, aq, ar, eP, eQ, bX, bY int32
	var eR, eS, K, aU, as, aV, aW, eT, eU, eV, eW, iy, bZ, iz, iA, X int32
	var eX, eY, at, au, aX, aY, av, aw, ax, ay, az, iB, iC, Y, b0, aZ int32
	var a0, a1, a2, eZ, e0, a3, iD, iE, Z, e1, e2, e3, e4, e5, e6, j int32
	var k, l, n, o, e7, aa, ab, ac, L, z, aA, A, a4, e8, e9, fa int32
	var fb, a5, fc, fd, a6, fe, ff, fg, fh, fi, iF, b1, a7, a8, a9, ba int32
	var bb, b2, fj, B, N, q, O, C, fk, fl, fm, fn, fo, fp, bc, fq int32
	var fr, bd, fs, ft, be, fu, fv, bf, fw, fx, aB, aC int32
	var fy, iG int64
	var iH, iI, aD, aE float64
	_, _ = fL, fO
	fz = m.G0
	b = fz - 80
	m.G0 = b
	fy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fy
	b3 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	iG = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iG
	if l3 == 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg <= -1 {
		goto f
	}
	if bg == 0 {
		goto M
	}
	switch l2 + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 30434
	fL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aB
	}
	cl = ad + 6331
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	if l2 < 2 {
		goto aD
	}
	cm = 4
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, ad+123345, b)
	a = m.M
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aK == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aM == 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	cv = m.G1
	Fn13446(m, cv+94329, 118, cv+2870)
	a = m.M
	aB = 0
	aC = b
h:
	m.G0 = aC + 80
	return aB
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cx + 1
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cy + 1
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cz + 1
aH:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+87)))
	if fP&1 != 0 {
		goto aI
	}
	fQ = m.G1
	af = m.Env.PyObject_Repr(m, g)
	a = m.M
	if af != 0 {
		goto aJ
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	j = p
	k = g
	l = d
	n = cB
	o = 121
a:
	e7 = 0
	aa = j
	ab = k
	ac = l
	L = e7
	z = n
	aA = o
	A = e7
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fc {
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fd
	if fd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a6 == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fe {
		goto w
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ff
	if ff != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	if z == 0 {
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	fi = m.G1
	Fn13446(m, fi+94329, aA, fi+2870)
	a = m.M
	if L != 0 {
		goto aK
	}
	B = 0
	N = aa
	q = b
	O = ab
	C = ac
j:
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto P
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto Q
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fn
	if fn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	if C == 0 {
		goto y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if bc == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if bd == 0 {
		goto A
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if be == 0 {
		goto B
	}
	fu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fu {
		goto B
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fv
	if fv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if bf == 0 {
		aB = B
		aC = q
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fw {
		aB = B
		aC = q
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fx
	if fx != 0 {
		aB = B
		aC = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aB = B
	aC = q
	goto h
k:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw
	p = aN
	d = cw
	goto s
aL:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aJ == 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = co
	if co != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto f
M:
	bm = 0
	switch l2 + -2 {
	case 0:
		bn = bm
		bo = bm
		goto R
	case 1:
		ce = bm
		goto S
	case 2:
		goto aM
	default:
		goto aA
	}
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b6 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = 0
	fB = m.G1
	fC = Fn13492(m, l3, l1+l2<<2, b+56, bl, b+32|8, l2+-2, bg, fB+94662, bl)
	a = m.M
	if fC < bl {
		goto aL
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 != 0 {
		aF = b8
		goto aP
	}
	fD = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b9 {
		goto aQ
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fE))) = b9 + 1
aQ:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	aF = ca
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cb != 0 {
		p = aF
		d = cb
		goto s
	}
	fF = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < cc {
		aN = aF
		goto k
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(fG))) = cc + 1
	aN = aF
	goto k
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bi
	goto N
az:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	goto O
R:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ch {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ch + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	if bn != 0 {
		aI = bn
		goto aV
	}
	fH = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ci {
		goto aW
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = ci + 1
aW:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	aI = cj
aV:
	if bo != 0 {
		p = aI
		d = bo
		goto s
	}
	fJ = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ck {
		aN = aI
		goto k
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(fK))) = ck + 1
	aN = aI
	goto k
S:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cf {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	bn = aH
	bo = ce
	goto R
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cd + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	ce = aG
	goto S
aB:
	cl = ad + 7301
	goto aC
aD:
	cm = 2
	goto aE
T:
	if 1073741823 < b2 {
		B = a7
		N = a8
		q = a9
		O = ba
		C = bb
		goto j
	}
	fj = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fj
	if fj != 0 {
		B = a7
		N = a8
		q = a9
		O = ba
		C = bb
		goto j
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	B = a7
	N = a8
	q = a9
	O = ba
	C = bb
	goto j
aZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e0
	if e0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
U:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	iD = m.G10
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	Z = Fn13443(m, iE, b+60, -2147483647, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e1 {
		goto V
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e2
	if e2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e3
	if Z == e3 {
		j = p
		k = g
		l = d
		n = a3
		o = b0
		goto a
	}
	e4 = 0
	Fn13514(m, Z, e4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e5 {
		goto W
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e6
	if e6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = p
	k = g
	l = d
	n = e4
	o = b0
	goto a
l:
	j = aZ
	k = a0
	l = a1
	n = 0
	o = a2
	goto a
X:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[119])))
	Y = m.Env.PyUnicode_Concat(m, iC, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	b0 = 121
	if Y != 0 {
		goto aZ
	}
	aZ = p
	a0 = g
	a1 = d
	a2 = b0
	goto l
aI:
	fU = m.G36
	if cA != fU {
		goto a0
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		e = g
		goto a1
	}
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	cE = g
	bu = cD
a2:
	if 1073741823 < bu {
		goto Y
	}
	cF = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	e = cE
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fW = m.G5
	if p != fW {
		c = p
		goto e
	}
	fX = m.G31
	if d == fX {
		goto Z
	}
	fY = m.G30
	if d == fY {
		goto Z
	}
	fZ = m.G5
	if d != fZ {
		goto a3
	}
Z:
	f0 = m.G31
	cI = base.B2i32(d == f0)
a4:
	if cI == 0 {
		goto a5
	}
	cJ = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[120])))
	bv = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[121])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bv, f3)
	a = m.M
	if ag == 0 {
		goto a6
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	D = ag
a8:
	gr = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[122])))
	gs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if df == 0 {
		goto a9
	}
	gt = m.T0[df].(func(*base.Module, int32, int32) int32)(m, D, de)
	a = m.M
	Q = gt
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	gv = m.G5
	if Q != 0 {
		goto bb
	}
	by = 0
	aa = gv
	ab = e
	ac = d
	L = by
	z = by
	aA = 125
	A = by
	goto i
aJ:
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[123])))
	fS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fT = m.G17
	if fS == fT {
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
		az = af
		goto X
	}
	bs = Fn13520(m, af, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	if bs != 0 {
		az = bs
		goto X
	}
	j = p
	k = g
	l = d
	n = 0
	o = 121
	goto a
a0:
	bt = m.Env.PyNumber_Long(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if bt == 0 {
		j = p
		k = g
		l = d
		n = 0
		o = 122
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	cE = bt
	bu = fV
	goto a2
e:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[124])))
	if gA == 0 {
		goto aa
	}
	gB = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[125])))
	gC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dm == 0 {
		goto bc
	}
	gD = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, ae, dl)
	a = m.M
	aQ = gD
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = 128
	if aQ == 0 {
		aZ = c
		a0 = e
		a1 = d
		a2 = aR
		goto l
	}
	dn = 0
	do = m.Env.PySequence_Contains(m, aQ, c)
	a = m.M
	if do < dn {
		j = c
		k = e
		l = d
		n = dn
		o = aR
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ab:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr
	if do == 1 {
		goto aa
	}
	R = m.Env.PyObject_Repr(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	if R == 0 {
		j = c
		k = e
		l = d
		n = dr
		o = aR
		goto a
	}
	gF = m.G23
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	Fn13514(m, gG, R)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto ac
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	j = c
	k = e
	l = d
	n = du
	o = aR
	goto a
a3:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	f1 = m.G5
	if cG <= cH {
		cI = cH
		goto a4
	}
	j = f1
	k = e
	l = d
	n = cG
	o = 124
	goto a
ad:
	gy = m.G5
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
	c = dk
	goto e
a5:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	cO = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[120])))
	bx = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[121])))
	ga = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bx, ga)
	a = m.M
	if ah == cN {
		goto be
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cP {
		u = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP + 1
	u = ah
ae:
	gg = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[126])))
	gh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if cT == 0 {
		goto bf
	}
	gi = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, u, cS)
	a = m.M
	s = gi
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	gk = m.G5
	cU = 127
	if s != 0 {
		goto bh
	}
	cV = 0
	aa = gk
	ab = e
	ac = d
	L = cV
	z = cV
	aA = cU
	A = u
	goto i
a6:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto af
	}
	f4 = m.G11
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, cL, f5)
	a = m.M
	if f6 != 0 {
		goto bi
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cM
	f7 = m.G5
	j = f7
	k = e
	l = d
	n = cM
	o = 125
	goto a
af:
	bw = Fn13448(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	f8 = m.G5
	if bw != 0 {
		D = bw
		goto a8
	}
	j = f8
	k = e
	l = d
	n = 0
	o = 125
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
ag:
	j = dd
	k = e
	l = d
	n = 0
	o = 127
	goto a
be:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bj
	}
	gb = m.G11
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.G5
	ge = m.Env.PyErr_GivenExceptionMatches(m, cQ, gc)
	a = m.M
	if ge == 0 {
		dd = gd
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	gf = m.G5
	cR = Fn13448(m, bx)
	a = m.M
	if cR == 0 {
		dd = gf
		goto ag
	}
	u = cR
	goto ae
bf:
	gj = m.Env.PyObject_GetAttr(m, u, cS)
	a = m.M
	s = gj
	goto bg
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	gl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gm = m.G43
	if gl == gm {
		goto bk
	}
	ai = s
	P = 0
	c2 = b + 60
	c3 = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	c4 = 0
	aj = Fn13443(m, ai, c2, c3, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	if P == c4 {
		goto C
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto C
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gn = m.G5
	if aj != 0 {
		goto bm
	}
	da = 0
	aa = gn
	ab = e
	ac = d
	L = c7
	z = da
	aA = cU
	A = da
	goto i
bk:
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	ai = aP
	P = aO
	c2 = b + 56
	c3 = 2
	goto bl
bm:
	gp = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < db {
		c = aj
		goto e
	}
	gq = m.G5
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = dc
	if dc != 0 {
		c = aj
		goto e
	}
	dk = aj
	goto ad
a9:
	gu = m.Env.PyObject_GetAttr(m, D, de)
	a = m.M
	Q = gu
	goto ba
bb:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gw = m.G5
	di = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < di {
		c = Q
		goto e
	}
	gx = m.G5
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = dj
	if dj != 0 {
		c = Q
		goto e
	}
	dk = Q
	goto ad
aa:
	gH = m.G5
	if d != gH {
		r = d
		goto bp
	}
	dv = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[120])))
	bA = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[121])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bA, gJ)
	a = m.M
	if ak == 0 {
		goto bq
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dw + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	E = ak
bs:
	gP = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[122])))
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dA == 0 {
		goto bt
	}
	gR = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, E, dz)
	a = m.M
	f = gR
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	gT = m.G5
	dB = 130
	if f == 0 {
		aZ = c
		a0 = e
		a1 = gT
		a2 = dB
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = m.G35
	if al != gU {
		goto bv
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = m.G35
	if dE != gV {
		goto bw
	}
	iH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	iI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gW = m.G31
	if base.F64_ne(iI, iH) != 0 {
		goto c
	}
	h = gW
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	dS = h
bx:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dT {
		goto am
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = dU
	if dU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hy = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < dV {
		goto an
	}
	hz = m.G5
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = dW
	if dW != 0 {
		goto an
	}
	hA = m.G5
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
an:
	r = dS
bp:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bM = hB
by:
	F = *(*int32)(unsafe.Add(a, uint32(bM)))
	if F == 0 {
		goto bz
	}
	hC = m.G5
	if F != hC {
		goto bA
	}
bz:
	dX = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if dX != 0 {
		bM = dX
		goto by
	}
	bN = 0
	G = bN
	H = bN
	I = bN
bB:
	d0 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[120])))
	bP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[127])))
	hF = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bP, hF)
	a = m.M
	if ao == 0 {
		goto bC
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d1 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	v = ao
bE:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+52))
	d6 = *(*int32)(unsafe.Add(a, uint32(d4)+56))
	if d6 == 0 {
		goto ao
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if d7 == 0 {
		goto ao
	}
	hJ = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, v, e)
	a = m.M
	x = hJ
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x != 0 {
		goto bF
	}
	ap = v
	T = 0
	U = 132
m:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn13425(m, hU)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	hV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13425(m, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	Fn13425(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	hW = m.G54
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = Fn13500(m, an, hX)
	a = m.M
	if hY == V {
		aX = V
		aY = U
		goto D
	}
	ei = m.G1
	Fn13446(m, ei+94329, U, ei+2870)
	a = m.M
	Fn13501(m, an, b+72, b+68, b+76)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto bG
	}
	hZ = m.G1
	h0 = m.G6
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	m.Env.PyErr_SetString(m, h1, hZ+54851)
	a = m.M
	aX = V
	aY = 135
D:
	av = T
	aw = aX
	ax = aY
	ay = 0
n:
	Fn13504(m, an, H, G, I)
	a = m.M
	aa = c
	ab = e
	ac = r
	L = av
	z = aw
	aA = ax
	A = ay
	goto i
bc:
	gE = m.Env.PyObject_GetAttr(m, ae, dl)
	a = m.M
	aQ = gE
	goto bd
bq:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aq
	}
	gK = m.G11
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dx, gL)
	a = m.M
	if gM != 0 {
		goto bH
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	gN = m.G5
	j = c
	k = e
	l = gN
	n = dy
	o = 130
	goto a
aq:
	bB = Fn13448(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	gO = m.G5
	if bB != 0 {
		E = bB
		goto bs
	}
	j = c
	k = e
	l = gO
	n = 0
	o = 130
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bt:
	gS = m.Env.PyObject_GetAttr(m, E, dz)
	a = m.M
	f = gS
	goto bu
E:
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		h = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dR + 1
	h = S
	goto b
F:
	hx = m.G30
	S = hx
	goto E
G:
	hw = m.G31
	if bK == 0 {
		S = hw
		goto E
	}
	goto F
d:
	bJ = m.Env.PyObject_RichCompare(m, c, f, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	hv = m.G5
	if bJ == 0 {
		aZ = c
		a0 = e
		a1 = hv
		a2 = dB
		goto l
	}
	dS = bJ
	goto bx
bI:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = ht - hu
	goto G
bJ:
	ha = m.G17
	if al != ha {
		goto bK
	}
	hb = m.G31
	if c == f {
		h = hb
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hd = m.G17
	if hc != hd {
		goto d
	}
	he = m.G30
	hf = m.G31
	hg = m.Env.PyUnicode_Equal(m, c, f)
	a = m.M
	if hg != 0 {
		goto bL
	}
	dO = he
bM:
	h = dO
	goto b
c:
	g9 = m.G30
	h = g9
	goto b
bv:
	g0 = m.G36
	if al != g0 {
		goto bJ
	}
	g1 = m.G31
	if c == f {
		h = g1
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g2 = m.G36
	if dG != g2 {
		goto bN
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS != bD {
		goto bO
	}
	am = int32(uint32(aS) >> 3)
bP:
	g3 = m.G31
	if am == 0 {
		S = g3
		goto E
	}
	if am == 1 {
		goto bI
	}
	dL = am<<2 + 8
	bE = c + dL
	bF = f + dL
	bG = am
bQ:
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = g4 - g5
	if uint32(bG) < 2 {
		bK = bH
		goto G
	}
	dM = -4
	if bH == 0 {
		bE = bE + dM
		bF = bF + dM
		bG = bG + -1
		goto bQ
	}
	bK = bH
	goto G
bw:
	gX = m.G36
	if dE != gX {
		goto d
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bC) {
		goto bR
	}
	gY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gZ = m.G31
	if base.F64_ne(aD, base.F64_convert_i32_s(gY*(1-bC&3))) != 0 {
		goto c
	}
	h = gZ
	goto b
bR:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aD)<<1) {
		goto c
	}
	dF = bC & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto bS
	}
	if 1 < uint32(dF) {
		goto c
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto c
bS:
	if dF == 0 {
		goto c
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto c
bN:
	g6 = m.G35
	if dG != g6 {
		goto d
	}
	aE = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bI) {
		goto bT
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g8 = m.G31
	if base.F64_ne(aE, base.F64_convert_i32_s(g7*(1-bI&3))) != 0 {
		goto c
	}
	h = g8
	goto b
bO:
	dH = 3
	dI = aS & dH
	if dI != bD&dH {
		goto F
	}
	dJ = 3
	dK = int32(uint32(aS) >> (uint(dJ) % 32))
	if base.B2i32(dK-int32(uint32(bD)>>(uint(dJ)%32)) != 0)&base.B2i32(dI != 1) != 0 {
		goto F
	}
	am = dK
	goto bP
bT:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aE)<<1) {
		goto c
	}
	dN = bI & 3
	if base.F64_ge(aE, float64(0)) == 0 {
		goto bU
	}
	if 1 < uint32(dN) {
		goto c
	}
	if base.F64_lt(aE, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto d
bU:
	if dN == 0 {
		goto c
	}
	if base.F64_gt(aE, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto c
bK:
	hh = m.G37
	if al != hh {
		goto bV
	}
	hi = m.G31
	if c == f {
		h = hi
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hj = m.G37
	if dP != hj {
		goto bW
	}
	hk = Fn13521(m, c, f)
	a = m.M
	h = hk
	goto b
bL:
	dO = hf
	goto bM
bV:
	hn = m.G38
	if al != hn {
		goto d
	}
	ho = m.G31
	if c == f {
		h = ho
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hp = m.G38
	if dQ != hp {
		goto bX
	}
	hq = Fn13523(m, c, f)
	a = m.M
	h = hq
	goto b
bW:
	hl = m.G38
	if dP != hl {
		goto d
	}
	hm = Fn13522(m, c, f)
	a = m.M
	h = hm
	goto b
bX:
	hr = m.G37
	if dQ != hr {
		goto d
	}
	hs = Fn13524(m, c, f)
	a = m.M
	h = hs
	goto b
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dY + 1
bY:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ + 1
bZ:
	hD = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	H = bO
	I = hD
	goto bB
g:
	av = i
	aw = at
	ax = au
	ay = 0
	goto n
ar:
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if eX <= 1073741823 {
		goto b0
	}
	B = X
	N = c
	q = b
	O = e
	C = r
	goto j
bC:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto as
	}
	hG = m.G11
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, d2, hH)
	a = m.M
	if hI != 0 {
		goto b1
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	ap = bQ
	T = bQ
	U = 132
	goto m
as:
	bR = Fn13448(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	if bR != 0 {
		v = bR
		goto bE
	}
	d3 = 0
	ap = d3
	T = d3
	U = 132
	goto m
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
ao:
	if d5 == 0 {
		goto b2
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	if hK != 0 {
		hL = Fn13525(m, v, e)
		a = m.M
		x = hL
		goto ap
	}
b2:
	hM = Fn13526(m, v, e)
	a = m.M
	x = hM
	goto ap
bF:
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
at:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[124])))
	if hO == aT {
		goto b3
	}
	ea = 133
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[128])))
	hR = m.Env.PyObject_HasAttrWithError(m, x, hQ)
	a = m.M
	switch hR + 1 {
	case 0:
		ap = aT
		T = x
		U = ea
		goto m
	case 1:
		goto b4
	default:
	}
b3:
	if H == 0 {
		goto H
	}
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eb {
		goto H
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ec
	if ec != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	ed = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ed {
		goto I
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ee
	if ee != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if I == 0 {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto J
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	X = x
	goto ar
b4:
	eh = 0
	hS = m.G23
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	Fn13514(m, hT, eh)
	a = m.M
	ap = eh
	T = x
	U = ea
	goto m
bG:
	ej = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ej + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	t = Fn13443(m, h3, b+60, -2147483646, bS)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	em = 135
	if t == 0 {
		aX = bS
		aY = em
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = en + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	bT = 0
	i = m.Env.PyObject_VectorcallMethod(m, h5, b+56, int32(-2147483646), bT)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		goto K
	}
	bU = eo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		eq = bU
		goto b7
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ep {
		goto K
	}
	eq = ep
b7:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if i == 0 {
		aX = bT
		aY = em
		goto D
	}
	Fn13425(m, T)
	a = m.M
	es = 136
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[127])))
	W = Fn13436(m, h7)
	a = m.M
	if W == 0 {
		at = bT
		au = es
		goto g
	}
	et = 0
	h8 = m.Env.PyObject_SetItem(m, W, e, i)
	a = m.M
	if !(et <= h8) {
		av = i
		aw = et
		ax = es
		ay = W
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	h9 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[131])))
	ia = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ia)+76))
	if ex == 0 {
		goto b8
	}
	ib = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, i, ew, e)
	a = m.M
	ey = ib
b9:
	ez = 0
	if ez <= ey {
		goto ca
	}
	at = ez
	au = 137
	goto g
b8:
	ic = m.Env.PyObject_SetAttr(m, i, ew, e)
	a = m.M
	ey = ic
	goto b9
ca:
	id = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[132])))
	ie = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ie)+76))
	if eB == 0 {
		goto cb
	}
	ig = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, i, eA, c)
	a = m.M
	eC = ig
cc:
	eD = 0
	if eD <= eC {
		goto cd
	}
	at = eD
	au = 138
	goto g
cb:
	ih = m.Env.PyObject_SetAttr(m, i, eA, c)
	a = m.M
	eC = ih
	goto cc
cd:
	ii = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[128])))
	ij = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if eF == 0 {
		goto ce
	}
	ik = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, i, eE, r)
	a = m.M
	eG = ik
cf:
	bV = 0
	if bV <= eG {
		goto cg
	}
	eK = 139
ch:
	av = i
	aw = 0
	ax = eK
	ay = bV
	goto n
ce:
	il = m.Env.PyObject_SetAttr(m, i, eE, r)
	a = m.M
	eG = il
	goto cf
o:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13425(m, iy)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	iz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn13425(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	iA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn13425(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	Fn13504(m, an, H, G, I)
	a = m.M
	X = i
	goto ar
ci:
	is = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[133])))
	it = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eM == 0 {
		goto cj
	}
	iu = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, y, eL)
	a = m.M
	w = iu
ck:
	if w != 0 {
		goto cl
	}
	av = i
	aw = y
	ax = bW
	ay = bV
	goto n
cg:
	im = m.G31
	if r == im {
		goto aw
	}
	in = m.G30
	if r == in {
		goto aw
	}
	io = m.G5
	if r != io {
		goto cm
	}
aw:
	ip = m.G31
	eJ = base.B2i32(r == ip)
cn:
	if eJ == 0 {
		goto o
	}
	bW = 142
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[121])))
	y = Fn13436(m, ir)
	a = m.M
	if y != 0 {
		goto ci
	}
	eK = bW
	goto ch
cm:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto cn
	}
	at = eH
	au = 140
	goto g
cj:
	iv = m.Env.PyObject_GetAttr(m, y, eL)
	a = m.M
	w = iv
	goto ck
cl:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	iw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ix = m.G43
	if iw == ix {
		goto co
	}
	K = w
	aU = -2147483647
	as = 0
	aV = b + 60
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	aW = Fn13443(m, K, aV, aU, 0)
	a = m.M
	Fn13425(m, as)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eT {
		goto ay
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eU
	if eU != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	if aW != 0 {
		goto cp
	}
	at = 0
	au = bW
	goto g
co:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eP {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eP + 1
cq:
	eQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eQ {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eQ + 1
cr:
	bX = 2
	bY = b + 56
	eR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eR {
		K = aq
		aU = bX
		as = ar
		aV = bY
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eS
	if eS != 0 {
		K = aq
		aU = bX
		as = ar
		aV = bY
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	K = aq
	aU = bX
	as = ar
	aV = bY
	goto L
cp:
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eV {
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eW
	if eW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto o
b0:
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = eY
	b1 = X
	a7 = X
	a8 = c
	a9 = b
	ba = e
	bb = r
	b2 = eY
	goto T
aK:
	iF = *(*int32)(unsafe.Add(a, uint32(L)))
	b1 = L
	a7 = 0
	a8 = aa
	a9 = b
	ba = ab
	bb = ac
	b2 = iF
	goto T
}
func Fn14153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h1 = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[134])))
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
	fB = Fn14062(m, l3, l1+l2<<2, b+128, 0, b+124, bV, bg, fA+98671, bW)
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
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[135])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[136])))
	if b7 < 1 {
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fC != 12 {
		goto R
	}
	b8 = m.G1
	b9 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[136]))) = b9
	am = *(*int32)(unsafe.Add(a, uint32(b8+1001828+b9<<2)+2572))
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
	fM = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[137])))
	bn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[138])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[139])))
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
	bo = Fn13804(m, ao, cy, cz)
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
	fX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[140])))
	fY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[141])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[137])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[142])))
	n = Fn13803(m, ap+893344, cH, fX, h, fY, fZ, f0)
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
	Fn13806(m, fa+98570, t, fa+2798)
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
	Fn13806(m, fx+98570, 630, fx+2798)
	a = m.M
	aG = bf
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 123923
	hY = m.G10
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, be+123345, b+96)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 123923
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aJ+123345, b)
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
	bi = Fn14154(m, l)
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
	co = Fn13809(m, bn)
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
	cI = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[143])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[143])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[144])))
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
	Fn13839(m, hc, aw, aw, aw)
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
	bH = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[145])))
	ek = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ek {
		aZ = bH
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ek + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[145])))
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
	hw = m.Env.Py_EnterRecursiveCall(m, hv+19374)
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
	dy = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[146])))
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
	gR = Fn14108(m, S, O)
	a = m.M
	bB = gR
am:
	if bB == 0 {
		E = N
		goto d
	}
J:
	dP = m.G1
	Fn13806(m, dP+98570, N, dP+2798)
	a = m.M
	Fn14074(m, aP, b+172, b+168, b+164)
	a = m.M
	if L != 0 {
		goto bE
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ + 4168
	gZ = m.G27
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, dQ+11168, b+32)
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
	gj = Fn14133(m, p)
	a = m.M
	g = gj
	goto ac
a6:
	gi = Fn14132(m, p)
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
	gw = Fn14141(m)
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
	di = 30434
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh + di
	gx = m.G25
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dh+59554, b+80)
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
	gr = m.Env.PyErr_Format(m, gq, gn+123429, b+48)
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
	c5 = 30434
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4 + c5
	gs = m.G25
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, c4+59554, b+64)
	a = m.M
	ac = K
	ad = bq
	goto c
bM:
	c5 = 123923
	goto bN
bG:
	dj = 0
	gA = m.T0[bu].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	gB = Fn14140(m, gA)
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
	di = 123923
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
	Fn13839(m, c, au, au, au)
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
	dR = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[146])))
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
	Fn13761(m, hK)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	hL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn13761(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a2
	Fn13761(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	hM = m.G70
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = Fn14107(m, ax, hN)
	a = m.M
	if hO == a2 {
		eU = ab
		goto b4
	}
	eQ = m.G1
	Fn13806(m, eQ+98570, ab, eQ+2798)
	a = m.M
	Fn14074(m, ax, b+164, b+168, b+172)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eR + 1
b5:
	a3 = Fn14155(m, n, A, c)
	a = m.M
	if a3 != 0 {
		goto b6
	}
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	Fn14111(m, a4, b+148, b+144, b+140)
	a = m.M
	Fn14074(m, a4, b+160, b+156, b+152)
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
	Fn14086(m, a4, hP, hQ, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn13834(m, a4, hS, hT, hU)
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
	Fn14086(m, ax, W, U, V)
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
	en = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[147])))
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
	m.Env.PyErr_SetString(m, hA, hy+55649)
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
	Fn13761(m, hV)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bQ
	hW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn13761(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	hX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn13761(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	Fn14086(m, ax, W, U, V)
	a = m.M
	e = D
	c = A
	f = o
	d = aa
	P = 1
	goto f
}
func Fn14400(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, aT, b, aU, Q, aV, aW, aX, R, S, s, i, T, U, V, W int32
	var X, Y, B, aY, aZ, a0, a1, C, Z, D, aa, a2, E, a3, ab, a4 int32
	var ac, ad, ae, af, ag, ah, ai, F, aj, a5, ak, a6, t, G, al, a7 int32
	var am, an, ao, ap, a8, aq, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, H, b7, b8, b9, ca, cb, I, cc, cd, ce, cf, J, cg int32
	var ch, ar, ci, cj, j, ck, cl, cm, as, o, at, cn, co, k, cp, au int32
	var av, u, cq, cr, cs, aw, ct, cu, cv, v, cw, cx, l, cy, ax, ay int32
	var cz, K, cA, cB, cC, cD, cE, L, N, cF, cG, cH, cI, n, az, aA int32
	var cJ, cK, cL, aB, aC, cM, p, q, r, cN, cO, cP, w, aD, aE, x int32
	var aF, aG, c, aH, f, e, g, y, aI, aJ, z, aK, aL, aM, aN, cQ int32
	var aO, cR, cS, O, aP, A, cT, aQ, aR, cU, cV, cW, cX, cY, cZ, aS int32
	var P int32
	var c0, c1, c2 int64
	_ = a2
	h = 0
	aT = m.G0
	b = aT - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aU = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[148])))
	if Q == h {
		goto q
	}
	if Q == l0 {
		P = h
		goto i
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+122217)
	a = m.M
	P = -1
i:
	m.G0 = b + 256
	return P
q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
r:
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[148]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[149]))) = s
	i = 1
	if s == 0 {
		c = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
s:
	U = m.G1
	V = m.Env.PyImport_AddModuleRef(m, U+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[150]))) = V
	if V == 0 {
		c = i
		goto a
	}
	W = m.G1
	X = m.Env.PyImport_AddModuleRef(m, W+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[151]))) = X
	if X == 0 {
		c = i
		goto a
	}
	Y = 0
	B = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[150])))
	a0 = m.Env.PyObject_SetAttrString(m, aY, B+104650, aZ)
	a = m.M
	if Y <= a0 {
		goto t
	}
	f = Y
	e = 0
	g = i
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if e == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	cQ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[148])))
	if aO == 0 {
		goto u
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[149])))
	if f^1|base.B2i32(cS == 0) != 0 {
		A = aO
		goto v
	}
	O = m.G1
	Fn14405(m, O+78826, g, O+2603)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[148])))
	if aP == 0 {
		goto c
	}
	A = aP
v:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[148]))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
c:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[148])))
	if cZ != 0 {
		goto w
	}
	aS = -1
x:
	P = aS
	goto i
a:
	aH = 0
	f = aH
	e = aH
	g = c
	goto b
t:
	a1 = m.G7
	C = *(*int32)(unsafe.Add(a, uint32(a1)))
	if C&-65536 == 51314688 {
		goto y
	}
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(b+Z))) = int32(uint32(C) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(C)>>(uint(Z)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D + 78831
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 61061
	aa = b + 48
	a2 = m.Env.PyOS_snprintf(m, aa, int32(200), D+91543, b)
	a = m.M
	E = 0
	a3 = m.Env.PyErr_WarnEx(m, E, aa, int32(1))
	a = m.M
	if a3 < E {
		aG = E
		goto j
	}
y:
	ab = 0
	a4 = m.G1
	ac = m.Env.PyTuple_New(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[152]))) = ac
	if ac != 0 {
		goto z
	}
	f = ab
	e = 0
	g = i
	goto b
j:
	f = aG
	e = 0
	g = 1
	goto b
z:
	ad = 0
	ae = m.G1
	af = m.Env.PyBytes_FromStringAndSize(m, ae+123923, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[153]))) = af
	if af == 0 {
		f = ad
		e = 0
		g = i
		goto b
	}
	ag = 0
	ah = m.G1
	ai = m.Env.PyUnicode_FromStringAndSize(m, ah+123923, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[154]))) = ai
	if ai == 0 {
		f = ag
		e = 0
		g = i
		goto b
	}
	F = 0
	aj = 1
	a5 = m.G1
	ak = m.Env.PyUnicode_DecodeUTF8(m, a5+643104, aj, F)
	a = m.M
	if ak == F {
		goto h
	}
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[155]))) = ak
	t = 32
	G = aj
A:
	al = m.G1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+643008+t+-28))))
	am = a7 & 31
	an = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, al+643104+G, am, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	if ao == an {
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap == 0 {
		goto h
	}
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a8+1006916+t))) = ap
	aq = t + 4
	if aq != 112 {
		t = aq
		G = G + am
		goto A
	}
	d = 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[155])))
	bb = m.Env.PyObject_Hash(m, ba)
	a = m.M
	if bb == -1 {
		c = d
		goto a
	}
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[156])))
	be = m.Env.PyObject_Hash(m, bd)
	a = m.M
	if be == -1 {
		c = d
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[157])))
	bh = m.Env.PyObject_Hash(m, bg)
	a = m.M
	if bh == -1 {
		c = d
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[158])))
	bk = m.Env.PyObject_Hash(m, bj)
	a = m.M
	if bk == -1 {
		c = d
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[159])))
	bn = m.Env.PyObject_Hash(m, bm)
	a = m.M
	if bn == -1 {
		c = d
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[160])))
	bq = m.Env.PyObject_Hash(m, bp)
	a = m.M
	if bq == -1 {
		c = d
		goto a
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[161])))
	bt = m.Env.PyObject_Hash(m, bs)
	a = m.M
	if bt == -1 {
		c = d
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[162])))
	bw = m.Env.PyObject_Hash(m, bv)
	a = m.M
	if bw == -1 {
		c = d
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[163])))
	bz = m.Env.PyObject_Hash(m, by)
	a = m.M
	if bz == -1 {
		c = d
		goto a
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[164])))
	bC = m.Env.PyObject_Hash(m, bB)
	a = m.M
	if bC == -1 {
		c = d
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[165])))
	bF = m.Env.PyObject_Hash(m, bE)
	a = m.M
	if bF == -1 {
		c = d
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[166])))
	bI = m.Env.PyObject_Hash(m, bH)
	a = m.M
	if bI == -1 {
		c = d
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[167])))
	bL = m.Env.PyObject_Hash(m, bK)
	a = m.M
	if bL == -1 {
		c = d
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[168])))
	bO = m.Env.PyObject_Hash(m, bN)
	a = m.M
	if bO == -1 {
		c = d
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[169])))
	bR = m.Env.PyObject_Hash(m, bQ)
	a = m.M
	if bR == -1 {
		c = d
		goto a
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[170])))
	bU = m.Env.PyObject_Hash(m, bT)
	a = m.M
	if bU == -1 {
		c = d
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[171])))
	bX = m.Env.PyObject_Hash(m, bW)
	a = m.M
	if bX == -1 {
		c = d
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[172])))
	b0 = m.Env.PyObject_Hash(m, bZ)
	a = m.M
	if b0 == -1 {
		c = d
		goto a
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[173])))
	b3 = m.Env.PyObject_Hash(m, b2)
	a = m.M
	if b3 == -1 {
		c = d
		goto a
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[174])))
	b6 = m.Env.PyObject_Hash(m, b5)
	a = m.M
	if b6 == -1 {
		c = d
		goto a
	}
	H = 0
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[175])))
	b9 = m.Env.PyObject_Hash(m, b8)
	a = m.M
	if b9 != -1 {
		goto B
	}
	f = 0
	e = H
	g = d
	goto b
k:
	aG = 1
	goto j
d:
	aF = 1
	f = aF
	e = x
	g = aF
	goto b
h:
	f = F
	e = 0
	g = 1
	goto b
B:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[176])))
	if cb == 0 {
		goto C
	}
	I = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[148])))
	cd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[163])))
	ce = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	cf = m.Env.PyObject_SetAttr(m, cc, cd, ce)
	a = m.M
	if cf < 0 {
		goto k
	}
C:
	J = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if J == 0 {
		x = H
		goto d
	}
	cg = m.G1
	ch = m.Env.PyDict_GetItemString(m, J, cg+78831)
	a = m.M
	if ch != 0 {
		goto D
	}
	ar = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[148])))
	cj = m.Env.PyDict_SetItemString(m, J, ar+78831, ci)
	a = m.M
	if cj < 0 {
		goto k
	}
D:
	j = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm
	as = m.Env.PyTuple_FromArray(m, b+48, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177]))) = as
	if as == 0 {
		x = H
		goto d
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn14401(m, o, b+44, b+40, b+36)
	a = m.M
	at = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[166])))
	k = Fn14402(m, co, b+48)
	a = m.M
	if k == 0 {
		goto l
	}
	cp = Fn14403(m, k)
	a = m.M
	if cp < 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn14399(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn14399(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn14399(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
E:
	L = 0
	N = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[149])))
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[160])))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	cI = m.Env.PyDict_SetItem(m, cF, cG, cH)
	a = m.M
	if L <= cI {
		goto F
	}
	f = 1
	e = L
	g = 12
	goto b
n:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn14407(m, o, cN, cO, cP)
	a = m.M
	w = 1
	if r == 0 {
		f = w
		e = p
		g = q
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = w
		e = p
		g = q
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		f = w
		e = p
		g = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = w
	e = p
	g = q
	goto b
o:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = l
	q = 10
	r = cM
	goto n
l:
	Fn14399(m, k)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ct = m.G3
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = Fn14404(m, o, cu)
	a = m.M
	if cv == 0 {
		p = aw
		q = 8
		r = 0
		goto n
	}
	v = m.G1
	Fn14405(m, v+78831, 8, v+2603)
	a = m.M
	Fn14406(m, o, b+32, b+28, b+24)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	l = Fn14402(m, cx, b+48)
	a = m.M
	if l == 0 {
		goto o
	}
	cy = Fn14403(m, l)
	a = m.M
	if cy < 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn14399(m, cz)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn14399(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn14399(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn14407(m, o, cC, cD, cE)
	a = m.M
	goto E
F:
	n = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		x = L
		goto d
	}
	az = 0
	aA = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[149])))
	cK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[165])))
	cL = m.Env.PyDict_SetItem(m, cJ, cK, n)
	a = m.M
	if cL < az {
		x = az
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
u:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		goto c
	}
	cV = m.G1
	cW = m.G3
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+78826)
	a = m.M
	goto c
w:
	aS = 0
	goto x
}
